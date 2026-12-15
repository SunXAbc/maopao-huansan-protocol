package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type client struct {
	adminPortal bool
	cookie      *http.Cookie
	h           http.Handler
	t           *testing.T
	viewer      string
}

func (a *client) call(path string, input any, expect int, out any) int {
	b, _ := json.Marshal(input)
	method := "POST"
	if input == nil {
		method = "GET"
	}
	if a.adminPortal {
		path = "admin/" + path
	}
	r := httptest.NewRequest(method, "http://127.0.0.1:18762/api/"+path, bytes.NewReader(b))
	if a.cookie != nil {
		r.AddCookie(a.cookie)
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Huansan-User", a.viewer)
	r.Header.Set("X-Huansan", "1")
	w := httptest.NewRecorder()
	a.h.ServeHTTP(w, r)
	if expect != 0 && w.Code != expect {
		a.t.Fatalf("%s expected %d got %d", path, expect, w.Code)
	}
	for _, v := range w.Result().Cookies() {
		a.cookie = v
	}
	if out != nil {
		if e := json.Unmarshal(w.Body.Bytes(), out); e != nil {
			a.t.Fatal(path, e)
		}
	}
	return w.Code
}
func TestPlatform(t *testing.T) {
	base := os.Getenv("HS_TEST_HOME")
	if base == "" {
		t.Skip("set HS_TEST_HOME for PostgreSQL checks")
	}
	ctx := context.Background()
	root, err := database(base, 27542)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	name := "sandbox_" + strings.ToLower(rand.Text()[:12])
	if _, err = root.Exec(ctx, "create schema "+name); err != nil {
		t.Fatal(err)
	}
	defer root.Exec(ctx, "drop schema "+name+" cascade")
	cfg := root.Config().Copy()
	cfg.ConnConfig.RuntimeParams["search_path"] = name
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(ctx, schema); err != nil {
		t.Fatal(err)
	}
	setup := rand.Text()
	if _, err = db.Exec(ctx, "insert into activation values(true,$1)", digest(setup)); err != nil {
		t.Fatal(err)
	}
	c := Cloud{db: db, dir: t.TempDir(), host: "127.0.0.1:18762"}
	os.MkdirAll(filepath.Join(c.dir, "private"), 0700)
	h := c.handler()
	admin := &client{h: h, t: t, adminPortal: true}
	regular := &client{h: h, t: t}
	regular.call("setup", Input{Name: "owner", Password: rand.Text(), Code: setup}, 403, nil)
	admin.call("workspace", nil, 401, nil)
	adminPassword := temporaryPassword()
	admin.call("setup", Input{Name: "owner", Password: adminPassword, Code: setup}, 200, nil)
	regular.call("login", Input{Name: "owner", Password: adminPassword}, 401, nil)
	if regular.cookie != nil {
		t.Fatal("user endpoint issued an administrator session")
	}
	admin.call("me", nil, 200, nil)
	t.Run("HTTPSLoginAndWSS", func(t *testing.T) {
		testHTTPSLogin(t, &Cloud{db: db, dir: c.dir, host: c.host}, adminPassword)
	})
	admin.call("setup", Input{Name: "again", Password: rand.Text(), Code: setup}, 422, nil)
	admin.call("manage", Input{Action: "toggleAgents", Enabled: true}, 200, nil)
	add := func(actor *client, userName, role string, days int) (*client, Account) {
		var res struct {
			Issued []struct{ Name, Initial string }
		}
		actor.call("manage", Input{Action: "create", Role: role, Name: userName, Plan: "basic", Days: days, Features: 511, Seats: 5, Slots: 3}, 200, &res)
		cl := &client{h: h, t: t}
		creds := Input{Name: userName, Password: res.Issued[0].Initial}
		wrongPortal := &client{h: h, t: t, adminPortal: true}
		wrongPortal.call("login", creds, 401, nil)
		if wrongPortal.cookie != nil {
			t.Fatal("admin endpoint issued a member session")
		}
		cl.call("login", creds, 200, nil)
		cl.call("workspace", nil, 403, nil)
		newPass := temporaryPassword()
		if userName == "localuser" {
			for _, invalidPassword := range []string{"abc1234", "12345678", "abcdefgh"} {
				cl.call("password", Input{Previous: creds.Password, Password: invalidPassword}, 422, nil)
			}
			newPass = "abc12345"
		}
		cl.call("password", Input{Previous: creds.Password, Password: newPass}, 200, nil)
		cl.call("me", nil, 401, nil)
		var me Account
		cl.call("login", Input{Name: userName, Password: newPass}, 200, &me)
		return cl, me
	}
	agent, owner := add(admin, "regional", "agent", 150)
	x, u := add(agent, "localuser", "user", 30)
	y, v := add(admin, "another", "user", 30)
	t.Run("SeparatePortalSessions", func(t *testing.T) {
		if admin.cookie.Name == y.cookie.Name || admin.cookie.Path != "/api/admin/" || y.cookie.Path != "/api/" {
			t.Fatal("incorrect login cookie scope")
		}
		// Role enforcement must hold even if a client supplies the wrong cookie name.
		asAdmin := &client{h: h, t: t, adminPortal: true, cookie: &http.Cookie{Name: admin.cookie.Name, Value: y.cookie.Value}}
		asMember := &client{h: h, t: t, cookie: &http.Cookie{Name: y.cookie.Name, Value: admin.cookie.Value}}
		asAdmin.call("me", nil, 401, nil)
		asMember.call("me", nil, 401, nil)
		asAdmin.call("manage", Input{Action: "toggleAgents", Enabled: false}, 401, nil)
		admin.call("me", nil, 200, nil)
		y.call("me", nil, 200, nil)
	})
	proxyPass := rand.Text()
	proxyItem := proxyChange{Action: "save", Host: "member.example", Port: 1080, Username: "sample", Password: proxyPass}
	var privateView map[string]any
	x.call("proxy", proxyItem, 200, &privateView)
	if _, leaks := privateView["Password"]; leaks || privateView["HasPassword"] != true {
		t.Fatal("proxy response")
	}
	var blob []byte
	if e := db.QueryRow(ctx, "select sealed from member_proxies where owner=$1", u.ID).Scan(&blob); e != nil || bytes.Contains(blob, []byte(proxyPass)) || bytes.Contains(blob, []byte(proxyItem.Host)) {
		t.Fatal("proxy encryption")
	}
	for _, viewer := range []*client{admin, agent, y} {
		var p proxyView
		viewer.call("proxy", nil, 200, &p)
		if p.Revision != "" || p.Host != "" {
			t.Fatal("proxy isolation")
		}
	}
	x.call("proxy", proxyItem, 409, nil)
	proxyItem.Action = "enable"
	proxyItem.Revision = privateView["Revision"].(string)
	proxyItem.Password = ""
	c.probeOverride = func(_ context.Context, p proxyConfig) (string, error) {
		if p.Password != proxyPass || p.Host != "member.example" {
			return "", checkFailed
		}
		return "8.8.4.4", nil
	}
	var route proxyView
	x.call("proxy", proxyItem, 200, &route)
	if !route.Enabled || route.ExitIP != "8.8.4.4" {
		t.Fatal("enable proxy")
	}
	badProxy := proxyItem
	badProxy.Revision = route.Revision
	badProxy.Password = rand.Text()
	x.call("proxy", badProxy, 422, nil)
	x.call("proxy", proxyChange{Action: "refresh", Revision: route.Revision}, 200, &route)
	if !route.Enabled || route.ExitIP != "8.8.4.4" {
		t.Fatal("preserve valid route")
	}
	x.call("proxy", proxyChange{Action: "disable", Revision: route.Revision}, 200, &route)
	if route.Enabled || route.ExitIP != "" || !route.HasPassword {
		t.Fatal("disable proxy")
	}
	x.call("proxy", proxyChange{Action: "clear", Revision: route.Revision}, 200, &route)
	if route.Revision != "" || route.HasPassword {
		t.Fatal("remove proxy")
	}
	proxyItem.Password = proxyPass
	proxyItem.Revision = ""
	x.call("proxy", proxyItem, 200, &route)
	staleWindow := *y
	staleWindow.viewer = u.ID
	staleWindow.call("update", Request{Action: "profile", Profile: sample()}, 401, nil)
	staleWindow.call("logout", Input{}, 401, nil)
	y.call("me", nil, 200, nil)
	var boardView Board
	agent.call("board", nil, 200, &boardView)
	if len(boardView.Users) != 1 || boardView.Users[0].ID != u.ID || u.Parent != owner.ID {
		t.Fatal("agent scope")
	}
	agent.call("manage", Input{Action: "renew", ID: v.ID, Days: 4}, 403, nil)
	admin.call("manage", Input{Action: "renew", ID: u.ID, Days: 180}, 422, nil)
	x.call("manage", Input{Action: "toggleAgents", Enabled: false}, 403, nil)
	var state State
	x.call("update", Request{Action: "profile", Profile: sample()}, 200, &state)
	var other State
	y.call("workspace", nil, 200, &other)
	if len(other.Profiles) != 0 {
		t.Fatal("workspace scope")
	}
	t.Run("AccountImportAndOrderedPlan", func(t *testing.T) {
		checkDesk(t, y, x)
		checkGamePasswords(t, &c, y, x)
	})
	var cards struct{ Codes []string }
	admin.call("manage", Input{Action: "issue", Plan: "basic", Days: 7, Count: 1}, 200, &cards)
	ch := make(chan int, 2)
	for _, cl := range []*client{x, y} {
		go func(cc *client) { ch <- cc.call("redeem", Input{Code: cards.Codes[0]}, 0, nil) }(cl)
	}
	s1, s2 := <-ch, <-ch
	if s1+s2 != 622 {
		t.Fatal("card must only apply once", s1, s2)
	}
	admin.call("manage", Input{Action: "issue", Bonus: 2, Count: 1}, 200, &cards)
	y.call("redeem", Input{Code: cards.Codes[0]}, 200, nil)
	var boosted Account
	y.call("me", nil, 200, &boosted)
	if boosted.Seats != 7 || boosted.Slots != 3 {
		t.Fatal("role bonus")
	}
	admin.call("manage", Input{Action: "issue", Plan: "basic", Days: 7, Count: 1}, 200, &cards)
	admin.call("board", nil, 200, &boardView)
	admin.call("manage", Input{Action: "void", ID: boardView.Cards[0].ID}, 200, nil)
	y.call("redeem", Input{Code: cards.Codes[0]}, 422, nil)
	admin.call("manage", Input{Action: "edit", ID: u.ID, Plan: "basic", Seats: 1, Slots: 1, Features: 2, Parent: owner.ID, Days: 3}, 200, nil)
	b := sample()
	b.Name = "test2"
	x.call("update", Request{Revision: 1, Action: "profile", Profile: b}, 422, nil)
	x.call("update", Request{Revision: 1, Action: "import", Rows: []Profile{b}}, 422, nil)
	x.call("advice", Check{}, 403, nil)
	admin.call("manage", Input{Action: "renew", ID: u.ID, Days: -5}, 200, nil)
	x.call("update", Request{Revision: 1, Action: "start", IDs: []string{state.Profiles[0].ID}}, 403, nil)
	admin.call("manage", Input{Action: "enable", ID: v.ID, Enabled: false}, 200, nil)
	y.call("me", nil, 401, nil)
	agent.call("manage", Input{Action: "kick", ID: u.ID}, 200, nil)
	x.call("me", nil, 401, nil)
	admin.call("manage", Input{Action: "toggleAgents"}, 200, nil)
	agent.call("manage", Input{Action: "renew", ID: u.ID, Days: 5}, 403, nil)
	saved, e := c.backup(ctx)
	if e != nil {
		t.Fatal(e)
	}
	fn := filepath.Join(c.dir, "private", "backups", saved)
	if c.restore(ctx, fn) == nil {
		t.Fatal("restored over live data")
	}
	isolated := name + "_restore"
	if _, e = root.Exec(ctx, "create schema "+isolated); e != nil {
		t.Fatal(e)
	}
	defer root.Exec(ctx, "drop schema "+isolated+" cascade")
	cfg2 := root.Config().Copy()
	cfg2.ConnConfig.RuntimeParams["search_path"] = isolated
	db2, e := pgxpool.NewWithConfig(ctx, cfg2)
	if e != nil {
		t.Fatal(e)
	}
	defer db2.Close()
	if _, e = db2.Exec(ctx, schema); e != nil {
		t.Fatal(e)
	}
	restored := &Cloud{db: db2, dir: c.dir}
	if e = restored.restore(ctx, fn); e != nil {
		t.Fatal(e)
	}
	if p, e := restored.proxyRow(ctx, u.ID); e != nil || p.config.Password != proxyPass || !p.Enabled {
		t.Fatal("proxy backup restore")
	}
	var restoredState State
	var gameRaw []byte
	if e = db2.QueryRow(ctx, "select state from workspaces where owner=$1", v.ID).Scan(&gameRaw); e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(gameRaw, &restoredState); e != nil {
		t.Fatal(e)
	}
	a := restoredState.GameAccounts[0]
	if password, e := restored.openGamePassword(v.ID, a); e != nil || password != "Changed##2 " {
		t.Fatal("game password backup restore")
	}
	var users, sessions int
	if err = db2.QueryRow(ctx, "select (select count(*) from members),(select count(*) from sessions)").Scan(&users, &sessions); err != nil || users != 4 || sessions != 0 {
		t.Fatal("restore", users, sessions, err)
	}
	t.Log("tenant isolation, delegated limits, expiry, one-use redemption, revocation and restore verified", time.Now().Format("15:04"))
}

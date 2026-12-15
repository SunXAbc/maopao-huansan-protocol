package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/argon2"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type Cloud struct {
	db            *pgxpool.Pool
	dir, host     string
	publicHost    string
	mu            sync.Mutex
	failures      map[string][]time.Time
	probeOverride func(context.Context, proxyConfig) (string, error)
}
type Account struct {
	ID, Name, Role, Parent, Plan, PlanName, Note          string
	Seats, Slots, Features, Profiles, Running, Generation int
	Enabled, MustChange, Online, Agents                   bool
	Expires, Created                                      time.Time
	Login                                                 *time.Time
}
type Offer struct {
	ID, Title                    string
	Days, Seats, Slots, Features int
	Enabled                      bool
}
type Input struct {
	Action, ID, Name, Password, Previous, Code, Parent, Plan, Role, Note, Until string
	Enabled                                                                     bool
	Seats, Slots, Features, Days, Count, Bonus                                  int
	Names                                                                       []string
	Offer                                                                       Offer
}
type fault struct {
	code int
	msg  string
}

func (f fault) Error() string { return f.msg }
func reject(s string) error   { return fault{422, s} }

var denied = fault{403, "没有此项权限"}
var expired = fault{403, "授权已到期，请先续费"}
var unauth = fault{401, "请重新登录"}
var invalid = fault{401, "登录信息无效或账号不可用"}
var validName = regexp.MustCompile("^[a-zA-Z0-9_][a-zA-Z0-9_.-]{2,31}$")

const cookieName = "hc_cloud_v2"

var hashGate = make(chan struct{}, 2)

func derive(password string, salt []byte) []byte {
	hashGate <- struct{}{}
	defer func() { <-hashGate }()
	return argon2.IDKey([]byte(password), salt, 3, 64*1024, 1, 32)
}
func validatePassword(password string) error {
	if len(password) > 256 {
		return reject("密码过长，请缩短后再试")
	}
	if strings.TrimSpace(password) != password {
		return reject("密码首尾不能有空格")
	}
	var letter, digit bool
	for _, r := range password {
		if 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' {
			letter = true
		}
		if '0' <= r && r <= '9' {
			digit = true
		}
	}
	if utf8.RuneCountInString(password) < 8 || !letter || !digit {
		return reject("密码至少 8 位，需包含英文字母和数字")
	}
	return nil
}

func temporaryPassword() string {
	for {
		pw := rand.Text()[:18]
		if validatePassword(pw) == nil {
			return pw
		}
	}
}

func passwordHash(password string) (string, error) {
	if err := validatePassword(password); err != nil {
		return "", err
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	enc := base64.RawStdEncoding
	return "argon2id-v1$" + enc.EncodeToString(salt) + "$" + enc.EncodeToString(derive(password, salt)), nil
}
func matches(encoded, password string) bool {
	p := strings.Split(encoded, "$")
	if len(p) != 3 || p[0] != "argon2id-v1" || len(password) > 256 {
		return false
	}
	salt, _ := base64.RawStdEncoding.DecodeString(p[1])
	sum, _ := base64.RawStdEncoding.DecodeString(p[2])
	return len(salt) == 16 && len(sum) == 32 && subtle.ConstantTimeCompare(sum, derive(password, salt)) == 1
}
func emptyState(features int) State {
	c := defaults()
	if features&2 == 0 {
		c.Tasks = []string{}
	}
	return State{Template: c, Profiles: []Profile{}, Events: []Event{}}
}
func (u Account) active() bool { return u.Role == "admin" || u.Expires.After(time.Now()) }
func (u Account) manages() bool {
	return u.Role == "admin" || (u.Role == "agent" && u.Agents && u.active())
}
func (u Account) canManage(v Account) bool {
	return u.manages() && v.Role != "admin" && v.ID != u.ID && (u.Role == "admin" || (v.Role == "user" && v.Parent == u.ID))
}
func (u Account) allowTasks(c Config) bool {
	if u.Role == "admin" {
		return true
	}
	for i, k := range order {
		if c.selected(k) && u.Features&(1<<i) == 0 {
			return false
		}
	}
	return true
}

const selectAccount = "SELECT m.id,m.username,m.role,coalesce(m.parent,''),coalesce(m.plan_id,''),coalesce(p.title,''),m.note,m.seats,m.slots,m.features,w.profiles,w.running,m.generation,m.enabled,m.must_change,exists(select 1 from sessions s where s.owner=m.id and s.generation=m.generation and s.seen>now()-interval '90 seconds' and s.ttl>now()),o.agents,m.expires,m.created,m.last_login FROM members m JOIN workspaces w ON w.owner=m.id LEFT JOIN plans p ON p.id=m.plan_id CROSS JOIN system_options o WHERE NOT m.archived "

func userRow(r pgx.Row) (a Account, e error) {
	e = r.Scan(&a.ID, &a.Name, &a.Role, &a.Parent, &a.Plan, &a.PlanName, &a.Note, &a.Seats, &a.Slots, &a.Features, &a.Profiles, &a.Running, &a.Generation, &a.Enabled, &a.MustChange, &a.Online, &a.Agents, &a.Expires, &a.Created, &a.Login)
	return
}
func user(ctx context.Context, tx pgx.Tx, id string, lock bool) (Account, error) {
	q := selectAccount + " AND m.id=$1"
	if lock {
		q += " FOR UPDATE OF m"
	}
	a, e := userRow(tx.QueryRow(ctx, q, id))
	if errors.Is(e, pgx.ErrNoRows) {
		return a, denied
	}
	return a, e
}
func create(ctx context.Context, tx pgx.Tx, u Account, pw string) error {
	if !validName.MatchString(u.Name) {
		return reject("用户名用 3–32 位英文字母、数字、点、短横线或下划线")
	}
	hash, e := passwordHash(pw)
	if e != nil {
		return e
	}
	_, e = tx.Exec(ctx, "insert into members(id,username,password_hash,role,parent,plan_id,seats,slots,features,expires,note,must_change) values($1,$2,$3,$4,nullif($5,''),nullif($6,''),$7,$8,$9,$10,$11,$12)", u.ID, u.Name, hash, u.Role, u.Parent, u.Plan, u.Seats, u.Slots, u.Features, u.Expires, u.Note, u.MustChange)
	if e != nil {
		return e
	}
	raw, _ := json.Marshal(emptyState(u.Features))
	_, e = tx.Exec(ctx, "insert into workspaces(owner,state) values($1,$2)", u.ID, raw)
	return e
}
func (c *Cloud) blocked(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.failures == nil {
		c.failures = map[string][]time.Time{}
	}
	now := time.Now()
	for k, ts := range c.failures {
		for len(ts) > 0 && now.Sub(ts[0]) > time.Minute*3 {
			ts = ts[1:]
		}
		if len(ts) == 0 {
			delete(c.failures, k)
		} else {
			c.failures[k] = ts
		}
	}
	if len(c.failures) > 1024 || len(c.failures[key]) >= 6 {
		return true
	}
	c.failures[key] = append(c.failures[key], now)
	return false
}
func (c *Cloud) clear(key string) { c.mu.Lock(); defer c.mu.Unlock(); delete(c.failures, key) }
func adminAPI(r *http.Request) bool {
	return strings.HasPrefix(r.URL.Path, "/api/admin/")
}

func sessionScope(r *http.Request) (string, string) {
	name, root := cookieName, "/api/"
	if r.TLS != nil {
		name, root = "__Secure-huansan_cloud", publicAPI
	}
	if adminAPI(r) {
		// Existing administrator sessions remain usable at /admin until expiry.
		return name, root + "admin/"
	}
	return name + "_member", root
}
func sessionDigest(r *http.Request) []byte {
	name, _ := sessionScope(r)
	v, e := r.Cookie(name)
	if e != nil {
		return nil
	}
	return digest(v.Value)
}
func cookie(w http.ResponseWriter, r *http.Request, t string) {
	age := 12 * 3600
	if t == "" {
		age = -1
	}
	name, path := sessionScope(r)
	if adminAPI(r) {
		// Expire the wider cookie path used before the two portals were split.
		if _, err := r.Cookie(name); err == nil {
			http.SetCookie(w, &http.Cookie{Name: name, Path: strings.TrimSuffix(path, "admin/"), Secure: r.TLS != nil, MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		}
	}
	http.SetCookie(w, &http.Cookie{Name: name, Value: t, Path: path, Secure: r.TLS != nil, MaxAge: age, HttpOnly: true, SameSite: http.SameSiteStrictMode})
}
func authenticate(ctx context.Context, tx pgx.Tx, r *http.Request) (Account, error) {
	var id string
	var gen int
	key := sessionDigest(r)
	if key == nil {
		return Account{}, unauth
	}
	e := tx.QueryRow(ctx, "select owner,generation from sessions where digest=$1 and ttl>now()", key).Scan(&id, &gen)
	if errors.Is(e, pgx.ErrNoRows) {
		return Account{}, unauth
	}
	if e != nil {
		return Account{}, e
	}
	u, e := user(ctx, tx, id, r.Method == "POST")
	if e != nil || !u.Enabled || gen != u.Generation || (u.Role == "admin") != adminAPI(r) {
		return Account{}, unauth
	}
	if expected := r.Header.Get("X-Huansan-User"); expected != "" && expected != u.ID {
		return Account{}, fault{401, "本浏览器的登录账号已切换，请刷新页面"}
	}
	_, e = tx.Exec(ctx, "update sessions set seen=now() where digest=$1 and seen<now()-interval '25 seconds'", key)
	return u, e
}
func (c *Cloud) enter(ctx context.Context, tx pgx.Tx, action string, in Input, admin bool) (Account, string, error) {
	var u Account
	var err error
	k := "login:" + strings.ToLower(in.Name)
	if action == "setup" {
		k = "setup"
	}
	if c.blocked(k) {
		return u, "", fault{429, "操作过于频繁，请三分钟后再试"}
	}
	if action == "setup" {
		var value []byte
		if e := tx.QueryRow(ctx, "select digest from activation where id for update").Scan(&value); e != nil || subtle.ConstantTimeCompare(value, digest(strings.TrimSpace(in.Code))) != 1 {
			return u, "", reject("开通码无效或已使用")
		}
		u = Account{ID: rand.Text(), Name: in.Name, Role: "admin", Seats: 200, Slots: 200, Features: 511, Enabled: true, Expires: time.Now().AddDate(100, 0, 0)}
		if err = create(ctx, tx, u, in.Password); err != nil {
			return u, "", err
		}
		if _, err = tx.Exec(ctx, "delete from activation"); err != nil {
			return u, "", err
		}
		if err = audit(ctx, tx, u.ID, u.ID, "首次开通", "创建超级管理员"); err != nil {
			return u, "", err
		}
	} else {
		var id, hash string
		if !validName.MatchString(in.Name) {
			return u, "", invalid
		}
		err = tx.QueryRow(ctx, "select id,password_hash from members where lower(username)=lower($1) and not archived for update", in.Name).Scan(&id, &hash)
		if errors.Is(err, pgx.ErrNoRows) {
			derive("unavailable", make([]byte, 16))
			return u, "", invalid
		}
		if err != nil {
			return u, "", err
		}
		if !matches(hash, in.Password) {
			return u, "", invalid
		}
		u, err = user(ctx, tx, id, false)
		if err != nil || !u.Enabled || (u.Role == "admin") != admin {
			return u, "", invalid
		}
	}
	c.clear(k)
	token := rand.Text() + rand.Text()
	if _, err = tx.Exec(ctx, "delete from sessions where ttl<=now()"); err != nil {
		return u, "", err
	}
	if _, err = tx.Exec(ctx, "insert into sessions values($1,$2,now()+interval '12 hours',now(),$3)", digest(token), u.ID, u.Generation); err != nil {
		return u, "", err
	}
	if _, err = tx.Exec(ctx, "update members set last_login=now() where id=$1", u.ID); err != nil {
		return u, "", err
	}
	if err = audit(ctx, tx, u.ID, u.ID, "登录", "平台登录成功"); err != nil {
		return u, "", err
	}
	u, err = user(ctx, tx, u.ID, false)
	return u, token, err
}
func invalidate(ctx context.Context, tx pgx.Tx, id string) error {
	if _, e := tx.Exec(ctx, "update members set generation=generation+1 where id=$1", id); e != nil {
		return e
	}
	_, e := tx.Exec(ctx, "delete from sessions where owner=$1", id)
	return e
}
func (c *Cloud) change(ctx context.Context, tx pgx.Tx, u Account, in Input) error {
	k := "change:" + u.ID
	if c.blocked(k) {
		return fault{429, "请三分钟后再试"}
	}
	var hash string
	if e := tx.QueryRow(ctx, "select password_hash from members where id=$1", u.ID).Scan(&hash); e != nil {
		return e
	}
	if !matches(hash, in.Previous) {
		return reject("当前密码有误")
	}
	if in.Password == in.Previous {
		return reject("新密码不能与原密码相同")
	}
	h, e := passwordHash(in.Password)
	if e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "update members set password_hash=$1,must_change=false where id=$2", h, u.ID); e != nil {
		return e
	}
	if e = invalidate(ctx, tx, u.ID); e != nil {
		return e
	}
	c.clear(k)
	return audit(ctx, tx, u.ID, u.ID, "修改密码", "已退出所有设备")
}
func validGrant(seats, slots, mask int) bool {
	return between(seats, 1, 200) && between(slots, 1, seats) && between(mask, 0, 511)
}
func grantText(v Account) string {
	return fmt.Sprintf("角色 %d · 计划 %d · 到期 %s", v.Seats, v.Slots, v.Expires.In(cn).Format("2006-01-02"))
}

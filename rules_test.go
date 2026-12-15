package main

import (
	"errors"

	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func sample() Profile { return Profile{Name: "本地测试", Zone: "测试区", Position: 1, Level: 1} }
func TestCatalogue(t *testing.T) {
	if len(book.Quiz) != 26 || places[2] != "新手村" {
		t.Fatal("reference data")
	}
	for _, q := range book.Steps {
		if q.AnswerCount > len(q.Answers) {
			t.Fatal("answers")
		}
	}
	for _, c := range []struct{ l, start, end int }{{1, 0, 69}, {9, 0, 69}, {10, 72, 237}, {15, 238, 453}, {20, 454, 640}, {24, 0, 0}} {
		a, b := levelWindow(c.l)
		if a != c.start || b != c.end {
			t.Fatalf("level %d got %d %d", c.l, a, b)
		}
	}
	if grind(14) != nil || grind(15).Name != "亲卫兵" || grind(148).Name != "龙飞卫" {
		t.Fatal("grind routes")
	}
	if ringRoute("需要1个回春汤").Flow != 2005 {
		t.Fatal("ring rule")
	}
	if len(plan(sample(), defaults(), time.Now()).Steps) != 238 {
		t.Fatal("step range")
	}
}
func TestLimits(t *testing.T) {
	z, e := zones("一区，二区;一区、三区")
	if e != nil || len(z) != 3 {
		t.Fatal(z, e)
	}
	for _, s := range []string{"a,,b", "自动", ";"} {
		if _, e := zones(s); e == nil {
			t.Fatal(s)
		}
	}
	c := defaults()
	c.Message = strings.Repeat("界", 128)
	c.Item = "茶"
	c.Recipient = 1
	if c.validate() == nil {
		t.Fatal("long message")
	}
	c.Message = ""
	c.Quantity = 99
	if err := c.validate(); err != nil {
		t.Fatal(err)
	}
	c.Quantity = 100
	if c.validate() == nil {
		t.Fatal("quantity")
	}
	m := Member{Skill: [5]int{1, 3, 2, 5}, Times: [5]int{1, 0, 3, 2}}
	for i, w := range []int{1, 2, 2, 2, 5, 5, 0} {
		if m.skillAt(i) != w {
			t.Fatal(i)
		}
	}
	for _, tt := range []struct {
		n      int
		period string
	}{{539, "尚未开始"}, {540, "开放中"}, {779, "开放中"}, {780, "今日已结束"}} {
		p, w, d, stop := treasure(tt.n, 100, 1900, 0, 50000)
		if p != tt.period || w != 1900 || d != 0 || stop {
			t.Fatal(p, w, d, stop)
		}
	}
}
func TestSevenTasks(t *testing.T) {
	c := defaults()
	c.Tasks = order
	c.Map = 2
	c.Item = "物品"
	c.Recipient = 123
	c.GrindTarget = book.Grind[0].Target
	c.GrindMap = book.Grind[0].Map
	out := plan(sample(), c, time.Now())
	if len(out.Problems) != 0 {
		t.Fatal(out.Problems)
	}
	n := 0
	seen := ""
	for _, s := range out.Steps {
		if seen != s.Task {
			seen = s.Task
			if order[n] != s.Task {
				t.Fatal(s)
			}
			n++
		}
	}
	if n != 7 {
		t.Fatal(n)
	}
}
func TestProgressAndAtomicity(t *testing.T) {
	f := filepath.Join(t.TempDir(), "state.json")
	st, e := openStore(f)
	if e != nil {
		t.Fatal(e)
	}
	do := func(r Request) {
		r.Revision = st.state.Revision
		if _, e := st.transact(r); e != nil {
			t.Fatal(e)
		}
	}
	bad := sample()
	bad.Level = 0
	if _, e = st.transact(Request{Action: "import", Rows: []Profile{sample(), bad}}); e == nil || len(st.state.Profiles) > 0 {
		t.Fatal("partial import")
	}
	do(Request{Action: "profile", Profile: sample()})
	ids := []string{st.state.Profiles[0].ID}
	if _, e = st.transact(Request{IDs: ids, Action: "start"}); !errors.Is(e, errConflict) {
		t.Fatal("revision")
	}
	do(Request{Action: "start", IDs: ids})
	do(Request{Action: "next", IDs: ids, Number: 1})
	do(Request{Action: "pause", IDs: ids})
	if _, e = st.transact(Request{Revision: st.state.Revision, IDs: ids, Action: "next", Number: 1}); e == nil {
		t.Fatal("advanced while paused")
	}
	cfg := defaults()
	cfg.Target = 24
	do(Request{Action: "save", IDs: ids, Config: cfg})
	st, e = openStore(f)
	if e != nil {
		t.Fatal(e)
	}
	p := st.state.Profiles[0]
	if p.Run.Index != 1 || p.Run.State != "已暂停" || p.Settings.Target != 24 || p.Run.Snapshot.Target != 15 {
		t.Fatal("resume")
	}
	do(Request{Action: "resume", IDs: ids})
	do(Request{Action: "undo", IDs: ids})
	if st.state.Profiles[0].Run.Index != 0 {
		t.Fatal("undo")
	}
	do(Request{Action: "stop", IDs: ids})
	do(Request{Action: "remove", IDs: ids})
	if len(st.state.Profiles) > 0 {
		t.Fatal("remove")
	}
	if err := os.WriteFile(f, []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, e = openStore(f); e == nil {
		t.Fatal("corrupt file")
	}
}
func TestHTTP(t *testing.T) {
	st, _ := openStore(filepath.Join(t.TempDir(), "data.json"))
	_ = st
	h := (&Cloud{host: "127.0.0.1:18761"}).handler()
	for _, s := range []struct {
		host, path, method, origin string
		code                       int
	}{
		{"127.0.0.1:18761", "/", "GET", "", 200},
		{"localhost:18761", "/api/workspace", "GET", "", 403}, {"127.0.0.1:18761", "/api/update", "POST", "https://invalid.example", 403},
		{"127.0.0.1:18761", "/api/update", "POST", "", 403}, {"127.0.0.1:18761", "/state/workspace.json", "GET", "", 404},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(s.method, "http://"+s.host+s.path, nil)
		r.Header.Set("Origin", s.origin)
		h.ServeHTTP(w, r)
		if w.Code != s.code {
			t.Fatalf("%s: %d", s.path, w.Code)
		}
	}
}
func TestAdvice(t *testing.T) {
	c := Check{Level: 10, Points: 11, Member: Member{HP: 40, MP: 25}, HP: 30, HPMax: 100, MP: 40, MPMax: 100, Red: []int{20, 100, 80, 60}}
	a := evaluate(c)
	if a.Red != 80 || a.NeedMP || a.Strength != 9 || a.Constitution != 2 {
		t.Fatal(a)
	}
	if potion([]int{5, 10, 34, 25}, 35) != 34 {
		t.Fatal("choose largest available")
	}
	c.Level = 11
	if evaluate(c).Constitution != 0 {
		t.Fatal("attributes after level ten")
	}
}
func TestDesktopNavigation(t *testing.T) {
	st, _ := openStore(filepath.Join(t.TempDir(), "data.json"))
	_ = st
	h := (&Cloud{host: "127.0.0.1:18761"}).handler()
	for _, s := range []struct {
		uri  string
		want int
	}{{"http://127.0.0.1:18761/", 200}, {"http://127.0.0.1:18761/api/workspace", 403}, {"http://invalid.example/", 403}} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", s.uri, nil)
		r.Header.Set("Sec-Fetch-Site", "cross-site")
		r.Header.Set("Sec-Fetch-Mode", "navigate")
		h.ServeHTTP(w, r)
		if w.Code != s.want {
			t.Fatal(s.uri, w.Code)
		}
	}
}

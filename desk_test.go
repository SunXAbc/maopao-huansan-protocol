package main

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

func checkDesk(t *testing.T, owner, other *client) {
	var s, foreign State
	owner.call("workspace", nil, 200, &s)
	other.call("workspace", nil, 200, &foreign)
	failed := Request{Revision: s.Revision, Action: "importAccounts", Accounts: []GameAccountInput{{Login: "first", Password: "example1"}, {Login: "FIRST", Password: "example2"}}}
	owner.call("update", failed, 422, nil)
	failed.Accounts[1].Login = "wrong\tformat"
	owner.call("update", failed, 422, nil)
	owner.call("workspace", nil, 200, &s)
	if len(s.GameAccounts) != 0 {
		t.Fatal("partial import")
	}
	failed.Accounts[1].Login = "second"
	owner.call("update", failed, 200, &s)
	if len(s.GameAccounts) != 2 {
		t.Fatal("import")
	}
	owner.call("update", failed, 409, nil)
	a := s.GameAccounts[0]
	profile := sample()
	profile.AccountID = a.ID
	other.call("update", Request{Revision: foreign.Revision, Action: "profile", Profile: profile}, 422, nil)
	other.call("workspace", nil, 200, &foreign)
	if len(foreign.GameAccounts) != 0 {
		t.Fatal("account isolation")
	}
	owner.call("update", Request{Revision: s.Revision, Action: "profile", Profile: profile}, 200, &s)
	owner.call("update", Request{Revision: s.Revision, Action: "removeAccount", GameAccount: GameAccountInput{ID: a.ID}}, 422, nil)
	profile.Name = "second"
	owner.call("update", Request{Revision: s.Revision, Action: "profile", Profile: profile}, 422, nil)
	profile.Position = 2
	owner.call("update", Request{Revision: s.Revision, Action: "profile", Profile: profile}, 200, &s)
	cfg := s.Profiles[0].Settings
	cfg.Tasks = []string{"移动地图", "跑环"}
	cfg.Ordered = true
	req := Request{Action: "schedule", Revision: s.Revision, IDs: []string{s.Profiles[0].ID}, Config: cfg}
	owner.call("update", req, 422, nil)
	var intact State
	owner.call("workspace", nil, 200, &intact)
	if intact.Revision != s.Revision || intact.Profiles[0].Settings.Ordered {
		t.Fatal("incomplete plan should not persist")
	}
	req.Config.Map = 2
	owner.call("update", req, 200, &s)
	run := s.Profiles[0].Run
	if run == nil || len(run.Steps) != 2 || run.Steps[0].Task != "移动地图" || run.Steps[1].Task != "跑环" {
		t.Fatal("order")
	}
	req.Config.Ordered = false
	if plan(sample(), req.Config, time.Now()).Steps[0].Task != "跑环" {
		t.Fatal("legacy order")
	}
	owner.call("update", Request{Revision: s.Revision, Action: "next", IDs: req.IDs, Number: 1}, 200, &s)
	if s.Profiles[0].Map != 2 || s.Profiles[0].Run.Index != 1 {
		t.Fatal("step")
	}
	if enforce(State{}, Account{Features: 2, Expires: time.Now().Add(time.Hour)}, req) == nil {
		t.Fatal("unlicensed tasks")
	}
	if enforce(State{}, Account{Features: 2, Expires: time.Now().Add(time.Hour)}, failed) == nil {
		t.Fatal("unlicensed import")
	}
}

func TestLevelAwareTemplate(t *testing.T) {
	s := State{Template: defaults()}
	s.Template.Tasks = []string{"自动升级", "跑环"}
	s.Template.Start = 31
	for i, level := range []int{18, 24, 10} {
		p := sample()
		p.Level, p.Position = level, i+1
		if e := s.upsert(p); e != nil {
			t.Fatal(e)
		}
	}
	a, b, c := s.Profiles[0].Settings, s.Profiles[1].Settings, s.Profiles[2].Settings
	if a.Target != 24 || a.Start != 0 || len(b.Tasks) != 1 || b.Tasks[0] != "跑环" || c.Target != 15 || c.Start != 31 || c.Tasks[0] != "自动升级" || a.Tasks[0] != "自动升级" {
		t.Fatal("level selection altered another profile or the saved template")
	}
}

func TestSceneReader(t *testing.T) {
	var b bytes.Buffer
	n := func(v uint16) { binary.Write(&b, binary.BigEndian, v) }
	i := func(v uint32) { binary.Write(&b, binary.BigEndian, v) }
	text := func(v string) {
		b.WriteByte(byte(len(utf16.Encode([]rune(v))) * 2))
		for _, x := range utf16.Encode([]rune(v)) {
			n(x)
		}
	}
	i(1)
	n(0)
	b.WriteByte(0)
	text("样本")
	i(1400)
	i(0)
	i(0)
	n(18)
	i(42)
	i(17)
	i(100)
	i(50)
	text("武士")
	player := bytes.Clone(b.Bytes())
	b.Reset()
	n(2)
	n(0)
	text("新手村")
	n(8 | 512)
	for p := 0; p < 5; p++ {
		n(uint16(p))
		n(0)
		text("出口")
		n(0)
	}
	b.Write(make([]byte, 3))
	in := SceneData{Player: player, Scene: b.Bytes()}
	out, err := readScene(in)
	if err != nil || out.Job != "武士" || out.HP != 42 || out.Wallet != 1400 || out.Level != 18 || out.Place != "新手村" || len(out.Exits) != 4 || !strings.Contains(strings.Join(out.Facilities, ""), "官府") {
		t.Fatal("view", err)
	}
	for j := 1; j < len(in.Scene); j++ {
		if v, e := readScene(SceneData{Player: player, Scene: in.Scene[:j]}); e == nil || v.Level != 0 {
			t.Fatal("partial scene", j)
		}
	}
	if _, err = readScene(SceneData{Player: append(player, 0)}); err == nil {
		t.Fatal("unexpected tail")
	}
}

func TestResumeFromTaskNumber(t *testing.T) {
	p, c := sample(), defaults()
	p.Level, c.Target = 18, 24
	original := plan(p, c, time.Now())
	if len(original.Steps) < 2 || original.UpgradeEnd != len(book.Steps) {
		t.Fatal("route bounds")
	}
	c.Start = original.Steps[1].Source
	tail := plan(p, c, time.Now())
	if len(tail.Steps) != len(original.Steps)-1 || tail.Steps[0] != original.Steps[1] {
		t.Fatal("resume index")
	}
}

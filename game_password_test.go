package main

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func checkGamePasswords(t *testing.T, c *Cloud, owner, other *client) {
	t.Helper()
	var s State
	var me Account
	owner.call("me", nil, 200, &me)
	owner.call("workspace", nil, 200, &s)
	account := s.GameAccounts[0]
	var result GamePasswordView
	owner.call("game-password", struct{ ID string }{account.ID}, 200, &result)
	if result.Password != "example1" {
		t.Fatal("saved password roundtrip")
	}
	if !account.HasPassword || len(account.Sealed) != 0 {
		t.Fatal("workspace view exposed encrypted bytes")
	}
	other.call("game-password", struct{ ID string }{account.ID}, 404, nil)
	owner.call("game-password", nil, 403, nil)
	req := Request{Revision: s.Revision, Action: "gameAccount", GameAccount: GameAccountInput{ID: account.ID, Login: account.Login, Note: "test note"}}
	owner.call("update", req, 200, &s)
	owner.call("game-password", struct{ ID string }{account.ID}, 200, &result)
	if result.Password != "example1" {
		t.Fatal("note update lost saved password")
	}
	req.Revision = s.Revision
	req.GameAccount.Password = "Changed##2 "
	var response json.RawMessage
	owner.call("update", req, 200, &response)
	if bytes.Contains(response, []byte("Changed##2")) || bytes.Contains(response, []byte("Sealed")) || bytes.Contains(response, []byte("example1")) {
		t.Fatal("workspace response leaked secret")
	}
	if e := json.Unmarshal(response, &s); e != nil {
		t.Fatal(e)
	}
	var raw []byte
	if e := c.db.QueryRow(context.Background(), "select state from workspaces where owner=$1", me.ID).Scan(&raw); e != nil {
		t.Fatal(e)
	}
	if bytes.Contains(raw, []byte("Changed##2")) || bytes.Contains(raw, []byte("example1")) {
		t.Fatal("unencrypted persistence")
	}
	var stored State
	if e := json.Unmarshal(raw, &stored); e != nil {
		t.Fatal(e)
	}
	sealed := stored.GameAccounts[0]
	if len(sealed.Sealed) < 29 {
		t.Fatal("ciphertext missing")
	}
	plain, e := c.openGamePassword(me.ID, sealed)
	if e != nil || plain != "Changed##2 " {
		t.Fatal("password text changed")
	}
	if _, e = c.openGamePassword("other-owner", sealed); e == nil {
		t.Fatal("owner binding")
	}
	swapped := sealed
	swapped.ID = stored.GameAccounts[1].ID
	if _, e = c.openGamePassword(me.ID, swapped); e == nil {
		t.Fatal("account binding")
	}
	sealed.Sealed[len(sealed.Sealed)-1] ^= 1
	if _, e = c.openGamePassword(me.ID, sealed); e == nil {
		t.Fatal("tampered ciphertext")
	}
	req.Revision = s.Revision
	req.GameAccount.Password = "bad\npassword"
	owner.call("update", req, 422, nil)
	req.GameAccount.Password = ""
	req.GameAccount.ID = ""
	req.GameAccount.Login = "no-password"
	owner.call("update", req, 422, nil)
	// A later valid row must not allow partial persistence after a rejected batch.
	owner.call("update", Request{Revision: s.Revision, Action: "importAccounts", Accounts: []GameAccountInput{
		{Login: "valid-batch", Password: "self1"}, {Login: "invalid-batch"},
	}}, 422, nil)
	var unchanged State
	owner.call("workspace", nil, 200, &unchanged)
	if unchanged.Revision != s.Revision || len(unchanged.GameAccounts) != len(s.GameAccounts) {
		t.Fatal("failed batch persisted")
	}
}

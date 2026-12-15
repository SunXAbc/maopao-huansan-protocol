package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

func validGamePassword(p string) bool {
	return p != "" && utf8.ValidString(p) && validText(p, 127) && strings.IndexFunc(p, unicode.IsControl) < 0
}

func publicWorkspace(s State) State {
	s.GameAccounts = slices.Clone(s.GameAccounts)
	for i := range s.GameAccounts {
		a := &s.GameAccounts[i]
		a.HasPassword = len(a.Sealed) > 0
		a.Sealed = nil
	}
	return s
}

func (c *Cloud) gamePasswordAEAD(owner, account string, create bool) (cipher.AEAD, error) {
	key, e := c.rootKey(create)
	if e != nil {
		return nil, e
	}
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte("huansan/game-password/v1/" + owner + "/" + account))
	block, e := aes.NewCipher(mac.Sum(nil))
	if e != nil {
		return nil, e
	}
	return cipher.NewGCM(block)
}

func (c *Cloud) sealAccountChanges(owner string, r Request, s *State) error {
	rows := []GameAccountInput{r.GameAccount}
	if r.Action == "importAccounts" {
		rows = r.Accounts
	} else if r.Action != "gameAccount" {
		return nil
	}
	for _, row := range rows {
		if row.Password == "" {
			continue
		}
		i := slices.IndexFunc(s.GameAccounts, func(a GameAccount) bool { return strings.EqualFold(a.Login, strings.TrimSpace(row.Login)) })
		if i < 0 {
			return reject("账号记录已变化，请刷新后重试")
		}
		a := &s.GameAccounts[i]
		crypt, e := c.gamePasswordAEAD(owner, a.ID, true)
		if e != nil {
			return fault{503, "无法保存游戏密码，请检查服务目录密钥"}
		}
		nonce := make([]byte, crypt.NonceSize())
		if _, e = rand.Read(nonce); e != nil {
			return e
		}
		a.Sealed = crypt.Seal(nonce, nonce, []byte(row.Password), []byte(a.Login))
		a.HasPassword = true
	}
	return nil
}

func (c *Cloud) openGamePassword(owner string, a GameAccount) (string, error) {
	bad := fault{503, "无法读取游戏密码，请检查原有密钥或重新填写密码"}
	crypt, e := c.gamePasswordAEAD(owner, a.ID, false)
	if e != nil || len(a.Sealed) < crypt.NonceSize()+crypt.Overhead() {
		return "", bad
	}
	raw, e := crypt.Open(nil, a.Sealed[:crypt.NonceSize()], a.Sealed[crypt.NonceSize():], []byte(a.Login))
	if e != nil {
		return "", bad
	}
	return string(raw), nil
}

type GamePasswordView struct{ Password string }

func (c *Cloud) readGamePassword(ctx context.Context, tx pgx.Tx, owner, id string) (GamePasswordView, error) {
	var raw []byte
	var s State
	if e := tx.QueryRow(ctx, "select state from workspaces where owner=$1", owner).Scan(&raw); e != nil {
		return GamePasswordView{}, e
	}
	if e := json.Unmarshal(raw, &s); e != nil {
		return GamePasswordView{}, e
	}
	i := s.accountIndex(id)
	if i < 0 {
		return GamePasswordView{}, fault{404, "找不到该游戏账号"}
	}
	if len(s.GameAccounts[i].Sealed) == 0 {
		return GamePasswordView{}, reject("该账号尚未保存密码")
	}
	plain, e := c.openGamePassword(owner, s.GameAccounts[i])
	return GamePasswordView{Password: plain}, e
}

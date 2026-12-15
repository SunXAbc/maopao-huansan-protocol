package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Workspace persistence contains encrypted passwords only. Views strip Sealed.
type GameAccount struct {
	ID, Login, Note string
	HasPassword     bool
	Sealed          []byte `json:",omitempty"`
}
type GameAccountInput struct {
	ID, Login, Note, Password string
}

var gameLogin = regexp.MustCompile("^[a-zA-Z0-9_@.+\\x{3400}-\\x{9fff}-]+$")

func (s *State) accountIndex(id string) int {
	return slices.IndexFunc(s.GameAccounts, func(a GameAccount) bool { return a.ID == id })
}

func (s *State) editAccounts(r Request) error {
	if r.Action == "removeAccount" {
		id := r.GameAccount.ID
		i := s.accountIndex(id)
		if i < 0 {
			return errors.New("找不到该游戏账号")
		}
		if slices.ContainsFunc(s.Profiles, func(p Profile) bool { return p.AccountID == id }) {
			return errors.New("请先解绑该账号下的角色，角色资料和计划将保留")
		}
		s.GameAccounts = slices.Delete(s.GameAccounts, i, i+1)
		s.event("账号管理", "移除账号", "已移除一个冒泡账号")
		return nil
	}
	rows := []GameAccountInput{r.GameAccount}
	batch := r.Action == "importAccounts"
	if batch {
		rows = r.Accounts
	}
	if len(rows) == 0 || len(rows) > 200 {
		return errors.New("每次可导入 1 至 200 个账号")
	}
	accounts := slices.Clone(s.GameAccounts)
	seen := map[string]string{}
	for _, a := range accounts {
		seen[strings.ToLower(a.Login)] = a.ID
	}
	for n, a := range rows {
		a.Login = strings.TrimSpace(a.Login)
		a.Note = strings.TrimSpace(a.Note)
		if !gameLogin.MatchString(a.Login) || len(a.Login) > 128 || !validText(a.Login, 64) || !validText(a.Note, 80) {
			return fmt.Errorf("第 %d 行账号格式有误，备注最多 80 字", n+1)
		}
		if a.Password != "" && !validGamePassword(a.Password) {
			return fmt.Errorf("第 %d 行密码须为 1–127 个字符，不能含换行或控制字符", n+1)
		}
		if id, ok := seen[strings.ToLower(a.Login)]; ok && id != a.ID {
			return fmt.Errorf("第 %d 行账号已存在，未导入任何更改", n+1)
		}
		if a.ID != "" {
			i := s.accountIndex(a.ID)
			if batch || i < 0 {
				return errors.New("找不到该游戏账号")
			}
			if a.Login != accounts[i].Login && slices.ContainsFunc(s.Profiles, func(p Profile) bool { return p.AccountID == a.ID }) {
				return errors.New("账号已关联角色，解绑后才可更改账号名")
			}
			if (len(accounts[i].Sealed) == 0 || a.Login != accounts[i].Login) && a.Password == "" {
				return fmt.Errorf("第 %d 行请填写游戏密码", n+1)
			}
			accounts[i].Login, accounts[i].Note = a.Login, a.Note
		} else {
			if len(accounts) >= 200 {
				return errors.New("最多保存 200 个游戏账号")
			}
			a.ID = rand.Text()
			if a.Password == "" {
				return fmt.Errorf("第 %d 行请填写游戏密码", n+1)
			}
			accounts = append(accounts, GameAccount{ID: a.ID, Login: a.Login, Note: a.Note})
		}
		seen[strings.ToLower(a.Login)] = a.ID
	}
	s.GameAccounts = accounts
	s.event("账号管理", "保存账号", fmt.Sprintf("已保存 %d 个冒泡账号", len(rows)))
	return nil
}

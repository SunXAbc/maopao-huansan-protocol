package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

type Profile struct {
	AccountID                                         string
	ID, Name, Zone, Job                               string
	Position, Level, Map, Stamina, Wallet, Bank, Uses int
	Settings                                          Config
	Run                                               *Run
}
type Run struct {
	State       string
	Snapshot    Config
	Steps       []Step
	Index, Done int
	Started     string
}
type Event struct{ Time, Profile, Action, Text string }
type State struct {
	Revision     int
	GameAccounts []GameAccount
	Profiles     []Profile
	Events       []Event
	Template     Config
}
type Request struct {
	GameAccount   GameAccountInput
	Accounts      []GameAccountInput
	Revision      int
	Action        string
	IDs           []string
	Profile       Profile
	Rows          []Profile
	Config        Config
	Number, Level int
}

func (p Profile) valid() bool {
	return strings.TrimSpace(p.Name) != "" && validText(p.Name, 48) && validText(p.Zone, 95) && validText(p.Job, 24) && between(p.Level, 1, 65535) && between(p.Map, 0, 65535) && between(p.Position, 1, 10) && between(p.Stamina, 0, 1000000) && between(p.Wallet, 0, 2147483647) && between(p.Bank, 0, 2147483647) && between(p.Uses, 0, 1000000)
}
func (s *State) index(id string) int {
	return slices.IndexFunc(s.Profiles, func(p Profile) bool { return p.ID == id })
}
func (s *State) event(name, action, text string) {
	e := Event{time.Now().In(cn).Format("2006-01-02 15:04:05"), name, action, text}
	s.Events = append([]Event{e}, s.Events...)
	if len(s.Events) > 500 {
		s.Events = s.Events[:500]
	}
}
func (s *State) upsert(p Profile) error {
	p.Name, p.Zone, p.Job = strings.TrimSpace(p.Name), strings.TrimSpace(p.Zone), strings.TrimSpace(p.Job)
	if !p.valid() {
		return errors.New("请核对角色名、区服、等级、角色位与数值范围")
	}
	if p.AccountID != "" && s.accountIndex(p.AccountID) < 0 {
		return errors.New("请选择自己的游戏账号")
	}
	for _, q := range s.Profiles {
		if p.AccountID != "" && p.AccountID == q.AccountID && p.ID != q.ID && p.Zone == q.Zone && p.Position == q.Position {
			return errors.New("该账号在此区服的角色位已使用，请更换角色位")
		}
		if p.Name == q.Name && p.Zone == q.Zone && p.Position == q.Position && p.ID != q.ID {
			return fmt.Errorf("角色 %s 在该区服和角色位已存在", p.Name)
		}
	}
	if p.ID == "" {
		if len(s.Profiles) >= 200 {
			return errors.New("角色档案上限为 200")
		}
		p.ID = rand.Text()
		p.Settings = s.Template
		if slices.Contains(p.Settings.Tasks, "自动升级") && p.Settings.Target <= p.Level {
			p.Settings.Start = 0
			if p.Level >= 24 {
				p.Settings.Tasks = slices.DeleteFunc(slices.Clone(p.Settings.Tasks), func(k string) bool { return k == "自动升级" })
			} else {
				for _, goal := range []int{3, 10, 15, 24} {
					if goal > p.Level {
						p.Settings.Target = goal
						break
					}
				}
			}
		}
		p.Run = nil
		s.Profiles = append(s.Profiles, p)
		s.event(p.Name, "新建", "已创建角色档案")
	} else {
		i := s.index(p.ID)
		if i < 0 {
			return errors.New("档案不存在")
		}
		old := s.Profiles[i]
		if old.Run != nil && old.Run.State != "已完成" && (old.Zone != p.Zone || old.Name != p.Name || old.Position != p.Position || old.AccountID != p.AccountID) {
			return errors.New("请先结束原计划再更换角色")
		}
		p.Settings = old.Settings
		p.Run = old.Run
		s.Profiles[i] = p
		s.event(p.Name, "修改", "已更新角色资料")
	}
	return nil
}
func (s *State) apply(r Request) error {
	switch r.Action {
	case "gameAccount", "importAccounts", "removeAccount":
		return s.editAccounts(r)
	case "schedule":
		if len(r.IDs) != 1 {
			return errors.New("请先选择一个角色")
		}
		// Both updates belong to the same workspace revision and database transaction.
		if err := s.apply(Request{Action: "save", IDs: r.IDs, Config: r.Config}); err != nil {
			return err
		}
		return s.apply(Request{Action: "start", IDs: r.IDs})
	case "profile":
		return s.upsert(r.Profile)
	case "import":
		if len(r.Rows) < 1 || len(r.Rows) > 200 {
			return errors.New("每次可导入 1 至 200 行")
		}
		for _, p := range r.Rows {
			p.ID = ""
			if e := s.upsert(p); e != nil {
				return e
			}
		}
		return nil
	case "template":
		if e := r.Config.validate(); e != nil {
			return e
		}
		s.Template = r.Config
		s.event("全部", "模板", "新建档案将使用当前配置")
		return nil
	}
	if len(r.IDs) == 0 {
		return errors.New("请选择角色")
	}
	if (r.Action == "next" || r.Action == "undo") && len(r.IDs) != 1 {
		return errors.New("一次只能确认一个角色的进度")
	}
	for n, id := range r.IDs {
		i := s.index(id)
		if i < 0 || slices.Contains(r.IDs[:n], id) {
			return errors.New("找不到角色或重复选择")
		}
		p := &s.Profiles[i]
		run := p.Run
		switch r.Action {
		case "remove":
			if run != nil && run.State != "已完成" {
				return errors.New("请先结束进行中的计划")
			}
			s.event(p.Name, "移除", "已移除角色档案")
			s.Profiles = slices.Delete(s.Profiles, i, i+1)
		case "save":
			if e := r.Config.validate(); e != nil {
				return e
			}
			p.Settings = r.Config
			s.event(p.Name, "保存", "配置已保存，下一次生成计划时应用")
		case "start":
			if run != nil && run.State != "已完成" {
				return fmt.Errorf("%s 已有计划，请先结束", p.Name)
			}
			info := plan(*p, p.Settings, time.Now())
			if len(info.Problems) > 0 {
				return fmt.Errorf("%s · %s", p.Name, strings.Join(info.Problems, "，"))
			}
			p.Run = &Run{State: "进行中", Snapshot: p.Settings, Steps: info.Steps, Started: time.Now().In(cn).Format("01-02 15:04")}
			s.event(p.Name, "生成", fmt.Sprintf("生成了 %d 个待确认步骤", len(info.Steps)))
		case "pause":
			if run == nil || run.State != "进行中" {
				return errors.New("没有进行中的计划")
			}
			run.State = "已暂停"
			s.event(p.Name, "暂停", "保留当前进度")
		case "resume":
			if run == nil || run.State != "已暂停" {
				return errors.New("没有暂停的计划")
			}
			run.State = "进行中"
			s.event(p.Name, "继续", "从已有进度继续")
		case "stop":
			if run == nil {
				return errors.New("当前没有计划")
			}
			p.Run = nil
			s.event(p.Name, "结束", "已结束本次计划")
		case "next":
			if run == nil || run.State != "进行中" || run.Index >= len(run.Steps) {
				return errors.New("请先开始或继续计划")
			}
			step := run.Steps[run.Index]
			if r.Level != 0 {
				if !between(r.Level, p.Level, 65535) {
					return errors.New("核对等级不能低于原档案等级")
				}
				p.Level = r.Level
			}
			if step.Require > p.Level {
				return fmt.Errorf("请先核对实际等级，至少达到 %d 级", step.Require)
			}
			if !between(r.Number, 1, step.Count-run.Done) {
				return errors.New("确认数超出本步剩余数量")
			}
			run.Done += r.Number
			s.event(p.Name, "确认", fmt.Sprintf("%s · %d/%d", step.Title, run.Done, step.Count))
			if run.Done == step.Count {
				if step.Task == "移动地图" || (step.Source > 0 && book.Steps[step.Source-1].Kind == "Move") {
					p.Map = step.Map
				}
				run.Index++
				run.Done = 0
			}
			if run.Index >= len(run.Steps) {
				run.State = "已完成"
				s.event(p.Name, "完成", "全部步骤已人工确认")
			}
		case "undo":
			if run == nil || run.State == "已暂停" || run.Index == 0 && run.Done == 0 {
				return errors.New("没有可以回退的步骤")
			}
			if run.Done > 0 {
				run.Done = 0
			} else {
				run.Index--
			}
			run.State = "进行中"
			s.event(p.Name, "回退", "已回退步骤，档案资料保持不变")
		default:
			return errors.New("未知操作")
		}
	}
	return nil
}

var errConflict = errors.New("另一个页面已更新数据，请刷新后再试")

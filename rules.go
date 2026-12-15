package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
)

//go:embed data/catalog.json
var catalogBytes []byte

type MapEntry struct {
	ID   int
	Name string
}
type GrindRoute struct {
	Level, Map, Target int
	Match              bool
	Place, Name        string
}
type RingRoute struct {
	Name                               string
	Flow, Map, Target, Limit, Tier, MP int
}
type Upgrade struct {
	Kind, Name                                                                                string
	Map, Target, Count, Light, AnswerCount, Required, Max, Slot, Row, HeroSkill, PartnerSkill int
	Force                                                                                     bool
	Answers, Alternatives, HP                                                                 []int
}
type Catalog struct {
	Maps  []MapEntry
	Steps []Upgrade
	Grind []GrindRoute
	Rings []RingRoute
	Quiz  []struct{ Question, Answer string }
}

var book Catalog
var places = map[int]string{}

func init() {
	if err := json.Unmarshal(catalogBytes, &book); err != nil {
		panic(err)
	}
	if len(book.Maps) != 906 || len(book.Steps) != 641 || len(book.Grind) != 56 || len(book.Rings) != 92 {
		panic("资料库不完整")
	}
	for _, m := range book.Maps {
		places[m.ID] = m.Name
	}
}

var order = []string{"挤区", "自动升级", "跑环", "挖宝", "刷怪", "移动地图", "邮寄"}

type Member struct {
	HP, MP int
	Skill  [5]int
	Times  [5]int
}
type Config struct {
	Ordered                                                                                                                                                                 bool
	Tasks                                                                                                                                                                   []string
	Zones                                                                                                                                                                   string
	Interval, RetryMin, RetryMax, Target, Master, Start, Map, GrindTarget, GrindMap, GrindCount, Reserve, Tier, Rings, DigMap, DigCount, Silver, Recipient, Quantity, Delay int
	RingHint, Item, Message                                                                                                                                                 string
	Prices                                                                                                                                                                  [4]int
	Members                                                                                                                                                                 [4]Member
}

func defaults() Config {
	c := Config{Tasks: []string{"自动升级"}, Interval: 1000, RetryMin: 120, RetryMax: 300, Target: 15, Reserve: 3, Rings: 10, Tier: 1, DigMap: 600, DigCount: 200, Silver: 50000, Quantity: 1, Delay: 1000}
	for i := range c.Members {
		c.Members[i] = Member{HP: 40, MP: 25}
	}
	return c
}
func validText(s string, max int) bool {
	return len(utf16.Encode([]rune(s))) <= max && strings.IndexFunc(s, unicode.IsControl) < 0
}
func zones(s string) ([]string, error) {
	if !validText(s, 4096) {
		return nil, errors.New("区服列表过长或有无效字符")
	}
	s = strings.NewReplacer("，", ",", ";", ",", "；", ",", "、", ",").Replace(s)
	var z []string
	for _, v := range strings.Split(s, ",") {
		v = strings.TrimSpace(v)
		if v == "" || v == "自动" || !validText(v, 95) || len(z) >= 60 {
			return nil, errors.New("请填写明确的区服，最多 60 个，逗号之间不可留空")
		}
		if !slices.Contains(z, v) {
			z = append(z, v)
		}
	}
	return z, nil
}
func between(n, a, b int) bool { return n >= a && n <= b }
func (c Config) validate() error {
	for i, k := range c.Tasks {
		if !slices.Contains(order, k) || slices.Contains(c.Tasks[:i], k) {
			return errors.New("任务类型无效或重复")
		}
	}
	if c.Zones != "" {
		if _, err := zones(c.Zones); err != nil {
			return err
		}
	}
	if !between(c.Interval, 200, 60000) || !between(c.RetryMin, 1, 86400) || !between(c.RetryMax, c.RetryMin, 86400) {
		return errors.New("请核对挤区间隔及重试范围")
	}
	if !slices.Contains([]int{3, 10, 15, 24}, c.Target) || !between(c.Master, 0, 2147483647) || !between(c.Start, 0, len(book.Steps)) {
		return errors.New("升级等级、师父 ID 或起点不合法")
	}
	if !between(c.Delay, 500, 5000) || !between(c.Reserve, 0, 1000000) || !between(c.GrindCount, 0, 10000) {
		return errors.New("请检查任务间隔、体力和刷怪次数")
	}
	if c.GrindTarget != 0 || c.GrindMap != 0 {
		if !slices.ContainsFunc(book.Grind, func(g GrindRoute) bool { return g.Map == c.GrindMap && g.Target == c.GrindTarget }) {
			return errors.New("没有对应的刷怪路线")
		}
	}
	if !between(c.DigMap, 1, 65535) || !between(c.Map, 0, 65535) || !between(c.Silver, 0, 100000000) || !between(c.DigCount, 1, 200) {
		return errors.New("地图编号、挖宝次数或金额超出范围")
	}
	if !between(c.Tier, 1, 3) || !between(c.Rings, 1, 10000) || !validText(c.RingHint, 240) {
		return errors.New("跑环阶段或次数超出范围")
	}
	for _, n := range c.Prices {
		if !between(n, 0, 100000000) {
			return errors.New("跑环限价无效")
		}
	}
	if c.Recipient != 0 || c.Item != "" || c.Message != "" {
		if !between(c.Recipient, 1, 2147483647) || !between(c.Quantity, 1, 99) || c.Item == "" || !validText(c.Item, 63) || strings.TrimSpace(c.Item) != c.Item || !validText(c.Message, 127) {
			return errors.New("请填写收件角色 ID、完整物品名、1 至 99 件物品和不超过 127 个字符的单行附言")
		}
	}
	for _, m := range c.Members {
		if !between(m.HP, 0, 100) || !between(m.MP, 0, 100) {
			return errors.New("回血与回蓝阈值须在 0 至 100 之间")
		}
		for i, s := range m.Skill {
			if !between(s, 0, 5) || !between(m.Times[i], 0, 999) {
				return errors.New("技能位置或出招次数无效")
			}
		}
	}
	return nil
}

// Skill slots are one-based. A zero position means a normal attack.
func (m Member) skillAt(done int) int {
	for i, n := range m.Times {
		if done < n {
			return m.Skill[i]
		}
		done -= n
	}
	return 0
}
func grind(level int) *GrindRoute {
	if level < 15 || level > 65535 {
		return nil
	}
	if level >= 148 {
		return &book.Grind[len(book.Grind)-1]
	}
	for i := len(book.Grind) - 1; i >= 0; i-- {
		r := &book.Grind[i]
		if r.Match && r.Level-level <= 5 && r.Level-level > -10 {
			return r
		}
	}
	return nil
}
func ringRoute(s string) *RingRoute {
	for i, r := range book.Rings {
		if r.Name != "%name" && strings.Contains(s, r.Name) {
			return &book.Rings[i]
		}
	}
	return nil
}
func levelWindow(level int) (int, int) {
	if level < 1 || level >= 24 {
		return 0, 0
	}
	if level < 10 {
		return 0, 69
	}
	start := 69
	for i := 69; i < len(book.Steps); i++ {
		s := book.Steps[i]
		if s.Kind == "Gate" {
			if s.Required > level {
				return start, i
			}
			start = i
		}
	}
	return start, len(book.Steps)
}
func mapName(n int) string {
	if n == 0 {
		return ""
	}
	if places[n] == "" {
		return fmt.Sprintf("地图 #%d", n)
	}
	return fmt.Sprintf("%s · #%d", places[n], n)
}
func treasure(minute, wallet, bank, uses, target int) (string, int, int, bool) {
	period := "尚未开始"
	if minute >= 780 {
		period = "今日已结束"
	} else if minute >= 540 {
		period = "开放中"
	}
	return period, min(max(target-wallet, 0), bank), max(wallet-50000, 0), wallet < 10000 && bank == 0 && uses == 0
}
func (c Config) selected(t string) bool { return slices.Contains(c.Tasks, t) }

type Step struct {
	Task, Title, Detail         string
	Map, Source, Count, Require int
}
type Info struct {
	Recommendation      *GrindRoute
	Route               *RingRoute
	Window              [2]int
	UpgradeEnd          int
	Period              string
	Withdrawal, Deposit int
	OutOfFunds          bool
	Skills              [4][10]int
	Steps               []Step
	Problems            []string
}

var cn = time.FixedZone("UTC+8", 8*3600)

func plan(a Profile, c Config, now time.Time) Info {
	x := Info{Recommendation: grind(a.Level), Route: ringRoute(c.RingHint), Steps: []Step{}, Problems: []string{}}
	start, end := levelWindow(a.Level)
	if end > 0 {
		x.Window = [2]int{start + 1, end}
	}
	t := now.In(cn)
	x.Period, x.Withdrawal, x.Deposit, x.OutOfFunds = treasure(t.Hour()*60+t.Minute(), a.Wallet, a.Bank, a.Uses, c.Silver)
	for i, m := range c.Members {
		for j := range x.Skills[i] {
			x.Skills[i][j] = m.skillAt(j)
		}
	}
	issue := func(s string) { x.Problems = append(x.Problems, s) }
	if err := c.validate(); err != nil {
		issue(err.Error())
		return x
	}
	if len(c.Tasks) == 0 {
		issue("请至少选择一个任务")
	}
	sequence := order
	if c.Ordered {
		sequence = c.Tasks
	}
	for _, task := range sequence {
		if !c.selected(task) {
			continue
		}
		add := func(title, desc string, mp, count int) {
			x.Steps = append(x.Steps, Step{Task: task, Title: title, Detail: desc, Map: mp, Count: count})
		}
		switch task {
		case "挤区":
			z, err := zones(first(c.Zones, a.Zone))
			if err != nil {
				issue(err.Error())
				continue
			}
			add("确认区服 · "+strings.Join(z, "、"), fmt.Sprintf("角色位 %d · 请求间隔 %d 毫秒 · 等待 %d–%d 秒", a.Position, c.Interval, c.RetryMin, c.RetryMax), 0, 1)
		case "自动升级":
			if a.Level >= c.Target {
				continue
			}
			if c.Target == 3 {
				add("核对达到 3 级", "按游戏中实际等级记录，达到后再确认", 0, 1)
				x.Steps[len(x.Steps)-1].Require = 3
			} else {
				if c.Start > 0 {
					start = c.Start - 1
				}
				stop := 69
				if c.Target > 10 {
					for i := 69; i < len(book.Steps); i++ {
						q := book.Steps[i]
						if q.Kind == "Gate" && q.Required >= c.Target {
							stop = i + 1
							break
						}
					}
				}
				x.UpgradeEnd = stop
				if start >= stop {
					issue("指定起点已超过停止等级对应的任务段")
					continue
				}
				kinds := map[string]string{"Talk": "对话", "Fight": "战斗", "Move": "移动", "Equip": "装备", "Gate": "等级", "Restore": "恢复", "Stamina": "体力"}
				for i := start; i < stop; i++ {
					q := book.Steps[i]
					if q.Max > 0 && a.Level >= q.Max {
						continue
					}
					text := kinds[q.Kind] + " · " + q.Name
					desc := "原路线第 " + strconv.Itoa(i+1) + " 步"
					if q.Target > 0 {
						desc += fmt.Sprintf(" · 目标 #%d", q.Target)
					}
					if q.AnswerCount > 0 {
						desc += fmt.Sprintf(" · 选项 %v", q.Answers[:min(q.AnswerCount, len(q.Answers))])
					}
					if q.Light > 0 {
						desc += fmt.Sprintf(" · 留意 NPC #%d 的任务标记", q.Light)
					}
					if q.Max > 0 {
						desc += fmt.Sprintf(" · %d 级前有效", q.Max)
					}
					g := 0
					if q.Kind == "Gate" {
						g = q.Required
					}
					x.Steps = append(x.Steps, Step{task, text, desc, q.Map, i + 1, max(1, q.Count), g})
				}
				if c.Target == 10 {
					x.Steps = append(x.Steps, Step{Task: task, Title: "核对达到 10 级", Count: 1, Require: 10})
				}
			}
			if c.Master > 0 {
				add(fmt.Sprintf("确认师父 #%d", c.Master), "仅在游戏内确认拜师结果后勾选", 0, 1)
			}
		case "跑环":
			name, mp := "核对委托内容", 0
			if r := x.Route; r != nil {
				name = r.Name
				mp = r.Map
			} else if c.RingHint != "" {
				name = c.RingHint
			}
			add(name, fmt.Sprintf("第 %d 阶段 · 每完成一环记录一次", c.Tier), mp, c.Rings)
		case "挖宝":
			add("挖宝进度", "北京时间 09:00–13:00 · 目标随身银两 "+strconv.Itoa(c.Silver), c.DigMap, c.DigCount)
		case "刷怪":
			r := x.Recommendation
			if c.GrindTarget != 0 {
				for i, g := range book.Grind {
					if g.Target == c.GrindTarget && g.Map == c.GrindMap {
						r = &book.Grind[i]
						break
					}
				}
			}
			if r == nil {
				issue("当前等级没有匹配路线，请手动选择刷怪目标")
				continue
			}
			desc := fmt.Sprintf("目标 #%d · 保留 %d 点体力", r.Target, c.Reserve)
			if c.GrindCount == 0 {
				desc += " · 按体力结束，结束时确认整项"
			}
			add(r.Name, desc, r.Map, max(1, c.GrindCount))
		case "移动地图":
			if c.Map == 0 {
				issue("请先选择要移动的地图")
				continue
			}
			add("前往"+mapName(c.Map), "到达后确认", c.Map, 1)
		case "邮寄":
			if c.Recipient == 0 || c.Item == "" {
				issue("请先填写收件人和附件")
				continue
			}
			add(fmt.Sprintf("核对寄给 #%d 的附件", c.Recipient), fmt.Sprintf("%s × %d · %s", c.Item, c.Quantity, c.Message), 0, 1)
		}
	}
	if len(x.Steps) == 0 && len(x.Problems) == 0 {
		issue("已达到目标等级，没有待办步骤")
	}
	return x
}
func first(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

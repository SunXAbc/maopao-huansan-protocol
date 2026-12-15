package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"github.com/jackc/pgx/v5"
	"strings"
	"time"
)

type Card struct {
	ID, Suffix, Batch, Title, Who string
	Days, Seats, Slots, Bonus     int
	Revoked                       bool
	Issued                        time.Time
	Used                          *time.Time
}
type Audit struct {
	At                         time.Time
	Actor, Who, Action, Detail string
}
type Board struct {
	Users  []Account
	Offers []Offer
	Cards  []Card
	Events []Audit
	Agents bool
	Now    time.Time
}

func board(ctx context.Context, tx pgx.Tx, u Account) (Board, error) {
	b := Board{Users: []Account{}, Offers: []Offer{}, Cards: []Card{}, Events: []Audit{}, Agents: u.Agents, Now: time.Now()}
	admin := u.Role == "admin"
	if u.manages() {
		rows, e := tx.Query(ctx, selectAccount+" AND ($1 OR (m.parent=$2 and m.role='user')) order by m.created desc", admin, u.ID)
		if e != nil {
			return b, e
		}
		for rows.Next() {
			v, e := userRow(rows)
			if e != nil {
				return b, e
			}
			b.Users = append(b.Users, v)
		}
		if rows.Err() != nil {
			return b, rows.Err()
		}
		rows, e = tx.Query(ctx, "select id,title,days,seats,slots,features,enabled from plans order by seats,days,title")
		if e != nil {
			return b, e
		}
		for rows.Next() {
			var p Offer
			if e = rows.Scan(&p.ID, &p.Title, &p.Days, &p.Seats, &p.Slots, &p.Features, &p.Enabled); e != nil {
				return b, e
			}
			if admin || p.Enabled && p.Seats <= u.Seats && p.Slots <= u.Slots && p.Features & ^u.Features == 0 {
				b.Offers = append(b.Offers, p)
			}
		}
		if rows.Err() != nil {
			return b, rows.Err()
		}
	}
	rows, e := tx.Query(ctx, "select c.id,c.suffix,c.batch,c.title,coalesce(m.username,''),c.days,c.seats,c.slots,c.bonus,c.revoked,c.issued,c.used from cards c left join members m on m.id=c.redeemed_by where $1 or c.redeemed_by=$2 order by c.issued desc limit 2000", admin, u.ID)
	if e != nil {
		return b, e
	}
	for rows.Next() {
		var k Card
		if e = rows.Scan(&k.ID, &k.Suffix, &k.Batch, &k.Title, &k.Who, &k.Days, &k.Seats, &k.Slots, &k.Bonus, &k.Revoked, &k.Issued, &k.Used); e != nil {
			return b, e
		}
		b.Cards = append(b.Cards, k)
	}
	if rows.Err() != nil {
		return b, rows.Err()
	}
	rows, e = tx.Query(ctx, "select a.at,coalesce(m.username,'系统'),coalesce(t.username,''),a.action,a.detail from audit a left join members m on m.id=a.actor left join members t on t.id=a.subject where $1 or a.actor=$2 or (a.subject=$2 and a.action in ('开通','修改授权','续期','重置密码')) order by a.at desc limit 300", admin, u.ID)
	if e != nil {
		return b, e
	}
	for rows.Next() {
		var v Audit
		if e = rows.Scan(&v.At, &v.Actor, &v.Who, &v.Action, &v.Detail); e != nil {
			return b, e
		}
		b.Events = append(b.Events, v)
	}
	return b, rows.Err()
}
func lookup(ctx context.Context, tx pgx.Tx, id string) (Offer, error) {
	var p Offer
	e := tx.QueryRow(ctx, "select id,title,days,seats,slots,features,enabled from plans where id=$1 and enabled", id).Scan(&p.ID, &p.Title, &p.Days, &p.Seats, &p.Slots, &p.Features, &p.Enabled)
	if e != nil {
		return p, reject("套餐不存在或已停用")
	}
	return p, nil
}
func grant(ctx context.Context, tx pgx.Tx, actor Account, v *Account, in Input) error {
	p, e := lookup(ctx, tx, in.Plan)
	if e != nil {
		return e
	}
	v.Plan = p.ID
	v.Seats = in.Seats
	v.Slots = in.Slots
	v.Features = in.Features
	v.Note = strings.TrimSpace(in.Note)
	if !validGrant(v.Seats, v.Slots, v.Features) || !validText(v.Note, 160) {
		return reject("角色限额 1–200，计划额度不能超过角色限额，备注最多 160 字")
	}
	if in.Until != "" {
		d, e := time.ParseInLocation("2006-01-02", in.Until, cn)
		if e != nil || d.Year() > 2125 || d.Year() < 2000 {
			return reject("请核对到期日期")
		}
		if in.Until != v.Expires.In(cn).Format("2006-01-02") {
			v.Expires = d.Add(24*time.Hour - time.Second)
		}
	} else if in.Days > 0 && in.Days <= 3650 {
		v.Expires = time.Now().AddDate(0, 0, in.Days)
	} else {
		return reject("请设置有效期")
	}
	if actor.Role == "agent" {
		v.Parent = actor.ID
	} else {
		v.Parent = in.Parent
	}
	if v.Role == "agent" {
		if actor.Role != "admin" || v.Parent != "" {
			return denied
		}
	}
	if v.Parent != "" {
		parent, e := user(ctx, tx, v.Parent, false)
		if e != nil || parent.Role != "agent" || !parent.Enabled || !parent.active() {
			return reject("请选择有效的直属代理")
		}
		if v.Seats > parent.Seats || v.Slots > parent.Slots || v.Features & ^parent.Features != 0 || v.Expires.After(parent.Expires) {
			return reject("不能超过直属代理的授权或到期时间")
		}
	}
	if actor.Role == "agent" && (p.Seats > actor.Seats || p.Slots > actor.Slots || p.Features & ^actor.Features != 0) {
		return denied
	}
	return nil
}
func manage(ctx context.Context, tx pgx.Tx, u Account, in Input) (any, error) {
	if !u.manages() {
		return nil, denied
	}
	ok := map[string]bool{"OK": true}
	if in.Action == "create" {
		if in.Role != "user" && (in.Role != "agent" || u.Role != "admin" || !u.Agents) {
			return nil, denied
		}
		names := in.Names
		if len(names) == 0 {
			names = []string{in.Name}
		}
		if len(names) > 30 {
			return nil, reject("每批最多开通 30 个用户")
		}
		base := Account{Role: in.Role, MustChange: true, Enabled: true}
		if e := grant(ctx, tx, u, &base, in); e != nil {
			return nil, e
		}
		issued := []map[string]string{}
		for _, name := range names {
			v := base
			v.ID = rand.Text()
			v.Name = strings.TrimSpace(name)
			pw := temporaryPassword()
			if err := create(ctx, tx, v, pw); err != nil {
				return nil, err
			}
			if err := audit(ctx, tx, u.ID, v.ID, "开通", grantText(v)); err != nil {
				return nil, err
			}
			issued = append(issued, map[string]string{"Name": v.Name, "Initial": pw})
		}
		return map[string]any{"Issued": issued}, nil
	}
	if in.Action == "toggleAgents" || in.Action == "plan" || in.Action == "issue" || in.Action == "void" {
		if u.Role != "admin" {
			return nil, denied
		}
		switch in.Action {
		case "toggleAgents":
			if _, e := tx.Exec(ctx, "update system_options set agents=$1,changed=now()", in.Enabled); e != nil {
				return nil, e
			}
			return ok, audit(ctx, tx, u.ID, "", "代理开关", map[bool]string{true: "已启用", false: "已关闭"}[in.Enabled])
		case "plan":
			p := in.Offer
			p.Title = strings.TrimSpace(p.Title)
			if !validGrant(p.Seats, p.Slots, p.Features) || !between(p.Days, 1, 3650) || !validText(p.Title, 32) || p.Title == "" {
				return nil, reject("套餐名称、天数或额度无效")
			}
			if p.ID == "" {
				p.ID = rand.Text()
			}
			_, e := tx.Exec(ctx, "insert into plans(id,title,days,seats,slots,features,enabled) values($1,$2,$3,$4,$5,$6,$7) on conflict(id) do update set title=$2,days=$3,seats=$4,slots=$5,features=$6,enabled=$7", p.ID, p.Title, p.Days, p.Seats, p.Slots, p.Features, p.Enabled)
			if e != nil {
				return nil, e
			}
			return ok, audit(ctx, tx, u.ID, "", "套餐变更", p.Title)
		case "issue":
			if !between(in.Count, 1, 100) || !between(in.Bonus, 0, 200) {
				return nil, reject("每批 1–100 张，增额最多 200 个角色")
			}
			p := Offer{Title: "角色增额卡"}
			if in.Bonus == 0 {
				var e error
				p, e = lookup(ctx, tx, in.Plan)
				if e != nil {
					return nil, e
				}
				if !between(in.Days, 1, 3650) {
					return nil, reject("续期天数应为 1–3650 天")
				}
				p.Days = in.Days
			}
			batch := rand.Text()[:10]
			codes := []string{}
			for i := 0; i < in.Count; i++ {
				code := "HS-" + rand.Text()
				_, e := tx.Exec(ctx, "insert into cards(id,digest,suffix,batch,plan_id,title,days,seats,slots,features,bonus) values($1,$2,$3,$4,nullif($5,''),$6,$7,$8,$9,$10,$11)", rand.Text(), digest(code), code[len(code)-5:], batch, p.ID, p.Title, p.Days, p.Seats, p.Slots, p.Features, in.Bonus)
				if e != nil {
					return nil, e
				}
				codes = append(codes, code)
			}
			return map[string]any{"Codes": codes, "Batch": batch}, audit(ctx, tx, u.ID, "", "生成卡密", fmt.Sprintf("%s · %s · %d 张", p.Title, batch, len(codes)))
		case "void":
			result, e := tx.Exec(ctx, "update cards set revoked=true where id=$1 and not revoked and used is null", in.ID)
			if e != nil {
				return nil, e
			}
			if result.RowsAffected() != 1 {
				return nil, reject("只能作废未使用的卡密")
			}
			return ok, audit(ctx, tx, u.ID, "", "作废卡密", "已停止兑换")
		}
	}
	v, e := user(ctx, tx, in.ID, true)
	if e != nil || !u.canManage(v) {
		return nil, denied
	}
	op := ""
	detail := ""
	revoke := false
	switch in.Action {
	case "edit":
		if e := grant(ctx, tx, u, &v, in); e != nil {
			return nil, e
		}
		_, e = tx.Exec(ctx, "update members set parent=nullif($2,''),plan_id=$3,seats=$4,slots=$5,features=$6,expires=$7,note=$8 where id=$1", v.ID, v.Parent, v.Plan, v.Seats, v.Slots, v.Features, v.Expires, v.Note)
		op = "修改授权"
		detail = grantText(v)
	case "renew":
		if in.Days == 0 || !between(in.Days, -3650, 3650) {
			return nil, reject("请填写非零天数，最多增减 3650 天")
		}
		t := v.Expires
		if t.Before(time.Now()) && in.Days > 0 {
			t = time.Now()
		}
		v.Expires = t.AddDate(0, 0, in.Days)
		if v.Parent != "" && in.Days > 0 {
			parent, err := user(ctx, tx, v.Parent, false)
			if err != nil || v.Expires.After(parent.Expires) {
				return nil, reject("不能超过代理的到期时间，请先为代理续期或调整用户归属")
			}
		}
		_, e = tx.Exec(ctx, "update members set expires=$2 where id=$1", v.ID, v.Expires)
		op = "续期"
		detail = fmt.Sprintf("%+d 天 · %s", in.Days, grantText(v))
	case "enable":
		_, e = tx.Exec(ctx, "update members set enabled=$2 where id=$1", v.ID, in.Enabled)
		op = map[bool]string{true: "启用账号", false: "禁用账号"}[in.Enabled]
		revoke = true
	case "archive":
		if u.Role != "admin" {
			return nil, denied
		}
		var has bool
		if e = tx.QueryRow(ctx, "select exists(select 1 from members where parent=$1 and not archived)", v.ID).Scan(&has); e != nil {
			return nil, e
		}
		if has {
			return nil, reject("请先转移该代理的直属用户")
		}
		_, e = tx.Exec(ctx, "update members set archived=true,enabled=false where id=$1", v.ID)
		op = "归档用户"
		revoke = true
	case "kick":
		op = "强制下线"
		revoke = true
	case "reset":
		pw := temporaryPassword()
		hash, err := passwordHash(pw)
		if err != nil {
			return nil, err
		}
		if _, err = tx.Exec(ctx, "update members set password_hash=$2,must_change=true where id=$1", v.ID, hash); err != nil {
			return nil, err
		}
		if err = invalidate(ctx, tx, v.ID); err != nil {
			return nil, err
		}
		return map[string]any{"Issued": []map[string]string{{"Name": v.Name, "Initial": pw}}}, audit(ctx, tx, u.ID, v.ID, "重置密码", "首次登录必须修改")
	default:
		return nil, reject("未知管理操作")
	}
	if e != nil {
		return nil, e
	}
	if revoke {
		if e = invalidate(ctx, tx, v.ID); e != nil {
			return nil, e
		}
	}
	return ok, audit(ctx, tx, u.ID, v.ID, op, detail)
}
func (c *Cloud) redeem(ctx context.Context, tx pgx.Tx, u Account, in Input) error {
	if u.Role != "user" {
		return denied
	}
	key := "redeem:" + u.ID
	if c.blocked(key) {
		return fault{429, "请三分钟后再试"}
	}
	var p Offer
	var id string
	var bonus int
	err := tx.QueryRow(ctx, "select id,coalesce(plan_id,''),title,days,seats,slots,features,bonus from cards where digest=$1 and used is null and not revoked for update", digest(strings.TrimSpace(in.Code))).Scan(&id, &p.ID, &p.Title, &p.Days, &p.Seats, &p.Slots, &p.Features, &bonus)
	if err != nil {
		return reject("兑换码无效、已作废或已兑换")
	}
	if bonus > 0 {
		if u.Seats+bonus > 200 {
			return reject("增额后将超过 200 个角色，卡密未消耗")
		}
		u.Seats += bonus
	} else {
		if u.active() && u.Plan != p.ID {
			return reject("当前有效期内只能续同一套餐，卡密未消耗")
		}
		if !u.active() {
			u.Expires = time.Now()
			u.Plan = p.ID
			u.Seats = p.Seats
			u.Slots = p.Slots
			u.Features = p.Features
		}
		u.Expires = u.Expires.AddDate(0, 0, p.Days)
	}
	if u.Parent != "" {
		parent, e := user(ctx, tx, u.Parent, false)
		if e != nil || u.Seats > parent.Seats || u.Slots > parent.Slots || u.Expires.After(parent.Expires) || u.Features & ^parent.Features != 0 {
			return reject("超出代理授权，请联系管理员，卡密未消耗")
		}
	}
	if _, err = tx.Exec(ctx, "update members set plan_id=$2,seats=$3,slots=$4,features=$5,expires=$6 where id=$1", u.ID, u.Plan, u.Seats, u.Slots, u.Features, u.Expires); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, "update cards set used=now(),redeemed_by=$1 where id=$2", u.ID, id); err != nil {
		return err
	}
	c.clear(key)
	return audit(ctx, tx, u.ID, u.ID, "兑换成功", p.Title+" · "+grantText(u))
}

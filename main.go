package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

//go:embed web/dist
var assets embed.FS

const version = "0.4.4"

func decode(r *http.Request, v any) error {
	d := json.NewDecoder(io.LimitReader(r.Body, 512*1024))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		return reject("请求格式错误，请检查输入")
	}
	return nil
}
func failed(w http.ResponseWriter, e error) {
	var fail fault
	var pg *pgconn.PgError
	if errors.As(e, &fail) {
		http.Error(w, fail.msg, fail.code)
		return
	}
	if errors.As(e, &pg) && pg.Code == "23505" {
		http.Error(w, "用户名或套餐名已存在", 409)
		return
	}
	log.Printf("request failed: %T", e)
	http.Error(w, "服务暂时不可用，请刷新后重试", 500)
}
func counts(s State) (int, int) {
	n := 0
	for _, p := range s.Profiles {
		if p.Run != nil && p.Run.State == "进行中" {
			n++
		}
	}
	return len(s.Profiles), n
}
func enforce(s State, u Account, r Request) error {
	if !u.active() && r.Action != "pause" && r.Action != "stop" && r.Action != "remove" {
		return expired
	}
	if u.Features&256 == 0 && (r.Action == "import" || r.Action == "importAccounts" || len(r.IDs) > 1) {
		return reject("当前授权未开放批量管理")
	}
	if r.Action == "save" || r.Action == "template" || r.Action == "schedule" {
		if !u.allowTasks(r.Config) {
			return reject("配置包含未授权任务")
		}
		if u.Features&128 == 0 {
			if r.Action == "template" && r.Config.Members != s.Template.Members {
				return denied
			}
			for _, id := range r.IDs {
				if i := s.index(id); i >= 0 && r.Config.Members != s.Profiles[i].Settings.Members {
					return denied
				}
			}
		}
	}
	if r.Action == "start" || r.Action == "resume" || r.Action == "next" || r.Action == "undo" {
		for _, id := range r.IDs {
			i := s.index(id)
			if i < 0 {
				return reject("角色不存在")
			}
			p := s.Profiles[i]
			cfg := p.Settings
			if r.Action != "start" && p.Run != nil {
				cfg = p.Run.Snapshot
			}
			if !u.allowTasks(cfg) {
				return reject("计划包含未授权任务，请调整配置")
			}
		}
	}
	return nil
}
func (c *Cloud) workspace(ctx context.Context, tx pgx.Tx, u Account, r *http.Request) (any, error) {
	var raw []byte
	if e := tx.QueryRow(ctx, "select state from workspaces where owner=$1", u.ID).Scan(&raw); e != nil {
		return nil, e
	}
	var s State
	if e := json.Unmarshal(raw, &s); e != nil {
		return nil, e
	}
	if r.Method == "GET" {
		return publicWorkspace(s), nil
	}
	var req Request
	if e := decode(r, &req); e != nil {
		return nil, e
	}
	if s.Revision != req.Revision {
		return nil, fault{409, errConflict.Error()}
	}
	if e := enforce(s, u, req); e != nil {
		return nil, e
	}
	before, active := counts(s)
	if e := s.apply(req); e != nil {
		return nil, reject(e.Error())
	}
	if e := c.sealAccountChanges(u.ID, req, &s); e != nil {
		return nil, e
	}
	n, running := counts(s)
	if n > u.Seats && n > before {
		return nil, reject("角色数量超出当前额度，未写入任何改动")
	}
	if running > u.Slots && running > active {
		return nil, reject("进行中计划超出当前额度，请先暂停其他计划")
	}
	s.Revision++
	b, e := json.Marshal(s)
	if e != nil {
		return nil, e
	}
	if _, e = tx.Exec(ctx, "update workspaces set state=$1,profiles=$2,running=$3,updated=now() where owner=$4", b, n, running, u.ID); e != nil {
		return nil, e
	}
	return publicWorkspace(s), nil
}
func (c *Cloud) api(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	cmd := strings.TrimPrefix(r.URL.Path, "/api/")
	cmd, admin := strings.CutPrefix(cmd, "admin/")
	write := r.Method == "POST"
	if cmd == "setup" && (!admin || r.TLS != nil) {
		failed(w, denied)
		return
	}
	if cmd == "status" && !write {
		var setup bool
		if e := c.db.QueryRow(ctx, "select exists(select 1 from activation)").Scan(&setup); e != nil {
			failed(w, e)
			return
		}
		if setup && r.TLS != nil {
			failed(w, fault{503, "请先通过本机入口初始化工作区"})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"Version": version, "Setup": admin && setup, "Engine": "Go", "Mode": "manual", "Time": time.Now().In(cn)})
		return
	}
	tx, err := c.db.Begin(ctx)
	if err != nil {
		failed(w, err)
		return
	}
	defer tx.Rollback(ctx)
	var v any
	var in Input
	var me Account
	var token string
	if write && (cmd == "login" || cmd == "setup") {
		if err = decode(r, &in); err == nil {
			me, token, err = c.enter(ctx, tx, cmd, in, admin)
		}
		if err != nil {
			tx.Rollback(ctx)
			if errors.Is(err, invalid) && validName.MatchString(in.Name) {
				_, _ = c.db.Exec(ctx, "insert into audit(subject,action,detail) select id,'登录失败','未通过身份验证' from members where lower(username)=lower($1) and not archived", in.Name)
			}
			failed(w, err)
			return
		}
		v = me
	} else {
		me, err = authenticate(ctx, tx, r)
		if err != nil {
			failed(w, err)
			return
		}
		if me.MustChange && cmd != "password" && cmd != "me" && cmd != "logout" {
			failed(w, fault{403, "请先修改临时密码"})
			return
		}
		switch {
		case write && cmd == "logout":
			_, err = tx.Exec(ctx, "delete from sessions where digest=$1", sessionDigest(r))
			v = true
		case !write && cmd == "me":
			v = me
		case cmd == "proxy":
			// Avoid holding a database transaction or member row lock while dialing.
			if err = tx.Commit(ctx); err != nil {
				failed(w, err)
				return
			}
			result, e := c.proxySettings(ctx, me, r)
			if e != nil {
				failed(w, e)
				return
			}
			json.NewEncoder(w).Encode(result)
			return
		case !write && cmd == "board":
			v, err = board(ctx, tx, me)
		case !write && cmd == "catalog":
			subset := book
			if me.Features&2 == 0 {
				subset.Steps = []Upgrade{}
				subset.Quiz = book.Quiz[:0]
			}
			if me.Features&4 == 0 {
				subset.Rings = []RingRoute{}
			}
			if me.Features&16 == 0 {
				subset.Grind = []GrindRoute{}
			}
			v = subset
		case !write && cmd == "workspace", write && cmd == "update":
			v, err = c.workspace(ctx, tx, me, r)
		case write && cmd == "game-password":
			var request struct{ ID string }
			if err = decode(r, &request); err == nil {
				v, err = c.readGamePassword(ctx, tx, me.ID, request.ID)
			}
		case write && cmd == "scene":
			var scene SceneData
			if err = decode(r, &scene); err == nil {
				v, err = readScene(scene)
				if err != nil {
					err = reject(err.Error())
				}
			}
		case write && cmd == "preview":
			var q Request
			if err = decode(r, &q); err == nil {
				info := plan(q.Profile, q.Config, time.Now())
				if !me.allowTasks(q.Config) {
					info.Steps = []Step{}
					info.Problems = []string{"请移除未授权任务后预览"}
				}
				if me.Features&16 == 0 {
					info.Recommendation = nil
				}
				if me.Features&4 == 0 {
					info.Route = nil
				}
				if me.Features&128 == 0 {
					info.Skills = [4][10]int{}
				}
				v = info
			}
		case write && cmd == "advice":
			if me.Features&128 == 0 {
				failed(w, denied)
				return
			}
			if err = tx.Commit(ctx); err != nil {
				failed(w, err)
				return
			}
			checkStrategy(w, r)
			return
		case write && (cmd == "password" || cmd == "manage" || cmd == "redeem"):
			if err = decode(r, &in); err == nil {
				switch cmd {
				case "password":
					err = c.change(ctx, tx, me, in)
					v = true
				case "manage":
					v, err = manage(ctx, tx, me, in)
				case "redeem":
					err = c.redeem(ctx, tx, me, in)
					v = true
				}
			}
		case !write && cmd == "live":
			if err = tx.Commit(ctx); err != nil {
				failed(w, err)
				return
			}
			c.live(w, r)
			return
		case !write && cmd == "metrics" && me.Role == "admin":
			v = metrics(c.dir)
		case write && cmd == "backup" && me.Role == "admin":
			if err = tx.Commit(ctx); err != nil {
				failed(w, err)
				return
			}
			name, err := c.backup(ctx)
			if err != nil {
				failed(w, err)
				return
			}
			_, _ = c.db.Exec(ctx, "insert into audit(actor,action,detail)values($1,'创建备份',$2)", me.ID, name)
			json.NewEncoder(w).Encode(map[string]string{"File": name})
			return
		default:
			err = denied
		}
	}
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		failed(w, err)
		return
	}
	if cmd == "setup" && token != "" {
		_ = os.Remove(filepath.Join(c.dir, "private", "activation.txt"))
	}
	if cmd == "password" || cmd == "logout" || token != "" {
		cookie(w, r, token)
	}
	if a, ok := v.(Account); ok {
		a.Note = ""
		v = a
	}
	json.NewEncoder(w).Encode(v)
}
func (c *Cloud) live(w http.ResponseWriter, r *http.Request) {
	up := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool {
		return r.Header.Get("Origin") != "" && r.Header.Get("Origin") == c.origin(r)
	}}
	conn, e := up.Upgrade(w, r, nil)
	if e != nil {
		return
	}
	defer conn.Close()
	tick := time.NewTicker(8 * time.Second)
	defer tick.Stop()
	done := make(chan struct{})
	conn.SetReadLimit(512)
	go func() {
		defer close(done)
		for {
			if _, _, e := conn.ReadMessage(); e != nil {
				return
			}
		}
	}()
	for {
		ctx := r.Context()
		tx, e := c.db.Begin(ctx)
		if e != nil {
			return
		}
		a, e := authenticate(ctx, tx, r)
		if e != nil {
			tx.Rollback(ctx)
			conn.WriteJSON(map[string]bool{"Exit": true})
			return
		}
		if tx.Commit(ctx) != nil {
			return
		}
		a.Note = ""
		msg := map[string]any{"Me": a}
		if a.Role == "admin" {
			msg["Stats"] = metrics(c.dir)
		}
		conn.SetWriteDeadline(time.Now().Add(4 * time.Second))
		if conn.WriteJSON(msg) != nil {
			return
		}
		select {
		case <-tick.C:
		case <-done:
			return
		case <-ctx.Done():
			return
		}
	}
}
func (c *Cloud) origin(r *http.Request) string {
	if r.TLS != nil && c.publicHost != "" && r.Host == c.publicHost {
		return "https://" + c.publicHost
	}
	if r.TLS == nil && r.Host == c.host {
		return "http://" + c.host
	}
	return ""
}

func (c *Cloud) handler() http.Handler {
	web, _ := fs.Sub(assets, "web/dist")
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(web))
	mux.HandleFunc("GET /api/", c.api)
	mux.HandleFunc("POST /api/", c.api)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		expected := c.origin(r)
		origin := r.Header.Get("Origin")
		adminPage := r.URL.Path == "/admin" || r.URL.Path == "/admin/"
		landing := r.Method == "GET" && (r.URL.Path == "/" || adminPage) && r.Header.Get("Sec-Fetch-Mode") == "navigate"
		if expected == "" || !landing && (origin != "" && origin != expected || r.Header.Get("Sec-Fetch-Site") == "cross-site") || r.TLS != nil && r.Method == "POST" && origin != expected {
			failed(w, denied)
			return
		}
		h.Set("Content-Security-Policy", "default-src 'self'; connect-src 'self' "+strings.Replace(expected, "http", "ws", 1)+"; script-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		if adminPage {
			r.URL.Path, r.URL.RawPath = "/", ""
		}
		if r.TLS != nil {
			if strings.HasPrefix(r.URL.Path, publicAPI) {
				r.URL.Path = "/api/" + strings.TrimPrefix(r.URL.Path, publicAPI)
				r.URL.RawPath = ""
			} else if strings.HasPrefix(r.URL.Path, "/api/") {
				http.NotFound(w, r)
				return
			}
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			if r.Method == "POST" && (r.Header.Get("X-Huansan") != "1" || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")) {
				failed(w, denied)
				return
			}
			h.Set("Content-Type", "application/json; charset=utf-8")
		}
		mux.ServeHTTP(w, r)
	})
}
func main() {
	exe, _ := os.Executable()
	dir := flag.String("home", filepath.Dir(exe), "private service directory")
	port := flag.Int("port", 18762, "local HTTP port")
	dbport := flag.Int("dbport", 27541, "local database port")
	restore := flag.String("restore", "", "restore one encrypted backup to an empty database")
	save := flag.Bool("backup", false, "create an encrypted server backup and exit")
	flag.Parse()
	home, e := filepath.Abs(*dir)
	if e != nil {
		log.Fatal(e)
	}
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(*port))
	var ln net.Listener
	if !*save {
		ln, e = net.Listen("tcp4", addr)
		if e != nil {
			log.Fatal(e)
		}
		defer ln.Close()
	}
	db, e := database(home, *dbport)
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	c := &Cloud{dir: home, db: db, host: addr}
	if *save {
		file, e := c.backup(context.Background())
		if e != nil {
			log.Fatal(e)
		}
		fmt.Println(file)
		return
	}
	if *restore != "" {
		if e = c.restore(context.Background(), *restore); e != nil {
			log.Fatal(e)
		}
		fmt.Println("Restore complete")
		return
	}
	if e = c.startHTTPS(); e != nil {
		log.Printf("HTTPS unavailable, local access remains active: %v", e)
	}
	srv := c.server()
	fmt.Println("Huansan Cloud", version, "http://"+addr)
	if e = srv.Serve(ln); e != nil && e != http.ErrServerClosed {
		log.Fatal(e)
	}
}

func (c *Cloud) server() *http.Server {
	return &http.Server{Handler: c.handler(), ReadHeaderTimeout: 6 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 90 * time.Second, MaxHeaderBytes: 16384}
}

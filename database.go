package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

//go:embed migrations/001.sql
var schema string

func digest(s string) []byte { h := sha256.Sum256([]byte(s)); return h[:] }
func newFile(path, data string) error {
	f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	_, e = f.WriteString(data)
	ce := f.Close()
	if e != nil {
		return e
	}
	return ce
}
func localKey(path string) (string, error) {
	b, e := os.ReadFile(path)
	if errors.Is(e, os.ErrNotExist) {
		k := rand.Text() + rand.Text()
		return k, newFile(path, k)
	}
	if e != nil || len(b) != 52 {
		return "", errors.New("invalid private file")
	}
	return string(b), nil
}
func cluster(dir string, port int) (string, error) {
	data := filepath.Join(dir, "private", "pgdata")
	bin := filepath.Join(dir, "package", "native", "bin")
	if path := os.Getenv("HUANSAN_PGBIN"); path != "" {
		bin = path
	}
	if !between(port, 1024, 65535) {
		return "", errors.New("invalid db port")
	}
	cmd := func(tool string, params ...string) error {
		c := exec.Command(filepath.Join(bin, tool+".exe"), params...)
		c.Dir = dir
		out, e := os.OpenFile(filepath.Join(dir, "private", "database-start.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		defer out.Close()
		c.Stdout = out
		c.Stderr = out
		e = c.Run()
		if e != nil {
			return fmt.Errorf("%s %v, see private/database-start.log", tool, e)
		}
		return nil
	}
	keyfile := filepath.Join(dir, "private", "database.key")
	_, err := os.Stat(filepath.Join(data, "PG_VERSION"))
	if err == nil {
		if _, e := os.Stat(keyfile); e != nil {
			return "", errors.New("existing database key missing")
		}
	}
	key, e := localKey(keyfile)
	if e != nil {
		return "", e
	}
	if errors.Is(err, os.ErrNotExist) {
		if e = cmd("initdb", "-D", data, "-U", "workspace", "--pwfile="+keyfile, "-E", "UTF8", "--locale=C", "-A", "scram-sha-256", "--no-instructions"); e != nil {
			return "", e
		}
	}
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	test, e := net.DialTimeout("tcp", addr, 400*time.Millisecond)
	if e == nil {
		test.Close()
		if e = cmd("pg_ctl", "-D", data, "status"); e != nil {
			return "", errors.New("database port already occupied")
		}
	} else {
		opts := fmt.Sprintf("-h 127.0.0.1 -p %d -c shared_buffers=32MB -c max_connections=32", port)
		if e = cmd("pg_ctl", "-D", data, "-l", filepath.Join(dir, "private", "postgres.log"), "-o", opts, "-w", "start"); e != nil {
			return "", e
		}
	}
	return "postgres://workspace:" + key + "@" + addr + "/postgres?sslmode=disable", nil
}
func database(dir string, port int) (*pgxpool.Pool, error) {
	if err := os.MkdirAll(filepath.Join(dir, "private"), 0700); err != nil {
		return nil, err
	}
	dsn := os.Getenv("HUANSAN_DATABASE_URL")
	if dsn == "" {
		s, e := cluster(dir, port)
		if e != nil {
			return nil, e
		}
		dsn = s
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, errors.New("invalid postgres configuration")
	}
	cfg.MaxConns = 10
	cfg.ConnConfig.RuntimeParams["timezone"] = "Asia/Shanghai"
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, errors.New("postgres initialization failed")
	}
	if err = db.Ping(ctx); err != nil {
		db.Close()
		return nil, errors.New("cannot connect to workspace database")
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	if _, e = tx.Exec(ctx, "select pg_advisory_xact_lock(918718762)"); e != nil {
		return nil, e
	}
	if _, e = tx.Exec(ctx, schema); e != nil {
		return nil, e
	}
	var setup bool
	if e = tx.QueryRow(ctx, "select not exists(select 1 from members)").Scan(&setup); e != nil {
		return nil, e
	}
	if setup {
		file := filepath.Join(dir, "private", "activation.txt")
		raw, e := os.ReadFile(file)
		if errors.Is(e, os.ErrNotExist) {
			raw = []byte(rand.Text())
			e = newFile(file, string(raw))
		}
		if e != nil || len(strings.TrimSpace(string(raw))) != 26 {
			return nil, errors.New("cannot create initial setup file")
		}
		if _, e = tx.Exec(ctx, "insert into activation values(true,$1) on conflict do nothing", digest(strings.TrimSpace(string(raw)))); e != nil {
			return nil, e
		}
	}
	if e = tx.Commit(ctx); e != nil {
		return nil, e
	}
	return db, nil
}
func audit(ctx context.Context, tx pgx.Tx, actor, subject, action, detail string) error {
	_, err := tx.Exec(ctx, "insert into audit(actor,subject,action,detail) values($1,$2,$3,$4)", actor, subject, action, detail)
	return err
}

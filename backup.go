package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var tables = []string{"system_options", "plans", "members", "workspaces", "cards", "audit", "member_proxies"}
var keyLock sync.Mutex

func (c *Cloud) rootKey(makeKey bool) (string, error) {
	keyLock.Lock()
	defer keyLock.Unlock()
	path := filepath.Join(c.dir, "private", "backup.key")
	if !makeKey {
		if _, e := os.Stat(path); e != nil {
			return "", e
		}
	}
	return localKey(path)
}
func (c *Cloud) sealMode(makeKey bool) (cipher.AEAD, error) {
	k, e := c.rootKey(makeKey)
	if e != nil {
		return nil, e
	}
	block, e := aes.NewCipher(digest(k))
	if e != nil {
		return nil, e
	}
	return cipher.NewGCM(block)
}
func (c *Cloud) backup(ctx context.Context) (string, error) {
	a, e := c.sealMode(true)
	if e != nil {
		return "", e
	}
	tx, e := c.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		return "", e
	}
	defer tx.Rollback(ctx)
	rows := map[string]json.RawMessage{}
	for _, name := range tables {
		var b []byte
		if e = tx.QueryRow(ctx, "select coalesce(json_agg(t),'[]'::json) from "+name+" t").Scan(&b); e != nil {
			return "", e
		}
		rows[name] = b
	}
	if e = tx.Commit(ctx); e != nil {
		return "", e
	}
	src, e := json.Marshal(rows)
	if e != nil {
		return "", e
	}
	nonce := make([]byte, a.NonceSize())
	rand.Read(nonce)
	dst := a.Seal(nonce, nonce, src, []byte("huansan-v2"))
	name := time.Now().In(cn).Format("20060102-150405") + "-" + rand.Text()[:8] + ".hcb"
	folder := filepath.Join(c.dir, "private", "backups")
	if e = os.MkdirAll(folder, 0700); e != nil {
		return "", e
	}
	return name, newFile(filepath.Join(folder, name), string(dst))
}
func (c *Cloud) restore(ctx context.Context, path string) error {
	a, e := c.sealMode(false)
	if e != nil {
		return e
	}
	b, e := os.ReadFile(path)
	if e != nil {
		return e
	}
	n := a.NonceSize()
	bad := errors.New("invalid backup")
	if len(b) < n {
		return bad
	}
	raw, e := a.Open(nil, b[:n], b[n:], []byte("huansan-v2"))
	if e != nil {
		return bad
	}
	var data map[string]json.RawMessage
	if json.Unmarshal(raw, &data) != nil {
		return bad
	}
	tx, e := c.db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if _, e = tx.Exec(ctx, "lock table members in access exclusive mode"); e != nil {
		return e
	}
	var empty bool
	if e = tx.QueryRow(ctx, "select not exists(select 1 from members)").Scan(&empty); e != nil || !empty {
		return errors.New("restore requires a fresh database")
	}
	if _, e = tx.Exec(ctx, "delete from plans;delete from system_options;delete from activation;"); e != nil {
		return e
	}
	for _, name := range tables {
		if name == "member_proxies" && data[name] == nil {
			continue // Older snapshots predate the per-member network settings.
		}
		if len(data[name]) == 0 {
			return bad
		}
		if _, e = tx.Exec(ctx, "insert into "+name+" select * from json_populate_recordset(null::"+name+",$1::json)", []byte(data[name])); e != nil {
			return e
		}
	}
	var ok bool
	if e = tx.QueryRow(ctx, "select exists(select 1 from members where role='admin' and enabled and not archived)").Scan(&ok); e != nil || !ok {
		return bad
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	_ = os.Remove(filepath.Join(c.dir, "private", "activation.txt"))
	return nil
}

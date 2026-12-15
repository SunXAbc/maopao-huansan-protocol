package main

// The desktop file store is only used for regression tests of the Go planning rules.
import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type Store struct {
	mu    sync.Mutex
	path  string
	state State
}

func openStore(path string) (*Store, error) {
	s := &Store{path: path, state: State{Profiles: []Profile{}, Template: defaults(), Events: []Event{}}}
	b, e := os.ReadFile(path)
	if errors.Is(e, os.ErrNotExist) {
		return s, nil
	}
	if e != nil {
		return nil, e
	}
	var from State
	if e = json.Unmarshal(b, &from); e != nil {
		return nil, e
	}
	if from.Revision < 1 || from.Template.validate() != nil || len(from.Profiles) > 200 {
		return nil, errors.New("档案数据不完整，原文件已保留")
	}
	seen := map[string]bool{}
	for _, p := range from.Profiles {
		if !p.valid() || p.ID == "" || seen[p.ID] || p.Settings.validate() != nil {
			return nil, errors.New("档案校验失败")
		}
		seen[p.ID] = true
		if r := p.Run; r != nil && (r.Index < 0 || r.Index > len(r.Steps) || r.Index == len(r.Steps) && r.State != "已完成") {
			return nil, errors.New("进度索引异常")
		}
	}
	s.state = from
	return s, nil
}
func (s *Store) transact(r Request) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Revision != s.state.Revision {
		return nil, errConflict
	}
	// Apply a batch to an independent copy and publish it only after a successful rename.
	b, e := json.Marshal(s.state)
	if e != nil {
		return nil, e
	}
	var next State
	if e = json.Unmarshal(b, &next); e != nil {
		return nil, e
	}
	if e = next.apply(r); e != nil {
		return nil, e
	}
	next.Revision++
	b, e = json.Marshal(&next)
	if e != nil {
		return nil, e
	}
	dir := filepath.Dir(s.path)
	if e = os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	f, e := os.CreateTemp(dir, "workspace-*.tmp")
	if e != nil {
		return nil, e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(b); e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return nil, e
	}
	if ce != nil {
		return nil, ce
	}
	if e = os.Rename(f.Name(), s.path); e != nil {
		return nil, errors.New("写入工作区失败，原文件保留")
	}
	s.state = next
	return b, nil
}

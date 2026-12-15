package main

import (
	"encoding/binary"
	"errors"
	"strings"
	"unicode/utf16"
)

// A scene file contains display data only. No account messages, credentials,
// action parameters or network session objects belong in this format.
type SceneData struct{ Player, Scene []byte }
type ExitView struct {
	Map  int
	Name string
}
type SceneView struct {
	Level, Wallet, HP, MP, HPMax, MPMax int
	Job, Place                          string
	Facilities                          []string
	Exits                               []ExitView
}
type sceneReader struct {
	raw []byte
	bad bool
}

func (r *sceneReader) take(n int) []byte {
	if r.bad || n < 0 || n > len(r.raw) {
		r.bad = true
		return nil
	}
	s := r.raw[:n]
	r.raw = r.raw[n:]
	return s
}
func (r *sceneReader) number(n int) int {
	value := 0
	for _, b := range r.take(n) {
		value = value*256 + int(b)
	}
	return value
}
func (r *sceneReader) text() string {
	n := r.number(1)
	if n%2 != 0 {
		r.bad = true
		return ""
	}
	raw := r.take(n)
	units := make([]uint16, 0, n/2)
	for i := 0; i < len(raw); i += 2 {
		if v := binary.BigEndian.Uint16(raw[i : i+2]); v != 0 {
			units = append(units, v)
		}
	}
	return strings.Map(func(r rune) rune {
		if r < 32 {
			return -1
		}
		return r
	}, string(utf16.Decode(units)))
}
func (r *sceneReader) done() bool { return !r.bad && len(r.raw) == 0 }

// Public character block (300) and scene block (100), following the supplied
// desktop readers in Protocol.cpp and GameClientProtocol.h.
func readScene(in SceneData) (SceneView, error) {
	var view SceneView
	fail := errors.New("资料不完整，请使用人物或场景展示数据")
	if (len(in.Player) == 0 && len(in.Scene) == 0) || len(in.Player) > 1024 || len(in.Scene) > 4096 {
		return view, fail
	}
	if len(in.Player) > 0 {
		r := sceneReader{raw: in.Player}
		id := r.number(4)
		r.take(3)
		r.take(r.number(1))
		view.Wallet = r.number(4)
		r.take(8)
		view.Level = r.number(2)
		view.HP = r.number(4)
		view.MP = r.number(4)
		view.HPMax = r.number(4)
		view.MPMax = r.number(4)
		desc := r.text()
		if !r.done() || id < 1 || id > 2147483647 || view.Level < 1 || view.Level > 2000 {
			return SceneView{}, fail
		}
		for _, job := range []string{"武士", "文人", "异人"} {
			if strings.Contains(desc, job) {
				view.Job = job
				break
			}
		}
		if view.HPMax == 0 || view.HPMax > 2147483647 || view.HP > 2147483647 || view.MP > 2147483647 || view.MPMax > 2147483647 || view.MPMax == 0 && view.MP != 0 {
			view.HP, view.MP, view.HPMax, view.MPMax = 0, 0, 0, 0
		}
	}
	if len(in.Scene) > 0 {
		r := sceneReader{raw: in.Scene}
		r.take(4)
		view.Place = r.text()
		flags := r.number(2)
		switch {
		case flags&8 != 0 && flags&512 != 0:
			view.Facilities = []string{"医馆", "钱庄", "馆驿", "市场", "广场", "官府", "战场"}
			if flags&4096 != 0 {
				view.Facilities = append(view.Facilities, "管家")
			}
		case flags&8 != 0:
			view.Facilities = []string{"医馆", "武器店", "孔庙", "铁匠铺", "馆驿", "钱庄"}
		case flags&64 != 0:
			view.Facilities = []string{"挖宝"}
		case flags&8192 != 0:
			view.Facilities = []string{"宝藏"}
		}
		for i := 0; i < 5; i++ {
			dest := r.number(2)
			r.take(2)
			name := r.text()
			r.take(2)
			if dest > 0 && name != "" {
				view.Exits = append(view.Exits, ExitView{dest, name})
			}
		}
		r.take(3)
		if !r.done() {
			return SceneView{}, fail
		}
	}
	return view, nil
}

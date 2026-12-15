package main

import (
	"encoding/json"
	"net/http"
)

// Restoration amounts come from explicitly supplied inventory, not item names.
func potion(available []int, missing int) int {
	best := 0
	if missing <= 0 {
		return 0
	}
	for _, n := range available {
		if n <= 0 || n > 999999999 {
			continue
		}
		if best == 0 || (best < missing && n > best) || (best >= missing && n >= missing && n < best) {
			best = n
		}
	}
	return best
}

type Check struct {
	Member                                       Member
	Level, Points, HP, HPMax, MP, MPMax, Actions int
	Red, Blue                                    []int
}
type Advice struct {
	Strength, Constitution, Red, Blue, Position int
	NeedHP, NeedMP                              bool
}

func evaluate(c Check) Advice {
	a := Advice{Position: c.Member.skillAt(c.Actions)}
	if between(c.Level, 1, 10) {
		a.Constitution = c.Points / 4
	}
	a.Strength = c.Points - a.Constitution
	a.NeedHP = c.HPMax > 0 && c.HP*100 < c.Member.HP*c.HPMax
	a.NeedMP = c.MPMax > 0 && c.MP*100 < c.Member.MP*c.MPMax
	if a.NeedHP {
		a.Red = potion(c.Red, c.HPMax-c.HP)
	}
	if a.NeedMP {
		a.Blue = potion(c.Blue, c.MPMax-c.MP)
	}
	return a
}
func checkStrategy(w http.ResponseWriter, r *http.Request) {
	var c Check
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
	d.DisallowUnknownFields()
	if d.Decode(&c) != nil || !between(c.Level, 1, 65535) || !between(c.Points, 0, 1000000) || !between(c.Actions, 0, 1000000) || !between(c.HPMax, 1, 2147483647) || !between(c.MPMax, 1, 2147483647) || !between(c.HP, 0, c.HPMax) || !between(c.MP, 0, c.MPMax) {
		http.Error(w, "请检查气血、精力、等级和次数", 400)
		return
	}
	cfg := defaults()
	cfg.Members[0] = c.Member
	if err := cfg.validate(); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	json.NewEncoder(w).Encode(evaluate(c))
}

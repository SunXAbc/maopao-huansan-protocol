//go:build !windows

package main

import "time"

var boot = time.Now()

func metrics(dir string) map[string]any {
	return map[string]any{"Uptime": int(time.Since(boot).Seconds())}
}

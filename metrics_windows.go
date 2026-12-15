package main

import (
	"golang.org/x/sys/windows"
	"sync"
	"time"
	"unsafe"
)

var system = windows.NewLazySystemDLL("kernel32.dll")
var times = system.NewProc("GetSystemTimes")
var memory = system.NewProc("GlobalMemoryStatusEx")
var boot = time.Now()
var statLock sync.Mutex
var oldIdle, oldTotal uint64
var prevLoad float64

func metrics(dir string) map[string]any {
	statLock.Lock()
	defer statLock.Unlock()
	var i, k, u, avail, total, free uint64
	var mem struct {
		Size, Load uint32
		Values     [7]uint64
	}
	mem.Size = uint32(unsafe.Sizeof(mem))
	memory.Call(uintptr(unsafe.Pointer(&mem)))
	times.Call(uintptr(unsafe.Pointer(&i)), uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&u)))
	if oldTotal > 0 && u+k > oldTotal && u+k-oldTotal >= i-oldIdle {
		prevLoad = 100 * (1 - float64(i-oldIdle)/float64(u+k-oldTotal))
	}
	oldIdle, oldTotal = i, k+u
	folder, _ := windows.UTF16PtrFromString(dir)
	windows.GetDiskFreeSpaceEx(folder, &avail, &total, &free)
	return map[string]any{"CPU": prevLoad, "Memory": mem.Load, "Free": avail, "Disk": total, "Uptime": int(time.Since(boot).Seconds())}
}

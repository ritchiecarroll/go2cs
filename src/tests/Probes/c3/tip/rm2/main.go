package main

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

type bad struct {
	n    int
	name string
	next *bad
}
type good struct {
	a, b int64
}

func refused(p *bad, fd int, b []byte) (r string) {
	defer func() {
		if e := recover(); e != nil {
			r = "refused"
		}
	}()
	// The first pointer is an ordinary one, the second is not one a kernel can take.
	_, _, e := syscall.Syscall6(syscall.SYS_WRITE, uintptr(fd), uintptr(unsafe.Pointer(&b[0])), 0, uintptr(unsafe.Pointer(p)), 0, 0)
	if e != 0 {
		return "errno"
	}
	return "through"
}

func main() {
	var pipe [2]int
	if err := syscall.Pipe(pipe[:]); err != nil {
		panic(err)
	}
	var ts syscall.Timespec
	kept := make([]byte, 32)
	for round := range 3 {
		for i := range 50 {
			refused(&bad{n: i, name: "x", next: &bad{}}, pipe[1], kept)
		}
		// After it the goroutine still blocks, wakes and runs as any other.
		var wg sync.WaitGroup
		got := make([]byte, 4)
		wg.Add(1)
		go func() {
			defer wg.Done()
			n, err := syscall.Read(pipe[0], got)
			got = got[:n]
			if err != nil {
				got = []byte(err.Error())
			}
		}()
		time.Sleep(5 * time.Millisecond)
		kept[0], kept[1] = 'a'+byte(round), 'z'
		n, _, e := syscall.Syscall(syscall.SYS_WRITE, uintptr(pipe[1]), uintptr(unsafe.Pointer(&kept[0])), 2)
		wg.Wait()
		fmt.Println(n, e, string(got))
		runtime.GC()
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	pids := map[uintptr]int{}
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range 40 {
				if (i+j)%3 == 0 {
					refused(&bad{n: j}, pipe[1], make([]byte, 8))
				}
				pid, _, _ := syscall.Syscall(syscall.SYS_GETPID, 0, 0, 0)
				mu.Lock()
				pids[pid]++
				mu.Unlock()
				runtime.Gosched()
			}
		}()
	}
	wg.Wait()
	fmt.Println(len(pids), pids[uintptr(os.Getpid())])
	_, _, e := syscall.Syscall(syscall.SYS_CLOCK_GETTIME, 1, uintptr(unsafe.Pointer(&ts)), 0)
	fmt.Println(e, ts.Sec > 0 || ts.Nsec > 0)
	g := &good{b: 7}
	_, _, e = syscall.Syscall(syscall.SYS_CLOCK_GETTIME, 1, uintptr(unsafe.Pointer(&g.a)), 0)
	fmt.Println(e, g.b != 7)
	var st syscall.Stat_t
	path, _ := syscall.BytePtrFromString("/")
	_, _, e = syscall.Syscall(syscall.SYS_STAT, uintptr(unsafe.Pointer(path)), uintptr(unsafe.Pointer(&st)), 0)
	fmt.Println(e, st.Mode&syscall.S_IFMT == syscall.S_IFDIR)
	_, _, e = syscall.Syscall(syscall.SYS_CLOSE, 9999, 0, 0)
	fmt.Println(e, e == syscall.EBADF)
	fmt.Println(runtime.NumGoroutine())
}

// WindowsProcCallBuffers guards the buffers a program passes to a native function through (*LazyProc).Call and
// (*Proc).Call: `uintptr(unsafe.Pointer(&buf[0]))` in the argument list keeps the buffer alive, and in its place, until
// the call returns. ReadFile waits on an empty pipe while another goroutine collects garbage, which moves what nothing
// holds, and only then writes to the pipe. Windows writes the bytes and the count to the addresses it was given.

//go:build windows

package main

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

var churn [][]byte

func garbage() {
	for i := 0; i < 1000; i++ {
		churn = append(churn, make([]byte, 40+i%50))
	}

	churn = nil
}

func send(pipe syscall.Handle, text string) {
	for i := 0; i < 3; i++ {
		garbage()
		runtime.GC()
	}

	var done uint32

	if err := syscall.WriteFile(pipe, []byte(text), &done, nil); err != nil {
		fmt.Println("WriteFile:", err)
	}
}

func main() {
	var pipe [2]syscall.Handle

	if err := syscall.Pipe(pipe[:]); err != nil {
		fmt.Println("Pipe:", err)
		return
	}

	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	lazy := kernel32.NewProc("ReadFile")
	const rounds = 20
	whole := 0

	for i := 0; i < rounds; i++ {
		text := fmt.Sprintf("message %02d", i)
		garbage()
		buf := make([]byte, 64)
		count := make([]uint32, 1)
		go send(pipe[1], text)
		ok, _, _ := lazy.Call(uintptr(pipe[0]), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)),
			uintptr(unsafe.Pointer(&count[0])), 0)

		if ok != 0 && string(buf[:count[0]]) == text {
			whole++
		}
	}

	fmt.Println("LazyProc.Call:", whole, "of", rounds)

	dll := syscall.MustLoadDLL("kernel32.dll")
	proc := dll.MustFindProc("ReadFile")
	whole = 0

	for i := 0; i < rounds; i++ {
		text := fmt.Sprintf("message %02d", i)
		garbage()
		buf := make([]byte, 64)
		var count uint32
		go send(pipe[1], text)

		if ok, _, _ := proc.Call(uintptr(pipe[0]), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)),
			uintptr(unsafe.Pointer(&count)), 0); ok != 0 && string(buf[:count]) == text {
			whole++
		}
	}

	fmt.Println("Proc.Call:", whole, "of", rounds)
}

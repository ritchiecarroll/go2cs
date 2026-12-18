//go:build windows

// WindowsSyscallKeepAliveOrder guards where a system call reads a pointer argument: where the argument stands, as Go
// reads it. A call its statement evaluates first takes the pointer's box ahead of the statement; one after && or in a
// loop condition takes it at the argument, so an operand that changes the pointer first (toLong) is seen, and a loop
// condition reads it again every iteration. lstrlenA reads the string the pointer names.
package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	modkernel32  = syscall.NewLazyDLL("kernel32.dll")
	procLstrlenA = modkernel32.NewProc("lstrlenA")
)

var (
	short = []byte("abc\x00")
	long  = []byte("abcdef\x00")
)

func first(r1, r2 uintptr, e syscall.Errno) uintptr { return r1 }

func both(ok bool) (bool, int) { return ok, 0 }

func toLong(p **byte) bool {
	*p = &long[0]
	return true
}

// The call is the first thing its statement evaluates: a var declaration of several names.
func strlen(b *byte) uintptr {
	var r, _, _ = syscall.SyscallN(procLstrlenA.Addr(), uintptr(unsafe.Pointer(b)))
	return r
}

// After &&, toLong changes the pointer before the call reads it.
func andVar() bool {
	b := &short[0]
	var ok, _ = both(toLong(&b) && first(syscall.SyscallN(procLstrlenA.Addr(), uintptr(unsafe.Pointer(b)))) == 6)
	return ok
}

func andDefine() bool {
	b := &short[0]
	ok := toLong(&b) && first(syscall.SyscallN(procLstrlenA.Addr(), uintptr(unsafe.Pointer(b)))) == 6
	return ok
}

var words = [][]byte{[]byte("a\x00"), []byte("bb\x00"), []byte("ccc\x00"), []byte("\x00"), []byte("e\x00"), []byte("f\x00"),
	[]byte("g\x00"), []byte("h\x00"), []byte("i\x00"), []byte("j\x00"), []byte("k\x00")}

// A loop condition reads the pointer every iteration: the empty word ends the loop at 3. Read once, it never would.
func forCond() int {
	n, b := 0, &words[0][0]
	for n < 10 && first(syscall.SyscallN(procLstrlenA.Addr(), uintptr(unsafe.Pointer(b)))) != 0 {
		n++
		b = &words[n][0]
	}
	return n
}

// The call is the condition's first operand, so the condition spills into the loop body.
func forSpill() int {
	n, b := 0, &words[0][0]
	for first(syscall.SyscallN(procLstrlenA.Addr(), uintptr(unsafe.Pointer(b)))) != 0 && n < 10 {
		n++
		b = &words[n][0]
	}
	return n
}

// A panic the condition guards is a throw: the KeepAlive goes before it, where it is reachable.
func panicEmpty(b *byte) (msg any) {
	defer func() {
		if r := recover(); r != nil {
			msg = r
		}
	}()
	if first(syscall.SyscallN(procLstrlenA.Addr(), uintptr(unsafe.Pointer(b)))) == 0 {
		panic("empty")
	}
	return "nonempty"
}

func panicAnd(i int, b *byte) (msg any) {
	defer func() {
		if r := recover(); r != nil {
			msg = r
		}
	}()
	if i >= 0 && first(syscall.SyscallN(procLstrlenA.Addr(), uintptr(unsafe.Pointer(b)))) == 0 {
		panic("empty")
	}
	return "nonempty"
}

func main() {
	fmt.Println(strlen(&short[0]), strlen(&long[0]))
	fmt.Println(andVar(), andDefine())
	fmt.Println(forCond(), forSpill())
	fmt.Println(panicEmpty(&short[0]), panicEmpty(&words[3][0]), panicAnd(0, &long[0]), panicAnd(0, &words[3][0]))
}

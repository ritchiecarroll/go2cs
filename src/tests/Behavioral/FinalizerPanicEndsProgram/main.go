package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
	"unsafe"
)

// Guards what a finalizer and a cleanup do that go2cs 1.26.12.3 dropped without a word. A panic that
// they do not recover ends the program. And a finalizer can take the address of an array again that
// the program had taken before: the panic that go2cs raised there was dropped with the others, and the
// rest of the finalizer did not run.
//
// The program runs itself again for each case, and prints what the child wrote and its exit code.

type inner struct {
	n   int
	buf [64]byte
}

type obj struct {
	s []int
	p *inner
}

//go:noinline
func number(o *obj) uintptr { return uintptr(unsafe.Pointer(&o.p.buf)) }

//go:noinline
func register(how string) {
	o := &obj{s: make([]int, 3), p: &inner{}}
	switch how {
	case "index":
		runtime.SetFinalizer(o, func(o *obj) {
			fmt.Println("finalizer")
			fmt.Println(o.s[len(how)])
		})
	case "error":
		runtime.SetFinalizer(o, func(o *obj) int {
			defer fmt.Println("deferred")
			panic(errors.New("an error of mine"))
		})
	case "cleanup":
		runtime.AddCleanup(o, func(n int) { panic(fmt.Sprint("cleanup ", n)) }, 3)
	case "nil map":
		runtime.AddCleanup(o, func(m map[int]int) { m[1] = 1 }, nil)
	case "recovered":
		runtime.SetFinalizer(o, func(o *obj) {
			defer func() { fmt.Println("recovered", recover()) }()
			panic("x")
		})
	case "address":
		first := number(o)
		runtime.SetFinalizer(o, func(o *obj) {
			n := number(o)
			*(*byte)(unsafe.Add(unsafe.Pointer(&o.p.buf), 5)) = 7
			fmt.Println("address", n == first, n == number(o), o.p.buf[5])
		})
	}
}

func child(how string) {
	register(how)
	for i := 0; i < 20; i++ {
		runtime.GC()
		time.Sleep(5 * time.Millisecond)
	}
	fmt.Println("main ends")
}

func main() {
	if len(os.Args) > 1 {
		child(os.Args[1])
		return
	}
	self, err := os.Executable()
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, how := range []string{"index", "error", "cleanup", "nil map", "recovered", "address"} {
		var out, report bytes.Buffer
		cmd := exec.Command(self, how)
		cmd.Stdout, cmd.Stderr = &out, &report
		err := cmd.Run()
		line, _, _ := strings.Cut(report.String(), "\n")
		fmt.Printf("%s: %v\n%s%s\n", how, err, out.String(), line)
	}
}

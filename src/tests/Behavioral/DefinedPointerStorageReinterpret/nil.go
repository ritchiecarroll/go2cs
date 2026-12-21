package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"reflect"
	"runtime"
	"strings"
	"time"
)

// A nil PT is the zero value wherever it sits (a variable, a struct field, an array element), and it answers as a nil
// pointer everywhere Go asks: compared with nil, boxed (a typed nil, so not == nil), printed, its address read through
// reflect and %p, and handed to SetFinalizer, which Go refuses with a fatal error. A fatal error cannot be recovered,
// so those two cases run in a child process, and the parent prints its exit code and its fatal line.
type holder struct{ p PT }

func nilArm() {
	var z PT
	var cells [2]PT
	var h holder
	arm("nil zero", func() string {
		return fmt.Sprint(z == nil, cells[1] == nil, h.p == nil, any(z) == nil, any(z) == any(PT(nil)))
	})
	arm("nil print", func() string { return fmt.Sprintf("%p %v %v", z, z, any(z)) })
	arm("nil reflect", func() string {
		v := reflect.ValueOf(z)
		return fmt.Sprint(v.Pointer(), v.IsNil(), v.Kind())
	})
	x := 4
	arm("non-nil %p", func() string { return fmt.Sprint(fmt.Sprintf("%p", PT(&x)) == fmt.Sprintf("%p", &x)) })
	// A PT converted from a nil *int is the same nil as PT's zero value, and a `case nil:` label selects both.
	var q *int
	arm("nil from a nil *int", func() string { return fmt.Sprint(PT(q) == nil, PT(q) == z, any(PT(q)) == any(z)) })
	arm("nil switch", func() string { return classify(z) + " " + classify(PT(q)) + " " + classify(PT(&x)) })
	// A write or a read through a nil PT panics, as through a nil *int; it never reaches storage another nil shares.
	arm("nil write", func() string { return recovered(func() { *z = 1 }) })
	arm("nil read", func() string { return recovered(func() { _ = *z }) })
	arm("nil generic write", func() string { return recovered(func() { setThrough(z, 2) }) })
	arm("nil after", func() string { return fmt.Sprint(z == nil, *PT(&x)) })
}

func recovered(f func()) (msg string) {
	defer func() { msg = fmt.Sprint(recover()) }()
	f()
	return "no panic"
}

func classify(p PT) string {
	switch p {
	case nil:
		return "nil"
	default:
		return fmt.Sprint("live ", *p)
	}
}

// big is past Go's 16-byte tiny allocator, whose objects may share a block and so may never be finalized.
type big struct {
	v   int
	pad [8]int
}

type PB *big

func finalizerChild(shape string) {
	switch shape {
	case "nil":
		fmt.Println("setting a finalizer on a nil PT")
		runtime.SetFinalizer(PT(nil), func(PT) {})
	case "twice":
		c := new(big)
		fmt.Println("setting a finalizer through PB, then through *big")
		runtime.SetFinalizer(PB(c), func(PB) {})
		runtime.SetFinalizer(c, func(*big) {})
		runtime.KeepAlive(c)
	}
	fmt.Println("returned")
}

func childArm(shape string) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0])
	cmd.Env = append(os.Environ(), "DEFINED_PTR_CHILD="+shape)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		fmt.Println("==", shape, "did not finish in time")
		return
	}
	code := 0
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	}
	fmt.Println("==", shape, "exit code", code)
	fmt.Print(stdout.String())
	scanner := bufio.NewScanner(&stderr)
	for scanner.Scan() {
		if line := scanner.Text(); strings.HasPrefix(line, "fatal error: ") {
			fmt.Println(line)
		}
	}
}

// A finalizer set through a defined pointer type runs once its pointee is unreachable, with the PT as its argument.
var collected = make(chan int, 1)

func collectArm() {
	func() {
		c := new(big)
		c.v = 42
		runtime.SetFinalizer(PB(c), func(p PB) { collected <- p.v })
	}()
	for range 100 {
		runtime.GC()
		select {
		case v := <-collected:
			fmt.Println("collected, finalizer ran with", v)
			return
		case <-time.After(20 * time.Millisecond):
		}
	}
	fmt.Println("collected, finalizer did not run")
}

package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
)

type T struct{ m map[string]int }

func names(skip int) string {
	pcs := make([]uintptr, 64)
	n := runtime.Callers(skip, pcs)
	fr := runtime.CallersFrames(pcs[:n])
	var out []string
	for {
		f, more := fr.Next()
		out = append(out, fmt.Sprintf("%s:%d", f.Function, f.Line))
		if !more {
			break
		}
	}
	return strings.Join(out, " ")
}

func fnames(s []byte) string {
	var out []string
	for i, l := range strings.Split(string(s), "\n") {
		if i == 0 || strings.HasPrefix(l, "\t") || l == "" {
			continue
		}
		if k := strings.LastIndex(l, "("); k > 0 {
			l = l[:k]
		}
		out = append(out, l)
	}
	return strings.Join(out, " ")
}

func inner(k int) {
	switch k {
	case 0:
		panic("explicit")
	case 1:
		var t *T
		t.m["a"] = 1
	case 2:
		a := []int{1}
		fmt.Println(a[k])
	case 3:
		panic(errors.New("err"))
	case 4:
		z := 0
		fmt.Println(1 / z)
	case 5:
		var x any = 1
		fmt.Println(x.(string))
	case 6:
		var m map[string]int
		m["a"] = 1
	}
}

func middle(k int) { inner(k) }

func handler(k int) {
	defer func() {
		before := names(0)
		r := recover()
		after := names(0)
		fmt.Println(k, "recovered:", r)
		fmt.Println(" before", before)
		fmt.Println(" after ", after)
		buf := make([]byte, 1<<14)
		buf = buf[:runtime.Stack(buf, false)]
		fmt.Println(" stack ", fnames(buf))
		fmt.Println(" debug ", fnames(debug.Stack()))
		_, _, line, ok := runtime.Caller(2)
		fmt.Println(" caller", line, ok)
	}()
	middle(k)
}

func logIt(r any) {
	if r == nil {
		return
	}
	fmt.Println("helper", r, names(1))
	fmt.Println("helper", fnames(debug.Stack()))
}

func viaHelper() {
	defer func() { logIt(recover()) }()
	middle(0)
}

func named() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v %s", r, names(1))
		}
	}()
	middle(2)
	return
}

func gone() {
	func() {
		defer func() { recover() }()
		middle(0)
	}()
	fmt.Println("gone", names(1))
}

func nested() {
	defer func() {
		r := recover()
		func() {
			defer func() {
				fmt.Println("second", recover(), names(1))
			}()
			middle(3)
		}()
		fmt.Println("first", r, names(1))
	}()
	middle(0)
}

func main() {
	for k := range 7 {
		handler(k)
	}
	viaHelper()
	fmt.Println(named())
	gone()
	nested()
	done := make(chan bool)
	go func() {
		defer close(done)
		viaHelper()
	}()
	<-done
	os.Stdout.Sync()
}

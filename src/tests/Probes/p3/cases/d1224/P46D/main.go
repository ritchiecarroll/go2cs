package main

import (
	"errors"
	"fmt"
	"strings"
	"unsafe"

	"P46D/lib"
)

type handle unsafe.Pointer
type word uintptr

var log []string

func note(s string) int { log = append(log, s); return len(log) }

// 1: a pointer parameter named like a package the file imports, pointed elsewhere.
func repoint(strings, other *strings.Builder) string {
	strings.WriteString("a")
	strings = other
	strings.WriteString("b")
	return strings.String()
}

func repointNil(errors *int, other *int) (r string) {
	defer func() {
		if e := recover(); e != nil {
			r = "panic"
		}
	}()
	*errors = 1
	errors = other
	*errors = 2
	return fmt.Sprint(*errors)
}

// 2: labeled statements at the function's level.
func labeled(limit int) string {
	x := 1
	out := ""
outer:
	for i := 0; i < limit; i++ {
		x := i * 10
		for j := 0; j < 2; j++ {
			if j == 1 {
				continue outer
			}
			out += fmt.Sprint(x, " ")
		}
	}
again:
	y := x + 1
	if y < 3 {
		x = y
		goto again
	}
sw:
	switch x := "inner"; {
	case limit > 0:
		out += x
		break sw
	default:
		out += "never"
	}
	return fmt.Sprint(out, " ", x, " ", y)
}

// 3: a func literal with results, deferred and started.
func deferred() (r int) {
	defer func() int { r += note("plain"); return 1 }()
	defer func(k int) (int, error) { r += note(fmt.Sprint("args ", k)); return k, nil }(note("arg"))
	defer func() (res string) { res = "named"; note(res); return }()
	defer func() any {
		if e := recover(); e != nil {
			note(fmt.Sprint("recovered ", e))
		}
		return nil
	}()
	done := make(chan string)
	go func() error { done <- "go"; return errors.New("dropped") }()
	go func(s string) (string, bool) { done <- s; return s, true }("go args")
	a, b := <-done, <-done
	if a > b {
		a, b = b, a
	}
	note(a + "," + b)
	panic("stop")
}

func main() {
	var b1, b2 strings.Builder
	fmt.Println(1, repoint(&b1, &b2), b1.String(), b2.String(), repointNil(new(int), nil), repointNil(nil, new(int)))
	fmt.Println(2, labeled(2), labeled(0))
	r := deferred()
	fmt.Println(3, r, log)
	// 4: a defined unsafe.Pointer and a uintptr
	v := [2]int64{7, 9}
	h := handle(unsafe.Pointer(&v[0]))
	u := uintptr(h)
	w := word(h)
	h2 := handle(u + unsafe.Sizeof(v[0]))
	h3 := handle(w)
	var zero handle
	fmt.Println(4, u == uintptr(unsafe.Pointer(&v[0])), uintptr(w) == u, *(*int64)(unsafe.Pointer(h2)), *(*int64)(unsafe.Pointer(h3)), uintptr(zero), handle(uintptr(0)) == zero, uintptr(handle(&v[1])) == u+8)
	// 5: another package's name for the empty struct
	s := lib.Set{"k": lib.Mark()}
	var e lib.None
	_, has := s["k"]
	fmt.Println(5, len(s), has, e == lib.Mark(), fmt.Sprintf("%T %v", e, s), unsafe.Sizeof(e))
}

package main

import (
	"fmt"
	"strings"
)

// A declaration of several names takes its values from one call. When that call's argument is itself a multi-value
// call (`var r, n = two(first(three()))`), its results go ahead of the declaration, at package level and in a function.

var vtrace []string

func vnote(s string) { vtrace = append(vtrace, s) }

func vthree() (int, string, error) {
	vnote("three")
	return 1, "a", fmt.Errorf("e")
}

func vfirst(n int, s string, err error) (int, string) {
	vnote("first")
	return n + 1, s + err.Error()
}

func vtwo(n int, s string) (string, int) {
	vnote("two")
	return fmt.Sprint(s, n), n
}

func vone(n int, s string) string { return fmt.Sprint(n, s) }

type vmaker struct{ tag string }

func (m vmaker) two(n int, s string) (string, int) { return m.tag + s, n }

func vmake(tag string) vmaker {
	vnote("make" + tag)
	return vmaker{tag}
}

func vtext(s string) (int, string) { return len(s), s }

func vcall(f func(string) string, n int) (int, string) { return n, f("x") + f("") }

// The relocated form; the field form is in pkglevel.go.
var vr, vn = vtwo(vfirst(vthree()))

var _, vonly = vtwo(vfirst(vthree()))

var vm1, vm2 = vmake("m").two(vfirst(vthree()))

var vaddressed, vplain = vtwo(vfirst(vthree()))

var (
	vg1, vg2 = vtwo(vfirst(vthree())) // in a group
	vg3      = "g3"
)

// An initializer that reads a var declared later. A multi-line string literal in the spread call keeps the leading
// tabs of its lines there.
var vlr, vln = vtwo(vfirst(vlate()))

var vlm1, vlm2 = vmake("l").two(vfirst(vlate()))

var vlt1, vlt2 = vtwo(vtext(fmt.Sprint(vlater) + `line one
	line two
line three`))

var vlone = vone(vtext(fmt.Sprint(vlater) + `line one
	line two
line three`))

var vlfunc = vone(vcall(func(s string) string {
	if s == "" {
		return "empty"
	}
	return s + s
}, vlater))

func vlate() (int, string, error) {
	vnote("late")
	return vlater, "b", fmt.Errorf("f")
}

var vlater = 40

func vflush(label string) {
	fmt.Printf("%s: %s\n", label, strings.Join(vtrace, ","))
	vtrace = nil
}

func varDeclarations(k int) {
	vflush("var package level")
	fmt.Println(vr, vn, vonly, vm1, vm2, vplain, vg1, vg2, vg3)
	p := &vaddressed
	*p += "?"
	fmt.Println(vaddressed)
	fmt.Println(vlr, vln, vlm1, vlm2, vlfunc)
	fmt.Printf("%q %d %q\n", vlt1, vlt2, vlone)

	var a, b = vtwo(vfirst(vthree()))
	var _, c = vmake("n").two(vfirst(vthree()))
	var d, e = vtwo(vfirst(vthree()))
	var f, g = vcall(func(s string) string { return fmt.Sprint(s, k) }, k)
	pd := &d
	*pd += "!"
	fmt.Println(a, b, c, d, e, f, g)
	vflush("var in a function")

	for i := 0; i < 2; i++ {
		var a, b = vtwo(vfirst(vthree()))
		fmt.Println(i, a, b)
	}

	lit := func() string {
		var a, _ = vtwo(vfirst(k, "lit", fmt.Errorf("h")))
		return a
	}

	fmt.Println(lit())

	if a, b := vtwo(vfirst(vthree())); b > 0 {
		var h, j = vtwo(vfirst(vthree()))
		fmt.Println(a, h, j)
	}

	switch {
	case k > 0:
		var h, j = vtwo(vfirst(vthree()))
		fmt.Println(h, j)
	}

	vflush("var in nested blocks")
}

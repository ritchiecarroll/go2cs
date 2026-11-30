package main

import (
	"fmt"
	"strings"
)

// A spread in the right operand of && or ||, or in a switch case, runs only when Go reaches it: neither its callee
// nor its argument call may move ahead of the statement. Its own trace and helpers.

var strace []string

func snote(s string) { strace = append(strace, s) }

func sflush(label string, ok bool) {
	fmt.Printf("%s %v: %s\n", label, ok, strings.Join(strace, ","))
	strace = nil
}

func sg() (int, int) {
	snote("sg")
	return 1, 2
}

func sf(a, b int) bool {
	snote("sf")
	return a+b == 3
}

func spick() func(int, int) bool {
	snote("spick")
	return sf
}

type sacc struct{ n int }

func (a sacc) add(x, y int) bool {
	snote("add")
	return a.n+x+y == 3
}

func smk() sacc {
	snote("smk")
	return sacc{}
}

func spair[T any](v T) (T, T) {
	snote("spair")
	return v, v
}

func ssame[T comparable](a, b T) bool {
	snote("ssame")
	return a == b
}

func sarg(b bool) bool {
	snote("sarg")
	return b
}

func sret(ok bool) bool { return ok && sf(sg()) }

// A package-level initializer.
var sT = true
var pkgAndCallee = sT && spick()(sg())
var pkgOrReceiver = !sT || smk().add(sg())

func printShortCircuit() {
	fmt.Printf("short-circuit package level %v %v: %s\n", pkgAndCallee, pkgOrReceiver, strings.Join(strace, ","))
	strace = nil

	for _, ok := range []bool{false, true} {
		if ok && sf(sg()) {
			snote("then")
		}
		sflush("and", ok)

		if ok && spick()(sg()) {
			snote("then")
		}
		sflush("and callee", ok)

		x := ok || smk().add(sg())
		sflush(fmt.Sprintf("or receiver %v", x), ok)

		y := !ok || sf(sg())
		sflush(fmt.Sprintf("or %v", y), ok)

		if ok && (true || sf(sg())) && sf(sg()) {
			snote("then")
		}
		sflush("nested", ok)

		if ok && sf(sg()) || spick()(sg()) {
			snote("then")
		}
		sflush("mixed", ok)

		sret(ok)
		sflush("return", ok)

		sarg(ok && sf(sg()))
		sflush("argument", ok)

		z := ok && ssame(spair("s"))
		sflush(fmt.Sprintf("generic %v", z), ok)

		w := sf(sg()) && ok
		sflush(fmt.Sprintf("left operand %v", w), ok)

		n := 0
		for n < 2 && (ok || sf(sg())) {
			n++
		}
		sflush("for", ok)

		switch {
		case ok && sf(sg()):
			snote("case 1")
		case spick()(sg()):
			snote("case 2")
		}
		sflush("case", ok)

		switch ok {
		case sf(sg()):
			snote("tag 1")
		case smk().add(sg()):
			snote("tag 2")
		}
		sflush("tagged case", ok)

		func() {
			defer func(b bool) { snote(fmt.Sprint("deferred ", b)) }(ok && sf(sg()))
			snote("body")
		}()
		sflush("defer argument", ok)
	}
}

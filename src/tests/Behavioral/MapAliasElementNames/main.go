// Regression test: a package-level type alias whose target is a MAP renders the map's key and value
// through the same per-depth naming as a slice, array or channel target (P3 FOUND, seat 3b,
// 2026-12-08). The map fell through to the type's Go string, so its key and value lost what every
// other composite gets: a cross-package type kept its Go path (`go.os.Signal`, CS0234), a lifted
// anonymous struct stayed raw Go (`go.struct{n int}`), and a cross-package GENERIC value dropped the
// map entirely (`go.atomic.Pointer<Local>`). The test-variant twin (a map alias of a function-local
// type in a Test func, CS0426) is pinned by the converter unit test and the ConvertedTestHarness.
package main

import (
	"fmt"
	"os"
	"sort"
	"sync/atomic"
	"syscall"
)

type Local int

type (
	signals  = map[string]os.Signal
	keyed    = map[os.Signal]Local
	anon     = map[string]struct{ n int }
	pointers = map[string]*atomic.Pointer[Local]
	nested   = []map[string]os.Signal
	deep     = map[string]map[string]struct{ label string }
	locals   = map[string]Local
)

func main() {
	var s signals = signals{"int": syscall.SIGINT}
	fmt.Println("signals:", len(s), s["int"])

	// Written by index: a map LITERAL with an interface key does not convert the key (a separate finding).
	var k keyed = keyed{}
	k[syscall.SIGTERM] = 7
	fmt.Println("keyed:", k[syscall.SIGTERM])

	var a anon = anon{"x": {n: 3}}
	fmt.Println("anon:", a["x"].n)

	l := Local(42)
	var p pointers = pointers{"p": {}}
	p["p"].Store(&l)
	fmt.Println("pointers:", *p["p"].Load())

	var ns nested = nested{{"hup": syscall.SIGHUP}}
	fmt.Println("nested:", len(ns), ns[0]["hup"])

	var d deep = deep{"outer": {"inner": {label: "ok"}}}
	fmt.Println("deep:", d["outer"]["inner"].label)

	var m locals = locals{"b": 2, "a": 1}
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Println("locals:", key, m[key])
	}
}

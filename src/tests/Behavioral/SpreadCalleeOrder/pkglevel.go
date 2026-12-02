package main

import (
	"fmt"
	"strings"
)

// A package-level initializer keeps Go's order too: the callee or receiver call runs before the spread call. Its
// own trace, since package vars initialize before main.

var ptrace []string

func pnote(s string) { ptrace = append(ptrace, s) }

func pg() (int, int) {
	pnote("pg")
	return 1, 2
}

func ppick() func(int, int) int {
	pnote("ppick")
	return func(a, b int) int { return a + b }
}

type pacc struct{ n int }

func (a pacc) add(x, y int) int { return a.n + x + y }

func pmk() pacc {
	pnote("pmk")
	return pacc{n: 30}
}

// The field form: a package var whose initializer C#'s textual static-field order can run.
var pkgCallee = ppick()(pg())

var pkgReceiver = pmk().add(pg())

// A var group.
var (
	pkgGroupCallee   = ppick()(pg())
	pkgGroupReceiver = pmk().add(pg())
)

// The relocated form: the initializer reads a var declared later, so it runs in an init method.
var pkgRelocated = ppick()(pgLater())

func pgLater() (int, int) {
	pnote("pgLater")
	return pkgLater, pkgLater + 1
}

var pkgLater = 5

func printPackageLevel() {
	fmt.Println(pkgCallee, pkgReceiver, pkgGroupCallee, pkgGroupReceiver, pkgRelocated)
	fmt.Printf("package level: %s\n", strings.Join(ptrace, ","))
}

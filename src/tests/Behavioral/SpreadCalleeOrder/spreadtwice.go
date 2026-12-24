package main

import "fmt"

// A statement with more than one spread, or with a spread beside an operand that a call writes: an operand that holds a
// spread moves ahead of what follows it, and the calls it holds to the left of its own spread move before it.

var wtotal int

func wh(n int) int { lnote(fmt.Sprint("h", n)); wtotal += n; return n }

func wg(n int) (int, int) { lnote(fmt.Sprint("g", n)); return n, n + 1 }

func wf(a, b int) int { lnote(fmt.Sprint("f", a)); return a + b }

func wk(a, b int) int { lnote(fmt.Sprint("k", a)); return a + b }

func wok(n int) bool { lnote(fmt.Sprint("ok", n)); return n%2 == 1 }

type wpair struct{ a, b int }

func (p wpair) two() (int, int) { lnote("two"); return p.a, p.b }

func wmk(n int) wpair { lnote(fmt.Sprint("mk", n)); return wpair{n, 1} }

var wpkgA, wpkgB = wk(wh(1), wf(wg(2))), wf(wg(3))

func wreturns() (bool, int) { return wh(1) == wf(wg(0)) && wok(3), wf(wg(4)) }

func printTwoSpreads() {
	fmt.Println(wpkgA, wpkgB)
	ltrace = nil

	fmt.Println(wk(wh(1), wf(wg(2))), wf(wg(3)))
	lflush("argument, later spread")
	fmt.Println(len(append([]int{wh(1)}, wf(wg(2)))), wf(wg(3)))
	lflush("append, later spread")
	fmt.Println(min(wh(1), wf(wg(2))), []int{1, 2, 3, 4, 5}[wh(1):wf(wg(1))], any(wh(4)+wf(wg(1))).(int), wf(wg(3)))
	lflush("min, slice, assertion")
	a, b := wh(1) == wf(wg(0)) && wok(3), wf(wg(4))
	lflush("and, later spread")
	c, d := wh(2) == wf(wg(0)) || wok(4) || wok(5), wf(wg(4))
	lflush("or, later spread")
	fmt.Println(wreturns())
	lflush("return")
	e := wf(wg(wk(wh(1), wf(wmk(wh(2)).two()))))
	lflush("spread in a spread")
	fmt.Println(a, b, c, d, e)

	// What a statement reads beside its calls: the map literal and the && move as units, in Go's order inside.
	v, w := map[int]int{wh(1): 1, 2: wf(wg(2))}[2], wh(5)
	lflush("map literal of two")
	x, y := map[int]int{wh(1): wh(2), 2: wf(wg(wh(3)))}[2]+wtotal, wf(wg(wh(4)))
	lflush("map literal and a read")
	z, ok := wtotal+wh(1), wh(2) == wf(wg(0)) && wok(3)
	lflush("read, then and")
	s := []int{wk(wtotal, wh(2)), wf(wg(wh(3))), wk(wh(4), wf(wg(5))), wf(wg(6))}
	lflush("read before every spread")
	fmt.Println(v, w, x, y, z, ok, s)

	defer func() { lflush("two spreads deferred") }()
	defer wk(wk(wh(1), wf(wg(2))), wf(wg(3)))
	lflush("two spreads at defer")
}

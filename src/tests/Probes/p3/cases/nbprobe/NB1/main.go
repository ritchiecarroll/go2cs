package main

import (
	"errors"
	"fmt"
	"strings"
)

type Flag bool

type pt struct{ x, y int }

type holder struct {
	on Flag
	n  int
	m  map[string]Flag
	ch chan Flag
}

func (h holder) ok() Flag { return h.on }

func gt(a, b int) bool { return a > b }

func ints(f Flag, i, j int) Flag        { return f && i > j }
func intsOr(f Flag, i, j int) Flag      { return f || i <= j }
func leftCmp(f Flag, i, j int) Flag     { return i != j && f }
func bothCmp(i, j, k int) Flag          { var f Flag = true; return f && i < j && j < k }
func arith(f Flag, x, y int) Flag       { return f && x+1 > y*2 }
func shift(f Flag, n uint, m int) Flag  { return f && 1<<n > m }
func strs(f Flag, s string) Flag        { return f && s == "a" || s != "" && f }
func nilPtr(f Flag, p *int) Flag        { return f && p != nil }
func errNil(f Flag, err error) Flag     { return f || err == nil }
func parenGo(f Flag, i, j int) Flag     { return f && (i > j) }
func notCmp(f Flag, i, j int) Flag      { return f && !(i > j) }
func nestedOr(f Flag, i, j, k int) Flag { return f && (i > j || j > k) }
func call(f Flag, i, j int) Flag        { return f && Flag(gt(i, j)) && i != j }
func method(h holder, i int) Flag       { return h.ok() && i > h.n }
func field(h *holder, i int) Flag       { return h.on && i > h.n && h.m["k"] }
func recv(h holder, i int) Flag         { return <-h.ch && i > 0 }
func conv(f Flag, i, j int) Flag        { return f && Flag(i > j) }
func flagsEq(f, g Flag, i int) Flag     { return f && g == true && i == 0 }
func strFn(f Flag, s string) Flag       { return f && strings.HasPrefix(s, "(") == true }
func byteCmp(f Flag, s string) Flag     { return f && len(s) > 0 && s[0] == '(' }
func floatCmp(f Flag, x float64) Flag   { return f && x*2 >= 1.5 }
func ifaceEq(f Flag, a, b any) Flag     { return f && a == b }
func structEq(f Flag, a, b pt) Flag     { return f && a == b || a != b && !f }
func arrEq(f Flag, a, b [2]int) Flag    { return f && a == b }
func untypedConst(f Flag) Flag          { return f && 1 < 2 }

func ifCond(f Flag, i, j int) string {
	if f && i > j {
		return "yes"
	}
	return "no"
}

func forCond(f Flag, n int) int {
	c := 0
	for i := 0; f && i < n; i++ {
		c++
	}
	return c
}

func assign(f Flag, i, j int) Flag {
	g := f && i > j
	g = g || j > 10
	var h Flag = i > j && f
	return g && h
}

func switchTrue(f Flag, i int) string {
	switch Flag(true) {
	case f && i > 3:
		return "big"
	case f || i < 0:
		return "neg-or-f"
	}
	return "none"
}

func arg(f Flag, i, j int) string { return fmt.Sprint(f && i > j, f || i > j) }

func main() {
	one := 1
	h := holder{on: true, n: 2, m: map[string]Flag{"k": true}, ch: make(chan Flag, 2)}
	h.ch <- true
	h.ch <- false
	fmt.Println(ints(true, 2, 1), ints(true, 1, 2), ints(false, 2, 1), intsOr(false, 1, 2), intsOr(false, 3, 2))
	fmt.Println(leftCmp(true, 1, 2), leftCmp(true, 2, 2), bothCmp(1, 2, 3), bothCmp(1, 3, 2))
	fmt.Println(arith(true, 4, 2), arith(true, 1, 2), shift(true, 3, 7), shift(true, 3, 8))
	fmt.Println(strs(true, "a"), strs(false, "a"), strs(true, ""), strs(true, "b"))
	fmt.Println(nilPtr(true, &one), nilPtr(true, nil), errNil(false, nil), errNil(false, errors.New("e")))
	fmt.Println(parenGo(true, 2, 1), notCmp(true, 2, 1), notCmp(true, 1, 2), nestedOr(true, 1, 3, 2), nestedOr(true, 1, 2, 3))
	fmt.Println(call(true, 2, 1), call(true, 1, 2), method(h, 3), method(h, 1), field(&h, 3), field(&h, 2))
	fmt.Println(recv(h, 1), recv(h, 1), conv(true, 2, 1), conv(true, 1, 2), flagsEq(true, true, 0), flagsEq(true, false, 0))
	fmt.Println(strFn(true, "(x"), strFn(true, "x"), byteCmp(true, "(x"), byteCmp(true, ""), floatCmp(true, 0.75), floatCmp(true, 0.5))
	fmt.Println(ifaceEq(true, 1, 1), ifaceEq(true, 1, "1"), structEq(true, pt{1, 2}, pt{1, 2}), structEq(false, pt{1, 2}, pt{2, 1}), structEq(true, pt{1, 2}, pt{2, 1}))
	fmt.Println(arrEq(true, [2]int{1, 2}, [2]int{1, 2}), arrEq(true, [2]int{1, 2}, [2]int{2, 1}), untypedConst(true), untypedConst(false))
	fmt.Println(ifCond(true, 2, 1), ifCond(true, 1, 2), forCond(true, 3), forCond(false, 3))
	fmt.Println(assign(true, 2, 1), assign(true, 1, 20), assign(false, 2, 1), switchTrue(true, 5), switchTrue(false, -1), switchTrue(false, 1))
	fmt.Println(arg(true, 2, 1), arg(false, 1, 2))
}

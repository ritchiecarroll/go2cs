package main

import "fmt"

type Flag bool

type Flag2 Flag

type rec struct {
	ok Flag
	n  int
}

func deref(p *Flag, i, j int) Flag        { return *p && i > j }
func derefR(p *Flag, i, j int) Flag       { return i > j || *p }
func parens(f Flag, i, j int) Flag        { return f && (i) > (j) }
func parenCmp(f Flag, s, t string) Flag   { return f && (s == "(") == (t == ")") }
func noFlagOperand(i, j, k int) Flag      { return i > j && j > k }
func ctxVar(i, j, k int) Flag             { var f Flag = i > j || j > k; return f }
func lit(i, j int) rec                    { return rec{ok: i > j && j != 0, n: i} }
func fieldSet(r *rec, i int)              { r.ok = r.ok && i > r.n }
func second(f Flag2, i, j int) Flag2      { return f && i > j }
func closure(f Flag, i int) func(int) Flag { return func(j int) Flag { return f && i > j || j == 0 } }
func mixed(f Flag, i, j int) bool         { return bool(f && i > j) && j < i }
func index(fs []Flag, i int) Flag         { return fs[i] && i < len(fs)-1 }
func three(f Flag, i, j, k int) Flag      { return i < j && f && j < k }
func sub(f Flag, i, j int) Flag           { return f && i-j > 0 == true }

func main() {
	t, fl := Flag(true), Flag(false)
	fmt.Println(deref(&t, 2, 1), deref(&t, 1, 2), deref(&fl, 2, 1), derefR(&fl, 1, 2), derefR(&t, 1, 2))
	fmt.Println(parens(t, 2, 1), parens(t, 1, 2), parenCmp(t, "(", ")"), parenCmp(t, "(", "x"), parenCmp(t, "x", "y"))
	fmt.Println(noFlagOperand(3, 2, 1), noFlagOperand(3, 2, 2), ctxVar(1, 2, 1), ctxVar(1, 2, 2))
	fmt.Println(lit(2, 1), lit(2, 0), lit(1, 2))
	r := rec{ok: true, n: 3}
	fieldSet(&r, 5)
	fmt.Print(r, " ")
	fieldSet(&r, 1)
	fmt.Println(r)
	fmt.Println(second(true, 2, 1), second(true, 1, 2), closure(t, 3)(2), closure(t, 3)(4), closure(fl, 3)(0))
	fmt.Println(mixed(t, 2, 1), mixed(t, 1, 2), index([]Flag{true, true}, 0), index([]Flag{true, true}, 1))
	fmt.Println(three(t, 1, 2, 3), three(fl, 1, 2, 3), three(t, 2, 1, 3), sub(t, 2, 1), sub(t, 1, 2))
}

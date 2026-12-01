package main

import "fmt"

type R struct{ n int }

func capPlain(xs ...int) int        { return cap(xs) }
func capParen(xs ...int) int        { return cap((xs)) }
func capBoth(xs ...int) (int, int)  { return len(xs), cap(xs) }
func capPrint(xs ...int)            { fmt.Println(len(xs), cap(xs)) }
func capG[T any](xs ...T) int       { return cap(xs) }
func (r R) capM(xs ...int) int      { return cap(xs) + r.n }
func capClosure(xs ...int) int      { f := func() int { return cap(xs) }; return f() }
func capLoop(xs ...int) (n int) {
	for i := 0; i < cap(xs); i++ {
		n++
	}
	return
}
func capIf(xs ...string) string {
	if cap(xs) > len(xs) {
		return "room"
	}
	return "full"
}
func capRange(xs ...int) (n int) {
	for range cap(xs) {
		n++
	}
	return
}
func lenOnly(xs ...int) int { return len(xs) + xs[0] }
func capStr(xs ...any) int  { return cap(xs) }

func main() {
	s := make([]int, 2, 7)
	fmt.Println(capPlain(s...), capParen(s...), capG(s...), R{1}.capM(s...), capClosure(s...), capLoop(s...), capRange(s[:1:4]...))
	fmt.Println(capBoth(s...))
	capPrint(s[:1:4]...)
	fmt.Println(capIf(make([]string, 1, 3)...), capIf([]string{"a"}...), lenOnly(s...), capStr(make([]any, 0, 5)...))
	fmt.Println(capPlain(1, 2, 3), capPlain(), capPlain(nil...))
}

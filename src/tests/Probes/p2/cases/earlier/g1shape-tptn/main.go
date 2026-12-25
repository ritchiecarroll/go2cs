package main

import "fmt"

type P struct{ x int }

func intoAny[E any](e E) any { return e }

func intoArgs[E any](e E) string { return fmt.Sprint(e) }

func intoSlot[E any](e E) []any { return []any{e} }

func main() {
	var p *P
	fmt.Println(intoAny(p) == nil, intoArgs(p), intoSlot(p))
}

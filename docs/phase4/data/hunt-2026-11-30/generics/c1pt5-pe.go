package main

import "fmt"

type IntPtr *int

// A methodless parameter whose constraint is the approximate pointer term: a named pointer type satisfies it.
func get[T any, P ~*T](p P) T        { return *p }
func set[T any, P ~*T](p P, v T)     { *p = v }
func same[T any, P ~*T](a, b P) bool { return a == b }

func main() {
	x := 3
	var ip IntPtr = &x
	set(ip, 9)
	fmt.Println(get(&x), get(ip), same(ip, IntPtr(&x)))
}

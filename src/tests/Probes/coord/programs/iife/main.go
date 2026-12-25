package main

import "fmt"

type printer func(string, ...any) (int, error)

type upper func(string) string

func up(s string) string { return s + "!" }

func main() {
	func(u upper) { fmt.Println(u("method group")) }(up)
	func(p printer) { p("%s\n", "arg") }(fmt.Printf)
}

type num int

func (n num) add(k int) int { return int(n) + k }

type adder func(num, int) int

func init() {
	v := up
	func(u upper) { fmt.Println(u("a variable")) }(v)
	var d upper = up
	func(f func(string) string) { fmt.Println(f("a defined type")) }(d)
	func(a adder) { fmt.Println(a(2, 3)) }(num.add)
	func(u upper, k int) { fmt.Println(u == nil, k) }(nil, 1)
	var none func(string) string
	func(u upper) { fmt.Println(u == nil) }(none)
	func(u upper) { fmt.Println(u("a literal")) }(func(s string) string { return s })
}

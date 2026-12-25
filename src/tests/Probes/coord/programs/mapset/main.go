package main

import "fmt"

type W func(string) int

type num int

func (n num) add(s string) int { return int(n) + len(s) }

type adder func(num, string) int

type T struct{ m map[string]W }

func one(s string) int { return len(s) }

func get() map[string]W { return shared }

var shared = map[string]W{}

func main() {
	mm := map[string]map[int]W{"x": {}}
	mm["x"][1] = one
	mm["x"][2] = func(s string) int { return -len(s) }
	plain := one
	mm["x"][3] = plain
	var un func(string) int = one
	mm["x"][4] = un
	mm["x"][5] = num(5).add
	mm["x"][6] = nil
	var none func(string) int
	mm["x"][7] = none
	fmt.Println(mm["x"][1]("a"), mm["x"][2]("ab"), mm["x"][3]("abc"), mm["x"][4]("abcd"), mm["x"][5]("abcde"), mm["x"][6] == nil, mm["x"][7] == nil)
	t := T{m: map[string]W{}}
	t.m["a"] = un
	(&t).m["b"] = plain
	get()["c"] = un
	get()["d"] = one
	ma := map[int]map[int]adder{0: {}}
	ma[0][0] = num.add
	fmt.Println(t.m["a"]("x"), t.m["b"]("xy"), shared["c"]("xyz"), shared["d"](""), ma[0][0](3, "abc"))
	back := map[int]map[int]func(string) int{0: {}}
	back[0][1] = mm["x"][1]
	var w W = one
	back[0][2] = w
	back[0][3], back[0][4] = w, nil
	fmt.Println(back[0][1]("q"), back[0][2]("qq"), back[0][3]("qqq"), back[0][4] == nil)
}

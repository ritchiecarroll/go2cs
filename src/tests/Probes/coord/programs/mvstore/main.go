package main

import "fmt"

type tally struct{ n int }

func (t tally) get() int { return t.n }

type box struct{ f func() int }

func main() {
	t := tally{1}
	one := map[string]func() int{}
	one["get"] = t.get
	t.n = 2
	two := []map[string]func() int{{}}
	two[0]["get"] = t.get
	t.n = 3
	var b box
	b.f = t.get
	t.n = 4
	var f func() int
	f = t.get
	t.n = 5
	if true {
		one["in"] = t.get
		t.n = 6
	}
	fmt.Println(one["get"](), two[0]["get"](), b.f(), f(), one["in"](), t.n)
}

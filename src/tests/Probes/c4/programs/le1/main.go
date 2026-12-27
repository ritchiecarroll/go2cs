package main

import "fmt"

var log []string

func say(s string, n int) int { log = append(log, s); return n }
func arr(s string) [2]int     { log = append(log, s); return [2]int{1, 2} }

type Fun func()

func show(id string, f func()) {
	log = nil
	defer func() { fmt.Println(id, log, recover()) }()
	f()
}

func main() {
	a, g := [3]int{}, [2][2]int{}
	var b [2]int
	show("blank", func() { _, a[say("index", 1)] = arr("right"), 1 })
	show("two on the left", func() { a[say("first", 1)], g[say("second", 0)] = say("right", 5), b })
	show("array on the left", func() { g[say("index", 1)], a[0] = arr("right"), 1 })
	show("numbers", func() { a[say("index", 1)], a[0] = say("right", 1), 1 })
	show("one", func() { g[say("index", 1)] = arr("right") })
	show("struct", func() { m := map[any]int{}; m[Fun(nil)] = 1 })
	show("struct read", func() { m := map[any]int{1: 1}; _ = m[Fun(nil)] })
}

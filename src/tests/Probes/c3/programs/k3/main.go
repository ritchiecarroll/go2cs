package main

import "fmt"

var log []string

var debug = false
var _ = func() int { debug = true; log = append(log, "blank"); return 0 }()
var level = debug

var registry = map[string]int{}
var _ = register("a")
var _ = register("b")
var count = len(registry)
var first = count

var name = "early"
var changed = change()
var after = name
var pair, other = name, len(name)

func register(s string) int { registry[s] = len(registry); return 0 }
func change() bool          { name = "late"; return true }

var n = 1
var bump = func() int { n++; return n }()
var seen = n
var ptr = &n
var deref = *ptr

func main() {
	fmt.Println(debug, level, log)
	fmt.Println(len(registry), count, first)
	fmt.Println(name, changed, after, pair, other)
	fmt.Println(n, bump, seen, deref)
}

package main

import "fmt"

var OfFunc = func() []struct{ F8 int } { return []struct{ F8 int }{{1}, {2}} }

var Takes = func(m map[string]struct{ F9 int }, more ...*[]interface{ G() int }) int { return len(m) + len(more) }

func main() {
	kind(OfFunc())
	kind(map[string]struct{ F9 int }{"a": {1}})
	kind(new([]interface{ G() int }))
	fmt.Println(Takes(nil, nil))
}

package main

import "fmt"

var A = trace("A", B+1)
var hooks = []func(){func() { log = append(log, "hook0") }}

func init() { log = append(log, "a.init"); hooks = append(hooks, late) }

type item struct{ a int }

func (i item) String() string { return fmt.Sprint("top", i.a) }
func locA() any {
	type item struct{ a int }
	return item{1}
}

var _ fmt.Stringer = item{}
var tab = [...]struct {
	n string
	f func(int) int
}{{"dbl", dbl}, {"neg", func(i int) int { return -i }}}

func dbl(i int) int { return i * scale }

var scale = compute()

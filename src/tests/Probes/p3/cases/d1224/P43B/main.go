// Stores into an indexed target beside calls, and deferred calls whose receiver is a place reached through a call.
package main

import (
	"fmt"
	"strings"
)

var out []string

func note(parts ...any) { out = append(out, fmt.Sprint(parts...)) }

func flush(tag any) {
	fmt.Println(tag, strings.Join(out, " | "))
	out = nil
}

type box struct{ n int }

type outer struct {
	box
	in  *box
	arr [2]box
}

type shower interface{ show(int) }

func (b box) show(n int)   { note("show ", b.n, " ", n) }
func (b *box) pshow(n int) { note("pshow ", b.n, " ", n) }

var list = []box{{n: 10}, {n: 20}}
var i0 int

func idx(i int) int       { note("idx ", i); return i }
func key(s string) string { note("key ", s); return s }
func val(n int) int       { note("val ", n); i0 = 1; return n }
func two(n int) (int, int) {
	note("two ", n)
	list[1].n++
	return n, n + 1
}
func sum(x ...int) int       { return len(x)*100 + x[0] }
func sl() []int              { note("sl"); return make([]int, 3) }
func mp() map[string]int     { note("mp"); return map[string]int{} }
func bs(s string) []byte     { note("bs ", s); return []byte(s) }
func ob(n int) *outer        { note("ob ", n); return &outer{box: box{n}, in: &box{n + 1}, arr: [2]box{{n + 2}, {n + 3}}} }
func nilShower() shower      { note("nilShower"); return nil }
func nilBox() *box           { note("nilBox"); return nil }
func try(f func()) {
	defer func() {
		if r := recover(); r != nil {
			note("panic")
		}
	}()
	f()
}

func main() {
	// 1: stores into slices, arrays and maps whose index is a call, a variable the value's call changes, or a constant
	s, a, m := make([]int, 4), [4]int{}, map[string]int{}
	p := &a
	s[idx(1)] = sum(two(1))
	a[idx(2)] = val(2)
	p[idx(3)] = sum(two(3))
	m[key("a")] = sum(two(4))
	i0 = 0
	s[i0] = val(5)
	i0 = 0
	a[i0], s[idx(2)] = val(6), val(7)
	s[idx(3)], m[key("b")] = two(8)
	flush(fmt.Sprint(1, " ", s, a, m))

	// 2: targets reached through a call, nested maps, an element's field, a string of bytes as the key
	mm := map[string]map[string]int{"x": {}}
	var grid [2][2]int
	bx := []box{{}, {}}
	sl()[idx(0)] = val(1)
	mp()[key("k")] = sum(two(2))
	mm[key("x")][key("y")] = sum(two(3))
	grid[idx(1)][idx(0)] = val(4)
	bx[idx(1)].n = sum(two(5))
	mm["x"][string(bs("z"))] = val(6)
	m[string(bs("c"))], m[string(bs("d"))] = two(7)
	s[idx(0)] += sum(two(8))
	m[string(bs("c"))] <<= uint(val(1))
	flush(fmt.Sprint(2, " ", mm, grid, bx, m, s))

	// 3: deferred calls whose receiver is a place reached through a call or an index
	func() {
		list = []box{{n: 10}, {n: 20}}
		defer list[idx(1)].pshow(sum(two(1)))
		defer ob(3).show(sum(two(2)))
		defer ob(4).in.pshow(sum(two(3)))
		defer ob(5).arr[idx(1)].show(sum(two(4)))
		defer ob(6).box.pshow(sum(two(5)))
		defer (&list[idx(0)]).pshow(sum(two(6)))
		defer shower(ob(7)).show(sum(two(7)))
	}()
	flush(3)

	// 4: a nil receiver: where the statement stops
	try(func() { defer nilShower().show(sum(two(1))) })
	try(func() { defer nilBox().pshow(sum(two(2))) })
	try(func() { defer nilBox().show(sum(two(3))) })
	try(func() { var f func(int); defer f(sum(two(4))) })
	flush(4)
}

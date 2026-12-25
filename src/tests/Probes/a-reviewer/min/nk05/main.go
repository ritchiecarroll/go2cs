// Names the converted code's own runtime library uses.
package main

import "fmt"

type slice struct{ n int }
type array []int
type channel chan int
type nint string
type builtin struct{}
type ж struct{ v int }
type sstring []string
type rune2 = rune

func (builtin) len(s string) int { return -len(s) }

func append2(s slice, v int) slice { s.n += v; return s }

func main() {
	slice2 := slice{1}
	var arr array = array{1, 2}
	ch := make(channel, 1)
	ch <- 5
	var n nint = "nint"
	var b builtin
	z := ж{3}
	p := &z
	p.v++
	Ꮡz := 10
	Ꮡ := 11
	ʗ1 := 12
	ᴛ1 := 13
	Δx := 14
	evalᴛ1 := 15
	defer_ := 16
	ok, err, _1, __ := true, error(nil), 1, 2
	go_ := "go"
	make_, new_, len_ := 1, 2, 3
	func_, type_, var_, range_, chan_, map_, select_, fallthrough_, package_, import_ := 1, 2, 3, 4, 5, 6, 7, 8, 9, 10
	fmt.Println(append2(slice2, 2), arr, <-ch, n, b.len("abc"), z, *p, Ꮡz, Ꮡ, ʗ1, ᴛ1, Δx, evalᴛ1, defer_, ok, err, _1, __, go_, make_+new_+len_, func_+type_+var_+range_+chan_+map_+select_+fallthrough_+package_+import_, sstring{"a"}, rune2('a'))
	fmt.Println(fmt.Sprintf("%T %T %T %T %T %T", slice2, arr, ch, n, b, z))
}

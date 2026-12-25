package main

import (
	"fmt"

	"example.com/hn5/lib"
)

type mv struct{ n int }

func (v mv) A() int      { return v.n }
func (v mv) B() int      { return v.n * 2 }
func (v mv) C() string   { return "ccc"[:v.n%3] }
func (v mv) D(a int) int { return v.n + a }
func (v mv) E() []int    { return make([]int, v.n%4) }

type mp struct{ n int }

func (v *mp) A() int      { return v.n * 3 }
func (v *mp) B() int      { return v.n * 5 }
func (v *mp) C() string   { return "pp"[:v.n%2] }
func (v *mp) D(a int) int { return v.n * a }
func (v *mp) E() []int    { return make([]int, v.n%5) }

type mi int

func (v mi) A() int      { return int(v) }
func (v mi) B() int      { return int(v) * 7 }
func (v mi) C() string   { return "xyz"[:int(v)%3] }
func (v mi) D(a int) int { return int(v) - a }
func (v mi) E() []int    { return nil }

func is[T any](v any) bool { _, ok := v.(T); return ok }

func p0() {
	{
		var x func() *lib.G12[mv] = lib.F0[mv](mv{3})
		fmt.Println(1, is[func() *lib.G12[mv]](x))
	}
	{
		x := lib.F0[mv](mv{3})
		y := x()
		fmt.Println(1, y.Sum(), is[*lib.G12[mv]](y), is[lib.G12[mv]](y), is[func() *lib.G12[mv]](x))
	}
	{
		var f func(mv) func() *lib.G12[mv] = lib.F0[mv]
		fmt.Println(1, is[func() *lib.G12[mv]](f(mv{3})))
	}
	{
		var x func() *lib.G12[mi] = lib.F0[mi](mi(4))
		fmt.Println(2, is[func() *lib.G12[mi]](x))
	}
	{
		x := lib.F0[mi](mi(4))
		y := x()
		fmt.Println(2, y.Sum(), is[*lib.G12[mi]](y), is[lib.G12[mi]](y), is[func() *lib.G12[mi]](x))
	}
	switch v := any(lib.F0[mi](mi(4))).(type) {
	case func() *lib.G12[mi]:
		fmt.Println(2, "own")
		_ = v
	default:
		fmt.Println(2, "default")
	}
	{
		var x func() *lib.G12[*lib.Ptr] = lib.F0(lib.NewPtr(7))
		fmt.Println(3, is[func() *lib.G12[*lib.Ptr]](x))
	}
	{
		x := lib.F0(lib.NewPtr(7))
		y := x()
		fmt.Println(3, y.Sum(), is[*lib.G12[*lib.Ptr]](y), is[lib.G12[*lib.Ptr]](y), is[func() *lib.G12[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) func() *lib.G12[*lib.Ptr] = lib.F0[*lib.Ptr]
		fmt.Println(3, is[func() *lib.G12[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	switch v := any(lib.F0(lib.NewPtr(7))).(type) {
	case func() *lib.G12[*mp]:
		fmt.Println(3, "other")
	case func() *lib.G12[*lib.Ptr]:
		fmt.Println(3, "own")
		_ = v
	default:
		fmt.Println(3, "default")
	}
	{
		var x *lib.G7[mi] = lib.F1(mi(4))
		fmt.Println(4, is[*lib.G7[mi]](x))
	}
	{
		x := lib.F1(mi(4))
		y := x
		fmt.Println(4, y.Sum(), is[*lib.G7[mi]](y), is[lib.G7[mi]](y), is[*lib.G7[mi]](x))
	}
	{
		var f func(mi) *lib.G7[mi] = lib.F1[mi]
		fmt.Println(4, is[*lib.G7[mi]](f(mi(4))))
	}
	{
		var x *lib.G7[*lib.Ptr] = lib.F1(lib.NewPtr(7))
		fmt.Println(5, is[*lib.G7[*lib.Ptr]](x))
	}
	{
		x := lib.F1(lib.NewPtr(7))
		y := x
		fmt.Println(5, y.Sum(), is[*lib.G7[*lib.Ptr]](y), is[lib.G7[*lib.Ptr]](y), is[*lib.G7[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) *lib.G7[*lib.Ptr] = lib.F1[*lib.Ptr]
		fmt.Println(5, is[*lib.G7[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var x *lib.G7[lib.Ib] = lib.F1(lib.Ib(mv{8}))
		fmt.Println(6, is[*lib.G7[lib.Ib]](x))
	}
	{
		x := lib.F1(lib.Ib(mv{8}))
		y := x
		fmt.Println(6, y.Sum(), is[*lib.G7[lib.Ib]](y), is[lib.G7[lib.Ib]](y), is[*lib.G7[lib.Ib]](x))
	}
	{
		var f func(lib.Ib) *lib.G7[lib.Ib] = lib.F1[lib.Ib]
		fmt.Println(6, is[*lib.G7[lib.Ib]](f(lib.Ib(mv{8}))))
	}
	{
		var x *lib.G7[lib.J1] = lib.F1(lib.J1(mv{8}))
		fmt.Println(7, is[*lib.G7[lib.J1]](x))
	}
	{
		x := lib.F1(lib.J1(mv{8}))
		y := x
		fmt.Println(7, y.Sum(), is[*lib.G7[lib.J1]](y), is[lib.G7[lib.J1]](y), is[*lib.G7[lib.J1]](x))
	}
	{
		var x []lib.G7[mi] = lib.F2(mi(4))
		fmt.Println(8, is[[]lib.G7[mi]](x))
	}
	{
		x := lib.F2(mi(4))
		y := x[0]
		fmt.Println(8, y.Sum(), is[*lib.G7[mi]](y), is[lib.G7[mi]](y), is[[]lib.G7[mi]](x))
	}
	{
		var x []lib.G7[*mp] = lib.F2(&mp{5})
		fmt.Println(9, is[[]lib.G7[*mp]](x))
	}
	{
		x := lib.F2(&mp{5})
		y := x[0]
		fmt.Println(9, y.Sum(), is[*lib.G7[*mp]](y), is[lib.G7[*mp]](y), is[[]lib.G7[*mp]](x))
	}
	{
		var f func(*mp) []lib.G7[*mp] = lib.F2[*mp]
		fmt.Println(9, is[[]lib.G7[*mp]](f(&mp{5})))
	}
	switch v := any(lib.F2(&mp{5})).(type) {
	case []lib.G7[*lib.Ptr]:
		fmt.Println(9, "other")
	case []lib.G7[*mp]:
		fmt.Println(9, "own")
		_ = v
	default:
		fmt.Println(9, "default")
	}
	{
		var x []lib.G7[lib.Val] = lib.F2(lib.NewVal(6))
		fmt.Println(10, is[[]lib.G7[lib.Val]](x))
	}
	{
		x := lib.F2(lib.NewVal(6))
		y := x[0]
		fmt.Println(10, y.Sum(), is[*lib.G7[lib.Val]](y), is[lib.G7[lib.Val]](y), is[[]lib.G7[lib.Val]](x))
	}
	switch v := any(lib.F2(lib.NewVal(6))).(type) {
	case []lib.G7[*mp]:
		fmt.Println(10, "other")
	case []lib.G7[lib.Val]:
		fmt.Println(10, "own")
		_ = v
	default:
		fmt.Println(10, "default")
	}
	{
		var x []lib.G7[*lib.Ptr] = lib.F2(lib.NewPtr(7))
		fmt.Println(11, is[[]lib.G7[*lib.Ptr]](x))
	}
	{
		x := lib.F2(lib.NewPtr(7))
		y := x[0]
		fmt.Println(11, y.Sum(), is[*lib.G7[*lib.Ptr]](y), is[lib.G7[*lib.Ptr]](y), is[[]lib.G7[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) []lib.G7[*lib.Ptr] = lib.F2[*lib.Ptr]
		fmt.Println(11, is[[]lib.G7[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var x []lib.G7[lib.Ib] = lib.F2(lib.Ib(mv{8}))
		fmt.Println(12, is[[]lib.G7[lib.Ib]](x))
	}
	{
		x := lib.F2(lib.Ib(mv{8}))
		y := x[0]
		fmt.Println(12, y.Sum(), is[*lib.G7[lib.Ib]](y), is[lib.G7[lib.Ib]](y), is[[]lib.G7[lib.Ib]](x))
	}
	{
		var x []lib.G7[lib.J2] = lib.F2[lib.J2](lib.J2(mv{8}))
		fmt.Println(13, is[[]lib.G7[lib.J2]](x))
	}
	{
		x := lib.F2[lib.J2](lib.J2(mv{8}))
		y := x[0]
		fmt.Println(13, y.Sum(), is[*lib.G7[lib.J2]](y), is[lib.G7[lib.J2]](y), is[[]lib.G7[lib.J2]](x))
	}
	{
		var x []lib.G7[lib.J5] = lib.F2(lib.J5(mv{8}))
		fmt.Println(14, is[[]lib.G7[lib.J5]](x))
	}
	{
		x := lib.F2(lib.J5(mv{8}))
		y := x[0]
		fmt.Println(14, y.Sum(), is[*lib.G7[lib.J5]](y), is[lib.G7[lib.J5]](y), is[[]lib.G7[lib.J5]](x))
	}
	{
		var x lib.G7[mi] = lib.F3(mi(4))
		fmt.Println(15, is[lib.G7[mi]](x))
	}
}

func p40() {
	{
		x := lib.F3(mi(4))
		y := x
		fmt.Println(15, y.Sum(), is[*lib.G7[mi]](y), is[lib.G7[mi]](y), is[lib.G7[mi]](x))
	}
	switch v := any(lib.F3(mi(4))).(type) {
	case lib.G7[mi]:
		fmt.Println(15, "own")
		_ = v
	default:
		fmt.Println(15, "default")
	}
	{
		var x lib.G7[*mp] = lib.F3[*mp](&mp{5})
		fmt.Println(16, is[lib.G7[*mp]](x))
	}
	{
		x := lib.F3[*mp](&mp{5})
		y := x
		fmt.Println(16, y.Sum(), is[*lib.G7[*mp]](y), is[lib.G7[*mp]](y), is[lib.G7[*mp]](x))
	}
	{
		var f func(*mp) lib.G7[*mp] = lib.F3[*mp]
		fmt.Println(16, is[lib.G7[*mp]](f(&mp{5})))
	}
	{
		var x lib.G7[lib.J2] = lib.F3[lib.J2](lib.J2(mv{8}))
		fmt.Println(17, is[lib.G7[lib.J2]](x))
	}
	{
		x := lib.F3[lib.J2](lib.J2(mv{8}))
		y := x
		fmt.Println(17, y.Sum(), is[*lib.G7[lib.J2]](y), is[lib.G7[lib.J2]](y), is[lib.G7[lib.J2]](x))
	}
	{
		var f func(lib.J2) lib.G7[lib.J2] = lib.F3[lib.J2]
		fmt.Println(17, is[lib.G7[lib.J2]](f(lib.J2(mv{8}))))
	}
	switch v := any(lib.F3[lib.J2](lib.J2(mv{8}))).(type) {
	case lib.G7[mi]:
		fmt.Println(17, "other")
	case lib.G7[lib.J2]:
		fmt.Println(17, "own")
		_ = v
	default:
		fmt.Println(17, "default")
	}
	{
		var i any = lib.F5[mv](mv{3})
		x, ok := i.(*lib.G7[mv])
		fmt.Println(18, ok, x.Sum())
	}
	{
		var i any = lib.F5(mi(4))
		x, ok := i.(*lib.G7[mi])
		fmt.Println(19, ok, x.Sum())
	}
	{
		var i any = lib.F5[*lib.Ptr](lib.NewPtr(7))
		x, ok := i.(*lib.G7[*lib.Ptr])
		fmt.Println(20, ok, x.Sum())
	}
	{
		var i any = lib.F5(lib.J1(mv{8}))
		x, ok := i.(*lib.G7[lib.J1])
		fmt.Println(21, ok, x.Sum())
	}
	{
		var i any = lib.F5(lib.J2(mv{8}))
		x, ok := i.(*lib.G7[lib.J2])
		fmt.Println(22, ok, x.Sum())
	}
	{
		var i any = lib.F5[lib.J5](lib.J5(mv{8}))
		x, ok := i.(*lib.G7[lib.J5])
		fmt.Println(23, ok, x.Sum())
	}
	{
		var x func() *lib.G6[mv] = lib.F6(mv{3})
		fmt.Println(24, is[func() *lib.G6[mv]](x))
	}
	{
		x := lib.F6(mv{3})
		y := x()
		fmt.Println(24, y.Sum(), is[*lib.G6[mv]](y), is[lib.G6[mv]](y), is[func() *lib.G6[mv]](x))
	}
	{
		var f func(mv) func() *lib.G6[mv] = lib.F6[mv]
		fmt.Println(24, is[func() *lib.G6[mv]](f(mv{3})))
	}
	{
		var x func() *lib.G6[mi] = lib.F6[mi](mi(4))
		fmt.Println(25, is[func() *lib.G6[mi]](x))
	}
	{
		x := lib.F6[mi](mi(4))
		y := x()
		fmt.Println(25, y.Sum(), is[*lib.G6[mi]](y), is[lib.G6[mi]](y), is[func() *lib.G6[mi]](x))
	}
	{
		var f func(mi) func() *lib.G6[mi] = lib.F6[mi]
		fmt.Println(25, is[func() *lib.G6[mi]](f(mi(4))))
	}
	{
		var x func() *lib.G6[lib.Val] = lib.F6(lib.NewVal(6))
		fmt.Println(26, is[func() *lib.G6[lib.Val]](x))
	}
	{
		x := lib.F6(lib.NewVal(6))
		y := x()
		fmt.Println(26, y.Sum(), is[*lib.G6[lib.Val]](y), is[lib.G6[lib.Val]](y), is[func() *lib.G6[lib.Val]](x))
	}
	{
		var f func(lib.Val) func() *lib.G6[lib.Val] = lib.F6[lib.Val]
		fmt.Println(26, is[func() *lib.G6[lib.Val]](f(lib.NewVal(6))))
	}
	switch v := any(lib.F6(lib.NewVal(6))).(type) {
	case func() *lib.G6[lib.Val]:
		fmt.Println(26, "own")
		_ = v
	default:
		fmt.Println(26, "default")
	}
	{
		var x func() *lib.G6[*lib.Ptr] = lib.F6[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(27, is[func() *lib.G6[*lib.Ptr]](x))
	}
	{
		x := lib.F6[*lib.Ptr](lib.NewPtr(7))
		y := x()
		fmt.Println(27, y.Sum(), is[*lib.G6[*lib.Ptr]](y), is[lib.G6[*lib.Ptr]](y), is[func() *lib.G6[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) func() *lib.G6[*lib.Ptr] = lib.F6[*lib.Ptr]
		fmt.Println(27, is[func() *lib.G6[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var x map[string]*lib.G3[mv] = lib.F7[mv](mv{3})
		fmt.Println(28, is[map[string]*lib.G3[mv]](x))
	}
	{
		x := lib.F7[mv](mv{3})
		y := x["k"]
		fmt.Println(28, y.Sum(), is[*lib.G3[mv]](y), is[lib.G3[mv]](y), is[map[string]*lib.G3[mv]](x))
	}
	{
		var f func(mv) map[string]*lib.G3[mv] = lib.F7[mv]
		fmt.Println(28, is[map[string]*lib.G3[mv]](f(mv{3})))
	}
	switch v := any(lib.F7[mv](mv{3})).(type) {
	case map[string]*lib.G3[*lib.Ptr]:
		fmt.Println(28, "other")
	case map[string]*lib.G3[mv]:
		fmt.Println(28, "own")
		_ = v
	default:
		fmt.Println(28, "default")
	}
	{
		var x map[string]*lib.G3[mi] = lib.F7[mi](mi(4))
		fmt.Println(29, is[map[string]*lib.G3[mi]](x))
	}
	{
		x := lib.F7[mi](mi(4))
		y := x["k"]
		fmt.Println(29, y.Sum(), is[*lib.G3[mi]](y), is[lib.G3[mi]](y), is[map[string]*lib.G3[mi]](x))
	}
	{
		var x map[string]*lib.G3[*mp] = lib.F7[*mp](&mp{5})
		fmt.Println(30, is[map[string]*lib.G3[*mp]](x))
	}
	{
		x := lib.F7[*mp](&mp{5})
		y := x["k"]
		fmt.Println(30, y.Sum(), is[*lib.G3[*mp]](y), is[lib.G3[*mp]](y), is[map[string]*lib.G3[*mp]](x))
	}
	{
		var f func(*mp) map[string]*lib.G3[*mp] = lib.F7[*mp]
		fmt.Println(30, is[map[string]*lib.G3[*mp]](f(&mp{5})))
	}
	switch v := any(lib.F7[*mp](&mp{5})).(type) {
	case map[string]*lib.G3[*mp]:
		fmt.Println(30, "own")
		_ = v
	default:
		fmt.Println(30, "default")
	}
	{
		var x map[string]*lib.G3[lib.Val] = lib.F7[lib.Val](lib.NewVal(6))
		fmt.Println(31, is[map[string]*lib.G3[lib.Val]](x))
	}
	{
		x := lib.F7[lib.Val](lib.NewVal(6))
		y := x["k"]
		fmt.Println(31, y.Sum(), is[*lib.G3[lib.Val]](y), is[lib.G3[lib.Val]](y), is[map[string]*lib.G3[lib.Val]](x))
	}
}

func p80() {
	{
		var f func(lib.Val) map[string]*lib.G3[lib.Val] = lib.F7[lib.Val]
		fmt.Println(31, is[map[string]*lib.G3[lib.Val]](f(lib.NewVal(6))))
	}
	switch v := any(lib.F7[lib.Val](lib.NewVal(6))).(type) {
	case map[string]*lib.G3[mv]:
		fmt.Println(31, "other")
	case map[string]*lib.G3[lib.Val]:
		fmt.Println(31, "own")
		_ = v
	default:
		fmt.Println(31, "default")
	}
	{
		var x *lib.G6[mi] = lib.F8[mi](mi(4))
		fmt.Println(32, is[*lib.G6[mi]](x))
	}
	{
		x := lib.F8[mi](mi(4))
		y := x
		fmt.Println(32, y.Sum(), is[*lib.G6[mi]](y), is[lib.G6[mi]](y), is[*lib.G6[mi]](x))
	}
	{
		var f func(mi) *lib.G6[mi] = lib.F8[mi]
		fmt.Println(32, is[*lib.G6[mi]](f(mi(4))))
	}
	{
		var x *lib.G6[*mp] = lib.F8[*mp](&mp{5})
		fmt.Println(33, is[*lib.G6[*mp]](x))
	}
	{
		x := lib.F8[*mp](&mp{5})
		y := x
		fmt.Println(33, y.Sum(), is[*lib.G6[*mp]](y), is[lib.G6[*mp]](y), is[*lib.G6[*mp]](x))
	}
	{
		var f func(*mp) *lib.G6[*mp] = lib.F8[*mp]
		fmt.Println(33, is[*lib.G6[*mp]](f(&mp{5})))
	}
	switch v := any(lib.F8[*mp](&mp{5})).(type) {
	case *lib.G6[lib.Val]:
		fmt.Println(33, "other")
	case *lib.G6[*mp]:
		fmt.Println(33, "own")
		_ = v
	default:
		fmt.Println(33, "default")
	}
	{
		var x *lib.G6[lib.Val] = lib.F8[lib.Val](lib.NewVal(6))
		fmt.Println(34, is[*lib.G6[lib.Val]](x))
	}
	{
		x := lib.F8[lib.Val](lib.NewVal(6))
		y := x
		fmt.Println(34, y.Sum(), is[*lib.G6[lib.Val]](y), is[lib.G6[lib.Val]](y), is[*lib.G6[lib.Val]](x))
	}
	switch v := any(lib.F8[lib.Val](lib.NewVal(6))).(type) {
	case *lib.G6[lib.Val]:
		fmt.Println(34, "own")
		_ = v
	default:
		fmt.Println(34, "default")
	}
	{
		var x *lib.G6[lib.Ia] = lib.F8[lib.Ia](lib.Ia(mv{8}))
		fmt.Println(35, is[*lib.G6[lib.Ia]](x))
	}
	{
		x := lib.F8[lib.Ia](lib.Ia(mv{8}))
		y := x
		fmt.Println(35, y.Sum(), is[*lib.G6[lib.Ia]](y), is[lib.G6[lib.Ia]](y), is[*lib.G6[lib.Ia]](x))
	}
	{
		x := lib.F9(mv{3})
		fmt.Println(36, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F9(mi(4))
		fmt.Println(37, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F9[*mp](&mp{5})
		fmt.Println(38, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F9(lib.NewVal(6))
		fmt.Println(39, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F9[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(40, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F10[*mp](&mp{5})
		fmt.Println(41, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F10(lib.NewPtr(7))
		fmt.Println(42, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F11[mi](mi(4))
		fmt.Println(43, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F11(lib.Ia(mv{8}))
		fmt.Println(44, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F12[*mp](&mp{5})
		fmt.Println(45, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F12[lib.Val](lib.NewVal(6))
		fmt.Println(46, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F12(lib.NewPtr(7))
		fmt.Println(47, fmt.Sprintf("%T", x) != "")
	}
	{
		var x chan *lib.G5[mv] = lib.F13[mv](mv{3})
		fmt.Println(48, is[chan *lib.G5[mv]](x))
	}
	{
		x := lib.F13[mv](mv{3})
		y := (<-x)
		fmt.Println(48, y.Sum(), is[*lib.G5[mv]](y), is[lib.G5[mv]](y), is[chan *lib.G5[mv]](x))
	}
	{
		var f func(mv) chan *lib.G5[mv] = lib.F13[mv]
		fmt.Println(48, is[chan *lib.G5[mv]](f(mv{3})))
	}
	{
		var x chan *lib.G5[*mp] = lib.F13(&mp{5})
		fmt.Println(49, is[chan *lib.G5[*mp]](x))
	}
	{
		x := lib.F13(&mp{5})
		y := (<-x)
		fmt.Println(49, y.Sum(), is[*lib.G5[*mp]](y), is[lib.G5[*mp]](y), is[chan *lib.G5[*mp]](x))
	}
	{
		var x chan *lib.G5[lib.Val] = lib.F13[lib.Val](lib.NewVal(6))
		fmt.Println(50, is[chan *lib.G5[lib.Val]](x))
	}
	{
		x := lib.F13[lib.Val](lib.NewVal(6))
		y := (<-x)
		fmt.Println(50, y.Sum(), is[*lib.G5[lib.Val]](y), is[lib.G5[lib.Val]](y), is[chan *lib.G5[lib.Val]](x))
	}
	{
		var f func(lib.Val) chan *lib.G5[lib.Val] = lib.F13[lib.Val]
		fmt.Println(50, is[chan *lib.G5[lib.Val]](f(lib.NewVal(6))))
	}
	{
		var x chan *lib.G5[lib.Ic] = lib.F13[lib.Ic](lib.Ic(mv{8}))
		fmt.Println(51, is[chan *lib.G5[lib.Ic]](x))
	}
	{
		x := lib.F13[lib.Ic](lib.Ic(mv{8}))
		y := (<-x)
		fmt.Println(51, y.Sum(), is[*lib.G5[lib.Ic]](y), is[lib.G5[lib.Ic]](y), is[chan *lib.G5[lib.Ic]](x))
	}
	{
		var x lib.G5[mi] = lib.F14(mi(4))
		fmt.Println(52, is[lib.G5[mi]](x))
	}
	{
		x := lib.F14(mi(4))
		y := x
		fmt.Println(52, y.Sum(), is[*lib.G5[mi]](y), is[lib.G5[mi]](y), is[lib.G5[mi]](x))
	}
	switch v := any(lib.F14(mi(4))).(type) {
	case lib.G5[lib.Ic]:
		fmt.Println(52, "other")
	case lib.G5[mi]:
		fmt.Println(52, "own")
		_ = v
	default:
		fmt.Println(52, "default")
	}
	{
		var x lib.G5[*mp] = lib.F14[*mp](&mp{5})
		fmt.Println(53, is[lib.G5[*mp]](x))
	}
}

func p120() {
	{
		x := lib.F14[*mp](&mp{5})
		y := x
		fmt.Println(53, y.Sum(), is[*lib.G5[*mp]](y), is[lib.G5[*mp]](y), is[lib.G5[*mp]](x))
	}
	{
		var x lib.G5[lib.Val] = lib.F14[lib.Val](lib.NewVal(6))
		fmt.Println(54, is[lib.G5[lib.Val]](x))
	}
	{
		x := lib.F14[lib.Val](lib.NewVal(6))
		y := x
		fmt.Println(54, y.Sum(), is[*lib.G5[lib.Val]](y), is[lib.G5[lib.Val]](y), is[lib.G5[lib.Val]](x))
	}
	{
		var x lib.G5[*lib.Ptr] = lib.F14(lib.NewPtr(7))
		fmt.Println(55, is[lib.G5[*lib.Ptr]](x))
	}
	{
		x := lib.F14(lib.NewPtr(7))
		y := x
		fmt.Println(55, y.Sum(), is[*lib.G5[*lib.Ptr]](y), is[lib.G5[*lib.Ptr]](y), is[lib.G5[*lib.Ptr]](x))
	}
	switch v := any(lib.F14(lib.NewPtr(7))).(type) {
	case lib.G5[*lib.Ptr]:
		fmt.Println(55, "own")
		_ = v
	default:
		fmt.Println(55, "default")
	}
	{
		var x map[string]*lib.G5[*mp] = lib.F15(&mp{5})
		fmt.Println(56, is[map[string]*lib.G5[*mp]](x))
	}
	{
		x := lib.F15(&mp{5})
		y := x["k"]
		fmt.Println(56, y.Sum(), is[*lib.G5[*mp]](y), is[lib.G5[*mp]](y), is[map[string]*lib.G5[*mp]](x))
	}
	{
		var f func(*mp) map[string]*lib.G5[*mp] = lib.F15[*mp]
		fmt.Println(56, is[map[string]*lib.G5[*mp]](f(&mp{5})))
	}
	{
		var x map[string]*lib.G5[lib.Val] = lib.F15(lib.NewVal(6))
		fmt.Println(57, is[map[string]*lib.G5[lib.Val]](x))
	}
	{
		x := lib.F15(lib.NewVal(6))
		y := x["k"]
		fmt.Println(57, y.Sum(), is[*lib.G5[lib.Val]](y), is[lib.G5[lib.Val]](y), is[map[string]*lib.G5[lib.Val]](x))
	}
	{
		var f func(lib.Val) map[string]*lib.G5[lib.Val] = lib.F15[lib.Val]
		fmt.Println(57, is[map[string]*lib.G5[lib.Val]](f(lib.NewVal(6))))
	}
	{
		var x map[string]*lib.G5[*lib.Ptr] = lib.F15(lib.NewPtr(7))
		fmt.Println(58, is[map[string]*lib.G5[*lib.Ptr]](x))
	}
	{
		x := lib.F15(lib.NewPtr(7))
		y := x["k"]
		fmt.Println(58, y.Sum(), is[*lib.G5[*lib.Ptr]](y), is[lib.G5[*lib.Ptr]](y), is[map[string]*lib.G5[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) map[string]*lib.G5[*lib.Ptr] = lib.F15[*lib.Ptr]
		fmt.Println(58, is[map[string]*lib.G5[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var x func() *lib.G11[mv] = lib.F16(mv{3})
		fmt.Println(59, is[func() *lib.G11[mv]](x))
	}
	{
		x := lib.F16(mv{3})
		y := x()
		fmt.Println(59, y.Sum(), is[*lib.G11[mv]](y), is[lib.G11[mv]](y), is[func() *lib.G11[mv]](x))
	}
	{
		var f func(mv) func() *lib.G11[mv] = lib.F16[mv]
		fmt.Println(59, is[func() *lib.G11[mv]](f(mv{3})))
	}
	switch v := any(lib.F16(mv{3})).(type) {
	case func() *lib.G11[mv]:
		fmt.Println(59, "own")
		_ = v
	default:
		fmt.Println(59, "default")
	}
	{
		var x func() *lib.G11[mi] = lib.F16[mi](mi(4))
		fmt.Println(60, is[func() *lib.G11[mi]](x))
	}
	{
		x := lib.F16[mi](mi(4))
		y := x()
		fmt.Println(60, y.Sum(), is[*lib.G11[mi]](y), is[lib.G11[mi]](y), is[func() *lib.G11[mi]](x))
	}
	switch v := any(lib.F16[mi](mi(4))).(type) {
	case func() *lib.G11[lib.Val]:
		fmt.Println(60, "other")
	case func() *lib.G11[mi]:
		fmt.Println(60, "own")
		_ = v
	default:
		fmt.Println(60, "default")
	}
	{
		var x func() *lib.G11[*mp] = lib.F16[*mp](&mp{5})
		fmt.Println(61, is[func() *lib.G11[*mp]](x))
	}
	{
		x := lib.F16[*mp](&mp{5})
		y := x()
		fmt.Println(61, y.Sum(), is[*lib.G11[*mp]](y), is[lib.G11[*mp]](y), is[func() *lib.G11[*mp]](x))
	}
	{
		var f func(*mp) func() *lib.G11[*mp] = lib.F16[*mp]
		fmt.Println(61, is[func() *lib.G11[*mp]](f(&mp{5})))
	}
	{
		var x map[string]*lib.G0[lib.Val] = lib.F17(lib.NewVal(6))
		fmt.Println(62, is[map[string]*lib.G0[lib.Val]](x))
	}
	{
		x := lib.F17(lib.NewVal(6))
		y := x["k"]
		fmt.Println(62, y.Sum(), is[*lib.G0[lib.Val]](y), is[lib.G0[lib.Val]](y), is[map[string]*lib.G0[lib.Val]](x))
	}
	{
		var f func(lib.Val) map[string]*lib.G0[lib.Val] = lib.F17[lib.Val]
		fmt.Println(62, is[map[string]*lib.G0[lib.Val]](f(lib.NewVal(6))))
	}
	{
		var x func() *lib.G1[mv] = lib.F18(mv{3})
		fmt.Println(63, is[func() *lib.G1[mv]](x))
	}
	{
		x := lib.F18(mv{3})
		y := x()
		fmt.Println(63, y.Sum(), is[*lib.G1[mv]](y), is[lib.G1[mv]](y), is[func() *lib.G1[mv]](x))
	}
	{
		var f func(mv) func() *lib.G1[mv] = lib.F18[mv]
		fmt.Println(63, is[func() *lib.G1[mv]](f(mv{3})))
	}
	switch v := any(lib.F18(mv{3})).(type) {
	case func() *lib.G1[lib.J2]:
		fmt.Println(63, "other")
	case func() *lib.G1[mv]:
		fmt.Println(63, "own")
		_ = v
	default:
		fmt.Println(63, "default")
	}
	{
		var x func() *lib.G1[mi] = lib.F18(mi(4))
		fmt.Println(64, is[func() *lib.G1[mi]](x))
	}
	{
		x := lib.F18(mi(4))
		y := x()
		fmt.Println(64, y.Sum(), is[*lib.G1[mi]](y), is[lib.G1[mi]](y), is[func() *lib.G1[mi]](x))
	}
	{
		var f func(mi) func() *lib.G1[mi] = lib.F18[mi]
		fmt.Println(64, is[func() *lib.G1[mi]](f(mi(4))))
	}
	{
		var x func() *lib.G1[lib.Val] = lib.F18(lib.NewVal(6))
		fmt.Println(65, is[func() *lib.G1[lib.Val]](x))
	}
	{
		x := lib.F18(lib.NewVal(6))
		y := x()
		fmt.Println(65, y.Sum(), is[*lib.G1[lib.Val]](y), is[lib.G1[lib.Val]](y), is[func() *lib.G1[lib.Val]](x))
	}
	switch v := any(lib.F18(lib.NewVal(6))).(type) {
	case func() *lib.G1[lib.Ib]:
		fmt.Println(65, "other")
	case func() *lib.G1[lib.Val]:
		fmt.Println(65, "own")
		_ = v
	default:
		fmt.Println(65, "default")
	}
	{
		var x func() *lib.G1[lib.Ib] = lib.F18[lib.Ib](lib.Ib(mv{8}))
		fmt.Println(66, is[func() *lib.G1[lib.Ib]](x))
	}
	{
		x := lib.F18[lib.Ib](lib.Ib(mv{8}))
		y := x()
		fmt.Println(66, y.Sum(), is[*lib.G1[lib.Ib]](y), is[lib.G1[lib.Ib]](y), is[func() *lib.G1[lib.Ib]](x))
	}
}

func p160() {
	switch v := any(lib.F18[lib.Ib](lib.Ib(mv{8}))).(type) {
	case func() *lib.G1[lib.Ib]:
		fmt.Println(66, "own")
		_ = v
	default:
		fmt.Println(66, "default")
	}
	{
		var x func() *lib.G1[lib.J1] = lib.F18[lib.J1](lib.J1(mv{8}))
		fmt.Println(67, is[func() *lib.G1[lib.J1]](x))
	}
	{
		x := lib.F18[lib.J1](lib.J1(mv{8}))
		y := x()
		fmt.Println(67, y.Sum(), is[*lib.G1[lib.J1]](y), is[lib.G1[lib.J1]](y), is[func() *lib.G1[lib.J1]](x))
	}
	switch v := any(lib.F18[lib.J1](lib.J1(mv{8}))).(type) {
	case func() *lib.G1[lib.J5]:
		fmt.Println(67, "other")
	case func() *lib.G1[lib.J1]:
		fmt.Println(67, "own")
		_ = v
	default:
		fmt.Println(67, "default")
	}
	{
		var x *lib.G8[mv] = lib.F19(mv{3})
		fmt.Println(68, is[*lib.G8[mv]](x))
	}
	{
		x := lib.F19(mv{3})
		y := x
		fmt.Println(68, y.Sum(), is[*lib.G8[mv]](y), is[lib.G8[mv]](y), is[*lib.G8[mv]](x))
	}
	{
		var f func(mv) *lib.G8[mv] = lib.F19[mv]
		fmt.Println(68, is[*lib.G8[mv]](f(mv{3})))
	}
	switch v := any(lib.F19(mv{3})).(type) {
	case *lib.G8[*mp]:
		fmt.Println(68, "other")
	case *lib.G8[mv]:
		fmt.Println(68, "own")
		_ = v
	default:
		fmt.Println(68, "default")
	}
	{
		var x *lib.G8[mi] = lib.F19(mi(4))
		fmt.Println(69, is[*lib.G8[mi]](x))
	}
	{
		x := lib.F19(mi(4))
		y := x
		fmt.Println(69, y.Sum(), is[*lib.G8[mi]](y), is[lib.G8[mi]](y), is[*lib.G8[mi]](x))
	}
	{
		var x *lib.G8[*mp] = lib.F19(&mp{5})
		fmt.Println(70, is[*lib.G8[*mp]](x))
	}
	{
		x := lib.F19(&mp{5})
		y := x
		fmt.Println(70, y.Sum(), is[*lib.G8[*mp]](y), is[lib.G8[*mp]](y), is[*lib.G8[*mp]](x))
	}
	{
		var x *lib.G8[lib.J2] = lib.F19(lib.J2(mv{8}))
		fmt.Println(71, is[*lib.G8[lib.J2]](x))
	}
	{
		x := lib.F19(lib.J2(mv{8}))
		y := x
		fmt.Println(71, y.Sum(), is[*lib.G8[lib.J2]](y), is[lib.G8[lib.J2]](y), is[*lib.G8[lib.J2]](x))
	}
	{
		var x *lib.G5[mv] = lib.F20(mv{3})
		fmt.Println(72, is[*lib.G5[mv]](x))
	}
	{
		x := lib.F20(mv{3})
		y := x
		fmt.Println(72, y.Sum(), is[*lib.G5[mv]](y), is[lib.G5[mv]](y), is[*lib.G5[mv]](x))
	}
	{
		var x *lib.G5[mi] = lib.F20(mi(4))
		fmt.Println(73, is[*lib.G5[mi]](x))
	}
	{
		x := lib.F20(mi(4))
		y := x
		fmt.Println(73, y.Sum(), is[*lib.G5[mi]](y), is[lib.G5[mi]](y), is[*lib.G5[mi]](x))
	}
	{
		var x *lib.G5[lib.Val] = lib.F20(lib.NewVal(6))
		fmt.Println(74, is[*lib.G5[lib.Val]](x))
	}
	{
		x := lib.F20(lib.NewVal(6))
		y := x
		fmt.Println(74, y.Sum(), is[*lib.G5[lib.Val]](y), is[lib.G5[lib.Val]](y), is[*lib.G5[lib.Val]](x))
	}
	{
		var x []lib.G1[*mp] = lib.F21(&mp{5})
		fmt.Println(75, is[[]lib.G1[*mp]](x))
	}
	{
		x := lib.F21(&mp{5})
		y := x[0]
		fmt.Println(75, y.Sum(), is[*lib.G1[*mp]](y), is[lib.G1[*mp]](y), is[[]lib.G1[*mp]](x))
	}
	switch v := any(lib.F21(&mp{5})).(type) {
	case []lib.G1[*mp]:
		fmt.Println(75, "own")
		_ = v
	default:
		fmt.Println(75, "default")
	}
	{
		var x []lib.G7[mv] = lib.F22[mv](mv{3})
		fmt.Println(76, is[[]lib.G7[mv]](x))
	}
	{
		x := lib.F22[mv](mv{3})
		y := x[0]
		fmt.Println(76, y.Sum(), is[*lib.G7[mv]](y), is[lib.G7[mv]](y), is[[]lib.G7[mv]](x))
	}
	switch v := any(lib.F22[mv](mv{3})).(type) {
	case []lib.G7[*lib.Ptr]:
		fmt.Println(76, "other")
	case []lib.G7[mv]:
		fmt.Println(76, "own")
		_ = v
	default:
		fmt.Println(76, "default")
	}
	{
		var x []lib.G7[*mp] = lib.F22(&mp{5})
		fmt.Println(77, is[[]lib.G7[*mp]](x))
	}
	{
		x := lib.F22(&mp{5})
		y := x[0]
		fmt.Println(77, y.Sum(), is[*lib.G7[*mp]](y), is[lib.G7[*mp]](y), is[[]lib.G7[*mp]](x))
	}
	{
		var x []lib.G7[lib.Val] = lib.F22[lib.Val](lib.NewVal(6))
		fmt.Println(78, is[[]lib.G7[lib.Val]](x))
	}
	{
		x := lib.F22[lib.Val](lib.NewVal(6))
		y := x[0]
		fmt.Println(78, y.Sum(), is[*lib.G7[lib.Val]](y), is[lib.G7[lib.Val]](y), is[[]lib.G7[lib.Val]](x))
	}
	{
		var x []lib.G7[*lib.Ptr] = lib.F22[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(79, is[[]lib.G7[*lib.Ptr]](x))
	}
	{
		x := lib.F22[*lib.Ptr](lib.NewPtr(7))
		y := x[0]
		fmt.Println(79, y.Sum(), is[*lib.G7[*lib.Ptr]](y), is[lib.G7[*lib.Ptr]](y), is[[]lib.G7[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) []lib.G7[*lib.Ptr] = lib.F22[*lib.Ptr]
		fmt.Println(79, is[[]lib.G7[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var x []lib.G7[lib.Ib] = lib.F22(lib.Ib(mv{8}))
		fmt.Println(80, is[[]lib.G7[lib.Ib]](x))
	}
	{
		x := lib.F22(lib.Ib(mv{8}))
		y := x[0]
		fmt.Println(80, y.Sum(), is[*lib.G7[lib.Ib]](y), is[lib.G7[lib.Ib]](y), is[[]lib.G7[lib.Ib]](x))
	}
	{
		x := lib.F23[mi](mi(4))
		fmt.Println(81, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F23[*mp](&mp{5})
		fmt.Println(82, fmt.Sprintf("%T", x) != "")
	}
	{
		var x chan *lib.G5[mv] = lib.F24(mv{3})
		fmt.Println(83, is[chan *lib.G5[mv]](x))
	}
	{
		x := lib.F24(mv{3})
		y := (<-x)
		fmt.Println(83, y.Sum(), is[*lib.G5[mv]](y), is[lib.G5[mv]](y), is[chan *lib.G5[mv]](x))
	}
	switch v := any(lib.F24(mv{3})).(type) {
	case chan *lib.G5[*mp]:
		fmt.Println(83, "other")
	case chan *lib.G5[mv]:
		fmt.Println(83, "own")
		_ = v
	default:
		fmt.Println(83, "default")
	}
}

func p200() {
	{
		var x chan *lib.G5[*lib.Ptr] = lib.F24[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(84, is[chan *lib.G5[*lib.Ptr]](x))
	}
	{
		x := lib.F24[*lib.Ptr](lib.NewPtr(7))
		y := (<-x)
		fmt.Println(84, y.Sum(), is[*lib.G5[*lib.Ptr]](y), is[lib.G5[*lib.Ptr]](y), is[chan *lib.G5[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) chan *lib.G5[*lib.Ptr] = lib.F24[*lib.Ptr]
		fmt.Println(84, is[chan *lib.G5[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var x chan *lib.G5[lib.Ic] = lib.F24(lib.Ic(mv{8}))
		fmt.Println(85, is[chan *lib.G5[lib.Ic]](x))
	}
	{
		x := lib.F24(lib.Ic(mv{8}))
		y := (<-x)
		fmt.Println(85, y.Sum(), is[*lib.G5[lib.Ic]](y), is[lib.G5[lib.Ic]](y), is[chan *lib.G5[lib.Ic]](x))
	}
	{
		var f func(lib.Ic) chan *lib.G5[lib.Ic] = lib.F24[lib.Ic]
		fmt.Println(85, is[chan *lib.G5[lib.Ic]](f(lib.Ic(mv{8}))))
	}
	{
		var x func() *lib.G5[mv] = lib.F25[mv](mv{3})
		fmt.Println(86, is[func() *lib.G5[mv]](x))
	}
	{
		x := lib.F25[mv](mv{3})
		y := x()
		fmt.Println(86, y.Sum(), is[*lib.G5[mv]](y), is[lib.G5[mv]](y), is[func() *lib.G5[mv]](x))
	}
	{
		var x func() *lib.G5[*mp] = lib.F25[*mp](&mp{5})
		fmt.Println(87, is[func() *lib.G5[*mp]](x))
	}
	{
		x := lib.F25[*mp](&mp{5})
		y := x()
		fmt.Println(87, y.Sum(), is[*lib.G5[*mp]](y), is[lib.G5[*mp]](y), is[func() *lib.G5[*mp]](x))
	}
	{
		var f func(*mp) func() *lib.G5[*mp] = lib.F25[*mp]
		fmt.Println(87, is[func() *lib.G5[*mp]](f(&mp{5})))
	}
	switch v := any(lib.F25[*mp](&mp{5})).(type) {
	case func() *lib.G5[mi]:
		fmt.Println(87, "other")
	case func() *lib.G5[*mp]:
		fmt.Println(87, "own")
		_ = v
	default:
		fmt.Println(87, "default")
	}
	{
		var x func() *lib.G5[lib.Val] = lib.F25(lib.NewVal(6))
		fmt.Println(88, is[func() *lib.G5[lib.Val]](x))
	}
	{
		x := lib.F25(lib.NewVal(6))
		y := x()
		fmt.Println(88, y.Sum(), is[*lib.G5[lib.Val]](y), is[lib.G5[lib.Val]](y), is[func() *lib.G5[lib.Val]](x))
	}
	switch v := any(lib.F25(lib.NewVal(6))).(type) {
	case func() *lib.G5[lib.Ic]:
		fmt.Println(88, "other")
	case func() *lib.G5[lib.Val]:
		fmt.Println(88, "own")
		_ = v
	default:
		fmt.Println(88, "default")
	}
	{
		var x func() *lib.G5[*lib.Ptr] = lib.F25[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(89, is[func() *lib.G5[*lib.Ptr]](x))
	}
	{
		x := lib.F25[*lib.Ptr](lib.NewPtr(7))
		y := x()
		fmt.Println(89, y.Sum(), is[*lib.G5[*lib.Ptr]](y), is[lib.G5[*lib.Ptr]](y), is[func() *lib.G5[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) func() *lib.G5[*lib.Ptr] = lib.F25[*lib.Ptr]
		fmt.Println(89, is[func() *lib.G5[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	switch v := any(lib.F25[*lib.Ptr](lib.NewPtr(7))).(type) {
	case func() *lib.G5[mi]:
		fmt.Println(89, "other")
	case func() *lib.G5[*lib.Ptr]:
		fmt.Println(89, "own")
		_ = v
	default:
		fmt.Println(89, "default")
	}
	{
		x := lib.F26(mv{3})
		fmt.Println(90, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F26(&mp{5})
		fmt.Println(91, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F26(lib.NewVal(6))
		fmt.Println(92, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F26(lib.Ia(mv{8}))
		fmt.Println(93, fmt.Sprintf("%T", x) != "")
	}
	{
		var x lib.G9[mv] = lib.F27[mv](mv{3})
		fmt.Println(94, is[lib.G9[mv]](x))
	}
	{
		x := lib.F27[mv](mv{3})
		y := x
		fmt.Println(94, y.Sum(), is[*lib.G9[mv]](y), is[lib.G9[mv]](y), is[lib.G9[mv]](x))
	}
	{
		var x lib.G9[mi] = lib.F27(mi(4))
		fmt.Println(95, is[lib.G9[mi]](x))
	}
	{
		x := lib.F27(mi(4))
		y := x
		fmt.Println(95, y.Sum(), is[*lib.G9[mi]](y), is[lib.G9[mi]](y), is[lib.G9[mi]](x))
	}
	switch v := any(lib.F27(mi(4))).(type) {
	case lib.G9[mi]:
		fmt.Println(95, "own")
		_ = v
	default:
		fmt.Println(95, "default")
	}
	{
		var x lib.G9[lib.Val] = lib.F27(lib.NewVal(6))
		fmt.Println(96, is[lib.G9[lib.Val]](x))
	}
	{
		x := lib.F27(lib.NewVal(6))
		y := x
		fmt.Println(96, y.Sum(), is[*lib.G9[lib.Val]](y), is[lib.G9[lib.Val]](y), is[lib.G9[lib.Val]](x))
	}
	{
		var x lib.G9[*lib.Ptr] = lib.F27[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(97, is[lib.G9[*lib.Ptr]](x))
	}
	{
		x := lib.F27[*lib.Ptr](lib.NewPtr(7))
		y := x
		fmt.Println(97, y.Sum(), is[*lib.G9[*lib.Ptr]](y), is[lib.G9[*lib.Ptr]](y), is[lib.G9[*lib.Ptr]](x))
	}
	{
		var i any = lib.F28[mv](mv{3})
		x, ok := i.(*lib.G6[mv])
		fmt.Println(98, ok, x.Sum())
	}
	{
		var i any = lib.F28(mi(4))
		x, ok := i.(*lib.G6[mi])
		fmt.Println(99, ok, x.Sum())
	}
	{
		x := lib.F29[mi](mi(4))
		fmt.Println(100, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F29(&mp{5})
		fmt.Println(101, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F29(lib.NewPtr(7))
		fmt.Println(102, fmt.Sprintf("%T", x) != "")
	}
	{
		var x []lib.G9[mv] = lib.F30(mv{3})
		fmt.Println(103, is[[]lib.G9[mv]](x))
	}
	{
		x := lib.F30(mv{3})
		y := x[0]
		fmt.Println(103, y.Sum(), is[*lib.G9[mv]](y), is[lib.G9[mv]](y), is[[]lib.G9[mv]](x))
	}
	{
		var x []lib.G9[mi] = lib.F30[mi](mi(4))
		fmt.Println(104, is[[]lib.G9[mi]](x))
	}
}

func p240() {
	{
		x := lib.F30[mi](mi(4))
		y := x[0]
		fmt.Println(104, y.Sum(), is[*lib.G9[mi]](y), is[lib.G9[mi]](y), is[[]lib.G9[mi]](x))
	}
	{
		var f func(mi) []lib.G9[mi] = lib.F30[mi]
		fmt.Println(104, is[[]lib.G9[mi]](f(mi(4))))
	}
	{
		var x []lib.G9[*mp] = lib.F30(&mp{5})
		fmt.Println(105, is[[]lib.G9[*mp]](x))
	}
	{
		x := lib.F30(&mp{5})
		y := x[0]
		fmt.Println(105, y.Sum(), is[*lib.G9[*mp]](y), is[lib.G9[*mp]](y), is[[]lib.G9[*mp]](x))
	}
	{
		var f func(*mp) []lib.G9[*mp] = lib.F30[*mp]
		fmt.Println(105, is[[]lib.G9[*mp]](f(&mp{5})))
	}
	{
		var x []lib.G9[*lib.Ptr] = lib.F30[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(106, is[[]lib.G9[*lib.Ptr]](x))
	}
	{
		x := lib.F30[*lib.Ptr](lib.NewPtr(7))
		y := x[0]
		fmt.Println(106, y.Sum(), is[*lib.G9[*lib.Ptr]](y), is[lib.G9[*lib.Ptr]](y), is[[]lib.G9[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) []lib.G9[*lib.Ptr] = lib.F30[*lib.Ptr]
		fmt.Println(106, is[[]lib.G9[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	switch v := any(lib.F30[*lib.Ptr](lib.NewPtr(7))).(type) {
	case []lib.G9[*lib.Ptr]:
		fmt.Println(106, "own")
		_ = v
	default:
		fmt.Println(106, "default")
	}
	{
		var x []lib.G8[mv] = lib.F31[mv](mv{3})
		fmt.Println(107, is[[]lib.G8[mv]](x))
	}
	{
		x := lib.F31[mv](mv{3})
		y := x[0]
		fmt.Println(107, y.Sum(), is[*lib.G8[mv]](y), is[lib.G8[mv]](y), is[[]lib.G8[mv]](x))
	}
	{
		var f func(mv) []lib.G8[mv] = lib.F31[mv]
		fmt.Println(107, is[[]lib.G8[mv]](f(mv{3})))
	}
	switch v := any(lib.F31[mv](mv{3})).(type) {
	case []lib.G8[lib.J2]:
		fmt.Println(107, "other")
	case []lib.G8[mv]:
		fmt.Println(107, "own")
		_ = v
	default:
		fmt.Println(107, "default")
	}
	{
		var x []lib.G8[*mp] = lib.F31(&mp{5})
		fmt.Println(108, is[[]lib.G8[*mp]](x))
	}
	{
		x := lib.F31(&mp{5})
		y := x[0]
		fmt.Println(108, y.Sum(), is[*lib.G8[*mp]](y), is[lib.G8[*mp]](y), is[[]lib.G8[*mp]](x))
	}
	{
		var f func(*mp) []lib.G8[*mp] = lib.F31[*mp]
		fmt.Println(108, is[[]lib.G8[*mp]](f(&mp{5})))
	}
	{
		var x []lib.G8[*lib.Ptr] = lib.F31(lib.NewPtr(7))
		fmt.Println(109, is[[]lib.G8[*lib.Ptr]](x))
	}
	{
		x := lib.F31(lib.NewPtr(7))
		y := x[0]
		fmt.Println(109, y.Sum(), is[*lib.G8[*lib.Ptr]](y), is[lib.G8[*lib.Ptr]](y), is[[]lib.G8[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) []lib.G8[*lib.Ptr] = lib.F31[*lib.Ptr]
		fmt.Println(109, is[[]lib.G8[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	switch v := any(lib.F31(lib.NewPtr(7))).(type) {
	case []lib.G8[*lib.Ptr]:
		fmt.Println(109, "own")
		_ = v
	default:
		fmt.Println(109, "default")
	}
	{
		var x []lib.G8[mi] = lib.F32[mi](mi(4))
		fmt.Println(110, is[[]lib.G8[mi]](x))
	}
	{
		x := lib.F32[mi](mi(4))
		y := x[0]
		fmt.Println(110, y.Sum(), is[*lib.G8[mi]](y), is[lib.G8[mi]](y), is[[]lib.G8[mi]](x))
	}
	{
		var f func(mi) []lib.G8[mi] = lib.F32[mi]
		fmt.Println(110, is[[]lib.G8[mi]](f(mi(4))))
	}
	{
		var x []lib.G8[*lib.Ptr] = lib.F32(lib.NewPtr(7))
		fmt.Println(111, is[[]lib.G8[*lib.Ptr]](x))
	}
	{
		x := lib.F32(lib.NewPtr(7))
		y := x[0]
		fmt.Println(111, y.Sum(), is[*lib.G8[*lib.Ptr]](y), is[lib.G8[*lib.Ptr]](y), is[[]lib.G8[*lib.Ptr]](x))
	}
	switch v := any(lib.F32(lib.NewPtr(7))).(type) {
	case []lib.G8[lib.Val]:
		fmt.Println(111, "other")
	case []lib.G8[*lib.Ptr]:
		fmt.Println(111, "own")
		_ = v
	default:
		fmt.Println(111, "default")
	}
	{
		var x []lib.G8[lib.J2] = lib.F32(lib.J2(mv{8}))
		fmt.Println(112, is[[]lib.G8[lib.J2]](x))
	}
	{
		x := lib.F32(lib.J2(mv{8}))
		y := x[0]
		fmt.Println(112, y.Sum(), is[*lib.G8[lib.J2]](y), is[lib.G8[lib.J2]](y), is[[]lib.G8[lib.J2]](x))
	}
	switch v := any(lib.F32(lib.J2(mv{8}))).(type) {
	case []lib.G8[lib.J2]:
		fmt.Println(112, "own")
		_ = v
	default:
		fmt.Println(112, "default")
	}
	{
		var x map[string]*lib.G6[mi] = lib.F33(mi(4))
		fmt.Println(113, is[map[string]*lib.G6[mi]](x))
	}
	{
		x := lib.F33(mi(4))
		y := x["k"]
		fmt.Println(113, y.Sum(), is[*lib.G6[mi]](y), is[lib.G6[mi]](y), is[map[string]*lib.G6[mi]](x))
	}
	{
		var x map[string]*lib.G6[*mp] = lib.F33[*mp](&mp{5})
		fmt.Println(114, is[map[string]*lib.G6[*mp]](x))
	}
	{
		x := lib.F33[*mp](&mp{5})
		y := x["k"]
		fmt.Println(114, y.Sum(), is[*lib.G6[*mp]](y), is[lib.G6[*mp]](y), is[map[string]*lib.G6[*mp]](x))
	}
	switch v := any(lib.F33[*mp](&mp{5})).(type) {
	case map[string]*lib.G6[lib.Ia]:
		fmt.Println(114, "other")
	case map[string]*lib.G6[*mp]:
		fmt.Println(114, "own")
		_ = v
	default:
		fmt.Println(114, "default")
	}
	{
		var x map[string]*lib.G6[*lib.Ptr] = lib.F33(lib.NewPtr(7))
		fmt.Println(115, is[map[string]*lib.G6[*lib.Ptr]](x))
	}
	{
		x := lib.F33(lib.NewPtr(7))
		y := x["k"]
		fmt.Println(115, y.Sum(), is[*lib.G6[*lib.Ptr]](y), is[lib.G6[*lib.Ptr]](y), is[map[string]*lib.G6[*lib.Ptr]](x))
	}
	{
		x := lib.F34[mv](mv{3})
		fmt.Println(116, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F34(lib.NewVal(6))
		fmt.Println(117, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F34[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(118, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F34(lib.Ia(mv{8}))
		fmt.Println(119, fmt.Sprintf("%T", x) != "")
	}
}

func p280() {
	{
		var x []lib.G3[mv] = lib.F35[mv](mv{3})
		fmt.Println(120, is[[]lib.G3[mv]](x))
	}
	{
		x := lib.F35[mv](mv{3})
		y := x[0]
		fmt.Println(120, y.Sum(), is[*lib.G3[mv]](y), is[lib.G3[mv]](y), is[[]lib.G3[mv]](x))
	}
	switch v := any(lib.F35[mv](mv{3})).(type) {
	case []lib.G3[lib.Ib]:
		fmt.Println(120, "other")
	case []lib.G3[mv]:
		fmt.Println(120, "own")
		_ = v
	default:
		fmt.Println(120, "default")
	}
	{
		var x []lib.G3[*mp] = lib.F35[*mp](&mp{5})
		fmt.Println(121, is[[]lib.G3[*mp]](x))
	}
	{
		x := lib.F35[*mp](&mp{5})
		y := x[0]
		fmt.Println(121, y.Sum(), is[*lib.G3[*mp]](y), is[lib.G3[*mp]](y), is[[]lib.G3[*mp]](x))
	}
	{
		var f func(*mp) []lib.G3[*mp] = lib.F35[*mp]
		fmt.Println(121, is[[]lib.G3[*mp]](f(&mp{5})))
	}
	{
		var x []lib.G3[*lib.Ptr] = lib.F35(lib.NewPtr(7))
		fmt.Println(122, is[[]lib.G3[*lib.Ptr]](x))
	}
	{
		x := lib.F35(lib.NewPtr(7))
		y := x[0]
		fmt.Println(122, y.Sum(), is[*lib.G3[*lib.Ptr]](y), is[lib.G3[*lib.Ptr]](y), is[[]lib.G3[*lib.Ptr]](x))
	}
	switch v := any(lib.F35(lib.NewPtr(7))).(type) {
	case []lib.G3[*lib.Ptr]:
		fmt.Println(122, "own")
		_ = v
	default:
		fmt.Println(122, "default")
	}
	{
		var x []lib.G3[lib.Ib] = lib.F35(lib.Ib(mv{8}))
		fmt.Println(123, is[[]lib.G3[lib.Ib]](x))
	}
	{
		x := lib.F35(lib.Ib(mv{8}))
		y := x[0]
		fmt.Println(123, y.Sum(), is[*lib.G3[lib.Ib]](y), is[lib.G3[lib.Ib]](y), is[[]lib.G3[lib.Ib]](x))
	}
	switch v := any(lib.F35(lib.Ib(mv{8}))).(type) {
	case []lib.G3[lib.J2]:
		fmt.Println(123, "other")
	case []lib.G3[lib.Ib]:
		fmt.Println(123, "own")
		_ = v
	default:
		fmt.Println(123, "default")
	}
	{
		var x []lib.G3[lib.J1] = lib.F35(lib.J1(mv{8}))
		fmt.Println(124, is[[]lib.G3[lib.J1]](x))
	}
	{
		x := lib.F35(lib.J1(mv{8}))
		y := x[0]
		fmt.Println(124, y.Sum(), is[*lib.G3[lib.J1]](y), is[lib.G3[lib.J1]](y), is[[]lib.G3[lib.J1]](x))
	}
	{
		var f func(lib.J1) []lib.G3[lib.J1] = lib.F35[lib.J1]
		fmt.Println(124, is[[]lib.G3[lib.J1]](f(lib.J1(mv{8}))))
	}
	{
		var x []lib.G3[lib.J2] = lib.F35(lib.J2(mv{8}))
		fmt.Println(125, is[[]lib.G3[lib.J2]](x))
	}
	{
		x := lib.F35(lib.J2(mv{8}))
		y := x[0]
		fmt.Println(125, y.Sum(), is[*lib.G3[lib.J2]](y), is[lib.G3[lib.J2]](y), is[[]lib.G3[lib.J2]](x))
	}
	{
		var f func(lib.J2) []lib.G3[lib.J2] = lib.F35[lib.J2]
		fmt.Println(125, is[[]lib.G3[lib.J2]](f(lib.J2(mv{8}))))
	}
	switch v := any(lib.F35(lib.J2(mv{8}))).(type) {
	case []lib.G3[lib.J1]:
		fmt.Println(125, "other")
	case []lib.G3[lib.J2]:
		fmt.Println(125, "own")
		_ = v
	default:
		fmt.Println(125, "default")
	}
	{
		var x []lib.G3[lib.J5] = lib.F35(lib.J5(mv{8}))
		fmt.Println(126, is[[]lib.G3[lib.J5]](x))
	}
	{
		x := lib.F35(lib.J5(mv{8}))
		y := x[0]
		fmt.Println(126, y.Sum(), is[*lib.G3[lib.J5]](y), is[lib.G3[lib.J5]](y), is[[]lib.G3[lib.J5]](x))
	}
	{
		var f func(lib.J5) []lib.G3[lib.J5] = lib.F35[lib.J5]
		fmt.Println(126, is[[]lib.G3[lib.J5]](f(lib.J5(mv{8}))))
	}
	{
		var x chan *lib.G7[mi] = lib.F36(mi(4))
		fmt.Println(127, is[chan *lib.G7[mi]](x))
	}
	{
		x := lib.F36(mi(4))
		y := (<-x)
		fmt.Println(127, y.Sum(), is[*lib.G7[mi]](y), is[lib.G7[mi]](y), is[chan *lib.G7[mi]](x))
	}
	switch v := any(lib.F36(mi(4))).(type) {
	case chan *lib.G7[lib.Val]:
		fmt.Println(127, "other")
	case chan *lib.G7[mi]:
		fmt.Println(127, "own")
		_ = v
	default:
		fmt.Println(127, "default")
	}
	{
		var x chan *lib.G7[*mp] = lib.F36[*mp](&mp{5})
		fmt.Println(128, is[chan *lib.G7[*mp]](x))
	}
	{
		x := lib.F36[*mp](&mp{5})
		y := (<-x)
		fmt.Println(128, y.Sum(), is[*lib.G7[*mp]](y), is[lib.G7[*mp]](y), is[chan *lib.G7[*mp]](x))
	}
	switch v := any(lib.F36[*mp](&mp{5})).(type) {
	case chan *lib.G7[*mp]:
		fmt.Println(128, "own")
		_ = v
	default:
		fmt.Println(128, "default")
	}
	{
		var x chan *lib.G7[lib.Val] = lib.F36(lib.NewVal(6))
		fmt.Println(129, is[chan *lib.G7[lib.Val]](x))
	}
	{
		x := lib.F36(lib.NewVal(6))
		y := (<-x)
		fmt.Println(129, y.Sum(), is[*lib.G7[lib.Val]](y), is[lib.G7[lib.Val]](y), is[chan *lib.G7[lib.Val]](x))
	}
	{
		var f func(lib.Val) chan *lib.G7[lib.Val] = lib.F36[lib.Val]
		fmt.Println(129, is[chan *lib.G7[lib.Val]](f(lib.NewVal(6))))
	}
	{
		var x chan *lib.G7[*lib.Ptr] = lib.F36[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(130, is[chan *lib.G7[*lib.Ptr]](x))
	}
	{
		x := lib.F36[*lib.Ptr](lib.NewPtr(7))
		y := (<-x)
		fmt.Println(130, y.Sum(), is[*lib.G7[*lib.Ptr]](y), is[lib.G7[*lib.Ptr]](y), is[chan *lib.G7[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) chan *lib.G7[*lib.Ptr] = lib.F36[*lib.Ptr]
		fmt.Println(130, is[chan *lib.G7[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		x := lib.F37[mv](mv{3})
		fmt.Println(131, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F37[*mp](&mp{5})
		fmt.Println(132, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F37(lib.NewPtr(7))
		fmt.Println(133, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F38[mv](mv{3})
		fmt.Println(134, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F38(mi(4))
		fmt.Println(135, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F38(&mp{5})
		fmt.Println(136, fmt.Sprintf("%T", x) != "")
	}
}

func p320() {
	{
		var x chan *lib.G1[*mp] = lib.F39[*mp](&mp{5})
		fmt.Println(137, is[chan *lib.G1[*mp]](x))
	}
	{
		x := lib.F39[*mp](&mp{5})
		y := (<-x)
		fmt.Println(137, y.Sum(), is[*lib.G1[*mp]](y), is[lib.G1[*mp]](y), is[chan *lib.G1[*mp]](x))
	}
	switch v := any(lib.F39[*mp](&mp{5})).(type) {
	case chan *lib.G1[lib.Val]:
		fmt.Println(137, "other")
	case chan *lib.G1[*mp]:
		fmt.Println(137, "own")
		_ = v
	default:
		fmt.Println(137, "default")
	}
	{
		var x chan *lib.G1[*lib.Ptr] = lib.F39(lib.NewPtr(7))
		fmt.Println(138, is[chan *lib.G1[*lib.Ptr]](x))
	}
	{
		x := lib.F39(lib.NewPtr(7))
		y := (<-x)
		fmt.Println(138, y.Sum(), is[*lib.G1[*lib.Ptr]](y), is[lib.G1[*lib.Ptr]](y), is[chan *lib.G1[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) chan *lib.G1[*lib.Ptr] = lib.F39[*lib.Ptr]
		fmt.Println(138, is[chan *lib.G1[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	switch v := any(lib.F39(lib.NewPtr(7))).(type) {
	case chan *lib.G1[*lib.Ptr]:
		fmt.Println(138, "own")
		_ = v
	default:
		fmt.Println(138, "default")
	}
	{
		x := lib.F40[mv](mv{3})
		fmt.Println(139, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F40(mi(4))
		fmt.Println(140, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F40(lib.NewVal(6))
		fmt.Println(141, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F40[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(142, fmt.Sprintf("%T", x) != "")
	}
	{
		var x *lib.G7[*mp] = lib.F41(&mp{5})
		fmt.Println(143, is[*lib.G7[*mp]](x))
	}
	{
		x := lib.F41(&mp{5})
		y := x
		fmt.Println(143, y.Sum(), is[*lib.G7[*mp]](y), is[lib.G7[*mp]](y), is[*lib.G7[*mp]](x))
	}
	{
		var f func(*mp) *lib.G7[*mp] = lib.F41[*mp]
		fmt.Println(143, is[*lib.G7[*mp]](f(&mp{5})))
	}
	{
		var x *lib.G7[lib.Val] = lib.F41(lib.NewVal(6))
		fmt.Println(144, is[*lib.G7[lib.Val]](x))
	}
	{
		x := lib.F41(lib.NewVal(6))
		y := x
		fmt.Println(144, y.Sum(), is[*lib.G7[lib.Val]](y), is[lib.G7[lib.Val]](y), is[*lib.G7[lib.Val]](x))
	}
	switch v := any(lib.F41(lib.NewVal(6))).(type) {
	case *lib.G7[lib.Val]:
		fmt.Println(144, "own")
		_ = v
	default:
		fmt.Println(144, "default")
	}
	{
		x := lib.F42(mi(4))
		fmt.Println(145, fmt.Sprintf("%T", x) != "")
	}
	{
		var i any = lib.F43[*mp](&mp{5})
		x, ok := i.(*lib.G11[*mp])
		fmt.Println(146, ok, x.Sum())
	}
	{
		var i any = lib.F43[lib.Val](lib.NewVal(6))
		x, ok := i.(*lib.G11[lib.Val])
		fmt.Println(147, ok, x.Sum())
	}
	{
		var i any = lib.F43[*lib.Ptr](lib.NewPtr(7))
		x, ok := i.(*lib.G11[*lib.Ptr])
		fmt.Println(148, ok, x.Sum())
	}
	{
		var x chan *lib.G3[mv] = lib.F44(mv{3})
		fmt.Println(149, is[chan *lib.G3[mv]](x))
	}
	{
		x := lib.F44(mv{3})
		y := (<-x)
		fmt.Println(149, y.Sum(), is[*lib.G3[mv]](y), is[lib.G3[mv]](y), is[chan *lib.G3[mv]](x))
	}
	switch v := any(lib.F44(mv{3})).(type) {
	case chan *lib.G3[*mp]:
		fmt.Println(149, "other")
	case chan *lib.G3[mv]:
		fmt.Println(149, "own")
		_ = v
	default:
		fmt.Println(149, "default")
	}
	{
		var x chan *lib.G3[lib.Val] = lib.F44(lib.NewVal(6))
		fmt.Println(150, is[chan *lib.G3[lib.Val]](x))
	}
	{
		x := lib.F44(lib.NewVal(6))
		y := (<-x)
		fmt.Println(150, y.Sum(), is[*lib.G3[lib.Val]](y), is[lib.G3[lib.Val]](y), is[chan *lib.G3[lib.Val]](x))
	}
	switch v := any(lib.F44(lib.NewVal(6))).(type) {
	case chan *lib.G3[mi]:
		fmt.Println(150, "other")
	case chan *lib.G3[lib.Val]:
		fmt.Println(150, "own")
		_ = v
	default:
		fmt.Println(150, "default")
	}
	{
		var x chan *lib.G3[lib.J1] = lib.F44(lib.J1(mv{8}))
		fmt.Println(151, is[chan *lib.G3[lib.J1]](x))
	}
	{
		x := lib.F44(lib.J1(mv{8}))
		y := (<-x)
		fmt.Println(151, y.Sum(), is[*lib.G3[lib.J1]](y), is[lib.G3[lib.J1]](y), is[chan *lib.G3[lib.J1]](x))
	}
	{
		var x chan *lib.G3[lib.J2] = lib.F44[lib.J2](lib.J2(mv{8}))
		fmt.Println(152, is[chan *lib.G3[lib.J2]](x))
	}
	{
		x := lib.F44[lib.J2](lib.J2(mv{8}))
		y := (<-x)
		fmt.Println(152, y.Sum(), is[*lib.G3[lib.J2]](y), is[lib.G3[lib.J2]](y), is[chan *lib.G3[lib.J2]](x))
	}
	{
		var x *lib.G3[mv] = lib.F45(mv{3})
		fmt.Println(153, is[*lib.G3[mv]](x))
	}
	{
		x := lib.F45(mv{3})
		y := x
		fmt.Println(153, y.Sum(), is[*lib.G3[mv]](y), is[lib.G3[mv]](y), is[*lib.G3[mv]](x))
	}
	{
		var x *lib.G3[mi] = lib.F45[mi](mi(4))
		fmt.Println(154, is[*lib.G3[mi]](x))
	}
	{
		x := lib.F45[mi](mi(4))
		y := x
		fmt.Println(154, y.Sum(), is[*lib.G3[mi]](y), is[lib.G3[mi]](y), is[*lib.G3[mi]](x))
	}
	switch v := any(lib.F45[mi](mi(4))).(type) {
	case *lib.G3[lib.J2]:
		fmt.Println(154, "other")
	case *lib.G3[mi]:
		fmt.Println(154, "own")
		_ = v
	default:
		fmt.Println(154, "default")
	}
	{
		var x *lib.G3[*mp] = lib.F45(&mp{5})
		fmt.Println(155, is[*lib.G3[*mp]](x))
	}
	{
		x := lib.F45(&mp{5})
		y := x
		fmt.Println(155, y.Sum(), is[*lib.G3[*mp]](y), is[lib.G3[*mp]](y), is[*lib.G3[*mp]](x))
	}
	{
		var f func(*mp) *lib.G3[*mp] = lib.F45[*mp]
		fmt.Println(155, is[*lib.G3[*mp]](f(&mp{5})))
	}
	switch v := any(lib.F45(&mp{5})).(type) {
	case *lib.G3[lib.J1]:
		fmt.Println(155, "other")
	case *lib.G3[*mp]:
		fmt.Println(155, "own")
		_ = v
	default:
		fmt.Println(155, "default")
	}
}

func p360() {
	{
		var x *lib.G3[lib.Val] = lib.F45[lib.Val](lib.NewVal(6))
		fmt.Println(156, is[*lib.G3[lib.Val]](x))
	}
	{
		x := lib.F45[lib.Val](lib.NewVal(6))
		y := x
		fmt.Println(156, y.Sum(), is[*lib.G3[lib.Val]](y), is[lib.G3[lib.Val]](y), is[*lib.G3[lib.Val]](x))
	}
	switch v := any(lib.F45[lib.Val](lib.NewVal(6))).(type) {
	case *lib.G3[lib.Ib]:
		fmt.Println(156, "other")
	case *lib.G3[lib.Val]:
		fmt.Println(156, "own")
		_ = v
	default:
		fmt.Println(156, "default")
	}
	{
		var x *lib.G3[*lib.Ptr] = lib.F45(lib.NewPtr(7))
		fmt.Println(157, is[*lib.G3[*lib.Ptr]](x))
	}
	{
		x := lib.F45(lib.NewPtr(7))
		y := x
		fmt.Println(157, y.Sum(), is[*lib.G3[*lib.Ptr]](y), is[lib.G3[*lib.Ptr]](y), is[*lib.G3[*lib.Ptr]](x))
	}
	{
		var x *lib.G3[lib.J1] = lib.F45[lib.J1](lib.J1(mv{8}))
		fmt.Println(158, is[*lib.G3[lib.J1]](x))
	}
	{
		x := lib.F45[lib.J1](lib.J1(mv{8}))
		y := x
		fmt.Println(158, y.Sum(), is[*lib.G3[lib.J1]](y), is[lib.G3[lib.J1]](y), is[*lib.G3[lib.J1]](x))
	}
	{
		var x chan *lib.G6[mv] = lib.F46(mv{3})
		fmt.Println(159, is[chan *lib.G6[mv]](x))
	}
	{
		x := lib.F46(mv{3})
		y := (<-x)
		fmt.Println(159, y.Sum(), is[*lib.G6[mv]](y), is[lib.G6[mv]](y), is[chan *lib.G6[mv]](x))
	}
	{
		var x chan *lib.G6[*lib.Ptr] = lib.F46(lib.NewPtr(7))
		fmt.Println(160, is[chan *lib.G6[*lib.Ptr]](x))
	}
	{
		x := lib.F46(lib.NewPtr(7))
		y := (<-x)
		fmt.Println(160, y.Sum(), is[*lib.G6[*lib.Ptr]](y), is[lib.G6[*lib.Ptr]](y), is[chan *lib.G6[*lib.Ptr]](x))
	}
	switch v := any(lib.F46(lib.NewPtr(7))).(type) {
	case chan *lib.G6[*lib.Ptr]:
		fmt.Println(160, "own")
		_ = v
	default:
		fmt.Println(160, "default")
	}
	{
		x := lib.F47(mv{3})
		fmt.Println(161, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F47[mi](mi(4))
		fmt.Println(162, fmt.Sprintf("%T", x) != "")
	}
	{
		var x map[string]*lib.G0[mv] = lib.F48(mv{3})
		fmt.Println(163, is[map[string]*lib.G0[mv]](x))
	}
	{
		x := lib.F48(mv{3})
		y := x["k"]
		fmt.Println(163, y.Sum(), is[*lib.G0[mv]](y), is[lib.G0[mv]](y), is[map[string]*lib.G0[mv]](x))
	}
	{
		var x map[string]*lib.G0[mi] = lib.F48(mi(4))
		fmt.Println(164, is[map[string]*lib.G0[mi]](x))
	}
	{
		x := lib.F48(mi(4))
		y := x["k"]
		fmt.Println(164, y.Sum(), is[*lib.G0[mi]](y), is[lib.G0[mi]](y), is[map[string]*lib.G0[mi]](x))
	}
	switch v := any(lib.F48(mi(4))).(type) {
	case map[string]*lib.G0[*mp]:
		fmt.Println(164, "other")
	case map[string]*lib.G0[mi]:
		fmt.Println(164, "own")
		_ = v
	default:
		fmt.Println(164, "default")
	}
	{
		var x map[string]*lib.G0[*mp] = lib.F48(&mp{5})
		fmt.Println(165, is[map[string]*lib.G0[*mp]](x))
	}
	{
		x := lib.F48(&mp{5})
		y := x["k"]
		fmt.Println(165, y.Sum(), is[*lib.G0[*mp]](y), is[lib.G0[*mp]](y), is[map[string]*lib.G0[*mp]](x))
	}
	switch v := any(lib.F48(&mp{5})).(type) {
	case map[string]*lib.G0[lib.Val]:
		fmt.Println(165, "other")
	case map[string]*lib.G0[*mp]:
		fmt.Println(165, "own")
		_ = v
	default:
		fmt.Println(165, "default")
	}
	{
		var x map[string]*lib.G0[*lib.Ptr] = lib.F48[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(166, is[map[string]*lib.G0[*lib.Ptr]](x))
	}
	{
		x := lib.F48[*lib.Ptr](lib.NewPtr(7))
		y := x["k"]
		fmt.Println(166, y.Sum(), is[*lib.G0[*lib.Ptr]](y), is[lib.G0[*lib.Ptr]](y), is[map[string]*lib.G0[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) map[string]*lib.G0[*lib.Ptr] = lib.F48[*lib.Ptr]
		fmt.Println(166, is[map[string]*lib.G0[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var x *lib.G1[*mp] = lib.F49(&mp{5})
		fmt.Println(167, is[*lib.G1[*mp]](x))
	}
	{
		x := lib.F49(&mp{5})
		y := x
		fmt.Println(167, y.Sum(), is[*lib.G1[*mp]](y), is[lib.G1[*mp]](y), is[*lib.G1[*mp]](x))
	}
	switch v := any(lib.F49(&mp{5})).(type) {
	case *lib.G1[*mp]:
		fmt.Println(167, "own")
		_ = v
	default:
		fmt.Println(167, "default")
	}
	{
		var x *lib.G1[lib.J1] = lib.F49[lib.J1](lib.J1(mv{8}))
		fmt.Println(168, is[*lib.G1[lib.J1]](x))
	}
	{
		x := lib.F49[lib.J1](lib.J1(mv{8}))
		y := x
		fmt.Println(168, y.Sum(), is[*lib.G1[lib.J1]](y), is[lib.G1[lib.J1]](y), is[*lib.G1[lib.J1]](x))
	}
}

func main() {
	p0()
	p40()
	p80()
	p120()
	p160()
	p200()
	p240()
	p280()
	p320()
	p360()
}

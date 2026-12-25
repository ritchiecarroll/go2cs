package main

import (
	"fmt"

	"example.com/hn3/lib"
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
		var x *lib.G11[mv] = lib.F0[mv](mv{3})
		fmt.Println(1, is[*lib.G11[mv]](x))
	}
	{
		x := lib.F0[mv](mv{3})
		y := x
		fmt.Println(1, y.Sum(), is[*lib.G11[mv]](y), is[lib.G11[mv]](y), is[*lib.G11[mv]](x))
	}
	{
		var f func(mv) *lib.G11[mv] = lib.F0[mv]
		fmt.Println(1, is[*lib.G11[mv]](f(mv{3})))
	}
	{
		var x *lib.G11[mi] = lib.F0(mi(4))
		fmt.Println(2, is[*lib.G11[mi]](x))
	}
	{
		x := lib.F0(mi(4))
		y := x
		fmt.Println(2, y.Sum(), is[*lib.G11[mi]](y), is[lib.G11[mi]](y), is[*lib.G11[mi]](x))
	}
	switch v := any(lib.F0(mi(4))).(type) {
	case *lib.G11[mv]:
		fmt.Println(2, "other")
	case *lib.G11[mi]:
		fmt.Println(2, "own")
		_ = v
	default:
		fmt.Println(2, "default")
	}
	{
		var x *lib.G11[*mp] = lib.F0[*mp](&mp{5})
		fmt.Println(3, is[*lib.G11[*mp]](x))
	}
	{
		x := lib.F0[*mp](&mp{5})
		y := x
		fmt.Println(3, y.Sum(), is[*lib.G11[*mp]](y), is[lib.G11[*mp]](y), is[*lib.G11[*mp]](x))
	}
	{
		var x *lib.G11[*lib.Ptr] = lib.F0(lib.NewPtr(7))
		fmt.Println(4, is[*lib.G11[*lib.Ptr]](x))
	}
	{
		x := lib.F0(lib.NewPtr(7))
		y := x
		fmt.Println(4, y.Sum(), is[*lib.G11[*lib.Ptr]](y), is[lib.G11[*lib.Ptr]](y), is[*lib.G11[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) *lib.G11[*lib.Ptr] = lib.F0[*lib.Ptr]
		fmt.Println(4, is[*lib.G11[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		x := lib.F1(lib.NewVal(6))
		fmt.Println(5, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F1(lib.J2(mv{8}))
		fmt.Println(6, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F1[lib.J5](lib.J5(mv{8}))
		fmt.Println(7, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F2[mv](mv{3})
		fmt.Println(8, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F2[mi](mi(4))
		fmt.Println(9, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F2(lib.NewVal(6))
		fmt.Println(10, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F2(lib.NewPtr(7))
		fmt.Println(11, fmt.Sprintf("%T", x) != "")
	}
	{
		var x chan *lib.G7[mv] = lib.F3[mv](mv{3})
		fmt.Println(12, is[chan *lib.G7[mv]](x))
	}
	{
		x := lib.F3[mv](mv{3})
		y := (<-x)
		fmt.Println(12, y.Sum(), is[*lib.G7[mv]](y), is[lib.G7[mv]](y), is[chan *lib.G7[mv]](x))
	}
	{
		var f func(mv) chan *lib.G7[mv] = lib.F3[mv]
		fmt.Println(12, is[chan *lib.G7[mv]](f(mv{3})))
	}
	switch v := any(lib.F3[mv](mv{3})).(type) {
	case chan *lib.G7[lib.Ia]:
		fmt.Println(12, "other")
	case chan *lib.G7[mv]:
		fmt.Println(12, "own")
		_ = v
	default:
		fmt.Println(12, "default")
	}
	{
		var x chan *lib.G7[mi] = lib.F3(mi(4))
		fmt.Println(13, is[chan *lib.G7[mi]](x))
	}
	{
		x := lib.F3(mi(4))
		y := (<-x)
		fmt.Println(13, y.Sum(), is[*lib.G7[mi]](y), is[lib.G7[mi]](y), is[chan *lib.G7[mi]](x))
	}
	{
		var f func(mi) chan *lib.G7[mi] = lib.F3[mi]
		fmt.Println(13, is[chan *lib.G7[mi]](f(mi(4))))
	}
	switch v := any(lib.F3(mi(4))).(type) {
	case chan *lib.G7[lib.Val]:
		fmt.Println(13, "other")
	case chan *lib.G7[mi]:
		fmt.Println(13, "own")
		_ = v
	default:
		fmt.Println(13, "default")
	}
	{
		var x chan *lib.G7[lib.Val] = lib.F3[lib.Val](lib.NewVal(6))
		fmt.Println(14, is[chan *lib.G7[lib.Val]](x))
	}
	{
		x := lib.F3[lib.Val](lib.NewVal(6))
		y := (<-x)
		fmt.Println(14, y.Sum(), is[*lib.G7[lib.Val]](y), is[lib.G7[lib.Val]](y), is[chan *lib.G7[lib.Val]](x))
	}
	{
		var x chan *lib.G7[lib.J5] = lib.F3[lib.J5](lib.J5(mv{8}))
		fmt.Println(15, is[chan *lib.G7[lib.J5]](x))
	}
	{
		x := lib.F3[lib.J5](lib.J5(mv{8}))
		y := (<-x)
		fmt.Println(15, y.Sum(), is[*lib.G7[lib.J5]](y), is[lib.G7[lib.J5]](y), is[chan *lib.G7[lib.J5]](x))
	}
	{
		var x func() *lib.G7[mv] = lib.F4(mv{3})
		fmt.Println(16, is[func() *lib.G7[mv]](x))
	}
	{
		x := lib.F4(mv{3})
		y := x()
		fmt.Println(16, y.Sum(), is[*lib.G7[mv]](y), is[lib.G7[mv]](y), is[func() *lib.G7[mv]](x))
	}
	{
		var x func() *lib.G7[lib.Val] = lib.F4(lib.NewVal(6))
		fmt.Println(17, is[func() *lib.G7[lib.Val]](x))
	}
	{
		x := lib.F4(lib.NewVal(6))
		y := x()
		fmt.Println(17, y.Sum(), is[*lib.G7[lib.Val]](y), is[lib.G7[lib.Val]](y), is[func() *lib.G7[lib.Val]](x))
	}
	{
		var x func() *lib.G7[*lib.Ptr] = lib.F4[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(18, is[func() *lib.G7[*lib.Ptr]](x))
	}
	{
		x := lib.F4[*lib.Ptr](lib.NewPtr(7))
		y := x()
		fmt.Println(18, y.Sum(), is[*lib.G7[*lib.Ptr]](y), is[lib.G7[*lib.Ptr]](y), is[func() *lib.G7[*lib.Ptr]](x))
	}
	{
		var x func() *lib.G7[lib.J2] = lib.F4(lib.J2(mv{8}))
		fmt.Println(19, is[func() *lib.G7[lib.J2]](x))
	}
	{
		x := lib.F4(lib.J2(mv{8}))
		y := x()
		fmt.Println(19, y.Sum(), is[*lib.G7[lib.J2]](y), is[lib.G7[lib.J2]](y), is[func() *lib.G7[lib.J2]](x))
	}
	{
		var x func() *lib.G7[lib.J3] = lib.F4(lib.J3(mv{8}))
		fmt.Println(20, is[func() *lib.G7[lib.J3]](x))
	}
	{
		x := lib.F4(lib.J3(mv{8}))
		y := x()
		fmt.Println(20, y.Sum(), is[*lib.G7[lib.J3]](y), is[lib.G7[lib.J3]](y), is[func() *lib.G7[lib.J3]](x))
	}
}

func p40() {
	{
		var x func() *lib.G7[lib.J5] = lib.F4(lib.J5(mv{8}))
		fmt.Println(21, is[func() *lib.G7[lib.J5]](x))
	}
	{
		x := lib.F4(lib.J5(mv{8}))
		y := x()
		fmt.Println(21, y.Sum(), is[*lib.G7[lib.J5]](y), is[lib.G7[lib.J5]](y), is[func() *lib.G7[lib.J5]](x))
	}
	{
		var x func() *lib.G6[mv] = lib.F5(mv{3})
		fmt.Println(22, is[func() *lib.G6[mv]](x))
	}
	{
		x := lib.F5(mv{3})
		y := x()
		fmt.Println(22, y.Sum(), is[*lib.G6[mv]](y), is[lib.G6[mv]](y), is[func() *lib.G6[mv]](x))
	}
	{
		var f func(mv) func() *lib.G6[mv] = lib.F5[mv]
		fmt.Println(22, is[func() *lib.G6[mv]](f(mv{3})))
	}
	{
		var x func() *lib.G6[*mp] = lib.F5(&mp{5})
		fmt.Println(23, is[func() *lib.G6[*mp]](x))
	}
	{
		x := lib.F5(&mp{5})
		y := x()
		fmt.Println(23, y.Sum(), is[*lib.G6[*mp]](y), is[lib.G6[*mp]](y), is[func() *lib.G6[*mp]](x))
	}
	{
		var x func() *lib.G6[*lib.Ptr] = lib.F5[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(24, is[func() *lib.G6[*lib.Ptr]](x))
	}
	{
		x := lib.F5[*lib.Ptr](lib.NewPtr(7))
		y := x()
		fmt.Println(24, y.Sum(), is[*lib.G6[*lib.Ptr]](y), is[lib.G6[*lib.Ptr]](y), is[func() *lib.G6[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) func() *lib.G6[*lib.Ptr] = lib.F5[*lib.Ptr]
		fmt.Println(24, is[func() *lib.G6[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		x := lib.F6[mv](mv{3})
		fmt.Println(25, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F6(&mp{5})
		fmt.Println(26, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F6[lib.Val](lib.NewVal(6))
		fmt.Println(27, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F6(lib.NewPtr(7))
		fmt.Println(28, fmt.Sprintf("%T", x) != "")
	}
	{
		var i any = lib.F7[mv](mv{3})
		x, ok := i.(*lib.G7[mv])
		fmt.Println(29, ok, x.Sum())
	}
	{
		var i any = lib.F7[mi](mi(4))
		x, ok := i.(*lib.G7[mi])
		fmt.Println(30, ok, x.Sum())
	}
	{
		var i any = lib.F7[lib.J2](lib.J2(mv{8}))
		x, ok := i.(*lib.G7[lib.J2])
		fmt.Println(31, ok, x.Sum())
	}
	{
		var x []lib.G7[mv] = lib.F8[mv](mv{3})
		fmt.Println(32, is[[]lib.G7[mv]](x))
	}
	{
		x := lib.F8[mv](mv{3})
		y := x[0]
		fmt.Println(32, y.Sum(), is[*lib.G7[mv]](y), is[lib.G7[mv]](y), is[[]lib.G7[mv]](x))
	}
	{
		var f func(mv) []lib.G7[mv] = lib.F8[mv]
		fmt.Println(32, is[[]lib.G7[mv]](f(mv{3})))
	}
	{
		var x []lib.G7[lib.Ia] = lib.F8(lib.Ia(mv{8}))
		fmt.Println(33, is[[]lib.G7[lib.Ia]](x))
	}
	{
		x := lib.F8(lib.Ia(mv{8}))
		y := x[0]
		fmt.Println(33, y.Sum(), is[*lib.G7[lib.Ia]](y), is[lib.G7[lib.Ia]](y), is[[]lib.G7[lib.Ia]](x))
	}
	{
		var f func(lib.Ia) []lib.G7[lib.Ia] = lib.F8[lib.Ia]
		fmt.Println(33, is[[]lib.G7[lib.Ia]](f(lib.Ia(mv{8}))))
	}
	{
		var x []lib.G7[lib.J3] = lib.F8[lib.J3](lib.J3(mv{8}))
		fmt.Println(34, is[[]lib.G7[lib.J3]](x))
	}
	{
		x := lib.F8[lib.J3](lib.J3(mv{8}))
		y := x[0]
		fmt.Println(34, y.Sum(), is[*lib.G7[lib.J3]](y), is[lib.G7[lib.J3]](y), is[[]lib.G7[lib.J3]](x))
	}
	{
		var f func(lib.J3) []lib.G7[lib.J3] = lib.F8[lib.J3]
		fmt.Println(34, is[[]lib.G7[lib.J3]](f(lib.J3(mv{8}))))
	}
	switch v := any(lib.F8[lib.J3](lib.J3(mv{8}))).(type) {
	case []lib.G7[lib.J5]:
		fmt.Println(34, "other")
	case []lib.G7[lib.J3]:
		fmt.Println(34, "own")
		_ = v
	default:
		fmt.Println(34, "default")
	}
	{
		var x func() *lib.G6[mv] = lib.F9(mv{3})
		fmt.Println(35, is[func() *lib.G6[mv]](x))
	}
	{
		x := lib.F9(mv{3})
		y := x()
		fmt.Println(35, y.Sum(), is[*lib.G6[mv]](y), is[lib.G6[mv]](y), is[func() *lib.G6[mv]](x))
	}
	{
		var x func() *lib.G6[*mp] = lib.F9(&mp{5})
		fmt.Println(36, is[func() *lib.G6[*mp]](x))
	}
	{
		x := lib.F9(&mp{5})
		y := x()
		fmt.Println(36, y.Sum(), is[*lib.G6[*mp]](y), is[lib.G6[*mp]](y), is[func() *lib.G6[*mp]](x))
	}
	{
		var f func(*mp) func() *lib.G6[*mp] = lib.F9[*mp]
		fmt.Println(36, is[func() *lib.G6[*mp]](f(&mp{5})))
	}
	{
		var x func() *lib.G6[*lib.Ptr] = lib.F9[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(37, is[func() *lib.G6[*lib.Ptr]](x))
	}
	{
		x := lib.F9[*lib.Ptr](lib.NewPtr(7))
		y := x()
		fmt.Println(37, y.Sum(), is[*lib.G6[*lib.Ptr]](y), is[lib.G6[*lib.Ptr]](y), is[func() *lib.G6[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) func() *lib.G6[*lib.Ptr] = lib.F9[*lib.Ptr]
		fmt.Println(37, is[func() *lib.G6[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var x func() *lib.G6[lib.J3] = lib.F9[lib.J3](lib.J3(mv{8}))
		fmt.Println(38, is[func() *lib.G6[lib.J3]](x))
	}
	{
		x := lib.F9[lib.J3](lib.J3(mv{8}))
		y := x()
		fmt.Println(38, y.Sum(), is[*lib.G6[lib.J3]](y), is[lib.G6[lib.J3]](y), is[func() *lib.G6[lib.J3]](x))
	}
	{
		var f func(lib.J3) func() *lib.G6[lib.J3] = lib.F9[lib.J3]
		fmt.Println(38, is[func() *lib.G6[lib.J3]](f(lib.J3(mv{8}))))
	}
	{
		var x *lib.G2[mv] = lib.F10[mv](mv{3})
		fmt.Println(39, is[*lib.G2[mv]](x))
	}
	{
		x := lib.F10[mv](mv{3})
		y := x
		fmt.Println(39, y.Sum(), is[*lib.G2[mv]](y), is[lib.G2[mv]](y), is[*lib.G2[mv]](x))
	}
}

func p80() {
	{
		var f func(mv) *lib.G2[mv] = lib.F10[mv]
		fmt.Println(39, is[*lib.G2[mv]](f(mv{3})))
	}
	{
		var x *lib.G2[mi] = lib.F10[mi](mi(4))
		fmt.Println(40, is[*lib.G2[mi]](x))
	}
	{
		x := lib.F10[mi](mi(4))
		y := x
		fmt.Println(40, y.Sum(), is[*lib.G2[mi]](y), is[lib.G2[mi]](y), is[*lib.G2[mi]](x))
	}
	switch v := any(lib.F10[mi](mi(4))).(type) {
	case *lib.G2[mi]:
		fmt.Println(40, "own")
		_ = v
	default:
		fmt.Println(40, "default")
	}
	{
		var x *lib.G2[*mp] = lib.F10(&mp{5})
		fmt.Println(41, is[*lib.G2[*mp]](x))
	}
	{
		x := lib.F10(&mp{5})
		y := x
		fmt.Println(41, y.Sum(), is[*lib.G2[*mp]](y), is[lib.G2[*mp]](y), is[*lib.G2[*mp]](x))
	}
	{
		var f func(*mp) *lib.G2[*mp] = lib.F10[*mp]
		fmt.Println(41, is[*lib.G2[*mp]](f(&mp{5})))
	}
	{
		var x *lib.G2[lib.Val] = lib.F10[lib.Val](lib.NewVal(6))
		fmt.Println(42, is[*lib.G2[lib.Val]](x))
	}
	{
		x := lib.F10[lib.Val](lib.NewVal(6))
		y := x
		fmt.Println(42, y.Sum(), is[*lib.G2[lib.Val]](y), is[lib.G2[lib.Val]](y), is[*lib.G2[lib.Val]](x))
	}
	switch v := any(lib.F10[lib.Val](lib.NewVal(6))).(type) {
	case *lib.G2[lib.Val]:
		fmt.Println(42, "own")
		_ = v
	default:
		fmt.Println(42, "default")
	}
	{
		var x *lib.G2[*lib.Ptr] = lib.F10[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(43, is[*lib.G2[*lib.Ptr]](x))
	}
	{
		x := lib.F10[*lib.Ptr](lib.NewPtr(7))
		y := x
		fmt.Println(43, y.Sum(), is[*lib.G2[*lib.Ptr]](y), is[lib.G2[*lib.Ptr]](y), is[*lib.G2[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) *lib.G2[*lib.Ptr] = lib.F10[*lib.Ptr]
		fmt.Println(43, is[*lib.G2[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		x := lib.F11(mi(4))
		fmt.Println(44, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F11[*mp](&mp{5})
		fmt.Println(45, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F11(lib.NewVal(6))
		fmt.Println(46, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F11[lib.J5](lib.J5(mv{8}))
		fmt.Println(47, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F12[mv](mv{3})
		fmt.Println(48, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F12(lib.NewPtr(7))
		fmt.Println(49, fmt.Sprintf("%T", x) != "")
	}
	{
		var x []lib.G8[mv] = lib.F13(mv{3})
		fmt.Println(50, is[[]lib.G8[mv]](x))
	}
	{
		x := lib.F13(mv{3})
		y := x[0]
		fmt.Println(50, y.Sum(), is[*lib.G8[mv]](y), is[lib.G8[mv]](y), is[[]lib.G8[mv]](x))
	}
	switch v := any(lib.F13(mv{3})).(type) {
	case []lib.G8[mv]:
		fmt.Println(50, "own")
		_ = v
	default:
		fmt.Println(50, "default")
	}
	{
		var x []lib.G8[mi] = lib.F13(mi(4))
		fmt.Println(51, is[[]lib.G8[mi]](x))
	}
	{
		x := lib.F13(mi(4))
		y := x[0]
		fmt.Println(51, y.Sum(), is[*lib.G8[mi]](y), is[lib.G8[mi]](y), is[[]lib.G8[mi]](x))
	}
	switch v := any(lib.F13(mi(4))).(type) {
	case []lib.G8[mi]:
		fmt.Println(51, "own")
		_ = v
	default:
		fmt.Println(51, "default")
	}
	{
		var x []lib.G8[*mp] = lib.F13(&mp{5})
		fmt.Println(52, is[[]lib.G8[*mp]](x))
	}
	{
		x := lib.F13(&mp{5})
		y := x[0]
		fmt.Println(52, y.Sum(), is[*lib.G8[*mp]](y), is[lib.G8[*mp]](y), is[[]lib.G8[*mp]](x))
	}
	{
		var f func(*mp) []lib.G8[*mp] = lib.F13[*mp]
		fmt.Println(52, is[[]lib.G8[*mp]](f(&mp{5})))
	}
	switch v := any(lib.F13(&mp{5})).(type) {
	case []lib.G8[*mp]:
		fmt.Println(52, "own")
		_ = v
	default:
		fmt.Println(52, "default")
	}
	{
		var x []lib.G8[lib.Val] = lib.F13[lib.Val](lib.NewVal(6))
		fmt.Println(53, is[[]lib.G8[lib.Val]](x))
	}
	{
		x := lib.F13[lib.Val](lib.NewVal(6))
		y := x[0]
		fmt.Println(53, y.Sum(), is[*lib.G8[lib.Val]](y), is[lib.G8[lib.Val]](y), is[[]lib.G8[lib.Val]](x))
	}
	{
		var f func(lib.Val) []lib.G8[lib.Val] = lib.F13[lib.Val]
		fmt.Println(53, is[[]lib.G8[lib.Val]](f(lib.NewVal(6))))
	}
	{
		var x []lib.G8[*lib.Ptr] = lib.F13[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(54, is[[]lib.G8[*lib.Ptr]](x))
	}
	{
		x := lib.F13[*lib.Ptr](lib.NewPtr(7))
		y := x[0]
		fmt.Println(54, y.Sum(), is[*lib.G8[*lib.Ptr]](y), is[lib.G8[*lib.Ptr]](y), is[[]lib.G8[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) []lib.G8[*lib.Ptr] = lib.F13[*lib.Ptr]
		fmt.Println(54, is[[]lib.G8[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var x map[string]*lib.G6[mv] = lib.F14[mv](mv{3})
		fmt.Println(55, is[map[string]*lib.G6[mv]](x))
	}
	{
		x := lib.F14[mv](mv{3})
		y := x["k"]
		fmt.Println(55, y.Sum(), is[*lib.G6[mv]](y), is[lib.G6[mv]](y), is[map[string]*lib.G6[mv]](x))
	}
	{
		var x map[string]*lib.G6[lib.Val] = lib.F14(lib.NewVal(6))
		fmt.Println(56, is[map[string]*lib.G6[lib.Val]](x))
	}
	{
		x := lib.F14(lib.NewVal(6))
		y := x["k"]
		fmt.Println(56, y.Sum(), is[*lib.G6[lib.Val]](y), is[lib.G6[lib.Val]](y), is[map[string]*lib.G6[lib.Val]](x))
	}
	{
		var f func(lib.Val) map[string]*lib.G6[lib.Val] = lib.F14[lib.Val]
		fmt.Println(56, is[map[string]*lib.G6[lib.Val]](f(lib.NewVal(6))))
	}
}

func p120() {
	{
		var x map[string]*lib.G6[lib.J3] = lib.F14(lib.J3(mv{8}))
		fmt.Println(57, is[map[string]*lib.G6[lib.J3]](x))
	}
	{
		x := lib.F14(lib.J3(mv{8}))
		y := x["k"]
		fmt.Println(57, y.Sum(), is[*lib.G6[lib.J3]](y), is[lib.G6[lib.J3]](y), is[map[string]*lib.G6[lib.J3]](x))
	}
	switch v := any(lib.F14(lib.J3(mv{8}))).(type) {
	case map[string]*lib.G6[mi]:
		fmt.Println(57, "other")
	case map[string]*lib.G6[lib.J3]:
		fmt.Println(57, "own")
		_ = v
	default:
		fmt.Println(57, "default")
	}
	{
		x := lib.F15[mv](mv{3})
		fmt.Println(58, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F15(&mp{5})
		fmt.Println(59, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F15[lib.Val](lib.NewVal(6))
		fmt.Println(60, fmt.Sprintf("%T", x) != "")
	}
	{
		var x lib.G6[mv] = lib.F16[mv](mv{3})
		fmt.Println(61, is[lib.G6[mv]](x))
	}
	{
		x := lib.F16[mv](mv{3})
		y := x
		fmt.Println(61, y.Sum(), is[*lib.G6[mv]](y), is[lib.G6[mv]](y), is[lib.G6[mv]](x))
	}
	{
		var x lib.G6[mi] = lib.F16(mi(4))
		fmt.Println(62, is[lib.G6[mi]](x))
	}
	{
		x := lib.F16(mi(4))
		y := x
		fmt.Println(62, y.Sum(), is[*lib.G6[mi]](y), is[lib.G6[mi]](y), is[lib.G6[mi]](x))
	}
	switch v := any(lib.F16(mi(4))).(type) {
	case lib.G6[mv]:
		fmt.Println(62, "other")
	case lib.G6[mi]:
		fmt.Println(62, "own")
		_ = v
	default:
		fmt.Println(62, "default")
	}
	{
		var x lib.G6[*mp] = lib.F16[*mp](&mp{5})
		fmt.Println(63, is[lib.G6[*mp]](x))
	}
	{
		x := lib.F16[*mp](&mp{5})
		y := x
		fmt.Println(63, y.Sum(), is[*lib.G6[*mp]](y), is[lib.G6[*mp]](y), is[lib.G6[*mp]](x))
	}
	{
		var f func(*mp) lib.G6[*mp] = lib.F16[*mp]
		fmt.Println(63, is[lib.G6[*mp]](f(&mp{5})))
	}
	switch v := any(lib.F16[*mp](&mp{5})).(type) {
	case lib.G6[*mp]:
		fmt.Println(63, "own")
		_ = v
	default:
		fmt.Println(63, "default")
	}
	{
		var x lib.G6[*lib.Ptr] = lib.F16[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(64, is[lib.G6[*lib.Ptr]](x))
	}
	{
		x := lib.F16[*lib.Ptr](lib.NewPtr(7))
		y := x
		fmt.Println(64, y.Sum(), is[*lib.G6[*lib.Ptr]](y), is[lib.G6[*lib.Ptr]](y), is[lib.G6[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) lib.G6[*lib.Ptr] = lib.F16[*lib.Ptr]
		fmt.Println(64, is[lib.G6[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	switch v := any(lib.F16[*lib.Ptr](lib.NewPtr(7))).(type) {
	case lib.G6[lib.J2]:
		fmt.Println(64, "other")
	case lib.G6[*lib.Ptr]:
		fmt.Println(64, "own")
		_ = v
	default:
		fmt.Println(64, "default")
	}
	{
		var x lib.G6[lib.J2] = lib.F16(lib.J2(mv{8}))
		fmt.Println(65, is[lib.G6[lib.J2]](x))
	}
	{
		x := lib.F16(lib.J2(mv{8}))
		y := x
		fmt.Println(65, y.Sum(), is[*lib.G6[lib.J2]](y), is[lib.G6[lib.J2]](y), is[lib.G6[lib.J2]](x))
	}
	{
		var f func(lib.J2) lib.G6[lib.J2] = lib.F16[lib.J2]
		fmt.Println(65, is[lib.G6[lib.J2]](f(lib.J2(mv{8}))))
	}
	switch v := any(lib.F16(lib.J2(mv{8}))).(type) {
	case lib.G6[lib.J2]:
		fmt.Println(65, "own")
		_ = v
	default:
		fmt.Println(65, "default")
	}
	{
		var x lib.G6[lib.J3] = lib.F16[lib.J3](lib.J3(mv{8}))
		fmt.Println(66, is[lib.G6[lib.J3]](x))
	}
	{
		x := lib.F16[lib.J3](lib.J3(mv{8}))
		y := x
		fmt.Println(66, y.Sum(), is[*lib.G6[lib.J3]](y), is[lib.G6[lib.J3]](y), is[lib.G6[lib.J3]](x))
	}
	{
		var f func(lib.J3) lib.G6[lib.J3] = lib.F16[lib.J3]
		fmt.Println(66, is[lib.G6[lib.J3]](f(lib.J3(mv{8}))))
	}
	{
		var x chan *lib.G11[mv] = lib.F17[mv](mv{3})
		fmt.Println(67, is[chan *lib.G11[mv]](x))
	}
	{
		x := lib.F17[mv](mv{3})
		y := (<-x)
		fmt.Println(67, y.Sum(), is[*lib.G11[mv]](y), is[lib.G11[mv]](y), is[chan *lib.G11[mv]](x))
	}
	{
		var x chan *lib.G11[*mp] = lib.F17[*mp](&mp{5})
		fmt.Println(68, is[chan *lib.G11[*mp]](x))
	}
	{
		x := lib.F17[*mp](&mp{5})
		y := (<-x)
		fmt.Println(68, y.Sum(), is[*lib.G11[*mp]](y), is[lib.G11[*mp]](y), is[chan *lib.G11[*mp]](x))
	}
	{
		var x chan *lib.G11[lib.Val] = lib.F17(lib.NewVal(6))
		fmt.Println(69, is[chan *lib.G11[lib.Val]](x))
	}
	{
		x := lib.F17(lib.NewVal(6))
		y := (<-x)
		fmt.Println(69, y.Sum(), is[*lib.G11[lib.Val]](y), is[lib.G11[lib.Val]](y), is[chan *lib.G11[lib.Val]](x))
	}
	{
		var f func(lib.Val) chan *lib.G11[lib.Val] = lib.F17[lib.Val]
		fmt.Println(69, is[chan *lib.G11[lib.Val]](f(lib.NewVal(6))))
	}
	switch v := any(lib.F17(lib.NewVal(6))).(type) {
	case chan *lib.G11[*mp]:
		fmt.Println(69, "other")
	case chan *lib.G11[lib.Val]:
		fmt.Println(69, "own")
		_ = v
	default:
		fmt.Println(69, "default")
	}
	{
		var x chan *lib.G11[*lib.Ptr] = lib.F17[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(70, is[chan *lib.G11[*lib.Ptr]](x))
	}
	{
		x := lib.F17[*lib.Ptr](lib.NewPtr(7))
		y := (<-x)
		fmt.Println(70, y.Sum(), is[*lib.G11[*lib.Ptr]](y), is[lib.G11[*lib.Ptr]](y), is[chan *lib.G11[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) chan *lib.G11[*lib.Ptr] = lib.F17[*lib.Ptr]
		fmt.Println(70, is[chan *lib.G11[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var i any = lib.F18(mi(4))
		x, ok := i.(*lib.G0[mi])
		fmt.Println(71, ok, x.Sum())
	}
	{
		var i any = lib.F18(&mp{5})
		x, ok := i.(*lib.G0[*mp])
		fmt.Println(72, ok, x.Sum())
	}
	{
		var i any = lib.F18[lib.Val](lib.NewVal(6))
		x, ok := i.(*lib.G0[lib.Val])
		fmt.Println(73, ok, x.Sum())
	}
}

func p160() {
	{
		var i any = lib.F18(lib.J2(mv{8}))
		x, ok := i.(*lib.G0[lib.J2])
		fmt.Println(74, ok, x.Sum())
	}
	{
		var i any = lib.F19(mi(4))
		x, ok := i.(*lib.G7[mi])
		fmt.Println(75, ok, x.Sum())
	}
	{
		var i any = lib.F19[*lib.Ptr](lib.NewPtr(7))
		x, ok := i.(*lib.G7[*lib.Ptr])
		fmt.Println(76, ok, x.Sum())
	}
	{
		var i any = lib.F19(lib.J3(mv{8}))
		x, ok := i.(*lib.G7[lib.J3])
		fmt.Println(77, ok, x.Sum())
	}
	{
		var x chan *lib.G0[mi] = lib.F20(mi(4))
		fmt.Println(78, is[chan *lib.G0[mi]](x))
	}
	{
		x := lib.F20(mi(4))
		y := (<-x)
		fmt.Println(78, y.Sum(), is[*lib.G0[mi]](y), is[lib.G0[mi]](y), is[chan *lib.G0[mi]](x))
	}
	switch v := any(lib.F20(mi(4))).(type) {
	case chan *lib.G0[mi]:
		fmt.Println(78, "own")
		_ = v
	default:
		fmt.Println(78, "default")
	}
	{
		var x chan *lib.G0[*lib.Ptr] = lib.F20(lib.NewPtr(7))
		fmt.Println(79, is[chan *lib.G0[*lib.Ptr]](x))
	}
	{
		x := lib.F20(lib.NewPtr(7))
		y := (<-x)
		fmt.Println(79, y.Sum(), is[*lib.G0[*lib.Ptr]](y), is[lib.G0[*lib.Ptr]](y), is[chan *lib.G0[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) chan *lib.G0[*lib.Ptr] = lib.F20[*lib.Ptr]
		fmt.Println(79, is[chan *lib.G0[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	switch v := any(lib.F20(lib.NewPtr(7))).(type) {
	case chan *lib.G0[*lib.Ptr]:
		fmt.Println(79, "own")
		_ = v
	default:
		fmt.Println(79, "default")
	}
	{
		var x func() *lib.G11[mi] = lib.F21[mi](mi(4))
		fmt.Println(80, is[func() *lib.G11[mi]](x))
	}
	{
		x := lib.F21[mi](mi(4))
		y := x()
		fmt.Println(80, y.Sum(), is[*lib.G11[mi]](y), is[lib.G11[mi]](y), is[func() *lib.G11[mi]](x))
	}
	switch v := any(lib.F21[mi](mi(4))).(type) {
	case func() *lib.G11[lib.Val]:
		fmt.Println(80, "other")
	case func() *lib.G11[mi]:
		fmt.Println(80, "own")
		_ = v
	default:
		fmt.Println(80, "default")
	}
	{
		var x func() *lib.G11[*mp] = lib.F21(&mp{5})
		fmt.Println(81, is[func() *lib.G11[*mp]](x))
	}
	{
		x := lib.F21(&mp{5})
		y := x()
		fmt.Println(81, y.Sum(), is[*lib.G11[*mp]](y), is[lib.G11[*mp]](y), is[func() *lib.G11[*mp]](x))
	}
	switch v := any(lib.F21(&mp{5})).(type) {
	case func() *lib.G11[*mp]:
		fmt.Println(81, "own")
		_ = v
	default:
		fmt.Println(81, "default")
	}
	{
		var x func() *lib.G11[lib.Val] = lib.F21[lib.Val](lib.NewVal(6))
		fmt.Println(82, is[func() *lib.G11[lib.Val]](x))
	}
	{
		x := lib.F21[lib.Val](lib.NewVal(6))
		y := x()
		fmt.Println(82, y.Sum(), is[*lib.G11[lib.Val]](y), is[lib.G11[lib.Val]](y), is[func() *lib.G11[lib.Val]](x))
	}
	{
		var f func(lib.Val) func() *lib.G11[lib.Val] = lib.F21[lib.Val]
		fmt.Println(82, is[func() *lib.G11[lib.Val]](f(lib.NewVal(6))))
	}
	{
		var x func() *lib.G11[*lib.Ptr] = lib.F21[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(83, is[func() *lib.G11[*lib.Ptr]](x))
	}
	{
		x := lib.F21[*lib.Ptr](lib.NewPtr(7))
		y := x()
		fmt.Println(83, y.Sum(), is[*lib.G11[*lib.Ptr]](y), is[lib.G11[*lib.Ptr]](y), is[func() *lib.G11[*lib.Ptr]](x))
	}
	{
		var x map[string]*lib.G5[mv] = lib.F22(mv{3})
		fmt.Println(84, is[map[string]*lib.G5[mv]](x))
	}
	{
		x := lib.F22(mv{3})
		y := x["k"]
		fmt.Println(84, y.Sum(), is[*lib.G5[mv]](y), is[lib.G5[mv]](y), is[map[string]*lib.G5[mv]](x))
	}
	{
		var f func(mv) map[string]*lib.G5[mv] = lib.F22[mv]
		fmt.Println(84, is[map[string]*lib.G5[mv]](f(mv{3})))
	}
	{
		var x map[string]*lib.G5[lib.J2] = lib.F22(lib.J2(mv{8}))
		fmt.Println(85, is[map[string]*lib.G5[lib.J2]](x))
	}
	{
		x := lib.F22(lib.J2(mv{8}))
		y := x["k"]
		fmt.Println(85, y.Sum(), is[*lib.G5[lib.J2]](y), is[lib.G5[lib.J2]](y), is[map[string]*lib.G5[lib.J2]](x))
	}
	switch v := any(lib.F22(lib.J2(mv{8}))).(type) {
	case map[string]*lib.G5[mv]:
		fmt.Println(85, "other")
	case map[string]*lib.G5[lib.J2]:
		fmt.Println(85, "own")
		_ = v
	default:
		fmt.Println(85, "default")
	}
	{
		var i any = lib.F23[mi](mi(4))
		x, ok := i.(*lib.G10[mi])
		fmt.Println(86, ok, x.Sum())
	}
	{
		var i any = lib.F23(lib.NewVal(6))
		x, ok := i.(*lib.G10[lib.Val])
		fmt.Println(87, ok, x.Sum())
	}
	{
		var i any = lib.F23[*lib.Ptr](lib.NewPtr(7))
		x, ok := i.(*lib.G10[*lib.Ptr])
		fmt.Println(88, ok, x.Sum())
	}
	{
		var x *lib.G7[mv] = lib.F24(mv{3})
		fmt.Println(89, is[*lib.G7[mv]](x))
	}
	{
		x := lib.F24(mv{3})
		y := x
		fmt.Println(89, y.Sum(), is[*lib.G7[mv]](y), is[lib.G7[mv]](y), is[*lib.G7[mv]](x))
	}
	{
		var f func(mv) *lib.G7[mv] = lib.F24[mv]
		fmt.Println(89, is[*lib.G7[mv]](f(mv{3})))
	}
	{
		var x *lib.G7[mi] = lib.F24(mi(4))
		fmt.Println(90, is[*lib.G7[mi]](x))
	}
	{
		x := lib.F24(mi(4))
		y := x
		fmt.Println(90, y.Sum(), is[*lib.G7[mi]](y), is[lib.G7[mi]](y), is[*lib.G7[mi]](x))
	}
	{
		var f func(mi) *lib.G7[mi] = lib.F24[mi]
		fmt.Println(90, is[*lib.G7[mi]](f(mi(4))))
	}
	{
		var x *lib.G7[lib.Ia] = lib.F24[lib.Ia](lib.Ia(mv{8}))
		fmt.Println(91, is[*lib.G7[lib.Ia]](x))
	}
	{
		x := lib.F24[lib.Ia](lib.Ia(mv{8}))
		y := x
		fmt.Println(91, y.Sum(), is[*lib.G7[lib.Ia]](y), is[lib.G7[lib.Ia]](y), is[*lib.G7[lib.Ia]](x))
	}
	{
		var f func(lib.Ia) *lib.G7[lib.Ia] = lib.F24[lib.Ia]
		fmt.Println(91, is[*lib.G7[lib.Ia]](f(lib.Ia(mv{8}))))
	}
}

func p200() {
	{
		var x *lib.G7[lib.J2] = lib.F24[lib.J2](lib.J2(mv{8}))
		fmt.Println(92, is[*lib.G7[lib.J2]](x))
	}
	{
		x := lib.F24[lib.J2](lib.J2(mv{8}))
		y := x
		fmt.Println(92, y.Sum(), is[*lib.G7[lib.J2]](y), is[lib.G7[lib.J2]](y), is[*lib.G7[lib.J2]](x))
	}
	{
		var x *lib.G6[mi] = lib.F25(mi(4))
		fmt.Println(93, is[*lib.G6[mi]](x))
	}
	{
		x := lib.F25(mi(4))
		y := x
		fmt.Println(93, y.Sum(), is[*lib.G6[mi]](y), is[lib.G6[mi]](y), is[*lib.G6[mi]](x))
	}
	{
		var f func(mi) *lib.G6[mi] = lib.F25[mi]
		fmt.Println(93, is[*lib.G6[mi]](f(mi(4))))
	}
	switch v := any(lib.F25(mi(4))).(type) {
	case *lib.G6[lib.Val]:
		fmt.Println(93, "other")
	case *lib.G6[mi]:
		fmt.Println(93, "own")
		_ = v
	default:
		fmt.Println(93, "default")
	}
	{
		var x *lib.G6[*mp] = lib.F25(&mp{5})
		fmt.Println(94, is[*lib.G6[*mp]](x))
	}
	{
		x := lib.F25(&mp{5})
		y := x
		fmt.Println(94, y.Sum(), is[*lib.G6[*mp]](y), is[lib.G6[*mp]](y), is[*lib.G6[*mp]](x))
	}
	{
		var f func(*mp) *lib.G6[*mp] = lib.F25[*mp]
		fmt.Println(94, is[*lib.G6[*mp]](f(&mp{5})))
	}
	{
		var x *lib.G6[lib.Val] = lib.F25(lib.NewVal(6))
		fmt.Println(95, is[*lib.G6[lib.Val]](x))
	}
	{
		x := lib.F25(lib.NewVal(6))
		y := x
		fmt.Println(95, y.Sum(), is[*lib.G6[lib.Val]](y), is[lib.G6[lib.Val]](y), is[*lib.G6[lib.Val]](x))
	}
	{
		var x *lib.G6[lib.J2] = lib.F25[lib.J2](lib.J2(mv{8}))
		fmt.Println(96, is[*lib.G6[lib.J2]](x))
	}
	{
		x := lib.F25[lib.J2](lib.J2(mv{8}))
		y := x
		fmt.Println(96, y.Sum(), is[*lib.G6[lib.J2]](y), is[lib.G6[lib.J2]](y), is[*lib.G6[lib.J2]](x))
	}
	{
		var f func(lib.J2) *lib.G6[lib.J2] = lib.F25[lib.J2]
		fmt.Println(96, is[*lib.G6[lib.J2]](f(lib.J2(mv{8}))))
	}
	{
		var x *lib.G0[mv] = lib.F26[mv](mv{3})
		fmt.Println(97, is[*lib.G0[mv]](x))
	}
	{
		x := lib.F26[mv](mv{3})
		y := x
		fmt.Println(97, y.Sum(), is[*lib.G0[mv]](y), is[lib.G0[mv]](y), is[*lib.G0[mv]](x))
	}
	{
		var x *lib.G0[lib.Val] = lib.F26[lib.Val](lib.NewVal(6))
		fmt.Println(98, is[*lib.G0[lib.Val]](x))
	}
	{
		x := lib.F26[lib.Val](lib.NewVal(6))
		y := x
		fmt.Println(98, y.Sum(), is[*lib.G0[lib.Val]](y), is[lib.G0[lib.Val]](y), is[*lib.G0[lib.Val]](x))
	}
	{
		var f func(lib.Val) *lib.G0[lib.Val] = lib.F26[lib.Val]
		fmt.Println(98, is[*lib.G0[lib.Val]](f(lib.NewVal(6))))
	}
	switch v := any(lib.F26[lib.Val](lib.NewVal(6))).(type) {
	case *lib.G0[mi]:
		fmt.Println(98, "other")
	case *lib.G0[lib.Val]:
		fmt.Println(98, "own")
		_ = v
	default:
		fmt.Println(98, "default")
	}
	{
		var x *lib.G0[lib.J2] = lib.F26(lib.J2(mv{8}))
		fmt.Println(99, is[*lib.G0[lib.J2]](x))
	}
	{
		x := lib.F26(lib.J2(mv{8}))
		y := x
		fmt.Println(99, y.Sum(), is[*lib.G0[lib.J2]](y), is[lib.G0[lib.J2]](y), is[*lib.G0[lib.J2]](x))
	}
	{
		var f func(lib.J2) *lib.G0[lib.J2] = lib.F26[lib.J2]
		fmt.Println(99, is[*lib.G0[lib.J2]](f(lib.J2(mv{8}))))
	}
	switch v := any(lib.F26(lib.J2(mv{8}))).(type) {
	case *lib.G0[lib.J2]:
		fmt.Println(99, "own")
		_ = v
	default:
		fmt.Println(99, "default")
	}
	{
		var x *lib.G8[mv] = lib.F27(mv{3})
		fmt.Println(100, is[*lib.G8[mv]](x))
	}
	{
		x := lib.F27(mv{3})
		y := x
		fmt.Println(100, y.Sum(), is[*lib.G8[mv]](y), is[lib.G8[mv]](y), is[*lib.G8[mv]](x))
	}
	{
		var f func(mv) *lib.G8[mv] = lib.F27[mv]
		fmt.Println(100, is[*lib.G8[mv]](f(mv{3})))
	}
	{
		var x *lib.G8[*mp] = lib.F27(&mp{5})
		fmt.Println(101, is[*lib.G8[*mp]](x))
	}
	{
		x := lib.F27(&mp{5})
		y := x
		fmt.Println(101, y.Sum(), is[*lib.G8[*mp]](y), is[lib.G8[*mp]](y), is[*lib.G8[*mp]](x))
	}
	{
		var x *lib.G8[lib.Val] = lib.F27(lib.NewVal(6))
		fmt.Println(102, is[*lib.G8[lib.Val]](x))
	}
	{
		x := lib.F27(lib.NewVal(6))
		y := x
		fmt.Println(102, y.Sum(), is[*lib.G8[lib.Val]](y), is[lib.G8[lib.Val]](y), is[*lib.G8[lib.Val]](x))
	}
	{
		var f func(lib.Val) *lib.G8[lib.Val] = lib.F27[lib.Val]
		fmt.Println(102, is[*lib.G8[lib.Val]](f(lib.NewVal(6))))
	}
	switch v := any(lib.F27(lib.NewVal(6))).(type) {
	case *lib.G8[*mp]:
		fmt.Println(102, "other")
	case *lib.G8[lib.Val]:
		fmt.Println(102, "own")
		_ = v
	default:
		fmt.Println(102, "default")
	}
	{
		var x *lib.G8[lib.J2] = lib.F27(lib.J2(mv{8}))
		fmt.Println(103, is[*lib.G8[lib.J2]](x))
	}
	{
		x := lib.F27(lib.J2(mv{8}))
		y := x
		fmt.Println(103, y.Sum(), is[*lib.G8[lib.J2]](y), is[lib.G8[lib.J2]](y), is[*lib.G8[lib.J2]](x))
	}
	switch v := any(lib.F27(lib.J2(mv{8}))).(type) {
	case *lib.G8[lib.J3]:
		fmt.Println(103, "other")
	case *lib.G8[lib.J2]:
		fmt.Println(103, "own")
		_ = v
	default:
		fmt.Println(103, "default")
	}
	{
		var x *lib.G2[mv] = lib.F28(mv{3})
		fmt.Println(104, is[*lib.G2[mv]](x))
	}
	{
		x := lib.F28(mv{3})
		y := x
		fmt.Println(104, y.Sum(), is[*lib.G2[mv]](y), is[lib.G2[mv]](y), is[*lib.G2[mv]](x))
	}
	{
		var x *lib.G2[mi] = lib.F28[mi](mi(4))
		fmt.Println(105, is[*lib.G2[mi]](x))
	}
	{
		x := lib.F28[mi](mi(4))
		y := x
		fmt.Println(105, y.Sum(), is[*lib.G2[mi]](y), is[lib.G2[mi]](y), is[*lib.G2[mi]](x))
	}
}

func p240() {
	switch v := any(lib.F28[mi](mi(4))).(type) {
	case *lib.G2[mi]:
		fmt.Println(105, "own")
		_ = v
	default:
		fmt.Println(105, "default")
	}
	{
		var x *lib.G2[*mp] = lib.F28(&mp{5})
		fmt.Println(106, is[*lib.G2[*mp]](x))
	}
	{
		x := lib.F28(&mp{5})
		y := x
		fmt.Println(106, y.Sum(), is[*lib.G2[*mp]](y), is[lib.G2[*mp]](y), is[*lib.G2[*mp]](x))
	}
	{
		x := lib.F29(mi(4))
		fmt.Println(107, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F29[lib.Val](lib.NewVal(6))
		fmt.Println(108, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F29(lib.NewPtr(7))
		fmt.Println(109, fmt.Sprintf("%T", x) != "")
	}
	{
		var x []lib.G0[mv] = lib.F30(mv{3})
		fmt.Println(110, is[[]lib.G0[mv]](x))
	}
	{
		x := lib.F30(mv{3})
		y := x[0]
		fmt.Println(110, y.Sum(), is[*lib.G0[mv]](y), is[lib.G0[mv]](y), is[[]lib.G0[mv]](x))
	}
	switch v := any(lib.F30(mv{3})).(type) {
	case []lib.G0[*lib.Ptr]:
		fmt.Println(110, "other")
	case []lib.G0[mv]:
		fmt.Println(110, "own")
		_ = v
	default:
		fmt.Println(110, "default")
	}
	{
		x := lib.F31[mv](mv{3})
		fmt.Println(111, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F31[mi](mi(4))
		fmt.Println(112, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F31[*mp](&mp{5})
		fmt.Println(113, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F31(lib.NewVal(6))
		fmt.Println(114, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F31[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(115, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F31(lib.J2(mv{8}))
		fmt.Println(116, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F31(lib.J5(mv{8}))
		fmt.Println(117, fmt.Sprintf("%T", x) != "")
	}
	{
		var x *lib.G7[mv] = lib.F32[mv](mv{3})
		fmt.Println(118, is[*lib.G7[mv]](x))
	}
	{
		x := lib.F32[mv](mv{3})
		y := x
		fmt.Println(118, y.Sum(), is[*lib.G7[mv]](y), is[lib.G7[mv]](y), is[*lib.G7[mv]](x))
	}
	{
		var f func(mv) *lib.G7[mv] = lib.F32[mv]
		fmt.Println(118, is[*lib.G7[mv]](f(mv{3})))
	}
	{
		var x *lib.G7[lib.Val] = lib.F32(lib.NewVal(6))
		fmt.Println(119, is[*lib.G7[lib.Val]](x))
	}
	{
		x := lib.F32(lib.NewVal(6))
		y := x
		fmt.Println(119, y.Sum(), is[*lib.G7[lib.Val]](y), is[lib.G7[lib.Val]](y), is[*lib.G7[lib.Val]](x))
	}
	{
		var x *lib.G7[lib.Ia] = lib.F32(lib.Ia(mv{8}))
		fmt.Println(120, is[*lib.G7[lib.Ia]](x))
	}
	{
		x := lib.F32(lib.Ia(mv{8}))
		y := x
		fmt.Println(120, y.Sum(), is[*lib.G7[lib.Ia]](y), is[lib.G7[lib.Ia]](y), is[*lib.G7[lib.Ia]](x))
	}
	switch v := any(lib.F32(lib.Ia(mv{8}))).(type) {
	case *lib.G7[lib.J2]:
		fmt.Println(120, "other")
	case *lib.G7[lib.Ia]:
		fmt.Println(120, "own")
		_ = v
	default:
		fmt.Println(120, "default")
	}
	{
		var x *lib.G7[lib.J2] = lib.F32(lib.J2(mv{8}))
		fmt.Println(121, is[*lib.G7[lib.J2]](x))
	}
	{
		x := lib.F32(lib.J2(mv{8}))
		y := x
		fmt.Println(121, y.Sum(), is[*lib.G7[lib.J2]](y), is[lib.G7[lib.J2]](y), is[*lib.G7[lib.J2]](x))
	}
	{
		var f func(lib.J2) *lib.G7[lib.J2] = lib.F32[lib.J2]
		fmt.Println(121, is[*lib.G7[lib.J2]](f(lib.J2(mv{8}))))
	}
	switch v := any(lib.F32(lib.J2(mv{8}))).(type) {
	case *lib.G7[lib.Val]:
		fmt.Println(121, "other")
	case *lib.G7[lib.J2]:
		fmt.Println(121, "own")
		_ = v
	default:
		fmt.Println(121, "default")
	}
	{
		var x func() *lib.G6[mv] = lib.F33[mv](mv{3})
		fmt.Println(122, is[func() *lib.G6[mv]](x))
	}
	{
		x := lib.F33[mv](mv{3})
		y := x()
		fmt.Println(122, y.Sum(), is[*lib.G6[mv]](y), is[lib.G6[mv]](y), is[func() *lib.G6[mv]](x))
	}
	{
		var f func(mv) func() *lib.G6[mv] = lib.F33[mv]
		fmt.Println(122, is[func() *lib.G6[mv]](f(mv{3})))
	}
	switch v := any(lib.F33[mv](mv{3})).(type) {
	case func() *lib.G6[mv]:
		fmt.Println(122, "own")
		_ = v
	default:
		fmt.Println(122, "default")
	}
	{
		var x func() *lib.G6[mi] = lib.F33(mi(4))
		fmt.Println(123, is[func() *lib.G6[mi]](x))
	}
	{
		x := lib.F33(mi(4))
		y := x()
		fmt.Println(123, y.Sum(), is[*lib.G6[mi]](y), is[lib.G6[mi]](y), is[func() *lib.G6[mi]](x))
	}
	{
		var x func() *lib.G6[*mp] = lib.F33(&mp{5})
		fmt.Println(124, is[func() *lib.G6[*mp]](x))
	}
	{
		x := lib.F33(&mp{5})
		y := x()
		fmt.Println(124, y.Sum(), is[*lib.G6[*mp]](y), is[lib.G6[*mp]](y), is[func() *lib.G6[*mp]](x))
	}
	switch v := any(lib.F33(&mp{5})).(type) {
	case func() *lib.G6[*lib.Ptr]:
		fmt.Println(124, "other")
	case func() *lib.G6[*mp]:
		fmt.Println(124, "own")
		_ = v
	default:
		fmt.Println(124, "default")
	}
	{
		var x func() *lib.G6[lib.Val] = lib.F33[lib.Val](lib.NewVal(6))
		fmt.Println(125, is[func() *lib.G6[lib.Val]](x))
	}
	{
		x := lib.F33[lib.Val](lib.NewVal(6))
		y := x()
		fmt.Println(125, y.Sum(), is[*lib.G6[lib.Val]](y), is[lib.G6[lib.Val]](y), is[func() *lib.G6[lib.Val]](x))
	}
	switch v := any(lib.F33[lib.Val](lib.NewVal(6))).(type) {
	case func() *lib.G6[lib.J2]:
		fmt.Println(125, "other")
	case func() *lib.G6[lib.Val]:
		fmt.Println(125, "own")
		_ = v
	default:
		fmt.Println(125, "default")
	}
}

func p280() {
	{
		var x func() *lib.G6[*lib.Ptr] = lib.F33(lib.NewPtr(7))
		fmt.Println(126, is[func() *lib.G6[*lib.Ptr]](x))
	}
	{
		x := lib.F33(lib.NewPtr(7))
		y := x()
		fmt.Println(126, y.Sum(), is[*lib.G6[*lib.Ptr]](y), is[lib.G6[*lib.Ptr]](y), is[func() *lib.G6[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) func() *lib.G6[*lib.Ptr] = lib.F33[*lib.Ptr]
		fmt.Println(126, is[func() *lib.G6[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var i any = lib.F34(mv{3})
		x, ok := i.(*lib.G6[mv])
		fmt.Println(127, ok, x.Sum())
	}
	{
		var i any = lib.F34[mi](mi(4))
		x, ok := i.(*lib.G6[mi])
		fmt.Println(128, ok, x.Sum())
	}
	{
		var i any = lib.F34(lib.NewVal(6))
		x, ok := i.(*lib.G6[lib.Val])
		fmt.Println(129, ok, x.Sum())
	}
	{
		var i any = lib.F34(lib.NewPtr(7))
		x, ok := i.(*lib.G6[*lib.Ptr])
		fmt.Println(130, ok, x.Sum())
	}
	{
		var x []lib.G7[mv] = lib.F35[mv](mv{3})
		fmt.Println(131, is[[]lib.G7[mv]](x))
	}
	{
		x := lib.F35[mv](mv{3})
		y := x[0]
		fmt.Println(131, y.Sum(), is[*lib.G7[mv]](y), is[lib.G7[mv]](y), is[[]lib.G7[mv]](x))
	}
	{
		var x []lib.G7[mi] = lib.F35(mi(4))
		fmt.Println(132, is[[]lib.G7[mi]](x))
	}
	{
		x := lib.F35(mi(4))
		y := x[0]
		fmt.Println(132, y.Sum(), is[*lib.G7[mi]](y), is[lib.G7[mi]](y), is[[]lib.G7[mi]](x))
	}
	{
		var x []lib.G7[*mp] = lib.F35(&mp{5})
		fmt.Println(133, is[[]lib.G7[*mp]](x))
	}
	{
		x := lib.F35(&mp{5})
		y := x[0]
		fmt.Println(133, y.Sum(), is[*lib.G7[*mp]](y), is[lib.G7[*mp]](y), is[[]lib.G7[*mp]](x))
	}
	{
		var f func(*mp) []lib.G7[*mp] = lib.F35[*mp]
		fmt.Println(133, is[[]lib.G7[*mp]](f(&mp{5})))
	}
	switch v := any(lib.F35(&mp{5})).(type) {
	case []lib.G7[lib.Ia]:
		fmt.Println(133, "other")
	case []lib.G7[*mp]:
		fmt.Println(133, "own")
		_ = v
	default:
		fmt.Println(133, "default")
	}
	{
		var x []lib.G7[lib.Val] = lib.F35[lib.Val](lib.NewVal(6))
		fmt.Println(134, is[[]lib.G7[lib.Val]](x))
	}
	{
		x := lib.F35[lib.Val](lib.NewVal(6))
		y := x[0]
		fmt.Println(134, y.Sum(), is[*lib.G7[lib.Val]](y), is[lib.G7[lib.Val]](y), is[[]lib.G7[lib.Val]](x))
	}
	{
		var f func(lib.Val) []lib.G7[lib.Val] = lib.F35[lib.Val]
		fmt.Println(134, is[[]lib.G7[lib.Val]](f(lib.NewVal(6))))
	}
	switch v := any(lib.F35[lib.Val](lib.NewVal(6))).(type) {
	case []lib.G7[lib.Val]:
		fmt.Println(134, "own")
		_ = v
	default:
		fmt.Println(134, "default")
	}
	{
		var x []lib.G7[*lib.Ptr] = lib.F35[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(135, is[[]lib.G7[*lib.Ptr]](x))
	}
	{
		x := lib.F35[*lib.Ptr](lib.NewPtr(7))
		y := x[0]
		fmt.Println(135, y.Sum(), is[*lib.G7[*lib.Ptr]](y), is[lib.G7[*lib.Ptr]](y), is[[]lib.G7[*lib.Ptr]](x))
	}
	switch v := any(lib.F35[*lib.Ptr](lib.NewPtr(7))).(type) {
	case []lib.G7[lib.Ia]:
		fmt.Println(135, "other")
	case []lib.G7[*lib.Ptr]:
		fmt.Println(135, "own")
		_ = v
	default:
		fmt.Println(135, "default")
	}
	{
		var x []lib.G7[lib.J3] = lib.F35(lib.J3(mv{8}))
		fmt.Println(136, is[[]lib.G7[lib.J3]](x))
	}
	{
		x := lib.F35(lib.J3(mv{8}))
		y := x[0]
		fmt.Println(136, y.Sum(), is[*lib.G7[lib.J3]](y), is[lib.G7[lib.J3]](y), is[[]lib.G7[lib.J3]](x))
	}
	{
		x := lib.F36[mv](mv{3})
		fmt.Println(137, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F36[mi](mi(4))
		fmt.Println(138, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F36(&mp{5})
		fmt.Println(139, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F36(lib.NewVal(6))
		fmt.Println(140, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F37(mi(4))
		fmt.Println(141, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F37(&mp{5})
		fmt.Println(142, fmt.Sprintf("%T", x) != "")
	}
	{
		var x *lib.G11[mi] = lib.F38(mi(4))
		fmt.Println(143, is[*lib.G11[mi]](x))
	}
	{
		x := lib.F38(mi(4))
		y := x
		fmt.Println(143, y.Sum(), is[*lib.G11[mi]](y), is[lib.G11[mi]](y), is[*lib.G11[mi]](x))
	}
	{
		var f func(mi) *lib.G11[mi] = lib.F38[mi]
		fmt.Println(143, is[*lib.G11[mi]](f(mi(4))))
	}
	switch v := any(lib.F38(mi(4))).(type) {
	case *lib.G11[mi]:
		fmt.Println(143, "own")
		_ = v
	default:
		fmt.Println(143, "default")
	}
	{
		var x *lib.G11[*mp] = lib.F38[*mp](&mp{5})
		fmt.Println(144, is[*lib.G11[*mp]](x))
	}
	{
		x := lib.F38[*mp](&mp{5})
		y := x
		fmt.Println(144, y.Sum(), is[*lib.G11[*mp]](y), is[lib.G11[*mp]](y), is[*lib.G11[*mp]](x))
	}
	{
		var x *lib.G11[*lib.Ptr] = lib.F38(lib.NewPtr(7))
		fmt.Println(145, is[*lib.G11[*lib.Ptr]](x))
	}
	{
		x := lib.F38(lib.NewPtr(7))
		y := x
		fmt.Println(145, y.Sum(), is[*lib.G11[*lib.Ptr]](y), is[lib.G11[*lib.Ptr]](y), is[*lib.G11[*lib.Ptr]](x))
	}
	switch v := any(lib.F38(lib.NewPtr(7))).(type) {
	case *lib.G11[*lib.Ptr]:
		fmt.Println(145, "own")
		_ = v
	default:
		fmt.Println(145, "default")
	}
	{
		var x func() *lib.G7[mi] = lib.F39(mi(4))
		fmt.Println(146, is[func() *lib.G7[mi]](x))
	}
}

func p320() {
	{
		x := lib.F39(mi(4))
		y := x()
		fmt.Println(146, y.Sum(), is[*lib.G7[mi]](y), is[lib.G7[mi]](y), is[func() *lib.G7[mi]](x))
	}
	{
		var x func() *lib.G7[*mp] = lib.F39[*mp](&mp{5})
		fmt.Println(147, is[func() *lib.G7[*mp]](x))
	}
	{
		x := lib.F39[*mp](&mp{5})
		y := x()
		fmt.Println(147, y.Sum(), is[*lib.G7[*mp]](y), is[lib.G7[*mp]](y), is[func() *lib.G7[*mp]](x))
	}
	{
		var f func(*mp) func() *lib.G7[*mp] = lib.F39[*mp]
		fmt.Println(147, is[func() *lib.G7[*mp]](f(&mp{5})))
	}
	{
		var x func() *lib.G7[lib.J2] = lib.F39(lib.J2(mv{8}))
		fmt.Println(148, is[func() *lib.G7[lib.J2]](x))
	}
	{
		x := lib.F39(lib.J2(mv{8}))
		y := x()
		fmt.Println(148, y.Sum(), is[*lib.G7[lib.J2]](y), is[lib.G7[lib.J2]](y), is[func() *lib.G7[lib.J2]](x))
	}
	{
		var f func(lib.J2) func() *lib.G7[lib.J2] = lib.F39[lib.J2]
		fmt.Println(148, is[func() *lib.G7[lib.J2]](f(lib.J2(mv{8}))))
	}
	{
		var x func() *lib.G7[lib.J5] = lib.F39(lib.J5(mv{8}))
		fmt.Println(149, is[func() *lib.G7[lib.J5]](x))
	}
	{
		x := lib.F39(lib.J5(mv{8}))
		y := x()
		fmt.Println(149, y.Sum(), is[*lib.G7[lib.J5]](y), is[lib.G7[lib.J5]](y), is[func() *lib.G7[lib.J5]](x))
	}
	{
		var f func(lib.J5) func() *lib.G7[lib.J5] = lib.F39[lib.J5]
		fmt.Println(149, is[func() *lib.G7[lib.J5]](f(lib.J5(mv{8}))))
	}
	switch v := any(lib.F39(lib.J5(mv{8}))).(type) {
	case func() *lib.G7[lib.Ia]:
		fmt.Println(149, "other")
	case func() *lib.G7[lib.J5]:
		fmt.Println(149, "own")
		_ = v
	default:
		fmt.Println(149, "default")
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
}

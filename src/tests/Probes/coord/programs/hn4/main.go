package main

import (
	"fmt"

	"example.com/hn4/lib"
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
		var x []lib.G11[mv] = lib.F0[mv](mv{3})
		fmt.Println(1, is[[]lib.G11[mv]](x))
	}
	{
		x := lib.F0[mv](mv{3})
		y := x[0]
		fmt.Println(1, y.Sum(), is[*lib.G11[mv]](y), is[lib.G11[mv]](y), is[[]lib.G11[mv]](x))
	}
	{
		var f func(mv) []lib.G11[mv] = lib.F0[mv]
		fmt.Println(1, is[[]lib.G11[mv]](f(mv{3})))
	}
	{
		var x []lib.G11[mi] = lib.F0[mi](mi(4))
		fmt.Println(2, is[[]lib.G11[mi]](x))
	}
	{
		x := lib.F0[mi](mi(4))
		y := x[0]
		fmt.Println(2, y.Sum(), is[*lib.G11[mi]](y), is[lib.G11[mi]](y), is[[]lib.G11[mi]](x))
	}
	{
		var x []lib.G11[*mp] = lib.F0[*mp](&mp{5})
		fmt.Println(3, is[[]lib.G11[*mp]](x))
	}
	{
		x := lib.F0[*mp](&mp{5})
		y := x[0]
		fmt.Println(3, y.Sum(), is[*lib.G11[*mp]](y), is[lib.G11[*mp]](y), is[[]lib.G11[*mp]](x))
	}
	{
		var f func(*mp) []lib.G11[*mp] = lib.F0[*mp]
		fmt.Println(3, is[[]lib.G11[*mp]](f(&mp{5})))
	}
	{
		x := lib.F1[*mp](&mp{5})
		fmt.Println(4, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F1(lib.NewVal(6))
		fmt.Println(5, fmt.Sprintf("%T", x) != "")
	}
	{
		var x func() *lib.G0[mi] = lib.F2(mi(4))
		fmt.Println(6, is[func() *lib.G0[mi]](x))
	}
	{
		x := lib.F2(mi(4))
		y := x()
		fmt.Println(6, y.Sum(), is[*lib.G0[mi]](y), is[lib.G0[mi]](y), is[func() *lib.G0[mi]](x))
	}
	switch v := any(lib.F2(mi(4))).(type) {
	case func() *lib.G0[lib.J1]:
		fmt.Println(6, "other")
	case func() *lib.G0[mi]:
		fmt.Println(6, "own")
		_ = v
	default:
		fmt.Println(6, "default")
	}
	{
		var x func() *lib.G0[lib.Val] = lib.F2(lib.NewVal(6))
		fmt.Println(7, is[func() *lib.G0[lib.Val]](x))
	}
	{
		x := lib.F2(lib.NewVal(6))
		y := x()
		fmt.Println(7, y.Sum(), is[*lib.G0[lib.Val]](y), is[lib.G0[lib.Val]](y), is[func() *lib.G0[lib.Val]](x))
	}
	{
		var x func() *lib.G0[*lib.Ptr] = lib.F2[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(8, is[func() *lib.G0[*lib.Ptr]](x))
	}
	{
		x := lib.F2[*lib.Ptr](lib.NewPtr(7))
		y := x()
		fmt.Println(8, y.Sum(), is[*lib.G0[*lib.Ptr]](y), is[lib.G0[*lib.Ptr]](y), is[func() *lib.G0[*lib.Ptr]](x))
	}
	{
		var x func() *lib.G0[lib.J0] = lib.F2(lib.J0(mv{8}))
		fmt.Println(9, is[func() *lib.G0[lib.J0]](x))
	}
	{
		x := lib.F2(lib.J0(mv{8}))
		y := x()
		fmt.Println(9, y.Sum(), is[*lib.G0[lib.J0]](y), is[lib.G0[lib.J0]](y), is[func() *lib.G0[lib.J0]](x))
	}
	{
		var x func() *lib.G0[lib.J1] = lib.F2(lib.J1(mv{8}))
		fmt.Println(10, is[func() *lib.G0[lib.J1]](x))
	}
	{
		x := lib.F2(lib.J1(mv{8}))
		y := x()
		fmt.Println(10, y.Sum(), is[*lib.G0[lib.J1]](y), is[lib.G0[lib.J1]](y), is[func() *lib.G0[lib.J1]](x))
	}
	{
		var f func(lib.J1) func() *lib.G0[lib.J1] = lib.F2[lib.J1]
		fmt.Println(10, is[func() *lib.G0[lib.J1]](f(lib.J1(mv{8}))))
	}
	{
		x := lib.F3(mv{3})
		fmt.Println(11, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F3(&mp{5})
		fmt.Println(12, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F3[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(13, fmt.Sprintf("%T", x) != "")
	}
	{
		var x *lib.G10[*mp] = lib.F4(&mp{5})
		fmt.Println(14, is[*lib.G10[*mp]](x))
	}
	{
		x := lib.F4(&mp{5})
		y := x
		fmt.Println(14, y.Sum(), is[*lib.G10[*mp]](y), is[lib.G10[*mp]](y), is[*lib.G10[*mp]](x))
	}
	switch v := any(lib.F4(&mp{5})).(type) {
	case *lib.G10[lib.Ic]:
		fmt.Println(14, "other")
	case *lib.G10[*mp]:
		fmt.Println(14, "own")
		_ = v
	default:
		fmt.Println(14, "default")
	}
	{
		var x *lib.G10[*lib.Ptr] = lib.F4(lib.NewPtr(7))
		fmt.Println(15, is[*lib.G10[*lib.Ptr]](x))
	}
	{
		x := lib.F4(lib.NewPtr(7))
		y := x
		fmt.Println(15, y.Sum(), is[*lib.G10[*lib.Ptr]](y), is[lib.G10[*lib.Ptr]](y), is[*lib.G10[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) *lib.G10[*lib.Ptr] = lib.F4[*lib.Ptr]
		fmt.Println(15, is[*lib.G10[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	switch v := any(lib.F4(lib.NewPtr(7))).(type) {
	case *lib.G10[mv]:
		fmt.Println(15, "other")
	case *lib.G10[*lib.Ptr]:
		fmt.Println(15, "own")
		_ = v
	default:
		fmt.Println(15, "default")
	}
	{
		var x *lib.G10[lib.J5] = lib.F4[lib.J5](lib.J5(mv{8}))
		fmt.Println(16, is[*lib.G10[lib.J5]](x))
	}
	{
		x := lib.F4[lib.J5](lib.J5(mv{8}))
		y := x
		fmt.Println(16, y.Sum(), is[*lib.G10[lib.J5]](y), is[lib.G10[lib.J5]](y), is[*lib.G10[lib.J5]](x))
	}
	{
		var x lib.G3[mv] = lib.F6(mv{3})
		fmt.Println(17, is[lib.G3[mv]](x))
	}
	{
		x := lib.F6(mv{3})
		y := x
		fmt.Println(17, y.Sum(), is[*lib.G3[mv]](y), is[lib.G3[mv]](y), is[lib.G3[mv]](x))
	}
	{
		var x lib.G3[mi] = lib.F6(mi(4))
		fmt.Println(18, is[lib.G3[mi]](x))
	}
	{
		x := lib.F6(mi(4))
		y := x
		fmt.Println(18, y.Sum(), is[*lib.G3[mi]](y), is[lib.G3[mi]](y), is[lib.G3[mi]](x))
	}
	{
		var x lib.G3[lib.Val] = lib.F6[lib.Val](lib.NewVal(6))
		fmt.Println(19, is[lib.G3[lib.Val]](x))
	}
	{
		x := lib.F6[lib.Val](lib.NewVal(6))
		y := x
		fmt.Println(19, y.Sum(), is[*lib.G3[lib.Val]](y), is[lib.G3[lib.Val]](y), is[lib.G3[lib.Val]](x))
	}
}

func p40() {
	switch v := any(lib.F6[lib.Val](lib.NewVal(6))).(type) {
	case lib.G3[lib.Val]:
		fmt.Println(19, "own")
		_ = v
	default:
		fmt.Println(19, "default")
	}
	{
		var x lib.G3[lib.Ic] = lib.F6[lib.Ic](lib.Ic(mv{8}))
		fmt.Println(20, is[lib.G3[lib.Ic]](x))
	}
	{
		x := lib.F6[lib.Ic](lib.Ic(mv{8}))
		y := x
		fmt.Println(20, y.Sum(), is[*lib.G3[lib.Ic]](y), is[lib.G3[lib.Ic]](y), is[lib.G3[lib.Ic]](x))
	}
	{
		var f func(lib.Ic) lib.G3[lib.Ic] = lib.F6[lib.Ic]
		fmt.Println(20, is[lib.G3[lib.Ic]](f(lib.Ic(mv{8}))))
	}
	{
		var x lib.G3[lib.J5] = lib.F6(lib.J5(mv{8}))
		fmt.Println(21, is[lib.G3[lib.J5]](x))
	}
	{
		x := lib.F6(lib.J5(mv{8}))
		y := x
		fmt.Println(21, y.Sum(), is[*lib.G3[lib.J5]](y), is[lib.G3[lib.J5]](y), is[lib.G3[lib.J5]](x))
	}
	{
		var i any = lib.F7[mv](mv{3})
		x, ok := i.(*lib.G11[mv])
		fmt.Println(22, ok, x.Sum())
	}
	{
		var i any = lib.F7[mi](mi(4))
		x, ok := i.(*lib.G11[mi])
		fmt.Println(23, ok, x.Sum())
	}
	{
		var i any = lib.F7(&mp{5})
		x, ok := i.(*lib.G11[*mp])
		fmt.Println(24, ok, x.Sum())
	}
	{
		var i any = lib.F7(lib.NewVal(6))
		x, ok := i.(*lib.G11[lib.Val])
		fmt.Println(25, ok, x.Sum())
	}
	{
		var i any = lib.F8(mv{3})
		x, ok := i.(*lib.G7[mv])
		fmt.Println(26, ok, x.Sum())
	}
	{
		var i any = lib.F8(mi(4))
		x, ok := i.(*lib.G7[mi])
		fmt.Println(27, ok, x.Sum())
	}
	{
		var i any = lib.F8[lib.J0](lib.J0(mv{8}))
		x, ok := i.(*lib.G7[lib.J0])
		fmt.Println(28, ok, x.Sum())
	}
	{
		var i any = lib.F8(lib.J1(mv{8}))
		x, ok := i.(*lib.G7[lib.J1])
		fmt.Println(29, ok, x.Sum())
	}
	{
		var x map[string]*lib.G9[mv] = lib.F10[mv](mv{3})
		fmt.Println(30, is[map[string]*lib.G9[mv]](x))
	}
	{
		x := lib.F10[mv](mv{3})
		y := x["k"]
		fmt.Println(30, y.Sum(), is[*lib.G9[mv]](y), is[lib.G9[mv]](y), is[map[string]*lib.G9[mv]](x))
	}
	switch v := any(lib.F10[mv](mv{3})).(type) {
	case map[string]*lib.G9[lib.J0]:
		fmt.Println(30, "other")
	case map[string]*lib.G9[mv]:
		fmt.Println(30, "own")
		_ = v
	default:
		fmt.Println(30, "default")
	}
	{
		var x map[string]*lib.G9[mi] = lib.F10[mi](mi(4))
		fmt.Println(31, is[map[string]*lib.G9[mi]](x))
	}
	{
		x := lib.F10[mi](mi(4))
		y := x["k"]
		fmt.Println(31, y.Sum(), is[*lib.G9[mi]](y), is[lib.G9[mi]](y), is[map[string]*lib.G9[mi]](x))
	}
	{
		var f func(mi) map[string]*lib.G9[mi] = lib.F10[mi]
		fmt.Println(31, is[map[string]*lib.G9[mi]](f(mi(4))))
	}
	{
		var x map[string]*lib.G9[lib.Val] = lib.F10(lib.NewVal(6))
		fmt.Println(32, is[map[string]*lib.G9[lib.Val]](x))
	}
	{
		x := lib.F10(lib.NewVal(6))
		y := x["k"]
		fmt.Println(32, y.Sum(), is[*lib.G9[lib.Val]](y), is[lib.G9[lib.Val]](y), is[map[string]*lib.G9[lib.Val]](x))
	}
	{
		var f func(lib.Val) map[string]*lib.G9[lib.Val] = lib.F10[lib.Val]
		fmt.Println(32, is[map[string]*lib.G9[lib.Val]](f(lib.NewVal(6))))
	}
	{
		var x map[string]*lib.G9[*lib.Ptr] = lib.F10[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(33, is[map[string]*lib.G9[*lib.Ptr]](x))
	}
	{
		x := lib.F10[*lib.Ptr](lib.NewPtr(7))
		y := x["k"]
		fmt.Println(33, y.Sum(), is[*lib.G9[*lib.Ptr]](y), is[lib.G9[*lib.Ptr]](y), is[map[string]*lib.G9[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) map[string]*lib.G9[*lib.Ptr] = lib.F10[*lib.Ptr]
		fmt.Println(33, is[map[string]*lib.G9[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	switch v := any(lib.F10[*lib.Ptr](lib.NewPtr(7))).(type) {
	case map[string]*lib.G9[lib.Val]:
		fmt.Println(33, "other")
	case map[string]*lib.G9[*lib.Ptr]:
		fmt.Println(33, "own")
		_ = v
	default:
		fmt.Println(33, "default")
	}
	{
		x := lib.F11[mv](mv{3})
		fmt.Println(34, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F11(mi(4))
		fmt.Println(35, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F11[*mp](&mp{5})
		fmt.Println(36, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F11(lib.NewVal(6))
		fmt.Println(37, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F11[lib.J5](lib.J5(mv{8}))
		fmt.Println(38, fmt.Sprintf("%T", x) != "")
	}
	{
		var i any = lib.F12(mi(4))
		x, ok := i.(*lib.G11[mi])
		fmt.Println(39, ok, x.Sum())
	}
	{
		var i any = lib.F12[*mp](&mp{5})
		x, ok := i.(*lib.G11[*mp])
		fmt.Println(40, ok, x.Sum())
	}
	{
		var i any = lib.F12(lib.NewPtr(7))
		x, ok := i.(*lib.G11[*lib.Ptr])
		fmt.Println(41, ok, x.Sum())
	}
	{
		var x map[string]*lib.G0[mv] = lib.F13(mv{3})
		fmt.Println(42, is[map[string]*lib.G0[mv]](x))
	}
	{
		x := lib.F13(mv{3})
		y := x["k"]
		fmt.Println(42, y.Sum(), is[*lib.G0[mv]](y), is[lib.G0[mv]](y), is[map[string]*lib.G0[mv]](x))
	}
	{
		var f func(mv) map[string]*lib.G0[mv] = lib.F13[mv]
		fmt.Println(42, is[map[string]*lib.G0[mv]](f(mv{3})))
	}
	switch v := any(lib.F13(mv{3})).(type) {
	case map[string]*lib.G0[mv]:
		fmt.Println(42, "own")
		_ = v
	default:
		fmt.Println(42, "default")
	}
	{
		var x map[string]*lib.G0[mi] = lib.F13(mi(4))
		fmt.Println(43, is[map[string]*lib.G0[mi]](x))
	}
}

func p80() {
	{
		x := lib.F13(mi(4))
		y := x["k"]
		fmt.Println(43, y.Sum(), is[*lib.G0[mi]](y), is[lib.G0[mi]](y), is[map[string]*lib.G0[mi]](x))
	}
	{
		var x map[string]*lib.G0[*mp] = lib.F13[*mp](&mp{5})
		fmt.Println(44, is[map[string]*lib.G0[*mp]](x))
	}
	{
		x := lib.F13[*mp](&mp{5})
		y := x["k"]
		fmt.Println(44, y.Sum(), is[*lib.G0[*mp]](y), is[lib.G0[*mp]](y), is[map[string]*lib.G0[*mp]](x))
	}
	switch v := any(lib.F13[*mp](&mp{5})).(type) {
	case map[string]*lib.G0[lib.J0]:
		fmt.Println(44, "other")
	case map[string]*lib.G0[*mp]:
		fmt.Println(44, "own")
		_ = v
	default:
		fmt.Println(44, "default")
	}
	{
		var x map[string]*lib.G0[lib.Val] = lib.F13(lib.NewVal(6))
		fmt.Println(45, is[map[string]*lib.G0[lib.Val]](x))
	}
	{
		x := lib.F13(lib.NewVal(6))
		y := x["k"]
		fmt.Println(45, y.Sum(), is[*lib.G0[lib.Val]](y), is[lib.G0[lib.Val]](y), is[map[string]*lib.G0[lib.Val]](x))
	}
	{
		var f func(lib.Val) map[string]*lib.G0[lib.Val] = lib.F13[lib.Val]
		fmt.Println(45, is[map[string]*lib.G0[lib.Val]](f(lib.NewVal(6))))
	}
	switch v := any(lib.F13(lib.NewVal(6))).(type) {
	case map[string]*lib.G0[mi]:
		fmt.Println(45, "other")
	case map[string]*lib.G0[lib.Val]:
		fmt.Println(45, "own")
		_ = v
	default:
		fmt.Println(45, "default")
	}
	{
		var x map[string]*lib.G0[*lib.Ptr] = lib.F13(lib.NewPtr(7))
		fmt.Println(46, is[map[string]*lib.G0[*lib.Ptr]](x))
	}
	{
		x := lib.F13(lib.NewPtr(7))
		y := x["k"]
		fmt.Println(46, y.Sum(), is[*lib.G0[*lib.Ptr]](y), is[lib.G0[*lib.Ptr]](y), is[map[string]*lib.G0[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) map[string]*lib.G0[*lib.Ptr] = lib.F13[*lib.Ptr]
		fmt.Println(46, is[map[string]*lib.G0[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var x *lib.G11[mv] = lib.F14(mv{3})
		fmt.Println(47, is[*lib.G11[mv]](x))
	}
	{
		x := lib.F14(mv{3})
		y := x
		fmt.Println(47, y.Sum(), is[*lib.G11[mv]](y), is[lib.G11[mv]](y), is[*lib.G11[mv]](x))
	}
	{
		var x *lib.G11[*mp] = lib.F14[*mp](&mp{5})
		fmt.Println(48, is[*lib.G11[*mp]](x))
	}
	{
		x := lib.F14[*mp](&mp{5})
		y := x
		fmt.Println(48, y.Sum(), is[*lib.G11[*mp]](y), is[lib.G11[*mp]](y), is[*lib.G11[*mp]](x))
	}
	{
		var x *lib.G11[lib.Val] = lib.F14[lib.Val](lib.NewVal(6))
		fmt.Println(49, is[*lib.G11[lib.Val]](x))
	}
	{
		x := lib.F14[lib.Val](lib.NewVal(6))
		y := x
		fmt.Println(49, y.Sum(), is[*lib.G11[lib.Val]](y), is[lib.G11[lib.Val]](y), is[*lib.G11[lib.Val]](x))
	}
	{
		var x *lib.G3[mv] = lib.F15[mv](mv{3})
		fmt.Println(50, is[*lib.G3[mv]](x))
	}
	{
		x := lib.F15[mv](mv{3})
		y := x
		fmt.Println(50, y.Sum(), is[*lib.G3[mv]](y), is[lib.G3[mv]](y), is[*lib.G3[mv]](x))
	}
	{
		var x *lib.G3[mi] = lib.F15[mi](mi(4))
		fmt.Println(51, is[*lib.G3[mi]](x))
	}
	{
		x := lib.F15[mi](mi(4))
		y := x
		fmt.Println(51, y.Sum(), is[*lib.G3[mi]](y), is[lib.G3[mi]](y), is[*lib.G3[mi]](x))
	}
	{
		var f func(mi) *lib.G3[mi] = lib.F15[mi]
		fmt.Println(51, is[*lib.G3[mi]](f(mi(4))))
	}
	{
		var x *lib.G3[lib.Ic] = lib.F15[lib.Ic](lib.Ic(mv{8}))
		fmt.Println(52, is[*lib.G3[lib.Ic]](x))
	}
	{
		x := lib.F15[lib.Ic](lib.Ic(mv{8}))
		y := x
		fmt.Println(52, y.Sum(), is[*lib.G3[lib.Ic]](y), is[lib.G3[lib.Ic]](y), is[*lib.G3[lib.Ic]](x))
	}
	switch v := any(lib.F15[lib.Ic](lib.Ic(mv{8}))).(type) {
	case *lib.G3[mi]:
		fmt.Println(52, "other")
	case *lib.G3[lib.Ic]:
		fmt.Println(52, "own")
		_ = v
	default:
		fmt.Println(52, "default")
	}
	{
		var x func() *lib.G6[*mp] = lib.F16(&mp{5})
		fmt.Println(53, is[func() *lib.G6[*mp]](x))
	}
	{
		x := lib.F16(&mp{5})
		y := x()
		fmt.Println(53, y.Sum(), is[*lib.G6[*mp]](y), is[lib.G6[*mp]](y), is[func() *lib.G6[*mp]](x))
	}
	switch v := any(lib.F16(&mp{5})).(type) {
	case func() *lib.G6[lib.Val]:
		fmt.Println(53, "other")
	case func() *lib.G6[*mp]:
		fmt.Println(53, "own")
		_ = v
	default:
		fmt.Println(53, "default")
	}
	{
		var x func() *lib.G6[lib.Val] = lib.F16[lib.Val](lib.NewVal(6))
		fmt.Println(54, is[func() *lib.G6[lib.Val]](x))
	}
	{
		x := lib.F16[lib.Val](lib.NewVal(6))
		y := x()
		fmt.Println(54, y.Sum(), is[*lib.G6[lib.Val]](y), is[lib.G6[lib.Val]](y), is[func() *lib.G6[lib.Val]](x))
	}
	{
		var f func(lib.Val) func() *lib.G6[lib.Val] = lib.F16[lib.Val]
		fmt.Println(54, is[func() *lib.G6[lib.Val]](f(lib.NewVal(6))))
	}
	switch v := any(lib.F16[lib.Val](lib.NewVal(6))).(type) {
	case func() *lib.G6[lib.J0]:
		fmt.Println(54, "other")
	case func() *lib.G6[lib.Val]:
		fmt.Println(54, "own")
		_ = v
	default:
		fmt.Println(54, "default")
	}
	{
		var x chan *lib.G11[mv] = lib.F17[mv](mv{3})
		fmt.Println(55, is[chan *lib.G11[mv]](x))
	}
	{
		x := lib.F17[mv](mv{3})
		y := (<-x)
		fmt.Println(55, y.Sum(), is[*lib.G11[mv]](y), is[lib.G11[mv]](y), is[chan *lib.G11[mv]](x))
	}
	switch v := any(lib.F17[mv](mv{3})).(type) {
	case chan *lib.G11[mv]:
		fmt.Println(55, "own")
		_ = v
	default:
		fmt.Println(55, "default")
	}
	{
		var x chan *lib.G11[mi] = lib.F17[mi](mi(4))
		fmt.Println(56, is[chan *lib.G11[mi]](x))
	}
	{
		x := lib.F17[mi](mi(4))
		y := (<-x)
		fmt.Println(56, y.Sum(), is[*lib.G11[mi]](y), is[lib.G11[mi]](y), is[chan *lib.G11[mi]](x))
	}
	{
		var f func(mi) chan *lib.G11[mi] = lib.F17[mi]
		fmt.Println(56, is[chan *lib.G11[mi]](f(mi(4))))
	}
	switch v := any(lib.F17[mi](mi(4))).(type) {
	case chan *lib.G11[mv]:
		fmt.Println(56, "other")
	case chan *lib.G11[mi]:
		fmt.Println(56, "own")
		_ = v
	default:
		fmt.Println(56, "default")
	}
	{
		var x lib.G11[mv] = lib.F19[mv](mv{3})
		fmt.Println(57, is[lib.G11[mv]](x))
	}
}

func p120() {
	{
		x := lib.F19[mv](mv{3})
		y := x
		fmt.Println(57, y.Sum(), is[*lib.G11[mv]](y), is[lib.G11[mv]](y), is[lib.G11[mv]](x))
	}
	{
		var x lib.G11[lib.Val] = lib.F19(lib.NewVal(6))
		fmt.Println(58, is[lib.G11[lib.Val]](x))
	}
	{
		x := lib.F19(lib.NewVal(6))
		y := x
		fmt.Println(58, y.Sum(), is[*lib.G11[lib.Val]](y), is[lib.G11[lib.Val]](y), is[lib.G11[lib.Val]](x))
	}
	{
		var f func(lib.Val) lib.G11[lib.Val] = lib.F19[lib.Val]
		fmt.Println(58, is[lib.G11[lib.Val]](f(lib.NewVal(6))))
	}
	switch v := any(lib.F19(lib.NewVal(6))).(type) {
	case lib.G11[mi]:
		fmt.Println(58, "other")
	case lib.G11[lib.Val]:
		fmt.Println(58, "own")
		_ = v
	default:
		fmt.Println(58, "default")
	}
	{
		var x []lib.G1[mi] = lib.F20(mi(4))
		fmt.Println(59, is[[]lib.G1[mi]](x))
	}
	{
		x := lib.F20(mi(4))
		y := x[0]
		fmt.Println(59, y.Sum(), is[*lib.G1[mi]](y), is[lib.G1[mi]](y), is[[]lib.G1[mi]](x))
	}
	{
		var x []lib.G1[*mp] = lib.F20(&mp{5})
		fmt.Println(60, is[[]lib.G1[*mp]](x))
	}
	{
		x := lib.F20(&mp{5})
		y := x[0]
		fmt.Println(60, y.Sum(), is[*lib.G1[*mp]](y), is[lib.G1[*mp]](y), is[[]lib.G1[*mp]](x))
	}
	{
		var f func(*mp) []lib.G1[*mp] = lib.F20[*mp]
		fmt.Println(60, is[[]lib.G1[*mp]](f(&mp{5})))
	}
	{
		var i any = lib.F23(mi(4))
		x, ok := i.(*lib.G11[mi])
		fmt.Println(61, ok, x.Sum())
	}
	{
		var i any = lib.F23(&mp{5})
		x, ok := i.(*lib.G11[*mp])
		fmt.Println(62, ok, x.Sum())
	}
	{
		var x *lib.G11[mv] = lib.F24(mv{3})
		fmt.Println(63, is[*lib.G11[mv]](x))
	}
	{
		x := lib.F24(mv{3})
		y := x
		fmt.Println(63, y.Sum(), is[*lib.G11[mv]](y), is[lib.G11[mv]](y), is[*lib.G11[mv]](x))
	}
	{
		var f func(mv) *lib.G11[mv] = lib.F24[mv]
		fmt.Println(63, is[*lib.G11[mv]](f(mv{3})))
	}
	{
		var x *lib.G11[mi] = lib.F24(mi(4))
		fmt.Println(64, is[*lib.G11[mi]](x))
	}
	{
		x := lib.F24(mi(4))
		y := x
		fmt.Println(64, y.Sum(), is[*lib.G11[mi]](y), is[lib.G11[mi]](y), is[*lib.G11[mi]](x))
	}
	switch v := any(lib.F24(mi(4))).(type) {
	case *lib.G11[mi]:
		fmt.Println(64, "own")
		_ = v
	default:
		fmt.Println(64, "default")
	}
	{
		var x *lib.G11[*mp] = lib.F24(&mp{5})
		fmt.Println(65, is[*lib.G11[*mp]](x))
	}
	{
		x := lib.F24(&mp{5})
		y := x
		fmt.Println(65, y.Sum(), is[*lib.G11[*mp]](y), is[lib.G11[*mp]](y), is[*lib.G11[*mp]](x))
	}
	{
		var x *lib.G11[lib.Val] = lib.F24[lib.Val](lib.NewVal(6))
		fmt.Println(66, is[*lib.G11[lib.Val]](x))
	}
	{
		x := lib.F24[lib.Val](lib.NewVal(6))
		y := x
		fmt.Println(66, y.Sum(), is[*lib.G11[lib.Val]](y), is[lib.G11[lib.Val]](y), is[*lib.G11[lib.Val]](x))
	}
	switch v := any(lib.F24[lib.Val](lib.NewVal(6))).(type) {
	case *lib.G11[lib.Val]:
		fmt.Println(66, "own")
		_ = v
	default:
		fmt.Println(66, "default")
	}
	{
		var x *lib.G11[*lib.Ptr] = lib.F24(lib.NewPtr(7))
		fmt.Println(67, is[*lib.G11[*lib.Ptr]](x))
	}
	{
		x := lib.F24(lib.NewPtr(7))
		y := x
		fmt.Println(67, y.Sum(), is[*lib.G11[*lib.Ptr]](y), is[lib.G11[*lib.Ptr]](y), is[*lib.G11[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) *lib.G11[*lib.Ptr] = lib.F24[*lib.Ptr]
		fmt.Println(67, is[*lib.G11[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var x chan *lib.G5[mv] = lib.F25(mv{3})
		fmt.Println(68, is[chan *lib.G5[mv]](x))
	}
	{
		x := lib.F25(mv{3})
		y := (<-x)
		fmt.Println(68, y.Sum(), is[*lib.G5[mv]](y), is[lib.G5[mv]](y), is[chan *lib.G5[mv]](x))
	}
	switch v := any(lib.F25(mv{3})).(type) {
	case chan *lib.G5[mv]:
		fmt.Println(68, "own")
		_ = v
	default:
		fmt.Println(68, "default")
	}
	{
		var x chan *lib.G5[mi] = lib.F25(mi(4))
		fmt.Println(69, is[chan *lib.G5[mi]](x))
	}
	{
		x := lib.F25(mi(4))
		y := (<-x)
		fmt.Println(69, y.Sum(), is[*lib.G5[mi]](y), is[lib.G5[mi]](y), is[chan *lib.G5[mi]](x))
	}
	{
		var x chan *lib.G5[lib.Val] = lib.F25[lib.Val](lib.NewVal(6))
		fmt.Println(70, is[chan *lib.G5[lib.Val]](x))
	}
	{
		x := lib.F25[lib.Val](lib.NewVal(6))
		y := (<-x)
		fmt.Println(70, y.Sum(), is[*lib.G5[lib.Val]](y), is[lib.G5[lib.Val]](y), is[chan *lib.G5[lib.Val]](x))
	}
	{
		var f func(lib.Val) chan *lib.G5[lib.Val] = lib.F25[lib.Val]
		fmt.Println(70, is[chan *lib.G5[lib.Val]](f(lib.NewVal(6))))
	}
	{
		var x chan *lib.G5[*lib.Ptr] = lib.F25[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(71, is[chan *lib.G5[*lib.Ptr]](x))
	}
	{
		x := lib.F25[*lib.Ptr](lib.NewPtr(7))
		y := (<-x)
		fmt.Println(71, y.Sum(), is[*lib.G5[*lib.Ptr]](y), is[lib.G5[*lib.Ptr]](y), is[chan *lib.G5[*lib.Ptr]](x))
	}
	switch v := any(lib.F25[*lib.Ptr](lib.NewPtr(7))).(type) {
	case chan *lib.G5[*lib.Ptr]:
		fmt.Println(71, "own")
		_ = v
	default:
		fmt.Println(71, "default")
	}
	{
		var x chan *lib.G5[lib.J5] = lib.F25(lib.J5(mv{8}))
		fmt.Println(72, is[chan *lib.G5[lib.J5]](x))
	}
	{
		x := lib.F25(lib.J5(mv{8}))
		y := (<-x)
		fmt.Println(72, y.Sum(), is[*lib.G5[lib.J5]](y), is[lib.G5[lib.J5]](y), is[chan *lib.G5[lib.J5]](x))
	}
	{
		var x chan *lib.G7[mv] = lib.F26[mv](mv{3})
		fmt.Println(73, is[chan *lib.G7[mv]](x))
	}
}

func p160() {
	{
		x := lib.F26[mv](mv{3})
		y := (<-x)
		fmt.Println(73, y.Sum(), is[*lib.G7[mv]](y), is[lib.G7[mv]](y), is[chan *lib.G7[mv]](x))
	}
	{
		var f func(mv) chan *lib.G7[mv] = lib.F26[mv]
		fmt.Println(73, is[chan *lib.G7[mv]](f(mv{3})))
	}
	switch v := any(lib.F26[mv](mv{3})).(type) {
	case chan *lib.G7[lib.Val]:
		fmt.Println(73, "other")
	case chan *lib.G7[mv]:
		fmt.Println(73, "own")
		_ = v
	default:
		fmt.Println(73, "default")
	}
	{
		var x chan *lib.G7[lib.Val] = lib.F26[lib.Val](lib.NewVal(6))
		fmt.Println(74, is[chan *lib.G7[lib.Val]](x))
	}
	{
		x := lib.F26[lib.Val](lib.NewVal(6))
		y := (<-x)
		fmt.Println(74, y.Sum(), is[*lib.G7[lib.Val]](y), is[lib.G7[lib.Val]](y), is[chan *lib.G7[lib.Val]](x))
	}
	{
		var f func(lib.Val) chan *lib.G7[lib.Val] = lib.F26[lib.Val]
		fmt.Println(74, is[chan *lib.G7[lib.Val]](f(lib.NewVal(6))))
	}
	switch v := any(lib.F26[lib.Val](lib.NewVal(6))).(type) {
	case chan *lib.G7[*mp]:
		fmt.Println(74, "other")
	case chan *lib.G7[lib.Val]:
		fmt.Println(74, "own")
		_ = v
	default:
		fmt.Println(74, "default")
	}
	{
		var x chan *lib.G7[*lib.Ptr] = lib.F26[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(75, is[chan *lib.G7[*lib.Ptr]](x))
	}
	{
		x := lib.F26[*lib.Ptr](lib.NewPtr(7))
		y := (<-x)
		fmt.Println(75, y.Sum(), is[*lib.G7[*lib.Ptr]](y), is[lib.G7[*lib.Ptr]](y), is[chan *lib.G7[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) chan *lib.G7[*lib.Ptr] = lib.F26[*lib.Ptr]
		fmt.Println(75, is[chan *lib.G7[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	switch v := any(lib.F26[*lib.Ptr](lib.NewPtr(7))).(type) {
	case chan *lib.G7[lib.J0]:
		fmt.Println(75, "other")
	case chan *lib.G7[*lib.Ptr]:
		fmt.Println(75, "own")
		_ = v
	default:
		fmt.Println(75, "default")
	}
	{
		var x chan *lib.G7[lib.J0] = lib.F26(lib.J0(mv{8}))
		fmt.Println(76, is[chan *lib.G7[lib.J0]](x))
	}
	{
		x := lib.F26(lib.J0(mv{8}))
		y := (<-x)
		fmt.Println(76, y.Sum(), is[*lib.G7[lib.J0]](y), is[lib.G7[lib.J0]](y), is[chan *lib.G7[lib.J0]](x))
	}
	{
		var x func() *lib.G3[mv] = lib.F27(mv{3})
		fmt.Println(77, is[func() *lib.G3[mv]](x))
	}
	{
		x := lib.F27(mv{3})
		y := x()
		fmt.Println(77, y.Sum(), is[*lib.G3[mv]](y), is[lib.G3[mv]](y), is[func() *lib.G3[mv]](x))
	}
	{
		var f func(mv) func() *lib.G3[mv] = lib.F27[mv]
		fmt.Println(77, is[func() *lib.G3[mv]](f(mv{3})))
	}
	switch v := any(lib.F27(mv{3})).(type) {
	case func() *lib.G3[mv]:
		fmt.Println(77, "own")
		_ = v
	default:
		fmt.Println(77, "default")
	}
	{
		var x func() *lib.G3[mi] = lib.F27(mi(4))
		fmt.Println(78, is[func() *lib.G3[mi]](x))
	}
	{
		x := lib.F27(mi(4))
		y := x()
		fmt.Println(78, y.Sum(), is[*lib.G3[mi]](y), is[lib.G3[mi]](y), is[func() *lib.G3[mi]](x))
	}
	switch v := any(lib.F27(mi(4))).(type) {
	case func() *lib.G3[lib.Ic]:
		fmt.Println(78, "other")
	case func() *lib.G3[mi]:
		fmt.Println(78, "own")
		_ = v
	default:
		fmt.Println(78, "default")
	}
	{
		var x func() *lib.G3[*mp] = lib.F27(&mp{5})
		fmt.Println(79, is[func() *lib.G3[*mp]](x))
	}
	{
		x := lib.F27(&mp{5})
		y := x()
		fmt.Println(79, y.Sum(), is[*lib.G3[*mp]](y), is[lib.G3[*mp]](y), is[func() *lib.G3[*mp]](x))
	}
	{
		x := lib.F28(&mp{5})
		fmt.Println(80, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F28(lib.Ic(mv{8}))
		fmt.Println(81, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F28(lib.J5(mv{8}))
		fmt.Println(82, fmt.Sprintf("%T", x) != "")
	}
	{
		var x *lib.G11[mv] = lib.F29(mv{3})
		fmt.Println(83, is[*lib.G11[mv]](x))
	}
	{
		x := lib.F29(mv{3})
		y := x
		fmt.Println(83, y.Sum(), is[*lib.G11[mv]](y), is[lib.G11[mv]](y), is[*lib.G11[mv]](x))
	}
	{
		var x *lib.G11[*lib.Ptr] = lib.F29(lib.NewPtr(7))
		fmt.Println(84, is[*lib.G11[*lib.Ptr]](x))
	}
	{
		x := lib.F29(lib.NewPtr(7))
		y := x
		fmt.Println(84, y.Sum(), is[*lib.G11[*lib.Ptr]](y), is[lib.G11[*lib.Ptr]](y), is[*lib.G11[*lib.Ptr]](x))
	}
	switch v := any(lib.F29(lib.NewPtr(7))).(type) {
	case *lib.G11[mi]:
		fmt.Println(84, "other")
	case *lib.G11[*lib.Ptr]:
		fmt.Println(84, "own")
		_ = v
	default:
		fmt.Println(84, "default")
	}
	{
		var x *lib.G11[mi] = lib.F31[mi](mi(4))
		fmt.Println(85, is[*lib.G11[mi]](x))
	}
	{
		x := lib.F31[mi](mi(4))
		y := x
		fmt.Println(85, y.Sum(), is[*lib.G11[mi]](y), is[lib.G11[mi]](y), is[*lib.G11[mi]](x))
	}
	{
		var x *lib.G11[*mp] = lib.F31(&mp{5})
		fmt.Println(86, is[*lib.G11[*mp]](x))
	}
	{
		x := lib.F31(&mp{5})
		y := x
		fmt.Println(86, y.Sum(), is[*lib.G11[*mp]](y), is[lib.G11[*mp]](y), is[*lib.G11[*mp]](x))
	}
	{
		var x *lib.G11[lib.Val] = lib.F31[lib.Val](lib.NewVal(6))
		fmt.Println(87, is[*lib.G11[lib.Val]](x))
	}
	{
		x := lib.F31[lib.Val](lib.NewVal(6))
		y := x
		fmt.Println(87, y.Sum(), is[*lib.G11[lib.Val]](y), is[lib.G11[lib.Val]](y), is[*lib.G11[lib.Val]](x))
	}
	switch v := any(lib.F31[lib.Val](lib.NewVal(6))).(type) {
	case *lib.G11[lib.Val]:
		fmt.Println(87, "own")
		_ = v
	default:
		fmt.Println(87, "default")
	}
	{
		var x lib.G3[mv] = lib.F32[mv](mv{3})
		fmt.Println(88, is[lib.G3[mv]](x))
	}
	{
		x := lib.F32[mv](mv{3})
		y := x
		fmt.Println(88, y.Sum(), is[*lib.G3[mv]](y), is[lib.G3[mv]](y), is[lib.G3[mv]](x))
	}
	{
		var x lib.G3[mi] = lib.F32(mi(4))
		fmt.Println(89, is[lib.G3[mi]](x))
	}
}

func p200() {
	{
		x := lib.F32(mi(4))
		y := x
		fmt.Println(89, y.Sum(), is[*lib.G3[mi]](y), is[lib.G3[mi]](y), is[lib.G3[mi]](x))
	}
	switch v := any(lib.F32(mi(4))).(type) {
	case lib.G3[*mp]:
		fmt.Println(89, "other")
	case lib.G3[mi]:
		fmt.Println(89, "own")
		_ = v
	default:
		fmt.Println(89, "default")
	}
	{
		var x lib.G3[*mp] = lib.F32[*mp](&mp{5})
		fmt.Println(90, is[lib.G3[*mp]](x))
	}
	{
		x := lib.F32[*mp](&mp{5})
		y := x
		fmt.Println(90, y.Sum(), is[*lib.G3[*mp]](y), is[lib.G3[*mp]](y), is[lib.G3[*mp]](x))
	}
	{
		var f func(*mp) lib.G3[*mp] = lib.F32[*mp]
		fmt.Println(90, is[lib.G3[*mp]](f(&mp{5})))
	}
	{
		var x lib.G3[lib.Ic] = lib.F32(lib.Ic(mv{8}))
		fmt.Println(91, is[lib.G3[lib.Ic]](x))
	}
	{
		x := lib.F32(lib.Ic(mv{8}))
		y := x
		fmt.Println(91, y.Sum(), is[*lib.G3[lib.Ic]](y), is[lib.G3[lib.Ic]](y), is[lib.G3[lib.Ic]](x))
	}
	{
		var f func(lib.Ic) lib.G3[lib.Ic] = lib.F32[lib.Ic]
		fmt.Println(91, is[lib.G3[lib.Ic]](f(lib.Ic(mv{8}))))
	}
	{
		var x chan *lib.G11[mv] = lib.F33(mv{3})
		fmt.Println(92, is[chan *lib.G11[mv]](x))
	}
	{
		x := lib.F33(mv{3})
		y := (<-x)
		fmt.Println(92, y.Sum(), is[*lib.G11[mv]](y), is[lib.G11[mv]](y), is[chan *lib.G11[mv]](x))
	}
	{
		var f func(mv) chan *lib.G11[mv] = lib.F33[mv]
		fmt.Println(92, is[chan *lib.G11[mv]](f(mv{3})))
	}
	switch v := any(lib.F33(mv{3})).(type) {
	case chan *lib.G11[lib.Val]:
		fmt.Println(92, "other")
	case chan *lib.G11[mv]:
		fmt.Println(92, "own")
		_ = v
	default:
		fmt.Println(92, "default")
	}
	{
		var x chan *lib.G11[*mp] = lib.F33[*mp](&mp{5})
		fmt.Println(93, is[chan *lib.G11[*mp]](x))
	}
	{
		x := lib.F33[*mp](&mp{5})
		y := (<-x)
		fmt.Println(93, y.Sum(), is[*lib.G11[*mp]](y), is[lib.G11[*mp]](y), is[chan *lib.G11[*mp]](x))
	}
	{
		var x chan *lib.G11[*lib.Ptr] = lib.F34(lib.NewPtr(7))
		fmt.Println(94, is[chan *lib.G11[*lib.Ptr]](x))
	}
	{
		x := lib.F34(lib.NewPtr(7))
		y := (<-x)
		fmt.Println(94, y.Sum(), is[*lib.G11[*lib.Ptr]](y), is[lib.G11[*lib.Ptr]](y), is[chan *lib.G11[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) chan *lib.G11[*lib.Ptr] = lib.F34[*lib.Ptr]
		fmt.Println(94, is[chan *lib.G11[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	switch v := any(lib.F34(lib.NewPtr(7))).(type) {
	case chan *lib.G11[mv]:
		fmt.Println(94, "other")
	case chan *lib.G11[*lib.Ptr]:
		fmt.Println(94, "own")
		_ = v
	default:
		fmt.Println(94, "default")
	}
	{
		var x func() *lib.G10[mi] = lib.F35(mi(4))
		fmt.Println(95, is[func() *lib.G10[mi]](x))
	}
	{
		x := lib.F35(mi(4))
		y := x()
		fmt.Println(95, y.Sum(), is[*lib.G10[mi]](y), is[lib.G10[mi]](y), is[func() *lib.G10[mi]](x))
	}
	{
		var f func(mi) func() *lib.G10[mi] = lib.F35[mi]
		fmt.Println(95, is[func() *lib.G10[mi]](f(mi(4))))
	}
	{
		var x func() *lib.G10[*mp] = lib.F35(&mp{5})
		fmt.Println(96, is[func() *lib.G10[*mp]](x))
	}
	{
		x := lib.F35(&mp{5})
		y := x()
		fmt.Println(96, y.Sum(), is[*lib.G10[*mp]](y), is[lib.G10[*mp]](y), is[func() *lib.G10[*mp]](x))
	}
	{
		var x func() *lib.G10[lib.Val] = lib.F35(lib.NewVal(6))
		fmt.Println(97, is[func() *lib.G10[lib.Val]](x))
	}
	{
		x := lib.F35(lib.NewVal(6))
		y := x()
		fmt.Println(97, y.Sum(), is[*lib.G10[lib.Val]](y), is[lib.G10[lib.Val]](y), is[func() *lib.G10[lib.Val]](x))
	}
	{
		var f func(lib.Val) func() *lib.G10[lib.Val] = lib.F35[lib.Val]
		fmt.Println(97, is[func() *lib.G10[lib.Val]](f(lib.NewVal(6))))
	}
	switch v := any(lib.F35(lib.NewVal(6))).(type) {
	case func() *lib.G10[lib.Val]:
		fmt.Println(97, "own")
		_ = v
	default:
		fmt.Println(97, "default")
	}
	{
		var x func() *lib.G10[*lib.Ptr] = lib.F35(lib.NewPtr(7))
		fmt.Println(98, is[func() *lib.G10[*lib.Ptr]](x))
	}
	{
		x := lib.F35(lib.NewPtr(7))
		y := x()
		fmt.Println(98, y.Sum(), is[*lib.G10[*lib.Ptr]](y), is[lib.G10[*lib.Ptr]](y), is[func() *lib.G10[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) func() *lib.G10[*lib.Ptr] = lib.F35[*lib.Ptr]
		fmt.Println(98, is[func() *lib.G10[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	switch v := any(lib.F35(lib.NewPtr(7))).(type) {
	case func() *lib.G10[mi]:
		fmt.Println(98, "other")
	case func() *lib.G10[*lib.Ptr]:
		fmt.Println(98, "own")
		_ = v
	default:
		fmt.Println(98, "default")
	}
	{
		var x func() *lib.G10[lib.Ic] = lib.F35[lib.Ic](lib.Ic(mv{8}))
		fmt.Println(99, is[func() *lib.G10[lib.Ic]](x))
	}
	{
		x := lib.F35[lib.Ic](lib.Ic(mv{8}))
		y := x()
		fmt.Println(99, y.Sum(), is[*lib.G10[lib.Ic]](y), is[lib.G10[lib.Ic]](y), is[func() *lib.G10[lib.Ic]](x))
	}
	switch v := any(lib.F35[lib.Ic](lib.Ic(mv{8}))).(type) {
	case func() *lib.G10[lib.Ic]:
		fmt.Println(99, "own")
		_ = v
	default:
		fmt.Println(99, "default")
	}
	{
		var x func() *lib.G10[lib.J5] = lib.F35(lib.J5(mv{8}))
		fmt.Println(100, is[func() *lib.G10[lib.J5]](x))
	}
	{
		x := lib.F35(lib.J5(mv{8}))
		y := x()
		fmt.Println(100, y.Sum(), is[*lib.G10[lib.J5]](y), is[lib.G10[lib.J5]](y), is[func() *lib.G10[lib.J5]](x))
	}
	switch v := any(lib.F35(lib.J5(mv{8}))).(type) {
	case func() *lib.G10[lib.J5]:
		fmt.Println(100, "own")
		_ = v
	default:
		fmt.Println(100, "default")
	}
	{
		x := lib.F36[mv](mv{3})
		fmt.Println(101, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F36[mi](mi(4))
		fmt.Println(102, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F36[lib.Val](lib.NewVal(6))
		fmt.Println(103, fmt.Sprintf("%T", x) != "")
	}
}

func p240() {
	{
		x := lib.F36[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(104, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F36(lib.Ic(mv{8}))
		fmt.Println(105, fmt.Sprintf("%T", x) != "")
	}
	{
		var x lib.G10[mi] = lib.F39[mi](mi(4))
		fmt.Println(106, is[lib.G10[mi]](x))
	}
	{
		x := lib.F39[mi](mi(4))
		y := x
		fmt.Println(106, y.Sum(), is[*lib.G10[mi]](y), is[lib.G10[mi]](y), is[lib.G10[mi]](x))
	}
	switch v := any(lib.F39[mi](mi(4))).(type) {
	case lib.G10[lib.Ic]:
		fmt.Println(106, "other")
	case lib.G10[mi]:
		fmt.Println(106, "own")
		_ = v
	default:
		fmt.Println(106, "default")
	}
	{
		var x lib.G10[*mp] = lib.F39(&mp{5})
		fmt.Println(107, is[lib.G10[*mp]](x))
	}
	{
		x := lib.F39(&mp{5})
		y := x
		fmt.Println(107, y.Sum(), is[*lib.G10[*mp]](y), is[lib.G10[*mp]](y), is[lib.G10[*mp]](x))
	}
	{
		var x lib.G10[*lib.Ptr] = lib.F39[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(108, is[lib.G10[*lib.Ptr]](x))
	}
	{
		x := lib.F39[*lib.Ptr](lib.NewPtr(7))
		y := x
		fmt.Println(108, y.Sum(), is[*lib.G10[*lib.Ptr]](y), is[lib.G10[*lib.Ptr]](y), is[lib.G10[*lib.Ptr]](x))
	}
	{
		var x lib.G10[lib.Ic] = lib.F39(lib.Ic(mv{8}))
		fmt.Println(109, is[lib.G10[lib.Ic]](x))
	}
	{
		x := lib.F39(lib.Ic(mv{8}))
		y := x
		fmt.Println(109, y.Sum(), is[*lib.G10[lib.Ic]](y), is[lib.G10[lib.Ic]](y), is[lib.G10[lib.Ic]](x))
	}
	{
		var f func(lib.Ic) lib.G10[lib.Ic] = lib.F39[lib.Ic]
		fmt.Println(109, is[lib.G10[lib.Ic]](f(lib.Ic(mv{8}))))
	}
	{
		var x lib.G10[lib.J5] = lib.F39(lib.J5(mv{8}))
		fmt.Println(110, is[lib.G10[lib.J5]](x))
	}
	{
		x := lib.F39(lib.J5(mv{8}))
		y := x
		fmt.Println(110, y.Sum(), is[*lib.G10[lib.J5]](y), is[lib.G10[lib.J5]](y), is[lib.G10[lib.J5]](x))
	}
	{
		var f func(lib.J5) lib.G10[lib.J5] = lib.F39[lib.J5]
		fmt.Println(110, is[lib.G10[lib.J5]](f(lib.J5(mv{8}))))
	}
	switch v := any(lib.F39(lib.J5(mv{8}))).(type) {
	case lib.G10[mv]:
		fmt.Println(110, "other")
	case lib.G10[lib.J5]:
		fmt.Println(110, "own")
		_ = v
	default:
		fmt.Println(110, "default")
	}
	{
		var x *lib.G0[mv] = lib.F40(mv{3})
		fmt.Println(111, is[*lib.G0[mv]](x))
	}
	{
		x := lib.F40(mv{3})
		y := x
		fmt.Println(111, y.Sum(), is[*lib.G0[mv]](y), is[lib.G0[mv]](y), is[*lib.G0[mv]](x))
	}
	{
		var x *lib.G0[mi] = lib.F40[mi](mi(4))
		fmt.Println(112, is[*lib.G0[mi]](x))
	}
	{
		x := lib.F40[mi](mi(4))
		y := x
		fmt.Println(112, y.Sum(), is[*lib.G0[mi]](y), is[lib.G0[mi]](y), is[*lib.G0[mi]](x))
	}
	{
		var x *lib.G0[*mp] = lib.F40(&mp{5})
		fmt.Println(113, is[*lib.G0[*mp]](x))
	}
	{
		x := lib.F40(&mp{5})
		y := x
		fmt.Println(113, y.Sum(), is[*lib.G0[*mp]](y), is[lib.G0[*mp]](y), is[*lib.G0[*mp]](x))
	}
	{
		var x *lib.G0[lib.Val] = lib.F40[lib.Val](lib.NewVal(6))
		fmt.Println(114, is[*lib.G0[lib.Val]](x))
	}
	{
		x := lib.F40[lib.Val](lib.NewVal(6))
		y := x
		fmt.Println(114, y.Sum(), is[*lib.G0[lib.Val]](y), is[lib.G0[lib.Val]](y), is[*lib.G0[lib.Val]](x))
	}
	{
		var x *lib.G0[lib.J0] = lib.F40(lib.J0(mv{8}))
		fmt.Println(115, is[*lib.G0[lib.J0]](x))
	}
	{
		x := lib.F40(lib.J0(mv{8}))
		y := x
		fmt.Println(115, y.Sum(), is[*lib.G0[lib.J0]](y), is[lib.G0[lib.J0]](y), is[*lib.G0[lib.J0]](x))
	}
	switch v := any(lib.F40(lib.J0(mv{8}))).(type) {
	case *lib.G0[*lib.Ptr]:
		fmt.Println(115, "other")
	case *lib.G0[lib.J0]:
		fmt.Println(115, "own")
		_ = v
	default:
		fmt.Println(115, "default")
	}
	{
		var x *lib.G0[lib.J1] = lib.F40[lib.J1](lib.J1(mv{8}))
		fmt.Println(116, is[*lib.G0[lib.J1]](x))
	}
	{
		x := lib.F40[lib.J1](lib.J1(mv{8}))
		y := x
		fmt.Println(116, y.Sum(), is[*lib.G0[lib.J1]](y), is[lib.G0[lib.J1]](y), is[*lib.G0[lib.J1]](x))
	}
	switch v := any(lib.F40[lib.J1](lib.J1(mv{8}))).(type) {
	case *lib.G0[*lib.Ptr]:
		fmt.Println(116, "other")
	case *lib.G0[lib.J1]:
		fmt.Println(116, "own")
		_ = v
	default:
		fmt.Println(116, "default")
	}
	{
		var x lib.G1[mv] = lib.F42[mv](mv{3})
		fmt.Println(117, is[lib.G1[mv]](x))
	}
	{
		x := lib.F42[mv](mv{3})
		y := x
		fmt.Println(117, y.Sum(), is[*lib.G1[mv]](y), is[lib.G1[mv]](y), is[lib.G1[mv]](x))
	}
	{
		var f func(mv) lib.G1[mv] = lib.F42[mv]
		fmt.Println(117, is[lib.G1[mv]](f(mv{3})))
	}
	{
		var x lib.G1[mi] = lib.F42(mi(4))
		fmt.Println(118, is[lib.G1[mi]](x))
	}
	{
		x := lib.F42(mi(4))
		y := x
		fmt.Println(118, y.Sum(), is[*lib.G1[mi]](y), is[lib.G1[mi]](y), is[lib.G1[mi]](x))
	}
	{
		var f func(mi) lib.G1[mi] = lib.F42[mi]
		fmt.Println(118, is[lib.G1[mi]](f(mi(4))))
	}
	switch v := any(lib.F42(mi(4))).(type) {
	case lib.G1[*mp]:
		fmt.Println(118, "other")
	case lib.G1[mi]:
		fmt.Println(118, "own")
		_ = v
	default:
		fmt.Println(118, "default")
	}
	{
		var x lib.G1[*lib.Ptr] = lib.F42(lib.NewPtr(7))
		fmt.Println(119, is[lib.G1[*lib.Ptr]](x))
	}
	{
		x := lib.F42(lib.NewPtr(7))
		y := x
		fmt.Println(119, y.Sum(), is[*lib.G1[*lib.Ptr]](y), is[lib.G1[*lib.Ptr]](y), is[lib.G1[*lib.Ptr]](x))
	}
	{
		var x lib.G1[lib.Ic] = lib.F42(lib.Ic(mv{8}))
		fmt.Println(120, is[lib.G1[lib.Ic]](x))
	}
}

func p280() {
	{
		x := lib.F42(lib.Ic(mv{8}))
		y := x
		fmt.Println(120, y.Sum(), is[*lib.G1[lib.Ic]](y), is[lib.G1[lib.Ic]](y), is[lib.G1[lib.Ic]](x))
	}
	{
		var f func(lib.Ic) lib.G1[lib.Ic] = lib.F42[lib.Ic]
		fmt.Println(120, is[lib.G1[lib.Ic]](f(lib.Ic(mv{8}))))
	}
	{
		var x lib.G1[lib.J5] = lib.F42(lib.J5(mv{8}))
		fmt.Println(121, is[lib.G1[lib.J5]](x))
	}
	{
		x := lib.F42(lib.J5(mv{8}))
		y := x
		fmt.Println(121, y.Sum(), is[*lib.G1[lib.J5]](y), is[lib.G1[lib.J5]](y), is[lib.G1[lib.J5]](x))
	}
	{
		var x *lib.G11[*lib.Ptr] = lib.F43[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(122, is[*lib.G11[*lib.Ptr]](x))
	}
	{
		x := lib.F43[*lib.Ptr](lib.NewPtr(7))
		y := x
		fmt.Println(122, y.Sum(), is[*lib.G11[*lib.Ptr]](y), is[lib.G11[*lib.Ptr]](y), is[*lib.G11[*lib.Ptr]](x))
	}
	{
		var x []lib.G13[mv] = lib.F44(mv{3})
		fmt.Println(123, is[[]lib.G13[mv]](x))
	}
	{
		x := lib.F44(mv{3})
		y := x[0]
		fmt.Println(123, y.Sum(), is[*lib.G13[mv]](y), is[lib.G13[mv]](y), is[[]lib.G13[mv]](x))
	}
	{
		var f func(mv) []lib.G13[mv] = lib.F44[mv]
		fmt.Println(123, is[[]lib.G13[mv]](f(mv{3})))
	}
	{
		var x []lib.G13[mi] = lib.F44(mi(4))
		fmt.Println(124, is[[]lib.G13[mi]](x))
	}
	{
		x := lib.F44(mi(4))
		y := x[0]
		fmt.Println(124, y.Sum(), is[*lib.G13[mi]](y), is[lib.G13[mi]](y), is[[]lib.G13[mi]](x))
	}
	switch v := any(lib.F44(mi(4))).(type) {
	case []lib.G13[lib.J0]:
		fmt.Println(124, "other")
	case []lib.G13[mi]:
		fmt.Println(124, "own")
		_ = v
	default:
		fmt.Println(124, "default")
	}
	{
		var x []lib.G13[lib.Val] = lib.F44(lib.NewVal(6))
		fmt.Println(125, is[[]lib.G13[lib.Val]](x))
	}
	{
		x := lib.F44(lib.NewVal(6))
		y := x[0]
		fmt.Println(125, y.Sum(), is[*lib.G13[lib.Val]](y), is[lib.G13[lib.Val]](y), is[[]lib.G13[lib.Val]](x))
	}
	{
		var x []lib.G13[*lib.Ptr] = lib.F44(lib.NewPtr(7))
		fmt.Println(126, is[[]lib.G13[*lib.Ptr]](x))
	}
	{
		x := lib.F44(lib.NewPtr(7))
		y := x[0]
		fmt.Println(126, y.Sum(), is[*lib.G13[*lib.Ptr]](y), is[lib.G13[*lib.Ptr]](y), is[[]lib.G13[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) []lib.G13[*lib.Ptr] = lib.F44[*lib.Ptr]
		fmt.Println(126, is[[]lib.G13[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		x := lib.F45(mv{3})
		fmt.Println(127, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F45(&mp{5})
		fmt.Println(128, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F45(lib.NewPtr(7))
		fmt.Println(129, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F45(lib.Ic(mv{8}))
		fmt.Println(130, fmt.Sprintf("%T", x) != "")
	}
	{
		var x map[string]*lib.G7[mv] = lib.F46(mv{3})
		fmt.Println(131, is[map[string]*lib.G7[mv]](x))
	}
	{
		x := lib.F46(mv{3})
		y := x["k"]
		fmt.Println(131, y.Sum(), is[*lib.G7[mv]](y), is[lib.G7[mv]](y), is[map[string]*lib.G7[mv]](x))
	}
	switch v := any(lib.F46(mv{3})).(type) {
	case map[string]*lib.G7[*lib.Ptr]:
		fmt.Println(131, "other")
	case map[string]*lib.G7[mv]:
		fmt.Println(131, "own")
		_ = v
	default:
		fmt.Println(131, "default")
	}
	{
		var x map[string]*lib.G7[*mp] = lib.F46(&mp{5})
		fmt.Println(132, is[map[string]*lib.G7[*mp]](x))
	}
	{
		x := lib.F46(&mp{5})
		y := x["k"]
		fmt.Println(132, y.Sum(), is[*lib.G7[*mp]](y), is[lib.G7[*mp]](y), is[map[string]*lib.G7[*mp]](x))
	}
	{
		var x map[string]*lib.G7[lib.Val] = lib.F46(lib.NewVal(6))
		fmt.Println(133, is[map[string]*lib.G7[lib.Val]](x))
	}
	{
		x := lib.F46(lib.NewVal(6))
		y := x["k"]
		fmt.Println(133, y.Sum(), is[*lib.G7[lib.Val]](y), is[lib.G7[lib.Val]](y), is[map[string]*lib.G7[lib.Val]](x))
	}
	switch v := any(lib.F46(lib.NewVal(6))).(type) {
	case map[string]*lib.G7[lib.Val]:
		fmt.Println(133, "own")
		_ = v
	default:
		fmt.Println(133, "default")
	}
	{
		var x map[string]*lib.G7[*lib.Ptr] = lib.F46(lib.NewPtr(7))
		fmt.Println(134, is[map[string]*lib.G7[*lib.Ptr]](x))
	}
	{
		x := lib.F46(lib.NewPtr(7))
		y := x["k"]
		fmt.Println(134, y.Sum(), is[*lib.G7[*lib.Ptr]](y), is[lib.G7[*lib.Ptr]](y), is[map[string]*lib.G7[*lib.Ptr]](x))
	}
	{
		var x map[string]*lib.G7[lib.J0] = lib.F46(lib.J0(mv{8}))
		fmt.Println(135, is[map[string]*lib.G7[lib.J0]](x))
	}
	{
		x := lib.F46(lib.J0(mv{8}))
		y := x["k"]
		fmt.Println(135, y.Sum(), is[*lib.G7[lib.J0]](y), is[lib.G7[lib.J0]](y), is[map[string]*lib.G7[lib.J0]](x))
	}
	{
		var x chan *lib.G12[*mp] = lib.F47(&mp{5})
		fmt.Println(136, is[chan *lib.G12[*mp]](x))
	}
	{
		x := lib.F47(&mp{5})
		y := (<-x)
		fmt.Println(136, y.Sum(), is[*lib.G12[*mp]](y), is[lib.G12[*mp]](y), is[chan *lib.G12[*mp]](x))
	}
	switch v := any(lib.F47(&mp{5})).(type) {
	case chan *lib.G12[*mp]:
		fmt.Println(136, "own")
		_ = v
	default:
		fmt.Println(136, "default")
	}
	{
		var x chan *lib.G12[lib.Val] = lib.F47(lib.NewVal(6))
		fmt.Println(137, is[chan *lib.G12[lib.Val]](x))
	}
	{
		x := lib.F47(lib.NewVal(6))
		y := (<-x)
		fmt.Println(137, y.Sum(), is[*lib.G12[lib.Val]](y), is[lib.G12[lib.Val]](y), is[chan *lib.G12[lib.Val]](x))
	}
	{
		x := lib.F48(mv{3})
		fmt.Println(138, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F48(&mp{5})
		fmt.Println(139, fmt.Sprintf("%T", x) != "")
	}
}

func p320() {
	{
		x := lib.F48[lib.Val](lib.NewVal(6))
		fmt.Println(140, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F48(lib.Ic(mv{8}))
		fmt.Println(141, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F48[lib.J5](lib.J5(mv{8}))
		fmt.Println(142, fmt.Sprintf("%T", x) != "")
	}
	{
		var x *lib.G11[mi] = lib.F49(mi(4))
		fmt.Println(143, is[*lib.G11[mi]](x))
	}
	{
		x := lib.F49(mi(4))
		y := x
		fmt.Println(143, y.Sum(), is[*lib.G11[mi]](y), is[lib.G11[mi]](y), is[*lib.G11[mi]](x))
	}
	{
		var f func(mi) *lib.G11[mi] = lib.F49[mi]
		fmt.Println(143, is[*lib.G11[mi]](f(mi(4))))
	}
	switch v := any(lib.F49(mi(4))).(type) {
	case *lib.G11[mv]:
		fmt.Println(143, "other")
	case *lib.G11[mi]:
		fmt.Println(143, "own")
		_ = v
	default:
		fmt.Println(143, "default")
	}
	{
		var x *lib.G11[*mp] = lib.F49(&mp{5})
		fmt.Println(144, is[*lib.G11[*mp]](x))
	}
	{
		x := lib.F49(&mp{5})
		y := x
		fmt.Println(144, y.Sum(), is[*lib.G11[*mp]](y), is[lib.G11[*mp]](y), is[*lib.G11[*mp]](x))
	}
	{
		var f func(*mp) *lib.G11[*mp] = lib.F49[*mp]
		fmt.Println(144, is[*lib.G11[*mp]](f(&mp{5})))
	}
	switch v := any(lib.F49(&mp{5})).(type) {
	case *lib.G11[*mp]:
		fmt.Println(144, "own")
		_ = v
	default:
		fmt.Println(144, "default")
	}
	{
		var x *lib.G11[lib.Val] = lib.F49(lib.NewVal(6))
		fmt.Println(145, is[*lib.G11[lib.Val]](x))
	}
	{
		x := lib.F49(lib.NewVal(6))
		y := x
		fmt.Println(145, y.Sum(), is[*lib.G11[lib.Val]](y), is[lib.G11[lib.Val]](y), is[*lib.G11[lib.Val]](x))
	}
	switch v := any(lib.F49(lib.NewVal(6))).(type) {
	case *lib.G11[*mp]:
		fmt.Println(145, "other")
	case *lib.G11[lib.Val]:
		fmt.Println(145, "own")
		_ = v
	default:
		fmt.Println(145, "default")
	}
	{
		var x *lib.G11[*lib.Ptr] = lib.F49(lib.NewPtr(7))
		fmt.Println(146, is[*lib.G11[*lib.Ptr]](x))
	}
	{
		x := lib.F49(lib.NewPtr(7))
		y := x
		fmt.Println(146, y.Sum(), is[*lib.G11[*lib.Ptr]](y), is[lib.G11[*lib.Ptr]](y), is[*lib.G11[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) *lib.G11[*lib.Ptr] = lib.F49[*lib.Ptr]
		fmt.Println(146, is[*lib.G11[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	switch v := any(lib.F49(lib.NewPtr(7))).(type) {
	case *lib.G11[*lib.Ptr]:
		fmt.Println(146, "own")
		_ = v
	default:
		fmt.Println(146, "default")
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

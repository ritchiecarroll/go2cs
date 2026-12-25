package main

import (
	"fmt"

	"example.com/hn1/lib"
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
		var x *lib.G2[lib.Val] = lib.F0[lib.Val](lib.NewVal(6))
		fmt.Println(1, is[*lib.G2[lib.Val]](x))
	}
	{
		x := lib.F0[lib.Val](lib.NewVal(6))
		y := x
		fmt.Println(1, y.Sum(), is[*lib.G2[lib.Val]](y), is[lib.G2[lib.Val]](y), is[*lib.G2[lib.Val]](x))
	}
	{
		var x *lib.G0[mv] = lib.F1(mv{3})
		fmt.Println(2, is[*lib.G0[mv]](x))
	}
	{
		x := lib.F1(mv{3})
		y := x
		fmt.Println(2, y.Sum(), is[*lib.G0[mv]](y), is[lib.G0[mv]](y), is[*lib.G0[mv]](x))
	}
	{
		var f func(mv) *lib.G0[mv] = lib.F1[mv]
		fmt.Println(2, is[*lib.G0[mv]](f(mv{3})))
	}
	switch v := any(lib.F1(mv{3})).(type) {
	case *lib.G0[mv]:
		fmt.Println(2, "own")
		_ = v
	default:
		fmt.Println(2, "default")
	}
	{
		var x *lib.G0[mi] = lib.F1(mi(4))
		fmt.Println(3, is[*lib.G0[mi]](x))
	}
	{
		x := lib.F1(mi(4))
		y := x
		fmt.Println(3, y.Sum(), is[*lib.G0[mi]](y), is[lib.G0[mi]](y), is[*lib.G0[mi]](x))
	}
	{
		var f func(mi) *lib.G0[mi] = lib.F1[mi]
		fmt.Println(3, is[*lib.G0[mi]](f(mi(4))))
	}
	switch v := any(lib.F1(mi(4))).(type) {
	case *lib.G0[lib.Val]:
		fmt.Println(3, "other")
	case *lib.G0[mi]:
		fmt.Println(3, "own")
		_ = v
	default:
		fmt.Println(3, "default")
	}
	{
		var x *lib.G0[*mp] = lib.F1(&mp{5})
		fmt.Println(4, is[*lib.G0[*mp]](x))
	}
	{
		x := lib.F1(&mp{5})
		y := x
		fmt.Println(4, y.Sum(), is[*lib.G0[*mp]](y), is[lib.G0[*mp]](y), is[*lib.G0[*mp]](x))
	}
	switch v := any(lib.F1(&mp{5})).(type) {
	case *lib.G0[*lib.Ptr]:
		fmt.Println(4, "other")
	case *lib.G0[*mp]:
		fmt.Println(4, "own")
		_ = v
	default:
		fmt.Println(4, "default")
	}
	{
		var x *lib.G0[lib.Val] = lib.F1(lib.NewVal(6))
		fmt.Println(5, is[*lib.G0[lib.Val]](x))
	}
	{
		x := lib.F1(lib.NewVal(6))
		y := x
		fmt.Println(5, y.Sum(), is[*lib.G0[lib.Val]](y), is[lib.G0[lib.Val]](y), is[*lib.G0[lib.Val]](x))
	}
	{
		var f func(lib.Val) *lib.G0[lib.Val] = lib.F1[lib.Val]
		fmt.Println(5, is[*lib.G0[lib.Val]](f(lib.NewVal(6))))
	}
	{
		var x *lib.G7[mv] = lib.F2(mv{3})
		fmt.Println(6, is[*lib.G7[mv]](x))
	}
	{
		x := lib.F2(mv{3})
		y := x
		fmt.Println(6, y.Sum(), is[*lib.G7[mv]](y), is[lib.G7[mv]](y), is[*lib.G7[mv]](x))
	}
	{
		var f func(mv) *lib.G7[mv] = lib.F2[mv]
		fmt.Println(6, is[*lib.G7[mv]](f(mv{3})))
	}
	switch v := any(lib.F2(mv{3})).(type) {
	case *lib.G7[lib.Val]:
		fmt.Println(6, "other")
	case *lib.G7[mv]:
		fmt.Println(6, "own")
		_ = v
	default:
		fmt.Println(6, "default")
	}
	{
		var x *lib.G7[mi] = lib.F2(mi(4))
		fmt.Println(7, is[*lib.G7[mi]](x))
	}
	{
		x := lib.F2(mi(4))
		y := x
		fmt.Println(7, y.Sum(), is[*lib.G7[mi]](y), is[lib.G7[mi]](y), is[*lib.G7[mi]](x))
	}
	{
		var f func(mi) *lib.G7[mi] = lib.F2[mi]
		fmt.Println(7, is[*lib.G7[mi]](f(mi(4))))
	}
	{
		var x *lib.G7[*lib.Ptr] = lib.F2(lib.NewPtr(7))
		fmt.Println(8, is[*lib.G7[*lib.Ptr]](x))
	}
	{
		x := lib.F2(lib.NewPtr(7))
		y := x
		fmt.Println(8, y.Sum(), is[*lib.G7[*lib.Ptr]](y), is[lib.G7[*lib.Ptr]](y), is[*lib.G7[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) *lib.G7[*lib.Ptr] = lib.F2[*lib.Ptr]
		fmt.Println(8, is[*lib.G7[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	switch v := any(lib.F2(lib.NewPtr(7))).(type) {
	case *lib.G7[*mp]:
		fmt.Println(8, "other")
	case *lib.G7[*lib.Ptr]:
		fmt.Println(8, "own")
		_ = v
	default:
		fmt.Println(8, "default")
	}
	{
		var x []lib.G1[mv] = lib.F3(mv{3})
		fmt.Println(9, is[[]lib.G1[mv]](x))
	}
	{
		x := lib.F3(mv{3})
		y := x[0]
		fmt.Println(9, y.Sum(), is[*lib.G1[mv]](y), is[lib.G1[mv]](y), is[[]lib.G1[mv]](x))
	}
	{
		var x []lib.G1[mi] = lib.F3[mi](mi(4))
		fmt.Println(10, is[[]lib.G1[mi]](x))
	}
	{
		x := lib.F3[mi](mi(4))
		y := x[0]
		fmt.Println(10, y.Sum(), is[*lib.G1[mi]](y), is[lib.G1[mi]](y), is[[]lib.G1[mi]](x))
	}
	{
		var x *lib.G6[mi] = lib.F5[mi](mi(4))
		fmt.Println(11, is[*lib.G6[mi]](x))
	}
	{
		x := lib.F5[mi](mi(4))
		y := x
		fmt.Println(11, y.Sum(), is[*lib.G6[mi]](y), is[lib.G6[mi]](y), is[*lib.G6[mi]](x))
	}
	switch v := any(lib.F5[mi](mi(4))).(type) {
	case *lib.G6[mi]:
		fmt.Println(11, "own")
		_ = v
	default:
		fmt.Println(11, "default")
	}
	{
		var x *lib.G6[*lib.Ptr] = lib.F5[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(12, is[*lib.G6[*lib.Ptr]](x))
	}
	{
		x := lib.F5[*lib.Ptr](lib.NewPtr(7))
		y := x
		fmt.Println(12, y.Sum(), is[*lib.G6[*lib.Ptr]](y), is[lib.G6[*lib.Ptr]](y), is[*lib.G6[*lib.Ptr]](x))
	}
	switch v := any(lib.F5[*lib.Ptr](lib.NewPtr(7))).(type) {
	case *lib.G6[*mp]:
		fmt.Println(12, "other")
	case *lib.G6[*lib.Ptr]:
		fmt.Println(12, "own")
		_ = v
	default:
		fmt.Println(12, "default")
	}
	{
		var x *lib.G6[lib.Ia] = lib.F5[lib.Ia](lib.Ia(mv{8}))
		fmt.Println(13, is[*lib.G6[lib.Ia]](x))
	}
	{
		x := lib.F5[lib.Ia](lib.Ia(mv{8}))
		y := x
		fmt.Println(13, y.Sum(), is[*lib.G6[lib.Ia]](y), is[lib.G6[lib.Ia]](y), is[*lib.G6[lib.Ia]](x))
	}
	{
		var x lib.G5[mv] = lib.F6(mv{3})
		fmt.Println(14, is[lib.G5[mv]](x))
	}
}

func p40() {
	{
		x := lib.F6(mv{3})
		y := x
		fmt.Println(14, y.Sum(), is[*lib.G5[mv]](y), is[lib.G5[mv]](y), is[lib.G5[mv]](x))
	}
	{
		var f func(mv) lib.G5[mv] = lib.F6[mv]
		fmt.Println(14, is[lib.G5[mv]](f(mv{3})))
	}
	switch v := any(lib.F6(mv{3})).(type) {
	case lib.G5[*mp]:
		fmt.Println(14, "other")
	case lib.G5[mv]:
		fmt.Println(14, "own")
		_ = v
	default:
		fmt.Println(14, "default")
	}
	{
		var x lib.G5[*lib.Ptr] = lib.F6(lib.NewPtr(7))
		fmt.Println(15, is[lib.G5[*lib.Ptr]](x))
	}
	{
		x := lib.F6(lib.NewPtr(7))
		y := x
		fmt.Println(15, y.Sum(), is[*lib.G5[*lib.Ptr]](y), is[lib.G5[*lib.Ptr]](y), is[lib.G5[*lib.Ptr]](x))
	}
	{
		var x func() *lib.G3[mv] = lib.F7(mv{3})
		fmt.Println(16, is[func() *lib.G3[mv]](x))
	}
	{
		x := lib.F7(mv{3})
		y := x()
		fmt.Println(16, y.Sum(), is[*lib.G3[mv]](y), is[lib.G3[mv]](y), is[func() *lib.G3[mv]](x))
	}
	{
		var f func(mv) func() *lib.G3[mv] = lib.F7[mv]
		fmt.Println(16, is[func() *lib.G3[mv]](f(mv{3})))
	}
	switch v := any(lib.F7(mv{3})).(type) {
	case func() *lib.G3[lib.Ia]:
		fmt.Println(16, "other")
	case func() *lib.G3[mv]:
		fmt.Println(16, "own")
		_ = v
	default:
		fmt.Println(16, "default")
	}
	{
		var x func() *lib.G3[mi] = lib.F7(mi(4))
		fmt.Println(17, is[func() *lib.G3[mi]](x))
	}
	{
		x := lib.F7(mi(4))
		y := x()
		fmt.Println(17, y.Sum(), is[*lib.G3[mi]](y), is[lib.G3[mi]](y), is[func() *lib.G3[mi]](x))
	}
	switch v := any(lib.F7(mi(4))).(type) {
	case func() *lib.G3[*lib.Ptr]:
		fmt.Println(17, "other")
	case func() *lib.G3[mi]:
		fmt.Println(17, "own")
		_ = v
	default:
		fmt.Println(17, "default")
	}
	{
		var x func() *lib.G3[*mp] = lib.F7(&mp{5})
		fmt.Println(18, is[func() *lib.G3[*mp]](x))
	}
	{
		x := lib.F7(&mp{5})
		y := x()
		fmt.Println(18, y.Sum(), is[*lib.G3[*mp]](y), is[lib.G3[*mp]](y), is[func() *lib.G3[*mp]](x))
	}
	switch v := any(lib.F7(&mp{5})).(type) {
	case func() *lib.G3[*lib.Ptr]:
		fmt.Println(18, "other")
	case func() *lib.G3[*mp]:
		fmt.Println(18, "own")
		_ = v
	default:
		fmt.Println(18, "default")
	}
	{
		var x func() *lib.G3[lib.Val] = lib.F7(lib.NewVal(6))
		fmt.Println(19, is[func() *lib.G3[lib.Val]](x))
	}
	{
		x := lib.F7(lib.NewVal(6))
		y := x()
		fmt.Println(19, y.Sum(), is[*lib.G3[lib.Val]](y), is[lib.G3[lib.Val]](y), is[func() *lib.G3[lib.Val]](x))
	}
	{
		var f func(lib.Val) func() *lib.G3[lib.Val] = lib.F7[lib.Val]
		fmt.Println(19, is[func() *lib.G3[lib.Val]](f(lib.NewVal(6))))
	}
	{
		var x func() *lib.G3[*lib.Ptr] = lib.F7(lib.NewPtr(7))
		fmt.Println(20, is[func() *lib.G3[*lib.Ptr]](x))
	}
	{
		x := lib.F7(lib.NewPtr(7))
		y := x()
		fmt.Println(20, y.Sum(), is[*lib.G3[*lib.Ptr]](y), is[lib.G3[*lib.Ptr]](y), is[func() *lib.G3[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) func() *lib.G3[*lib.Ptr] = lib.F7[*lib.Ptr]
		fmt.Println(20, is[func() *lib.G3[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var i any = lib.F9[mi](mi(4))
		x, ok := i.(*lib.G6[mi])
		fmt.Println(21, ok, x.Sum())
	}
	{
		var i any = lib.F9(lib.NewVal(6))
		x, ok := i.(*lib.G6[lib.Val])
		fmt.Println(22, ok, x.Sum())
	}
	{
		var i any = lib.F9[*lib.Ptr](lib.NewPtr(7))
		x, ok := i.(*lib.G6[*lib.Ptr])
		fmt.Println(23, ok, x.Sum())
	}
	{
		var x map[string]*lib.G6[*mp] = lib.F10(&mp{5})
		fmt.Println(24, is[map[string]*lib.G6[*mp]](x))
	}
	{
		x := lib.F10(&mp{5})
		y := x["k"]
		fmt.Println(24, y.Sum(), is[*lib.G6[*mp]](y), is[lib.G6[*mp]](y), is[map[string]*lib.G6[*mp]](x))
	}
	{
		var x map[string]*lib.G6[lib.Val] = lib.F10(lib.NewVal(6))
		fmt.Println(25, is[map[string]*lib.G6[lib.Val]](x))
	}
	{
		x := lib.F10(lib.NewVal(6))
		y := x["k"]
		fmt.Println(25, y.Sum(), is[*lib.G6[lib.Val]](y), is[lib.G6[lib.Val]](y), is[map[string]*lib.G6[lib.Val]](x))
	}
	{
		var f func(lib.Val) map[string]*lib.G6[lib.Val] = lib.F10[lib.Val]
		fmt.Println(25, is[map[string]*lib.G6[lib.Val]](f(lib.NewVal(6))))
	}
	{
		var x map[string]*lib.G6[*lib.Ptr] = lib.F10[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(26, is[map[string]*lib.G6[*lib.Ptr]](x))
	}
	{
		x := lib.F10[*lib.Ptr](lib.NewPtr(7))
		y := x["k"]
		fmt.Println(26, y.Sum(), is[*lib.G6[*lib.Ptr]](y), is[lib.G6[*lib.Ptr]](y), is[map[string]*lib.G6[*lib.Ptr]](x))
	}
	{
		var x *lib.G3[mv] = lib.F11(mv{3})
		fmt.Println(27, is[*lib.G3[mv]](x))
	}
	{
		x := lib.F11(mv{3})
		y := x
		fmt.Println(27, y.Sum(), is[*lib.G3[mv]](y), is[lib.G3[mv]](y), is[*lib.G3[mv]](x))
	}
	{
		var x *lib.G3[lib.Val] = lib.F11(lib.NewVal(6))
		fmt.Println(28, is[*lib.G3[lib.Val]](x))
	}
	{
		x := lib.F11(lib.NewVal(6))
		y := x
		fmt.Println(28, y.Sum(), is[*lib.G3[lib.Val]](y), is[lib.G3[lib.Val]](y), is[*lib.G3[lib.Val]](x))
	}
	switch v := any(lib.F11(lib.NewVal(6))).(type) {
	case *lib.G3[mv]:
		fmt.Println(28, "other")
	case *lib.G3[lib.Val]:
		fmt.Println(28, "own")
		_ = v
	default:
		fmt.Println(28, "default")
	}
	{
		var x *lib.G3[lib.Ia] = lib.F11[lib.Ia](lib.Ia(mv{8}))
		fmt.Println(29, is[*lib.G3[lib.Ia]](x))
	}
	{
		x := lib.F11[lib.Ia](lib.Ia(mv{8}))
		y := x
		fmt.Println(29, y.Sum(), is[*lib.G3[lib.Ia]](y), is[lib.G3[lib.Ia]](y), is[*lib.G3[lib.Ia]](x))
	}
	{
		var x chan *lib.G3[mv] = lib.F12(mv{3})
		fmt.Println(30, is[chan *lib.G3[mv]](x))
	}
	{
		x := lib.F12(mv{3})
		y := (<-x)
		fmt.Println(30, y.Sum(), is[*lib.G3[mv]](y), is[lib.G3[mv]](y), is[chan *lib.G3[mv]](x))
	}
}

func p80() {
	{
		var f func(mv) chan *lib.G3[mv] = lib.F12[mv]
		fmt.Println(30, is[chan *lib.G3[mv]](f(mv{3})))
	}
	switch v := any(lib.F12(mv{3})).(type) {
	case chan *lib.G3[lib.Ia]:
		fmt.Println(30, "other")
	case chan *lib.G3[mv]:
		fmt.Println(30, "own")
		_ = v
	default:
		fmt.Println(30, "default")
	}
	{
		var x chan *lib.G3[mi] = lib.F12[mi](mi(4))
		fmt.Println(31, is[chan *lib.G3[mi]](x))
	}
	{
		x := lib.F12[mi](mi(4))
		y := (<-x)
		fmt.Println(31, y.Sum(), is[*lib.G3[mi]](y), is[lib.G3[mi]](y), is[chan *lib.G3[mi]](x))
	}
	{
		var x chan *lib.G3[lib.Val] = lib.F12(lib.NewVal(6))
		fmt.Println(32, is[chan *lib.G3[lib.Val]](x))
	}
	{
		x := lib.F12(lib.NewVal(6))
		y := (<-x)
		fmt.Println(32, y.Sum(), is[*lib.G3[lib.Val]](y), is[lib.G3[lib.Val]](y), is[chan *lib.G3[lib.Val]](x))
	}
	switch v := any(lib.F12(lib.NewVal(6))).(type) {
	case chan *lib.G3[mv]:
		fmt.Println(32, "other")
	case chan *lib.G3[lib.Val]:
		fmt.Println(32, "own")
		_ = v
	default:
		fmt.Println(32, "default")
	}
	{
		var x chan *lib.G3[lib.Ia] = lib.F12(lib.Ia(mv{8}))
		fmt.Println(33, is[chan *lib.G3[lib.Ia]](x))
	}
	{
		x := lib.F12(lib.Ia(mv{8}))
		y := (<-x)
		fmt.Println(33, y.Sum(), is[*lib.G3[lib.Ia]](y), is[lib.G3[lib.Ia]](y), is[chan *lib.G3[lib.Ia]](x))
	}
	{
		var f func(lib.Ia) chan *lib.G3[lib.Ia] = lib.F12[lib.Ia]
		fmt.Println(33, is[chan *lib.G3[lib.Ia]](f(lib.Ia(mv{8}))))
	}
	{
		var x chan *lib.G3[*mp] = lib.F13[*mp](&mp{5})
		fmt.Println(34, is[chan *lib.G3[*mp]](x))
	}
	{
		x := lib.F13[*mp](&mp{5})
		y := (<-x)
		fmt.Println(34, y.Sum(), is[*lib.G3[*mp]](y), is[lib.G3[*mp]](y), is[chan *lib.G3[*mp]](x))
	}
	{
		var x *lib.G7[mv] = lib.F14[mv](mv{3})
		fmt.Println(35, is[*lib.G7[mv]](x))
	}
	{
		x := lib.F14[mv](mv{3})
		y := x
		fmt.Println(35, y.Sum(), is[*lib.G7[mv]](y), is[lib.G7[mv]](y), is[*lib.G7[mv]](x))
	}
	switch v := any(lib.F14[mv](mv{3})).(type) {
	case *lib.G7[lib.Val]:
		fmt.Println(35, "other")
	case *lib.G7[mv]:
		fmt.Println(35, "own")
		_ = v
	default:
		fmt.Println(35, "default")
	}
	{
		var x *lib.G7[mi] = lib.F14[mi](mi(4))
		fmt.Println(36, is[*lib.G7[mi]](x))
	}
	{
		x := lib.F14[mi](mi(4))
		y := x
		fmt.Println(36, y.Sum(), is[*lib.G7[mi]](y), is[lib.G7[mi]](y), is[*lib.G7[mi]](x))
	}
	{
		var f func(mi) *lib.G7[mi] = lib.F14[mi]
		fmt.Println(36, is[*lib.G7[mi]](f(mi(4))))
	}
	{
		var x *lib.G7[*lib.Ptr] = lib.F14[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(37, is[*lib.G7[*lib.Ptr]](x))
	}
	{
		x := lib.F14[*lib.Ptr](lib.NewPtr(7))
		y := x
		fmt.Println(37, y.Sum(), is[*lib.G7[*lib.Ptr]](y), is[lib.G7[*lib.Ptr]](y), is[*lib.G7[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) *lib.G7[*lib.Ptr] = lib.F14[*lib.Ptr]
		fmt.Println(37, is[*lib.G7[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var x *lib.G7[lib.Ia] = lib.F14(lib.Ia(mv{8}))
		fmt.Println(38, is[*lib.G7[lib.Ia]](x))
	}
	{
		x := lib.F14(lib.Ia(mv{8}))
		y := x
		fmt.Println(38, y.Sum(), is[*lib.G7[lib.Ia]](y), is[lib.G7[lib.Ia]](y), is[*lib.G7[lib.Ia]](x))
	}
	{
		var x []lib.G0[mi] = lib.F15[mi](mi(4))
		fmt.Println(39, is[[]lib.G0[mi]](x))
	}
	{
		x := lib.F15[mi](mi(4))
		y := x[0]
		fmt.Println(39, y.Sum(), is[*lib.G0[mi]](y), is[lib.G0[mi]](y), is[[]lib.G0[mi]](x))
	}
	{
		var x []lib.G0[*mp] = lib.F15[*mp](&mp{5})
		fmt.Println(40, is[[]lib.G0[*mp]](x))
	}
	{
		x := lib.F15[*mp](&mp{5})
		y := x[0]
		fmt.Println(40, y.Sum(), is[*lib.G0[*mp]](y), is[lib.G0[*mp]](y), is[[]lib.G0[*mp]](x))
	}
	switch v := any(lib.F15[*mp](&mp{5})).(type) {
	case []lib.G0[lib.Ia]:
		fmt.Println(40, "other")
	case []lib.G0[*mp]:
		fmt.Println(40, "own")
		_ = v
	default:
		fmt.Println(40, "default")
	}
	{
		var x []lib.G0[*lib.Ptr] = lib.F15[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(41, is[[]lib.G0[*lib.Ptr]](x))
	}
	{
		x := lib.F15[*lib.Ptr](lib.NewPtr(7))
		y := x[0]
		fmt.Println(41, y.Sum(), is[*lib.G0[*lib.Ptr]](y), is[lib.G0[*lib.Ptr]](y), is[[]lib.G0[*lib.Ptr]](x))
	}
	{
		var x lib.G6[mi] = lib.F16(mi(4))
		fmt.Println(42, is[lib.G6[mi]](x))
	}
	{
		x := lib.F16(mi(4))
		y := x
		fmt.Println(42, y.Sum(), is[*lib.G6[mi]](y), is[lib.G6[mi]](y), is[lib.G6[mi]](x))
	}
	{
		var x lib.G6[*mp] = lib.F16(&mp{5})
		fmt.Println(43, is[lib.G6[*mp]](x))
	}
	{
		x := lib.F16(&mp{5})
		y := x
		fmt.Println(43, y.Sum(), is[*lib.G6[*mp]](y), is[lib.G6[*mp]](y), is[lib.G6[*mp]](x))
	}
	{
		var f func(*mp) lib.G6[*mp] = lib.F16[*mp]
		fmt.Println(43, is[lib.G6[*mp]](f(&mp{5})))
	}
	switch v := any(lib.F16(&mp{5})).(type) {
	case lib.G6[*lib.Ptr]:
		fmt.Println(43, "other")
	case lib.G6[*mp]:
		fmt.Println(43, "own")
		_ = v
	default:
		fmt.Println(43, "default")
	}
	{
		var x lib.G6[*lib.Ptr] = lib.F16[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(44, is[lib.G6[*lib.Ptr]](x))
	}
	{
		x := lib.F16[*lib.Ptr](lib.NewPtr(7))
		y := x
		fmt.Println(44, y.Sum(), is[*lib.G6[*lib.Ptr]](y), is[lib.G6[*lib.Ptr]](y), is[lib.G6[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) lib.G6[*lib.Ptr] = lib.F16[*lib.Ptr]
		fmt.Println(44, is[lib.G6[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var x map[string]*lib.G0[mv] = lib.F17[mv](mv{3})
		fmt.Println(45, is[map[string]*lib.G0[mv]](x))
	}
}

func p120() {
	{
		x := lib.F17[mv](mv{3})
		y := x["k"]
		fmt.Println(45, y.Sum(), is[*lib.G0[mv]](y), is[lib.G0[mv]](y), is[map[string]*lib.G0[mv]](x))
	}
	{
		var x map[string]*lib.G0[mi] = lib.F17[mi](mi(4))
		fmt.Println(46, is[map[string]*lib.G0[mi]](x))
	}
	{
		x := lib.F17[mi](mi(4))
		y := x["k"]
		fmt.Println(46, y.Sum(), is[*lib.G0[mi]](y), is[lib.G0[mi]](y), is[map[string]*lib.G0[mi]](x))
	}
	{
		var f func(mi) map[string]*lib.G0[mi] = lib.F17[mi]
		fmt.Println(46, is[map[string]*lib.G0[mi]](f(mi(4))))
	}
	{
		var i any = lib.F19[mi](mi(4))
		x, ok := i.(*lib.G0[mi])
		fmt.Println(47, ok, x.Sum())
	}
	{
		var i any = lib.F19(lib.NewVal(6))
		x, ok := i.(*lib.G0[lib.Val])
		fmt.Println(48, ok, x.Sum())
	}
	{
		var x map[string]*lib.G5[*mp] = lib.F20(&mp{5})
		fmt.Println(49, is[map[string]*lib.G5[*mp]](x))
	}
	{
		x := lib.F20(&mp{5})
		y := x["k"]
		fmt.Println(49, y.Sum(), is[*lib.G5[*mp]](y), is[lib.G5[*mp]](y), is[map[string]*lib.G5[*mp]](x))
	}
	{
		var f func(*mp) map[string]*lib.G5[*mp] = lib.F20[*mp]
		fmt.Println(49, is[map[string]*lib.G5[*mp]](f(&mp{5})))
	}
	{
		var x map[string]*lib.G5[*lib.Ptr] = lib.F20[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(50, is[map[string]*lib.G5[*lib.Ptr]](x))
	}
	{
		x := lib.F20[*lib.Ptr](lib.NewPtr(7))
		y := x["k"]
		fmt.Println(50, y.Sum(), is[*lib.G5[*lib.Ptr]](y), is[lib.G5[*lib.Ptr]](y), is[map[string]*lib.G5[*lib.Ptr]](x))
	}
	switch v := any(lib.F20[*lib.Ptr](lib.NewPtr(7))).(type) {
	case map[string]*lib.G5[*lib.Ptr]:
		fmt.Println(50, "own")
		_ = v
	default:
		fmt.Println(50, "default")
	}
	{
		var x chan *lib.G2[lib.Val] = lib.F21[lib.Val](lib.NewVal(6))
		fmt.Println(51, is[chan *lib.G2[lib.Val]](x))
	}
	{
		x := lib.F21[lib.Val](lib.NewVal(6))
		y := (<-x)
		fmt.Println(51, y.Sum(), is[*lib.G2[lib.Val]](y), is[lib.G2[lib.Val]](y), is[chan *lib.G2[lib.Val]](x))
	}
	{
		var x chan *lib.G2[*lib.Ptr] = lib.F21(lib.NewPtr(7))
		fmt.Println(52, is[chan *lib.G2[*lib.Ptr]](x))
	}
	{
		x := lib.F21(lib.NewPtr(7))
		y := (<-x)
		fmt.Println(52, y.Sum(), is[*lib.G2[*lib.Ptr]](y), is[lib.G2[*lib.Ptr]](y), is[chan *lib.G2[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) chan *lib.G2[*lib.Ptr] = lib.F21[*lib.Ptr]
		fmt.Println(52, is[chan *lib.G2[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var x *lib.G2[*mp] = lib.F22(&mp{5})
		fmt.Println(53, is[*lib.G2[*mp]](x))
	}
	{
		x := lib.F22(&mp{5})
		y := x
		fmt.Println(53, y.Sum(), is[*lib.G2[*mp]](y), is[lib.G2[*mp]](y), is[*lib.G2[*mp]](x))
	}
	{
		var x *lib.G2[*lib.Ptr] = lib.F22(lib.NewPtr(7))
		fmt.Println(54, is[*lib.G2[*lib.Ptr]](x))
	}
	{
		x := lib.F22(lib.NewPtr(7))
		y := x
		fmt.Println(54, y.Sum(), is[*lib.G2[*lib.Ptr]](y), is[lib.G2[*lib.Ptr]](y), is[*lib.G2[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) *lib.G2[*lib.Ptr] = lib.F22[*lib.Ptr]
		fmt.Println(54, is[*lib.G2[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var x func() *lib.G3[mv] = lib.F23[mv](mv{3})
		fmt.Println(55, is[func() *lib.G3[mv]](x))
	}
	{
		x := lib.F23[mv](mv{3})
		y := x()
		fmt.Println(55, y.Sum(), is[*lib.G3[mv]](y), is[lib.G3[mv]](y), is[func() *lib.G3[mv]](x))
	}
	{
		var f func(mv) func() *lib.G3[mv] = lib.F23[mv]
		fmt.Println(55, is[func() *lib.G3[mv]](f(mv{3})))
	}
	switch v := any(lib.F23[mv](mv{3})).(type) {
	case func() *lib.G3[mv]:
		fmt.Println(55, "own")
		_ = v
	default:
		fmt.Println(55, "default")
	}
	{
		var x func() *lib.G3[*mp] = lib.F23(&mp{5})
		fmt.Println(56, is[func() *lib.G3[*mp]](x))
	}
	{
		x := lib.F23(&mp{5})
		y := x()
		fmt.Println(56, y.Sum(), is[*lib.G3[*mp]](y), is[lib.G3[*mp]](y), is[func() *lib.G3[*mp]](x))
	}
	switch v := any(lib.F23(&mp{5})).(type) {
	case func() *lib.G3[*mp]:
		fmt.Println(56, "own")
		_ = v
	default:
		fmt.Println(56, "default")
	}
	{
		var x func() *lib.G3[lib.Val] = lib.F23(lib.NewVal(6))
		fmt.Println(57, is[func() *lib.G3[lib.Val]](x))
	}
	{
		x := lib.F23(lib.NewVal(6))
		y := x()
		fmt.Println(57, y.Sum(), is[*lib.G3[lib.Val]](y), is[lib.G3[lib.Val]](y), is[func() *lib.G3[lib.Val]](x))
	}
	switch v := any(lib.F23(lib.NewVal(6))).(type) {
	case func() *lib.G3[mi]:
		fmt.Println(57, "other")
	case func() *lib.G3[lib.Val]:
		fmt.Println(57, "own")
		_ = v
	default:
		fmt.Println(57, "default")
	}
	{
		var x func() *lib.G3[*lib.Ptr] = lib.F23(lib.NewPtr(7))
		fmt.Println(58, is[func() *lib.G3[*lib.Ptr]](x))
	}
	{
		x := lib.F23(lib.NewPtr(7))
		y := x()
		fmt.Println(58, y.Sum(), is[*lib.G3[*lib.Ptr]](y), is[lib.G3[*lib.Ptr]](y), is[func() *lib.G3[*lib.Ptr]](x))
	}
	switch v := any(lib.F23(lib.NewPtr(7))).(type) {
	case func() *lib.G3[*mp]:
		fmt.Println(58, "other")
	case func() *lib.G3[*lib.Ptr]:
		fmt.Println(58, "own")
		_ = v
	default:
		fmt.Println(58, "default")
	}
	{
		var x func() *lib.G3[lib.Ia] = lib.F23[lib.Ia](lib.Ia(mv{8}))
		fmt.Println(59, is[func() *lib.G3[lib.Ia]](x))
	}
	{
		x := lib.F23[lib.Ia](lib.Ia(mv{8}))
		y := x()
		fmt.Println(59, y.Sum(), is[*lib.G3[lib.Ia]](y), is[lib.G3[lib.Ia]](y), is[func() *lib.G3[lib.Ia]](x))
	}
	{
		var x func() *lib.G5[mv] = lib.F24[mv](mv{3})
		fmt.Println(60, is[func() *lib.G5[mv]](x))
	}
	{
		x := lib.F24[mv](mv{3})
		y := x()
		fmt.Println(60, y.Sum(), is[*lib.G5[mv]](y), is[lib.G5[mv]](y), is[func() *lib.G5[mv]](x))
	}
	{
		var f func(mv) func() *lib.G5[mv] = lib.F24[mv]
		fmt.Println(60, is[func() *lib.G5[mv]](f(mv{3})))
	}
}

func p160() {
	{
		var x func() *lib.G5[mi] = lib.F24(mi(4))
		fmt.Println(61, is[func() *lib.G5[mi]](x))
	}
	{
		x := lib.F24(mi(4))
		y := x()
		fmt.Println(61, y.Sum(), is[*lib.G5[mi]](y), is[lib.G5[mi]](y), is[func() *lib.G5[mi]](x))
	}
	{
		var x func() *lib.G5[*mp] = lib.F24[*mp](&mp{5})
		fmt.Println(62, is[func() *lib.G5[*mp]](x))
	}
	{
		x := lib.F24[*mp](&mp{5})
		y := x()
		fmt.Println(62, y.Sum(), is[*lib.G5[*mp]](y), is[lib.G5[*mp]](y), is[func() *lib.G5[*mp]](x))
	}
	{
		var x func() *lib.G5[*lib.Ptr] = lib.F24[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(63, is[func() *lib.G5[*lib.Ptr]](x))
	}
	{
		x := lib.F24[*lib.Ptr](lib.NewPtr(7))
		y := x()
		fmt.Println(63, y.Sum(), is[*lib.G5[*lib.Ptr]](y), is[lib.G5[*lib.Ptr]](y), is[func() *lib.G5[*lib.Ptr]](x))
	}
	{
		var x map[string]*lib.G7[mi] = lib.F25[mi](mi(4))
		fmt.Println(64, is[map[string]*lib.G7[mi]](x))
	}
	{
		x := lib.F25[mi](mi(4))
		y := x["k"]
		fmt.Println(64, y.Sum(), is[*lib.G7[mi]](y), is[lib.G7[mi]](y), is[map[string]*lib.G7[mi]](x))
	}
	{
		var x map[string]*lib.G7[lib.Val] = lib.F25(lib.NewVal(6))
		fmt.Println(65, is[map[string]*lib.G7[lib.Val]](x))
	}
	{
		x := lib.F25(lib.NewVal(6))
		y := x["k"]
		fmt.Println(65, y.Sum(), is[*lib.G7[lib.Val]](y), is[lib.G7[lib.Val]](y), is[map[string]*lib.G7[lib.Val]](x))
	}
	switch v := any(lib.F25(lib.NewVal(6))).(type) {
	case map[string]*lib.G7[*lib.Ptr]:
		fmt.Println(65, "other")
	case map[string]*lib.G7[lib.Val]:
		fmt.Println(65, "own")
		_ = v
	default:
		fmt.Println(65, "default")
	}
}

func main() {
	p0()
	p40()
	p80()
	p120()
	p160()
}

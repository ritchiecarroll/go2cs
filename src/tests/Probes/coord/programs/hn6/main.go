package main

import (
	"fmt"

	"example.com/hn6/lib"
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
		x := lib.F0[mv](mv{3})
		fmt.Println(1, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F0(mi(4))
		fmt.Println(2, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F0(&mp{5})
		fmt.Println(3, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F0(lib.NewVal(6))
		fmt.Println(4, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F0[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(5, fmt.Sprintf("%T", x) != "")
	}
	{
		var i any = lib.F1[mv](mv{3})
		x, ok := i.(*lib.G3[mv])
		fmt.Println(6, ok, x.Sum())
	}
	{
		var i any = lib.F1(mi(4))
		x, ok := i.(*lib.G3[mi])
		fmt.Println(7, ok, x.Sum())
	}
	{
		var i any = lib.F1[*mp](&mp{5})
		x, ok := i.(*lib.G3[*mp])
		fmt.Println(8, ok, x.Sum())
	}
	{
		var i any = lib.F1(lib.NewVal(6))
		x, ok := i.(*lib.G3[lib.Val])
		fmt.Println(9, ok, x.Sum())
	}
	{
		var x []lib.G7[*mp] = lib.F2(&mp{5})
		fmt.Println(10, is[[]lib.G7[*mp]](x))
	}
	{
		x := lib.F2(&mp{5})
		y := x[0]
		fmt.Println(10, y.Sum(), is[*lib.G7[*mp]](y), is[lib.G7[*mp]](y), is[[]lib.G7[*mp]](x))
	}
	{
		var f func(*mp) []lib.G7[*mp] = lib.F2[*mp]
		fmt.Println(10, is[[]lib.G7[*mp]](f(&mp{5})))
	}
	switch v := any(lib.F2(&mp{5})).(type) {
	case []lib.G7[*lib.Ptr]:
		fmt.Println(10, "other")
	case []lib.G7[*mp]:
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
	switch v := any(lib.F2(lib.NewPtr(7))).(type) {
	case []lib.G7[*lib.Ptr]:
		fmt.Println(11, "own")
		_ = v
	default:
		fmt.Println(11, "default")
	}
	{
		var x lib.G7[mi] = lib.F3[mi](mi(4))
		fmt.Println(12, is[lib.G7[mi]](x))
	}
	{
		x := lib.F3[mi](mi(4))
		y := x
		fmt.Println(12, y.Sum(), is[*lib.G7[mi]](y), is[lib.G7[mi]](y), is[lib.G7[mi]](x))
	}
	{
		var x lib.G7[*mp] = lib.F3[*mp](&mp{5})
		fmt.Println(13, is[lib.G7[*mp]](x))
	}
	{
		x := lib.F3[*mp](&mp{5})
		y := x
		fmt.Println(13, y.Sum(), is[*lib.G7[*mp]](y), is[lib.G7[*mp]](y), is[lib.G7[*mp]](x))
	}
	switch v := any(lib.F3[*mp](&mp{5})).(type) {
	case lib.G7[*mp]:
		fmt.Println(13, "own")
		_ = v
	default:
		fmt.Println(13, "default")
	}
	{
		var x lib.G7[lib.Val] = lib.F3(lib.NewVal(6))
		fmt.Println(14, is[lib.G7[lib.Val]](x))
	}
	{
		x := lib.F3(lib.NewVal(6))
		y := x
		fmt.Println(14, y.Sum(), is[*lib.G7[lib.Val]](y), is[lib.G7[lib.Val]](y), is[lib.G7[lib.Val]](x))
	}
	{
		var x lib.G7[*lib.Ptr] = lib.F3(lib.NewPtr(7))
		fmt.Println(15, is[lib.G7[*lib.Ptr]](x))
	}
	{
		x := lib.F3(lib.NewPtr(7))
		y := x
		fmt.Println(15, y.Sum(), is[*lib.G7[*lib.Ptr]](y), is[lib.G7[*lib.Ptr]](y), is[lib.G7[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) lib.G7[*lib.Ptr] = lib.F3[*lib.Ptr]
		fmt.Println(15, is[lib.G7[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	switch v := any(lib.F3(lib.NewPtr(7))).(type) {
	case lib.G7[lib.Val]:
		fmt.Println(15, "other")
	case lib.G7[*lib.Ptr]:
		fmt.Println(15, "own")
		_ = v
	default:
		fmt.Println(15, "default")
	}
	{
		var x chan *lib.G4[mv] = lib.F4[mv](mv{3})
		fmt.Println(16, is[chan *lib.G4[mv]](x))
	}
	{
		x := lib.F4[mv](mv{3})
		y := (<-x)
		fmt.Println(16, y.Sum(), is[*lib.G4[mv]](y), is[lib.G4[mv]](y), is[chan *lib.G4[mv]](x))
	}
	{
		var x chan *lib.G4[mi] = lib.F4[mi](mi(4))
		fmt.Println(17, is[chan *lib.G4[mi]](x))
	}
	{
		x := lib.F4[mi](mi(4))
		y := (<-x)
		fmt.Println(17, y.Sum(), is[*lib.G4[mi]](y), is[lib.G4[mi]](y), is[chan *lib.G4[mi]](x))
	}
	switch v := any(lib.F4[mi](mi(4))).(type) {
	case chan *lib.G4[mv]:
		fmt.Println(17, "other")
	case chan *lib.G4[mi]:
		fmt.Println(17, "own")
		_ = v
	default:
		fmt.Println(17, "default")
	}
	{
		var x chan *lib.G4[*mp] = lib.F4(&mp{5})
		fmt.Println(18, is[chan *lib.G4[*mp]](x))
	}
	{
		x := lib.F4(&mp{5})
		y := (<-x)
		fmt.Println(18, y.Sum(), is[*lib.G4[*mp]](y), is[lib.G4[*mp]](y), is[chan *lib.G4[*mp]](x))
	}
	{
		var f func(*mp) chan *lib.G4[*mp] = lib.F4[*mp]
		fmt.Println(18, is[chan *lib.G4[*mp]](f(&mp{5})))
	}
	switch v := any(lib.F4(&mp{5})).(type) {
	case chan *lib.G4[mi]:
		fmt.Println(18, "other")
	case chan *lib.G4[*mp]:
		fmt.Println(18, "own")
		_ = v
	default:
		fmt.Println(18, "default")
	}
	{
		var x chan *lib.G4[lib.Val] = lib.F4(lib.NewVal(6))
		fmt.Println(19, is[chan *lib.G4[lib.Val]](x))
	}
	{
		x := lib.F4(lib.NewVal(6))
		y := (<-x)
		fmt.Println(19, y.Sum(), is[*lib.G4[lib.Val]](y), is[lib.G4[lib.Val]](y), is[chan *lib.G4[lib.Val]](x))
	}
	switch v := any(lib.F4(lib.NewVal(6))).(type) {
	case chan *lib.G4[*mp]:
		fmt.Println(19, "other")
	case chan *lib.G4[lib.Val]:
		fmt.Println(19, "own")
		_ = v
	default:
		fmt.Println(19, "default")
	}
	{
		var x chan *lib.G4[*lib.Ptr] = lib.F4[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(20, is[chan *lib.G4[*lib.Ptr]](x))
	}
}

func p40() {
	{
		x := lib.F4[*lib.Ptr](lib.NewPtr(7))
		y := (<-x)
		fmt.Println(20, y.Sum(), is[*lib.G4[*lib.Ptr]](y), is[lib.G4[*lib.Ptr]](y), is[chan *lib.G4[*lib.Ptr]](x))
	}
	switch v := any(lib.F4[*lib.Ptr](lib.NewPtr(7))).(type) {
	case chan *lib.G4[lib.Val]:
		fmt.Println(20, "other")
	case chan *lib.G4[*lib.Ptr]:
		fmt.Println(20, "own")
		_ = v
	default:
		fmt.Println(20, "default")
	}
	{
		var x func() *lib.G4[mi] = lib.F6(mi(4))
		fmt.Println(21, is[func() *lib.G4[mi]](x))
	}
	{
		x := lib.F6(mi(4))
		y := x()
		fmt.Println(21, y.Sum(), is[*lib.G4[mi]](y), is[lib.G4[mi]](y), is[func() *lib.G4[mi]](x))
	}
	{
		var f func(mi) func() *lib.G4[mi] = lib.F6[mi]
		fmt.Println(21, is[func() *lib.G4[mi]](f(mi(4))))
	}
	switch v := any(lib.F6(mi(4))).(type) {
	case func() *lib.G4[lib.Ib]:
		fmt.Println(21, "other")
	case func() *lib.G4[mi]:
		fmt.Println(21, "own")
		_ = v
	default:
		fmt.Println(21, "default")
	}
	{
		var x func() *lib.G4[*mp] = lib.F6[*mp](&mp{5})
		fmt.Println(22, is[func() *lib.G4[*mp]](x))
	}
	{
		x := lib.F6[*mp](&mp{5})
		y := x()
		fmt.Println(22, y.Sum(), is[*lib.G4[*mp]](y), is[lib.G4[*mp]](y), is[func() *lib.G4[*mp]](x))
	}
	{
		var f func(*mp) func() *lib.G4[*mp] = lib.F6[*mp]
		fmt.Println(22, is[func() *lib.G4[*mp]](f(&mp{5})))
	}
	switch v := any(lib.F6[*mp](&mp{5})).(type) {
	case func() *lib.G4[mi]:
		fmt.Println(22, "other")
	case func() *lib.G4[*mp]:
		fmt.Println(22, "own")
		_ = v
	default:
		fmt.Println(22, "default")
	}
	{
		var x func() *lib.G4[*lib.Ptr] = lib.F6(lib.NewPtr(7))
		fmt.Println(23, is[func() *lib.G4[*lib.Ptr]](x))
	}
	{
		x := lib.F6(lib.NewPtr(7))
		y := x()
		fmt.Println(23, y.Sum(), is[*lib.G4[*lib.Ptr]](y), is[lib.G4[*lib.Ptr]](y), is[func() *lib.G4[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) func() *lib.G4[*lib.Ptr] = lib.F6[*lib.Ptr]
		fmt.Println(23, is[func() *lib.G4[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	switch v := any(lib.F6(lib.NewPtr(7))).(type) {
	case func() *lib.G4[mi]:
		fmt.Println(23, "other")
	case func() *lib.G4[*lib.Ptr]:
		fmt.Println(23, "own")
		_ = v
	default:
		fmt.Println(23, "default")
	}
	{
		x := lib.F7(mi(4))
		fmt.Println(24, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F7[*mp](&mp{5})
		fmt.Println(25, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F7(lib.NewPtr(7))
		fmt.Println(26, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F8[mv](mv{3})
		fmt.Println(27, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F8[mi](mi(4))
		fmt.Println(28, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F8(&mp{5})
		fmt.Println(29, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F8(lib.NewVal(6))
		fmt.Println(30, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F8[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(31, fmt.Sprintf("%T", x) != "")
	}
	{
		var x func() *lib.G4[mi] = lib.F9(mi(4))
		fmt.Println(32, is[func() *lib.G4[mi]](x))
	}
	{
		x := lib.F9(mi(4))
		y := x()
		fmt.Println(32, y.Sum(), is[*lib.G4[mi]](y), is[lib.G4[mi]](y), is[func() *lib.G4[mi]](x))
	}
	switch v := any(lib.F9(mi(4))).(type) {
	case func() *lib.G4[*mp]:
		fmt.Println(32, "other")
	case func() *lib.G4[mi]:
		fmt.Println(32, "own")
		_ = v
	default:
		fmt.Println(32, "default")
	}
	{
		var x func() *lib.G4[*mp] = lib.F9[*mp](&mp{5})
		fmt.Println(33, is[func() *lib.G4[*mp]](x))
	}
	{
		x := lib.F9[*mp](&mp{5})
		y := x()
		fmt.Println(33, y.Sum(), is[*lib.G4[*mp]](y), is[lib.G4[*mp]](y), is[func() *lib.G4[*mp]](x))
	}
	{
		var x func() *lib.G4[*lib.Ptr] = lib.F9(lib.NewPtr(7))
		fmt.Println(34, is[func() *lib.G4[*lib.Ptr]](x))
	}
	{
		x := lib.F9(lib.NewPtr(7))
		y := x()
		fmt.Println(34, y.Sum(), is[*lib.G4[*lib.Ptr]](y), is[lib.G4[*lib.Ptr]](y), is[func() *lib.G4[*lib.Ptr]](x))
	}
	{
		var x func() *lib.G4[lib.Ib] = lib.F9[lib.Ib](lib.Ib(mv{8}))
		fmt.Println(35, is[func() *lib.G4[lib.Ib]](x))
	}
	{
		x := lib.F9[lib.Ib](lib.Ib(mv{8}))
		y := x()
		fmt.Println(35, y.Sum(), is[*lib.G4[lib.Ib]](y), is[lib.G4[lib.Ib]](y), is[func() *lib.G4[lib.Ib]](x))
	}
	switch v := any(lib.F9[lib.Ib](lib.Ib(mv{8}))).(type) {
	case func() *lib.G4[mi]:
		fmt.Println(35, "other")
	case func() *lib.G4[lib.Ib]:
		fmt.Println(35, "own")
		_ = v
	default:
		fmt.Println(35, "default")
	}
	{
		x := lib.F10[mi](mi(4))
		fmt.Println(36, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F10[*mp](&mp{5})
		fmt.Println(37, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F10(lib.NewVal(6))
		fmt.Println(38, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F10(lib.NewPtr(7))
		fmt.Println(39, fmt.Sprintf("%T", x) != "")
	}
	{
		var x *lib.G9[mv] = lib.F11(mv{3})
		fmt.Println(40, is[*lib.G9[mv]](x))
	}
	{
		x := lib.F11(mv{3})
		y := x
		fmt.Println(40, y.Sum(), is[*lib.G9[mv]](y), is[lib.G9[mv]](y), is[*lib.G9[mv]](x))
	}
	{
		var f func(mv) *lib.G9[mv] = lib.F11[mv]
		fmt.Println(40, is[*lib.G9[mv]](f(mv{3})))
	}
	switch v := any(lib.F11(mv{3})).(type) {
	case *lib.G9[mv]:
		fmt.Println(40, "own")
		_ = v
	default:
		fmt.Println(40, "default")
	}
}

func p80() {
	{
		var x *lib.G9[mi] = lib.F11[mi](mi(4))
		fmt.Println(41, is[*lib.G9[mi]](x))
	}
	{
		x := lib.F11[mi](mi(4))
		y := x
		fmt.Println(41, y.Sum(), is[*lib.G9[mi]](y), is[lib.G9[mi]](y), is[*lib.G9[mi]](x))
	}
	switch v := any(lib.F11[mi](mi(4))).(type) {
	case *lib.G9[mi]:
		fmt.Println(41, "own")
		_ = v
	default:
		fmt.Println(41, "default")
	}
	{
		var x *lib.G9[*lib.Ptr] = lib.F11[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(42, is[*lib.G9[*lib.Ptr]](x))
	}
	{
		x := lib.F11[*lib.Ptr](lib.NewPtr(7))
		y := x
		fmt.Println(42, y.Sum(), is[*lib.G9[*lib.Ptr]](y), is[lib.G9[*lib.Ptr]](y), is[*lib.G9[*lib.Ptr]](x))
	}
	switch v := any(lib.F11[*lib.Ptr](lib.NewPtr(7))).(type) {
	case *lib.G9[*lib.Ptr]:
		fmt.Println(42, "own")
		_ = v
	default:
		fmt.Println(42, "default")
	}
	{
		var x chan *lib.G1[mv] = lib.F12(mv{3})
		fmt.Println(43, is[chan *lib.G1[mv]](x))
	}
	{
		x := lib.F12(mv{3})
		y := (<-x)
		fmt.Println(43, y.Sum(), is[*lib.G1[mv]](y), is[lib.G1[mv]](y), is[chan *lib.G1[mv]](x))
	}
	{
		var f func(mv) chan *lib.G1[mv] = lib.F12[mv]
		fmt.Println(43, is[chan *lib.G1[mv]](f(mv{3})))
	}
	{
		var x chan *lib.G1[*mp] = lib.F12(&mp{5})
		fmt.Println(44, is[chan *lib.G1[*mp]](x))
	}
	{
		x := lib.F12(&mp{5})
		y := (<-x)
		fmt.Println(44, y.Sum(), is[*lib.G1[*mp]](y), is[lib.G1[*mp]](y), is[chan *lib.G1[*mp]](x))
	}
	{
		var x chan *lib.G1[lib.Val] = lib.F12[lib.Val](lib.NewVal(6))
		fmt.Println(45, is[chan *lib.G1[lib.Val]](x))
	}
	{
		x := lib.F12[lib.Val](lib.NewVal(6))
		y := (<-x)
		fmt.Println(45, y.Sum(), is[*lib.G1[lib.Val]](y), is[lib.G1[lib.Val]](y), is[chan *lib.G1[lib.Val]](x))
	}
	{
		var f func(lib.Val) chan *lib.G1[lib.Val] = lib.F12[lib.Val]
		fmt.Println(45, is[chan *lib.G1[lib.Val]](f(lib.NewVal(6))))
	}
	{
		var x chan *lib.G1[*lib.Ptr] = lib.F12(lib.NewPtr(7))
		fmt.Println(46, is[chan *lib.G1[*lib.Ptr]](x))
	}
	{
		x := lib.F12(lib.NewPtr(7))
		y := (<-x)
		fmt.Println(46, y.Sum(), is[*lib.G1[*lib.Ptr]](y), is[lib.G1[*lib.Ptr]](y), is[chan *lib.G1[*lib.Ptr]](x))
	}
	{
		var x lib.G3[*mp] = lib.F13(&mp{5})
		fmt.Println(47, is[lib.G3[*mp]](x))
	}
	{
		x := lib.F13(&mp{5})
		y := x
		fmt.Println(47, y.Sum(), is[*lib.G3[*mp]](y), is[lib.G3[*mp]](y), is[lib.G3[*mp]](x))
	}
	switch v := any(lib.F13(&mp{5})).(type) {
	case lib.G3[mv]:
		fmt.Println(47, "other")
	case lib.G3[*mp]:
		fmt.Println(47, "own")
		_ = v
	default:
		fmt.Println(47, "default")
	}
	{
		var x lib.G3[lib.Val] = lib.F13[lib.Val](lib.NewVal(6))
		fmt.Println(48, is[lib.G3[lib.Val]](x))
	}
	{
		x := lib.F13[lib.Val](lib.NewVal(6))
		y := x
		fmt.Println(48, y.Sum(), is[*lib.G3[lib.Val]](y), is[lib.G3[lib.Val]](y), is[lib.G3[lib.Val]](x))
	}
	{
		var f func(lib.Val) lib.G3[lib.Val] = lib.F13[lib.Val]
		fmt.Println(48, is[lib.G3[lib.Val]](f(lib.NewVal(6))))
	}
	switch v := any(lib.F13[lib.Val](lib.NewVal(6))).(type) {
	case lib.G3[mi]:
		fmt.Println(48, "other")
	case lib.G3[lib.Val]:
		fmt.Println(48, "own")
		_ = v
	default:
		fmt.Println(48, "default")
	}
	{
		var x lib.G3[*lib.Ptr] = lib.F13[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(49, is[lib.G3[*lib.Ptr]](x))
	}
	{
		x := lib.F13[*lib.Ptr](lib.NewPtr(7))
		y := x
		fmt.Println(49, y.Sum(), is[*lib.G3[*lib.Ptr]](y), is[lib.G3[*lib.Ptr]](y), is[lib.G3[*lib.Ptr]](x))
	}
	switch v := any(lib.F13[*lib.Ptr](lib.NewPtr(7))).(type) {
	case lib.G3[mi]:
		fmt.Println(49, "other")
	case lib.G3[*lib.Ptr]:
		fmt.Println(49, "own")
		_ = v
	default:
		fmt.Println(49, "default")
	}
	{
		var x lib.G3[*mp] = lib.F14(&mp{5})
		fmt.Println(50, is[lib.G3[*mp]](x))
	}
	{
		x := lib.F14(&mp{5})
		y := x
		fmt.Println(50, y.Sum(), is[*lib.G3[*mp]](y), is[lib.G3[*mp]](y), is[lib.G3[*mp]](x))
	}
	{
		var f func(*mp) lib.G3[*mp] = lib.F14[*mp]
		fmt.Println(50, is[lib.G3[*mp]](f(&mp{5})))
	}
	switch v := any(lib.F14(&mp{5})).(type) {
	case lib.G3[*mp]:
		fmt.Println(50, "own")
		_ = v
	default:
		fmt.Println(50, "default")
	}
	{
		var x lib.G3[lib.Val] = lib.F14(lib.NewVal(6))
		fmt.Println(51, is[lib.G3[lib.Val]](x))
	}
	{
		x := lib.F14(lib.NewVal(6))
		y := x
		fmt.Println(51, y.Sum(), is[*lib.G3[lib.Val]](y), is[lib.G3[lib.Val]](y), is[lib.G3[lib.Val]](x))
	}
	{
		var x lib.G3[*lib.Ptr] = lib.F14(lib.NewPtr(7))
		fmt.Println(52, is[lib.G3[*lib.Ptr]](x))
	}
	{
		x := lib.F14(lib.NewPtr(7))
		y := x
		fmt.Println(52, y.Sum(), is[*lib.G3[*lib.Ptr]](y), is[lib.G3[*lib.Ptr]](y), is[lib.G3[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) lib.G3[*lib.Ptr] = lib.F14[*lib.Ptr]
		fmt.Println(52, is[lib.G3[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		x := lib.F15[lib.Val](lib.NewVal(6))
		fmt.Println(53, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F15(lib.NewPtr(7))
		fmt.Println(54, fmt.Sprintf("%T", x) != "")
	}
	{
		var x *lib.G1[*mp] = lib.F16[*mp](&mp{5})
		fmt.Println(55, is[*lib.G1[*mp]](x))
	}
	{
		x := lib.F16[*mp](&mp{5})
		y := x
		fmt.Println(55, y.Sum(), is[*lib.G1[*mp]](y), is[lib.G1[*mp]](y), is[*lib.G1[*mp]](x))
	}
	{
		var f func(*mp) *lib.G1[*mp] = lib.F16[*mp]
		fmt.Println(55, is[*lib.G1[*mp]](f(&mp{5})))
	}
}

func p120() {
	switch v := any(lib.F16[*mp](&mp{5})).(type) {
	case *lib.G1[*mp]:
		fmt.Println(55, "own")
		_ = v
	default:
		fmt.Println(55, "default")
	}
	{
		var x *lib.G1[lib.Val] = lib.F16(lib.NewVal(6))
		fmt.Println(56, is[*lib.G1[lib.Val]](x))
	}
	{
		x := lib.F16(lib.NewVal(6))
		y := x
		fmt.Println(56, y.Sum(), is[*lib.G1[lib.Val]](y), is[lib.G1[lib.Val]](y), is[*lib.G1[lib.Val]](x))
	}
	{
		var f func(lib.Val) *lib.G1[lib.Val] = lib.F16[lib.Val]
		fmt.Println(56, is[*lib.G1[lib.Val]](f(lib.NewVal(6))))
	}
	switch v := any(lib.F16(lib.NewVal(6))).(type) {
	case *lib.G1[mi]:
		fmt.Println(56, "other")
	case *lib.G1[lib.Val]:
		fmt.Println(56, "own")
		_ = v
	default:
		fmt.Println(56, "default")
	}
	{
		var x *lib.G7[mi] = lib.F19[mi](mi(4))
		fmt.Println(57, is[*lib.G7[mi]](x))
	}
	{
		x := lib.F19[mi](mi(4))
		y := x
		fmt.Println(57, y.Sum(), is[*lib.G7[mi]](y), is[lib.G7[mi]](y), is[*lib.G7[mi]](x))
	}
	switch v := any(lib.F19[mi](mi(4))).(type) {
	case *lib.G7[lib.Val]:
		fmt.Println(57, "other")
	case *lib.G7[mi]:
		fmt.Println(57, "own")
		_ = v
	default:
		fmt.Println(57, "default")
	}
	{
		var x *lib.G7[*mp] = lib.F19[*mp](&mp{5})
		fmt.Println(58, is[*lib.G7[*mp]](x))
	}
	{
		x := lib.F19[*mp](&mp{5})
		y := x
		fmt.Println(58, y.Sum(), is[*lib.G7[*mp]](y), is[lib.G7[*mp]](y), is[*lib.G7[*mp]](x))
	}
	switch v := any(lib.F19[*mp](&mp{5})).(type) {
	case *lib.G7[mv]:
		fmt.Println(58, "other")
	case *lib.G7[*mp]:
		fmt.Println(58, "own")
		_ = v
	default:
		fmt.Println(58, "default")
	}
	{
		var x chan *lib.G4[mi] = lib.F21[mi](mi(4))
		fmt.Println(59, is[chan *lib.G4[mi]](x))
	}
	{
		x := lib.F21[mi](mi(4))
		y := (<-x)
		fmt.Println(59, y.Sum(), is[*lib.G4[mi]](y), is[lib.G4[mi]](y), is[chan *lib.G4[mi]](x))
	}
	{
		var x chan *lib.G4[lib.Val] = lib.F21[lib.Val](lib.NewVal(6))
		fmt.Println(60, is[chan *lib.G4[lib.Val]](x))
	}
	{
		x := lib.F21[lib.Val](lib.NewVal(6))
		y := (<-x)
		fmt.Println(60, y.Sum(), is[*lib.G4[lib.Val]](y), is[lib.G4[lib.Val]](y), is[chan *lib.G4[lib.Val]](x))
	}
	switch v := any(lib.F21[lib.Val](lib.NewVal(6))).(type) {
	case chan *lib.G4[lib.Val]:
		fmt.Println(60, "own")
		_ = v
	default:
		fmt.Println(60, "default")
	}
	{
		var x chan *lib.G4[*lib.Ptr] = lib.F21[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(61, is[chan *lib.G4[*lib.Ptr]](x))
	}
	{
		x := lib.F21[*lib.Ptr](lib.NewPtr(7))
		y := (<-x)
		fmt.Println(61, y.Sum(), is[*lib.G4[*lib.Ptr]](y), is[lib.G4[*lib.Ptr]](y), is[chan *lib.G4[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) chan *lib.G4[*lib.Ptr] = lib.F21[*lib.Ptr]
		fmt.Println(61, is[chan *lib.G4[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	switch v := any(lib.F21[*lib.Ptr](lib.NewPtr(7))).(type) {
	case chan *lib.G4[mv]:
		fmt.Println(61, "other")
	case chan *lib.G4[*lib.Ptr]:
		fmt.Println(61, "own")
		_ = v
	default:
		fmt.Println(61, "default")
	}
	{
		var x []lib.G8[mv] = lib.F22(mv{3})
		fmt.Println(62, is[[]lib.G8[mv]](x))
	}
	{
		x := lib.F22(mv{3})
		y := x[0]
		fmt.Println(62, y.Sum(), is[*lib.G8[mv]](y), is[lib.G8[mv]](y), is[[]lib.G8[mv]](x))
	}
	switch v := any(lib.F22(mv{3})).(type) {
	case []lib.G8[mv]:
		fmt.Println(62, "own")
		_ = v
	default:
		fmt.Println(62, "default")
	}
	{
		var x []lib.G8[mi] = lib.F22(mi(4))
		fmt.Println(63, is[[]lib.G8[mi]](x))
	}
	{
		x := lib.F22(mi(4))
		y := x[0]
		fmt.Println(63, y.Sum(), is[*lib.G8[mi]](y), is[lib.G8[mi]](y), is[[]lib.G8[mi]](x))
	}
	switch v := any(lib.F22(mi(4))).(type) {
	case []lib.G8[mi]:
		fmt.Println(63, "own")
		_ = v
	default:
		fmt.Println(63, "default")
	}
	{
		var x []lib.G8[*mp] = lib.F22(&mp{5})
		fmt.Println(64, is[[]lib.G8[*mp]](x))
	}
	{
		x := lib.F22(&mp{5})
		y := x[0]
		fmt.Println(64, y.Sum(), is[*lib.G8[*mp]](y), is[lib.G8[*mp]](y), is[[]lib.G8[*mp]](x))
	}
	{
		var x []lib.G8[*lib.Ptr] = lib.F22(lib.NewPtr(7))
		fmt.Println(65, is[[]lib.G8[*lib.Ptr]](x))
	}
	{
		x := lib.F22(lib.NewPtr(7))
		y := x[0]
		fmt.Println(65, y.Sum(), is[*lib.G8[*lib.Ptr]](y), is[lib.G8[*lib.Ptr]](y), is[[]lib.G8[*lib.Ptr]](x))
	}
	{
		var x func() *lib.G4[mv] = lib.F23(mv{3})
		fmt.Println(66, is[func() *lib.G4[mv]](x))
	}
	{
		x := lib.F23(mv{3})
		y := x()
		fmt.Println(66, y.Sum(), is[*lib.G4[mv]](y), is[lib.G4[mv]](y), is[func() *lib.G4[mv]](x))
	}
	{
		var x func() *lib.G4[*mp] = lib.F23[*mp](&mp{5})
		fmt.Println(67, is[func() *lib.G4[*mp]](x))
	}
	{
		x := lib.F23[*mp](&mp{5})
		y := x()
		fmt.Println(67, y.Sum(), is[*lib.G4[*mp]](y), is[lib.G4[*mp]](y), is[func() *lib.G4[*mp]](x))
	}
	{
		var x func() *lib.G4[lib.Val] = lib.F23[lib.Val](lib.NewVal(6))
		fmt.Println(68, is[func() *lib.G4[lib.Val]](x))
	}
	{
		x := lib.F23[lib.Val](lib.NewVal(6))
		y := x()
		fmt.Println(68, y.Sum(), is[*lib.G4[lib.Val]](y), is[lib.G4[lib.Val]](y), is[func() *lib.G4[lib.Val]](x))
	}
	{
		var x []lib.G3[mv] = lib.F24(mv{3})
		fmt.Println(69, is[[]lib.G3[mv]](x))
	}
	{
		x := lib.F24(mv{3})
		y := x[0]
		fmt.Println(69, y.Sum(), is[*lib.G3[mv]](y), is[lib.G3[mv]](y), is[[]lib.G3[mv]](x))
	}
	{
		var f func(mv) []lib.G3[mv] = lib.F24[mv]
		fmt.Println(69, is[[]lib.G3[mv]](f(mv{3})))
	}
	{
		var x []lib.G3[lib.Val] = lib.F24[lib.Val](lib.NewVal(6))
		fmt.Println(70, is[[]lib.G3[lib.Val]](x))
	}
}

func p160() {
	{
		x := lib.F24[lib.Val](lib.NewVal(6))
		y := x[0]
		fmt.Println(70, y.Sum(), is[*lib.G3[lib.Val]](y), is[lib.G3[lib.Val]](y), is[[]lib.G3[lib.Val]](x))
	}
	{
		var x []lib.G3[*lib.Ptr] = lib.F24[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(71, is[[]lib.G3[*lib.Ptr]](x))
	}
	{
		x := lib.F24[*lib.Ptr](lib.NewPtr(7))
		y := x[0]
		fmt.Println(71, y.Sum(), is[*lib.G3[*lib.Ptr]](y), is[lib.G3[*lib.Ptr]](y), is[[]lib.G3[*lib.Ptr]](x))
	}
	switch v := any(lib.F24[*lib.Ptr](lib.NewPtr(7))).(type) {
	case []lib.G3[mv]:
		fmt.Println(71, "other")
	case []lib.G3[*lib.Ptr]:
		fmt.Println(71, "own")
		_ = v
	default:
		fmt.Println(71, "default")
	}
	{
		var x chan *lib.G6[mi] = lib.F25(mi(4))
		fmt.Println(72, is[chan *lib.G6[mi]](x))
	}
	{
		x := lib.F25(mi(4))
		y := (<-x)
		fmt.Println(72, y.Sum(), is[*lib.G6[mi]](y), is[lib.G6[mi]](y), is[chan *lib.G6[mi]](x))
	}
	{
		var f func(mi) chan *lib.G6[mi] = lib.F25[mi]
		fmt.Println(72, is[chan *lib.G6[mi]](f(mi(4))))
	}
	switch v := any(lib.F25(mi(4))).(type) {
	case chan *lib.G6[mi]:
		fmt.Println(72, "own")
		_ = v
	default:
		fmt.Println(72, "default")
	}
	{
		var x chan *lib.G6[*mp] = lib.F25(&mp{5})
		fmt.Println(73, is[chan *lib.G6[*mp]](x))
	}
	{
		x := lib.F25(&mp{5})
		y := (<-x)
		fmt.Println(73, y.Sum(), is[*lib.G6[*mp]](y), is[lib.G6[*mp]](y), is[chan *lib.G6[*mp]](x))
	}
	{
		var f func(*mp) chan *lib.G6[*mp] = lib.F25[*mp]
		fmt.Println(73, is[chan *lib.G6[*mp]](f(&mp{5})))
	}
	{
		var x map[string]*lib.G3[mi] = lib.F26(mi(4))
		fmt.Println(74, is[map[string]*lib.G3[mi]](x))
	}
	{
		x := lib.F26(mi(4))
		y := x["k"]
		fmt.Println(74, y.Sum(), is[*lib.G3[mi]](y), is[lib.G3[mi]](y), is[map[string]*lib.G3[mi]](x))
	}
	{
		var x map[string]*lib.G3[*mp] = lib.F26(&mp{5})
		fmt.Println(75, is[map[string]*lib.G3[*mp]](x))
	}
	{
		x := lib.F26(&mp{5})
		y := x["k"]
		fmt.Println(75, y.Sum(), is[*lib.G3[*mp]](y), is[lib.G3[*mp]](y), is[map[string]*lib.G3[*mp]](x))
	}
	switch v := any(lib.F26(&mp{5})).(type) {
	case map[string]*lib.G3[*lib.Ptr]:
		fmt.Println(75, "other")
	case map[string]*lib.G3[*mp]:
		fmt.Println(75, "own")
		_ = v
	default:
		fmt.Println(75, "default")
	}
	{
		var x map[string]*lib.G3[lib.Val] = lib.F26[lib.Val](lib.NewVal(6))
		fmt.Println(76, is[map[string]*lib.G3[lib.Val]](x))
	}
	{
		x := lib.F26[lib.Val](lib.NewVal(6))
		y := x["k"]
		fmt.Println(76, y.Sum(), is[*lib.G3[lib.Val]](y), is[lib.G3[lib.Val]](y), is[map[string]*lib.G3[lib.Val]](x))
	}
	{
		var f func(lib.Val) map[string]*lib.G3[lib.Val] = lib.F26[lib.Val]
		fmt.Println(76, is[map[string]*lib.G3[lib.Val]](f(lib.NewVal(6))))
	}
	switch v := any(lib.F26[lib.Val](lib.NewVal(6))).(type) {
	case map[string]*lib.G3[lib.Val]:
		fmt.Println(76, "own")
		_ = v
	default:
		fmt.Println(76, "default")
	}
	{
		x := lib.F27[mi](mi(4))
		fmt.Println(77, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F27(lib.NewPtr(7))
		fmt.Println(78, fmt.Sprintf("%T", x) != "")
	}
	{
		var x func() *lib.G4[mv] = lib.F28(mv{3})
		fmt.Println(79, is[func() *lib.G4[mv]](x))
	}
	{
		x := lib.F28(mv{3})
		y := x()
		fmt.Println(79, y.Sum(), is[*lib.G4[mv]](y), is[lib.G4[mv]](y), is[func() *lib.G4[mv]](x))
	}
	{
		var x func() *lib.G4[mi] = lib.F28[mi](mi(4))
		fmt.Println(80, is[func() *lib.G4[mi]](x))
	}
	{
		x := lib.F28[mi](mi(4))
		y := x()
		fmt.Println(80, y.Sum(), is[*lib.G4[mi]](y), is[lib.G4[mi]](y), is[func() *lib.G4[mi]](x))
	}
	switch v := any(lib.F28[mi](mi(4))).(type) {
	case func() *lib.G4[mv]:
		fmt.Println(80, "other")
	case func() *lib.G4[mi]:
		fmt.Println(80, "own")
		_ = v
	default:
		fmt.Println(80, "default")
	}
	{
		var x func() *lib.G4[*mp] = lib.F28[*mp](&mp{5})
		fmt.Println(81, is[func() *lib.G4[*mp]](x))
	}
	{
		x := lib.F28[*mp](&mp{5})
		y := x()
		fmt.Println(81, y.Sum(), is[*lib.G4[*mp]](y), is[lib.G4[*mp]](y), is[func() *lib.G4[*mp]](x))
	}
	{
		var f func(*mp) func() *lib.G4[*mp] = lib.F28[*mp]
		fmt.Println(81, is[func() *lib.G4[*mp]](f(&mp{5})))
	}
	{
		var x func() *lib.G4[lib.Val] = lib.F28(lib.NewVal(6))
		fmt.Println(82, is[func() *lib.G4[lib.Val]](x))
	}
	{
		x := lib.F28(lib.NewVal(6))
		y := x()
		fmt.Println(82, y.Sum(), is[*lib.G4[lib.Val]](y), is[lib.G4[lib.Val]](y), is[func() *lib.G4[lib.Val]](x))
	}
	{
		var x func() *lib.G4[*lib.Ptr] = lib.F28[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(83, is[func() *lib.G4[*lib.Ptr]](x))
	}
	{
		x := lib.F28[*lib.Ptr](lib.NewPtr(7))
		y := x()
		fmt.Println(83, y.Sum(), is[*lib.G4[*lib.Ptr]](y), is[lib.G4[*lib.Ptr]](y), is[func() *lib.G4[*lib.Ptr]](x))
	}
	switch v := any(lib.F28[*lib.Ptr](lib.NewPtr(7))).(type) {
	case func() *lib.G4[*mp]:
		fmt.Println(83, "other")
	case func() *lib.G4[*lib.Ptr]:
		fmt.Println(83, "own")
		_ = v
	default:
		fmt.Println(83, "default")
	}
	{
		var x lib.G4[mv] = lib.F30[mv](mv{3})
		fmt.Println(84, is[lib.G4[mv]](x))
	}
	{
		x := lib.F30[mv](mv{3})
		y := x
		fmt.Println(84, y.Sum(), is[*lib.G4[mv]](y), is[lib.G4[mv]](y), is[lib.G4[mv]](x))
	}
	{
		var f func(mv) lib.G4[mv] = lib.F30[mv]
		fmt.Println(84, is[lib.G4[mv]](f(mv{3})))
	}
	switch v := any(lib.F30[mv](mv{3})).(type) {
	case lib.G4[lib.Val]:
		fmt.Println(84, "other")
	case lib.G4[mv]:
		fmt.Println(84, "own")
		_ = v
	default:
		fmt.Println(84, "default")
	}
	{
		var x lib.G4[mi] = lib.F30(mi(4))
		fmt.Println(85, is[lib.G4[mi]](x))
	}
}

func p200() {
	{
		x := lib.F30(mi(4))
		y := x
		fmt.Println(85, y.Sum(), is[*lib.G4[mi]](y), is[lib.G4[mi]](y), is[lib.G4[mi]](x))
	}
	{
		var f func(mi) lib.G4[mi] = lib.F30[mi]
		fmt.Println(85, is[lib.G4[mi]](f(mi(4))))
	}
	switch v := any(lib.F30(mi(4))).(type) {
	case lib.G4[mi]:
		fmt.Println(85, "own")
		_ = v
	default:
		fmt.Println(85, "default")
	}
	{
		var x lib.G4[*mp] = lib.F30(&mp{5})
		fmt.Println(86, is[lib.G4[*mp]](x))
	}
	{
		x := lib.F30(&mp{5})
		y := x
		fmt.Println(86, y.Sum(), is[*lib.G4[*mp]](y), is[lib.G4[*mp]](y), is[lib.G4[*mp]](x))
	}
	{
		var f func(*mp) lib.G4[*mp] = lib.F30[*mp]
		fmt.Println(86, is[lib.G4[*mp]](f(&mp{5})))
	}
	{
		var x lib.G4[lib.Val] = lib.F30[lib.Val](lib.NewVal(6))
		fmt.Println(87, is[lib.G4[lib.Val]](x))
	}
	{
		x := lib.F30[lib.Val](lib.NewVal(6))
		y := x
		fmt.Println(87, y.Sum(), is[*lib.G4[lib.Val]](y), is[lib.G4[lib.Val]](y), is[lib.G4[lib.Val]](x))
	}
	{
		var x lib.G4[lib.Ib] = lib.F30[lib.Ib](lib.Ib(mv{8}))
		fmt.Println(88, is[lib.G4[lib.Ib]](x))
	}
	{
		x := lib.F30[lib.Ib](lib.Ib(mv{8}))
		y := x
		fmt.Println(88, y.Sum(), is[*lib.G4[lib.Ib]](y), is[lib.G4[lib.Ib]](y), is[lib.G4[lib.Ib]](x))
	}
	{
		var x lib.G1[mv] = lib.F31(mv{3})
		fmt.Println(89, is[lib.G1[mv]](x))
	}
	{
		x := lib.F31(mv{3})
		y := x
		fmt.Println(89, y.Sum(), is[*lib.G1[mv]](y), is[lib.G1[mv]](y), is[lib.G1[mv]](x))
	}
	switch v := any(lib.F31(mv{3})).(type) {
	case lib.G1[mv]:
		fmt.Println(89, "own")
		_ = v
	default:
		fmt.Println(89, "default")
	}
	{
		var x lib.G1[mi] = lib.F31[mi](mi(4))
		fmt.Println(90, is[lib.G1[mi]](x))
	}
	{
		x := lib.F31[mi](mi(4))
		y := x
		fmt.Println(90, y.Sum(), is[*lib.G1[mi]](y), is[lib.G1[mi]](y), is[lib.G1[mi]](x))
	}
	switch v := any(lib.F31[mi](mi(4))).(type) {
	case lib.G1[mi]:
		fmt.Println(90, "own")
		_ = v
	default:
		fmt.Println(90, "default")
	}
	{
		var x lib.G1[*lib.Ptr] = lib.F31[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(91, is[lib.G1[*lib.Ptr]](x))
	}
	{
		x := lib.F31[*lib.Ptr](lib.NewPtr(7))
		y := x
		fmt.Println(91, y.Sum(), is[*lib.G1[*lib.Ptr]](y), is[lib.G1[*lib.Ptr]](y), is[lib.G1[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) lib.G1[*lib.Ptr] = lib.F31[*lib.Ptr]
		fmt.Println(91, is[lib.G1[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		x := lib.F35(mv{3})
		fmt.Println(92, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F35[mi](mi(4))
		fmt.Println(93, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F35[*mp](&mp{5})
		fmt.Println(94, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F36(mv{3})
		fmt.Println(95, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F36[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(96, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F38[mv](mv{3})
		fmt.Println(97, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F38(&mp{5})
		fmt.Println(98, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F38(lib.NewVal(6))
		fmt.Println(99, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F38(lib.NewPtr(7))
		fmt.Println(100, fmt.Sprintf("%T", x) != "")
	}
	{
		var x []lib.G3[mv] = lib.F40(mv{3})
		fmt.Println(101, is[[]lib.G3[mv]](x))
	}
	{
		x := lib.F40(mv{3})
		y := x[0]
		fmt.Println(101, y.Sum(), is[*lib.G3[mv]](y), is[lib.G3[mv]](y), is[[]lib.G3[mv]](x))
	}
	switch v := any(lib.F40(mv{3})).(type) {
	case []lib.G3[lib.Val]:
		fmt.Println(101, "other")
	case []lib.G3[mv]:
		fmt.Println(101, "own")
		_ = v
	default:
		fmt.Println(101, "default")
	}
	{
		var x []lib.G3[mi] = lib.F40(mi(4))
		fmt.Println(102, is[[]lib.G3[mi]](x))
	}
	{
		x := lib.F40(mi(4))
		y := x[0]
		fmt.Println(102, y.Sum(), is[*lib.G3[mi]](y), is[lib.G3[mi]](y), is[[]lib.G3[mi]](x))
	}
	{
		var x []lib.G3[*mp] = lib.F40[*mp](&mp{5})
		fmt.Println(103, is[[]lib.G3[*mp]](x))
	}
	{
		x := lib.F40[*mp](&mp{5})
		y := x[0]
		fmt.Println(103, y.Sum(), is[*lib.G3[*mp]](y), is[lib.G3[*mp]](y), is[[]lib.G3[*mp]](x))
	}
	{
		var x []lib.G3[lib.Val] = lib.F40(lib.NewVal(6))
		fmt.Println(104, is[[]lib.G3[lib.Val]](x))
	}
	{
		x := lib.F40(lib.NewVal(6))
		y := x[0]
		fmt.Println(104, y.Sum(), is[*lib.G3[lib.Val]](y), is[lib.G3[lib.Val]](y), is[[]lib.G3[lib.Val]](x))
	}
	{
		var x *lib.G1[mi] = lib.F44[mi](mi(4))
		fmt.Println(105, is[*lib.G1[mi]](x))
	}
	{
		x := lib.F44[mi](mi(4))
		y := x
		fmt.Println(105, y.Sum(), is[*lib.G1[mi]](y), is[lib.G1[mi]](y), is[*lib.G1[mi]](x))
	}
	{
		var f func(mi) *lib.G1[mi] = lib.F44[mi]
		fmt.Println(105, is[*lib.G1[mi]](f(mi(4))))
	}
}

func p240() {
	{
		var x *lib.G1[*lib.Ptr] = lib.F44(lib.NewPtr(7))
		fmt.Println(106, is[*lib.G1[*lib.Ptr]](x))
	}
	{
		x := lib.F44(lib.NewPtr(7))
		y := x
		fmt.Println(106, y.Sum(), is[*lib.G1[*lib.Ptr]](y), is[lib.G1[*lib.Ptr]](y), is[*lib.G1[*lib.Ptr]](x))
	}
	switch v := any(lib.F44(lib.NewPtr(7))).(type) {
	case *lib.G1[*lib.Ptr]:
		fmt.Println(106, "own")
		_ = v
	default:
		fmt.Println(106, "default")
	}
	{
		x := lib.F45(mi(4))
		fmt.Println(107, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F45(lib.NewVal(6))
		fmt.Println(108, fmt.Sprintf("%T", x) != "")
	}
	{
		var x []lib.G3[mv] = lib.F46(mv{3})
		fmt.Println(109, is[[]lib.G3[mv]](x))
	}
	{
		x := lib.F46(mv{3})
		y := x[0]
		fmt.Println(109, y.Sum(), is[*lib.G3[mv]](y), is[lib.G3[mv]](y), is[[]lib.G3[mv]](x))
	}
	{
		var x []lib.G3[*mp] = lib.F46(&mp{5})
		fmt.Println(110, is[[]lib.G3[*mp]](x))
	}
	{
		x := lib.F46(&mp{5})
		y := x[0]
		fmt.Println(110, y.Sum(), is[*lib.G3[*mp]](y), is[lib.G3[*mp]](y), is[[]lib.G3[*mp]](x))
	}
	{
		var x []lib.G3[*lib.Ptr] = lib.F46(lib.NewPtr(7))
		fmt.Println(111, is[[]lib.G3[*lib.Ptr]](x))
	}
	{
		x := lib.F46(lib.NewPtr(7))
		y := x[0]
		fmt.Println(111, y.Sum(), is[*lib.G3[*lib.Ptr]](y), is[lib.G3[*lib.Ptr]](y), is[[]lib.G3[*lib.Ptr]](x))
	}
	{
		x := lib.F47(mv{3})
		fmt.Println(112, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F47(mi(4))
		fmt.Println(113, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F47[*mp](&mp{5})
		fmt.Println(114, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F47(lib.Ib(mv{8}))
		fmt.Println(115, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F48[mv](mv{3})
		fmt.Println(116, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F48(mi(4))
		fmt.Println(117, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F48[*mp](&mp{5})
		fmt.Println(118, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F48[lib.Ib](lib.Ib(mv{8}))
		fmt.Println(119, fmt.Sprintf("%T", x) != "")
	}
	{
		var x []lib.G4[mv] = lib.F49[mv](mv{3})
		fmt.Println(120, is[[]lib.G4[mv]](x))
	}
	{
		x := lib.F49[mv](mv{3})
		y := x[0]
		fmt.Println(120, y.Sum(), is[*lib.G4[mv]](y), is[lib.G4[mv]](y), is[[]lib.G4[mv]](x))
	}
	switch v := any(lib.F49[mv](mv{3})).(type) {
	case []lib.G4[*mp]:
		fmt.Println(120, "other")
	case []lib.G4[mv]:
		fmt.Println(120, "own")
		_ = v
	default:
		fmt.Println(120, "default")
	}
	{
		var x []lib.G4[*mp] = lib.F49[*mp](&mp{5})
		fmt.Println(121, is[[]lib.G4[*mp]](x))
	}
	{
		x := lib.F49[*mp](&mp{5})
		y := x[0]
		fmt.Println(121, y.Sum(), is[*lib.G4[*mp]](y), is[lib.G4[*mp]](y), is[[]lib.G4[*mp]](x))
	}
	switch v := any(lib.F49[*mp](&mp{5})).(type) {
	case []lib.G4[*mp]:
		fmt.Println(121, "own")
		_ = v
	default:
		fmt.Println(121, "default")
	}
	{
		x := lib.F50(mv{3})
		fmt.Println(122, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F50(mi(4))
		fmt.Println(123, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F50[*mp](&mp{5})
		fmt.Println(124, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F50(lib.NewVal(6))
		fmt.Println(125, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F50(lib.NewPtr(7))
		fmt.Println(126, fmt.Sprintf("%T", x) != "")
	}
	{
		var x func() *lib.G9[mv] = lib.F51[mv](mv{3})
		fmt.Println(127, is[func() *lib.G9[mv]](x))
	}
	{
		x := lib.F51[mv](mv{3})
		y := x()
		fmt.Println(127, y.Sum(), is[*lib.G9[mv]](y), is[lib.G9[mv]](y), is[func() *lib.G9[mv]](x))
	}
	{
		var x func() *lib.G9[mi] = lib.F51(mi(4))
		fmt.Println(128, is[func() *lib.G9[mi]](x))
	}
	{
		x := lib.F51(mi(4))
		y := x()
		fmt.Println(128, y.Sum(), is[*lib.G9[mi]](y), is[lib.G9[mi]](y), is[func() *lib.G9[mi]](x))
	}
	{
		var x func() *lib.G9[*mp] = lib.F51[*mp](&mp{5})
		fmt.Println(129, is[func() *lib.G9[*mp]](x))
	}
	{
		x := lib.F51[*mp](&mp{5})
		y := x()
		fmt.Println(129, y.Sum(), is[*lib.G9[*mp]](y), is[lib.G9[*mp]](y), is[func() *lib.G9[*mp]](x))
	}
	{
		var f func(*mp) func() *lib.G9[*mp] = lib.F51[*mp]
		fmt.Println(129, is[func() *lib.G9[*mp]](f(&mp{5})))
	}
	{
		var x func() *lib.G9[lib.Val] = lib.F51(lib.NewVal(6))
		fmt.Println(130, is[func() *lib.G9[lib.Val]](x))
	}
	{
		x := lib.F51(lib.NewVal(6))
		y := x()
		fmt.Println(130, y.Sum(), is[*lib.G9[lib.Val]](y), is[lib.G9[lib.Val]](y), is[func() *lib.G9[lib.Val]](x))
	}
	{
		var f func(lib.Val) func() *lib.G9[lib.Val] = lib.F51[lib.Val]
		fmt.Println(130, is[func() *lib.G9[lib.Val]](f(lib.NewVal(6))))
	}
}

func p280() {
	switch v := any(lib.F51(lib.NewVal(6))).(type) {
	case func() *lib.G9[lib.Val]:
		fmt.Println(130, "own")
		_ = v
	default:
		fmt.Println(130, "default")
	}
	{
		var x func() *lib.G9[*lib.Ptr] = lib.F51(lib.NewPtr(7))
		fmt.Println(131, is[func() *lib.G9[*lib.Ptr]](x))
	}
	{
		x := lib.F51(lib.NewPtr(7))
		y := x()
		fmt.Println(131, y.Sum(), is[*lib.G9[*lib.Ptr]](y), is[lib.G9[*lib.Ptr]](y), is[func() *lib.G9[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) func() *lib.G9[*lib.Ptr] = lib.F51[*lib.Ptr]
		fmt.Println(131, is[func() *lib.G9[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var x func() *lib.G3[mv] = lib.F52[mv](mv{3})
		fmt.Println(132, is[func() *lib.G3[mv]](x))
	}
	{
		x := lib.F52[mv](mv{3})
		y := x()
		fmt.Println(132, y.Sum(), is[*lib.G3[mv]](y), is[lib.G3[mv]](y), is[func() *lib.G3[mv]](x))
	}
	{
		var x func() *lib.G3[*mp] = lib.F52(&mp{5})
		fmt.Println(133, is[func() *lib.G3[*mp]](x))
	}
	{
		x := lib.F52(&mp{5})
		y := x()
		fmt.Println(133, y.Sum(), is[*lib.G3[*mp]](y), is[lib.G3[*mp]](y), is[func() *lib.G3[*mp]](x))
	}
	{
		var f func(*mp) func() *lib.G3[*mp] = lib.F52[*mp]
		fmt.Println(133, is[func() *lib.G3[*mp]](f(&mp{5})))
	}
	{
		x := lib.F53(mi(4))
		fmt.Println(134, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F53[*mp](&mp{5})
		fmt.Println(135, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F54[mi](mi(4))
		fmt.Println(136, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F54(lib.NewVal(6))
		fmt.Println(137, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F55[mi](mi(4))
		fmt.Println(138, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F55[*mp](&mp{5})
		fmt.Println(139, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F55[lib.Val](lib.NewVal(6))
		fmt.Println(140, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F56[mi](mi(4))
		fmt.Println(141, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F56(&mp{5})
		fmt.Println(142, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F56[lib.Val](lib.NewVal(6))
		fmt.Println(143, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F56[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(144, fmt.Sprintf("%T", x) != "")
	}
	{
		var i any = lib.F58[mv](mv{3})
		x, ok := i.(*lib.G4[mv])
		fmt.Println(145, ok, x.Sum())
	}
	{
		var i any = lib.F58(mi(4))
		x, ok := i.(*lib.G4[mi])
		fmt.Println(146, ok, x.Sum())
	}
	{
		var i any = lib.F58(&mp{5})
		x, ok := i.(*lib.G4[*mp])
		fmt.Println(147, ok, x.Sum())
	}
	{
		var x []lib.G4[*mp] = lib.F59(&mp{5})
		fmt.Println(148, is[[]lib.G4[*mp]](x))
	}
	{
		x := lib.F59(&mp{5})
		y := x[0]
		fmt.Println(148, y.Sum(), is[*lib.G4[*mp]](y), is[lib.G4[*mp]](y), is[[]lib.G4[*mp]](x))
	}
	{
		var f func(*mp) []lib.G4[*mp] = lib.F59[*mp]
		fmt.Println(148, is[[]lib.G4[*mp]](f(&mp{5})))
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
}

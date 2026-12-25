package main

import (
	"fmt"

	"example.com/hm1/lib"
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
		var x func() *lib.G3[lib.Val] = lib.F0(lib.NewVal(6))
		fmt.Println(1, is[func() *lib.G3[lib.Val]](x))
	}
	{
		x := lib.F0(lib.NewVal(6))
		y := x()
		fmt.Println(1, y.Sum(), is[*lib.G3[lib.Val]](y), is[lib.G3[lib.Val]](y), is[func() *lib.G3[lib.Val]](x))
	}
	{
		var f func(lib.Val) func() *lib.G3[lib.Val] = lib.F0[lib.Val]
		fmt.Println(1, is[func() *lib.G3[lib.Val]](f(lib.NewVal(6))))
	}
	switch v := any(lib.F0(lib.NewVal(6))).(type) {
	case func() *lib.G3[mv]:
		fmt.Println(1, "other")
	case func() *lib.G3[lib.Val]:
		fmt.Println(1, "own")
		_ = v
	default:
		fmt.Println(1, "default")
	}
	{
		var x chan *lib.G4[mv] = lib.F1(mv{3})
		fmt.Println(2, is[chan *lib.G4[mv]](x))
	}
	{
		x := lib.F1(mv{3})
		y := (<-x)
		fmt.Println(2, y.Sum(), is[*lib.G4[mv]](y), is[lib.G4[mv]](y), is[chan *lib.G4[mv]](x))
	}
	{
		var x chan *lib.G4[lib.Val] = lib.F1[lib.Val](lib.NewVal(6))
		fmt.Println(3, is[chan *lib.G4[lib.Val]](x))
	}
	{
		x := lib.F1[lib.Val](lib.NewVal(6))
		y := (<-x)
		fmt.Println(3, y.Sum(), is[*lib.G4[lib.Val]](y), is[lib.G4[lib.Val]](y), is[chan *lib.G4[lib.Val]](x))
	}
	switch v := any(lib.F1[lib.Val](lib.NewVal(6))).(type) {
	case chan *lib.G4[lib.Val]:
		fmt.Println(3, "own")
		_ = v
	default:
		fmt.Println(3, "default")
	}
	{
		var x lib.G1[mv] = lib.F2[mv](mv{3})
		fmt.Println(4, is[lib.G1[mv]](x))
	}
	{
		x := lib.F2[mv](mv{3})
		y := x
		fmt.Println(4, y.Sum(), is[*lib.G1[mv]](y), is[lib.G1[mv]](y), is[lib.G1[mv]](x))
	}
	switch v := any(lib.F2[mv](mv{3})).(type) {
	case lib.G1[mv]:
		fmt.Println(4, "own")
		_ = v
	default:
		fmt.Println(4, "default")
	}
	{
		var x lib.G1[mi] = lib.F2[mi](mi(4))
		fmt.Println(5, is[lib.G1[mi]](x))
	}
	{
		x := lib.F2[mi](mi(4))
		y := x
		fmt.Println(5, y.Sum(), is[*lib.G1[mi]](y), is[lib.G1[mi]](y), is[lib.G1[mi]](x))
	}
	switch v := any(lib.F2[mi](mi(4))).(type) {
	case lib.G1[*lib.Ptr]:
		fmt.Println(5, "other")
	case lib.G1[mi]:
		fmt.Println(5, "own")
		_ = v
	default:
		fmt.Println(5, "default")
	}
	{
		var x lib.G1[*lib.Ptr] = lib.F2(lib.NewPtr(7))
		fmt.Println(6, is[lib.G1[*lib.Ptr]](x))
	}
	{
		x := lib.F2(lib.NewPtr(7))
		y := x
		fmt.Println(6, y.Sum(), is[*lib.G1[*lib.Ptr]](y), is[lib.G1[*lib.Ptr]](y), is[lib.G1[*lib.Ptr]](x))
	}
	{
		var x *lib.G4[mv] = lib.F3(mv{3})
		fmt.Println(7, is[*lib.G4[mv]](x))
	}
	{
		x := lib.F3(mv{3})
		y := x
		fmt.Println(7, y.Sum(), is[*lib.G4[mv]](y), is[lib.G4[mv]](y), is[*lib.G4[mv]](x))
	}
	{
		var f func(mv) *lib.G4[mv] = lib.F3[mv]
		fmt.Println(7, is[*lib.G4[mv]](f(mv{3})))
	}
	switch v := any(lib.F3(mv{3})).(type) {
	case *lib.G4[mi]:
		fmt.Println(7, "other")
	case *lib.G4[mv]:
		fmt.Println(7, "own")
		_ = v
	default:
		fmt.Println(7, "default")
	}
	{
		var x *lib.G4[mi] = lib.F3[mi](mi(4))
		fmt.Println(8, is[*lib.G4[mi]](x))
	}
	{
		x := lib.F3[mi](mi(4))
		y := x
		fmt.Println(8, y.Sum(), is[*lib.G4[mi]](y), is[lib.G4[mi]](y), is[*lib.G4[mi]](x))
	}
	{
		var x *lib.G4[*mp] = lib.F3(&mp{5})
		fmt.Println(9, is[*lib.G4[*mp]](x))
	}
	{
		x := lib.F3(&mp{5})
		y := x
		fmt.Println(9, y.Sum(), is[*lib.G4[*mp]](y), is[lib.G4[*mp]](y), is[*lib.G4[*mp]](x))
	}
	switch v := any(lib.F3(&mp{5})).(type) {
	case *lib.G4[*mp]:
		fmt.Println(9, "own")
		_ = v
	default:
		fmt.Println(9, "default")
	}
	{
		var x *lib.G4[lib.Val] = lib.F3(lib.NewVal(6))
		fmt.Println(10, is[*lib.G4[lib.Val]](x))
	}
	{
		x := lib.F3(lib.NewVal(6))
		y := x
		fmt.Println(10, y.Sum(), is[*lib.G4[lib.Val]](y), is[lib.G4[lib.Val]](y), is[*lib.G4[lib.Val]](x))
	}
	{
		var x *lib.G3[mv] = lib.F6(mv{3})
		fmt.Println(11, is[*lib.G3[mv]](x))
	}
	{
		x := lib.F6(mv{3})
		y := x
		fmt.Println(11, y.Sum(), is[*lib.G3[mv]](y), is[lib.G3[mv]](y), is[*lib.G3[mv]](x))
	}
	{
		var f func(mv) *lib.G3[mv] = lib.F6[mv]
		fmt.Println(11, is[*lib.G3[mv]](f(mv{3})))
	}
	switch v := any(lib.F6(mv{3})).(type) {
	case *lib.G3[mv]:
		fmt.Println(11, "own")
		_ = v
	default:
		fmt.Println(11, "default")
	}
	{
		var x *lib.G3[mi] = lib.F6[mi](mi(4))
		fmt.Println(12, is[*lib.G3[mi]](x))
	}
	{
		x := lib.F6[mi](mi(4))
		y := x
		fmt.Println(12, y.Sum(), is[*lib.G3[mi]](y), is[lib.G3[mi]](y), is[*lib.G3[mi]](x))
	}
	switch v := any(lib.F6[mi](mi(4))).(type) {
	case *lib.G3[*lib.Ptr]:
		fmt.Println(12, "other")
	case *lib.G3[mi]:
		fmt.Println(12, "own")
		_ = v
	default:
		fmt.Println(12, "default")
	}
	{
		var x *lib.G3[*mp] = lib.F6(&mp{5})
		fmt.Println(13, is[*lib.G3[*mp]](x))
	}
	{
		x := lib.F6(&mp{5})
		y := x
		fmt.Println(13, y.Sum(), is[*lib.G3[*mp]](y), is[lib.G3[*mp]](y), is[*lib.G3[*mp]](x))
	}
	switch v := any(lib.F6(&mp{5})).(type) {
	case *lib.G3[*lib.Ptr]:
		fmt.Println(13, "other")
	case *lib.G3[*mp]:
		fmt.Println(13, "own")
		_ = v
	default:
		fmt.Println(13, "default")
	}
	{
		var x *lib.G3[lib.Val] = lib.F6[lib.Val](lib.NewVal(6))
		fmt.Println(14, is[*lib.G3[lib.Val]](x))
	}
	{
		x := lib.F6[lib.Val](lib.NewVal(6))
		y := x
		fmt.Println(14, y.Sum(), is[*lib.G3[lib.Val]](y), is[lib.G3[lib.Val]](y), is[*lib.G3[lib.Val]](x))
	}
}

func p40() {
	{
		var f func(lib.Val) *lib.G3[lib.Val] = lib.F6[lib.Val]
		fmt.Println(14, is[*lib.G3[lib.Val]](f(lib.NewVal(6))))
	}
	{
		var x *lib.G3[*lib.Ptr] = lib.F6(lib.NewPtr(7))
		fmt.Println(15, is[*lib.G3[*lib.Ptr]](x))
	}
	{
		x := lib.F6(lib.NewPtr(7))
		y := x
		fmt.Println(15, y.Sum(), is[*lib.G3[*lib.Ptr]](y), is[lib.G3[*lib.Ptr]](y), is[*lib.G3[*lib.Ptr]](x))
	}
	{
		var x []lib.G1[mi] = lib.F7(mi(4))
		fmt.Println(16, is[[]lib.G1[mi]](x))
	}
	{
		x := lib.F7(mi(4))
		y := x[0]
		fmt.Println(16, y.Sum(), is[*lib.G1[mi]](y), is[lib.G1[mi]](y), is[[]lib.G1[mi]](x))
	}
	{
		var x []lib.G1[*mp] = lib.F7[*mp](&mp{5})
		fmt.Println(17, is[[]lib.G1[*mp]](x))
	}
	{
		x := lib.F7[*mp](&mp{5})
		y := x[0]
		fmt.Println(17, y.Sum(), is[*lib.G1[*mp]](y), is[lib.G1[*mp]](y), is[[]lib.G1[*mp]](x))
	}
	{
		var x *lib.G2[*mp] = lib.F9[*mp](&mp{5})
		fmt.Println(18, is[*lib.G2[*mp]](x))
	}
	{
		x := lib.F9[*mp](&mp{5})
		y := x
		fmt.Println(18, y.Sum(), is[*lib.G2[*mp]](y), is[lib.G2[*mp]](y), is[*lib.G2[*mp]](x))
	}
	switch v := any(lib.F9[*mp](&mp{5})).(type) {
	case *lib.G2[lib.Val]:
		fmt.Println(18, "other")
	case *lib.G2[*mp]:
		fmt.Println(18, "own")
		_ = v
	default:
		fmt.Println(18, "default")
	}
	{
		var x lib.G5[mv] = lib.F10[mv](mv{3})
		fmt.Println(19, is[lib.G5[mv]](x))
	}
	{
		x := lib.F10[mv](mv{3})
		y := x
		fmt.Println(19, y.Sum(), is[*lib.G5[mv]](y), is[lib.G5[mv]](y), is[lib.G5[mv]](x))
	}
	switch v := any(lib.F10[mv](mv{3})).(type) {
	case lib.G5[*mp]:
		fmt.Println(19, "other")
	case lib.G5[mv]:
		fmt.Println(19, "own")
		_ = v
	default:
		fmt.Println(19, "default")
	}
	{
		var x lib.G5[mi] = lib.F10[mi](mi(4))
		fmt.Println(20, is[lib.G5[mi]](x))
	}
	{
		x := lib.F10[mi](mi(4))
		y := x
		fmt.Println(20, y.Sum(), is[*lib.G5[mi]](y), is[lib.G5[mi]](y), is[lib.G5[mi]](x))
	}
	{
		var x lib.G5[*mp] = lib.F10(&mp{5})
		fmt.Println(21, is[lib.G5[*mp]](x))
	}
	{
		x := lib.F10(&mp{5})
		y := x
		fmt.Println(21, y.Sum(), is[*lib.G5[*mp]](y), is[lib.G5[*mp]](y), is[lib.G5[*mp]](x))
	}
	{
		var f func(*mp) lib.G5[*mp] = lib.F10[*mp]
		fmt.Println(21, is[lib.G5[*mp]](f(&mp{5})))
	}
	switch v := any(lib.F10(&mp{5})).(type) {
	case lib.G5[*mp]:
		fmt.Println(21, "own")
		_ = v
	default:
		fmt.Println(21, "default")
	}
	{
		var x func() *lib.G3[mi] = lib.F11(mi(4))
		fmt.Println(22, is[func() *lib.G3[mi]](x))
	}
	{
		x := lib.F11(mi(4))
		y := x()
		fmt.Println(22, y.Sum(), is[*lib.G3[mi]](y), is[lib.G3[mi]](y), is[func() *lib.G3[mi]](x))
	}
	{
		var x func() *lib.G3[*mp] = lib.F11(&mp{5})
		fmt.Println(23, is[func() *lib.G3[*mp]](x))
	}
	{
		x := lib.F11(&mp{5})
		y := x()
		fmt.Println(23, y.Sum(), is[*lib.G3[*mp]](y), is[lib.G3[*mp]](y), is[func() *lib.G3[*mp]](x))
	}
	{
		var f func(*mp) func() *lib.G3[*mp] = lib.F11[*mp]
		fmt.Println(23, is[func() *lib.G3[*mp]](f(&mp{5})))
	}
	switch v := any(lib.F11(&mp{5})).(type) {
	case func() *lib.G3[*mp]:
		fmt.Println(23, "own")
		_ = v
	default:
		fmt.Println(23, "default")
	}
	{
		var x func() *lib.G3[lib.Val] = lib.F11(lib.NewVal(6))
		fmt.Println(24, is[func() *lib.G3[lib.Val]](x))
	}
	{
		x := lib.F11(lib.NewVal(6))
		y := x()
		fmt.Println(24, y.Sum(), is[*lib.G3[lib.Val]](y), is[lib.G3[lib.Val]](y), is[func() *lib.G3[lib.Val]](x))
	}
	switch v := any(lib.F11(lib.NewVal(6))).(type) {
	case func() *lib.G3[*lib.Ptr]:
		fmt.Println(24, "other")
	case func() *lib.G3[lib.Val]:
		fmt.Println(24, "own")
		_ = v
	default:
		fmt.Println(24, "default")
	}
	{
		var x func() *lib.G3[*lib.Ptr] = lib.F11(lib.NewPtr(7))
		fmt.Println(25, is[func() *lib.G3[*lib.Ptr]](x))
	}
	{
		x := lib.F11(lib.NewPtr(7))
		y := x()
		fmt.Println(25, y.Sum(), is[*lib.G3[*lib.Ptr]](y), is[lib.G3[*lib.Ptr]](y), is[func() *lib.G3[*lib.Ptr]](x))
	}
	switch v := any(lib.F11(lib.NewPtr(7))).(type) {
	case func() *lib.G3[*lib.Ptr]:
		fmt.Println(25, "own")
		_ = v
	default:
		fmt.Println(25, "default")
	}
	{
		var i any = lib.F12(mv{3})
		x, ok := i.(*lib.G2[mv])
		fmt.Println(26, ok, x.Sum())
	}
	{
		var i any = lib.F12[*mp](&mp{5})
		x, ok := i.(*lib.G2[*mp])
		fmt.Println(27, ok, x.Sum())
	}
	{
		var x []lib.G0[mv] = lib.F13(mv{3})
		fmt.Println(28, is[[]lib.G0[mv]](x))
	}
	{
		x := lib.F13(mv{3})
		y := x[0]
		fmt.Println(28, y.Sum(), is[*lib.G0[mv]](y), is[lib.G0[mv]](y), is[[]lib.G0[mv]](x))
	}
	{
		var x []lib.G0[*mp] = lib.F13(&mp{5})
		fmt.Println(29, is[[]lib.G0[*mp]](x))
	}
	{
		x := lib.F13(&mp{5})
		y := x[0]
		fmt.Println(29, y.Sum(), is[*lib.G0[*mp]](y), is[lib.G0[*mp]](y), is[[]lib.G0[*mp]](x))
	}
	{
		var i any = lib.F14(mi(4))
		x, ok := i.(*lib.G3[mi])
		fmt.Println(30, ok, x.Sum())
	}
	{
		var i any = lib.F14[*mp](&mp{5})
		x, ok := i.(*lib.G3[*mp])
		fmt.Println(31, ok, x.Sum())
	}
	{
		var i any = lib.F14(lib.NewVal(6))
		x, ok := i.(*lib.G3[lib.Val])
		fmt.Println(32, ok, x.Sum())
	}
}

func p80() {
	{
		var x lib.G3[mv] = lib.F15[mv](mv{3})
		fmt.Println(33, is[lib.G3[mv]](x))
	}
	{
		x := lib.F15[mv](mv{3})
		y := x
		fmt.Println(33, y.Sum(), is[*lib.G3[mv]](y), is[lib.G3[mv]](y), is[lib.G3[mv]](x))
	}
	{
		var x lib.G3[mi] = lib.F15[mi](mi(4))
		fmt.Println(34, is[lib.G3[mi]](x))
	}
	{
		x := lib.F15[mi](mi(4))
		y := x
		fmt.Println(34, y.Sum(), is[*lib.G3[mi]](y), is[lib.G3[mi]](y), is[lib.G3[mi]](x))
	}
	{
		var x lib.G3[*mp] = lib.F15(&mp{5})
		fmt.Println(35, is[lib.G3[*mp]](x))
	}
	{
		x := lib.F15(&mp{5})
		y := x
		fmt.Println(35, y.Sum(), is[*lib.G3[*mp]](y), is[lib.G3[*mp]](y), is[lib.G3[*mp]](x))
	}
	{
		var f func(*mp) lib.G3[*mp] = lib.F15[*mp]
		fmt.Println(35, is[lib.G3[*mp]](f(&mp{5})))
	}
	{
		var x lib.G3[*lib.Ptr] = lib.F15(lib.NewPtr(7))
		fmt.Println(36, is[lib.G3[*lib.Ptr]](x))
	}
	{
		x := lib.F15(lib.NewPtr(7))
		y := x
		fmt.Println(36, y.Sum(), is[*lib.G3[*lib.Ptr]](y), is[lib.G3[*lib.Ptr]](y), is[lib.G3[*lib.Ptr]](x))
	}
	{
		var x map[string]*lib.G7[*lib.Ptr] = lib.F16(lib.NewPtr(7))
		fmt.Println(37, is[map[string]*lib.G7[*lib.Ptr]](x))
	}
	{
		x := lib.F16(lib.NewPtr(7))
		y := x["k"]
		fmt.Println(37, y.Sum(), is[*lib.G7[*lib.Ptr]](y), is[lib.G7[*lib.Ptr]](y), is[map[string]*lib.G7[*lib.Ptr]](x))
	}
	switch v := any(lib.F16(lib.NewPtr(7))).(type) {
	case map[string]*lib.G7[lib.Val]:
		fmt.Println(37, "other")
	case map[string]*lib.G7[*lib.Ptr]:
		fmt.Println(37, "own")
		_ = v
	default:
		fmt.Println(37, "default")
	}
	{
		var x map[string]*lib.G7[mi] = lib.F17(mi(4))
		fmt.Println(38, is[map[string]*lib.G7[mi]](x))
	}
	{
		x := lib.F17(mi(4))
		y := x["k"]
		fmt.Println(38, y.Sum(), is[*lib.G7[mi]](y), is[lib.G7[mi]](y), is[map[string]*lib.G7[mi]](x))
	}
	switch v := any(lib.F17(mi(4))).(type) {
	case map[string]*lib.G7[mi]:
		fmt.Println(38, "own")
		_ = v
	default:
		fmt.Println(38, "default")
	}
	{
		var x map[string]*lib.G7[*mp] = lib.F17(&mp{5})
		fmt.Println(39, is[map[string]*lib.G7[*mp]](x))
	}
	{
		x := lib.F17(&mp{5})
		y := x["k"]
		fmt.Println(39, y.Sum(), is[*lib.G7[*mp]](y), is[lib.G7[*mp]](y), is[map[string]*lib.G7[*mp]](x))
	}
	{
		var f func(*mp) map[string]*lib.G7[*mp] = lib.F17[*mp]
		fmt.Println(39, is[map[string]*lib.G7[*mp]](f(&mp{5})))
	}
	{
		var x map[string]*lib.G7[*lib.Ptr] = lib.F17(lib.NewPtr(7))
		fmt.Println(40, is[map[string]*lib.G7[*lib.Ptr]](x))
	}
	{
		x := lib.F17(lib.NewPtr(7))
		y := x["k"]
		fmt.Println(40, y.Sum(), is[*lib.G7[*lib.Ptr]](y), is[lib.G7[*lib.Ptr]](y), is[map[string]*lib.G7[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) map[string]*lib.G7[*lib.Ptr] = lib.F17[*lib.Ptr]
		fmt.Println(40, is[map[string]*lib.G7[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var x func() *lib.G3[*mp] = lib.F18[*mp](&mp{5})
		fmt.Println(41, is[func() *lib.G3[*mp]](x))
	}
	{
		x := lib.F18[*mp](&mp{5})
		y := x()
		fmt.Println(41, y.Sum(), is[*lib.G3[*mp]](y), is[lib.G3[*mp]](y), is[func() *lib.G3[*mp]](x))
	}
	{
		var x map[string]*lib.G1[mv] = lib.F19[mv](mv{3})
		fmt.Println(42, is[map[string]*lib.G1[mv]](x))
	}
	{
		x := lib.F19[mv](mv{3})
		y := x["k"]
		fmt.Println(42, y.Sum(), is[*lib.G1[mv]](y), is[lib.G1[mv]](y), is[map[string]*lib.G1[mv]](x))
	}
	switch v := any(lib.F19[mv](mv{3})).(type) {
	case map[string]*lib.G1[mi]:
		fmt.Println(42, "other")
	case map[string]*lib.G1[mv]:
		fmt.Println(42, "own")
		_ = v
	default:
		fmt.Println(42, "default")
	}
	{
		var x map[string]*lib.G1[mi] = lib.F19[mi](mi(4))
		fmt.Println(43, is[map[string]*lib.G1[mi]](x))
	}
	{
		x := lib.F19[mi](mi(4))
		y := x["k"]
		fmt.Println(43, y.Sum(), is[*lib.G1[mi]](y), is[lib.G1[mi]](y), is[map[string]*lib.G1[mi]](x))
	}
	{
		var f func(mi) map[string]*lib.G1[mi] = lib.F19[mi]
		fmt.Println(43, is[map[string]*lib.G1[mi]](f(mi(4))))
	}
	{
		var x map[string]*lib.G1[*lib.Ptr] = lib.F19[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(44, is[map[string]*lib.G1[*lib.Ptr]](x))
	}
	{
		x := lib.F19[*lib.Ptr](lib.NewPtr(7))
		y := x["k"]
		fmt.Println(44, y.Sum(), is[*lib.G1[*lib.Ptr]](y), is[lib.G1[*lib.Ptr]](y), is[map[string]*lib.G1[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) map[string]*lib.G1[*lib.Ptr] = lib.F19[*lib.Ptr]
		fmt.Println(44, is[map[string]*lib.G1[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var x *lib.G0[mv] = lib.F20(mv{3})
		fmt.Println(45, is[*lib.G0[mv]](x))
	}
	{
		x := lib.F20(mv{3})
		y := x
		fmt.Println(45, y.Sum(), is[*lib.G0[mv]](y), is[lib.G0[mv]](y), is[*lib.G0[mv]](x))
	}
	{
		var x *lib.G0[*mp] = lib.F20[*mp](&mp{5})
		fmt.Println(46, is[*lib.G0[*mp]](x))
	}
	{
		x := lib.F20[*mp](&mp{5})
		y := x
		fmt.Println(46, y.Sum(), is[*lib.G0[*mp]](y), is[lib.G0[*mp]](y), is[*lib.G0[*mp]](x))
	}
	{
		var x *lib.G0[lib.Val] = lib.F20[lib.Val](lib.NewVal(6))
		fmt.Println(47, is[*lib.G0[lib.Val]](x))
	}
	{
		x := lib.F20[lib.Val](lib.NewVal(6))
		y := x
		fmt.Println(47, y.Sum(), is[*lib.G0[lib.Val]](y), is[lib.G0[lib.Val]](y), is[*lib.G0[lib.Val]](x))
	}
	switch v := any(lib.F20[lib.Val](lib.NewVal(6))).(type) {
	case *lib.G0[lib.Val]:
		fmt.Println(47, "own")
		_ = v
	default:
		fmt.Println(47, "default")
	}
	{
		var i any = lib.F21[mv](mv{3})
		x, ok := i.(*lib.G1[mv])
		fmt.Println(48, ok, x.Sum())
	}
}

func p120() {
	{
		var i any = lib.F21(mi(4))
		x, ok := i.(*lib.G1[mi])
		fmt.Println(49, ok, x.Sum())
	}
	{
		var i any = lib.F21(lib.NewVal(6))
		x, ok := i.(*lib.G1[lib.Val])
		fmt.Println(50, ok, x.Sum())
	}
	{
		var i any = lib.F21(lib.NewPtr(7))
		x, ok := i.(*lib.G1[*lib.Ptr])
		fmt.Println(51, ok, x.Sum())
	}
	{
		var x map[string]*lib.G0[mv] = lib.F23(mv{3})
		fmt.Println(52, is[map[string]*lib.G0[mv]](x))
	}
	{
		x := lib.F23(mv{3})
		y := x["k"]
		fmt.Println(52, y.Sum(), is[*lib.G0[mv]](y), is[lib.G0[mv]](y), is[map[string]*lib.G0[mv]](x))
	}
	{
		var f func(mv) map[string]*lib.G0[mv] = lib.F23[mv]
		fmt.Println(52, is[map[string]*lib.G0[mv]](f(mv{3})))
	}
	switch v := any(lib.F23(mv{3})).(type) {
	case map[string]*lib.G0[*lib.Ptr]:
		fmt.Println(52, "other")
	case map[string]*lib.G0[mv]:
		fmt.Println(52, "own")
		_ = v
	default:
		fmt.Println(52, "default")
	}
	{
		var x map[string]*lib.G0[*mp] = lib.F23[*mp](&mp{5})
		fmt.Println(53, is[map[string]*lib.G0[*mp]](x))
	}
	{
		x := lib.F23[*mp](&mp{5})
		y := x["k"]
		fmt.Println(53, y.Sum(), is[*lib.G0[*mp]](y), is[lib.G0[*mp]](y), is[map[string]*lib.G0[*mp]](x))
	}
	{
		var f func(*mp) map[string]*lib.G0[*mp] = lib.F23[*mp]
		fmt.Println(53, is[map[string]*lib.G0[*mp]](f(&mp{5})))
	}
	{
		var x map[string]*lib.G0[lib.Val] = lib.F23[lib.Val](lib.NewVal(6))
		fmt.Println(54, is[map[string]*lib.G0[lib.Val]](x))
	}
	{
		x := lib.F23[lib.Val](lib.NewVal(6))
		y := x["k"]
		fmt.Println(54, y.Sum(), is[*lib.G0[lib.Val]](y), is[lib.G0[lib.Val]](y), is[map[string]*lib.G0[lib.Val]](x))
	}
	{
		var x map[string]*lib.G0[*lib.Ptr] = lib.F23[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(55, is[map[string]*lib.G0[*lib.Ptr]](x))
	}
	{
		x := lib.F23[*lib.Ptr](lib.NewPtr(7))
		y := x["k"]
		fmt.Println(55, y.Sum(), is[*lib.G0[*lib.Ptr]](y), is[lib.G0[*lib.Ptr]](y), is[map[string]*lib.G0[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) map[string]*lib.G0[*lib.Ptr] = lib.F23[*lib.Ptr]
		fmt.Println(55, is[map[string]*lib.G0[*lib.Ptr]](f(lib.NewPtr(7))))
	}
}

func main() {
	p0()
	p40()
	p80()
	p120()
}

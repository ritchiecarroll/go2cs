package main

import (
	"fmt"

	"example.com/hn2/lib"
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
		var x *lib.G7[mv] = lib.F0[mv](mv{3})
		fmt.Println(1, is[*lib.G7[mv]](x))
	}
	{
		x := lib.F0[mv](mv{3})
		y := x
		fmt.Println(1, y.Sum(), is[*lib.G7[mv]](y), is[lib.G7[mv]](y), is[*lib.G7[mv]](x))
	}
	{
		var f func(mv) *lib.G7[mv] = lib.F0[mv]
		fmt.Println(1, is[*lib.G7[mv]](f(mv{3})))
	}
	{
		var x *lib.G7[mi] = lib.F0[mi](mi(4))
		fmt.Println(2, is[*lib.G7[mi]](x))
	}
	{
		x := lib.F0[mi](mi(4))
		y := x
		fmt.Println(2, y.Sum(), is[*lib.G7[mi]](y), is[lib.G7[mi]](y), is[*lib.G7[mi]](x))
	}
	{
		var x *lib.G7[*mp] = lib.F0(&mp{5})
		fmt.Println(3, is[*lib.G7[*mp]](x))
	}
	{
		x := lib.F0(&mp{5})
		y := x
		fmt.Println(3, y.Sum(), is[*lib.G7[*mp]](y), is[lib.G7[*mp]](y), is[*lib.G7[*mp]](x))
	}
	{
		var f func(*mp) *lib.G7[*mp] = lib.F0[*mp]
		fmt.Println(3, is[*lib.G7[*mp]](f(&mp{5})))
	}
	{
		var x *lib.G7[lib.J1] = lib.F0[lib.J1](lib.J1(mv{8}))
		fmt.Println(4, is[*lib.G7[lib.J1]](x))
	}
	{
		x := lib.F0[lib.J1](lib.J1(mv{8}))
		y := x
		fmt.Println(4, y.Sum(), is[*lib.G7[lib.J1]](y), is[lib.G7[lib.J1]](y), is[*lib.G7[lib.J1]](x))
	}
	{
		var x []lib.G9[mi] = lib.F1(mi(4))
		fmt.Println(5, is[[]lib.G9[mi]](x))
	}
	{
		x := lib.F1(mi(4))
		y := x[0]
		fmt.Println(5, y.Sum(), is[*lib.G9[mi]](y), is[lib.G9[mi]](y), is[[]lib.G9[mi]](x))
	}
	switch v := any(lib.F1(mi(4))).(type) {
	case []lib.G9[*mp]:
		fmt.Println(5, "other")
	case []lib.G9[mi]:
		fmt.Println(5, "own")
		_ = v
	default:
		fmt.Println(5, "default")
	}
	{
		var x []lib.G9[*mp] = lib.F1[*mp](&mp{5})
		fmt.Println(6, is[[]lib.G9[*mp]](x))
	}
	{
		x := lib.F1[*mp](&mp{5})
		y := x[0]
		fmt.Println(6, y.Sum(), is[*lib.G9[*mp]](y), is[lib.G9[*mp]](y), is[[]lib.G9[*mp]](x))
	}
	switch v := any(lib.F1[*mp](&mp{5})).(type) {
	case []lib.G9[*mp]:
		fmt.Println(6, "own")
		_ = v
	default:
		fmt.Println(6, "default")
	}
	{
		var x []lib.G9[*lib.Ptr] = lib.F1[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(7, is[[]lib.G9[*lib.Ptr]](x))
	}
	{
		x := lib.F1[*lib.Ptr](lib.NewPtr(7))
		y := x[0]
		fmt.Println(7, y.Sum(), is[*lib.G9[*lib.Ptr]](y), is[lib.G9[*lib.Ptr]](y), is[[]lib.G9[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) []lib.G9[*lib.Ptr] = lib.F1[*lib.Ptr]
		fmt.Println(7, is[[]lib.G9[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	switch v := any(lib.F1[*lib.Ptr](lib.NewPtr(7))).(type) {
	case []lib.G9[*lib.Ptr]:
		fmt.Println(7, "own")
		_ = v
	default:
		fmt.Println(7, "default")
	}
	{
		var x *lib.G1[mv] = lib.F2[mv](mv{3})
		fmt.Println(8, is[*lib.G1[mv]](x))
	}
	{
		x := lib.F2[mv](mv{3})
		y := x
		fmt.Println(8, y.Sum(), is[*lib.G1[mv]](y), is[lib.G1[mv]](y), is[*lib.G1[mv]](x))
	}
	switch v := any(lib.F2[mv](mv{3})).(type) {
	case *lib.G1[lib.J1]:
		fmt.Println(8, "other")
	case *lib.G1[mv]:
		fmt.Println(8, "own")
		_ = v
	default:
		fmt.Println(8, "default")
	}
	{
		var x *lib.G1[mi] = lib.F2(mi(4))
		fmt.Println(9, is[*lib.G1[mi]](x))
	}
	{
		x := lib.F2(mi(4))
		y := x
		fmt.Println(9, y.Sum(), is[*lib.G1[mi]](y), is[lib.G1[mi]](y), is[*lib.G1[mi]](x))
	}
	{
		var x *lib.G1[*mp] = lib.F2(&mp{5})
		fmt.Println(10, is[*lib.G1[*mp]](x))
	}
	{
		x := lib.F2(&mp{5})
		y := x
		fmt.Println(10, y.Sum(), is[*lib.G1[*mp]](y), is[lib.G1[*mp]](y), is[*lib.G1[*mp]](x))
	}
	{
		var x *lib.G1[lib.Val] = lib.F2(lib.NewVal(6))
		fmt.Println(11, is[*lib.G1[lib.Val]](x))
	}
	{
		x := lib.F2(lib.NewVal(6))
		y := x
		fmt.Println(11, y.Sum(), is[*lib.G1[lib.Val]](y), is[lib.G1[lib.Val]](y), is[*lib.G1[lib.Val]](x))
	}
	switch v := any(lib.F2(lib.NewVal(6))).(type) {
	case *lib.G1[mi]:
		fmt.Println(11, "other")
	case *lib.G1[lib.Val]:
		fmt.Println(11, "own")
		_ = v
	default:
		fmt.Println(11, "default")
	}
	{
		var x *lib.G1[*lib.Ptr] = lib.F2(lib.NewPtr(7))
		fmt.Println(12, is[*lib.G1[*lib.Ptr]](x))
	}
	{
		x := lib.F2(lib.NewPtr(7))
		y := x
		fmt.Println(12, y.Sum(), is[*lib.G1[*lib.Ptr]](y), is[lib.G1[*lib.Ptr]](y), is[*lib.G1[*lib.Ptr]](x))
	}
	{
		var x *lib.G1[lib.J4] = lib.F2[lib.J4](lib.J4(mv{8}))
		fmt.Println(13, is[*lib.G1[lib.J4]](x))
	}
	{
		x := lib.F2[lib.J4](lib.J4(mv{8}))
		y := x
		fmt.Println(13, y.Sum(), is[*lib.G1[lib.J4]](y), is[lib.G1[lib.J4]](y), is[*lib.G1[lib.J4]](x))
	}
	{
		var x lib.G9[mv] = lib.F3(mv{3})
		fmt.Println(14, is[lib.G9[mv]](x))
	}
	{
		x := lib.F3(mv{3})
		y := x
		fmt.Println(14, y.Sum(), is[*lib.G9[mv]](y), is[lib.G9[mv]](y), is[lib.G9[mv]](x))
	}
	{
		var x lib.G9[mi] = lib.F3[mi](mi(4))
		fmt.Println(15, is[lib.G9[mi]](x))
	}
	{
		x := lib.F3[mi](mi(4))
		y := x
		fmt.Println(15, y.Sum(), is[*lib.G9[mi]](y), is[lib.G9[mi]](y), is[lib.G9[mi]](x))
	}
	{
		var f func(mi) lib.G9[mi] = lib.F3[mi]
		fmt.Println(15, is[lib.G9[mi]](f(mi(4))))
	}
	{
		var x lib.G9[lib.Val] = lib.F3[lib.Val](lib.NewVal(6))
		fmt.Println(16, is[lib.G9[lib.Val]](x))
	}
}

func p40() {
	{
		x := lib.F3[lib.Val](lib.NewVal(6))
		y := x
		fmt.Println(16, y.Sum(), is[*lib.G9[lib.Val]](y), is[lib.G9[lib.Val]](y), is[lib.G9[lib.Val]](x))
	}
	switch v := any(lib.F3[lib.Val](lib.NewVal(6))).(type) {
	case lib.G9[mv]:
		fmt.Println(16, "other")
	case lib.G9[lib.Val]:
		fmt.Println(16, "own")
		_ = v
	default:
		fmt.Println(16, "default")
	}
	{
		var x lib.G9[*lib.Ptr] = lib.F3[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(17, is[lib.G9[*lib.Ptr]](x))
	}
	{
		x := lib.F3[*lib.Ptr](lib.NewPtr(7))
		y := x
		fmt.Println(17, y.Sum(), is[*lib.G9[*lib.Ptr]](y), is[lib.G9[*lib.Ptr]](y), is[lib.G9[*lib.Ptr]](x))
	}
	switch v := any(lib.F3[*lib.Ptr](lib.NewPtr(7))).(type) {
	case lib.G9[*mp]:
		fmt.Println(17, "other")
	case lib.G9[*lib.Ptr]:
		fmt.Println(17, "own")
		_ = v
	default:
		fmt.Println(17, "default")
	}
	{
		var x *lib.G9[mv] = lib.F4[mv](mv{3})
		fmt.Println(18, is[*lib.G9[mv]](x))
	}
	{
		x := lib.F4[mv](mv{3})
		y := x
		fmt.Println(18, y.Sum(), is[*lib.G9[mv]](y), is[lib.G9[mv]](y), is[*lib.G9[mv]](x))
	}
	{
		var x *lib.G9[mi] = lib.F4(mi(4))
		fmt.Println(19, is[*lib.G9[mi]](x))
	}
	{
		x := lib.F4(mi(4))
		y := x
		fmt.Println(19, y.Sum(), is[*lib.G9[mi]](y), is[lib.G9[mi]](y), is[*lib.G9[mi]](x))
	}
	{
		var x *lib.G9[lib.Val] = lib.F4(lib.NewVal(6))
		fmt.Println(20, is[*lib.G9[lib.Val]](x))
	}
	{
		x := lib.F4(lib.NewVal(6))
		y := x
		fmt.Println(20, y.Sum(), is[*lib.G9[lib.Val]](y), is[lib.G9[lib.Val]](y), is[*lib.G9[lib.Val]](x))
	}
	{
		var f func(lib.Val) *lib.G9[lib.Val] = lib.F4[lib.Val]
		fmt.Println(20, is[*lib.G9[lib.Val]](f(lib.NewVal(6))))
	}
	{
		var x *lib.G9[lib.Ia] = lib.F4(lib.Ia(mv{8}))
		fmt.Println(21, is[*lib.G9[lib.Ia]](x))
	}
	{
		x := lib.F4(lib.Ia(mv{8}))
		y := x
		fmt.Println(21, y.Sum(), is[*lib.G9[lib.Ia]](y), is[lib.G9[lib.Ia]](y), is[*lib.G9[lib.Ia]](x))
	}
	{
		var f func(lib.Ia) *lib.G9[lib.Ia] = lib.F4[lib.Ia]
		fmt.Println(21, is[*lib.G9[lib.Ia]](f(lib.Ia(mv{8}))))
	}
	{
		var x []lib.G1[mv] = lib.F5(mv{3})
		fmt.Println(22, is[[]lib.G1[mv]](x))
	}
	{
		x := lib.F5(mv{3})
		y := x[0]
		fmt.Println(22, y.Sum(), is[*lib.G1[mv]](y), is[lib.G1[mv]](y), is[[]lib.G1[mv]](x))
	}
	switch v := any(lib.F5(mv{3})).(type) {
	case []lib.G1[*lib.Ptr]:
		fmt.Println(22, "other")
	case []lib.G1[mv]:
		fmt.Println(22, "own")
		_ = v
	default:
		fmt.Println(22, "default")
	}
	{
		var x []lib.G1[mi] = lib.F5(mi(4))
		fmt.Println(23, is[[]lib.G1[mi]](x))
	}
	{
		x := lib.F5(mi(4))
		y := x[0]
		fmt.Println(23, y.Sum(), is[*lib.G1[mi]](y), is[lib.G1[mi]](y), is[[]lib.G1[mi]](x))
	}
	switch v := any(lib.F5(mi(4))).(type) {
	case []lib.G1[mv]:
		fmt.Println(23, "other")
	case []lib.G1[mi]:
		fmt.Println(23, "own")
		_ = v
	default:
		fmt.Println(23, "default")
	}
	{
		var x []lib.G1[*mp] = lib.F5[*mp](&mp{5})
		fmt.Println(24, is[[]lib.G1[*mp]](x))
	}
	{
		x := lib.F5[*mp](&mp{5})
		y := x[0]
		fmt.Println(24, y.Sum(), is[*lib.G1[*mp]](y), is[lib.G1[*mp]](y), is[[]lib.G1[*mp]](x))
	}
	{
		var x []lib.G1[lib.Val] = lib.F5[lib.Val](lib.NewVal(6))
		fmt.Println(25, is[[]lib.G1[lib.Val]](x))
	}
	{
		x := lib.F5[lib.Val](lib.NewVal(6))
		y := x[0]
		fmt.Println(25, y.Sum(), is[*lib.G1[lib.Val]](y), is[lib.G1[lib.Val]](y), is[[]lib.G1[lib.Val]](x))
	}
	switch v := any(lib.F5[lib.Val](lib.NewVal(6))).(type) {
	case []lib.G1[mi]:
		fmt.Println(25, "other")
	case []lib.G1[lib.Val]:
		fmt.Println(25, "own")
		_ = v
	default:
		fmt.Println(25, "default")
	}
	{
		var x chan *lib.G1[mv] = lib.F6[mv](mv{3})
		fmt.Println(26, is[chan *lib.G1[mv]](x))
	}
	{
		x := lib.F6[mv](mv{3})
		y := (<-x)
		fmt.Println(26, y.Sum(), is[*lib.G1[mv]](y), is[lib.G1[mv]](y), is[chan *lib.G1[mv]](x))
	}
	switch v := any(lib.F6[mv](mv{3})).(type) {
	case chan *lib.G1[mv]:
		fmt.Println(26, "own")
		_ = v
	default:
		fmt.Println(26, "default")
	}
	{
		var x chan *lib.G1[*mp] = lib.F6(&mp{5})
		fmt.Println(27, is[chan *lib.G1[*mp]](x))
	}
	{
		x := lib.F6(&mp{5})
		y := (<-x)
		fmt.Println(27, y.Sum(), is[*lib.G1[*mp]](y), is[lib.G1[*mp]](y), is[chan *lib.G1[*mp]](x))
	}
	{
		var f func(*mp) chan *lib.G1[*mp] = lib.F6[*mp]
		fmt.Println(27, is[chan *lib.G1[*mp]](f(&mp{5})))
	}
	{
		var x chan *lib.G1[lib.Val] = lib.F6(lib.NewVal(6))
		fmt.Println(28, is[chan *lib.G1[lib.Val]](x))
	}
	{
		x := lib.F6(lib.NewVal(6))
		y := (<-x)
		fmt.Println(28, y.Sum(), is[*lib.G1[lib.Val]](y), is[lib.G1[lib.Val]](y), is[chan *lib.G1[lib.Val]](x))
	}
	switch v := any(lib.F6(lib.NewVal(6))).(type) {
	case chan *lib.G1[mv]:
		fmt.Println(28, "other")
	case chan *lib.G1[lib.Val]:
		fmt.Println(28, "own")
		_ = v
	default:
		fmt.Println(28, "default")
	}
	{
		var x chan *lib.G1[lib.J4] = lib.F6(lib.J4(mv{8}))
		fmt.Println(29, is[chan *lib.G1[lib.J4]](x))
	}
	{
		x := lib.F6(lib.J4(mv{8}))
		y := (<-x)
		fmt.Println(29, y.Sum(), is[*lib.G1[lib.J4]](y), is[lib.G1[lib.J4]](y), is[chan *lib.G1[lib.J4]](x))
	}
	{
		var f func(lib.J4) chan *lib.G1[lib.J4] = lib.F6[lib.J4]
		fmt.Println(29, is[chan *lib.G1[lib.J4]](f(lib.J4(mv{8}))))
	}
	{
		var x *lib.G8[mv] = lib.F7(mv{3})
		fmt.Println(30, is[*lib.G8[mv]](x))
	}
	{
		x := lib.F7(mv{3})
		y := x
		fmt.Println(30, y.Sum(), is[*lib.G8[mv]](y), is[lib.G8[mv]](y), is[*lib.G8[mv]](x))
	}
}

func p80() {
	{
		var f func(mv) *lib.G8[mv] = lib.F7[mv]
		fmt.Println(30, is[*lib.G8[mv]](f(mv{3})))
	}
	switch v := any(lib.F7(mv{3})).(type) {
	case *lib.G8[lib.Val]:
		fmt.Println(30, "other")
	case *lib.G8[mv]:
		fmt.Println(30, "own")
		_ = v
	default:
		fmt.Println(30, "default")
	}
	{
		var x *lib.G8[mi] = lib.F7[mi](mi(4))
		fmt.Println(31, is[*lib.G8[mi]](x))
	}
	{
		x := lib.F7[mi](mi(4))
		y := x
		fmt.Println(31, y.Sum(), is[*lib.G8[mi]](y), is[lib.G8[mi]](y), is[*lib.G8[mi]](x))
	}
	switch v := any(lib.F7[mi](mi(4))).(type) {
	case *lib.G8[*mp]:
		fmt.Println(31, "other")
	case *lib.G8[mi]:
		fmt.Println(31, "own")
		_ = v
	default:
		fmt.Println(31, "default")
	}
	{
		var x *lib.G8[*mp] = lib.F7(&mp{5})
		fmt.Println(32, is[*lib.G8[*mp]](x))
	}
	{
		x := lib.F7(&mp{5})
		y := x
		fmt.Println(32, y.Sum(), is[*lib.G8[*mp]](y), is[lib.G8[*mp]](y), is[*lib.G8[*mp]](x))
	}
	{
		var x *lib.G8[*lib.Ptr] = lib.F7(lib.NewPtr(7))
		fmt.Println(33, is[*lib.G8[*lib.Ptr]](x))
	}
	{
		x := lib.F7(lib.NewPtr(7))
		y := x
		fmt.Println(33, y.Sum(), is[*lib.G8[*lib.Ptr]](y), is[lib.G8[*lib.Ptr]](y), is[*lib.G8[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) *lib.G8[*lib.Ptr] = lib.F7[*lib.Ptr]
		fmt.Println(33, is[*lib.G8[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var x *lib.G8[lib.J4] = lib.F7(lib.J4(mv{8}))
		fmt.Println(34, is[*lib.G8[lib.J4]](x))
	}
	{
		x := lib.F7(lib.J4(mv{8}))
		y := x
		fmt.Println(34, y.Sum(), is[*lib.G8[lib.J4]](y), is[lib.G8[lib.J4]](y), is[*lib.G8[lib.J4]](x))
	}
	{
		var f func(lib.J4) *lib.G8[lib.J4] = lib.F7[lib.J4]
		fmt.Println(34, is[*lib.G8[lib.J4]](f(lib.J4(mv{8}))))
	}
	switch v := any(lib.F7(lib.J4(mv{8}))).(type) {
	case *lib.G8[mi]:
		fmt.Println(34, "other")
	case *lib.G8[lib.J4]:
		fmt.Println(34, "own")
		_ = v
	default:
		fmt.Println(34, "default")
	}
	{
		x := lib.F8(mv{3})
		fmt.Println(35, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F8[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(36, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F8(lib.J1(mv{8}))
		fmt.Println(37, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F8[lib.J4](lib.J4(mv{8}))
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
		x := lib.F10(&mp{5})
		fmt.Println(41, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F10[lib.Val](lib.NewVal(6))
		fmt.Println(42, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F10(lib.J4(mv{8}))
		fmt.Println(43, fmt.Sprintf("%T", x) != "")
	}
	{
		var x lib.G1[mv] = lib.F11[mv](mv{3})
		fmt.Println(44, is[lib.G1[mv]](x))
	}
	{
		x := lib.F11[mv](mv{3})
		y := x
		fmt.Println(44, y.Sum(), is[*lib.G1[mv]](y), is[lib.G1[mv]](y), is[lib.G1[mv]](x))
	}
	{
		var f func(mv) lib.G1[mv] = lib.F11[mv]
		fmt.Println(44, is[lib.G1[mv]](f(mv{3})))
	}
	switch v := any(lib.F11[mv](mv{3})).(type) {
	case lib.G1[lib.J4]:
		fmt.Println(44, "other")
	case lib.G1[mv]:
		fmt.Println(44, "own")
		_ = v
	default:
		fmt.Println(44, "default")
	}
	{
		var x lib.G1[mi] = lib.F11[mi](mi(4))
		fmt.Println(45, is[lib.G1[mi]](x))
	}
	{
		x := lib.F11[mi](mi(4))
		y := x
		fmt.Println(45, y.Sum(), is[*lib.G1[mi]](y), is[lib.G1[mi]](y), is[lib.G1[mi]](x))
	}
	{
		var f func(mi) lib.G1[mi] = lib.F11[mi]
		fmt.Println(45, is[lib.G1[mi]](f(mi(4))))
	}
	switch v := any(lib.F11[mi](mi(4))).(type) {
	case lib.G1[mv]:
		fmt.Println(45, "other")
	case lib.G1[mi]:
		fmt.Println(45, "own")
		_ = v
	default:
		fmt.Println(45, "default")
	}
	{
		var x lib.G1[lib.Val] = lib.F11(lib.NewVal(6))
		fmt.Println(46, is[lib.G1[lib.Val]](x))
	}
	{
		x := lib.F11(lib.NewVal(6))
		y := x
		fmt.Println(46, y.Sum(), is[*lib.G1[lib.Val]](y), is[lib.G1[lib.Val]](y), is[lib.G1[lib.Val]](x))
	}
	{
		var x lib.G1[lib.J1] = lib.F11(lib.J1(mv{8}))
		fmt.Println(47, is[lib.G1[lib.J1]](x))
	}
	{
		x := lib.F11(lib.J1(mv{8}))
		y := x
		fmt.Println(47, y.Sum(), is[*lib.G1[lib.J1]](y), is[lib.G1[lib.J1]](y), is[lib.G1[lib.J1]](x))
	}
	{
		var f func(lib.J1) lib.G1[lib.J1] = lib.F11[lib.J1]
		fmt.Println(47, is[lib.G1[lib.J1]](f(lib.J1(mv{8}))))
	}
	switch v := any(lib.F11(lib.J1(mv{8}))).(type) {
	case lib.G1[lib.Val]:
		fmt.Println(47, "other")
	case lib.G1[lib.J1]:
		fmt.Println(47, "own")
		_ = v
	default:
		fmt.Println(47, "default")
	}
	{
		var x *lib.G8[mi] = lib.F12[mi](mi(4))
		fmt.Println(48, is[*lib.G8[mi]](x))
	}
	{
		x := lib.F12[mi](mi(4))
		y := x
		fmt.Println(48, y.Sum(), is[*lib.G8[mi]](y), is[lib.G8[mi]](y), is[*lib.G8[mi]](x))
	}
	switch v := any(lib.F12[mi](mi(4))).(type) {
	case *lib.G8[lib.Val]:
		fmt.Println(48, "other")
	case *lib.G8[mi]:
		fmt.Println(48, "own")
		_ = v
	default:
		fmt.Println(48, "default")
	}
}

func p120() {
	{
		var x *lib.G8[lib.Val] = lib.F12(lib.NewVal(6))
		fmt.Println(49, is[*lib.G8[lib.Val]](x))
	}
	{
		x := lib.F12(lib.NewVal(6))
		y := x
		fmt.Println(49, y.Sum(), is[*lib.G8[lib.Val]](y), is[lib.G8[lib.Val]](y), is[*lib.G8[lib.Val]](x))
	}
	{
		var f func(lib.Val) *lib.G8[lib.Val] = lib.F12[lib.Val]
		fmt.Println(49, is[*lib.G8[lib.Val]](f(lib.NewVal(6))))
	}
	{
		var x *lib.G8[lib.J4] = lib.F12(lib.J4(mv{8}))
		fmt.Println(50, is[*lib.G8[lib.J4]](x))
	}
	{
		x := lib.F12(lib.J4(mv{8}))
		y := x
		fmt.Println(50, y.Sum(), is[*lib.G8[lib.J4]](y), is[lib.G8[lib.J4]](y), is[*lib.G8[lib.J4]](x))
	}
	{
		var f func(lib.J4) *lib.G8[lib.J4] = lib.F12[lib.J4]
		fmt.Println(50, is[*lib.G8[lib.J4]](f(lib.J4(mv{8}))))
	}
	switch v := any(lib.F12(lib.J4(mv{8}))).(type) {
	case *lib.G8[lib.J4]:
		fmt.Println(50, "own")
		_ = v
	default:
		fmt.Println(50, "default")
	}
	{
		var x *lib.G7[*lib.Ptr] = lib.F13[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(51, is[*lib.G7[*lib.Ptr]](x))
	}
	{
		x := lib.F13[*lib.Ptr](lib.NewPtr(7))
		y := x
		fmt.Println(51, y.Sum(), is[*lib.G7[*lib.Ptr]](y), is[lib.G7[*lib.Ptr]](y), is[*lib.G7[*lib.Ptr]](x))
	}
	{
		var f func(*lib.Ptr) *lib.G7[*lib.Ptr] = lib.F13[*lib.Ptr]
		fmt.Println(51, is[*lib.G7[*lib.Ptr]](f(lib.NewPtr(7))))
	}
	{
		var x *lib.G7[lib.J1] = lib.F13[lib.J1](lib.J1(mv{8}))
		fmt.Println(52, is[*lib.G7[lib.J1]](x))
	}
	{
		x := lib.F13[lib.J1](lib.J1(mv{8}))
		y := x
		fmt.Println(52, y.Sum(), is[*lib.G7[lib.J1]](y), is[lib.G7[lib.J1]](y), is[*lib.G7[lib.J1]](x))
	}
	switch v := any(lib.F13[lib.J1](lib.J1(mv{8}))).(type) {
	case *lib.G7[*mp]:
		fmt.Println(52, "other")
	case *lib.G7[lib.J1]:
		fmt.Println(52, "own")
		_ = v
	default:
		fmt.Println(52, "default")
	}
	{
		x := lib.F14(mv{3})
		fmt.Println(53, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F14[mi](mi(4))
		fmt.Println(54, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F14[lib.Val](lib.NewVal(6))
		fmt.Println(55, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F14(lib.J4(mv{8}))
		fmt.Println(56, fmt.Sprintf("%T", x) != "")
	}
	{
		var x *lib.G9[mv] = lib.F15[mv](mv{3})
		fmt.Println(57, is[*lib.G9[mv]](x))
	}
	{
		x := lib.F15[mv](mv{3})
		y := x
		fmt.Println(57, y.Sum(), is[*lib.G9[mv]](y), is[lib.G9[mv]](y), is[*lib.G9[mv]](x))
	}
	{
		var f func(mv) *lib.G9[mv] = lib.F15[mv]
		fmt.Println(57, is[*lib.G9[mv]](f(mv{3})))
	}
	{
		var x *lib.G9[mi] = lib.F15(mi(4))
		fmt.Println(58, is[*lib.G9[mi]](x))
	}
	{
		x := lib.F15(mi(4))
		y := x
		fmt.Println(58, y.Sum(), is[*lib.G9[mi]](y), is[lib.G9[mi]](y), is[*lib.G9[mi]](x))
	}
	{
		var x *lib.G9[*mp] = lib.F15[*mp](&mp{5})
		fmt.Println(59, is[*lib.G9[*mp]](x))
	}
	{
		x := lib.F15[*mp](&mp{5})
		y := x
		fmt.Println(59, y.Sum(), is[*lib.G9[*mp]](y), is[lib.G9[*mp]](y), is[*lib.G9[*mp]](x))
	}
	{
		var x *lib.G9[lib.Val] = lib.F15(lib.NewVal(6))
		fmt.Println(60, is[*lib.G9[lib.Val]](x))
	}
	{
		x := lib.F15(lib.NewVal(6))
		y := x
		fmt.Println(60, y.Sum(), is[*lib.G9[lib.Val]](y), is[lib.G9[lib.Val]](y), is[*lib.G9[lib.Val]](x))
	}
	{
		var f func(lib.Val) *lib.G9[lib.Val] = lib.F15[lib.Val]
		fmt.Println(60, is[*lib.G9[lib.Val]](f(lib.NewVal(6))))
	}
	{
		var x *lib.G9[lib.Ia] = lib.F15[lib.Ia](lib.Ia(mv{8}))
		fmt.Println(61, is[*lib.G9[lib.Ia]](x))
	}
	{
		x := lib.F15[lib.Ia](lib.Ia(mv{8}))
		y := x
		fmt.Println(61, y.Sum(), is[*lib.G9[lib.Ia]](y), is[lib.G9[lib.Ia]](y), is[*lib.G9[lib.Ia]](x))
	}
	switch v := any(lib.F15[lib.Ia](lib.Ia(mv{8}))).(type) {
	case *lib.G9[lib.Ia]:
		fmt.Println(61, "own")
		_ = v
	default:
		fmt.Println(61, "default")
	}
	{
		var x *lib.G7[mv] = lib.F16[mv](mv{3})
		fmt.Println(62, is[*lib.G7[mv]](x))
	}
	{
		x := lib.F16[mv](mv{3})
		y := x
		fmt.Println(62, y.Sum(), is[*lib.G7[mv]](y), is[lib.G7[mv]](y), is[*lib.G7[mv]](x))
	}
	{
		var f func(mv) *lib.G7[mv] = lib.F16[mv]
		fmt.Println(62, is[*lib.G7[mv]](f(mv{3})))
	}
	{
		var x *lib.G7[*lib.Ptr] = lib.F16(lib.NewPtr(7))
		fmt.Println(63, is[*lib.G7[*lib.Ptr]](x))
	}
	{
		x := lib.F16(lib.NewPtr(7))
		y := x
		fmt.Println(63, y.Sum(), is[*lib.G7[*lib.Ptr]](y), is[lib.G7[*lib.Ptr]](y), is[*lib.G7[*lib.Ptr]](x))
	}
	{
		var x *lib.G7[lib.J1] = lib.F16(lib.J1(mv{8}))
		fmt.Println(64, is[*lib.G7[lib.J1]](x))
	}
	{
		x := lib.F16(lib.J1(mv{8}))
		y := x
		fmt.Println(64, y.Sum(), is[*lib.G7[lib.J1]](y), is[lib.G7[lib.J1]](y), is[*lib.G7[lib.J1]](x))
	}
	{
		var f func(lib.J1) *lib.G7[lib.J1] = lib.F16[lib.J1]
		fmt.Println(64, is[*lib.G7[lib.J1]](f(lib.J1(mv{8}))))
	}
	switch v := any(lib.F16(lib.J1(mv{8}))).(type) {
	case *lib.G7[*lib.Ptr]:
		fmt.Println(64, "other")
	case *lib.G7[lib.J1]:
		fmt.Println(64, "own")
		_ = v
	default:
		fmt.Println(64, "default")
	}
	{
		var x *lib.G7[mv] = lib.F17(mv{3})
		fmt.Println(65, is[*lib.G7[mv]](x))
	}
}

func p160() {
	{
		x := lib.F17(mv{3})
		y := x
		fmt.Println(65, y.Sum(), is[*lib.G7[mv]](y), is[lib.G7[mv]](y), is[*lib.G7[mv]](x))
	}
	{
		var f func(mv) *lib.G7[mv] = lib.F17[mv]
		fmt.Println(65, is[*lib.G7[mv]](f(mv{3})))
	}
	{
		var x *lib.G7[mi] = lib.F17(mi(4))
		fmt.Println(66, is[*lib.G7[mi]](x))
	}
	{
		x := lib.F17(mi(4))
		y := x
		fmt.Println(66, y.Sum(), is[*lib.G7[mi]](y), is[lib.G7[mi]](y), is[*lib.G7[mi]](x))
	}
	{
		var x *lib.G7[lib.Val] = lib.F17(lib.NewVal(6))
		fmt.Println(67, is[*lib.G7[lib.Val]](x))
	}
	{
		x := lib.F17(lib.NewVal(6))
		y := x
		fmt.Println(67, y.Sum(), is[*lib.G7[lib.Val]](y), is[lib.G7[lib.Val]](y), is[*lib.G7[lib.Val]](x))
	}
	{
		var f func(lib.Val) *lib.G7[lib.Val] = lib.F17[lib.Val]
		fmt.Println(67, is[*lib.G7[lib.Val]](f(lib.NewVal(6))))
	}
	switch v := any(lib.F17(lib.NewVal(6))).(type) {
	case *lib.G7[lib.J1]:
		fmt.Println(67, "other")
	case *lib.G7[lib.Val]:
		fmt.Println(67, "own")
		_ = v
	default:
		fmt.Println(67, "default")
	}
	{
		var x *lib.G7[*lib.Ptr] = lib.F17[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(68, is[*lib.G7[*lib.Ptr]](x))
	}
	{
		x := lib.F17[*lib.Ptr](lib.NewPtr(7))
		y := x
		fmt.Println(68, y.Sum(), is[*lib.G7[*lib.Ptr]](y), is[lib.G7[*lib.Ptr]](y), is[*lib.G7[*lib.Ptr]](x))
	}
	switch v := any(lib.F17[*lib.Ptr](lib.NewPtr(7))).(type) {
	case *lib.G7[mi]:
		fmt.Println(68, "other")
	case *lib.G7[*lib.Ptr]:
		fmt.Println(68, "own")
		_ = v
	default:
		fmt.Println(68, "default")
	}
	{
		var x *lib.G7[lib.J1] = lib.F17[lib.J1](lib.J1(mv{8}))
		fmt.Println(69, is[*lib.G7[lib.J1]](x))
	}
	{
		x := lib.F17[lib.J1](lib.J1(mv{8}))
		y := x
		fmt.Println(69, y.Sum(), is[*lib.G7[lib.J1]](y), is[lib.G7[lib.J1]](y), is[*lib.G7[lib.J1]](x))
	}
	{
		var x map[string]*lib.G1[mi] = lib.F18[mi](mi(4))
		fmt.Println(70, is[map[string]*lib.G1[mi]](x))
	}
	{
		x := lib.F18[mi](mi(4))
		y := x["k"]
		fmt.Println(70, y.Sum(), is[*lib.G1[mi]](y), is[lib.G1[mi]](y), is[map[string]*lib.G1[mi]](x))
	}
	{
		var f func(mi) map[string]*lib.G1[mi] = lib.F18[mi]
		fmt.Println(70, is[map[string]*lib.G1[mi]](f(mi(4))))
	}
	switch v := any(lib.F18[mi](mi(4))).(type) {
	case map[string]*lib.G1[lib.J4]:
		fmt.Println(70, "other")
	case map[string]*lib.G1[mi]:
		fmt.Println(70, "own")
		_ = v
	default:
		fmt.Println(70, "default")
	}
	{
		var i any = lib.F19(lib.NewPtr(7))
		x, ok := i.(*lib.G9[*lib.Ptr])
		fmt.Println(71, ok, x.Sum())
	}
	{
		var x func() *lib.G8[*mp] = lib.F20(&mp{5})
		fmt.Println(72, is[func() *lib.G8[*mp]](x))
	}
	{
		x := lib.F20(&mp{5})
		y := x()
		fmt.Println(72, y.Sum(), is[*lib.G8[*mp]](y), is[lib.G8[*mp]](y), is[func() *lib.G8[*mp]](x))
	}
	{
		var x []lib.G8[*mp] = lib.F21(&mp{5})
		fmt.Println(73, is[[]lib.G8[*mp]](x))
	}
	{
		x := lib.F21(&mp{5})
		y := x[0]
		fmt.Println(73, y.Sum(), is[*lib.G8[*mp]](y), is[lib.G8[*mp]](y), is[[]lib.G8[*mp]](x))
	}
	{
		var x []lib.G8[lib.J4] = lib.F21[lib.J4](lib.J4(mv{8}))
		fmt.Println(74, is[[]lib.G8[lib.J4]](x))
	}
	{
		x := lib.F21[lib.J4](lib.J4(mv{8}))
		y := x[0]
		fmt.Println(74, y.Sum(), is[*lib.G8[lib.J4]](y), is[lib.G8[lib.J4]](y), is[[]lib.G8[lib.J4]](x))
	}
	{
		var f func(lib.J4) []lib.G8[lib.J4] = lib.F21[lib.J4]
		fmt.Println(74, is[[]lib.G8[lib.J4]](f(lib.J4(mv{8}))))
	}
	{
		x := lib.F22[mv](mv{3})
		fmt.Println(75, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F22[*mp](&mp{5})
		fmt.Println(76, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F22[lib.Val](lib.NewVal(6))
		fmt.Println(77, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F23[mv](mv{3})
		fmt.Println(78, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F23(mi(4))
		fmt.Println(79, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F23[*mp](&mp{5})
		fmt.Println(80, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F23[lib.J4](lib.J4(mv{8}))
		fmt.Println(81, fmt.Sprintf("%T", x) != "")
	}
	{
		var x *lib.G9[mv] = lib.F24[mv](mv{3})
		fmt.Println(82, is[*lib.G9[mv]](x))
	}
	{
		x := lib.F24[mv](mv{3})
		y := x
		fmt.Println(82, y.Sum(), is[*lib.G9[mv]](y), is[lib.G9[mv]](y), is[*lib.G9[mv]](x))
	}
	{
		var f func(mv) *lib.G9[mv] = lib.F24[mv]
		fmt.Println(82, is[*lib.G9[mv]](f(mv{3})))
	}
	{
		var x *lib.G9[*mp] = lib.F24(&mp{5})
		fmt.Println(83, is[*lib.G9[*mp]](x))
	}
	{
		x := lib.F24(&mp{5})
		y := x
		fmt.Println(83, y.Sum(), is[*lib.G9[*mp]](y), is[lib.G9[*mp]](y), is[*lib.G9[*mp]](x))
	}
	{
		var x []lib.G7[mv] = lib.F25[mv](mv{3})
		fmt.Println(84, is[[]lib.G7[mv]](x))
	}
	{
		x := lib.F25[mv](mv{3})
		y := x[0]
		fmt.Println(84, y.Sum(), is[*lib.G7[mv]](y), is[lib.G7[mv]](y), is[[]lib.G7[mv]](x))
	}
	switch v := any(lib.F25[mv](mv{3})).(type) {
	case []lib.G7[lib.J4]:
		fmt.Println(84, "other")
	case []lib.G7[mv]:
		fmt.Println(84, "own")
		_ = v
	default:
		fmt.Println(84, "default")
	}
}

func p200() {
	{
		var x []lib.G7[mi] = lib.F25(mi(4))
		fmt.Println(85, is[[]lib.G7[mi]](x))
	}
	{
		x := lib.F25(mi(4))
		y := x[0]
		fmt.Println(85, y.Sum(), is[*lib.G7[mi]](y), is[lib.G7[mi]](y), is[[]lib.G7[mi]](x))
	}
	{
		var x []lib.G7[*mp] = lib.F25(&mp{5})
		fmt.Println(86, is[[]lib.G7[*mp]](x))
	}
	{
		x := lib.F25(&mp{5})
		y := x[0]
		fmt.Println(86, y.Sum(), is[*lib.G7[*mp]](y), is[lib.G7[*mp]](y), is[[]lib.G7[*mp]](x))
	}
	{
		var f func(*mp) []lib.G7[*mp] = lib.F25[*mp]
		fmt.Println(86, is[[]lib.G7[*mp]](f(&mp{5})))
	}
	switch v := any(lib.F25(&mp{5})).(type) {
	case []lib.G7[mv]:
		fmt.Println(86, "other")
	case []lib.G7[*mp]:
		fmt.Println(86, "own")
		_ = v
	default:
		fmt.Println(86, "default")
	}
	{
		var x []lib.G7[*lib.Ptr] = lib.F25[*lib.Ptr](lib.NewPtr(7))
		fmt.Println(87, is[[]lib.G7[*lib.Ptr]](x))
	}
	{
		x := lib.F25[*lib.Ptr](lib.NewPtr(7))
		y := x[0]
		fmt.Println(87, y.Sum(), is[*lib.G7[*lib.Ptr]](y), is[lib.G7[*lib.Ptr]](y), is[[]lib.G7[*lib.Ptr]](x))
	}
	{
		var x chan *lib.G7[mv] = lib.F26(mv{3})
		fmt.Println(88, is[chan *lib.G7[mv]](x))
	}
	{
		x := lib.F26(mv{3})
		y := (<-x)
		fmt.Println(88, y.Sum(), is[*lib.G7[mv]](y), is[lib.G7[mv]](y), is[chan *lib.G7[mv]](x))
	}
	{
		var f func(mv) chan *lib.G7[mv] = lib.F26[mv]
		fmt.Println(88, is[chan *lib.G7[mv]](f(mv{3})))
	}
	{
		var x chan *lib.G7[lib.J1] = lib.F26(lib.J1(mv{8}))
		fmt.Println(89, is[chan *lib.G7[lib.J1]](x))
	}
	{
		x := lib.F26(lib.J1(mv{8}))
		y := (<-x)
		fmt.Println(89, y.Sum(), is[*lib.G7[lib.J1]](y), is[lib.G7[lib.J1]](y), is[chan *lib.G7[lib.J1]](x))
	}
	{
		var x chan *lib.G7[lib.J4] = lib.F26(lib.J4(mv{8}))
		fmt.Println(90, is[chan *lib.G7[lib.J4]](x))
	}
	{
		x := lib.F26(lib.J4(mv{8}))
		y := (<-x)
		fmt.Println(90, y.Sum(), is[*lib.G7[lib.J4]](y), is[lib.G7[lib.J4]](y), is[chan *lib.G7[lib.J4]](x))
	}
	switch v := any(lib.F26(lib.J4(mv{8}))).(type) {
	case chan *lib.G7[lib.J4]:
		fmt.Println(90, "own")
		_ = v
	default:
		fmt.Println(90, "default")
	}
	{
		x := lib.F27[mi](mi(4))
		fmt.Println(91, fmt.Sprintf("%T", x) != "")
	}
	{
		x := lib.F27(&mp{5})
		fmt.Println(92, fmt.Sprintf("%T", x) != "")
	}
	{
		var x *lib.G8[mv] = lib.F28[mv](mv{3})
		fmt.Println(93, is[*lib.G8[mv]](x))
	}
	{
		x := lib.F28[mv](mv{3})
		y := x
		fmt.Println(93, y.Sum(), is[*lib.G8[mv]](y), is[lib.G8[mv]](y), is[*lib.G8[mv]](x))
	}
	{
		var f func(mv) *lib.G8[mv] = lib.F28[mv]
		fmt.Println(93, is[*lib.G8[mv]](f(mv{3})))
	}
	{
		var x *lib.G8[mi] = lib.F28[mi](mi(4))
		fmt.Println(94, is[*lib.G8[mi]](x))
	}
	{
		x := lib.F28[mi](mi(4))
		y := x
		fmt.Println(94, y.Sum(), is[*lib.G8[mi]](y), is[lib.G8[mi]](y), is[*lib.G8[mi]](x))
	}
	{
		var f func(mi) *lib.G8[mi] = lib.F28[mi]
		fmt.Println(94, is[*lib.G8[mi]](f(mi(4))))
	}
	{
		var x *lib.G8[*mp] = lib.F28(&mp{5})
		fmt.Println(95, is[*lib.G8[*mp]](x))
	}
	{
		x := lib.F28(&mp{5})
		y := x
		fmt.Println(95, y.Sum(), is[*lib.G8[*mp]](y), is[lib.G8[*mp]](y), is[*lib.G8[*mp]](x))
	}
	switch v := any(lib.F28(&mp{5})).(type) {
	case *lib.G8[mi]:
		fmt.Println(95, "other")
	case *lib.G8[*mp]:
		fmt.Println(95, "own")
		_ = v
	default:
		fmt.Println(95, "default")
	}
	{
		var x *lib.G8[lib.J4] = lib.F28(lib.J4(mv{8}))
		fmt.Println(96, is[*lib.G8[lib.J4]](x))
	}
	{
		x := lib.F28(lib.J4(mv{8}))
		y := x
		fmt.Println(96, y.Sum(), is[*lib.G8[lib.J4]](y), is[lib.G8[lib.J4]](y), is[*lib.G8[lib.J4]](x))
	}
	switch v := any(lib.F28(lib.J4(mv{8}))).(type) {
	case *lib.G8[mi]:
		fmt.Println(96, "other")
	case *lib.G8[lib.J4]:
		fmt.Println(96, "own")
		_ = v
	default:
		fmt.Println(96, "default")
	}
	{
		var i any = lib.F29(mi(4))
		x, ok := i.(*lib.G7[mi])
		fmt.Println(97, ok, x.Sum())
	}
	{
		var i any = lib.F29(&mp{5})
		x, ok := i.(*lib.G7[*mp])
		fmt.Println(98, ok, x.Sum())
	}
	{
		var i any = lib.F29[lib.J4](lib.J4(mv{8}))
		x, ok := i.(*lib.G7[lib.J4])
		fmt.Println(99, ok, x.Sum())
	}
}

func main() {
	p0()
	p40()
	p80()
	p120()
	p160()
	p200()
}

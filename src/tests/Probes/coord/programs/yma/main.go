package main

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
)

var seen []int

func ptrTo[T any](v T) *T { return &v }

func short(r any) string {
	s := fmt.Sprint(r)
	if i := strings.Index(s, "0x"); i >= 0 {
		s = s[:i]
	}
	return s
}

func same(k, j int, a, b any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(k, j, "== panics", r)
		}
	}()
	if a == b {
		fmt.Println(k, j, "equal")
	}
}

func key(k int, m map[any]int, v any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(k, "key panics", r)
		}
	}()
	m[v]++
	fmt.Println(k, "key", len(m), m[v])
}

func show(k int, v any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(k, "show panics", short(r))
		}
	}()
	t := reflect.TypeOf(v)
	fmt.Printf("%d %T kind %v methods %d comparable %v name %q\n", k, v, t.Kind(), t.NumMethod(), t.Comparable(), t.Name())
	for i := range t.NumMethod() {
		fmt.Println(k, " ", t.Method(i).Name, t.Method(i).Type)
	}
	for _, it := range []reflect.Type{reflect.TypeFor[I0](), reflect.TypeFor[I01](), reflect.TypeFor[error](), reflect.TypeFor[fmt.Stringer](), reflect.TypeFor[IG[int]](), reflect.TypeFor[IP]()} {
		fmt.Print(t.Implements(it), " ")
	}
	fmt.Println()
	if t.Kind() != reflect.Pointer && t.Kind() != reflect.Func && t.Kind() != reflect.Chan && !strings.Contains(fmt.Sprintf("%#v", v), "0x") {
		fmt.Printf("%d %v | %+v | %#v | %s\n", k, v, v, v, short(fmt.Sprintf("%d", v)))
	}
	if e, ok := v.(error); ok {
		w := fmt.Errorf("w: %w", e)
		fmt.Println(k, "err", errors.Is(w, e), errors.Unwrap(w) == e, short(w))
	}
}

type I0 interface{ M0() int }

type I1 interface{ M1() string }

type I2 interface{ M2(a int) int }

type I3 interface{ M3(v ...int) (int, error) }

type IL interface{ Len() int }

type IP interface{ priv() int }

type I4 interface{ M4(p *int) *int }

type ISet interface{ Set(int) }

type I01 interface {
	I0
	I1
}

type I0L interface {
	I0
	IL
}

type I2S interface {
	I2
	fmt.Stringer
}

type IG[E any] interface{ M2(a E) E }

type IES interface {
	error
	fmt.Stringer
}

type T0 float64

func (T0) Len() int { return 1 * 2 }

type T1 []int

type T2 chan int

func (T2) Unwrap() error { return nil }

func (*T2) Error() string { return "E3" }

type T3 bool

func (*T3) Error() string { return "E4" }

type T4 chan int

func (T4) M1() string { return "m5" }

func (T4) M4(p *int) *int { *p += 6; return p }

func (T4) Error() string { return "E7" }

type T5 []byte

func (T5) Set(a int) { seen = append(seen, a+8) }

func (T5) M2(a int) int { return a + 9 }

func (T5) Error() string { return "E10" }

func (*T5) M4(p *int) *int { *p += 11; return p }

type T6[E any] struct{ V E }

func (T6[E]) M3(v ...int) (int, error) { return len(v) + 12, nil }

func (T6[E]) String() string { return "S13" }

func (*T6[E]) M4(p *int) *int { *p += 14; return p }

type T7[E any] [2]E

func (T7[E]) Unwrap() error { return nil }

func (T7[E]) Error() string { return "E16" }

type T8 uint64

func (T8) priv() int { return 17 * 3 }

func (T8) M3(v ...int) (int, error) { return len(v) + 18, nil }

func (T8) Len() int { return 19 * 2 }

type T9 struct{}

func (*T9) Error() string { return "E20" }

func (T9) Set(a int) { seen = append(seen, a+21) }

func (T9) priv() int { return 22 * 3 }

type T10 struct {
	T3
	C int
}

type T11 complex128

func (*T11) Unwrap() error { return nil }

type T12 struct {
	T8
	I2
}

type T13 struct {
	A int
	B string
}

type T14 uint64

func (T14) String() string { return "S24" }

type T15 int

func (T15) String() string { return "S25" }

func (*T15) Unwrap() error { return nil }

type T16 struct {
	T11
}

type T17 struct {
	*T0
	T14
	fmt.Stringer
}

func (T17) M2(a int) int { return a + 27 }

func (*T17) M1() string { return "m28" }

func (*T17) priv() int { return 29 * 3 }

func (*T17) Len() int { return 30 * 2 }

type T18[E any] struct {
	N int
	P *E
}

func (T18[E]) priv() int { return 31 * 3 }

type T19 bool

type T20 []int

func (*T20) Len() int { return 32 * 2 }

type T21[E any] [2]E

func (*T21[E]) Error() string { return "E33" }

func (*T21[E]) M1() string { return "m34" }

type T22 complex128

func (T22) M4(p *int) *int { *p += 35; return p }

func (T22) String() string { return "S36" }

func (T22) M1() string { return "m37" }

type T23 int

func (T23) priv() int { return 38 * 3 }

func (T23) Unwrap() error { return nil }

func asserts(k int, v any) {
	var o []string
	yes := func(n string, ok bool) {
		if ok {
			o = append(o, n)
		}
	}
	{
		_, ok := v.(I0)
		yes("I0", ok)
	}
	{
		_, ok := v.(I1)
		yes("I1", ok)
	}
	{
		_, ok := v.(I2)
		yes("I2", ok)
	}
	{
		_, ok := v.(I3)
		yes("I3", ok)
	}
	{
		_, ok := v.(IL)
		yes("IL", ok)
	}
	{
		_, ok := v.(IP)
		yes("IP", ok)
	}
	{
		_, ok := v.(I4)
		yes("I4", ok)
	}
	{
		_, ok := v.(ISet)
		yes("ISet", ok)
	}
	{
		_, ok := v.(I01)
		yes("I01", ok)
	}
	{
		_, ok := v.(I0L)
		yes("I0L", ok)
	}
	{
		_, ok := v.(I2S)
		yes("I2S", ok)
	}
	{
		_, ok := v.(IG[int])
		yes("IG_int_", ok)
	}
	{
		_, ok := v.(IES)
		yes("IES", ok)
	}
	{
		_, ok := v.(error)
		yes("error", ok)
	}
	{
		_, ok := v.(fmt.Stringer)
		yes("fmt_Stringer", ok)
	}
	{
		_, ok := v.(interface {
			M0() int
			M2(int) int
		})
		yes("interface_M0_int_M2_int_int_", ok)
	}
	{
		_, ok := v.(interface{ Unwrap() error })
		yes("interface_Unwrap_error_", ok)
	}
	{
		_, ok := v.(interface{ M1() string })
		yes("interface_M1_string_", ok)
	}
	{
		_, ok := v.(int)
		yes("int", ok)
	}
	{
		_, ok := v.(string)
		yes("string", ok)
	}
	{
		_, ok := v.([]int)
		yes("_int", ok)
	}
	{
		_, ok := v.(map[string]int)
		yes("map_string_int", ok)
	}
	{
		_, ok := v.([2]int)
		yes("_2_int", ok)
	}
	{
		_, ok := v.(func(int) int)
		yes("func_int_int", ok)
	}
	{
		_, ok := v.(struct {
			A int
			B string
		})
		yes("struct_A_int_B_string_", ok)
	}
	{
		_, ok := v.(float64)
		yes("float64", ok)
	}
	{
		_, ok := v.([]byte)
		yes("_byte", ok)
	}
	{
		_, ok := v.(byte)
		yes("byte", ok)
	}
	{
		_, ok := v.(rune)
		yes("rune", ok)
	}
	{
		_, ok := v.(bool)
		yes("bool", ok)
	}
	{
		_, ok := v.(struct{})
		yes("struct_", ok)
	}
	{
		_, ok := v.(chan int)
		yes("chan_int", ok)
	}
	{
		_, ok := v.(*int)
		yes("_int", ok)
	}
	{
		_, ok := v.([1]any)
		yes("_1_any", ok)
	}
	{
		_, ok := v.(any)
		yes("any", ok)
	}
	fmt.Println(k, "as", o)
}

func calls(k int, v any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(k, "call panics", short(r))
		}
	}()
	n := 5
	if x, ok := v.(I0); ok {
		fmt.Println(k, "call", x.M0())
	}
	if x, ok := v.(I1); ok {
		fmt.Println(k, "call", x.M1())
	}
	if x, ok := v.(I2); ok {
		fmt.Println(k, "call", x.M2(3))
	}
	if x, ok := v.(IL); ok {
		fmt.Println(k, "call", x.Len())
	}
	if x, ok := v.(IP); ok {
		fmt.Println(k, "call", x.priv())
	}
	if x, ok := v.(I01); ok {
		fmt.Println(k, "call", x.M1())
	}
	if x, ok := v.(I0L); ok {
		fmt.Println(k, "call", x.Len())
	}
	if x, ok := v.(I2S); ok {
		fmt.Println(k, "call", x.String())
	}
	if x, ok := v.(IG[int]); ok {
		fmt.Println(k, "call", x.M2(8))
	}
	if x, ok := v.(error); ok {
		fmt.Println(k, "call", x.Error())
	}
	if x, ok := v.(fmt.Stringer); ok {
		fmt.Println(k, "call", x.String())
	}
	if x, ok := v.(interface {
		M0() int
		M2(int) int
	}); ok {
		fmt.Println(k, "call", x.M0()+x.M2(1))
	}
	if x, ok := v.(I4); ok {
		fmt.Println(k, "call", *x.M4(&n))
	}
	if x, ok := v.(I3); ok {
		a, e := x.M3(1, 2)
		fmt.Println(k, "call", a, e)
	}
	if x, ok := v.(ISet); ok {
		x.Set(2)
		fmt.Println(k, "set", seen)
		f := x.Set
		f(4)
		fmt.Println(k, "set", seen)
	}
}

func sw0(k int, v any) {
	switch x := v.(type) {
	case T0, *T23, I0L:
		fmt.Printf("%d sw0 c3 %T\n", k, x)
	case *T14:
		fmt.Printf("%d sw0 c4 %T\n", k, x)
	case T1, *T17:
		fmt.Printf("%d sw0 c6 %T\n", k, x)
	default:
		fmt.Printf("%d sw0 default %T\n", k, x)
	case map[string]int:
		fmt.Printf("%d sw0 c7 %T\n", k, x)
	case nil, struct{}:
		fmt.Printf("%d sw0 c9 %T\n", k, x)
	case *T6[[]int]:
		fmt.Printf("%d sw0 c10 %T\n", k, x)
	case T22, I4, struct {
		A int
		B string
	}:
		fmt.Printf("%d sw0 c13 %T\n", k, x)
	case *T1, *T12:
		fmt.Printf("%d sw0 c15 %T\n", k, x)
	case string:
		fmt.Printf("%d sw0 c16 %T\n", k, x)
	case T6[[]int]:
		fmt.Printf("%d sw0 c17 %T\n", k, x)
	case *T7[T0], chan int, T18[T0]:
		fmt.Printf("%d sw0 c20 %T\n", k, x)
	case *T2, *T8:
		fmt.Printf("%d sw0 c22 %T\n", k, x)
	case rune:
		fmt.Printf("%d sw0 c23 %T\n", k, x)
	case *T20:
		fmt.Printf("%d sw0 c24 %T\n", k, x)
	case IP:
		fmt.Printf("%d sw0 c25 %T\n", k, x)
	case T13:
		fmt.Printf("%d sw0 c26 %T\n", k, x)
	}
}

func sw1(k int, v any) {
	switch x := v.(type) {
	case T11, func(int) int, *T3:
		fmt.Printf("%d sw1 c3 %T\n", k, x)
	default:
		fmt.Printf("%d sw1 default %T\n", k, x)
	case T13, T23, I0L:
		fmt.Printf("%d sw1 c6 %T\n", k, x)
	case IG[int]:
		fmt.Printf("%d sw1 c7 %T\n", k, x)
	case *T2:
		fmt.Printf("%d sw1 c8 %T\n", k, x)
	case T18[T0]:
		fmt.Printf("%d sw1 c9 %T\n", k, x)
	case float64:
		fmt.Printf("%d sw1 c10 %T\n", k, x)
	case T14:
		fmt.Printf("%d sw1 c11 %T\n", k, x)
	case chan int:
		fmt.Printf("%d sw1 c12 %T\n", k, x)
	case [1]any:
		fmt.Printf("%d sw1 c13 %T\n", k, x)
	case fmt.Stringer, I2S, *T16:
		fmt.Printf("%d sw1 c16 %T\n", k, x)
	case *T13, *T18[T0]:
		fmt.Printf("%d sw1 c18 %T\n", k, x)
	case string:
		fmt.Printf("%d sw1 c19 %T\n", k, x)
	case *T7[T0], []int, T6[[]int]:
		fmt.Printf("%d sw1 c22 %T\n", k, x)
	case interface{ Unwrap() error }, *T20, []byte:
		fmt.Printf("%d sw1 c25 %T\n", k, x)
	case interface {
		M0() int
		M2(int) int
	}:
		fmt.Printf("%d sw1 c26 %T\n", k, x)
	}
}

func sw2(k int, v any) {
	switch x := v.(type) {
	default:
		fmt.Printf("%d sw2 default %T\n", k, x)
	case T11:
		fmt.Printf("%d sw2 c1 %T\n", k, x)
	case *T13, T21[*int]:
		fmt.Printf("%d sw2 c3 %T\n", k, x)
	case *T17:
		fmt.Printf("%d sw2 c4 %T\n", k, x)
	case T18[T0]:
		fmt.Printf("%d sw2 c5 %T\n", k, x)
	case *T4:
		fmt.Printf("%d sw2 c6 %T\n", k, x)
	case *T23:
		fmt.Printf("%d sw2 c7 %T\n", k, x)
	case T13, *T21[*int], nil:
		fmt.Printf("%d sw2 c10 %T\n", k, x)
	case rune, float64:
		fmt.Printf("%d sw2 c12 %T\n", k, x)
	case I1:
		fmt.Printf("%d sw2 c13 %T\n", k, x)
	case *T18[T0]:
		fmt.Printf("%d sw2 c14 %T\n", k, x)
	case IG[int], T16:
		fmt.Printf("%d sw2 c16 %T\n", k, x)
	case ISet:
		fmt.Printf("%d sw2 c17 %T\n", k, x)
	case interface {
		M0() int
		M2(int) int
	}:
		fmt.Printf("%d sw2 c18 %T\n", k, x)
	case T6[[]int]:
		fmt.Printf("%d sw2 c19 %T\n", k, x)
	case IL:
		fmt.Printf("%d sw2 c20 %T\n", k, x)
	case *T14, T2:
		fmt.Printf("%d sw2 c22 %T\n", k, x)
	case *T10, string:
		fmt.Printf("%d sw2 c24 %T\n", k, x)
	case map[string]int, *T0:
		fmt.Printf("%d sw2 c26 %T\n", k, x)
	}
}

func sw3(k int, v any) {
	switch x := v.(type) {
	case ISet, float64:
		fmt.Printf("%d sw3 c2 %T\n", k, x)
	case I4:
		fmt.Printf("%d sw3 c3 %T\n", k, x)
	case T9:
		fmt.Printf("%d sw3 c4 %T\n", k, x)
	case T10:
		fmt.Printf("%d sw3 c5 %T\n", k, x)
	case *T2, I01, nil:
		fmt.Printf("%d sw3 c8 %T\n", k, x)
	default:
		fmt.Printf("%d sw3 default %T\n", k, x)
	case *T13:
		fmt.Printf("%d sw3 c9 %T\n", k, x)
	case *T11:
		fmt.Printf("%d sw3 c10 %T\n", k, x)
	case *T1:
		fmt.Printf("%d sw3 c11 %T\n", k, x)
	case struct{}:
		fmt.Printf("%d sw3 c12 %T\n", k, x)
	case interface{ M1() string }:
		fmt.Printf("%d sw3 c13 %T\n", k, x)
	case T5:
		fmt.Printf("%d sw3 c14 %T\n", k, x)
	case T2:
		fmt.Printf("%d sw3 c15 %T\n", k, x)
	case struct {
		A int
		B string
	}:
		fmt.Printf("%d sw3 c16 %T\n", k, x)
	case T20, *T16:
		fmt.Printf("%d sw3 c18 %T\n", k, x)
	case []int:
		fmt.Printf("%d sw3 c19 %T\n", k, x)
	case byte, [1]any, T0:
		fmt.Printf("%d sw3 c22 %T\n", k, x)
	case I2:
		fmt.Printf("%d sw3 c23 %T\n", k, x)
	case *T15:
		fmt.Printf("%d sw3 c24 %T\n", k, x)
	case *T23, *T20:
		fmt.Printf("%d sw3 c26 %T\n", k, x)
	}
}

func sw4(k int, v any) {
	switch x := v.(type) {
	case T1, *T13:
		fmt.Printf("%d sw4 c2 %T\n", k, x)
	case T11, *T9:
		fmt.Printf("%d sw4 c4 %T\n", k, x)
	case T10:
		fmt.Printf("%d sw4 c5 %T\n", k, x)
	default:
		fmt.Printf("%d sw4 default %T\n", k, x)
	case interface {
		M0() int
		M2(int) int
	}:
		fmt.Printf("%d sw4 c6 %T\n", k, x)
	case T0, I3, T12:
		fmt.Printf("%d sw4 c9 %T\n", k, x)
	case *T2:
		fmt.Printf("%d sw4 c10 %T\n", k, x)
	case error:
		fmt.Printf("%d sw4 c11 %T\n", k, x)
	case *T19, interface{ M1() string }, I1:
		fmt.Printf("%d sw4 c14 %T\n", k, x)
	case *T10:
		fmt.Printf("%d sw4 c15 %T\n", k, x)
	case float64:
		fmt.Printf("%d sw4 c16 %T\n", k, x)
	case T20:
		fmt.Printf("%d sw4 c17 %T\n", k, x)
	case *T17:
		fmt.Printf("%d sw4 c18 %T\n", k, x)
	case IG[int]:
		fmt.Printf("%d sw4 c19 %T\n", k, x)
	case []int:
		fmt.Printf("%d sw4 c20 %T\n", k, x)
	case T16:
		fmt.Printf("%d sw4 c21 %T\n", k, x)
	case *T12, *T1, nil:
		fmt.Printf("%d sw4 c24 %T\n", k, x)
	case *T0, *T4:
		fmt.Printf("%d sw4 c26 %T\n", k, x)
	}
}

func sw5(k int, v any) {
	switch x := v.(type) {
	case ISet:
		fmt.Printf("%d sw5 c1 %T\n", k, x)
	case *T23, I01:
		fmt.Printf("%d sw5 c3 %T\n", k, x)
	case *T4:
		fmt.Printf("%d sw5 c4 %T\n", k, x)
	case error:
		fmt.Printf("%d sw5 c5 %T\n", k, x)
	case *T12:
		fmt.Printf("%d sw5 c6 %T\n", k, x)
	default:
		fmt.Printf("%d sw5 default %T\n", k, x)
	case T10, float64:
		fmt.Printf("%d sw5 c8 %T\n", k, x)
	case string:
		fmt.Printf("%d sw5 c9 %T\n", k, x)
	case *T8, T0:
		fmt.Printf("%d sw5 c11 %T\n", k, x)
	case T3, chan int, *T6[[]int]:
		fmt.Printf("%d sw5 c14 %T\n", k, x)
	case *T14:
		fmt.Printf("%d sw5 c15 %T\n", k, x)
	case I3:
		fmt.Printf("%d sw5 c16 %T\n", k, x)
	case I4:
		fmt.Printf("%d sw5 c17 %T\n", k, x)
	case *T16, T5, fmt.Stringer:
		fmt.Printf("%d sw5 c20 %T\n", k, x)
	case IL:
		fmt.Printf("%d sw5 c21 %T\n", k, x)
	case struct {
		A int
		B string
	}, IG[int], I1:
		fmt.Printf("%d sw5 c24 %T\n", k, x)
	case T23:
		fmt.Printf("%d sw5 c25 %T\n", k, x)
	case T8:
		fmt.Printf("%d sw5 c26 %T\n", k, x)
	}
}

func main() {
	var vs []any
	vs = append(vs, T0(1.5))
	vs = append(vs, ptrTo(T0(1.5)))
	vs = append(vs, T1{1, 2})
	vs = append(vs, T1(nil))
	vs = append(vs, T1{})
	vs = append(vs, ptrTo(T1{1, 2}))
	vs = append(vs, T2(nil))
	vs = append(vs, ptrTo(T2(nil)))
	vs = append(vs, T3(true))
	vs = append(vs, ptrTo(T3(true)))
	vs = append(vs, T4(nil))
	vs = append(vs, ptrTo(T4(nil)))
	vs = append(vs, T5("xy"))
	vs = append(vs, T5(nil))
	vs = append(vs, ptrTo(T5("xy")))
	vs = append(vs, T6[[]int]{})
	vs = append(vs, ptrTo(T6[[]int]{}))
	vs = append(vs, T7[T0]{})
	vs = append(vs, ptrTo(T7[T0]{}))
	vs = append(vs, T8(9))
	vs = append(vs, ptrTo(T8(9)))
	vs = append(vs, T9{})
	vs = append(vs, ptrTo(T9{}))
	vs = append(vs, T10{T3: T3(true)})
	vs = append(vs, T10{})
	vs = append(vs, ptrTo(T10{T3: T3(true)}))
	vs = append(vs, T11(1+2i))
	vs = append(vs, ptrTo(T11(1+2i)))
	vs = append(vs, T12{T8: T8(9)})
	vs = append(vs, ptrTo(T12{T8: T8(9)}))
	vs = append(vs, T13{1, "x"})
	vs = append(vs, T13{})
	vs = append(vs, ptrTo(T13{1, "x"}))
	vs = append(vs, T14(9))
	vs = append(vs, ptrTo(T14(9)))
	vs = append(vs, T15(3))
	vs = append(vs, T15(4))
	vs = append(vs, ptrTo(T15(3)))
	vs = append(vs, T16{T11: T11(1 + 2i)})
	vs = append(vs, T16{})
	vs = append(vs, ptrTo(T16{T11: T11(1 + 2i)}))
	vs = append(vs, T17{T0: ptrTo(T0(1.5)), T14: T14(9)})
	vs = append(vs, ptrTo(T17{T0: ptrTo(T0(1.5)), T14: T14(9)}))
	vs = append(vs, (*T17)(nil))
	vs = append(vs, T18[T0]{})
	vs = append(vs, ptrTo(T18[T0]{}))
	vs = append(vs, T19(true))
	vs = append(vs, ptrTo(T19(true)))
	vs = append(vs, T20{1, 2})
	vs = append(vs, T20(nil))
	vs = append(vs, T20{})
	vs = append(vs, ptrTo(T20{1, 2}))
	vs = append(vs, T21[*int]{})
	vs = append(vs, ptrTo(T21[*int]{}))
	vs = append(vs, T22(1+2i))
	vs = append(vs, ptrTo(T22(1+2i)))
	vs = append(vs, T23(3))
	vs = append(vs, T23(4))
	vs = append(vs, ptrTo(T23(3)))
	vs = append(vs, nil, 3, "a", []int{1}, struct {
		A int
		B string
	}{1, "x"}, errors.New("e"))
	m := map[any]int{}
	for k, v := range vs {
		if v != nil {
			show(k, v)
		}
		asserts(k, v)
		calls(k, v)
		sw0(k, v)
		sw1(k, v)
		sw2(k, v)
		sw3(k, v)
		sw4(k, v)
		sw5(k, v)
		key(k, m, v)
		for j, w := range vs {
			if j >= k {
				same(k, j, v, w)
			}
		}
	}
}

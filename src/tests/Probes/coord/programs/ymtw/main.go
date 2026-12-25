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
			park()
			fmt.Println(k, j, "== panics", r)
		}
	}()
	if a == b {
		park()
		fmt.Println(k, j, "equal")
	}
}

func key(k int, m map[any]int, v any) {
	defer func() {
		if r := recover(); r != nil {
			park()
			fmt.Println(k, "key panics", r)
		}
	}()
	m[v]++
	park()
	fmt.Println(k, "key", len(m), m[v])
}

func show(k int, v any) {
	defer func() {
		if r := recover(); r != nil {
			park()
			fmt.Println(k, "show panics", short(r))
		}
	}()
	t := reflect.TypeOf(v)
	fmt.Printf("%d %T kind %v methods %d comparable %v name %q\n", k, v, t.Kind(), t.NumMethod(), t.Comparable(), t.Name())
	for i := range t.NumMethod() {
		park()
		fmt.Println(k, " ", t.Method(i).Name, t.Method(i).Type)
	}
	for _, it := range []reflect.Type{reflect.TypeFor[I0](), reflect.TypeFor[I01](), reflect.TypeFor[error](), reflect.TypeFor[fmt.Stringer](), reflect.TypeFor[IG[int]](), reflect.TypeFor[IP]()} {
		fmt.Print(t.Implements(it), " ")
	}
	park()
	fmt.Println()
	if t.Kind() != reflect.Pointer && t.Kind() != reflect.Func && t.Kind() != reflect.Chan && !strings.Contains(fmt.Sprintf("%#v", v), "0x") {
		fmt.Printf("%d %v | %+v | %#v | %s\n", k, v, v, v, short(fmt.Sprintf("%d", v)))
	}
	if e, ok := v.(error); ok {
		w := fmt.Errorf("w: %w", e)
		park()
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

func (*T0) M2(a int) int { return a + 1 }

func (T0) Error() string { return "E2" }

type T1 func(int) int

func (*T1) Error() string { return "E3" }

type T2 struct {
	A int
	B string
}

func (*T2) String() string { return "S4" }

func (T2) Len() int { return 5 * 2 }

type T3 float64

func (T3) M4(p *int) *int { *p += 6; return p }

func (T3) M3(v ...int) (int, error) { return len(v) + 7, nil }

func (T3) Len() int { return 8 * 2 }

func (*T3) Unwrap() error { return nil }

type T4 struct {
	T0
	*T3
	error
}

type T5 struct{ I any }

func (*T5) String() string { return "S10" }

func (T5) Error() string { return "E11" }

func (*T5) M3(v ...int) (int, error) { return len(v) + 12, nil }

type T6 complex128

func (T6) Len() int { return 13 * 2 }

type T7 struct {
	*T3
	*T1
	I2
}

func (*T7) M0() int { return 14 }

func (T7) Error() string { return "E15" }

func (*T7) M3(v ...int) (int, error) { return len(v) + 16, nil }

func (T7) M2(a int) int { return a + 17 }

type T8 chan int

type T9 float64

func (T9) priv() int { return 18 * 3 }

func (T9) Set(a int) { seen = append(seen, a+19) }

type T10 struct{}

func (T10) M4(p *int) *int { *p += 20; return p }

type T11 struct {
	*T9
	T2
	error
}

type T12 struct {
	p int
	Q []int
}

func (*T12) String() string { return "S21" }

type T13[E any] [2]E

func (T13[E]) M2(a int) int { return a + 22 }

func (T13[E]) Unwrap() error { return nil }

type T14 struct {
	p int
	Q []int
}

func (T14) M3(v ...int) (int, error) { return len(v) + 24, nil }

type T15[E any] func(E)

func (T15[E]) Unwrap() error { return nil }

func (T15[E]) M2(a int) int { return a + 26 }

func (T15[E]) M3(v ...int) (int, error) { return len(v) + 27, nil }

type T16 int

func (*T16) Set(a int) { seen = append(seen, a+28) }

func (T16) Error() string { return "E29" }

type T17 struct {
	T6
	*T9
	C int
}

func (*T17) Unwrap() error { return nil }

type T18 struct {
	*T1
	*T9
	C int
}

type T19 string

func (*T19) priv() int { return 31 * 3 }

func (T19) Len() int { return 32 * 2 }

func (T19) Unwrap() error { return nil }

type T20 uint64

func (T20) Unwrap() error { return nil }

type T21 struct {
	T20
	T14
	C int
}

type T22[E any] func(E)

func (T22[E]) Set(a int) { seen = append(seen, a+35) }

func (T22[E]) priv() int { return 36 * 3 }

func (T22[E]) String() string { return "S37" }

func (*T22[E]) M2(a int) int { return a + 38 }

type T23[E any] struct{ V E }

func (*T23[E]) M2(a int) int { return a + 39 }

func (T23[E]) priv() int { return 40 * 3 }

type T24 float64

func (T24) Unwrap() error { return nil }

type T25 rune

func (*T25) M3(v ...int) (int, error) { return len(v) + 42, nil }

type T26 struct {
	*T20
}

func (*T26) Len() int { return 43 * 2 }

func (T26) M4(p *int) *int { *p += 44; return p }

func (T26) String() string { return "S45" }

type T27 int

func (T27) String() string { return "S46" }

type T28 struct {
	T9
	T27
	C int
}

type T29 []byte

func (T29) Unwrap() error { return nil }

func (T29) Error() string { return "E48" }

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
	park()
	fmt.Println(k, "as", o)
}

func calls(k int, v any) {
	defer func() {
		if r := recover(); r != nil {
			park()
			fmt.Println(k, "call panics", short(r))
		}
	}()
	n := 5
	if x, ok := v.(I0); ok {
		park()
		fmt.Println(k, "call", x.M0())
	}
	if x, ok := v.(I1); ok {
		park()
		fmt.Println(k, "call", x.M1())
	}
	if x, ok := v.(I2); ok {
		park()
		fmt.Println(k, "call", x.M2(3))
	}
	if x, ok := v.(IL); ok {
		fmt.Println(k, "call", x.Len())
	}
	if x, ok := v.(IP); ok {
		park()
		fmt.Println(k, "call", x.priv())
	}
	if x, ok := v.(I01); ok {
		park()
		fmt.Println(k, "call", x.M1())
	}
	if x, ok := v.(I0L); ok {
		park()
		fmt.Println(k, "call", x.Len())
	}
	if x, ok := v.(I2S); ok {
		fmt.Println(k, "call", x.String())
	}
	if x, ok := v.(IG[int]); ok {
		park()
		fmt.Println(k, "call", x.M2(8))
	}
	if x, ok := v.(error); ok {
		park()
		fmt.Println(k, "call", x.Error())
	}
	if x, ok := v.(fmt.Stringer); ok {
		fmt.Println(k, "call", x.String())
	}
	if x, ok := v.(interface {
		M0() int
		M2(int) int
	}); ok {
		park()
		fmt.Println(k, "call", x.M0()+x.M2(1))
	}
	if x, ok := v.(I4); ok {
		fmt.Println(k, "call", *x.M4(&n))
	}
	if x, ok := v.(I3); ok {
		a, e := x.M3(1, 2)
		park()
		fmt.Println(k, "call", a, e)
	}
	if x, ok := v.(ISet); ok {
		x.Set(2)
		park()
		fmt.Println(k, "set", seen)
		f := x.Set
		f(4)
		park()
		fmt.Println(k, "set", seen)
	}
}

func sw0(k int, v any) {
	switch x := v.(type) {
	default:
		fmt.Printf("%d sw0 default %T\n", k, x)
	case IL, T12, T3:
		fmt.Printf("%d sw0 c3 %T\n", k, x)
	case T2:
		fmt.Printf("%d sw0 c4 %T\n", k, x)
	case *T1:
		fmt.Printf("%d sw0 c5 %T\n", k, x)
	case T14, string, T6:
		fmt.Printf("%d sw0 c8 %T\n", k, x)
	case func(int) int:
		fmt.Printf("%d sw0 c9 %T\n", k, x)
	case *T24:
		fmt.Printf("%d sw0 c10 %T\n", k, x)
	case *T9, float64, T5:
		fmt.Printf("%d sw0 c13 %T\n", k, x)
	case T11:
		fmt.Printf("%d sw0 c14 %T\n", k, x)
	case I1, *T3:
		fmt.Printf("%d sw0 c16 %T\n", k, x)
	case *T26:
		fmt.Printf("%d sw0 c17 %T\n", k, x)
	case *T28, int, T13[string]:
		fmt.Printf("%d sw0 c20 %T\n", k, x)
	case *T17:
		fmt.Printf("%d sw0 c21 %T\n", k, x)
	case *T15[string]:
		fmt.Printf("%d sw0 c22 %T\n", k, x)
	case nil, *T13[string]:
		fmt.Printf("%d sw0 c24 %T\n", k, x)
	case T23[T0]:
		fmt.Printf("%d sw0 c25 %T\n", k, x)
	case T9:
		fmt.Printf("%d sw0 c26 %T\n", k, x)
	}
}

func sw1(k int, v any) {
	switch x := v.(type) {
	default:
		fmt.Printf("%d sw1 default %T\n", k, x)
	case *T15[string]:
		fmt.Printf("%d sw1 c1 %T\n", k, x)
	case *T28:
		fmt.Printf("%d sw1 c2 %T\n", k, x)
	case func(int) int:
		fmt.Printf("%d sw1 c3 %T\n", k, x)
	case T2:
		fmt.Printf("%d sw1 c4 %T\n", k, x)
	case *T22[[]int]:
		fmt.Printf("%d sw1 c5 %T\n", k, x)
	case *T21:
		fmt.Printf("%d sw1 c6 %T\n", k, x)
	case *T29:
		fmt.Printf("%d sw1 c7 %T\n", k, x)
	case *T14, *T11:
		fmt.Printf("%d sw1 c9 %T\n", k, x)
	case T18:
		fmt.Printf("%d sw1 c10 %T\n", k, x)
	case fmt.Stringer:
		fmt.Printf("%d sw1 c11 %T\n", k, x)
	case I2S:
		fmt.Printf("%d sw1 c12 %T\n", k, x)
	case I01:
		fmt.Printf("%d sw1 c13 %T\n", k, x)
	case rune:
		fmt.Printf("%d sw1 c14 %T\n", k, x)
	case *T9:
		fmt.Printf("%d sw1 c15 %T\n", k, x)
	case *T5:
		fmt.Printf("%d sw1 c16 %T\n", k, x)
	case T4, *T7:
		fmt.Printf("%d sw1 c18 %T\n", k, x)
	case I2:
		fmt.Printf("%d sw1 c19 %T\n", k, x)
	case [2]int, *T1:
		fmt.Printf("%d sw1 c21 %T\n", k, x)
	case float64:
		fmt.Printf("%d sw1 c22 %T\n", k, x)
	case T3:
		fmt.Printf("%d sw1 c23 %T\n", k, x)
	case IP, T29, *T19:
		fmt.Printf("%d sw1 c26 %T\n", k, x)
	}
}

func sw2(k int, v any) {
	switch x := v.(type) {
	default:
		fmt.Printf("%d sw2 default %T\n", k, x)
	case bool, I1, *T9:
		fmt.Printf("%d sw2 c3 %T\n", k, x)
	case *T23[T0]:
		fmt.Printf("%d sw2 c4 %T\n", k, x)
	case rune:
		fmt.Printf("%d sw2 c5 %T\n", k, x)
	case T17:
		fmt.Printf("%d sw2 c6 %T\n", k, x)
	case T5, *T3, I0:
		fmt.Printf("%d sw2 c9 %T\n", k, x)
	case func(int) int, T13[string]:
		fmt.Printf("%d sw2 c11 %T\n", k, x)
	case []byte, T18:
		fmt.Printf("%d sw2 c13 %T\n", k, x)
	case T8, T29:
		fmt.Printf("%d sw2 c15 %T\n", k, x)
	case T24, struct {
		A int
		B string
	}, I01:
		fmt.Printf("%d sw2 c18 %T\n", k, x)
	case *T24, I4, *T12:
		fmt.Printf("%d sw2 c21 %T\n", k, x)
	case *T4, T20:
		fmt.Printf("%d sw2 c23 %T\n", k, x)
	case *T20:
		fmt.Printf("%d sw2 c24 %T\n", k, x)
	case *T29, T7:
		fmt.Printf("%d sw2 c26 %T\n", k, x)
	}
}

func sw3(k int, v any) {
	switch x := v.(type) {
	default:
		fmt.Printf("%d sw3 default %T\n", k, x)
	case *T26, T21, *T1:
		fmt.Printf("%d sw3 c3 %T\n", k, x)
	case ISet, T17, I01:
		fmt.Printf("%d sw3 c6 %T\n", k, x)
	case IG[int], *T24:
		fmt.Printf("%d sw3 c8 %T\n", k, x)
	case I2S:
		fmt.Printf("%d sw3 c9 %T\n", k, x)
	case T11:
		fmt.Printf("%d sw3 c10 %T\n", k, x)
	case [2]int, T10, *T8:
		fmt.Printf("%d sw3 c13 %T\n", k, x)
	case *T0, IES:
		fmt.Printf("%d sw3 c15 %T\n", k, x)
	case *T29:
		fmt.Printf("%d sw3 c16 %T\n", k, x)
	case *T18:
		fmt.Printf("%d sw3 c17 %T\n", k, x)
	case T16:
		fmt.Printf("%d sw3 c18 %T\n", k, x)
	case *T9:
		fmt.Printf("%d sw3 c19 %T\n", k, x)
	case *T19:
		fmt.Printf("%d sw3 c20 %T\n", k, x)
	case *T4:
		fmt.Printf("%d sw3 c21 %T\n", k, x)
	case T12, []int, *T23[T0]:
		fmt.Printf("%d sw3 c24 %T\n", k, x)
	case *T25, T29:
		fmt.Printf("%d sw3 c26 %T\n", k, x)
	}
}

func sw4(k int, v any) {
	switch x := v.(type) {
	case bool:
		fmt.Printf("%d sw4 c1 %T\n", k, x)
	case string:
		fmt.Printf("%d sw4 c2 %T\n", k, x)
	case *T26:
		fmt.Printf("%d sw4 c3 %T\n", k, x)
	case T27:
		fmt.Printf("%d sw4 c4 %T\n", k, x)
	case rune:
		fmt.Printf("%d sw4 c5 %T\n", k, x)
	default:
		fmt.Printf("%d sw4 default %T\n", k, x)
	case *T21:
		fmt.Printf("%d sw4 c6 %T\n", k, x)
	case interface{ Unwrap() error }:
		fmt.Printf("%d sw4 c7 %T\n", k, x)
	case *T19:
		fmt.Printf("%d sw4 c8 %T\n", k, x)
	case interface{ M1() string }, int:
		fmt.Printf("%d sw4 c10 %T\n", k, x)
	case *T22[[]int], *T7:
		fmt.Printf("%d sw4 c12 %T\n", k, x)
	case T0:
		fmt.Printf("%d sw4 c13 %T\n", k, x)
	case ISet:
		fmt.Printf("%d sw4 c14 %T\n", k, x)
	case *T27:
		fmt.Printf("%d sw4 c15 %T\n", k, x)
	case I0:
		fmt.Printf("%d sw4 c16 %T\n", k, x)
	case *T29:
		fmt.Printf("%d sw4 c17 %T\n", k, x)
	case *T3, *T8:
		fmt.Printf("%d sw4 c19 %T\n", k, x)
	case *T23[T0], T24, T21:
		fmt.Printf("%d sw4 c22 %T\n", k, x)
	case map[string]int:
		fmt.Printf("%d sw4 c23 %T\n", k, x)
	case *T24:
		fmt.Printf("%d sw4 c24 %T\n", k, x)
	case T9:
		fmt.Printf("%d sw4 c25 %T\n", k, x)
	case *T5:
		fmt.Printf("%d sw4 c26 %T\n", k, x)
	}
}

func sw5(k int, v any) {
	switch x := v.(type) {
	case *T25:
		fmt.Printf("%d sw5 c1 %T\n", k, x)
	case T11:
		fmt.Printf("%d sw5 c2 %T\n", k, x)
	case int, T23[T0], T15[string]:
		fmt.Printf("%d sw5 c5 %T\n", k, x)
	case *T10:
		fmt.Printf("%d sw5 c6 %T\n", k, x)
	case T4, *T26:
		fmt.Printf("%d sw5 c8 %T\n", k, x)
	default:
		fmt.Printf("%d sw5 default %T\n", k, x)
	case *T20, T20, struct {
		A int
		B string
	}:
		fmt.Printf("%d sw5 c11 %T\n", k, x)
	case *T1:
		fmt.Printf("%d sw5 c12 %T\n", k, x)
	case *T23[T0], T6, T24:
		fmt.Printf("%d sw5 c15 %T\n", k, x)
	case I0L:
		fmt.Printf("%d sw5 c16 %T\n", k, x)
	case *T17, chan int, *T22[[]int]:
		fmt.Printf("%d sw5 c19 %T\n", k, x)
	case nil:
		fmt.Printf("%d sw5 c20 %T\n", k, x)
	case *T5, T5, *T28:
		fmt.Printf("%d sw5 c23 %T\n", k, x)
	case T2, IP:
		fmt.Printf("%d sw5 c25 %T\n", k, x)
	case I01:
		fmt.Printf("%d sw5 c26 %T\n", k, x)
	}
}

func main2() {
	var vs []any
	vs = append(vs, T0(1.5))
	vs = append(vs, ptrTo(T0(1.5)))
	vs = append(vs, T1(nil))
	vs = append(vs, ptrTo(T1(nil)))
	vs = append(vs, T2{1, "x"})
	vs = append(vs, T2{})
	vs = append(vs, ptrTo(T2{1, "x"}))
	vs = append(vs, T3(1.5))
	vs = append(vs, ptrTo(T3(1.5)))
	vs = append(vs, (*T3)(nil))
	vs = append(vs, T4{T0: T0(1.5), T3: ptrTo(T3(1.5))})
	vs = append(vs, ptrTo(T4{T0: T0(1.5), T3: ptrTo(T3(1.5))}))
	vs = append(vs, T5{1})
	vs = append(vs, T5{[]int{1}})
	vs = append(vs, T5{})
	vs = append(vs, ptrTo(T5{1}))
	vs = append(vs, (*T5)(nil))
	vs = append(vs, T6(1+2i))
	vs = append(vs, ptrTo(T6(1+2i)))
	vs = append(vs, (*T6)(nil))
	vs = append(vs, T7{T3: ptrTo(T3(1.5)), T1: ptrTo(T1(nil))})
	vs = append(vs, ptrTo(T7{T3: ptrTo(T3(1.5)), T1: ptrTo(T1(nil))}))
	vs = append(vs, T8(nil))
	vs = append(vs, ptrTo(T8(nil)))
	vs = append(vs, T9(1.5))
	vs = append(vs, ptrTo(T9(1.5)))
	vs = append(vs, T10{})
	vs = append(vs, ptrTo(T10{}))
	vs = append(vs, (*T10)(nil))
	vs = append(vs, T11{T9: ptrTo(T9(1.5)), T2: T2{1, "x"}})
	vs = append(vs, ptrTo(T11{T9: ptrTo(T9(1.5)), T2: T2{1, "x"}}))
	vs = append(vs, T12{1, nil})
	vs = append(vs, T12{2, []int{3}})
	vs = append(vs, ptrTo(T12{1, nil}))
	vs = append(vs, T13[string]{})
	vs = append(vs, ptrTo(T13[string]{}))
	vs = append(vs, T14{1, nil})
	vs = append(vs, T14{2, []int{3}})
	vs = append(vs, ptrTo(T14{1, nil}))
	vs = append(vs, T15[string](nil))
	vs = append(vs, ptrTo(T15[string](nil)))
	vs = append(vs, T16(3))
	vs = append(vs, T16(4))
	vs = append(vs, ptrTo(T16(3)))
	vs = append(vs, T17{T6: T6(1 + 2i), T9: ptrTo(T9(1.5))})
	vs = append(vs, ptrTo(T17{T6: T6(1 + 2i), T9: ptrTo(T9(1.5))}))
	vs = append(vs, T18{T1: ptrTo(T1(nil)), T9: ptrTo(T9(1.5))})
	vs = append(vs, ptrTo(T18{T1: ptrTo(T1(nil)), T9: ptrTo(T9(1.5))}))
	vs = append(vs, (*T18)(nil))
	vs = append(vs, T19("a"))
	vs = append(vs, T19("b"))
	vs = append(vs, ptrTo(T19("a")))
	vs = append(vs, (*T19)(nil))
	vs = append(vs, T20(9))
	vs = append(vs, ptrTo(T20(9)))
	vs = append(vs, (*T20)(nil))
	vs = append(vs, T21{T20: T20(9), T14: T14{1, nil}})
	vs = append(vs, T21{})
	vs = append(vs, ptrTo(T21{T20: T20(9), T14: T14{1, nil}}))
	vs = append(vs, (*T21)(nil))
	vs = append(vs, T22[[]int](nil))
	vs = append(vs, ptrTo(T22[[]int](nil)))
	vs = append(vs, (*T22[[]int])(nil))
	vs = append(vs, T23[T0]{})
	vs = append(vs, ptrTo(T23[T0]{}))
	vs = append(vs, T24(1.5))
	vs = append(vs, ptrTo(T24(1.5)))
	vs = append(vs, T25(66))
	vs = append(vs, ptrTo(T25(66)))
	vs = append(vs, T26{T20: ptrTo(T20(9))})
	vs = append(vs, ptrTo(T26{T20: ptrTo(T20(9))}))
	vs = append(vs, (*T26)(nil))
	vs = append(vs, T27(3))
	vs = append(vs, T27(4))
	vs = append(vs, ptrTo(T27(3)))
	vs = append(vs, (*T27)(nil))
	vs = append(vs, T28{T9: T9(1.5), T27: T27(3)})
	vs = append(vs, T28{})
	vs = append(vs, ptrTo(T28{T9: T9(1.5), T27: T27(3)}))
	vs = append(vs, (*T28)(nil))
	vs = append(vs, T29("xy"))
	vs = append(vs, T29(nil))
	vs = append(vs, ptrTo(T29("xy")))
	vs = append(vs, (*T29)(nil))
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

var tick = make(chan int)

func init() {
	go func() {
		for i := 0; ; i++ {
			tick <- i
		}
	}()
}

var ready bool

func park() {
	if ready {
		<-tick
	}
}

func main() {
	ready = true
	done := make(chan bool)
	go func() {
		main2()
		done <- true
	}()
	<-done
}

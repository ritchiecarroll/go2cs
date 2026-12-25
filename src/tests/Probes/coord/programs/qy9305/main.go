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

type T0 struct {
	A int
	B string
}

func (T0) M2(a int) int { return a + 1 }

type T1 func(int) int

func (T1) String() string { return "S2" }

type T2 rune

func (T2) Unwrap() error { return nil }

func (T2) M0() int { return 4 }

func (T2) M2(a int) int { return a + 5 }

func (*T2) Set(a int) { seen = append(seen, a+6) }

type T3 [2]int

func (*T3) M2(a int) int { return a + 7 }

func (*T3) M3(v ...int) (int, error) { return len(v) + 8, nil }

func (T3) Set(a int) { seen = append(seen, a+9) }

type T4 struct {
	p int
	Q []int
}

func (*T4) M0() int { return 10 }

type T5 struct {
	A int
	B string
}

func (*T5) Len() int { return 11 * 2 }

func (T5) String() string { return "S12" }

type T6[E any] map[string]E

func (T6[E]) Set(a int) { seen = append(seen, a+13) }

func (*T6[E]) Unwrap() error { return nil }

type T7 struct {
	*T3
	T4
	error
}

type T8 struct {
	*T3
	error
}

type T9[E any] func(E)

func (*T9[E]) M3(v ...int) (int, error) { return len(v) + 15, nil }

func (T9[E]) String() string { return "S16" }

func (T9[E]) Set(a int) { seen = append(seen, a+17) }

type T10 bool

func (*T10) Unwrap() error { return nil }

func (*T10) Len() int { return 19 * 2 }

type T11 struct {
	*T4
	T3
	fmt.Stringer
}

type T12 struct{}

func (*T12) M1() string { return "m20" }

func (T12) priv() int { return 21 * 3 }

func (*T12) Len() int { return 22 * 2 }

func (*T12) Error() string { return "E23" }

type T13 [1]any

func (T13) M0() int { return 24 }

func (*T13) Len() int { return 25 * 2 }

type T14 map[string]int

func (T14) Error() string { return "E26" }

type T15 int

func (T15) M0() int { return 27 }

func (*T15) M3(v ...int) (int, error) { return len(v) + 28, nil }

type T16 struct {
	T13
	*T15
}

func (T16) M0() int { return 29 }

func (T16) M3(v ...int) (int, error) { return len(v) + 30, nil }

func (*T16) M1() string { return "m31" }

type T17 struct {
	*T3
	T15
	I2
}

func (T17) M3(v ...int) (int, error) { return len(v) + 32, nil }

type T18 struct {
	p int
	Q []int
}

type T19 bool

type T20 func(int) int

func (T20) M1() string { return "m33" }

type T21 struct {
	*T1
	C int
}

type T22[E any] struct {
	N int
	P *E
}

func (*T22[E]) Unwrap() error { return nil }

func (*T22[E]) Len() int { return 35 * 2 }

func (T22[E]) M3(v ...int) (int, error) { return len(v) + 36, nil }

func (T22[E]) String() string { return "S37" }

type T23 struct {
	T5
	T4
	error
}

func (*T23) Len() int { return 38 * 2 }

func (T23) M1() string { return "m39" }

type T24 struct {
	T12
	*T4
	fmt.Stringer
}

type T25 rune

func (*T25) priv() int { return 40 * 3 }

func (T25) Len() int { return 41 * 2 }

func (*T25) M4(p *int) *int { *p += 42; return p }

type T26 struct {
	*T0
	T14
	I2
}

func (T26) M0() int { return 43 }

func (T26) Error() string { return "E44" }

func (*T26) M2(a int) int { return a + 45 }

type T27 struct {
	*T5
	error
}

func (T27) Set(a int) { seen = append(seen, a+46) }

type T28 struct {
	p int
	Q []int
}

func (*T28) Unwrap() error { return nil }

func (T28) priv() int { return 48 * 3 }

func (T28) Error() string { return "E49" }

type T29 struct{}

func (T29) M3(v ...int) (int, error) { return len(v) + 50, nil }

func (T29) Set(a int) { seen = append(seen, a+51) }

type T30 struct {
	*T18
	T5
}

type T31 struct {
	*T12
}

type T32 struct {
	*T18
	T15
	I2
}

type T33[E any] []E

func (*T33[E]) M3(v ...int) (int, error) { return len(v) + 52, nil }

func (*T33[E]) Set(a int) { seen = append(seen, a+53) }

func (T33[E]) priv() int { return 54 * 3 }

type T34 struct {
	T12
	*T25
	error
}

type T35 func(int) int

func (*T35) Error() string { return "E55" }

type T36 []int

func (T36) M4(p *int) *int { *p += 56; return p }

func (*T36) Unwrap() error { return nil }

type T37 struct {
	*T13
	*T2
}

func (*T37) M4(p *int) *int { *p += 58; return p }

type T38 struct {
	A int
	B string
}

type T39[E any] map[string]E

func (*T39[E]) Error() string { return "E59" }

type T40 struct {
	A int
	B string
}

func (T40) String() string { return "S60" }

func (T40) M3(v ...int) (int, error) { return len(v) + 61, nil }

type T41 uint64

func (T41) Unwrap() error { return nil }

func (T41) String() string { return "S63" }

type T42[E any] struct{ V E }

type T43 struct {
	p int
	Q []int
}

func (T43) Set(a int) { seen = append(seen, a+64) }

func (T43) String() string { return "S65" }

type T44 struct{}

func (T44) M4(p *int) *int { *p += 66; return p }

func (T44) Set(a int) { seen = append(seen, a+67) }

func (T44) Unwrap() error { return nil }

func (T44) M3(v ...int) (int, error) { return len(v) + 69, nil }

type T45 struct{}

func (T45) M1() string { return "m70" }

func (T45) String() string { return "S71" }

func (*T45) M0() int { return 72 }

func (*T45) Set(a int) { seen = append(seen, a+73) }

type T46 struct {
	T40
	T13
	C int
}

type T47 uint64

type T48[E any] [2]E

func (T48[E]) Unwrap() error { return nil }

func (*T48[E]) M1() string { return "m75" }

func (T48[E]) Len() int { return 76 * 2 }

type T49 struct {
	p int
	Q []int
}

func (T49) M0() int { return 77 }

func (*T49) Set(a int) { seen = append(seen, a+78) }

type T50 struct {
	*T12
	*T1
	I2
}

type T51[E any] struct{ V E }

func (T51[E]) Len() int { return 79 * 2 }

func (*T51[E]) priv() int { return 80 * 3 }

type T52[E any] func(E)

func (*T52[E]) priv() int { return 81 * 3 }

func (T52[E]) String() string { return "S82" }

type T53 struct {
	p int
	Q []int
}

func (T53) M4(p *int) *int { *p += 83; return p }

func (*T53) M2(a int) int { return a + 84 }

func (*T53) M0() int { return 85 }

type T54 int

func (T54) M0() int { return 86 }

type T55 []int

func (T55) M3(v ...int) (int, error) { return len(v) + 87, nil }

func (T55) Set(a int) { seen = append(seen, a+88) }

func (*T55) Unwrap() error { return nil }

type T56 float64

func (T56) Error() string { return "E90" }

type T57 struct {
	p int
	Q []int
}

func (T57) M3(v ...int) (int, error) { return len(v) + 91, nil }

func (T57) String() string { return "S92" }

func (T57) M0() int { return 93 }

func (T57) Set(a int) { seen = append(seen, a+94) }

type T58 rune

func (T58) M4(p *int) *int { *p += 95; return p }

type T59 struct {
	*T36
	error
}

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
	case bool, T7, T40:
		fmt.Printf("%d sw0 c3 %T\n", k, x)
	default:
		fmt.Printf("%d sw0 default %T\n", k, x)
	case T33[string], *T46:
		fmt.Printf("%d sw0 c5 %T\n", k, x)
	case T12, *T11, I01:
		fmt.Printf("%d sw0 c8 %T\n", k, x)
	case *T34:
		fmt.Printf("%d sw0 c9 %T\n", k, x)
	case T53:
		fmt.Printf("%d sw0 c10 %T\n", k, x)
	case *T23, T0:
		fmt.Printf("%d sw0 c12 %T\n", k, x)
	case T46, T28:
		fmt.Printf("%d sw0 c14 %T\n", k, x)
	case []byte:
		fmt.Printf("%d sw0 c15 %T\n", k, x)
	case T36, T3, T35:
		fmt.Printf("%d sw0 c18 %T\n", k, x)
	case I0:
		fmt.Printf("%d sw0 c19 %T\n", k, x)
	case T32, *T2, T51[string]:
		fmt.Printf("%d sw0 c22 %T\n", k, x)
	case *T10:
		fmt.Printf("%d sw0 c23 %T\n", k, x)
	case *T12, *T13, string:
		fmt.Printf("%d sw0 c26 %T\n", k, x)
	}
}

func sw1(k int, v any) {
	switch x := v.(type) {
	case T22[[]int]:
		fmt.Printf("%d sw1 c1 %T\n", k, x)
	case struct{}:
		fmt.Printf("%d sw1 c2 %T\n", k, x)
	case T9[any], T25, *T5:
		fmt.Printf("%d sw1 c5 %T\n", k, x)
	case IL:
		fmt.Printf("%d sw1 c6 %T\n", k, x)
	case T56:
		fmt.Printf("%d sw1 c7 %T\n", k, x)
	case T14:
		fmt.Printf("%d sw1 c8 %T\n", k, x)
	default:
		fmt.Printf("%d sw1 default %T\n", k, x)
	case T55, *T9[any], map[string]int:
		fmt.Printf("%d sw1 c11 %T\n", k, x)
	case T35:
		fmt.Printf("%d sw1 c12 %T\n", k, x)
	case T41:
		fmt.Printf("%d sw1 c13 %T\n", k, x)
	case T28:
		fmt.Printf("%d sw1 c14 %T\n", k, x)
	case []byte:
		fmt.Printf("%d sw1 c15 %T\n", k, x)
	case T16:
		fmt.Printf("%d sw1 c16 %T\n", k, x)
	case T10:
		fmt.Printf("%d sw1 c17 %T\n", k, x)
	case T6[[]int]:
		fmt.Printf("%d sw1 c18 %T\n", k, x)
	case *T15, *T53, *T32:
		fmt.Printf("%d sw1 c21 %T\n", k, x)
	case nil, *T58, *T26:
		fmt.Printf("%d sw1 c24 %T\n", k, x)
	case I0:
		fmt.Printf("%d sw1 c25 %T\n", k, x)
	case T33[string]:
		fmt.Printf("%d sw1 c26 %T\n", k, x)
	}
}

func sw2(k int, v any) {
	switch x := v.(type) {
	default:
		fmt.Printf("%d sw2 default %T\n", k, x)
	case T44:
		fmt.Printf("%d sw2 c1 %T\n", k, x)
	case *T37:
		fmt.Printf("%d sw2 c2 %T\n", k, x)
	case *T16:
		fmt.Printf("%d sw2 c3 %T\n", k, x)
	case T19:
		fmt.Printf("%d sw2 c4 %T\n", k, x)
	case *T20:
		fmt.Printf("%d sw2 c5 %T\n", k, x)
	case *T13, I0, *T50:
		fmt.Printf("%d sw2 c8 %T\n", k, x)
	case *T2:
		fmt.Printf("%d sw2 c9 %T\n", k, x)
	case func(int) int, *T12:
		fmt.Printf("%d sw2 c11 %T\n", k, x)
	case *T34, *T22[[]int], *T44:
		fmt.Printf("%d sw2 c14 %T\n", k, x)
	case error:
		fmt.Printf("%d sw2 c15 %T\n", k, x)
	case *T26:
		fmt.Printf("%d sw2 c16 %T\n", k, x)
	case T2:
		fmt.Printf("%d sw2 c17 %T\n", k, x)
	case interface{ M1() string }:
		fmt.Printf("%d sw2 c18 %T\n", k, x)
	case *T4:
		fmt.Printf("%d sw2 c19 %T\n", k, x)
	case T9[any], *T9[any], *T40:
		fmt.Printf("%d sw2 c22 %T\n", k, x)
	case ISet:
		fmt.Printf("%d sw2 c23 %T\n", k, x)
	case T13:
		fmt.Printf("%d sw2 c24 %T\n", k, x)
	case *T47:
		fmt.Printf("%d sw2 c25 %T\n", k, x)
	case *T30:
		fmt.Printf("%d sw2 c26 %T\n", k, x)
	}
}

func sw3(k int, v any) {
	switch x := v.(type) {
	case []byte, T56, T40:
		fmt.Printf("%d sw3 c3 %T\n", k, x)
	default:
		fmt.Printf("%d sw3 default %T\n", k, x)
	case T7, T55, func(int) int:
		fmt.Printf("%d sw3 c6 %T\n", k, x)
	case T6[[]int]:
		fmt.Printf("%d sw3 c7 %T\n", k, x)
	case struct{}, nil, T16:
		fmt.Printf("%d sw3 c10 %T\n", k, x)
	case T30:
		fmt.Printf("%d sw3 c11 %T\n", k, x)
	case byte:
		fmt.Printf("%d sw3 c12 %T\n", k, x)
	case *T4:
		fmt.Printf("%d sw3 c13 %T\n", k, x)
	case T22[[]int]:
		fmt.Printf("%d sw3 c14 %T\n", k, x)
	case T11:
		fmt.Printf("%d sw3 c15 %T\n", k, x)
	case *T29, *T0:
		fmt.Printf("%d sw3 c17 %T\n", k, x)
	case chan int, *T13, *T3:
		fmt.Printf("%d sw3 c20 %T\n", k, x)
	case T36, int, *T33[string]:
		fmt.Printf("%d sw3 c23 %T\n", k, x)
	case *T12:
		fmt.Printf("%d sw3 c24 %T\n", k, x)
	case T45:
		fmt.Printf("%d sw3 c25 %T\n", k, x)
	case I4:
		fmt.Printf("%d sw3 c26 %T\n", k, x)
	}
}

func sw4(k int, v any) {
	switch x := v.(type) {
	case *T40:
		fmt.Printf("%d sw4 c1 %T\n", k, x)
	case string:
		fmt.Printf("%d sw4 c2 %T\n", k, x)
	case T57:
		fmt.Printf("%d sw4 c3 %T\n", k, x)
	case IES:
		fmt.Printf("%d sw4 c4 %T\n", k, x)
	case T7:
		fmt.Printf("%d sw4 c5 %T\n", k, x)
	case T20:
		fmt.Printf("%d sw4 c6 %T\n", k, x)
	default:
		fmt.Printf("%d sw4 default %T\n", k, x)
	case I3:
		fmt.Printf("%d sw4 c7 %T\n", k, x)
	case *T24:
		fmt.Printf("%d sw4 c8 %T\n", k, x)
	case T8, T48[int]:
		fmt.Printf("%d sw4 c10 %T\n", k, x)
	case [1]any, T55, *T28:
		fmt.Printf("%d sw4 c13 %T\n", k, x)
	case *T4, int, T47:
		fmt.Printf("%d sw4 c16 %T\n", k, x)
	case *T38:
		fmt.Printf("%d sw4 c17 %T\n", k, x)
	case T4:
		fmt.Printf("%d sw4 c18 %T\n", k, x)
	case *T30, T31:
		fmt.Printf("%d sw4 c20 %T\n", k, x)
	case *T54:
		fmt.Printf("%d sw4 c21 %T\n", k, x)
	case IP, T26:
		fmt.Printf("%d sw4 c23 %T\n", k, x)
	case *T16:
		fmt.Printf("%d sw4 c24 %T\n", k, x)
	case *T3:
		fmt.Printf("%d sw4 c25 %T\n", k, x)
	case T19:
		fmt.Printf("%d sw4 c26 %T\n", k, x)
	}
}

func sw5(k int, v any) {
	switch x := v.(type) {
	case I2, T52[string]:
		fmt.Printf("%d sw5 c2 %T\n", k, x)
	case interface{ M1() string }:
		fmt.Printf("%d sw5 c3 %T\n", k, x)
	case *T10:
		fmt.Printf("%d sw5 c4 %T\n", k, x)
	case *T5:
		fmt.Printf("%d sw5 c5 %T\n", k, x)
	case int:
		fmt.Printf("%d sw5 c6 %T\n", k, x)
	case T7:
		fmt.Printf("%d sw5 c7 %T\n", k, x)
	case IES:
		fmt.Printf("%d sw5 c8 %T\n", k, x)
	default:
		fmt.Printf("%d sw5 default %T\n", k, x)
	case *T57, T45:
		fmt.Printf("%d sw5 c10 %T\n", k, x)
	case error:
		fmt.Printf("%d sw5 c11 %T\n", k, x)
	case T3:
		fmt.Printf("%d sw5 c12 %T\n", k, x)
	case *T1:
		fmt.Printf("%d sw5 c13 %T\n", k, x)
	case nil, T25, *T25:
		fmt.Printf("%d sw5 c16 %T\n", k, x)
	case *T40:
		fmt.Printf("%d sw5 c17 %T\n", k, x)
	case *T19:
		fmt.Printf("%d sw5 c18 %T\n", k, x)
	case T42[*int]:
		fmt.Printf("%d sw5 c19 %T\n", k, x)
	case T4:
		fmt.Printf("%d sw5 c20 %T\n", k, x)
	case *T27, I01, T57:
		fmt.Printf("%d sw5 c23 %T\n", k, x)
	case []byte, IL:
		fmt.Printf("%d sw5 c25 %T\n", k, x)
	case T46:
		fmt.Printf("%d sw5 c26 %T\n", k, x)
	}
}

func main() {
	var vs []any
	vs = append(vs, T0{1, "x"})
	vs = append(vs, T0{})
	vs = append(vs, ptrTo(T0{1, "x"}))
	vs = append(vs, T1(nil))
	vs = append(vs, ptrTo(T1(nil)))
	vs = append(vs, T2(66))
	vs = append(vs, ptrTo(T2(66)))
	vs = append(vs, (*T2)(nil))
	vs = append(vs, T3{1, 2})
	vs = append(vs, T3{})
	vs = append(vs, ptrTo(T3{1, 2}))
	vs = append(vs, T4{1, nil})
	vs = append(vs, T4{2, []int{3}})
	vs = append(vs, ptrTo(T4{1, nil}))
	vs = append(vs, T5{1, "x"})
	vs = append(vs, T5{})
	vs = append(vs, ptrTo(T5{1, "x"}))
	vs = append(vs, (*T5)(nil))
	vs = append(vs, T6[[]int]{})
	vs = append(vs, ptrTo(T6[[]int]{}))
	vs = append(vs, (*T6[[]int])(nil))
	vs = append(vs, T7{T3: ptrTo(T3{1, 2}), T4: T4{1, nil}})
	vs = append(vs, ptrTo(T7{T3: ptrTo(T3{1, 2}), T4: T4{1, nil}}))
	vs = append(vs, (*T7)(nil))
	vs = append(vs, T8{T3: ptrTo(T3{1, 2})})
	vs = append(vs, ptrTo(T8{T3: ptrTo(T3{1, 2})}))
	vs = append(vs, T9[any](nil))
	vs = append(vs, ptrTo(T9[any](nil)))
	vs = append(vs, T10(true))
	vs = append(vs, ptrTo(T10(true)))
	vs = append(vs, T11{T4: ptrTo(T4{1, nil}), T3: T3{1, 2}})
	vs = append(vs, ptrTo(T11{T4: ptrTo(T4{1, nil}), T3: T3{1, 2}}))
	vs = append(vs, T12{})
	vs = append(vs, ptrTo(T12{}))
	vs = append(vs, T13{1})
	vs = append(vs, T13{"q"})
	vs = append(vs, ptrTo(T13{1}))
	vs = append(vs, T14{"k": 1})
	vs = append(vs, T14(nil))
	vs = append(vs, ptrTo(T14{"k": 1}))
	vs = append(vs, T15(3))
	vs = append(vs, T15(4))
	vs = append(vs, ptrTo(T15(3)))
	vs = append(vs, T16{T13: T13{1}, T15: ptrTo(T15(3))})
	vs = append(vs, ptrTo(T16{T13: T13{1}, T15: ptrTo(T15(3))}))
	vs = append(vs, T17{T3: ptrTo(T3{1, 2}), T15: T15(3)})
	vs = append(vs, ptrTo(T17{T3: ptrTo(T3{1, 2}), T15: T15(3)}))
	vs = append(vs, T18{1, nil})
	vs = append(vs, T18{2, []int{3}})
	vs = append(vs, ptrTo(T18{1, nil}))
	vs = append(vs, T19(true))
	vs = append(vs, ptrTo(T19(true)))
	vs = append(vs, T20(nil))
	vs = append(vs, ptrTo(T20(nil)))
	vs = append(vs, T21{T1: ptrTo(T1(nil))})
	vs = append(vs, ptrTo(T21{T1: ptrTo(T1(nil))}))
	vs = append(vs, T22[[]int]{})
	vs = append(vs, ptrTo(T22[[]int]{}))
	vs = append(vs, T23{T5: T5{1, "x"}, T4: T4{1, nil}})
	vs = append(vs, ptrTo(T23{T5: T5{1, "x"}, T4: T4{1, nil}}))
	vs = append(vs, (*T23)(nil))
	vs = append(vs, T24{T12: T12{}, T4: ptrTo(T4{1, nil})})
	vs = append(vs, ptrTo(T24{T12: T12{}, T4: ptrTo(T4{1, nil})}))
	vs = append(vs, (*T24)(nil))
	vs = append(vs, T25(66))
	vs = append(vs, ptrTo(T25(66)))
	vs = append(vs, T26{T0: ptrTo(T0{1, "x"}), T14: T14{"k": 1}})
	vs = append(vs, ptrTo(T26{T0: ptrTo(T0{1, "x"}), T14: T14{"k": 1}}))
	vs = append(vs, T27{T5: ptrTo(T5{1, "x"})})
	vs = append(vs, ptrTo(T27{T5: ptrTo(T5{1, "x"})}))
	vs = append(vs, T28{1, nil})
	vs = append(vs, T28{2, []int{3}})
	vs = append(vs, ptrTo(T28{1, nil}))
	vs = append(vs, (*T28)(nil))
	vs = append(vs, T29{})
	vs = append(vs, ptrTo(T29{}))
	vs = append(vs, (*T29)(nil))
	vs = append(vs, T30{T18: ptrTo(T18{1, nil}), T5: T5{1, "x"}})
	vs = append(vs, ptrTo(T30{T18: ptrTo(T18{1, nil}), T5: T5{1, "x"}}))
	vs = append(vs, (*T30)(nil))
	vs = append(vs, T31{T12: ptrTo(T12{})})
	vs = append(vs, ptrTo(T31{T12: ptrTo(T12{})}))
	vs = append(vs, (*T31)(nil))
	vs = append(vs, T32{T18: ptrTo(T18{1, nil}), T15: T15(3)})
	vs = append(vs, ptrTo(T32{T18: ptrTo(T18{1, nil}), T15: T15(3)}))
	vs = append(vs, T33[string]{})
	vs = append(vs, ptrTo(T33[string]{}))
	vs = append(vs, T34{T12: T12{}, T25: ptrTo(T25(66))})
	vs = append(vs, ptrTo(T34{T12: T12{}, T25: ptrTo(T25(66))}))
	vs = append(vs, T35(nil))
	vs = append(vs, ptrTo(T35(nil)))
	vs = append(vs, (*T35)(nil))
	vs = append(vs, T36{1, 2})
	vs = append(vs, T36(nil))
	vs = append(vs, T36{})
	vs = append(vs, ptrTo(T36{1, 2}))
	vs = append(vs, T37{T13: ptrTo(T13{1}), T2: ptrTo(T2(66))})
	vs = append(vs, ptrTo(T37{T13: ptrTo(T13{1}), T2: ptrTo(T2(66))}))
	vs = append(vs, T38{1, "x"})
	vs = append(vs, T38{})
	vs = append(vs, ptrTo(T38{1, "x"}))
	vs = append(vs, T39[any]{})
	vs = append(vs, ptrTo(T39[any]{}))
	vs = append(vs, T40{1, "x"})
	vs = append(vs, T40{})
	vs = append(vs, ptrTo(T40{1, "x"}))
	vs = append(vs, T41(9))
	vs = append(vs, ptrTo(T41(9)))
	vs = append(vs, T42[*int]{})
	vs = append(vs, ptrTo(T42[*int]{}))
	vs = append(vs, (*T42[*int])(nil))
	vs = append(vs, T43{1, nil})
	vs = append(vs, T43{2, []int{3}})
	vs = append(vs, ptrTo(T43{1, nil}))
	vs = append(vs, (*T43)(nil))
	vs = append(vs, T44{})
	vs = append(vs, ptrTo(T44{}))
	vs = append(vs, T45{})
	vs = append(vs, ptrTo(T45{}))
	vs = append(vs, (*T45)(nil))
	vs = append(vs, T46{T40: T40{1, "x"}, T13: T13{1}})
	vs = append(vs, T46{})
	vs = append(vs, ptrTo(T46{T40: T40{1, "x"}, T13: T13{1}}))
	vs = append(vs, T47(9))
	vs = append(vs, ptrTo(T47(9)))
	vs = append(vs, T48[int]{})
	vs = append(vs, ptrTo(T48[int]{}))
	vs = append(vs, T49{1, nil})
	vs = append(vs, T49{2, []int{3}})
	vs = append(vs, ptrTo(T49{1, nil}))
	vs = append(vs, (*T49)(nil))
	vs = append(vs, T50{T12: ptrTo(T12{}), T1: ptrTo(T1(nil))})
	vs = append(vs, ptrTo(T50{T12: ptrTo(T12{}), T1: ptrTo(T1(nil))}))
	vs = append(vs, T51[string]{})
	vs = append(vs, ptrTo(T51[string]{}))
	vs = append(vs, T52[string](nil))
	vs = append(vs, ptrTo(T52[string](nil)))
	vs = append(vs, T53{1, nil})
	vs = append(vs, T53{2, []int{3}})
	vs = append(vs, ptrTo(T53{1, nil}))
	vs = append(vs, (*T53)(nil))
	vs = append(vs, T54(3))
	vs = append(vs, T54(4))
	vs = append(vs, ptrTo(T54(3)))
	vs = append(vs, T55{1, 2})
	vs = append(vs, T55(nil))
	vs = append(vs, T55{})
	vs = append(vs, ptrTo(T55{1, 2}))
	vs = append(vs, T56(1.5))
	vs = append(vs, ptrTo(T56(1.5)))
	vs = append(vs, (*T56)(nil))
	vs = append(vs, T57{1, nil})
	vs = append(vs, T57{2, []int{3}})
	vs = append(vs, ptrTo(T57{1, nil}))
	vs = append(vs, (*T57)(nil))
	vs = append(vs, T58(66))
	vs = append(vs, ptrTo(T58(66)))
	vs = append(vs, (*T58)(nil))
	vs = append(vs, T59{T36: ptrTo(T36{1, 2})})
	vs = append(vs, ptrTo(T59{T36: ptrTo(T36{1, 2})}))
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

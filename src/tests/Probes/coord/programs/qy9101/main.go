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

type T0 int

func (*T0) M1() string { return "m1" }

func (*T0) M0() int { return 2 }

func (T0) priv() int { return 3 * 3 }

func (*T0) M4(p *int) *int { *p += 4; return p }

type T1 []int

func (T1) Set(a int) { seen = append(seen, a+5) }

func (T1) Error() string { return "E6" }

func (T1) M4(p *int) *int { *p += 7; return p }

type T2 float64

func (*T2) M2(a int) int { return a + 8 }

func (*T2) Set(a int) { seen = append(seen, a+9) }

func (T2) M4(p *int) *int { *p += 10; return p }

func (T2) Unwrap() error { return nil }

type T3[E any] [2]E

func (T3[E]) Set(a int) { seen = append(seen, a+12) }

func (T3[E]) Error() string { return "E13" }

type T4 struct {
	T0
	T2
	fmt.Stringer
}

func (*T4) M4(p *int) *int { *p += 14; return p }

type T5 struct {
	*T0
	C int
}

type T6 float64

func (T6) Error() string { return "E15" }

func (*T6) M4(p *int) *int { *p += 16; return p }

type T7 int

func (T7) String() string { return "S17" }

type T8 func(int) int

type T9[E any] map[string]E

type T10 struct {
	T2
	*T6
	fmt.Stringer
}

func (*T10) Set(a int) { seen = append(seen, a+18) }

func (*T10) M3(v ...int) (int, error) { return len(v) + 19, nil }

type T11 map[string]int

func (T11) String() string { return "S20" }

type T12[E any] [2]E

func (T12[E]) Error() string { return "E21" }

type T13 struct {
	T1
}

type T14[E any] [2]E

type T15 float64

func (*T15) M4(p *int) *int { *p += 22; return p }

type T16 []int

type T17 [1]any

func (T17) Len() int { return 23 * 2 }

func (*T17) M0() int { return 24 }

func (T17) Set(a int) { seen = append(seen, a+25) }

type T18[E any] struct{ V E }

func (*T18[E]) M2(a int) int { return a + 26 }

func (T18[E]) M3(v ...int) (int, error) { return len(v) + 27, nil }

type T19 rune

type T20 struct{ I any }

func (T20) Unwrap() error { return nil }

func (T20) Len() int { return 29 * 2 }

type T21 struct{}

func (*T21) priv() int { return 30 * 3 }

type T22 complex128

func (*T22) Set(a int) { seen = append(seen, a+31) }

type T23 rune

func (T23) String() string { return "S32" }

func (*T23) Error() string { return "E33" }

func (*T23) Unwrap() error { return nil }

type T24 struct {
	T19
	T8
}

func (T24) Error() string { return "E35" }

func (T24) M2(a int) int { return a + 36 }

type T25 struct {
	*T17
	T7
}

type T26 struct {
	T2
	fmt.Stringer
}

type T27 complex128

func (*T27) Unwrap() error { return nil }

func (*T27) String() string { return "S38" }

type T28 complex128

func (T28) Error() string { return "E39" }

func (T28) M2(a int) int { return a + 40 }

func (T28) Len() int { return 41 * 2 }

type T29 struct {
	*T20
	T23
	error
}

func (T29) M0() int { return 42 }

func (*T29) M3(v ...int) (int, error) { return len(v) + 43, nil }

func (T29) Error() string { return "E44" }

type T30 map[string]int

func (*T30) M4(p *int) *int { *p += 45; return p }

func (T30) Set(a int) { seen = append(seen, a+46) }

func (T30) M2(a int) int { return a + 47 }

type T31 string

func (T31) M1() string { return "m48" }

type T32 byte

func (*T32) M3(v ...int) (int, error) { return len(v) + 49, nil }

func (T32) M4(p *int) *int { *p += 50; return p }

func (*T32) Unwrap() error { return nil }

type T33[E any] struct{ V E }

type T34 struct {
	T6
	T19
}

type T35 func(int) int

func (*T35) M4(p *int) *int { *p += 52; return p }

type T36[E any] []E

type T37 int

func (*T37) M0() int { return 53 }

func (T37) M3(v ...int) (int, error) { return len(v) + 54, nil }

func (*T37) M2(a int) int { return a + 55 }

func (T37) Error() string { return "E56" }

type T38 string

func (T38) M4(p *int) *int { *p += 57; return p }

type T39 struct {
	T35
	T23
	C int
}

type T40 []int

func (*T40) priv() int { return 58 * 3 }

func (T40) Set(a int) { seen = append(seen, a+59) }

type T41[E any] struct{ V E }

func (T41[E]) Set(a int) { seen = append(seen, a+60) }

type T42 string

func (*T42) Error() string { return "E61" }

func (*T42) Unwrap() error { return nil }

func (T42) M3(v ...int) (int, error) { return len(v) + 63, nil }

type T43 [1]any

func (T43) Unwrap() error { return nil }

func (*T43) Set(a int) { seen = append(seen, a+65) }

type T44 struct {
	*T38
	error
}

func (T44) Len() int { return 66 * 2 }

func (*T44) M4(p *int) *int { *p += 67; return p }

type T45[E any] struct {
	N int
	P *E
}

func (*T45[E]) M0() int { return 68 }

func (T45[E]) M4(p *int) *int { *p += 69; return p }

type T46 byte

func (*T46) String() string { return "S70" }

type T47 struct {
	*T30
	T1
	error
}

func (*T47) M0() int { return 71 }

type T48[E any] []E

func (*T48[E]) String() string { return "S72" }

func (T48[E]) M4(p *int) *int { *p += 73; return p }

func (*T48[E]) M1() string { return "m74" }

func (*T48[E]) Set(a int) { seen = append(seen, a+75) }

type T49 struct {
	*T19
	*T21
	error
}

type T50 chan int

func (*T50) M0() int { return 76 }

type T51 [2]int

func (*T51) M1() string { return "m77" }

type T52 bool

func (T52) M1() string { return "m78" }

type T53 struct {
	A int
	B string
}

func (T53) Error() string { return "E79" }

func (*T53) M4(p *int) *int { *p += 80; return p }

type T54 float64

func (T54) Error() string { return "E81" }

func (T54) M3(v ...int) (int, error) { return len(v) + 82, nil }

func (T54) String() string { return "S83" }

func (T54) M1() string { return "m84" }

type T55[E any] struct {
	N int
	P *E
}

func (*T55[E]) M3(v ...int) (int, error) { return len(v) + 85, nil }

func (T55[E]) Unwrap() error { return nil }

type T56 byte

func (T56) M3(v ...int) (int, error) { return len(v) + 87, nil }

type T57 struct {
	*T51
	*T31
	fmt.Stringer
}

type T58 uint64

type T59 struct {
	*T15
	T17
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
	case *T57:
		fmt.Printf("%d sw0 c1 %T\n", k, x)
	default:
		fmt.Printf("%d sw0 default %T\n", k, x)
	case T26:
		fmt.Printf("%d sw0 c2 %T\n", k, x)
	case T57, T52, nil:
		fmt.Printf("%d sw0 c5 %T\n", k, x)
	case *T15:
		fmt.Printf("%d sw0 c6 %T\n", k, x)
	case *T40:
		fmt.Printf("%d sw0 c7 %T\n", k, x)
	case I0:
		fmt.Printf("%d sw0 c8 %T\n", k, x)
	case rune:
		fmt.Printf("%d sw0 c9 %T\n", k, x)
	case T39:
		fmt.Printf("%d sw0 c10 %T\n", k, x)
	case T17:
		fmt.Printf("%d sw0 c11 %T\n", k, x)
	case T33[int], T13, *T53:
		fmt.Printf("%d sw0 c14 %T\n", k, x)
	case T35, map[string]int, *T10:
		fmt.Printf("%d sw0 c17 %T\n", k, x)
	case *T41[[]int], *T33[int]:
		fmt.Printf("%d sw0 c19 %T\n", k, x)
	case *T44:
		fmt.Printf("%d sw0 c20 %T\n", k, x)
	case T32:
		fmt.Printf("%d sw0 c21 %T\n", k, x)
	case *T36[any]:
		fmt.Printf("%d sw0 c22 %T\n", k, x)
	case [2]int:
		fmt.Printf("%d sw0 c23 %T\n", k, x)
	case *T43, T25:
		fmt.Printf("%d sw0 c25 %T\n", k, x)
	case T0:
		fmt.Printf("%d sw0 c26 %T\n", k, x)
	}
}

func sw1(k int, v any) {
	switch x := v.(type) {
	case IP, *T5:
		fmt.Printf("%d sw1 c2 %T\n", k, x)
	case T30, *T14[int]:
		fmt.Printf("%d sw1 c4 %T\n", k, x)
	default:
		fmt.Printf("%d sw1 default %T\n", k, x)
	case T29, T7:
		fmt.Printf("%d sw1 c6 %T\n", k, x)
	case *T25:
		fmt.Printf("%d sw1 c7 %T\n", k, x)
	case string:
		fmt.Printf("%d sw1 c8 %T\n", k, x)
	case *T19, IES, *T18[[]int]:
		fmt.Printf("%d sw1 c11 %T\n", k, x)
	case *T35:
		fmt.Printf("%d sw1 c12 %T\n", k, x)
	case T21:
		fmt.Printf("%d sw1 c13 %T\n", k, x)
	case T9[*int], *T26:
		fmt.Printf("%d sw1 c15 %T\n", k, x)
	case *T4, struct{}:
		fmt.Printf("%d sw1 c17 %T\n", k, x)
	case [1]any:
		fmt.Printf("%d sw1 c18 %T\n", k, x)
	case *T32:
		fmt.Printf("%d sw1 c19 %T\n", k, x)
	case [2]int, int:
		fmt.Printf("%d sw1 c21 %T\n", k, x)
	case *T28, T58, T41[[]int]:
		fmt.Printf("%d sw1 c24 %T\n", k, x)
	case *T8:
		fmt.Printf("%d sw1 c25 %T\n", k, x)
	case *T38:
		fmt.Printf("%d sw1 c26 %T\n", k, x)
	}
}

func sw2(k int, v any) {
	switch x := v.(type) {
	case T34:
		fmt.Printf("%d sw2 c1 %T\n", k, x)
	case chan int, T15:
		fmt.Printf("%d sw2 c3 %T\n", k, x)
	case *T23, I1:
		fmt.Printf("%d sw2 c5 %T\n", k, x)
	default:
		fmt.Printf("%d sw2 default %T\n", k, x)
	case struct{}:
		fmt.Printf("%d sw2 c6 %T\n", k, x)
	case *T46:
		fmt.Printf("%d sw2 c7 %T\n", k, x)
	case T10, *T41[[]int]:
		fmt.Printf("%d sw2 c9 %T\n", k, x)
	case *T50, *T56:
		fmt.Printf("%d sw2 c11 %T\n", k, x)
	case IES, *T2, *T39:
		fmt.Printf("%d sw2 c14 %T\n", k, x)
	case *T44, T17:
		fmt.Printf("%d sw2 c16 %T\n", k, x)
	case *T7:
		fmt.Printf("%d sw2 c17 %T\n", k, x)
	case T56, I2S, T0:
		fmt.Printf("%d sw2 c20 %T\n", k, x)
	case I0L, T12[*int]:
		fmt.Printf("%d sw2 c22 %T\n", k, x)
	case T45[string]:
		fmt.Printf("%d sw2 c23 %T\n", k, x)
	case []int, T6:
		fmt.Printf("%d sw2 c25 %T\n", k, x)
	case I3:
		fmt.Printf("%d sw2 c26 %T\n", k, x)
	}
}

func sw3(k int, v any) {
	switch x := v.(type) {
	default:
		fmt.Printf("%d sw3 default %T\n", k, x)
	case T52, T44:
		fmt.Printf("%d sw3 c2 %T\n", k, x)
	case *T7, T17:
		fmt.Printf("%d sw3 c4 %T\n", k, x)
	case T13, *T28, []byte:
		fmt.Printf("%d sw3 c7 %T\n", k, x)
	case interface{ M1() string }, *T20, struct {
		A int
		B string
	}:
		fmt.Printf("%d sw3 c10 %T\n", k, x)
	case *T43:
		fmt.Printf("%d sw3 c11 %T\n", k, x)
	case *T44, T9[*int], I0:
		fmt.Printf("%d sw3 c14 %T\n", k, x)
	case *T2:
		fmt.Printf("%d sw3 c15 %T\n", k, x)
	case *T31, *T58, *T30:
		fmt.Printf("%d sw3 c18 %T\n", k, x)
	case string, *T41[[]int]:
		fmt.Printf("%d sw3 c20 %T\n", k, x)
	case T21:
		fmt.Printf("%d sw3 c21 %T\n", k, x)
	case *T0, *T4:
		fmt.Printf("%d sw3 c23 %T\n", k, x)
	case T25:
		fmt.Printf("%d sw3 c24 %T\n", k, x)
	case ISet:
		fmt.Printf("%d sw3 c25 %T\n", k, x)
	case I2S:
		fmt.Printf("%d sw3 c26 %T\n", k, x)
	}
}

func sw4(k int, v any) {
	switch x := v.(type) {
	case T0:
		fmt.Printf("%d sw4 c1 %T\n", k, x)
	case I2:
		fmt.Printf("%d sw4 c2 %T\n", k, x)
	case T52:
		fmt.Printf("%d sw4 c3 %T\n", k, x)
	default:
		fmt.Printf("%d sw4 default %T\n", k, x)
	case float64:
		fmt.Printf("%d sw4 c4 %T\n", k, x)
	case *T1:
		fmt.Printf("%d sw4 c5 %T\n", k, x)
	case *T37, *T38, I4:
		fmt.Printf("%d sw4 c8 %T\n", k, x)
	case I3, *T26:
		fmt.Printf("%d sw4 c10 %T\n", k, x)
	case T48[*int]:
		fmt.Printf("%d sw4 c11 %T\n", k, x)
	case *T40, T49:
		fmt.Printf("%d sw4 c13 %T\n", k, x)
	case T57, *T31:
		fmt.Printf("%d sw4 c15 %T\n", k, x)
	case T20:
		fmt.Printf("%d sw4 c16 %T\n", k, x)
	case struct {
		A int
		B string
	}:
		fmt.Printf("%d sw4 c17 %T\n", k, x)
	case T16, *T8, *T7:
		fmt.Printf("%d sw4 c20 %T\n", k, x)
	case *T24:
		fmt.Printf("%d sw4 c21 %T\n", k, x)
	case *T18[[]int]:
		fmt.Printf("%d sw4 c22 %T\n", k, x)
	case T24, T19:
		fmt.Printf("%d sw4 c24 %T\n", k, x)
	case *T6:
		fmt.Printf("%d sw4 c25 %T\n", k, x)
	case T1:
		fmt.Printf("%d sw4 c26 %T\n", k, x)
	}
}

func sw5(k int, v any) {
	switch x := v.(type) {
	case *T46, T28, *T34:
		fmt.Printf("%d sw5 c3 %T\n", k, x)
	case rune:
		fmt.Printf("%d sw5 c4 %T\n", k, x)
	case *T25, interface{ M1() string }:
		fmt.Printf("%d sw5 c6 %T\n", k, x)
	default:
		fmt.Printf("%d sw5 default %T\n", k, x)
	case *T19:
		fmt.Printf("%d sw5 c7 %T\n", k, x)
	case T3[[]int]:
		fmt.Printf("%d sw5 c8 %T\n", k, x)
	case T13:
		fmt.Printf("%d sw5 c9 %T\n", k, x)
	case IG[int], *T43, T58:
		fmt.Printf("%d sw5 c12 %T\n", k, x)
	case string:
		fmt.Printf("%d sw5 c13 %T\n", k, x)
	case *T23, T41[[]int]:
		fmt.Printf("%d sw5 c15 %T\n", k, x)
	case T38:
		fmt.Printf("%d sw5 c16 %T\n", k, x)
	case T42:
		fmt.Printf("%d sw5 c17 %T\n", k, x)
	case T35:
		fmt.Printf("%d sw5 c18 %T\n", k, x)
	case T31, T32, T54:
		fmt.Printf("%d sw5 c21 %T\n", k, x)
	case T53, *int, T8:
		fmt.Printf("%d sw5 c24 %T\n", k, x)
	case ISet, T22:
		fmt.Printf("%d sw5 c26 %T\n", k, x)
	}
}

func main() {
	var vs []any
	vs = append(vs, T0(3))
	vs = append(vs, T0(4))
	vs = append(vs, ptrTo(T0(3)))
	vs = append(vs, T1{1, 2})
	vs = append(vs, T1(nil))
	vs = append(vs, T1{})
	vs = append(vs, ptrTo(T1{1, 2}))
	vs = append(vs, T2(1.5))
	vs = append(vs, ptrTo(T2(1.5)))
	vs = append(vs, T3[[]int]{})
	vs = append(vs, ptrTo(T3[[]int]{}))
	vs = append(vs, T4{T0: T0(3), T2: T2(1.5)})
	vs = append(vs, ptrTo(T4{T0: T0(3), T2: T2(1.5)}))
	vs = append(vs, T5{T0: ptrTo(T0(3))})
	vs = append(vs, ptrTo(T5{T0: ptrTo(T0(3))}))
	vs = append(vs, T6(1.5))
	vs = append(vs, ptrTo(T6(1.5)))
	vs = append(vs, T7(3))
	vs = append(vs, T7(4))
	vs = append(vs, ptrTo(T7(3)))
	vs = append(vs, (*T7)(nil))
	vs = append(vs, T8(nil))
	vs = append(vs, ptrTo(T8(nil)))
	vs = append(vs, (*T8)(nil))
	vs = append(vs, T9[*int]{})
	vs = append(vs, ptrTo(T9[*int]{}))
	vs = append(vs, (*T9[*int])(nil))
	vs = append(vs, T10{T2: T2(1.5), T6: ptrTo(T6(1.5))})
	vs = append(vs, ptrTo(T10{T2: T2(1.5), T6: ptrTo(T6(1.5))}))
	vs = append(vs, (*T10)(nil))
	vs = append(vs, T11{"k": 1})
	vs = append(vs, T11(nil))
	vs = append(vs, ptrTo(T11{"k": 1}))
	vs = append(vs, T12[*int]{})
	vs = append(vs, ptrTo(T12[*int]{}))
	vs = append(vs, T13{T1: T1{1, 2}})
	vs = append(vs, T13{})
	vs = append(vs, ptrTo(T13{T1: T1{1, 2}}))
	vs = append(vs, T14[int]{})
	vs = append(vs, ptrTo(T14[int]{}))
	vs = append(vs, T15(1.5))
	vs = append(vs, ptrTo(T15(1.5)))
	vs = append(vs, T16{1, 2})
	vs = append(vs, T16(nil))
	vs = append(vs, T16{})
	vs = append(vs, ptrTo(T16{1, 2}))
	vs = append(vs, T17{1})
	vs = append(vs, T17{"q"})
	vs = append(vs, ptrTo(T17{1}))
	vs = append(vs, T18[[]int]{})
	vs = append(vs, ptrTo(T18[[]int]{}))
	vs = append(vs, (*T18[[]int])(nil))
	vs = append(vs, T19(66))
	vs = append(vs, ptrTo(T19(66)))
	vs = append(vs, (*T19)(nil))
	vs = append(vs, T20{1})
	vs = append(vs, T20{[]int{1}})
	vs = append(vs, T20{})
	vs = append(vs, ptrTo(T20{1}))
	vs = append(vs, T21{})
	vs = append(vs, ptrTo(T21{}))
	vs = append(vs, (*T21)(nil))
	vs = append(vs, T22(1+2i))
	vs = append(vs, ptrTo(T22(1+2i)))
	vs = append(vs, T23(66))
	vs = append(vs, ptrTo(T23(66)))
	vs = append(vs, T24{T19: T19(66), T8: T8(nil)})
	vs = append(vs, T24{})
	vs = append(vs, ptrTo(T24{T19: T19(66), T8: T8(nil)}))
	vs = append(vs, T25{T17: ptrTo(T17{1}), T7: T7(3)})
	vs = append(vs, ptrTo(T25{T17: ptrTo(T17{1}), T7: T7(3)}))
	vs = append(vs, T26{T2: T2(1.5)})
	vs = append(vs, ptrTo(T26{T2: T2(1.5)}))
	vs = append(vs, T27(1+2i))
	vs = append(vs, ptrTo(T27(1+2i)))
	vs = append(vs, T28(1+2i))
	vs = append(vs, ptrTo(T28(1+2i)))
	vs = append(vs, T29{T20: ptrTo(T20{1}), T23: T23(66)})
	vs = append(vs, ptrTo(T29{T20: ptrTo(T20{1}), T23: T23(66)}))
	vs = append(vs, (*T29)(nil))
	vs = append(vs, T30{"k": 1})
	vs = append(vs, T30(nil))
	vs = append(vs, ptrTo(T30{"k": 1}))
	vs = append(vs, (*T30)(nil))
	vs = append(vs, T31("a"))
	vs = append(vs, T31("b"))
	vs = append(vs, ptrTo(T31("a")))
	vs = append(vs, T32(65))
	vs = append(vs, T32(7))
	vs = append(vs, ptrTo(T32(65)))
	vs = append(vs, (*T32)(nil))
	vs = append(vs, T33[int]{})
	vs = append(vs, ptrTo(T33[int]{}))
	vs = append(vs, T34{T6: T6(1.5), T19: T19(66)})
	vs = append(vs, T34{})
	vs = append(vs, ptrTo(T34{T6: T6(1.5), T19: T19(66)}))
	vs = append(vs, T35(nil))
	vs = append(vs, ptrTo(T35(nil)))
	vs = append(vs, T36[any]{})
	vs = append(vs, ptrTo(T36[any]{}))
	vs = append(vs, T37(3))
	vs = append(vs, T37(4))
	vs = append(vs, ptrTo(T37(3)))
	vs = append(vs, T38("a"))
	vs = append(vs, T38("b"))
	vs = append(vs, ptrTo(T38("a")))
	vs = append(vs, (*T38)(nil))
	vs = append(vs, T39{T35: T35(nil), T23: T23(66)})
	vs = append(vs, T39{})
	vs = append(vs, ptrTo(T39{T35: T35(nil), T23: T23(66)}))
	vs = append(vs, (*T39)(nil))
	vs = append(vs, T40{1, 2})
	vs = append(vs, T40(nil))
	vs = append(vs, T40{})
	vs = append(vs, ptrTo(T40{1, 2}))
	vs = append(vs, T41[[]int]{})
	vs = append(vs, ptrTo(T41[[]int]{}))
	vs = append(vs, (*T41[[]int])(nil))
	vs = append(vs, T42("a"))
	vs = append(vs, T42("b"))
	vs = append(vs, ptrTo(T42("a")))
	vs = append(vs, (*T42)(nil))
	vs = append(vs, T43{1})
	vs = append(vs, T43{"q"})
	vs = append(vs, ptrTo(T43{1}))
	vs = append(vs, T44{T38: ptrTo(T38("a"))})
	vs = append(vs, ptrTo(T44{T38: ptrTo(T38("a"))}))
	vs = append(vs, T45[string]{})
	vs = append(vs, ptrTo(T45[string]{}))
	vs = append(vs, (*T45[string])(nil))
	vs = append(vs, T46(65))
	vs = append(vs, T46(7))
	vs = append(vs, ptrTo(T46(65)))
	vs = append(vs, T47{T30: ptrTo(T30{"k": 1}), T1: T1{1, 2}})
	vs = append(vs, ptrTo(T47{T30: ptrTo(T30{"k": 1}), T1: T1{1, 2}}))
	vs = append(vs, T48[*int]{})
	vs = append(vs, ptrTo(T48[*int]{}))
	vs = append(vs, T49{T19: ptrTo(T19(66)), T21: ptrTo(T21{})})
	vs = append(vs, ptrTo(T49{T19: ptrTo(T19(66)), T21: ptrTo(T21{})}))
	vs = append(vs, (*T49)(nil))
	vs = append(vs, T50(nil))
	vs = append(vs, ptrTo(T50(nil)))
	vs = append(vs, T51{1, 2})
	vs = append(vs, T51{})
	vs = append(vs, ptrTo(T51{1, 2}))
	vs = append(vs, T52(true))
	vs = append(vs, ptrTo(T52(true)))
	vs = append(vs, T53{1, "x"})
	vs = append(vs, T53{})
	vs = append(vs, ptrTo(T53{1, "x"}))
	vs = append(vs, (*T53)(nil))
	vs = append(vs, T54(1.5))
	vs = append(vs, ptrTo(T54(1.5)))
	vs = append(vs, T55[T0]{})
	vs = append(vs, ptrTo(T55[T0]{}))
	vs = append(vs, (*T55[T0])(nil))
	vs = append(vs, T56(65))
	vs = append(vs, T56(7))
	vs = append(vs, ptrTo(T56(65)))
	vs = append(vs, (*T56)(nil))
	vs = append(vs, T57{T51: ptrTo(T51{1, 2}), T31: ptrTo(T31("a"))})
	vs = append(vs, ptrTo(T57{T51: ptrTo(T51{1, 2}), T31: ptrTo(T31("a"))}))
	vs = append(vs, (*T57)(nil))
	vs = append(vs, T58(9))
	vs = append(vs, ptrTo(T58(9)))
	vs = append(vs, (*T58)(nil))
	vs = append(vs, T59{T15: ptrTo(T15(1.5)), T17: T17{1}})
	vs = append(vs, ptrTo(T59{T15: ptrTo(T15(1.5)), T17: T17{1}}))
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

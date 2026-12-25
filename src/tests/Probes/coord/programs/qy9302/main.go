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

type T0 bool

func (T0) Unwrap() error { return nil }

type T1 map[string]int

type T2 []int

func (T2) Error() string { return "E2" }

func (T2) M2(a int) int { return a + 3 }

func (T2) Set(a int) { seen = append(seen, a+4) }

func (T2) M0() int { return 5 }

type T3 string

func (*T3) Len() int { return 6 * 2 }

type T4 struct {
	p int
	Q []int
}

func (T4) M0() int { return 7 }

func (*T4) M2(a int) int { return a + 8 }

func (*T4) M3(v ...int) (int, error) { return len(v) + 9, nil }

type T5 map[string]int

type T6 struct {
	T2
	T4
}

type T7 struct{ I any }

func (*T7) String() string { return "S10" }

func (T7) priv() int { return 11 * 3 }

func (*T7) M1() string { return "m12" }

func (T7) Error() string { return "E13" }

type T8 struct {
	A int
	B string
}

func (T8) Len() int { return 14 * 2 }

type T9[E any] func(E)

func (T9[E]) M4(p *int) *int { *p += 15; return p }

type T10 string

func (T10) M1() string { return "m16" }

type T11[E any] struct{ V E }

type T12 []int

func (T12) String() string { return "S17" }

type T13 struct{ I any }

type T14 [1]any

func (T14) Unwrap() error { return nil }

type T15 uint64

func (T15) M1() string { return "m19" }

type T16 struct {
	T3
	*T14
	I2
}

type T17 struct {
	p int
	Q []int
}

func (T17) M4(p *int) *int { *p += 20; return p }

type T18[E any] map[string]E

func (T18[E]) Len() int { return 21 * 2 }

type T19[E any] struct {
	N int
	P *E
}

type T20 struct {
	*T8
	T17
	error
}

type T21 struct {
	*T8
	error
}

type T22 struct {
	A int
	B string
}

func (*T22) String() string { return "S22" }

func (T22) M3(v ...int) (int, error) { return len(v) + 23, nil }

func (T22) M2(a int) int { return a + 24 }

func (T22) Set(a int) { seen = append(seen, a+25) }

type T23 struct {
	T10
}

type T24 [1]any

func (T24) priv() int { return 26 * 3 }

type T25 struct {
	T8
	T7
	C int
}

func (T25) M2(a int) int { return a + 27 }

func (T25) priv() int { return 28 * 3 }

func (T25) Unwrap() error { return nil }

func (T25) M4(p *int) *int { *p += 30; return p }

type T26 float64

func (T26) Error() string { return "E31" }

type T27 struct {
	*T0
}

func (T27) Error() string { return "E32" }

type T28 byte

func (*T28) M1() string { return "m33" }

type T29 bool

func (T29) String() string { return "S34" }

func (T29) M2(a int) int { return a + 35 }

func (T29) Set(a int) { seen = append(seen, a+36) }

type T30 byte

func (T30) M1() string { return "m37" }

func (*T30) priv() int { return 38 * 3 }

type T31 struct {
	p int
	Q []int
}

func (T31) M4(p *int) *int { *p += 39; return p }

func (T31) M1() string { return "m40" }

func (T31) priv() int { return 41 * 3 }

type T32 struct {
	T30
	*T26
	fmt.Stringer
}

type T33 func(int) int

func (T33) String() string { return "S42" }

func (T33) M4(p *int) *int { *p += 43; return p }

func (*T33) priv() int { return 44 * 3 }

func (*T33) Error() string { return "E45" }

type T34[E any] struct {
	N int
	P *E
}

func (T34[E]) Error() string { return "E46" }

func (*T34[E]) Set(a int) { seen = append(seen, a+47) }

func (T34[E]) priv() int { return 48 * 3 }

func (*T34[E]) M2(a int) int { return a + 49 }

type T35 map[string]int

type T36 struct {
	*T10
	T33
}

type T37 struct {
	T26
}

type T38 chan int

func (*T38) Unwrap() error { return nil }

type T39 struct {
	*T29
}

type T40 [2]int

func (*T40) Unwrap() error { return nil }

func (T40) Set(a int) { seen = append(seen, a+52) }

type T41 struct {
	*T22
}

type T42 struct {
	T4
	*T7
	I2
}

type T43 []int

func (T43) Unwrap() error { return nil }

func (*T43) priv() int { return 54 * 3 }

type T44 rune

func (T44) M1() string { return "m55" }

func (*T44) M3(v ...int) (int, error) { return len(v) + 56, nil }

type T45 struct {
	p int
	Q []int
}

func (T45) Error() string { return "E57" }

func (T45) Set(a int) { seen = append(seen, a+58) }

func (*T45) priv() int { return 59 * 3 }

func (*T45) String() string { return "S60" }

type T46 struct {
	T38
	C int
}

type T47 [1]any

func (T47) M1() string { return "m61" }

func (T47) M3(v ...int) (int, error) { return len(v) + 62, nil }

type T48 map[string]int

type T49 complex128

func (T49) String() string { return "S63" }

func (T49) M1() string { return "m64" }

type T50 bool

func (*T50) M3(v ...int) (int, error) { return len(v) + 65, nil }

func (T50) String() string { return "S66" }

type T51 struct {
	p int
	Q []int
}

func (*T51) M3(v ...int) (int, error) { return len(v) + 67, nil }

func (*T51) Error() string { return "E68" }

func (T51) priv() int { return 69 * 3 }

type T52 func(int) int

func (T52) priv() int { return 70 * 3 }

func (T52) M4(p *int) *int { *p += 71; return p }

func (*T52) Error() string { return "E72" }

type T53 uint64

func (T53) M4(p *int) *int { *p += 73; return p }

func (*T53) M2(a int) int { return a + 74 }

type T54[E any] [2]E

func (*T54[E]) M4(p *int) *int { *p += 75; return p }

func (*T54[E]) String() string { return "S76" }

type T55 struct{}

func (T55) priv() int { return 77 * 3 }

type T56 []byte

type T57 int

func (T57) M2(a int) int { return a + 78 }

func (*T57) M0() int { return 79 }

func (*T57) String() string { return "S80" }

func (*T57) priv() int { return 81 * 3 }

type T58[E any] struct{ V E }

type T59 []int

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
	default:
		fmt.Printf("%d sw0 default %T\n", k, x)
	case T38:
		fmt.Printf("%d sw0 c1 %T\n", k, x)
	case fmt.Stringer, I2:
		fmt.Printf("%d sw0 c3 %T\n", k, x)
	case T22:
		fmt.Printf("%d sw0 c4 %T\n", k, x)
	case T16:
		fmt.Printf("%d sw0 c5 %T\n", k, x)
	case interface {
		M0() int
		M2(int) int
	}:
		fmt.Printf("%d sw0 c6 %T\n", k, x)
	case *T11[any]:
		fmt.Printf("%d sw0 c7 %T\n", k, x)
	case *T9[int]:
		fmt.Printf("%d sw0 c8 %T\n", k, x)
	case *T24:
		fmt.Printf("%d sw0 c9 %T\n", k, x)
	case T5:
		fmt.Printf("%d sw0 c10 %T\n", k, x)
	case *T30:
		fmt.Printf("%d sw0 c11 %T\n", k, x)
	case struct{}, *T54[[]int]:
		fmt.Printf("%d sw0 c13 %T\n", k, x)
	case T44:
		fmt.Printf("%d sw0 c14 %T\n", k, x)
	case int, T46, struct {
		A int
		B string
	}:
		fmt.Printf("%d sw0 c17 %T\n", k, x)
	case T29:
		fmt.Printf("%d sw0 c18 %T\n", k, x)
	case I2S, *T32:
		fmt.Printf("%d sw0 c20 %T\n", k, x)
	case *T43:
		fmt.Printf("%d sw0 c21 %T\n", k, x)
	case *T44:
		fmt.Printf("%d sw0 c22 %T\n", k, x)
	case T42, T6:
		fmt.Printf("%d sw0 c24 %T\n", k, x)
	case T50:
		fmt.Printf("%d sw0 c25 %T\n", k, x)
	case *T50:
		fmt.Printf("%d sw0 c26 %T\n", k, x)
	}
}

func sw1(k int, v any) {
	switch x := v.(type) {
	default:
		fmt.Printf("%d sw1 default %T\n", k, x)
	case T14, interface{ Unwrap() error }:
		fmt.Printf("%d sw1 c2 %T\n", k, x)
	case fmt.Stringer:
		fmt.Printf("%d sw1 c3 %T\n", k, x)
	case *T41:
		fmt.Printf("%d sw1 c4 %T\n", k, x)
	case *T49:
		fmt.Printf("%d sw1 c5 %T\n", k, x)
	case T38, [2]int:
		fmt.Printf("%d sw1 c7 %T\n", k, x)
	case T20, T10:
		fmt.Printf("%d sw1 c9 %T\n", k, x)
	case *T44:
		fmt.Printf("%d sw1 c10 %T\n", k, x)
	case T40:
		fmt.Printf("%d sw1 c11 %T\n", k, x)
	case *T54[[]int]:
		fmt.Printf("%d sw1 c12 %T\n", k, x)
	case interface {
		M0() int
		M2(int) int
	}:
		fmt.Printf("%d sw1 c13 %T\n", k, x)
	case *T33:
		fmt.Printf("%d sw1 c14 %T\n", k, x)
	case *T25:
		fmt.Printf("%d sw1 c15 %T\n", k, x)
	case *T19[any], T44, T43:
		fmt.Printf("%d sw1 c18 %T\n", k, x)
	case byte:
		fmt.Printf("%d sw1 c19 %T\n", k, x)
	case T54[[]int]:
		fmt.Printf("%d sw1 c20 %T\n", k, x)
	case IP:
		fmt.Printf("%d sw1 c21 %T\n", k, x)
	case bool:
		fmt.Printf("%d sw1 c22 %T\n", k, x)
	case chan int, T3:
		fmt.Printf("%d sw1 c24 %T\n", k, x)
	case *T0, *T43:
		fmt.Printf("%d sw1 c26 %T\n", k, x)
	}
}

func sw2(k int, v any) {
	switch x := v.(type) {
	default:
		fmt.Printf("%d sw2 default %T\n", k, x)
	case *T30, *T17, T59:
		fmt.Printf("%d sw2 c3 %T\n", k, x)
	case T43, *T1, T6:
		fmt.Printf("%d sw2 c6 %T\n", k, x)
	case struct{}, *T40, T32:
		fmt.Printf("%d sw2 c9 %T\n", k, x)
	case *T14:
		fmt.Printf("%d sw2 c10 %T\n", k, x)
	case T31:
		fmt.Printf("%d sw2 c11 %T\n", k, x)
	case *T3:
		fmt.Printf("%d sw2 c12 %T\n", k, x)
	case *T37:
		fmt.Printf("%d sw2 c13 %T\n", k, x)
	case *T12:
		fmt.Printf("%d sw2 c14 %T\n", k, x)
	case IG[int], *T55:
		fmt.Printf("%d sw2 c16 %T\n", k, x)
	case byte, T2, *T43:
		fmt.Printf("%d sw2 c19 %T\n", k, x)
	case T55, *T36:
		fmt.Printf("%d sw2 c21 %T\n", k, x)
	case T24, T45:
		fmt.Printf("%d sw2 c23 %T\n", k, x)
	case T28, *T25, map[string]int:
		fmt.Printf("%d sw2 c26 %T\n", k, x)
	}
}

func sw3(k int, v any) {
	switch x := v.(type) {
	default:
		fmt.Printf("%d sw3 default %T\n", k, x)
	case *T47, T59, *T38:
		fmt.Printf("%d sw3 c3 %T\n", k, x)
	case *T16:
		fmt.Printf("%d sw3 c4 %T\n", k, x)
	case *T24:
		fmt.Printf("%d sw3 c5 %T\n", k, x)
	case IP, *T46, interface{ Unwrap() error }:
		fmt.Printf("%d sw3 c8 %T\n", k, x)
	case *T1, T44:
		fmt.Printf("%d sw3 c10 %T\n", k, x)
	case bool:
		fmt.Printf("%d sw3 c11 %T\n", k, x)
	case *T30:
		fmt.Printf("%d sw3 c12 %T\n", k, x)
	case T46:
		fmt.Printf("%d sw3 c13 %T\n", k, x)
	case T26:
		fmt.Printf("%d sw3 c14 %T\n", k, x)
	case *T21, int, T21:
		fmt.Printf("%d sw3 c17 %T\n", k, x)
	case T11[any]:
		fmt.Printf("%d sw3 c18 %T\n", k, x)
	case []int:
		fmt.Printf("%d sw3 c19 %T\n", k, x)
	case T23:
		fmt.Printf("%d sw3 c20 %T\n", k, x)
	case T1, *T52:
		fmt.Printf("%d sw3 c22 %T\n", k, x)
	case *T31, *T6:
		fmt.Printf("%d sw3 c24 %T\n", k, x)
	case error:
		fmt.Printf("%d sw3 c25 %T\n", k, x)
	case T33:
		fmt.Printf("%d sw3 c26 %T\n", k, x)
	}
}

func sw4(k int, v any) {
	switch x := v.(type) {
	case *T43:
		fmt.Printf("%d sw4 c1 %T\n", k, x)
	case T54[[]int]:
		fmt.Printf("%d sw4 c2 %T\n", k, x)
	case T8, IP, T26:
		fmt.Printf("%d sw4 c5 %T\n", k, x)
	default:
		fmt.Printf("%d sw4 default %T\n", k, x)
	case *T56, T40:
		fmt.Printf("%d sw4 c7 %T\n", k, x)
	case struct{}:
		fmt.Printf("%d sw4 c8 %T\n", k, x)
	case T10:
		fmt.Printf("%d sw4 c9 %T\n", k, x)
	case T6:
		fmt.Printf("%d sw4 c10 %T\n", k, x)
	case T9[int], error:
		fmt.Printf("%d sw4 c12 %T\n", k, x)
	case byte:
		fmt.Printf("%d sw4 c13 %T\n", k, x)
	case T38:
		fmt.Printf("%d sw4 c14 %T\n", k, x)
	case *T25, T25:
		fmt.Printf("%d sw4 c16 %T\n", k, x)
	case *T27:
		fmt.Printf("%d sw4 c17 %T\n", k, x)
	case I1:
		fmt.Printf("%d sw4 c18 %T\n", k, x)
	case *T20:
		fmt.Printf("%d sw4 c19 %T\n", k, x)
	case IES:
		fmt.Printf("%d sw4 c20 %T\n", k, x)
	case IG[int]:
		fmt.Printf("%d sw4 c21 %T\n", k, x)
	case interface{ M1() string }:
		fmt.Printf("%d sw4 c22 %T\n", k, x)
	case T15, T44, T58[int]:
		fmt.Printf("%d sw4 c25 %T\n", k, x)
	case map[string]int:
		fmt.Printf("%d sw4 c26 %T\n", k, x)
	}
}

func sw5(k int, v any) {
	switch x := v.(type) {
	default:
		fmt.Printf("%d sw5 default %T\n", k, x)
	case T41, *T0:
		fmt.Printf("%d sw5 c2 %T\n", k, x)
	case *T40:
		fmt.Printf("%d sw5 c3 %T\n", k, x)
	case T14, *T38:
		fmt.Printf("%d sw5 c5 %T\n", k, x)
	case T19[any]:
		fmt.Printf("%d sw5 c6 %T\n", k, x)
	case T46:
		fmt.Printf("%d sw5 c7 %T\n", k, x)
	case *T29, I2S:
		fmt.Printf("%d sw5 c9 %T\n", k, x)
	case *T15:
		fmt.Printf("%d sw5 c10 %T\n", k, x)
	case T6, I0L, *T28:
		fmt.Printf("%d sw5 c13 %T\n", k, x)
	case *T19[any]:
		fmt.Printf("%d sw5 c14 %T\n", k, x)
	case *T39:
		fmt.Printf("%d sw5 c15 %T\n", k, x)
	case *T2, T11[any], *T9[int]:
		fmt.Printf("%d sw5 c18 %T\n", k, x)
	case *T30:
		fmt.Printf("%d sw5 c19 %T\n", k, x)
	case *T42, T0:
		fmt.Printf("%d sw5 c21 %T\n", k, x)
	case I1, *T14, T49:
		fmt.Printf("%d sw5 c24 %T\n", k, x)
	case IL:
		fmt.Printf("%d sw5 c25 %T\n", k, x)
	case *T25:
		fmt.Printf("%d sw5 c26 %T\n", k, x)
	}
}

func main() {
	var vs []any
	vs = append(vs, T0(true))
	vs = append(vs, ptrTo(T0(true)))
	vs = append(vs, T1{"k": 1})
	vs = append(vs, T1(nil))
	vs = append(vs, ptrTo(T1{"k": 1}))
	vs = append(vs, T2{1, 2})
	vs = append(vs, T2(nil))
	vs = append(vs, T2{})
	vs = append(vs, ptrTo(T2{1, 2}))
	vs = append(vs, (*T2)(nil))
	vs = append(vs, T3("a"))
	vs = append(vs, T3("b"))
	vs = append(vs, ptrTo(T3("a")))
	vs = append(vs, T4{1, nil})
	vs = append(vs, T4{2, []int{3}})
	vs = append(vs, ptrTo(T4{1, nil}))
	vs = append(vs, T5{"k": 1})
	vs = append(vs, T5(nil))
	vs = append(vs, ptrTo(T5{"k": 1}))
	vs = append(vs, T6{T2: T2{1, 2}, T4: T4{1, nil}})
	vs = append(vs, T6{})
	vs = append(vs, ptrTo(T6{T2: T2{1, 2}, T4: T4{1, nil}}))
	vs = append(vs, (*T6)(nil))
	vs = append(vs, T7{1})
	vs = append(vs, T7{[]int{1}})
	vs = append(vs, T7{})
	vs = append(vs, ptrTo(T7{1}))
	vs = append(vs, (*T7)(nil))
	vs = append(vs, T8{1, "x"})
	vs = append(vs, T8{})
	vs = append(vs, ptrTo(T8{1, "x"}))
	vs = append(vs, (*T8)(nil))
	vs = append(vs, T9[int](nil))
	vs = append(vs, ptrTo(T9[int](nil)))
	vs = append(vs, (*T9[int])(nil))
	vs = append(vs, T10("a"))
	vs = append(vs, T10("b"))
	vs = append(vs, ptrTo(T10("a")))
	vs = append(vs, T11[any]{})
	vs = append(vs, ptrTo(T11[any]{}))
	vs = append(vs, T12{1, 2})
	vs = append(vs, T12(nil))
	vs = append(vs, T12{})
	vs = append(vs, ptrTo(T12{1, 2}))
	vs = append(vs, (*T12)(nil))
	vs = append(vs, T13{1})
	vs = append(vs, T13{[]int{1}})
	vs = append(vs, T13{})
	vs = append(vs, ptrTo(T13{1}))
	vs = append(vs, T14{1})
	vs = append(vs, T14{"q"})
	vs = append(vs, ptrTo(T14{1}))
	vs = append(vs, (*T14)(nil))
	vs = append(vs, T15(9))
	vs = append(vs, ptrTo(T15(9)))
	vs = append(vs, (*T15)(nil))
	vs = append(vs, T16{T3: T3("a"), T14: ptrTo(T14{1})})
	vs = append(vs, ptrTo(T16{T3: T3("a"), T14: ptrTo(T14{1})}))
	vs = append(vs, (*T16)(nil))
	vs = append(vs, T17{1, nil})
	vs = append(vs, T17{2, []int{3}})
	vs = append(vs, ptrTo(T17{1, nil}))
	vs = append(vs, (*T17)(nil))
	vs = append(vs, T18[T0]{})
	vs = append(vs, ptrTo(T18[T0]{}))
	vs = append(vs, (*T18[T0])(nil))
	vs = append(vs, T19[any]{})
	vs = append(vs, ptrTo(T19[any]{}))
	vs = append(vs, T20{T8: ptrTo(T8{1, "x"}), T17: T17{1, nil}})
	vs = append(vs, ptrTo(T20{T8: ptrTo(T8{1, "x"}), T17: T17{1, nil}}))
	vs = append(vs, T21{T8: ptrTo(T8{1, "x"})})
	vs = append(vs, ptrTo(T21{T8: ptrTo(T8{1, "x"})}))
	vs = append(vs, T22{1, "x"})
	vs = append(vs, T22{})
	vs = append(vs, ptrTo(T22{1, "x"}))
	vs = append(vs, T23{T10: T10("a")})
	vs = append(vs, T23{})
	vs = append(vs, ptrTo(T23{T10: T10("a")}))
	vs = append(vs, (*T23)(nil))
	vs = append(vs, T24{1})
	vs = append(vs, T24{"q"})
	vs = append(vs, ptrTo(T24{1}))
	vs = append(vs, T25{T8: T8{1, "x"}, T7: T7{1}})
	vs = append(vs, T25{})
	vs = append(vs, ptrTo(T25{T8: T8{1, "x"}, T7: T7{1}}))
	vs = append(vs, T26(1.5))
	vs = append(vs, ptrTo(T26(1.5)))
	vs = append(vs, T27{T0: ptrTo(T0(true))})
	vs = append(vs, ptrTo(T27{T0: ptrTo(T0(true))}))
	vs = append(vs, T28(65))
	vs = append(vs, T28(7))
	vs = append(vs, ptrTo(T28(65)))
	vs = append(vs, T29(true))
	vs = append(vs, ptrTo(T29(true)))
	vs = append(vs, T30(65))
	vs = append(vs, T30(7))
	vs = append(vs, ptrTo(T30(65)))
	vs = append(vs, T31{1, nil})
	vs = append(vs, T31{2, []int{3}})
	vs = append(vs, ptrTo(T31{1, nil}))
	vs = append(vs, T32{T30: T30(65), T26: ptrTo(T26(1.5))})
	vs = append(vs, ptrTo(T32{T30: T30(65), T26: ptrTo(T26(1.5))}))
	vs = append(vs, T33(nil))
	vs = append(vs, ptrTo(T33(nil)))
	vs = append(vs, T34[T0]{})
	vs = append(vs, ptrTo(T34[T0]{}))
	vs = append(vs, T35{"k": 1})
	vs = append(vs, T35(nil))
	vs = append(vs, ptrTo(T35{"k": 1}))
	vs = append(vs, T36{T10: ptrTo(T10("a")), T33: T33(nil)})
	vs = append(vs, ptrTo(T36{T10: ptrTo(T10("a")), T33: T33(nil)}))
	vs = append(vs, (*T36)(nil))
	vs = append(vs, T37{T26: T26(1.5)})
	vs = append(vs, T37{})
	vs = append(vs, ptrTo(T37{T26: T26(1.5)}))
	vs = append(vs, T38(nil))
	vs = append(vs, ptrTo(T38(nil)))
	vs = append(vs, (*T38)(nil))
	vs = append(vs, T39{T29: ptrTo(T29(true))})
	vs = append(vs, ptrTo(T39{T29: ptrTo(T29(true))}))
	vs = append(vs, T40{1, 2})
	vs = append(vs, T40{})
	vs = append(vs, ptrTo(T40{1, 2}))
	vs = append(vs, (*T40)(nil))
	vs = append(vs, T41{T22: ptrTo(T22{1, "x"})})
	vs = append(vs, ptrTo(T41{T22: ptrTo(T22{1, "x"})}))
	vs = append(vs, T42{T4: T4{1, nil}, T7: ptrTo(T7{1})})
	vs = append(vs, ptrTo(T42{T4: T4{1, nil}, T7: ptrTo(T7{1})}))
	vs = append(vs, T43{1, 2})
	vs = append(vs, T43(nil))
	vs = append(vs, T43{})
	vs = append(vs, ptrTo(T43{1, 2}))
	vs = append(vs, (*T43)(nil))
	vs = append(vs, T44(66))
	vs = append(vs, ptrTo(T44(66)))
	vs = append(vs, (*T44)(nil))
	vs = append(vs, T45{1, nil})
	vs = append(vs, T45{2, []int{3}})
	vs = append(vs, ptrTo(T45{1, nil}))
	vs = append(vs, T46{T38: T38(nil)})
	vs = append(vs, T46{})
	vs = append(vs, ptrTo(T46{T38: T38(nil)}))
	vs = append(vs, T47{1})
	vs = append(vs, T47{"q"})
	vs = append(vs, ptrTo(T47{1}))
	vs = append(vs, (*T47)(nil))
	vs = append(vs, T48{"k": 1})
	vs = append(vs, T48(nil))
	vs = append(vs, ptrTo(T48{"k": 1}))
	vs = append(vs, T49(1+2i))
	vs = append(vs, ptrTo(T49(1+2i)))
	vs = append(vs, (*T49)(nil))
	vs = append(vs, T50(true))
	vs = append(vs, ptrTo(T50(true)))
	vs = append(vs, T51{1, nil})
	vs = append(vs, T51{2, []int{3}})
	vs = append(vs, ptrTo(T51{1, nil}))
	vs = append(vs, T52(nil))
	vs = append(vs, ptrTo(T52(nil)))
	vs = append(vs, T53(9))
	vs = append(vs, ptrTo(T53(9)))
	vs = append(vs, (*T53)(nil))
	vs = append(vs, T54[[]int]{})
	vs = append(vs, ptrTo(T54[[]int]{}))
	vs = append(vs, (*T54[[]int])(nil))
	vs = append(vs, T55{})
	vs = append(vs, ptrTo(T55{}))
	vs = append(vs, (*T55)(nil))
	vs = append(vs, T56("xy"))
	vs = append(vs, T56(nil))
	vs = append(vs, ptrTo(T56("xy")))
	vs = append(vs, T57(3))
	vs = append(vs, T57(4))
	vs = append(vs, ptrTo(T57(3)))
	vs = append(vs, T58[int]{})
	vs = append(vs, ptrTo(T58[int]{}))
	vs = append(vs, T59{1, 2})
	vs = append(vs, T59(nil))
	vs = append(vs, T59{})
	vs = append(vs, ptrTo(T59{1, 2}))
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

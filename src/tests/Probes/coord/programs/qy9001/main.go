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

type T0 map[string]int

type T1 complex128

type T2 uint64

func (*T2) M3(v ...int) (int, error) { return len(v) + 1, nil }

func (T2) M2(a int) int { return a + 2 }

func (T2) String() string { return "S3" }

type T3 struct {
	T0
	*T2
	C int
}

func (*T3) M4(p *int) *int { *p += 4; return p }

func (*T3) String() string { return "S5" }

func (T3) Unwrap() error { return nil }

type T4[E any] [2]E

type T5 struct {
	T1
	I2
}

func (*T5) String() string { return "S7" }

func (T5) M3(v ...int) (int, error) { return len(v) + 8, nil }

type T6 [2]int

func (*T6) M3(v ...int) (int, error) { return len(v) + 9, nil }

type T7 struct {
	A int
	B string
}

type T8 struct{ I any }

func (T8) Len() int { return 10 * 2 }

func (T8) M1() string { return "m11" }

type T9 struct {
	T1
	error
}

func (T9) String() string { return "S12" }

type T10 struct {
	T0
	T6
	C int
}

type T11 []int

func (*T11) M1() string { return "m13" }

type T12 func(int) int

func (*T12) M1() string { return "m14" }

func (T12) M0() int { return 15 }

func (T12) Error() string { return "E16" }

type T13[E any] struct {
	N int
	P *E
}

func (T13[E]) Unwrap() error { return nil }

func (*T13[E]) M3(v ...int) (int, error) { return len(v) + 18, nil }

type T14 []byte

func (*T14) String() string { return "S19" }

func (T14) Unwrap() error { return nil }

type T15[E any] [2]E

func (T15[E]) Error() string { return "E21" }

type T16[E any] struct {
	N int
	P *E
}

func (*T16[E]) M4(p *int) *int { *p += 22; return p }

type T17 int

func (T17) M0() int { return 23 }

func (*T17) M2(a int) int { return a + 24 }

type T18 struct {
	T7
	*T1
}

type T19 byte

func (T19) M0() int { return 25 }

type T20 string

func (T20) M4(p *int) *int { *p += 26; return p }

func (*T20) Unwrap() error { return nil }

func (*T20) Set(a int) { seen = append(seen, a+28) }

type T21[E any] [2]E

type T22[E any] map[string]E

func (*T22[E]) M0() int { return 29 }

func (T22[E]) M1() string { return "m30" }

func (T22[E]) M2(a int) int { return a + 31 }

func (T22[E]) String() string { return "S32" }

type T23 struct {
	*T1
	*T20
}

func (T23) Error() string { return "E33" }

type T24 struct {
	T12
	fmt.Stringer
}

type T25 uint64

func (T25) Error() string { return "E34" }

func (*T25) M1() string { return "m35" }

type T26[E any] func(E)

func (*T26[E]) Unwrap() error { return nil }

func (*T26[E]) M1() string { return "m37" }

func (T26[E]) Error() string { return "E38" }

type T27 []int

func (*T27) M1() string { return "m39" }

func (T27) M4(p *int) *int { *p += 40; return p }

type T28 [2]int

func (T28) String() string { return "S41" }

func (T28) M4(p *int) *int { *p += 42; return p }

func (T28) Unwrap() error { return nil }

type T29 chan int

func (*T29) String() string { return "S44" }

type T30[E any] func(E)

type T31 struct {
	T6
	T1
	I2
}

type T32 []byte

func (*T32) M4(p *int) *int { *p += 45; return p }

func (T32) M1() string { return "m46" }

func (T32) M2(a int) int { return a + 47 }

func (T32) Unwrap() error { return nil }

type T33 struct {
	*T14
	error
}

type T34 struct {
	p int
	Q []int
}

func (*T34) Unwrap() error { return nil }

func (T34) M4(p *int) *int { *p += 50; return p }

func (T34) Set(a int) { seen = append(seen, a+51) }

type T35 complex128

func (T35) M2(a int) int { return a + 52 }

type T36 complex128

func (T36) Error() string { return "E53" }

func (T36) String() string { return "S54" }

func (*T36) M3(v ...int) (int, error) { return len(v) + 55, nil }

func (T36) Set(a int) { seen = append(seen, a+56) }

type T37 complex128

func (T37) M3(v ...int) (int, error) { return len(v) + 57, nil }

func (T37) Set(a int) { seen = append(seen, a+58) }

type T38 struct {
	T7
	T28
	fmt.Stringer
}

type T39 struct {
	T7
	T2
	error
}

type T40[E any] [2]E

func (T40[E]) Set(a int) { seen = append(seen, a+59) }

func (*T40[E]) M1() string { return "m60" }

func (*T40[E]) Unwrap() error { return nil }

func (*T40[E]) M3(v ...int) (int, error) { return len(v) + 62, nil }

type T41 byte

func (T41) Unwrap() error { return nil }

type T42 chan int

func (T42) priv() int { return 64 * 3 }

type T43 struct{ I any }

func (T43) priv() int { return 65 * 3 }

type T44 struct {
	T6
	*T14
}

type T45 int

func (*T45) M4(p *int) *int { *p += 66; return p }

func (T45) M1() string { return "m67" }

func (T45) Len() int { return 68 * 2 }

type T46 byte

func (*T46) Len() int { return 69 * 2 }

func (*T46) M4(p *int) *int { *p += 70; return p }

type T47 struct {
	*T42
	T34
	C int
}

func (T47) M3(v ...int) (int, error) { return len(v) + 71, nil }

type T48 [1]any

func (*T48) M2(a int) int { return a + 72 }

func (*T48) Set(a int) { seen = append(seen, a+73) }

type T49 struct {
	*T28
	*T43
	I2
}

type T50 struct{}

func (T50) M2(a int) int { return a + 74 }

func (T50) priv() int { return 75 * 3 }

func (T50) Set(a int) { seen = append(seen, a+76) }

type T51[E any] func(E)

func (T51[E]) Error() string { return "E77" }

type T52 struct {
	*T25
	*T14
	C int
}

func (*T52) M1() string { return "m78" }

func (*T52) Len() int { return 79 * 2 }

func (*T52) M2(a int) int { return a + 80 }

func (*T52) Set(a int) { seen = append(seen, a+81) }

type T53 struct {
	*T48
}

func (*T53) String() string { return "S82" }

func (T53) Len() int { return 83 * 2 }

func (T53) Set(a int) { seen = append(seen, a+84) }

func (*T53) M4(p *int) *int { *p += 85; return p }

type T54 map[string]int

func (*T54) M3(v ...int) (int, error) { return len(v) + 86, nil }

func (*T54) M0() int { return 87 }

func (T54) M4(p *int) *int { *p += 88; return p }

type T55 [1]any

func (*T55) priv() int { return 89 * 3 }

type T56 []byte

func (T56) Set(a int) { seen = append(seen, a+90) }

func (T56) String() string { return "S91" }

func (T56) priv() int { return 92 * 3 }

func (*T56) M4(p *int) *int { *p += 93; return p }

type T57[E any] struct {
	N int
	P *E
}

func (T57[E]) Set(a int) { seen = append(seen, a+94) }

type T58 int

func (T58) priv() int { return 95 * 3 }

func (T58) M4(p *int) *int { *p += 96; return p }

func (T58) Error() string { return "E97" }

func (T58) M3(v ...int) (int, error) { return len(v) + 98, nil }

type T59 [1]any

func (T59) String() string { return "S99" }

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
	case T1, *T57[T0], bool:
		fmt.Printf("%d sw0 c3 %T\n", k, x)
	default:
		fmt.Printf("%d sw0 default %T\n", k, x)
	case ISet:
		fmt.Printf("%d sw0 c4 %T\n", k, x)
	case T5:
		fmt.Printf("%d sw0 c5 %T\n", k, x)
	case T18:
		fmt.Printf("%d sw0 c6 %T\n", k, x)
	case T34, T23:
		fmt.Printf("%d sw0 c8 %T\n", k, x)
	case *T44, *T34, T21[T0]:
		fmt.Printf("%d sw0 c11 %T\n", k, x)
	case *T33:
		fmt.Printf("%d sw0 c12 %T\n", k, x)
	case *T37:
		fmt.Printf("%d sw0 c13 %T\n", k, x)
	case T45:
		fmt.Printf("%d sw0 c14 %T\n", k, x)
	case *T23, IES, T50:
		fmt.Printf("%d sw0 c17 %T\n", k, x)
	case *T15[any]:
		fmt.Printf("%d sw0 c18 %T\n", k, x)
	case struct {
		A int
		B string
	}, T6, *T5:
		fmt.Printf("%d sw0 c21 %T\n", k, x)
	case IG[int]:
		fmt.Printf("%d sw0 c22 %T\n", k, x)
	case *T2:
		fmt.Printf("%d sw0 c23 %T\n", k, x)
	case T14, T46, [2]int:
		fmt.Printf("%d sw0 c26 %T\n", k, x)
	}
}

func sw1(k int, v any) {
	switch x := v.(type) {
	case *T32:
		fmt.Printf("%d sw1 c1 %T\n", k, x)
	default:
		fmt.Printf("%d sw1 default %T\n", k, x)
	case T52:
		fmt.Printf("%d sw1 c2 %T\n", k, x)
	case rune:
		fmt.Printf("%d sw1 c3 %T\n", k, x)
	case *T26[T0]:
		fmt.Printf("%d sw1 c4 %T\n", k, x)
	case T38:
		fmt.Printf("%d sw1 c5 %T\n", k, x)
	case interface {
		M0() int
		M2(int) int
	}:
		fmt.Printf("%d sw1 c6 %T\n", k, x)
	case T18:
		fmt.Printf("%d sw1 c7 %T\n", k, x)
	case *T25, I0, *T42:
		fmt.Printf("%d sw1 c10 %T\n", k, x)
	case [2]int, IG[int]:
		fmt.Printf("%d sw1 c12 %T\n", k, x)
	case T53:
		fmt.Printf("%d sw1 c13 %T\n", k, x)
	case *T44, IES, *T29:
		fmt.Printf("%d sw1 c16 %T\n", k, x)
	case T51[[]int]:
		fmt.Printf("%d sw1 c17 %T\n", k, x)
	case T11, T33, [1]any:
		fmt.Printf("%d sw1 c20 %T\n", k, x)
	case T0:
		fmt.Printf("%d sw1 c21 %T\n", k, x)
	case *T22[*int], *T3, *T41:
		fmt.Printf("%d sw1 c24 %T\n", k, x)
	case *T35:
		fmt.Printf("%d sw1 c25 %T\n", k, x)
	case *T6:
		fmt.Printf("%d sw1 c26 %T\n", k, x)
	}
}

func sw2(k int, v any) {
	switch x := v.(type) {
	case *T12:
		fmt.Printf("%d sw2 c1 %T\n", k, x)
	case T26[T0], *T0, T14:
		fmt.Printf("%d sw2 c4 %T\n", k, x)
	default:
		fmt.Printf("%d sw2 default %T\n", k, x)
	case *T7:
		fmt.Printf("%d sw2 c5 %T\n", k, x)
	case T1:
		fmt.Printf("%d sw2 c6 %T\n", k, x)
	case *T43, *T47, T36:
		fmt.Printf("%d sw2 c9 %T\n", k, x)
	case *T52:
		fmt.Printf("%d sw2 c10 %T\n", k, x)
	case T29, *T46, *T41:
		fmt.Printf("%d sw2 c13 %T\n", k, x)
	case T19, *T26[T0]:
		fmt.Printf("%d sw2 c15 %T\n", k, x)
	case T12:
		fmt.Printf("%d sw2 c16 %T\n", k, x)
	case *T21[T0], interface{ Unwrap() error }, *T15[any]:
		fmt.Printf("%d sw2 c19 %T\n", k, x)
	case *T20:
		fmt.Printf("%d sw2 c20 %T\n", k, x)
	case T58:
		fmt.Printf("%d sw2 c21 %T\n", k, x)
	case T39:
		fmt.Printf("%d sw2 c22 %T\n", k, x)
	case bool:
		fmt.Printf("%d sw2 c23 %T\n", k, x)
	case rune:
		fmt.Printf("%d sw2 c24 %T\n", k, x)
	case T56, interface {
		M0() int
		M2(int) int
	}:
		fmt.Printf("%d sw2 c26 %T\n", k, x)
	}
}

func sw3(k int, v any) {
	switch x := v.(type) {
	case *T7:
		fmt.Printf("%d sw3 c1 %T\n", k, x)
	case T43, *T1:
		fmt.Printf("%d sw3 c3 %T\n", k, x)
	case *T25:
		fmt.Printf("%d sw3 c4 %T\n", k, x)
	case T47:
		fmt.Printf("%d sw3 c5 %T\n", k, x)
	case T56:
		fmt.Printf("%d sw3 c6 %T\n", k, x)
	default:
		fmt.Printf("%d sw3 default %T\n", k, x)
	case I01, *T59, T7:
		fmt.Printf("%d sw3 c9 %T\n", k, x)
	case IG[int]:
		fmt.Printf("%d sw3 c10 %T\n", k, x)
	case I2S:
		fmt.Printf("%d sw3 c11 %T\n", k, x)
	case T10:
		fmt.Printf("%d sw3 c12 %T\n", k, x)
	case T24:
		fmt.Printf("%d sw3 c13 %T\n", k, x)
	case *T42:
		fmt.Printf("%d sw3 c14 %T\n", k, x)
	case IL, T38:
		fmt.Printf("%d sw3 c16 %T\n", k, x)
	case *T8, *T4[*int], fmt.Stringer:
		fmt.Printf("%d sw3 c19 %T\n", k, x)
	case [1]any, T22[*int]:
		fmt.Printf("%d sw3 c21 %T\n", k, x)
	case nil:
		fmt.Printf("%d sw3 c22 %T\n", k, x)
	case *T36, bool:
		fmt.Printf("%d sw3 c24 %T\n", k, x)
	case T52:
		fmt.Printf("%d sw3 c25 %T\n", k, x)
	case []int:
		fmt.Printf("%d sw3 c26 %T\n", k, x)
	}
}

func sw4(k int, v any) {
	switch x := v.(type) {
	case T51[[]int], T1, T32:
		fmt.Printf("%d sw4 c3 %T\n", k, x)
	default:
		fmt.Printf("%d sw4 default %T\n", k, x)
	case T16[string], *T3:
		fmt.Printf("%d sw4 c5 %T\n", k, x)
	case T11:
		fmt.Printf("%d sw4 c6 %T\n", k, x)
	case I0L, T46, T44:
		fmt.Printf("%d sw4 c9 %T\n", k, x)
	case *T6:
		fmt.Printf("%d sw4 c10 %T\n", k, x)
	case byte, *T30[int], *T53:
		fmt.Printf("%d sw4 c13 %T\n", k, x)
	case T17:
		fmt.Printf("%d sw4 c14 %T\n", k, x)
	case T20:
		fmt.Printf("%d sw4 c15 %T\n", k, x)
	case *T0, T27, I0:
		fmt.Printf("%d sw4 c18 %T\n", k, x)
	case T19:
		fmt.Printf("%d sw4 c19 %T\n", k, x)
	case *T12, T42:
		fmt.Printf("%d sw4 c21 %T\n", k, x)
	case *T41:
		fmt.Printf("%d sw4 c22 %T\n", k, x)
	case int:
		fmt.Printf("%d sw4 c23 %T\n", k, x)
	case *T46:
		fmt.Printf("%d sw4 c24 %T\n", k, x)
	case *T35, T9:
		fmt.Printf("%d sw4 c26 %T\n", k, x)
	}
}

func sw5(k int, v any) {
	switch x := v.(type) {
	case T37, *T7, I0L:
		fmt.Printf("%d sw5 c3 %T\n", k, x)
	default:
		fmt.Printf("%d sw5 default %T\n", k, x)
	case T43:
		fmt.Printf("%d sw5 c4 %T\n", k, x)
	case *T16[string]:
		fmt.Printf("%d sw5 c5 %T\n", k, x)
	case *T20:
		fmt.Printf("%d sw5 c6 %T\n", k, x)
	case *T57[T0]:
		fmt.Printf("%d sw5 c7 %T\n", k, x)
	case *T21[T0]:
		fmt.Printf("%d sw5 c8 %T\n", k, x)
	case *T45, *T36, T32:
		fmt.Printf("%d sw5 c11 %T\n", k, x)
	case T22[*int]:
		fmt.Printf("%d sw5 c12 %T\n", k, x)
	case T21[T0]:
		fmt.Printf("%d sw5 c13 %T\n", k, x)
	case I3:
		fmt.Printf("%d sw5 c14 %T\n", k, x)
	case string, I01:
		fmt.Printf("%d sw5 c16 %T\n", k, x)
	case *T38, *T56, *T19:
		fmt.Printf("%d sw5 c19 %T\n", k, x)
	case bool, T15[any], T36:
		fmt.Printf("%d sw5 c22 %T\n", k, x)
	case *T46, *T2:
		fmt.Printf("%d sw5 c24 %T\n", k, x)
	case T57[T0]:
		fmt.Printf("%d sw5 c25 %T\n", k, x)
	case T11:
		fmt.Printf("%d sw5 c26 %T\n", k, x)
	}
}

func main() {
	var vs []any
	vs = append(vs, T0{"k": 1})
	vs = append(vs, T0(nil))
	vs = append(vs, ptrTo(T0{"k": 1}))
	vs = append(vs, T1(1+2i))
	vs = append(vs, ptrTo(T1(1+2i)))
	vs = append(vs, T2(9))
	vs = append(vs, ptrTo(T2(9)))
	vs = append(vs, T3{T0: T0{"k": 1}, T2: ptrTo(T2(9))})
	vs = append(vs, ptrTo(T3{T0: T0{"k": 1}, T2: ptrTo(T2(9))}))
	vs = append(vs, T4[*int]{})
	vs = append(vs, ptrTo(T4[*int]{}))
	vs = append(vs, T5{T1: T1(1 + 2i)})
	vs = append(vs, ptrTo(T5{T1: T1(1 + 2i)}))
	vs = append(vs, T6{1, 2})
	vs = append(vs, T6{})
	vs = append(vs, ptrTo(T6{1, 2}))
	vs = append(vs, T7{1, "x"})
	vs = append(vs, T7{})
	vs = append(vs, ptrTo(T7{1, "x"}))
	vs = append(vs, T8{1})
	vs = append(vs, T8{[]int{1}})
	vs = append(vs, T8{})
	vs = append(vs, ptrTo(T8{1}))
	vs = append(vs, (*T8)(nil))
	vs = append(vs, T9{T1: T1(1 + 2i)})
	vs = append(vs, ptrTo(T9{T1: T1(1 + 2i)}))
	vs = append(vs, T10{T0: T0{"k": 1}, T6: T6{1, 2}})
	vs = append(vs, T10{})
	vs = append(vs, ptrTo(T10{T0: T0{"k": 1}, T6: T6{1, 2}}))
	vs = append(vs, T11{1, 2})
	vs = append(vs, T11(nil))
	vs = append(vs, T11{})
	vs = append(vs, ptrTo(T11{1, 2}))
	vs = append(vs, (*T11)(nil))
	vs = append(vs, T12(nil))
	vs = append(vs, ptrTo(T12(nil)))
	vs = append(vs, T13[T0]{})
	vs = append(vs, ptrTo(T13[T0]{}))
	vs = append(vs, T14("xy"))
	vs = append(vs, T14(nil))
	vs = append(vs, ptrTo(T14("xy")))
	vs = append(vs, T15[any]{})
	vs = append(vs, ptrTo(T15[any]{}))
	vs = append(vs, (*T15[any])(nil))
	vs = append(vs, T16[string]{})
	vs = append(vs, ptrTo(T16[string]{}))
	vs = append(vs, T17(3))
	vs = append(vs, T17(4))
	vs = append(vs, ptrTo(T17(3)))
	vs = append(vs, T18{T7: T7{1, "x"}, T1: ptrTo(T1(1 + 2i))})
	vs = append(vs, ptrTo(T18{T7: T7{1, "x"}, T1: ptrTo(T1(1 + 2i))}))
	vs = append(vs, T19(65))
	vs = append(vs, T19(7))
	vs = append(vs, ptrTo(T19(65)))
	vs = append(vs, T20("a"))
	vs = append(vs, T20("b"))
	vs = append(vs, ptrTo(T20("a")))
	vs = append(vs, T21[T0]{})
	vs = append(vs, ptrTo(T21[T0]{}))
	vs = append(vs, T22[*int]{})
	vs = append(vs, ptrTo(T22[*int]{}))
	vs = append(vs, T23{T1: ptrTo(T1(1 + 2i)), T20: ptrTo(T20("a"))})
	vs = append(vs, ptrTo(T23{T1: ptrTo(T1(1 + 2i)), T20: ptrTo(T20("a"))}))
	vs = append(vs, (*T23)(nil))
	vs = append(vs, T24{T12: T12(nil)})
	vs = append(vs, ptrTo(T24{T12: T12(nil)}))
	vs = append(vs, T25(9))
	vs = append(vs, ptrTo(T25(9)))
	vs = append(vs, T26[T0](nil))
	vs = append(vs, ptrTo(T26[T0](nil)))
	vs = append(vs, T27{1, 2})
	vs = append(vs, T27(nil))
	vs = append(vs, T27{})
	vs = append(vs, ptrTo(T27{1, 2}))
	vs = append(vs, T28{1, 2})
	vs = append(vs, T28{})
	vs = append(vs, ptrTo(T28{1, 2}))
	vs = append(vs, (*T28)(nil))
	vs = append(vs, T29(nil))
	vs = append(vs, ptrTo(T29(nil)))
	vs = append(vs, (*T29)(nil))
	vs = append(vs, T30[int](nil))
	vs = append(vs, ptrTo(T30[int](nil)))
	vs = append(vs, T31{T6: T6{1, 2}, T1: T1(1 + 2i)})
	vs = append(vs, ptrTo(T31{T6: T6{1, 2}, T1: T1(1 + 2i)}))
	vs = append(vs, (*T31)(nil))
	vs = append(vs, T32("xy"))
	vs = append(vs, T32(nil))
	vs = append(vs, ptrTo(T32("xy")))
	vs = append(vs, T33{T14: ptrTo(T14("xy"))})
	vs = append(vs, ptrTo(T33{T14: ptrTo(T14("xy"))}))
	vs = append(vs, T34{1, nil})
	vs = append(vs, T34{2, []int{3}})
	vs = append(vs, ptrTo(T34{1, nil}))
	vs = append(vs, T35(1+2i))
	vs = append(vs, ptrTo(T35(1+2i)))
	vs = append(vs, T36(1+2i))
	vs = append(vs, ptrTo(T36(1+2i)))
	vs = append(vs, T37(1+2i))
	vs = append(vs, ptrTo(T37(1+2i)))
	vs = append(vs, T38{T7: T7{1, "x"}, T28: T28{1, 2}})
	vs = append(vs, ptrTo(T38{T7: T7{1, "x"}, T28: T28{1, 2}}))
	vs = append(vs, T39{T7: T7{1, "x"}, T2: T2(9)})
	vs = append(vs, ptrTo(T39{T7: T7{1, "x"}, T2: T2(9)}))
	vs = append(vs, T40[[]int]{})
	vs = append(vs, ptrTo(T40[[]int]{}))
	vs = append(vs, (*T40[[]int])(nil))
	vs = append(vs, T41(65))
	vs = append(vs, T41(7))
	vs = append(vs, ptrTo(T41(65)))
	vs = append(vs, (*T41)(nil))
	vs = append(vs, T42(nil))
	vs = append(vs, ptrTo(T42(nil)))
	vs = append(vs, T43{1})
	vs = append(vs, T43{[]int{1}})
	vs = append(vs, T43{})
	vs = append(vs, ptrTo(T43{1}))
	vs = append(vs, T44{T6: T6{1, 2}, T14: ptrTo(T14("xy"))})
	vs = append(vs, ptrTo(T44{T6: T6{1, 2}, T14: ptrTo(T14("xy"))}))
	vs = append(vs, T45(3))
	vs = append(vs, T45(4))
	vs = append(vs, ptrTo(T45(3)))
	vs = append(vs, T46(65))
	vs = append(vs, T46(7))
	vs = append(vs, ptrTo(T46(65)))
	vs = append(vs, T47{T42: ptrTo(T42(nil)), T34: T34{1, nil}})
	vs = append(vs, ptrTo(T47{T42: ptrTo(T42(nil)), T34: T34{1, nil}}))
	vs = append(vs, T48{1})
	vs = append(vs, T48{"q"})
	vs = append(vs, ptrTo(T48{1}))
	vs = append(vs, T49{T28: ptrTo(T28{1, 2}), T43: ptrTo(T43{1})})
	vs = append(vs, ptrTo(T49{T28: ptrTo(T28{1, 2}), T43: ptrTo(T43{1})}))
	vs = append(vs, (*T49)(nil))
	vs = append(vs, T50{})
	vs = append(vs, ptrTo(T50{}))
	vs = append(vs, T51[[]int](nil))
	vs = append(vs, ptrTo(T51[[]int](nil)))
	vs = append(vs, T52{T25: ptrTo(T25(9)), T14: ptrTo(T14("xy"))})
	vs = append(vs, ptrTo(T52{T25: ptrTo(T25(9)), T14: ptrTo(T14("xy"))}))
	vs = append(vs, T53{T48: ptrTo(T48{1})})
	vs = append(vs, ptrTo(T53{T48: ptrTo(T48{1})}))
	vs = append(vs, T54{"k": 1})
	vs = append(vs, T54(nil))
	vs = append(vs, ptrTo(T54{"k": 1}))
	vs = append(vs, T55{1})
	vs = append(vs, T55{"q"})
	vs = append(vs, ptrTo(T55{1}))
	vs = append(vs, T56("xy"))
	vs = append(vs, T56(nil))
	vs = append(vs, ptrTo(T56("xy")))
	vs = append(vs, T57[T0]{})
	vs = append(vs, ptrTo(T57[T0]{}))
	vs = append(vs, (*T57[T0])(nil))
	vs = append(vs, T58(3))
	vs = append(vs, T58(4))
	vs = append(vs, ptrTo(T58(3)))
	vs = append(vs, (*T58)(nil))
	vs = append(vs, T59{1})
	vs = append(vs, T59{"q"})
	vs = append(vs, ptrTo(T59{1}))
	vs = append(vs, (*T59)(nil))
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

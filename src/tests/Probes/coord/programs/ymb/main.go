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

type T0 string

type T1 [2]int

func (*T1) Unwrap() error { return nil }

type T2 struct {
	A int
	B string
}

func (T2) M4(p *int) *int { *p += 2; return p }

func (T2) String() string { return "S3" }

func (*T2) M3(v ...int) (int, error) { return len(v) + 4, nil }

type T3 struct {
	p int
	Q []int
}

func (T3) M4(p *int) *int { *p += 5; return p }

type T4 rune

func (*T4) M1() string { return "m6" }

type T5 complex128

func (T5) String() string { return "S7" }

type T6[E any] func(E)

func (*T6[E]) String() string { return "S8" }

func (T6[E]) M3(v ...int) (int, error) { return len(v) + 9, nil }

func (T6[E]) Unwrap() error { return nil }

type T7 complex128

func (*T7) Set(a int) { seen = append(seen, a+11) }

type T8 func(int) int

func (T8) Set(a int) { seen = append(seen, a+12) }

func (T8) priv() int { return 13 * 3 }

func (T8) M3(v ...int) (int, error) { return len(v) + 14, nil }

type T9 [1]any

func (*T9) M0() int { return 15 }

func (T9) Unwrap() error { return nil }

func (T9) M2(a int) int { return a + 17 }

func (T9) Set(a int) { seen = append(seen, a+18) }

type T10 struct {
	T4
	*T3
	I2
}

type T11 int

func (*T11) M1() string { return "m19" }

func (*T11) Len() int { return 20 * 2 }

func (T11) Error() string { return "E21" }

func (*T11) String() string { return "S22" }

type T12[E any] []E

func (*T12[E]) M1() string { return "m23" }

func (*T12[E]) Error() string { return "E24" }

func (*T12[E]) M4(p *int) *int { *p += 25; return p }

func (*T12[E]) Unwrap() error { return nil }

type T13 int

func (*T13) M2(a int) int { return a + 27 }

type T14 struct {
	T7
	C int
}

type T15[E any] struct {
	N int
	P *E
}

func (T15[E]) Len() int { return 28 * 2 }

func (*T15[E]) M2(a int) int { return a + 29 }

func (T15[E]) M3(v ...int) (int, error) { return len(v) + 30, nil }

type T16[E any] func(E)

func (*T16[E]) Unwrap() error { return nil }

func (T16[E]) M0() int { return 32 }

func (T16[E]) Set(a int) { seen = append(seen, a+33) }

func (*T16[E]) M1() string { return "m34" }

type T17 struct {
	*T9
	T5
	error
}

func (T17) priv() int { return 35 * 3 }

func (T17) Error() string { return "E36" }

type T18 byte

func (*T18) M0() int { return 37 }

type T19 string

func (T19) M1() string { return "m38" }

type T20 []byte

func (*T20) Unwrap() error { return nil }

func (T20) M3(v ...int) (int, error) { return len(v) + 40, nil }

type T21 string

func (*T21) M4(p *int) *int { *p += 41; return p }

func (T21) M0() int { return 42 }

type T22 rune

func (T22) M1() string { return "m43" }

func (T22) Len() int { return 44 * 2 }

func (*T22) priv() int { return 45 * 3 }

func (T22) Error() string { return "E46" }

type T23[E any] []E

func (*T23[E]) M4(p *int) *int { *p += 47; return p }

func (T23[E]) priv() int { return 48 * 3 }

func (T23[E]) String() string { return "S49" }

type T24[E any] struct {
	N int
	P *E
}

func (T24[E]) Set(a int) { seen = append(seen, a+50) }

func (*T24[E]) M3(v ...int) (int, error) { return len(v) + 51, nil }

func (T24[E]) Error() string { return "E52" }

func (*T24[E]) Len() int { return 53 * 2 }

type T25 bool

func (T25) M1() string { return "m54" }

type T26 struct {
	p int
	Q []int
}

type T27 []int

func (*T27) Unwrap() error { return nil }

func (*T27) Len() int { return 56 * 2 }

type T28 struct {
	*T22
	I2
}

func (*T28) Set(a int) { seen = append(seen, a+57) }

func (*T28) M0() int { return 58 }

func (*T28) M3(v ...int) (int, error) { return len(v) + 59, nil }

type T29[E any] struct {
	N int
	P *E
}

func (*T29[E]) M1() string { return "m60" }

func (T29[E]) Len() int { return 61 * 2 }

type T30 func(int) int

func (*T30) M0() int { return 62 }

func (T30) M3(v ...int) (int, error) { return len(v) + 63, nil }

type T31[E any] func(E)

func (*T31[E]) priv() int { return 64 * 3 }

func (*T31[E]) M2(a int) int { return a + 65 }

type T32 float64

func (*T32) Unwrap() error { return nil }

func (*T32) Len() int { return 67 * 2 }

type T33 struct {
	T2
}

func (*T33) M4(p *int) *int { *p += 68; return p }

type T34 struct {
	*T5
	*T25
	fmt.Stringer
}

func (*T34) M1() string { return "m69" }

func (T34) String() string { return "S70" }

type T35 struct {
	T18
	T27
}

type T36 struct {
	T25
	T1
	fmt.Stringer
}

type T37[E any] map[string]E

func (T37[E]) priv() int { return 71 * 3 }

func (*T37[E]) Len() int { return 72 * 2 }

func (T37[E]) M1() string { return "m73" }

type T38 struct {
	T13
	fmt.Stringer
}

type T39 []int

func (T39) Unwrap() error { return nil }

func (T39) priv() int { return 75 * 3 }

func (*T39) M4(p *int) *int { *p += 76; return p }

type T40 struct {
	T9
	I2
}

type T41 struct {
	T30
	fmt.Stringer
}

func (T41) M0() int { return 77 }

func (T41) Set(a int) { seen = append(seen, a+78) }

type T42 struct{}

func (T42) priv() int { return 79 * 3 }

func (T42) Len() int { return 80 * 2 }

type T43 map[string]int

func (T43) Set(a int) { seen = append(seen, a+81) }

func (T43) Error() string { return "E82" }

type T44 struct {
	T9
	T39
	C int
}

func (T44) M4(p *int) *int { *p += 83; return p }

func (*T44) Set(a int) { seen = append(seen, a+84) }

type T45 int

func (T45) Error() string { return "E85" }

type T46 [2]int

func (T46) priv() int { return 86 * 3 }

func (T46) M0() int { return 87 }

type T47 [1]any

func (T47) M3(v ...int) (int, error) { return len(v) + 88, nil }

type T48 struct {
	T25
	T47
	C int
}

func (T48) M0() int { return 89 }

func (*T48) String() string { return "S90" }

type T49 []byte

func (T49) M2(a int) int { return a + 91 }

func (*T49) Error() string { return "E92" }

type T50 func(int) int

func (*T50) M3(v ...int) (int, error) { return len(v) + 93, nil }

type T51 struct{}

func (T51) M2(a int) int { return a + 94 }

func (T51) Set(a int) { seen = append(seen, a+95) }

type T52 struct {
	*T13
	*T5
	C int
}

type T53 byte

func (T53) M0() int { return 96 }

func (T53) M1() string { return "m97" }

func (*T53) M2(a int) int { return a + 98 }

func (T53) M4(p *int) *int { *p += 99; return p }

type T54 [1]any

func (T54) M4(p *int) *int { *p += 100; return p }

func (T54) M2(a int) int { return a + 101 }

func (*T54) String() string { return "S102" }

type T55 func(int) int

func (T55) Set(a int) { seen = append(seen, a+103) }

func (*T55) Len() int { return 104 * 2 }

type T56 int

type T57 struct {
	A int
	B string
}

type T58 chan int

func (T58) M2(a int) int { return a + 105 }

func (*T58) Set(a int) { seen = append(seen, a+106) }

type T59[E any] struct{ V E }

func (*T59[E]) M1() string { return "m107" }

type T60 [1]any

func (T60) M1() string { return "m108" }

type T61 func(int) int

func (*T61) Unwrap() error { return nil }

func (*T61) Error() string { return "E110" }

func (T61) M0() int { return 111 }

type T62 struct{ I any }

func (T62) Len() int { return 112 * 2 }

func (*T62) M3(v ...int) (int, error) { return len(v) + 113, nil }

func (T62) M4(p *int) *int { *p += 114; return p }

func (T62) M1() string { return "m115" }

type T63 struct {
	T61
	fmt.Stringer
}

type T64 struct {
	A int
	B string
}

func (*T64) String() string { return "S116" }

func (*T64) Set(a int) { seen = append(seen, a+117) }

type T65 complex128

func (*T65) Len() int { return 118 * 2 }

type T66 struct {
	*T7
	*T42
	fmt.Stringer
}

type T67[E any] struct {
	N int
	P *E
}

func (*T67[E]) Error() string { return "E119" }

func (T67[E]) Set(a int) { seen = append(seen, a+120) }

type T68 struct {
	*T3
}

type T69 struct {
	*T9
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
	case T40, *T58:
		fmt.Printf("%d sw0 c2 %T\n", k, x)
	default:
		fmt.Printf("%d sw0 default %T\n", k, x)
	case *T20:
		fmt.Printf("%d sw0 c3 %T\n", k, x)
	case []int:
		fmt.Printf("%d sw0 c4 %T\n", k, x)
	case *T59[string]:
		fmt.Printf("%d sw0 c5 %T\n", k, x)
	case chan int, T20, T10:
		fmt.Printf("%d sw0 c8 %T\n", k, x)
	case byte:
		fmt.Printf("%d sw0 c9 %T\n", k, x)
	case int, T23[any]:
		fmt.Printf("%d sw0 c11 %T\n", k, x)
	case T54:
		fmt.Printf("%d sw0 c12 %T\n", k, x)
	case T5:
		fmt.Printf("%d sw0 c13 %T\n", k, x)
	case *T46, T50, *T32:
		fmt.Printf("%d sw0 c16 %T\n", k, x)
	case *T43, *T57:
		fmt.Printf("%d sw0 c18 %T\n", k, x)
	case *T49:
		fmt.Printf("%d sw0 c19 %T\n", k, x)
	case T2:
		fmt.Printf("%d sw0 c20 %T\n", k, x)
	case *T55, I2S:
		fmt.Printf("%d sw0 c22 %T\n", k, x)
	case T11:
		fmt.Printf("%d sw0 c23 %T\n", k, x)
	case T32, *T41, T31[any]:
		fmt.Printf("%d sw0 c26 %T\n", k, x)
	}
}

func sw1(k int, v any) {
	switch x := v.(type) {
	case interface{ Unwrap() error }:
		fmt.Printf("%d sw1 c1 %T\n", k, x)
	case *T32:
		fmt.Printf("%d sw1 c2 %T\n", k, x)
	case *T15[any], [1]any:
		fmt.Printf("%d sw1 c4 %T\n", k, x)
	case T61:
		fmt.Printf("%d sw1 c5 %T\n", k, x)
	case *T55:
		fmt.Printf("%d sw1 c6 %T\n", k, x)
	case *T58:
		fmt.Printf("%d sw1 c7 %T\n", k, x)
	case *T53:
		fmt.Printf("%d sw1 c8 %T\n", k, x)
	default:
		fmt.Printf("%d sw1 default %T\n", k, x)
	case T23[any]:
		fmt.Printf("%d sw1 c9 %T\n", k, x)
	case T68, *T18, *T40:
		fmt.Printf("%d sw1 c12 %T\n", k, x)
	case chan int, *T14, *T7:
		fmt.Printf("%d sw1 c15 %T\n", k, x)
	case T42:
		fmt.Printf("%d sw1 c16 %T\n", k, x)
	case T58, *T2:
		fmt.Printf("%d sw1 c18 %T\n", k, x)
	case *T61, *T41:
		fmt.Printf("%d sw1 c20 %T\n", k, x)
	case T9:
		fmt.Printf("%d sw1 c21 %T\n", k, x)
	case IG[int], *T17:
		fmt.Printf("%d sw1 c23 %T\n", k, x)
	case *T54:
		fmt.Printf("%d sw1 c24 %T\n", k, x)
	case *T33:
		fmt.Printf("%d sw1 c25 %T\n", k, x)
	case fmt.Stringer:
		fmt.Printf("%d sw1 c26 %T\n", k, x)
	}
}

func sw2(k int, v any) {
	switch x := v.(type) {
	case *T12[int]:
		fmt.Printf("%d sw2 c1 %T\n", k, x)
	case *T58:
		fmt.Printf("%d sw2 c2 %T\n", k, x)
	case T3:
		fmt.Printf("%d sw2 c3 %T\n", k, x)
	case T1:
		fmt.Printf("%d sw2 c4 %T\n", k, x)
	default:
		fmt.Printf("%d sw2 default %T\n", k, x)
	case *T6[T0], T57, T23[any]:
		fmt.Printf("%d sw2 c7 %T\n", k, x)
	case T7, T54:
		fmt.Printf("%d sw2 c9 %T\n", k, x)
	case *T55:
		fmt.Printf("%d sw2 c10 %T\n", k, x)
	case T32, *T38, *T48:
		fmt.Printf("%d sw2 c13 %T\n", k, x)
	case T36, T38, T12[int]:
		fmt.Printf("%d sw2 c16 %T\n", k, x)
	case T21:
		fmt.Printf("%d sw2 c17 %T\n", k, x)
	case T42:
		fmt.Printf("%d sw2 c18 %T\n", k, x)
	case []byte:
		fmt.Printf("%d sw2 c19 %T\n", k, x)
	case *T69, *T52, T68:
		fmt.Printf("%d sw2 c22 %T\n", k, x)
	case []int:
		fmt.Printf("%d sw2 c23 %T\n", k, x)
	case T35:
		fmt.Printf("%d sw2 c24 %T\n", k, x)
	case *T53:
		fmt.Printf("%d sw2 c25 %T\n", k, x)
	case T41:
		fmt.Printf("%d sw2 c26 %T\n", k, x)
	}
}

func sw3(k int, v any) {
	switch x := v.(type) {
	case *T54, IG[int]:
		fmt.Printf("%d sw3 c2 %T\n", k, x)
	case *T21:
		fmt.Printf("%d sw3 c3 %T\n", k, x)
	case IL:
		fmt.Printf("%d sw3 c4 %T\n", k, x)
	case T56, *T69, T11:
		fmt.Printf("%d sw3 c7 %T\n", k, x)
	default:
		fmt.Printf("%d sw3 default %T\n", k, x)
	case T34:
		fmt.Printf("%d sw3 c8 %T\n", k, x)
	case *T25:
		fmt.Printf("%d sw3 c9 %T\n", k, x)
	case T3:
		fmt.Printf("%d sw3 c10 %T\n", k, x)
	case T41, *T12[int], I01:
		fmt.Printf("%d sw3 c13 %T\n", k, x)
	case T68:
		fmt.Printf("%d sw3 c14 %T\n", k, x)
	case T67[any], *T39, *T58:
		fmt.Printf("%d sw3 c17 %T\n", k, x)
	case *T43, *T46, [2]int:
		fmt.Printf("%d sw3 c20 %T\n", k, x)
	case T2, *T23[any]:
		fmt.Printf("%d sw3 c22 %T\n", k, x)
	case T6[T0], T36, I0:
		fmt.Printf("%d sw3 c25 %T\n", k, x)
	case *T28:
		fmt.Printf("%d sw3 c26 %T\n", k, x)
	}
}

func sw4(k int, v any) {
	switch x := v.(type) {
	default:
		fmt.Printf("%d sw4 default %T\n", k, x)
	case *T64:
		fmt.Printf("%d sw4 c1 %T\n", k, x)
	case func(int) int, *T58:
		fmt.Printf("%d sw4 c3 %T\n", k, x)
	case T63, *T22:
		fmt.Printf("%d sw4 c5 %T\n", k, x)
	case *T6[T0], *T67[any]:
		fmt.Printf("%d sw4 c7 %T\n", k, x)
	case *T40:
		fmt.Printf("%d sw4 c8 %T\n", k, x)
	case byte, T23[any], T33:
		fmt.Printf("%d sw4 c11 %T\n", k, x)
	case *T36:
		fmt.Printf("%d sw4 c12 %T\n", k, x)
	case T38:
		fmt.Printf("%d sw4 c13 %T\n", k, x)
	case int:
		fmt.Printf("%d sw4 c14 %T\n", k, x)
	case T24[int], T42, T20:
		fmt.Printf("%d sw4 c17 %T\n", k, x)
	case I01:
		fmt.Printf("%d sw4 c18 %T\n", k, x)
	case *T59[string], *T65, *T61:
		fmt.Printf("%d sw4 c21 %T\n", k, x)
	case *T21, T56:
		fmt.Printf("%d sw4 c23 %T\n", k, x)
	case T54, *T3, T59[string]:
		fmt.Printf("%d sw4 c26 %T\n", k, x)
	}
}

func sw5(k int, v any) {
	switch x := v.(type) {
	case *T24[int], T39, *T60:
		fmt.Printf("%d sw5 c3 %T\n", k, x)
	case I0:
		fmt.Printf("%d sw5 c4 %T\n", k, x)
	default:
		fmt.Printf("%d sw5 default %T\n", k, x)
	case *T14, *T15[any]:
		fmt.Printf("%d sw5 c6 %T\n", k, x)
	case T43:
		fmt.Printf("%d sw5 c7 %T\n", k, x)
	case *T18, *T39, *T41:
		fmt.Printf("%d sw5 c10 %T\n", k, x)
	case *T56:
		fmt.Printf("%d sw5 c11 %T\n", k, x)
	case IP:
		fmt.Printf("%d sw5 c12 %T\n", k, x)
	case *T65:
		fmt.Printf("%d sw5 c13 %T\n", k, x)
	case T57, *T2, []int:
		fmt.Printf("%d sw5 c16 %T\n", k, x)
	case *T42:
		fmt.Printf("%d sw5 c17 %T\n", k, x)
	case I2:
		fmt.Printf("%d sw5 c18 %T\n", k, x)
	case *T32, T62, T58:
		fmt.Printf("%d sw5 c21 %T\n", k, x)
	case *T29[int]:
		fmt.Printf("%d sw5 c22 %T\n", k, x)
	case *T4:
		fmt.Printf("%d sw5 c23 %T\n", k, x)
	case T33:
		fmt.Printf("%d sw5 c24 %T\n", k, x)
	case *T40, *T16[string]:
		fmt.Printf("%d sw5 c26 %T\n", k, x)
	}
}

func main() {
	var vs []any
	vs = append(vs, T0("a"))
	vs = append(vs, T0("b"))
	vs = append(vs, ptrTo(T0("a")))
	vs = append(vs, (*T0)(nil))
	vs = append(vs, T1{1, 2})
	vs = append(vs, T1{})
	vs = append(vs, ptrTo(T1{1, 2}))
	vs = append(vs, (*T1)(nil))
	vs = append(vs, T2{1, "x"})
	vs = append(vs, T2{})
	vs = append(vs, ptrTo(T2{1, "x"}))
	vs = append(vs, (*T2)(nil))
	vs = append(vs, T3{1, nil})
	vs = append(vs, T3{2, []int{3}})
	vs = append(vs, ptrTo(T3{1, nil}))
	vs = append(vs, T4(66))
	vs = append(vs, ptrTo(T4(66)))
	vs = append(vs, T5(1+2i))
	vs = append(vs, ptrTo(T5(1+2i)))
	vs = append(vs, (*T5)(nil))
	vs = append(vs, T6[T0](nil))
	vs = append(vs, ptrTo(T6[T0](nil)))
	vs = append(vs, T7(1+2i))
	vs = append(vs, ptrTo(T7(1+2i)))
	vs = append(vs, T8(nil))
	vs = append(vs, ptrTo(T8(nil)))
	vs = append(vs, T9{1})
	vs = append(vs, T9{"q"})
	vs = append(vs, ptrTo(T9{1}))
	vs = append(vs, T10{T4: T4(66), T3: ptrTo(T3{1, nil})})
	vs = append(vs, ptrTo(T10{T4: T4(66), T3: ptrTo(T3{1, nil})}))
	vs = append(vs, T11(3))
	vs = append(vs, T11(4))
	vs = append(vs, ptrTo(T11(3)))
	vs = append(vs, T12[int]{})
	vs = append(vs, ptrTo(T12[int]{}))
	vs = append(vs, T13(3))
	vs = append(vs, T13(4))
	vs = append(vs, ptrTo(T13(3)))
	vs = append(vs, T14{T7: T7(1 + 2i)})
	vs = append(vs, T14{})
	vs = append(vs, ptrTo(T14{T7: T7(1 + 2i)}))
	vs = append(vs, (*T14)(nil))
	vs = append(vs, T15[any]{})
	vs = append(vs, ptrTo(T15[any]{}))
	vs = append(vs, T16[string](nil))
	vs = append(vs, ptrTo(T16[string](nil)))
	vs = append(vs, T17{T9: ptrTo(T9{1}), T5: T5(1 + 2i)})
	vs = append(vs, ptrTo(T17{T9: ptrTo(T9{1}), T5: T5(1 + 2i)}))
	vs = append(vs, T18(65))
	vs = append(vs, T18(7))
	vs = append(vs, ptrTo(T18(65)))
	vs = append(vs, T19("a"))
	vs = append(vs, T19("b"))
	vs = append(vs, ptrTo(T19("a")))
	vs = append(vs, (*T19)(nil))
	vs = append(vs, T20("xy"))
	vs = append(vs, T20(nil))
	vs = append(vs, ptrTo(T20("xy")))
	vs = append(vs, T21("a"))
	vs = append(vs, T21("b"))
	vs = append(vs, ptrTo(T21("a")))
	vs = append(vs, (*T21)(nil))
	vs = append(vs, T22(66))
	vs = append(vs, ptrTo(T22(66)))
	vs = append(vs, (*T22)(nil))
	vs = append(vs, T23[any]{})
	vs = append(vs, ptrTo(T23[any]{}))
	vs = append(vs, T24[int]{})
	vs = append(vs, ptrTo(T24[int]{}))
	vs = append(vs, T25(true))
	vs = append(vs, ptrTo(T25(true)))
	vs = append(vs, T26{1, nil})
	vs = append(vs, T26{2, []int{3}})
	vs = append(vs, ptrTo(T26{1, nil}))
	vs = append(vs, T27{1, 2})
	vs = append(vs, T27(nil))
	vs = append(vs, T27{})
	vs = append(vs, ptrTo(T27{1, 2}))
	vs = append(vs, T28{T22: ptrTo(T22(66))})
	vs = append(vs, ptrTo(T28{T22: ptrTo(T22(66))}))
	vs = append(vs, (*T28)(nil))
	vs = append(vs, T29[int]{})
	vs = append(vs, ptrTo(T29[int]{}))
	vs = append(vs, T30(nil))
	vs = append(vs, ptrTo(T30(nil)))
	vs = append(vs, T31[any](nil))
	vs = append(vs, ptrTo(T31[any](nil)))
	vs = append(vs, (*T31[any])(nil))
	vs = append(vs, T32(1.5))
	vs = append(vs, ptrTo(T32(1.5)))
	vs = append(vs, T33{T2: T2{1, "x"}})
	vs = append(vs, T33{})
	vs = append(vs, ptrTo(T33{T2: T2{1, "x"}}))
	vs = append(vs, T34{T5: ptrTo(T5(1 + 2i)), T25: ptrTo(T25(true))})
	vs = append(vs, ptrTo(T34{T5: ptrTo(T5(1 + 2i)), T25: ptrTo(T25(true))}))
	vs = append(vs, T35{T18: T18(65), T27: T27{1, 2}})
	vs = append(vs, T35{})
	vs = append(vs, ptrTo(T35{T18: T18(65), T27: T27{1, 2}}))
	vs = append(vs, T36{T25: T25(true), T1: T1{1, 2}})
	vs = append(vs, ptrTo(T36{T25: T25(true), T1: T1{1, 2}}))
	vs = append(vs, T37[T0]{})
	vs = append(vs, ptrTo(T37[T0]{}))
	vs = append(vs, T38{T13: T13(3)})
	vs = append(vs, ptrTo(T38{T13: T13(3)}))
	vs = append(vs, T39{1, 2})
	vs = append(vs, T39(nil))
	vs = append(vs, T39{})
	vs = append(vs, ptrTo(T39{1, 2}))
	vs = append(vs, T40{T9: T9{1}})
	vs = append(vs, ptrTo(T40{T9: T9{1}}))
	vs = append(vs, T41{T30: T30(nil)})
	vs = append(vs, ptrTo(T41{T30: T30(nil)}))
	vs = append(vs, T42{})
	vs = append(vs, ptrTo(T42{}))
	vs = append(vs, T43{"k": 1})
	vs = append(vs, T43(nil))
	vs = append(vs, ptrTo(T43{"k": 1}))
	vs = append(vs, T44{T9: T9{1}, T39: T39{1, 2}})
	vs = append(vs, T44{})
	vs = append(vs, ptrTo(T44{T9: T9{1}, T39: T39{1, 2}}))
	vs = append(vs, (*T44)(nil))
	vs = append(vs, T45(3))
	vs = append(vs, T45(4))
	vs = append(vs, ptrTo(T45(3)))
	vs = append(vs, T46{1, 2})
	vs = append(vs, T46{})
	vs = append(vs, ptrTo(T46{1, 2}))
	vs = append(vs, T47{1})
	vs = append(vs, T47{"q"})
	vs = append(vs, ptrTo(T47{1}))
	vs = append(vs, T48{T25: T25(true), T47: T47{1}})
	vs = append(vs, T48{})
	vs = append(vs, ptrTo(T48{T25: T25(true), T47: T47{1}}))
	vs = append(vs, (*T48)(nil))
	vs = append(vs, T49("xy"))
	vs = append(vs, T49(nil))
	vs = append(vs, ptrTo(T49("xy")))
	vs = append(vs, T50(nil))
	vs = append(vs, ptrTo(T50(nil)))
	vs = append(vs, T51{})
	vs = append(vs, ptrTo(T51{}))
	vs = append(vs, T52{T13: ptrTo(T13(3)), T5: ptrTo(T5(1 + 2i))})
	vs = append(vs, ptrTo(T52{T13: ptrTo(T13(3)), T5: ptrTo(T5(1 + 2i))}))
	vs = append(vs, T53(65))
	vs = append(vs, T53(7))
	vs = append(vs, ptrTo(T53(65)))
	vs = append(vs, T54{1})
	vs = append(vs, T54{"q"})
	vs = append(vs, ptrTo(T54{1}))
	vs = append(vs, T55(nil))
	vs = append(vs, ptrTo(T55(nil)))
	vs = append(vs, T56(3))
	vs = append(vs, T56(4))
	vs = append(vs, ptrTo(T56(3)))
	vs = append(vs, T57{1, "x"})
	vs = append(vs, T57{})
	vs = append(vs, ptrTo(T57{1, "x"}))
	vs = append(vs, T58(nil))
	vs = append(vs, ptrTo(T58(nil)))
	vs = append(vs, T59[string]{})
	vs = append(vs, ptrTo(T59[string]{}))
	vs = append(vs, T60{1})
	vs = append(vs, T60{"q"})
	vs = append(vs, ptrTo(T60{1}))
	vs = append(vs, T61(nil))
	vs = append(vs, ptrTo(T61(nil)))
	vs = append(vs, (*T61)(nil))
	vs = append(vs, T62{1})
	vs = append(vs, T62{[]int{1}})
	vs = append(vs, T62{})
	vs = append(vs, ptrTo(T62{1}))
	vs = append(vs, T63{T61: T61(nil)})
	vs = append(vs, ptrTo(T63{T61: T61(nil)}))
	vs = append(vs, T64{1, "x"})
	vs = append(vs, T64{})
	vs = append(vs, ptrTo(T64{1, "x"}))
	vs = append(vs, T65(1+2i))
	vs = append(vs, ptrTo(T65(1+2i)))
	vs = append(vs, T66{T7: ptrTo(T7(1 + 2i)), T42: ptrTo(T42{})})
	vs = append(vs, ptrTo(T66{T7: ptrTo(T7(1 + 2i)), T42: ptrTo(T42{})}))
	vs = append(vs, (*T66)(nil))
	vs = append(vs, T67[any]{})
	vs = append(vs, ptrTo(T67[any]{}))
	vs = append(vs, (*T67[any])(nil))
	vs = append(vs, T68{T3: ptrTo(T3{1, nil})})
	vs = append(vs, ptrTo(T68{T3: ptrTo(T3{1, nil})}))
	vs = append(vs, T69{T9: ptrTo(T9{1})})
	vs = append(vs, ptrTo(T69{T9: ptrTo(T9{1})}))
	vs = append(vs, (*T69)(nil))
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

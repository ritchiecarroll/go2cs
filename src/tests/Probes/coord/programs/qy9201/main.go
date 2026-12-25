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

type T0 struct{}

func (*T0) Len() int { return 1 * 2 }

func (T0) Unwrap() error { return nil }

func (*T0) Error() string { return "E3" }

type T1 byte

func (T1) Set(a int) { seen = append(seen, a+4) }

func (T1) String() string { return "S5" }

type T2 bool

func (T2) priv() int { return 6 * 3 }

func (T2) M1() string { return "m7" }

type T3 struct {
	A int
	B string
}

func (T3) M0() int { return 8 }

func (*T3) M1() string { return "m9" }

type T4 float64

func (*T4) M3(v ...int) (int, error) { return len(v) + 10, nil }

func (T4) String() string { return "S11" }

type T5 chan int

func (T5) Len() int { return 12 * 2 }

func (T5) M0() int { return 13 }

type T6 struct {
	*T4
	error
}

func (*T6) Unwrap() error { return nil }

func (*T6) String() string { return "S15" }

func (T6) M2(a int) int { return a + 16 }

type T7 []int

func (*T7) M1() string { return "m17" }

type T8 complex128

func (T8) Set(a int) { seen = append(seen, a+18) }

func (*T8) M1() string { return "m19" }

func (T8) M4(p *int) *int { *p += 20; return p }

func (T8) M3(v ...int) (int, error) { return len(v) + 21, nil }

type T9 struct{}

func (*T9) M1() string { return "m22" }

type T10 complex128

func (T10) M3(v ...int) (int, error) { return len(v) + 23, nil }

func (*T10) M1() string { return "m24" }

type T11 struct {
	T7
	T10
}

type T12[E any] struct{ V E }

func (*T12[E]) Unwrap() error { return nil }

type T13 byte

func (*T13) M4(p *int) *int { *p += 26; return p }

func (T13) M3(v ...int) (int, error) { return len(v) + 27, nil }

func (*T13) Unwrap() error { return nil }

func (T13) Set(a int) { seen = append(seen, a+29) }

type T14 []byte

func (T14) M3(v ...int) (int, error) { return len(v) + 30, nil }

func (*T14) Unwrap() error { return nil }

func (T14) Len() int { return 32 * 2 }

type T15 struct{}

func (T15) Error() string { return "E33" }

func (T15) String() string { return "S34" }

func (T15) Set(a int) { seen = append(seen, a+35) }

func (*T15) M0() int { return 36 }

type T16 struct {
	T5
	*T7
	error
}

type T17 struct {
	p int
	Q []int
}

func (*T17) priv() int { return 37 * 3 }

func (T17) M2(a int) int { return a + 38 }

type T18 float64

func (T18) Set(a int) { seen = append(seen, a+39) }

func (T18) Unwrap() error { return nil }

type T19 struct {
	*T2
	C int
}

type T20 []byte

func (*T20) Set(a int) { seen = append(seen, a+41) }

type T21 struct {
	*T5
	*T0
	C int
}

func (T21) Unwrap() error { return nil }

func (T21) M3(v ...int) (int, error) { return len(v) + 43, nil }

type T22[E any] func(E)

func (T22[E]) M2(a int) int { return a + 44 }

type T23[E any] map[string]E

func (T23[E]) String() string { return "S45" }

func (T23[E]) Len() int { return 46 * 2 }

func (T23[E]) Set(a int) { seen = append(seen, a+47) }

func (T23[E]) priv() int { return 48 * 3 }

type T24 struct {
	*T4
	T7
	I2
}

type T25 rune

func (*T25) Unwrap() error { return nil }

func (T25) String() string { return "S50" }

func (T25) M0() int { return 51 }

func (T25) M1() string { return "m52" }

type T26 struct {
	T1
	T2
	fmt.Stringer
}

type T27 rune

func (T27) Error() string { return "E53" }

func (*T27) String() string { return "S54" }

type T28 string

func (T28) priv() int { return 55 * 3 }

func (*T28) M3(v ...int) (int, error) { return len(v) + 56, nil }

func (T28) M2(a int) int { return a + 57 }

func (*T28) String() string { return "S58" }

type T29 complex128

func (T29) M3(v ...int) (int, error) { return len(v) + 59, nil }

type T30 chan int

func (*T30) priv() int { return 60 * 3 }

func (*T30) M2(a int) int { return a + 61 }

func (T30) Error() string { return "E62" }

type T31 bool

func (T31) priv() int { return 63 * 3 }

func (T31) M4(p *int) *int { *p += 64; return p }

func (*T31) String() string { return "S65" }

type T32 float64

func (T32) M2(a int) int { return a + 66 }

func (T32) Error() string { return "E67" }

type T33 rune

func (*T33) String() string { return "S68" }

func (*T33) priv() int { return 69 * 3 }

func (*T33) M0() int { return 70 }

func (T33) M1() string { return "m71" }

type T34 byte

func (T34) M1() string { return "m72" }

func (*T34) M2(a int) int { return a + 73 }

func (T34) Set(a int) { seen = append(seen, a+74) }

func (*T34) Len() int { return 75 * 2 }

type T35 struct {
	A int
	B string
}

func (*T35) M1() string { return "m76" }

func (T35) M2(a int) int { return a + 77 }

type T36[E any] [2]E

func (T36[E]) priv() int { return 78 * 3 }

func (*T36[E]) M0() int { return 79 }

type T37 string

func (T37) M2(a int) int { return a + 80 }

func (T37) Unwrap() error { return nil }

func (T37) String() string { return "S82" }

func (T37) Error() string { return "E83" }

type T38[E any] func(E)

func (T38[E]) Unwrap() error { return nil }

func (T38[E]) M2(a int) int { return a + 85 }

func (T38[E]) M0() int { return 86 }

func (T38[E]) Set(a int) { seen = append(seen, a+87) }

type T39[E any] map[string]E

func (T39[E]) M3(v ...int) (int, error) { return len(v) + 88, nil }

func (T39[E]) M1() string { return "m89" }

type T40 string

func (T40) M0() int { return 90 }

func (T40) priv() int { return 91 * 3 }

func (T40) M4(p *int) *int { *p += 92; return p }

func (T40) String() string { return "S93" }

type T41 struct{ I any }

func (T41) M3(v ...int) (int, error) { return len(v) + 94, nil }

type T42 rune

func (T42) String() string { return "S95" }

type T43 []int

func (T43) Len() int { return 96 * 2 }

func (*T43) M1() string { return "m97" }

func (T43) M4(p *int) *int { *p += 98; return p }

type T44 struct {
	A int
	B string
}

func (*T44) M0() int { return 99 }

func (*T44) Set(a int) { seen = append(seen, a+100) }

func (T44) Unwrap() error { return nil }

type T45 uint64

func (T45) priv() int { return 102 * 3 }

type T46[E any] struct{ V E }

type T47 float64

type T48 struct {
	T27
	fmt.Stringer
}

type T49[E any] [2]E

func (*T49[E]) M1() string { return "m103" }

func (T49[E]) priv() int { return 104 * 3 }

type T50 struct{ I any }

func (T50) Set(a int) { seen = append(seen, a+105) }

type T51 rune

func (T51) M4(p *int) *int { *p += 106; return p }

func (T51) String() string { return "S107" }

type T52 struct {
	*T17
	fmt.Stringer
}

type T53 struct {
	*T50
	*T34
	C int
}

func (T53) Unwrap() error { return nil }

type T54 struct {
	T35
	*T17
}

type T55 struct {
	*T40
}

type T56 rune

type T57 int

func (T57) M3(v ...int) (int, error) { return len(v) + 109, nil }

func (T57) M1() string { return "m110" }

type T58 struct {
	*T57
	*T25
	I2
}

func (*T58) priv() int { return 111 * 3 }

func (T58) Unwrap() error { return nil }

type T59 []byte

func (T59) M1() string { return "m113" }

func (T59) M4(p *int) *int { *p += 114; return p }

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
	case [1]any:
		fmt.Printf("%d sw0 c1 %T\n", k, x)
	default:
		fmt.Printf("%d sw0 default %T\n", k, x)
	case *T54, ISet, *T45:
		fmt.Printf("%d sw0 c4 %T\n", k, x)
	case T28:
		fmt.Printf("%d sw0 c5 %T\n", k, x)
	case *T50:
		fmt.Printf("%d sw0 c6 %T\n", k, x)
	case *T28, T8:
		fmt.Printf("%d sw0 c8 %T\n", k, x)
	case []byte:
		fmt.Printf("%d sw0 c9 %T\n", k, x)
	case T36[any], *T13:
		fmt.Printf("%d sw0 c11 %T\n", k, x)
	case T1:
		fmt.Printf("%d sw0 c12 %T\n", k, x)
	case I4, map[string]int:
		fmt.Printf("%d sw0 c14 %T\n", k, x)
	case T55:
		fmt.Printf("%d sw0 c15 %T\n", k, x)
	case T37, T23[[]int], *T32:
		fmt.Printf("%d sw0 c18 %T\n", k, x)
	case *T16:
		fmt.Printf("%d sw0 c19 %T\n", k, x)
	case int, T12[[]int], T49[int]:
		fmt.Printf("%d sw0 c22 %T\n", k, x)
	case [2]int:
		fmt.Printf("%d sw0 c23 %T\n", k, x)
	case T20, interface{ Unwrap() error }, T7:
		fmt.Printf("%d sw0 c26 %T\n", k, x)
	}
}

func sw1(k int, v any) {
	switch x := v.(type) {
	case *T54:
		fmt.Printf("%d sw1 c1 %T\n", k, x)
	case *T42, *T20, T2:
		fmt.Printf("%d sw1 c4 %T\n", k, x)
	case T52:
		fmt.Printf("%d sw1 c5 %T\n", k, x)
	case T0:
		fmt.Printf("%d sw1 c6 %T\n", k, x)
	default:
		fmt.Printf("%d sw1 default %T\n", k, x)
	case *T31, T41, *T0:
		fmt.Printf("%d sw1 c9 %T\n", k, x)
	case *T21:
		fmt.Printf("%d sw1 c10 %T\n", k, x)
	case *T5:
		fmt.Printf("%d sw1 c11 %T\n", k, x)
	case *T33:
		fmt.Printf("%d sw1 c12 %T\n", k, x)
	case T8, T19, *T7:
		fmt.Printf("%d sw1 c15 %T\n", k, x)
	case T4:
		fmt.Printf("%d sw1 c16 %T\n", k, x)
	case I3, T10:
		fmt.Printf("%d sw1 c18 %T\n", k, x)
	case struct{}:
		fmt.Printf("%d sw1 c19 %T\n", k, x)
	case T22[*int]:
		fmt.Printf("%d sw1 c20 %T\n", k, x)
	case T56:
		fmt.Printf("%d sw1 c21 %T\n", k, x)
	case T39[any]:
		fmt.Printf("%d sw1 c22 %T\n", k, x)
	case *T41:
		fmt.Printf("%d sw1 c23 %T\n", k, x)
	case *T49[int]:
		fmt.Printf("%d sw1 c24 %T\n", k, x)
	case IG[int]:
		fmt.Printf("%d sw1 c25 %T\n", k, x)
	case T46[[]int]:
		fmt.Printf("%d sw1 c26 %T\n", k, x)
	}
}

func sw2(k int, v any) {
	switch x := v.(type) {
	case T33, IP, string:
		fmt.Printf("%d sw2 c3 %T\n", k, x)
	case chan int, T15, *T43:
		fmt.Printf("%d sw2 c6 %T\n", k, x)
	default:
		fmt.Printf("%d sw2 default %T\n", k, x)
	case T49[int], *T3, *T48:
		fmt.Printf("%d sw2 c9 %T\n", k, x)
	case T41:
		fmt.Printf("%d sw2 c10 %T\n", k, x)
	case *T32:
		fmt.Printf("%d sw2 c11 %T\n", k, x)
	case IG[int]:
		fmt.Printf("%d sw2 c12 %T\n", k, x)
	case T50, *T39[any]:
		fmt.Printf("%d sw2 c14 %T\n", k, x)
	case *T34:
		fmt.Printf("%d sw2 c15 %T\n", k, x)
	case *T6, T5, I0:
		fmt.Printf("%d sw2 c18 %T\n", k, x)
	case *T31:
		fmt.Printf("%d sw2 c19 %T\n", k, x)
	case *T7, *T18, T38[T0]:
		fmt.Printf("%d sw2 c22 %T\n", k, x)
	case struct{}, T56:
		fmt.Printf("%d sw2 c24 %T\n", k, x)
	case *T41, *T40:
		fmt.Printf("%d sw2 c26 %T\n", k, x)
	}
}

func sw3(k int, v any) {
	switch x := v.(type) {
	case T22[*int]:
		fmt.Printf("%d sw3 c1 %T\n", k, x)
	case *T34, *T28, byte:
		fmt.Printf("%d sw3 c4 %T\n", k, x)
	case IP:
		fmt.Printf("%d sw3 c5 %T\n", k, x)
	default:
		fmt.Printf("%d sw3 default %T\n", k, x)
	case T50, T42, T7:
		fmt.Printf("%d sw3 c8 %T\n", k, x)
	case T38[T0], *T38[T0]:
		fmt.Printf("%d sw3 c10 %T\n", k, x)
	case T29:
		fmt.Printf("%d sw3 c11 %T\n", k, x)
	case T48, error:
		fmt.Printf("%d sw3 c13 %T\n", k, x)
	case *T22[*int]:
		fmt.Printf("%d sw3 c14 %T\n", k, x)
	case *T41:
		fmt.Printf("%d sw3 c15 %T\n", k, x)
	case *T58:
		fmt.Printf("%d sw3 c16 %T\n", k, x)
	case *T2, T51:
		fmt.Printf("%d sw3 c18 %T\n", k, x)
	case T56:
		fmt.Printf("%d sw3 c19 %T\n", k, x)
	case I3, *T45, *T59:
		fmt.Printf("%d sw3 c22 %T\n", k, x)
	case T11:
		fmt.Printf("%d sw3 c23 %T\n", k, x)
	case IL:
		fmt.Printf("%d sw3 c24 %T\n", k, x)
	case I4:
		fmt.Printf("%d sw3 c25 %T\n", k, x)
	case T49[int]:
		fmt.Printf("%d sw3 c26 %T\n", k, x)
	}
}

func sw4(k int, v any) {
	switch x := v.(type) {
	case *T39[any], *T14:
		fmt.Printf("%d sw4 c2 %T\n", k, x)
	case *T27:
		fmt.Printf("%d sw4 c3 %T\n", k, x)
	case T3:
		fmt.Printf("%d sw4 c4 %T\n", k, x)
	default:
		fmt.Printf("%d sw4 default %T\n", k, x)
	case T59, T51:
		fmt.Printf("%d sw4 c6 %T\n", k, x)
	case T55, T0:
		fmt.Printf("%d sw4 c8 %T\n", k, x)
	case *T50, *T28, *T43:
		fmt.Printf("%d sw4 c11 %T\n", k, x)
	case T8:
		fmt.Printf("%d sw4 c12 %T\n", k, x)
	case I0L:
		fmt.Printf("%d sw4 c13 %T\n", k, x)
	case *T47:
		fmt.Printf("%d sw4 c14 %T\n", k, x)
	case I2:
		fmt.Printf("%d sw4 c15 %T\n", k, x)
	case T38[T0]:
		fmt.Printf("%d sw4 c16 %T\n", k, x)
	case *T52:
		fmt.Printf("%d sw4 c17 %T\n", k, x)
	case *T38[T0]:
		fmt.Printf("%d sw4 c18 %T\n", k, x)
	case T37:
		fmt.Printf("%d sw4 c19 %T\n", k, x)
	case ISet:
		fmt.Printf("%d sw4 c20 %T\n", k, x)
	case *T1, [2]int, map[string]int:
		fmt.Printf("%d sw4 c23 %T\n", k, x)
	case T17, I0, IES:
		fmt.Printf("%d sw4 c26 %T\n", k, x)
	}
}

func sw5(k int, v any) {
	switch x := v.(type) {
	case *T30, *T53:
		fmt.Printf("%d sw5 c2 %T\n", k, x)
	case T54, *T4, *T20:
		fmt.Printf("%d sw5 c5 %T\n", k, x)
	case T45:
		fmt.Printf("%d sw5 c6 %T\n", k, x)
	case T40, byte:
		fmt.Printf("%d sw5 c8 %T\n", k, x)
	default:
		fmt.Printf("%d sw5 default %T\n", k, x)
	case T2, *T18:
		fmt.Printf("%d sw5 c10 %T\n", k, x)
	case IES:
		fmt.Printf("%d sw5 c11 %T\n", k, x)
	case map[string]int:
		fmt.Printf("%d sw5 c12 %T\n", k, x)
	case ISet:
		fmt.Printf("%d sw5 c13 %T\n", k, x)
	case rune:
		fmt.Printf("%d sw5 c14 %T\n", k, x)
	case *T13:
		fmt.Printf("%d sw5 c15 %T\n", k, x)
	case T27:
		fmt.Printf("%d sw5 c16 %T\n", k, x)
	case T51:
		fmt.Printf("%d sw5 c17 %T\n", k, x)
	case *T22[*int]:
		fmt.Printf("%d sw5 c18 %T\n", k, x)
	case T48, T50, T7:
		fmt.Printf("%d sw5 c21 %T\n", k, x)
	case *T26, T10:
		fmt.Printf("%d sw5 c23 %T\n", k, x)
	case T41, struct {
		A int
		B string
	}, T1:
		fmt.Printf("%d sw5 c26 %T\n", k, x)
	}
}

func main() {
	var vs []any
	vs = append(vs, T0{})
	vs = append(vs, ptrTo(T0{}))
	vs = append(vs, (*T0)(nil))
	vs = append(vs, T1(65))
	vs = append(vs, T1(7))
	vs = append(vs, ptrTo(T1(65)))
	vs = append(vs, (*T1)(nil))
	vs = append(vs, T2(true))
	vs = append(vs, ptrTo(T2(true)))
	vs = append(vs, T3{1, "x"})
	vs = append(vs, T3{})
	vs = append(vs, ptrTo(T3{1, "x"}))
	vs = append(vs, T4(1.5))
	vs = append(vs, ptrTo(T4(1.5)))
	vs = append(vs, T5(nil))
	vs = append(vs, ptrTo(T5(nil)))
	vs = append(vs, (*T5)(nil))
	vs = append(vs, T6{T4: ptrTo(T4(1.5))})
	vs = append(vs, ptrTo(T6{T4: ptrTo(T4(1.5))}))
	vs = append(vs, T7{1, 2})
	vs = append(vs, T7(nil))
	vs = append(vs, T7{})
	vs = append(vs, ptrTo(T7{1, 2}))
	vs = append(vs, (*T7)(nil))
	vs = append(vs, T8(1+2i))
	vs = append(vs, ptrTo(T8(1+2i)))
	vs = append(vs, T9{})
	vs = append(vs, ptrTo(T9{}))
	vs = append(vs, T10(1+2i))
	vs = append(vs, ptrTo(T10(1+2i)))
	vs = append(vs, (*T10)(nil))
	vs = append(vs, T11{T7: T7{1, 2}, T10: T10(1 + 2i)})
	vs = append(vs, T11{})
	vs = append(vs, ptrTo(T11{T7: T7{1, 2}, T10: T10(1 + 2i)}))
	vs = append(vs, (*T11)(nil))
	vs = append(vs, T12[[]int]{})
	vs = append(vs, ptrTo(T12[[]int]{}))
	vs = append(vs, (*T12[[]int])(nil))
	vs = append(vs, T13(65))
	vs = append(vs, T13(7))
	vs = append(vs, ptrTo(T13(65)))
	vs = append(vs, T14("xy"))
	vs = append(vs, T14(nil))
	vs = append(vs, ptrTo(T14("xy")))
	vs = append(vs, (*T14)(nil))
	vs = append(vs, T15{})
	vs = append(vs, ptrTo(T15{}))
	vs = append(vs, T16{T5: T5(nil), T7: ptrTo(T7{1, 2})})
	vs = append(vs, ptrTo(T16{T5: T5(nil), T7: ptrTo(T7{1, 2})}))
	vs = append(vs, T17{1, nil})
	vs = append(vs, T17{2, []int{3}})
	vs = append(vs, ptrTo(T17{1, nil}))
	vs = append(vs, T18(1.5))
	vs = append(vs, ptrTo(T18(1.5)))
	vs = append(vs, T19{T2: ptrTo(T2(true))})
	vs = append(vs, ptrTo(T19{T2: ptrTo(T2(true))}))
	vs = append(vs, T20("xy"))
	vs = append(vs, T20(nil))
	vs = append(vs, ptrTo(T20("xy")))
	vs = append(vs, T21{T5: ptrTo(T5(nil)), T0: ptrTo(T0{})})
	vs = append(vs, ptrTo(T21{T5: ptrTo(T5(nil)), T0: ptrTo(T0{})}))
	vs = append(vs, T22[*int](nil))
	vs = append(vs, ptrTo(T22[*int](nil)))
	vs = append(vs, (*T22[*int])(nil))
	vs = append(vs, T23[[]int]{})
	vs = append(vs, ptrTo(T23[[]int]{}))
	vs = append(vs, T24{T4: ptrTo(T4(1.5)), T7: T7{1, 2}})
	vs = append(vs, ptrTo(T24{T4: ptrTo(T4(1.5)), T7: T7{1, 2}}))
	vs = append(vs, T25(66))
	vs = append(vs, ptrTo(T25(66)))
	vs = append(vs, T26{T1: T1(65), T2: T2(true)})
	vs = append(vs, ptrTo(T26{T1: T1(65), T2: T2(true)}))
	vs = append(vs, T27(66))
	vs = append(vs, ptrTo(T27(66)))
	vs = append(vs, (*T27)(nil))
	vs = append(vs, T28("a"))
	vs = append(vs, T28("b"))
	vs = append(vs, ptrTo(T28("a")))
	vs = append(vs, (*T28)(nil))
	vs = append(vs, T29(1+2i))
	vs = append(vs, ptrTo(T29(1+2i)))
	vs = append(vs, (*T29)(nil))
	vs = append(vs, T30(nil))
	vs = append(vs, ptrTo(T30(nil)))
	vs = append(vs, (*T30)(nil))
	vs = append(vs, T31(true))
	vs = append(vs, ptrTo(T31(true)))
	vs = append(vs, (*T31)(nil))
	vs = append(vs, T32(1.5))
	vs = append(vs, ptrTo(T32(1.5)))
	vs = append(vs, T33(66))
	vs = append(vs, ptrTo(T33(66)))
	vs = append(vs, T34(65))
	vs = append(vs, T34(7))
	vs = append(vs, ptrTo(T34(65)))
	vs = append(vs, (*T34)(nil))
	vs = append(vs, T35{1, "x"})
	vs = append(vs, T35{})
	vs = append(vs, ptrTo(T35{1, "x"}))
	vs = append(vs, T36[any]{})
	vs = append(vs, ptrTo(T36[any]{}))
	vs = append(vs, T37("a"))
	vs = append(vs, T37("b"))
	vs = append(vs, ptrTo(T37("a")))
	vs = append(vs, (*T37)(nil))
	vs = append(vs, T38[T0](nil))
	vs = append(vs, ptrTo(T38[T0](nil)))
	vs = append(vs, T39[any]{})
	vs = append(vs, ptrTo(T39[any]{}))
	vs = append(vs, T40("a"))
	vs = append(vs, T40("b"))
	vs = append(vs, ptrTo(T40("a")))
	vs = append(vs, T41{1})
	vs = append(vs, T41{[]int{1}})
	vs = append(vs, T41{})
	vs = append(vs, ptrTo(T41{1}))
	vs = append(vs, (*T41)(nil))
	vs = append(vs, T42(66))
	vs = append(vs, ptrTo(T42(66)))
	vs = append(vs, (*T42)(nil))
	vs = append(vs, T43{1, 2})
	vs = append(vs, T43(nil))
	vs = append(vs, T43{})
	vs = append(vs, ptrTo(T43{1, 2}))
	vs = append(vs, T44{1, "x"})
	vs = append(vs, T44{})
	vs = append(vs, ptrTo(T44{1, "x"}))
	vs = append(vs, T45(9))
	vs = append(vs, ptrTo(T45(9)))
	vs = append(vs, (*T45)(nil))
	vs = append(vs, T46[[]int]{})
	vs = append(vs, ptrTo(T46[[]int]{}))
	vs = append(vs, T47(1.5))
	vs = append(vs, ptrTo(T47(1.5)))
	vs = append(vs, T48{T27: T27(66)})
	vs = append(vs, ptrTo(T48{T27: T27(66)}))
	vs = append(vs, (*T48)(nil))
	vs = append(vs, T49[int]{})
	vs = append(vs, ptrTo(T49[int]{}))
	vs = append(vs, T50{1})
	vs = append(vs, T50{[]int{1}})
	vs = append(vs, T50{})
	vs = append(vs, ptrTo(T50{1}))
	vs = append(vs, T51(66))
	vs = append(vs, ptrTo(T51(66)))
	vs = append(vs, T52{T17: ptrTo(T17{1, nil})})
	vs = append(vs, ptrTo(T52{T17: ptrTo(T17{1, nil})}))
	vs = append(vs, (*T52)(nil))
	vs = append(vs, T53{T50: ptrTo(T50{1}), T34: ptrTo(T34(65))})
	vs = append(vs, ptrTo(T53{T50: ptrTo(T50{1}), T34: ptrTo(T34(65))}))
	vs = append(vs, T54{T35: T35{1, "x"}, T17: ptrTo(T17{1, nil})})
	vs = append(vs, ptrTo(T54{T35: T35{1, "x"}, T17: ptrTo(T17{1, nil})}))
	vs = append(vs, T55{T40: ptrTo(T40("a"))})
	vs = append(vs, ptrTo(T55{T40: ptrTo(T40("a"))}))
	vs = append(vs, (*T55)(nil))
	vs = append(vs, T56(66))
	vs = append(vs, ptrTo(T56(66)))
	vs = append(vs, T57(3))
	vs = append(vs, T57(4))
	vs = append(vs, ptrTo(T57(3)))
	vs = append(vs, T58{T57: ptrTo(T57(3)), T25: ptrTo(T25(66))})
	vs = append(vs, ptrTo(T58{T57: ptrTo(T57(3)), T25: ptrTo(T25(66))}))
	vs = append(vs, (*T58)(nil))
	vs = append(vs, T59("xy"))
	vs = append(vs, T59(nil))
	vs = append(vs, ptrTo(T59("xy")))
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

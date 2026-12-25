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

type T0 func(int) int

func (T0) M0() int { return 1 }

func (T0) M4(p *int) *int { *p += 2; return p }

func (T0) M3(v ...int) (int, error) { return len(v) + 3, nil }

type T1 string

type T2 float64

func (*T2) Error() string { return "E4" }

func (*T2) String() string { return "S5" }

type T3 func(int) int

func (*T3) Len() int { return 6 * 2 }

func (*T3) Set(a int) { seen = append(seen, a+7) }

func (T3) Error() string { return "E8" }

func (T3) M1() string { return "m9" }

type T4[E any] struct {
	N int
	P *E
}

type T5 complex128

func (*T5) Error() string { return "E10" }

func (*T5) M0() int { return 11 }

func (T5) Len() int { return 12 * 2 }

type T6 struct {
	*T0
	fmt.Stringer
}

type T7 string

func (T7) Set(a int) { seen = append(seen, a+13) }

func (T7) Error() string { return "E14" }

func (T7) priv() int { return 15 * 3 }

type T8 complex128

func (T8) priv() int { return 16 * 3 }

func (*T8) String() string { return "S17" }

func (T8) Len() int { return 18 * 2 }

func (T8) M3(v ...int) (int, error) { return len(v) + 19, nil }

type T9 []int

func (T9) M3(v ...int) (int, error) { return len(v) + 20, nil }

func (*T9) priv() int { return 21 * 3 }

func (*T9) Unwrap() error { return nil }

type T10 string

func (*T10) String() string { return "S23" }

type T11 byte

func (T11) Unwrap() error { return nil }

type T12 complex128

func (*T12) String() string { return "S25" }

func (*T12) M4(p *int) *int { *p += 26; return p }

type T13 chan int

func (*T13) Len() int { return 27 * 2 }

func (T13) M2(a int) int { return a + 28 }

func (T13) Set(a int) { seen = append(seen, a+29) }

func (*T13) M4(p *int) *int { *p += 30; return p }

type T14 struct {
	*T7
	fmt.Stringer
}

type T15 struct {
	*T2
	I2
}

type T16 []int

func (T16) M4(p *int) *int { *p += 31; return p }

func (T16) priv() int { return 32 * 3 }

func (T16) String() string { return "S33" }

type T17[E any] func(E)

func (T17[E]) Error() string { return "E34" }

type T18[E any] struct {
	N int
	P *E
}

func (*T18[E]) M4(p *int) *int { *p += 35; return p }

func (*T18[E]) String() string { return "S36" }

type T19[E any] func(E)

func (T19[E]) M3(v ...int) (int, error) { return len(v) + 37, nil }

type T20 struct{ I any }

func (*T20) M3(v ...int) (int, error) { return len(v) + 38, nil }

type T21 chan int

func (T21) priv() int { return 39 * 3 }

func (*T21) M1() string { return "m40" }

type T22[E any] struct {
	N int
	P *E
}

func (*T22[E]) M1() string { return "m41" }

func (*T22[E]) Len() int { return 42 * 2 }

func (T22[E]) Unwrap() error { return nil }

type T23 [2]int

func (T23) priv() int { return 44 * 3 }

func (T23) Len() int { return 45 * 2 }

func (*T23) Unwrap() error { return nil }

type T24 rune

type T25 uint64

func (T25) Error() string { return "E47" }

type T26 rune

func (*T26) Set(a int) { seen = append(seen, a+48) }

type T27 struct {
	A int
	B string
}

func (*T27) Unwrap() error { return nil }

func (T27) String() string { return "S50" }

type T28[E any] []E

func (T28[E]) Len() int { return 51 * 2 }

func (*T28[E]) M1() string { return "m52" }

func (T28[E]) M3(v ...int) (int, error) { return len(v) + 53, nil }

func (*T28[E]) Set(a int) { seen = append(seen, a+54) }

type T29 bool

type T30 chan int

func (T30) M0() int { return 55 }

type T31[E any] func(E)

func (*T31[E]) M3(v ...int) (int, error) { return len(v) + 56, nil }

func (T31[E]) priv() int { return 57 * 3 }

func (T31[E]) M0() int { return 58 }

type T32 bool

func (T32) M2(a int) int { return a + 59 }

func (T32) M4(p *int) *int { *p += 60; return p }

func (*T32) Set(a int) { seen = append(seen, a+61) }

type T33 rune

func (T33) Unwrap() error { return nil }

func (T33) String() string { return "S63" }

type T34 chan int

func (*T34) Unwrap() error { return nil }

func (*T34) Error() string { return "E65" }

func (*T34) String() string { return "S66" }

func (T34) M2(a int) int { return a + 67 }

type T35 struct {
	T5
	T23
	C int
}

type T36 bool

type T37 struct {
	*T9
	error
}

func (*T37) String() string { return "S68" }

func (T37) M0() int { return 69 }

func (T37) M2(a int) int { return a + 70 }

func (T37) Set(a int) { seen = append(seen, a+71) }

type T38 map[string]int

func (*T38) Unwrap() error { return nil }

func (T38) Error() string { return "E73" }

type T39 struct {
	A int
	B string
}

func (*T39) Len() int { return 74 * 2 }

type T40 [2]int

func (T40) priv() int { return 75 * 3 }

func (*T40) Unwrap() error { return nil }

type T41 struct {
	*T27
	fmt.Stringer
}

type T42 float64

type T43[E any] []E

func (*T43[E]) priv() int { return 77 * 3 }

func (*T43[E]) Set(a int) { seen = append(seen, a+78) }

type T44 bool

func (*T44) String() string { return "S79" }

func (T44) Error() string { return "E80" }

type T45 rune

func (T45) Set(a int) { seen = append(seen, a+81) }

func (*T45) M0() int { return 82 }

func (T45) Len() int { return 83 * 2 }

type T46 rune

func (T46) Unwrap() error { return nil }

func (T46) String() string { return "S85" }

func (*T46) M2(a int) int { return a + 86 }

type T47 int

func (T47) Len() int { return 87 * 2 }

func (*T47) M2(a int) int { return a + 88 }

func (T47) Error() string { return "E89" }

func (T47) M0() int { return 90 }

type T48 struct {
	*T44
	error
}

type T49 int

func (T49) String() string { return "S91" }

type T50 func(int) int

func (T50) M1() string { return "m92" }

func (*T50) M2(a int) int { return a + 93 }

type T51 struct {
	T20
	T40
	fmt.Stringer
}

type T52 byte

func (*T52) M1() string { return "m94" }

type T53 map[string]int

func (*T53) String() string { return "S95" }

type T54 struct {
	A int
	B string
}

func (*T54) M2(a int) int { return a + 96 }

type T55 struct{}

func (T55) String() string { return "S97" }

type T56 struct {
	*T54
	fmt.Stringer
}

type T57 struct {
	*T21
	T10
	fmt.Stringer
}

type T58 struct{ I any }

func (*T58) Set(a int) { seen = append(seen, a+98) }

func (*T58) M0() int { return 99 }

type T59 chan int

func (T59) M4(p *int) *int { *p += 100; return p }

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
	case *T53, T28[int]:
		fmt.Printf("%d sw0 c2 %T\n", k, x)
	case *T0:
		fmt.Printf("%d sw0 c3 %T\n", k, x)
	default:
		fmt.Printf("%d sw0 default %T\n", k, x)
	case *T24:
		fmt.Printf("%d sw0 c4 %T\n", k, x)
	case ISet, T17[[]int], T15:
		fmt.Printf("%d sw0 c7 %T\n", k, x)
	case T0, T27:
		fmt.Printf("%d sw0 c9 %T\n", k, x)
	case *T14, T40, bool:
		fmt.Printf("%d sw0 c12 %T\n", k, x)
	case T5, []byte:
		fmt.Printf("%d sw0 c14 %T\n", k, x)
	case T48, rune, *T57:
		fmt.Printf("%d sw0 c17 %T\n", k, x)
	case T14:
		fmt.Printf("%d sw0 c18 %T\n", k, x)
	case T54, T56:
		fmt.Printf("%d sw0 c20 %T\n", k, x)
	case *T54:
		fmt.Printf("%d sw0 c21 %T\n", k, x)
	case *T12:
		fmt.Printf("%d sw0 c22 %T\n", k, x)
	case *T46, T29:
		fmt.Printf("%d sw0 c24 %T\n", k, x)
	case nil, *T49:
		fmt.Printf("%d sw0 c26 %T\n", k, x)
	}
}

func sw1(k int, v any) {
	switch x := v.(type) {
	case *T42:
		fmt.Printf("%d sw1 c1 %T\n", k, x)
	case T59:
		fmt.Printf("%d sw1 c2 %T\n", k, x)
	case *T14, *T22[any]:
		fmt.Printf("%d sw1 c4 %T\n", k, x)
	default:
		fmt.Printf("%d sw1 default %T\n", k, x)
	case T58, *T37, T20:
		fmt.Printf("%d sw1 c7 %T\n", k, x)
	case T3, *T50, T36:
		fmt.Printf("%d sw1 c10 %T\n", k, x)
	case *T24, [1]any, fmt.Stringer:
		fmt.Printf("%d sw1 c13 %T\n", k, x)
	case *T56:
		fmt.Printf("%d sw1 c14 %T\n", k, x)
	case T14:
		fmt.Printf("%d sw1 c15 %T\n", k, x)
	case *T36, *T16:
		fmt.Printf("%d sw1 c17 %T\n", k, x)
	case I3:
		fmt.Printf("%d sw1 c18 %T\n", k, x)
	case T29, T43[T0], T40:
		fmt.Printf("%d sw1 c21 %T\n", k, x)
	case I0L:
		fmt.Printf("%d sw1 c22 %T\n", k, x)
	case struct{}, IES, I2:
		fmt.Printf("%d sw1 c25 %T\n", k, x)
	case []byte:
		fmt.Printf("%d sw1 c26 %T\n", k, x)
	}
}

func sw2(k int, v any) {
	switch x := v.(type) {
	default:
		fmt.Printf("%d sw2 default %T\n", k, x)
	case T15:
		fmt.Printf("%d sw2 c1 %T\n", k, x)
	case T57:
		fmt.Printf("%d sw2 c2 %T\n", k, x)
	case I1, ISet:
		fmt.Printf("%d sw2 c4 %T\n", k, x)
	case *T15:
		fmt.Printf("%d sw2 c5 %T\n", k, x)
	case T43[T0], *T55:
		fmt.Printf("%d sw2 c7 %T\n", k, x)
	case T40, *T45:
		fmt.Printf("%d sw2 c9 %T\n", k, x)
	case *T39, *T20, T47:
		fmt.Printf("%d sw2 c12 %T\n", k, x)
	case *T43[T0], IG[int]:
		fmt.Printf("%d sw2 c14 %T\n", k, x)
	case *T51:
		fmt.Printf("%d sw2 c15 %T\n", k, x)
	case T52, I0L:
		fmt.Printf("%d sw2 c17 %T\n", k, x)
	case []int, struct{}, T36:
		fmt.Printf("%d sw2 c20 %T\n", k, x)
	case T4[[]int], T1:
		fmt.Printf("%d sw2 c22 %T\n", k, x)
	case T30, interface {
		M0() int
		M2(int) int
	}:
		fmt.Printf("%d sw2 c24 %T\n", k, x)
	case [1]any, T23:
		fmt.Printf("%d sw2 c26 %T\n", k, x)
	}
}

func sw3(k int, v any) {
	switch x := v.(type) {
	case T24, T12:
		fmt.Printf("%d sw3 c2 %T\n", k, x)
	case *T2:
		fmt.Printf("%d sw3 c3 %T\n", k, x)
	case T47:
		fmt.Printf("%d sw3 c4 %T\n", k, x)
	case T2, *T1:
		fmt.Printf("%d sw3 c6 %T\n", k, x)
	default:
		fmt.Printf("%d sw3 default %T\n", k, x)
	case *T46, T31[*int]:
		fmt.Printf("%d sw3 c8 %T\n", k, x)
	case T38:
		fmt.Printf("%d sw3 c9 %T\n", k, x)
	case func(int) int, T30, I3:
		fmt.Printf("%d sw3 c12 %T\n", k, x)
	case T28[int]:
		fmt.Printf("%d sw3 c13 %T\n", k, x)
	case T19[any], T14, *T41:
		fmt.Printf("%d sw3 c16 %T\n", k, x)
	case *T50, []byte, *T40:
		fmt.Printf("%d sw3 c19 %T\n", k, x)
	case float64, struct{}:
		fmt.Printf("%d sw3 c21 %T\n", k, x)
	case *T58:
		fmt.Printf("%d sw3 c22 %T\n", k, x)
	case *T16, *T36, *T47:
		fmt.Printf("%d sw3 c25 %T\n", k, x)
	case T9:
		fmt.Printf("%d sw3 c26 %T\n", k, x)
	}
}

func sw4(k int, v any) {
	switch x := v.(type) {
	case *T55, *T50, T53:
		fmt.Printf("%d sw4 c3 %T\n", k, x)
	case I0L:
		fmt.Printf("%d sw4 c4 %T\n", k, x)
	case *T49:
		fmt.Printf("%d sw4 c5 %T\n", k, x)
	default:
		fmt.Printf("%d sw4 default %T\n", k, x)
	case T50:
		fmt.Printf("%d sw4 c6 %T\n", k, x)
	case string, bool, T51:
		fmt.Printf("%d sw4 c9 %T\n", k, x)
	case T49, int, *T37:
		fmt.Printf("%d sw4 c12 %T\n", k, x)
	case []int:
		fmt.Printf("%d sw4 c13 %T\n", k, x)
	case *T23:
		fmt.Printf("%d sw4 c14 %T\n", k, x)
	case T46, []byte:
		fmt.Printf("%d sw4 c16 %T\n", k, x)
	case *T31[*int]:
		fmt.Printf("%d sw4 c17 %T\n", k, x)
	case *T58, T44:
		fmt.Printf("%d sw4 c19 %T\n", k, x)
	case *T34:
		fmt.Printf("%d sw4 c20 %T\n", k, x)
	case *T40:
		fmt.Printf("%d sw4 c21 %T\n", k, x)
	case T28[int]:
		fmt.Printf("%d sw4 c22 %T\n", k, x)
	case T33:
		fmt.Printf("%d sw4 c23 %T\n", k, x)
	case *T13, T17[[]int]:
		fmt.Printf("%d sw4 c25 %T\n", k, x)
	case byte:
		fmt.Printf("%d sw4 c26 %T\n", k, x)
	}
}

func sw5(k int, v any) {
	switch x := v.(type) {
	case *T36:
		fmt.Printf("%d sw5 c1 %T\n", k, x)
	case T59, int:
		fmt.Printf("%d sw5 c3 %T\n", k, x)
	case T10:
		fmt.Printf("%d sw5 c4 %T\n", k, x)
	case bool:
		fmt.Printf("%d sw5 c5 %T\n", k, x)
	case *T20, T22[any]:
		fmt.Printf("%d sw5 c7 %T\n", k, x)
	default:
		fmt.Printf("%d sw5 default %T\n", k, x)
	case T1:
		fmt.Printf("%d sw5 c8 %T\n", k, x)
	case error:
		fmt.Printf("%d sw5 c9 %T\n", k, x)
	case T57, T35, []int:
		fmt.Printf("%d sw5 c12 %T\n", k, x)
	case *T23:
		fmt.Printf("%d sw5 c13 %T\n", k, x)
	case *T16:
		fmt.Printf("%d sw5 c14 %T\n", k, x)
	case *T32:
		fmt.Printf("%d sw5 c15 %T\n", k, x)
	case *T34:
		fmt.Printf("%d sw5 c16 %T\n", k, x)
	case T19[any], *T53, *T17[[]int]:
		fmt.Printf("%d sw5 c19 %T\n", k, x)
	case T31[*int], T52:
		fmt.Printf("%d sw5 c21 %T\n", k, x)
	case *T45:
		fmt.Printf("%d sw5 c22 %T\n", k, x)
	case fmt.Stringer:
		fmt.Printf("%d sw5 c23 %T\n", k, x)
	case T43[T0], T42:
		fmt.Printf("%d sw5 c25 %T\n", k, x)
	case *T54:
		fmt.Printf("%d sw5 c26 %T\n", k, x)
	}
}

func main() {
	var vs []any
	vs = append(vs, T0(nil))
	vs = append(vs, ptrTo(T0(nil)))
	vs = append(vs, (*T0)(nil))
	vs = append(vs, T1("a"))
	vs = append(vs, T1("b"))
	vs = append(vs, ptrTo(T1("a")))
	vs = append(vs, T2(1.5))
	vs = append(vs, ptrTo(T2(1.5)))
	vs = append(vs, T3(nil))
	vs = append(vs, ptrTo(T3(nil)))
	vs = append(vs, T4[[]int]{})
	vs = append(vs, ptrTo(T4[[]int]{}))
	vs = append(vs, T5(1+2i))
	vs = append(vs, ptrTo(T5(1+2i)))
	vs = append(vs, T6{T0: ptrTo(T0(nil))})
	vs = append(vs, ptrTo(T6{T0: ptrTo(T0(nil))}))
	vs = append(vs, (*T6)(nil))
	vs = append(vs, T7("a"))
	vs = append(vs, T7("b"))
	vs = append(vs, ptrTo(T7("a")))
	vs = append(vs, (*T7)(nil))
	vs = append(vs, T8(1+2i))
	vs = append(vs, ptrTo(T8(1+2i)))
	vs = append(vs, T9{1, 2})
	vs = append(vs, T9(nil))
	vs = append(vs, T9{})
	vs = append(vs, ptrTo(T9{1, 2}))
	vs = append(vs, T10("a"))
	vs = append(vs, T10("b"))
	vs = append(vs, ptrTo(T10("a")))
	vs = append(vs, (*T10)(nil))
	vs = append(vs, T11(65))
	vs = append(vs, T11(7))
	vs = append(vs, ptrTo(T11(65)))
	vs = append(vs, T12(1+2i))
	vs = append(vs, ptrTo(T12(1+2i)))
	vs = append(vs, (*T12)(nil))
	vs = append(vs, T13(nil))
	vs = append(vs, ptrTo(T13(nil)))
	vs = append(vs, T14{T7: ptrTo(T7("a"))})
	vs = append(vs, ptrTo(T14{T7: ptrTo(T7("a"))}))
	vs = append(vs, T15{T2: ptrTo(T2(1.5))})
	vs = append(vs, ptrTo(T15{T2: ptrTo(T2(1.5))}))
	vs = append(vs, T16{1, 2})
	vs = append(vs, T16(nil))
	vs = append(vs, T16{})
	vs = append(vs, ptrTo(T16{1, 2}))
	vs = append(vs, T17[[]int](nil))
	vs = append(vs, ptrTo(T17[[]int](nil)))
	vs = append(vs, (*T17[[]int])(nil))
	vs = append(vs, T18[*int]{})
	vs = append(vs, ptrTo(T18[*int]{}))
	vs = append(vs, T19[any](nil))
	vs = append(vs, ptrTo(T19[any](nil)))
	vs = append(vs, (*T19[any])(nil))
	vs = append(vs, T20{1})
	vs = append(vs, T20{[]int{1}})
	vs = append(vs, T20{})
	vs = append(vs, ptrTo(T20{1}))
	vs = append(vs, T21(nil))
	vs = append(vs, ptrTo(T21(nil)))
	vs = append(vs, (*T21)(nil))
	vs = append(vs, T22[any]{})
	vs = append(vs, ptrTo(T22[any]{}))
	vs = append(vs, T23{1, 2})
	vs = append(vs, T23{})
	vs = append(vs, ptrTo(T23{1, 2}))
	vs = append(vs, T24(66))
	vs = append(vs, ptrTo(T24(66)))
	vs = append(vs, T25(9))
	vs = append(vs, ptrTo(T25(9)))
	vs = append(vs, (*T25)(nil))
	vs = append(vs, T26(66))
	vs = append(vs, ptrTo(T26(66)))
	vs = append(vs, T27{1, "x"})
	vs = append(vs, T27{})
	vs = append(vs, ptrTo(T27{1, "x"}))
	vs = append(vs, T28[int]{})
	vs = append(vs, ptrTo(T28[int]{}))
	vs = append(vs, (*T28[int])(nil))
	vs = append(vs, T29(true))
	vs = append(vs, ptrTo(T29(true)))
	vs = append(vs, (*T29)(nil))
	vs = append(vs, T30(nil))
	vs = append(vs, ptrTo(T30(nil)))
	vs = append(vs, (*T30)(nil))
	vs = append(vs, T31[*int](nil))
	vs = append(vs, ptrTo(T31[*int](nil)))
	vs = append(vs, T32(true))
	vs = append(vs, ptrTo(T32(true)))
	vs = append(vs, T33(66))
	vs = append(vs, ptrTo(T33(66)))
	vs = append(vs, T34(nil))
	vs = append(vs, ptrTo(T34(nil)))
	vs = append(vs, T35{T5: T5(1 + 2i), T23: T23{1, 2}})
	vs = append(vs, T35{})
	vs = append(vs, ptrTo(T35{T5: T5(1 + 2i), T23: T23{1, 2}}))
	vs = append(vs, T36(true))
	vs = append(vs, ptrTo(T36(true)))
	vs = append(vs, T37{T9: ptrTo(T9{1, 2})})
	vs = append(vs, ptrTo(T37{T9: ptrTo(T9{1, 2})}))
	vs = append(vs, T38{"k": 1})
	vs = append(vs, T38(nil))
	vs = append(vs, ptrTo(T38{"k": 1}))
	vs = append(vs, T39{1, "x"})
	vs = append(vs, T39{})
	vs = append(vs, ptrTo(T39{1, "x"}))
	vs = append(vs, (*T39)(nil))
	vs = append(vs, T40{1, 2})
	vs = append(vs, T40{})
	vs = append(vs, ptrTo(T40{1, 2}))
	vs = append(vs, (*T40)(nil))
	vs = append(vs, T41{T27: ptrTo(T27{1, "x"})})
	vs = append(vs, ptrTo(T41{T27: ptrTo(T27{1, "x"})}))
	vs = append(vs, (*T41)(nil))
	vs = append(vs, T42(1.5))
	vs = append(vs, ptrTo(T42(1.5)))
	vs = append(vs, T43[T0]{})
	vs = append(vs, ptrTo(T43[T0]{}))
	vs = append(vs, T44(true))
	vs = append(vs, ptrTo(T44(true)))
	vs = append(vs, T45(66))
	vs = append(vs, ptrTo(T45(66)))
	vs = append(vs, (*T45)(nil))
	vs = append(vs, T46(66))
	vs = append(vs, ptrTo(T46(66)))
	vs = append(vs, T47(3))
	vs = append(vs, T47(4))
	vs = append(vs, ptrTo(T47(3)))
	vs = append(vs, (*T47)(nil))
	vs = append(vs, T48{T44: ptrTo(T44(true))})
	vs = append(vs, ptrTo(T48{T44: ptrTo(T44(true))}))
	vs = append(vs, T49(3))
	vs = append(vs, T49(4))
	vs = append(vs, ptrTo(T49(3)))
	vs = append(vs, T50(nil))
	vs = append(vs, ptrTo(T50(nil)))
	vs = append(vs, T51{T20: T20{1}, T40: T40{1, 2}})
	vs = append(vs, ptrTo(T51{T20: T20{1}, T40: T40{1, 2}}))
	vs = append(vs, T52(65))
	vs = append(vs, T52(7))
	vs = append(vs, ptrTo(T52(65)))
	vs = append(vs, T53{"k": 1})
	vs = append(vs, T53(nil))
	vs = append(vs, ptrTo(T53{"k": 1}))
	vs = append(vs, T54{1, "x"})
	vs = append(vs, T54{})
	vs = append(vs, ptrTo(T54{1, "x"}))
	vs = append(vs, (*T54)(nil))
	vs = append(vs, T55{})
	vs = append(vs, ptrTo(T55{}))
	vs = append(vs, T56{T54: ptrTo(T54{1, "x"})})
	vs = append(vs, ptrTo(T56{T54: ptrTo(T54{1, "x"})}))
	vs = append(vs, T57{T21: ptrTo(T21(nil)), T10: T10("a")})
	vs = append(vs, ptrTo(T57{T21: ptrTo(T21(nil)), T10: T10("a")}))
	vs = append(vs, T58{1})
	vs = append(vs, T58{[]int{1}})
	vs = append(vs, T58{})
	vs = append(vs, ptrTo(T58{1}))
	vs = append(vs, T59(nil))
	vs = append(vs, ptrTo(T59(nil)))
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

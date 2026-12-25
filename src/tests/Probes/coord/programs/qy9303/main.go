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

type T0 []byte

func (T0) Error() string { return "E1" }

func (T0) M3(v ...int) (int, error) { return len(v) + 2, nil }

type T1 struct{}

type T2 uint64

func (T2) priv() int { return 3 * 3 }

type T3 float64

func (*T3) Len() int { return 4 * 2 }

func (T3) Unwrap() error { return nil }

type T4 struct{}

func (T4) M0() int { return 6 }

func (*T4) M1() string { return "m7" }

func (*T4) Set(a int) { seen = append(seen, a+8) }

func (T4) M4(p *int) *int { *p += 9; return p }

type T5 uint64

func (T5) M2(a int) int { return a + 10 }

func (*T5) priv() int { return 11 * 3 }

func (T5) M4(p *int) *int { *p += 12; return p }

func (*T5) Error() string { return "E13" }

type T6 uint64

func (*T6) M2(a int) int { return a + 14 }

func (*T6) Unwrap() error { return nil }

type T7[E any] struct{ V E }

func (*T7[E]) M0() int { return 16 }

func (T7[E]) Len() int { return 17 * 2 }

func (T7[E]) Unwrap() error { return nil }

type T8 string

type T9 float64

func (*T9) String() string { return "S19" }

func (*T9) M0() int { return 20 }

type T10 complex128

func (*T10) String() string { return "S21" }

func (*T10) M0() int { return 22 }

type T11 struct {
	A int
	B string
}

func (*T11) Len() int { return 23 * 2 }

func (T11) String() string { return "S24" }

type T12 []byte

type T13 struct{}

func (T13) Error() string { return "E25" }

func (T13) M0() int { return 26 }

type T14 struct {
	T6
	*T11
	I2
}

type T15 int

func (*T15) M4(p *int) *int { *p += 27; return p }

type T16 struct{ I any }

func (*T16) Error() string { return "E28" }

func (*T16) M0() int { return 29 }

type T17 complex128

func (*T17) Len() int { return 30 * 2 }

type T18 struct {
	T10
	error
}

type T19 struct {
	T17
	T9
	error
}

type T20 struct {
	*T8
	error
}

type T21 rune

func (T21) M0() int { return 31 }

type T22 chan int

func (*T22) M3(v ...int) (int, error) { return len(v) + 32, nil }

func (*T22) Error() string { return "E33" }

func (*T22) Len() int { return 34 * 2 }

type T23 struct {
	T15
	T8
	fmt.Stringer
}

func (*T23) Len() int { return 35 * 2 }

type T24 struct {
	*T5
	T21
}

type T25[E any] map[string]E

func (*T25[E]) M0() int { return 36 }

type T26 struct {
	*T16
}

type T27 struct {
	A int
	B string
}

func (T27) M2(a int) int { return a + 37 }

func (*T27) Set(a int) { seen = append(seen, a+38) }

type T28 complex128

func (*T28) Set(a int) { seen = append(seen, a+39) }

type T29[E any] []E

type T30 struct{}

func (T30) Len() int { return 40 * 2 }

func (T30) M2(a int) int { return a + 41 }

type T31 rune

func (T31) M1() string { return "m42" }

func (T31) M0() int { return 43 }

type T32 []int

func (*T32) String() string { return "S44" }

type T33[E any] func(E)

func (T33[E]) Set(a int) { seen = append(seen, a+45) }

type T34 struct {
	T11
	T1
	C int
}

type T35 rune

func (*T35) M1() string { return "m46" }

func (T35) M2(a int) int { return a + 47 }

func (T35) Error() string { return "E48" }

func (T35) priv() int { return 49 * 3 }

type T36 []byte

func (*T36) Set(a int) { seen = append(seen, a+50) }

func (T36) priv() int { return 51 * 3 }

type T37 struct {
	*T22
	I2
}

type T38 [2]int

type T39[E any] map[string]E

func (*T39[E]) M3(v ...int) (int, error) { return len(v) + 52, nil }

func (T39[E]) M0() int { return 53 }

type T40[E any] func(E)

type T41 byte

func (*T41) M0() int { return 54 }

func (*T41) M3(v ...int) (int, error) { return len(v) + 55, nil }

type T42 bool

func (*T42) priv() int { return 56 * 3 }

func (T42) Len() int { return 57 * 2 }

func (T42) Error() string { return "E58" }

func (T42) String() string { return "S59" }

type T43 rune

func (T43) priv() int { return 60 * 3 }

type T44 []byte

type T45 struct{ I any }

func (T45) Error() string { return "E61" }

func (T45) M0() int { return 62 }

type T46 struct {
	T16
	T10
}

func (T46) M0() int { return 63 }

func (*T46) M2(a int) int { return a + 64 }

func (*T46) String() string { return "S65" }

func (T46) Len() int { return 66 * 2 }

type T47 complex128

type T48 string

func (*T48) M3(v ...int) (int, error) { return len(v) + 67, nil }

func (T48) Set(a int) { seen = append(seen, a+68) }

func (T48) priv() int { return 69 * 3 }

func (T48) M4(p *int) *int { *p += 70; return p }

type T49 struct {
	*T28
	T48
	I2
}

type T50 bool

func (*T50) M1() string { return "m71" }

func (T50) M2(a int) int { return a + 72 }

func (*T50) M0() int { return 73 }

type T51 uint64

func (*T51) M0() int { return 74 }

type T52 struct {
	A int
	B string
}

func (T52) M0() int { return 75 }

func (T52) String() string { return "S76" }

func (T52) Set(a int) { seen = append(seen, a+77) }

func (T52) M1() string { return "m78" }

type T53[E any] struct {
	N int
	P *E
}

func (T53[E]) priv() int { return 79 * 3 }

func (T53[E]) String() string { return "S80" }

func (T53[E]) M3(v ...int) (int, error) { return len(v) + 81, nil }

func (*T53[E]) M2(a int) int { return a + 82 }

type T54[E any] func(E)

func (*T54[E]) String() string { return "S83" }

type T55 struct {
	T15
	T3
	C int
}

type T56 complex128

func (T56) Len() int { return 84 * 2 }

func (T56) M2(a int) int { return a + 85 }

func (T56) String() string { return "S86" }

type T57 struct {
	T0
	C int
}

type T58 struct {
	T48
	T36
	fmt.Stringer
}

type T59 struct{ I any }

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
	case T37:
		fmt.Printf("%d sw0 c1 %T\n", k, x)
	case T10:
		fmt.Printf("%d sw0 c2 %T\n", k, x)
	default:
		fmt.Printf("%d sw0 default %T\n", k, x)
	case *T58, *T53[any], *T40[T0]:
		fmt.Printf("%d sw0 c5 %T\n", k, x)
	case I0:
		fmt.Printf("%d sw0 c6 %T\n", k, x)
	case *T26:
		fmt.Printf("%d sw0 c7 %T\n", k, x)
	case byte, T59, T14:
		fmt.Printf("%d sw0 c10 %T\n", k, x)
	case T38, *T17, T6:
		fmt.Printf("%d sw0 c13 %T\n", k, x)
	case *T23, *T27:
		fmt.Printf("%d sw0 c15 %T\n", k, x)
	case T24, T42:
		fmt.Printf("%d sw0 c17 %T\n", k, x)
	case T19:
		fmt.Printf("%d sw0 c18 %T\n", k, x)
	case *T36:
		fmt.Printf("%d sw0 c19 %T\n", k, x)
	case *T21, IG[int]:
		fmt.Printf("%d sw0 c21 %T\n", k, x)
	case IL:
		fmt.Printf("%d sw0 c22 %T\n", k, x)
	case *T24, *T9, *T32:
		fmt.Printf("%d sw0 c25 %T\n", k, x)
	case T35:
		fmt.Printf("%d sw0 c26 %T\n", k, x)
	}
}

func sw1(k int, v any) {
	switch x := v.(type) {
	case I3:
		fmt.Printf("%d sw1 c1 %T\n", k, x)
	default:
		fmt.Printf("%d sw1 default %T\n", k, x)
	case *T8, float64, T30:
		fmt.Printf("%d sw1 c4 %T\n", k, x)
	case T58:
		fmt.Printf("%d sw1 c5 %T\n", k, x)
	case I2S, *T45, T59:
		fmt.Printf("%d sw1 c8 %T\n", k, x)
	case T13:
		fmt.Printf("%d sw1 c9 %T\n", k, x)
	case T22:
		fmt.Printf("%d sw1 c10 %T\n", k, x)
	case ISet:
		fmt.Printf("%d sw1 c11 %T\n", k, x)
	case T55:
		fmt.Printf("%d sw1 c12 %T\n", k, x)
	case *T33[int]:
		fmt.Printf("%d sw1 c13 %T\n", k, x)
	case *T42:
		fmt.Printf("%d sw1 c14 %T\n", k, x)
	case *T40[T0], T35, *T59:
		fmt.Printf("%d sw1 c17 %T\n", k, x)
	case *T4:
		fmt.Printf("%d sw1 c18 %T\n", k, x)
	case T47, T46:
		fmt.Printf("%d sw1 c20 %T\n", k, x)
	case *T38:
		fmt.Printf("%d sw1 c21 %T\n", k, x)
	case nil:
		fmt.Printf("%d sw1 c22 %T\n", k, x)
	case T51, T3, T48:
		fmt.Printf("%d sw1 c25 %T\n", k, x)
	case *T48:
		fmt.Printf("%d sw1 c26 %T\n", k, x)
	}
}

func sw2(k int, v any) {
	switch x := v.(type) {
	case []int:
		fmt.Printf("%d sw2 c1 %T\n", k, x)
	case *T3, T17, *T17:
		fmt.Printf("%d sw2 c4 %T\n", k, x)
	case *T35:
		fmt.Printf("%d sw2 c5 %T\n", k, x)
	case *T50:
		fmt.Printf("%d sw2 c6 %T\n", k, x)
	default:
		fmt.Printf("%d sw2 default %T\n", k, x)
	case *T11, error:
		fmt.Printf("%d sw2 c8 %T\n", k, x)
	case *T58:
		fmt.Printf("%d sw2 c9 %T\n", k, x)
	case T37, fmt.Stringer:
		fmt.Printf("%d sw2 c11 %T\n", k, x)
	case *T36:
		fmt.Printf("%d sw2 c12 %T\n", k, x)
	case IL:
		fmt.Printf("%d sw2 c13 %T\n", k, x)
	case T29[[]int]:
		fmt.Printf("%d sw2 c14 %T\n", k, x)
	case *T16:
		fmt.Printf("%d sw2 c15 %T\n", k, x)
	case T9:
		fmt.Printf("%d sw2 c16 %T\n", k, x)
	case *T51, T43, T54[string]:
		fmt.Printf("%d sw2 c19 %T\n", k, x)
	case T32:
		fmt.Printf("%d sw2 c20 %T\n", k, x)
	case nil, *T9:
		fmt.Printf("%d sw2 c22 %T\n", k, x)
	case *T1, [1]any, T25[[]int]:
		fmt.Printf("%d sw2 c25 %T\n", k, x)
	case *T59:
		fmt.Printf("%d sw2 c26 %T\n", k, x)
	}
}

func sw3(k int, v any) {
	switch x := v.(type) {
	case *T42:
		fmt.Printf("%d sw3 c1 %T\n", k, x)
	case T14:
		fmt.Printf("%d sw3 c2 %T\n", k, x)
	case T12, T58:
		fmt.Printf("%d sw3 c4 %T\n", k, x)
	case *T9, *T47:
		fmt.Printf("%d sw3 c6 %T\n", k, x)
	default:
		fmt.Printf("%d sw3 default %T\n", k, x)
	case *T53[any]:
		fmt.Printf("%d sw3 c7 %T\n", k, x)
	case T55:
		fmt.Printf("%d sw3 c8 %T\n", k, x)
	case T35, *T56:
		fmt.Printf("%d sw3 c10 %T\n", k, x)
	case T44:
		fmt.Printf("%d sw3 c11 %T\n", k, x)
	case bool, *T54[string]:
		fmt.Printf("%d sw3 c13 %T\n", k, x)
	case T49:
		fmt.Printf("%d sw3 c14 %T\n", k, x)
	case *T25[[]int], *T6:
		fmt.Printf("%d sw3 c16 %T\n", k, x)
	case *T11:
		fmt.Printf("%d sw3 c17 %T\n", k, x)
	case *T24:
		fmt.Printf("%d sw3 c18 %T\n", k, x)
	case [1]any, *T35, T59:
		fmt.Printf("%d sw3 c21 %T\n", k, x)
	case *T23, *T14:
		fmt.Printf("%d sw3 c23 %T\n", k, x)
	case T15:
		fmt.Printf("%d sw3 c24 %T\n", k, x)
	case T5:
		fmt.Printf("%d sw3 c25 %T\n", k, x)
	case byte:
		fmt.Printf("%d sw3 c26 %T\n", k, x)
	}
}

func sw4(k int, v any) {
	switch x := v.(type) {
	case *T11, *T37:
		fmt.Printf("%d sw4 c2 %T\n", k, x)
	case nil, *T23:
		fmt.Printf("%d sw4 c4 %T\n", k, x)
	case *T24, T5:
		fmt.Printf("%d sw4 c6 %T\n", k, x)
	default:
		fmt.Printf("%d sw4 default %T\n", k, x)
	case I01, *T45:
		fmt.Printf("%d sw4 c8 %T\n", k, x)
	case T14:
		fmt.Printf("%d sw4 c9 %T\n", k, x)
	case *T36, interface{ M1() string }, *T12:
		fmt.Printf("%d sw4 c12 %T\n", k, x)
	case *T50:
		fmt.Printf("%d sw4 c13 %T\n", k, x)
	case T54[string], *T58:
		fmt.Printf("%d sw4 c15 %T\n", k, x)
	case T34, func(int) int:
		fmt.Printf("%d sw4 c17 %T\n", k, x)
	case struct{}:
		fmt.Printf("%d sw4 c18 %T\n", k, x)
	case T48, *T28, T16:
		fmt.Printf("%d sw4 c21 %T\n", k, x)
	case *T16, T20, *T25[[]int]:
		fmt.Printf("%d sw4 c24 %T\n", k, x)
	case T17, *T42:
		fmt.Printf("%d sw4 c26 %T\n", k, x)
	}
}

func sw5(k int, v any) {
	switch x := v.(type) {
	default:
		fmt.Printf("%d sw5 default %T\n", k, x)
	case T0:
		fmt.Printf("%d sw5 c1 %T\n", k, x)
	case T13, T39[T0]:
		fmt.Printf("%d sw5 c3 %T\n", k, x)
	case *T7[string]:
		fmt.Printf("%d sw5 c4 %T\n", k, x)
	case []int:
		fmt.Printf("%d sw5 c5 %T\n", k, x)
	case T44:
		fmt.Printf("%d sw5 c6 %T\n", k, x)
	case *T4:
		fmt.Printf("%d sw5 c7 %T\n", k, x)
	case *int, T12:
		fmt.Printf("%d sw5 c9 %T\n", k, x)
	case T57, fmt.Stringer, string:
		fmt.Printf("%d sw5 c12 %T\n", k, x)
	case T54[string]:
		fmt.Printf("%d sw5 c13 %T\n", k, x)
	case I3:
		fmt.Printf("%d sw5 c14 %T\n", k, x)
	case I2, *T12:
		fmt.Printf("%d sw5 c16 %T\n", k, x)
	case *T38:
		fmt.Printf("%d sw5 c17 %T\n", k, x)
	case *T30:
		fmt.Printf("%d sw5 c18 %T\n", k, x)
	case *T1:
		fmt.Printf("%d sw5 c19 %T\n", k, x)
	case T17:
		fmt.Printf("%d sw5 c20 %T\n", k, x)
	case *T35, *T27:
		fmt.Printf("%d sw5 c22 %T\n", k, x)
	case *T8, *T45, I1:
		fmt.Printf("%d sw5 c25 %T\n", k, x)
	case float64:
		fmt.Printf("%d sw5 c26 %T\n", k, x)
	}
}

func main() {
	var vs []any
	vs = append(vs, T0("xy"))
	vs = append(vs, T0(nil))
	vs = append(vs, ptrTo(T0("xy")))
	vs = append(vs, T1{})
	vs = append(vs, ptrTo(T1{}))
	vs = append(vs, T2(9))
	vs = append(vs, ptrTo(T2(9)))
	vs = append(vs, (*T2)(nil))
	vs = append(vs, T3(1.5))
	vs = append(vs, ptrTo(T3(1.5)))
	vs = append(vs, (*T3)(nil))
	vs = append(vs, T4{})
	vs = append(vs, ptrTo(T4{}))
	vs = append(vs, (*T4)(nil))
	vs = append(vs, T5(9))
	vs = append(vs, ptrTo(T5(9)))
	vs = append(vs, T6(9))
	vs = append(vs, ptrTo(T6(9)))
	vs = append(vs, T7[string]{})
	vs = append(vs, ptrTo(T7[string]{}))
	vs = append(vs, T8("a"))
	vs = append(vs, T8("b"))
	vs = append(vs, ptrTo(T8("a")))
	vs = append(vs, T9(1.5))
	vs = append(vs, ptrTo(T9(1.5)))
	vs = append(vs, (*T9)(nil))
	vs = append(vs, T10(1+2i))
	vs = append(vs, ptrTo(T10(1+2i)))
	vs = append(vs, T11{1, "x"})
	vs = append(vs, T11{})
	vs = append(vs, ptrTo(T11{1, "x"}))
	vs = append(vs, (*T11)(nil))
	vs = append(vs, T12("xy"))
	vs = append(vs, T12(nil))
	vs = append(vs, ptrTo(T12("xy")))
	vs = append(vs, T13{})
	vs = append(vs, ptrTo(T13{}))
	vs = append(vs, T14{T6: T6(9), T11: ptrTo(T11{1, "x"})})
	vs = append(vs, ptrTo(T14{T6: T6(9), T11: ptrTo(T11{1, "x"})}))
	vs = append(vs, (*T14)(nil))
	vs = append(vs, T15(3))
	vs = append(vs, T15(4))
	vs = append(vs, ptrTo(T15(3)))
	vs = append(vs, T16{1})
	vs = append(vs, T16{[]int{1}})
	vs = append(vs, T16{})
	vs = append(vs, ptrTo(T16{1}))
	vs = append(vs, T17(1+2i))
	vs = append(vs, ptrTo(T17(1+2i)))
	vs = append(vs, T18{T10: T10(1 + 2i)})
	vs = append(vs, ptrTo(T18{T10: T10(1 + 2i)}))
	vs = append(vs, (*T18)(nil))
	vs = append(vs, T19{T17: T17(1 + 2i), T9: T9(1.5)})
	vs = append(vs, ptrTo(T19{T17: T17(1 + 2i), T9: T9(1.5)}))
	vs = append(vs, T20{T8: ptrTo(T8("a"))})
	vs = append(vs, ptrTo(T20{T8: ptrTo(T8("a"))}))
	vs = append(vs, (*T20)(nil))
	vs = append(vs, T21(66))
	vs = append(vs, ptrTo(T21(66)))
	vs = append(vs, T22(nil))
	vs = append(vs, ptrTo(T22(nil)))
	vs = append(vs, T23{T15: T15(3), T8: T8("a")})
	vs = append(vs, ptrTo(T23{T15: T15(3), T8: T8("a")}))
	vs = append(vs, (*T23)(nil))
	vs = append(vs, T24{T5: ptrTo(T5(9)), T21: T21(66)})
	vs = append(vs, ptrTo(T24{T5: ptrTo(T5(9)), T21: T21(66)}))
	vs = append(vs, T25[[]int]{})
	vs = append(vs, ptrTo(T25[[]int]{}))
	vs = append(vs, T26{T16: ptrTo(T16{1})})
	vs = append(vs, ptrTo(T26{T16: ptrTo(T16{1})}))
	vs = append(vs, T27{1, "x"})
	vs = append(vs, T27{})
	vs = append(vs, ptrTo(T27{1, "x"}))
	vs = append(vs, (*T27)(nil))
	vs = append(vs, T28(1+2i))
	vs = append(vs, ptrTo(T28(1+2i)))
	vs = append(vs, T29[[]int]{})
	vs = append(vs, ptrTo(T29[[]int]{}))
	vs = append(vs, T30{})
	vs = append(vs, ptrTo(T30{}))
	vs = append(vs, T31(66))
	vs = append(vs, ptrTo(T31(66)))
	vs = append(vs, T32{1, 2})
	vs = append(vs, T32(nil))
	vs = append(vs, T32{})
	vs = append(vs, ptrTo(T32{1, 2}))
	vs = append(vs, (*T32)(nil))
	vs = append(vs, T33[int](nil))
	vs = append(vs, ptrTo(T33[int](nil)))
	vs = append(vs, T34{T11: T11{1, "x"}, T1: T1{}})
	vs = append(vs, T34{})
	vs = append(vs, ptrTo(T34{T11: T11{1, "x"}, T1: T1{}}))
	vs = append(vs, T35(66))
	vs = append(vs, ptrTo(T35(66)))
	vs = append(vs, T36("xy"))
	vs = append(vs, T36(nil))
	vs = append(vs, ptrTo(T36("xy")))
	vs = append(vs, (*T36)(nil))
	vs = append(vs, T37{T22: ptrTo(T22(nil))})
	vs = append(vs, ptrTo(T37{T22: ptrTo(T22(nil))}))
	vs = append(vs, (*T37)(nil))
	vs = append(vs, T38{1, 2})
	vs = append(vs, T38{})
	vs = append(vs, ptrTo(T38{1, 2}))
	vs = append(vs, T39[T0]{})
	vs = append(vs, ptrTo(T39[T0]{}))
	vs = append(vs, T40[T0](nil))
	vs = append(vs, ptrTo(T40[T0](nil)))
	vs = append(vs, T41(65))
	vs = append(vs, T41(7))
	vs = append(vs, ptrTo(T41(65)))
	vs = append(vs, (*T41)(nil))
	vs = append(vs, T42(true))
	vs = append(vs, ptrTo(T42(true)))
	vs = append(vs, T43(66))
	vs = append(vs, ptrTo(T43(66)))
	vs = append(vs, T44("xy"))
	vs = append(vs, T44(nil))
	vs = append(vs, ptrTo(T44("xy")))
	vs = append(vs, T45{1})
	vs = append(vs, T45{[]int{1}})
	vs = append(vs, T45{})
	vs = append(vs, ptrTo(T45{1}))
	vs = append(vs, T46{T16: T16{1}, T10: T10(1 + 2i)})
	vs = append(vs, T46{})
	vs = append(vs, ptrTo(T46{T16: T16{1}, T10: T10(1 + 2i)}))
	vs = append(vs, T47(1+2i))
	vs = append(vs, ptrTo(T47(1+2i)))
	vs = append(vs, T48("a"))
	vs = append(vs, T48("b"))
	vs = append(vs, ptrTo(T48("a")))
	vs = append(vs, (*T48)(nil))
	vs = append(vs, T49{T28: ptrTo(T28(1 + 2i)), T48: T48("a")})
	vs = append(vs, ptrTo(T49{T28: ptrTo(T28(1 + 2i)), T48: T48("a")}))
	vs = append(vs, T50(true))
	vs = append(vs, ptrTo(T50(true)))
	vs = append(vs, (*T50)(nil))
	vs = append(vs, T51(9))
	vs = append(vs, ptrTo(T51(9)))
	vs = append(vs, T52{1, "x"})
	vs = append(vs, T52{})
	vs = append(vs, ptrTo(T52{1, "x"}))
	vs = append(vs, T53[any]{})
	vs = append(vs, ptrTo(T53[any]{}))
	vs = append(vs, T54[string](nil))
	vs = append(vs, ptrTo(T54[string](nil)))
	vs = append(vs, T55{T15: T15(3), T3: T3(1.5)})
	vs = append(vs, T55{})
	vs = append(vs, ptrTo(T55{T15: T15(3), T3: T3(1.5)}))
	vs = append(vs, T56(1+2i))
	vs = append(vs, ptrTo(T56(1+2i)))
	vs = append(vs, T57{T0: T0("xy")})
	vs = append(vs, T57{})
	vs = append(vs, ptrTo(T57{T0: T0("xy")}))
	vs = append(vs, (*T57)(nil))
	vs = append(vs, T58{T48: T48("a"), T36: T36("xy")})
	vs = append(vs, ptrTo(T58{T48: T48("a"), T36: T36("xy")}))
	vs = append(vs, T59{1})
	vs = append(vs, T59{[]int{1}})
	vs = append(vs, T59{})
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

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

func (T0) Error() string { return "E1" }

func (*T0) Unwrap() error { return nil }

func (*T0) M3(v ...int) (int, error) { return len(v) + 3, nil }

func (*T0) Len() int { return 4 * 2 }

type T1 map[string]int

func (*T1) M1() string { return "m5" }

func (T1) M2(a int) int { return a + 6 }

func (*T1) M3(v ...int) (int, error) { return len(v) + 7, nil }

func (T1) Unwrap() error { return nil }

type T2 [2]int

func (*T2) Unwrap() error { return nil }

func (*T2) M2(a int) int { return a + 10 }

type T3 byte

type T4 struct {
	*T3
	T0
	fmt.Stringer
}

type T5 struct {
	T1
	*T2
	fmt.Stringer
}

type T6 [2]int

func (*T6) Error() string { return "E11" }

func (T6) priv() int { return 12 * 3 }

func (T6) M2(a int) int { return a + 13 }

func (T6) M0() int { return 14 }

type T7 byte

func (*T7) M2(a int) int { return a + 15 }

func (*T7) priv() int { return 16 * 3 }

func (*T7) M0() int { return 17 }

type T8 chan int

func (T8) M4(p *int) *int { *p += 18; return p }

type T9 map[string]int

func (*T9) M3(v ...int) (int, error) { return len(v) + 19, nil }

func (T9) Unwrap() error { return nil }

func (T9) Set(a int) { seen = append(seen, a+21) }

func (T9) M1() string { return "m22" }

type T10 rune

func (T10) priv() int { return 23 * 3 }

func (T10) Set(a int) { seen = append(seen, a+24) }

func (*T10) M2(a int) int { return a + 25 }

func (T10) Error() string { return "E26" }

type T11 struct{ I any }

func (*T11) M3(v ...int) (int, error) { return len(v) + 27, nil }

func (T11) String() string { return "S28" }

type T12 int

func (*T12) M0() int { return 29 }

func (T12) M4(p *int) *int { *p += 30; return p }

func (T12) M2(a int) int { return a + 31 }

func (T12) Len() int { return 32 * 2 }

type T13 struct{}

func (T13) M0() int { return 33 }

func (*T13) M1() string { return "m34" }

func (*T13) Error() string { return "E35" }

type T14 struct {
	A int
	B string
}

func (T14) Set(a int) { seen = append(seen, a+36) }

func (T14) M1() string { return "m37" }

func (*T14) Error() string { return "E38" }

func (T14) M3(v ...int) (int, error) { return len(v) + 39, nil }

type T15 string

func (T15) M1() string { return "m40" }

type T16 int

type T17 struct {
	A int
	B string
}

type T18 struct {
	T0
	T9
	C int
}

func (*T18) String() string { return "S41" }

type T19 string

func (T19) Set(a int) { seen = append(seen, a+42) }

func (T19) M0() int { return 43 }

type T20 struct{ I any }

func (*T20) Unwrap() error { return nil }

func (T20) Set(a int) { seen = append(seen, a+45) }

func (*T20) M4(p *int) *int { *p += 46; return p }

type T21 string

func (*T21) String() string { return "S47" }

type T22 struct {
	*T16
	T11
	error
}

func (*T22) Set(a int) { seen = append(seen, a+48) }

func (*T22) Error() string { return "E49" }

type T23 struct {
	T3
	T12
	I2
}

func (T23) Error() string { return "E50" }

func (T23) M3(v ...int) (int, error) { return len(v) + 51, nil }

type T24 struct {
	T12
	T16
	C int
}

type T25 struct {
	T3
	fmt.Stringer
}

type T26 struct{}

func (*T26) Set(a int) { seen = append(seen, a+52) }

type T27 struct {
	T0
	error
}

type T28 complex128

func (T28) Set(a int) { seen = append(seen, a+53) }

func (*T28) M4(p *int) *int { *p += 54; return p }

func (T28) Len() int { return 55 * 2 }

type T29 struct {
	A int
	B string
}

type T30 complex128

func (T30) Set(a int) { seen = append(seen, a+56) }

func (T30) String() string { return "S57" }

func (*T30) M3(v ...int) (int, error) { return len(v) + 58, nil }

func (*T30) Len() int { return 59 * 2 }

type T31 [1]any

func (T31) M3(v ...int) (int, error) { return len(v) + 60, nil }

type T32 chan int

func (T32) M0() int { return 61 }

func (T32) M4(p *int) *int { *p += 62; return p }

type T33 chan int

func (*T33) M2(a int) int { return a + 63 }

type T34 struct {
	T2
	T21
	C int
}

func (T34) M4(p *int) *int { *p += 64; return p }

func (T34) Error() string { return "E65" }

func (T34) priv() int { return 66 * 3 }

func (*T34) Len() int { return 67 * 2 }

type T35 string

func (T35) M4(p *int) *int { *p += 68; return p }

type T36 struct {
	*T20
	*T12
	error
}

type T37 uint64

type T38 struct{ I any }

func (*T38) Error() string { return "E69" }

func (*T38) M3(v ...int) (int, error) { return len(v) + 70, nil }

func (T38) M1() string { return "m71" }

func (T38) M4(p *int) *int { *p += 72; return p }

type T39 struct {
	T37
	T1
	error
}

func (T39) M2(a int) int { return a + 73 }

func (T39) Set(a int) { seen = append(seen, a+74) }

func (*T39) M4(p *int) *int { *p += 75; return p }

type T40 [2]int

func (*T40) M1() string { return "m76" }

func (T40) Set(a int) { seen = append(seen, a+77) }

func (*T40) M0() int { return 78 }

func (*T40) priv() int { return 79 * 3 }

type T41 struct {
	*T3
	I2
}

type T42 float64

func (*T42) Error() string { return "E80" }

func (*T42) M2(a int) int { return a + 81 }

type T43 struct {
	T19
	T16
}

func (*T43) M3(v ...int) (int, error) { return len(v) + 82, nil }

func (T43) M1() string { return "m83" }

type T44 bool

func (T44) Unwrap() error { return nil }

func (*T44) Set(a int) { seen = append(seen, a+85) }

type T45 struct{}

func (*T45) M1() string { return "m86" }

func (T45) Set(a int) { seen = append(seen, a+87) }

func (*T45) Error() string { return "E88" }

type T46[E any] struct{ V E }

func (*T46[E]) M1() string { return "m89" }

type T47 func(int) int

func (*T47) Len() int { return 90 * 2 }

type T48[E any] struct {
	N int
	P *E
}

type T49 float64

func (*T49) M4(p *int) *int { *p += 91; return p }

func (T49) Len() int { return 92 * 2 }

func (T49) M2(a int) int { return a + 93 }

type T50 string

func (*T50) M4(p *int) *int { *p += 94; return p }

type T51 struct {
	*T28
	error
}

type T52 struct {
	*T50
	T29
	C int
}

type T53 int

func (T53) M1() string { return "m95" }

type T54 bool

func (*T54) M0() int { return 96 }

type T55 struct{}

func (T55) Unwrap() error { return nil }

type T56 struct {
	T29
	T17
	C int
}

type T57 struct {
	*T54
	T29
	error
}

type T58 []byte

func (T58) M4(p *int) *int { *p += 98; return p }

type T59 struct {
	p int
	Q []int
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
	case T1:
		fmt.Printf("%d sw0 c1 %T\n", k, x)
	default:
		fmt.Printf("%d sw0 default %T\n", k, x)
	case T57, T3:
		fmt.Printf("%d sw0 c3 %T\n", k, x)
	case T7:
		fmt.Printf("%d sw0 c4 %T\n", k, x)
	case T44:
		fmt.Printf("%d sw0 c5 %T\n", k, x)
	case *T49, struct{}, *T20:
		fmt.Printf("%d sw0 c8 %T\n", k, x)
	case T5:
		fmt.Printf("%d sw0 c9 %T\n", k, x)
	case *T58:
		fmt.Printf("%d sw0 c10 %T\n", k, x)
	case T48[any]:
		fmt.Printf("%d sw0 c11 %T\n", k, x)
	case *T36, *T0, *T28:
		fmt.Printf("%d sw0 c14 %T\n", k, x)
	case *T5:
		fmt.Printf("%d sw0 c15 %T\n", k, x)
	case struct {
		A int
		B string
	}, *T53:
		fmt.Printf("%d sw0 c17 %T\n", k, x)
	case T36, T16, float64:
		fmt.Printf("%d sw0 c20 %T\n", k, x)
	case T12:
		fmt.Printf("%d sw0 c21 %T\n", k, x)
	case *int, *T57:
		fmt.Printf("%d sw0 c23 %T\n", k, x)
	case T22:
		fmt.Printf("%d sw0 c24 %T\n", k, x)
	case T28:
		fmt.Printf("%d sw0 c25 %T\n", k, x)
	case fmt.Stringer:
		fmt.Printf("%d sw0 c26 %T\n", k, x)
	}
}

func sw1(k int, v any) {
	switch x := v.(type) {
	case T3:
		fmt.Printf("%d sw1 c1 %T\n", k, x)
	case T40:
		fmt.Printf("%d sw1 c2 %T\n", k, x)
	case fmt.Stringer:
		fmt.Printf("%d sw1 c3 %T\n", k, x)
	case *T37:
		fmt.Printf("%d sw1 c4 %T\n", k, x)
	case T45:
		fmt.Printf("%d sw1 c5 %T\n", k, x)
	case map[string]int:
		fmt.Printf("%d sw1 c6 %T\n", k, x)
	default:
		fmt.Printf("%d sw1 default %T\n", k, x)
	case *T43:
		fmt.Printf("%d sw1 c7 %T\n", k, x)
	case ISet, T32, bool:
		fmt.Printf("%d sw1 c10 %T\n", k, x)
	case *T29, *T39:
		fmt.Printf("%d sw1 c12 %T\n", k, x)
	case T16, *T33:
		fmt.Printf("%d sw1 c14 %T\n", k, x)
	case *T13:
		fmt.Printf("%d sw1 c15 %T\n", k, x)
	case *T3, T33, *T0:
		fmt.Printf("%d sw1 c18 %T\n", k, x)
	case *T26, *T10:
		fmt.Printf("%d sw1 c20 %T\n", k, x)
	case int:
		fmt.Printf("%d sw1 c21 %T\n", k, x)
	case *T6, *T40, *T36:
		fmt.Printf("%d sw1 c24 %T\n", k, x)
	case *T55:
		fmt.Printf("%d sw1 c25 %T\n", k, x)
	case *T49:
		fmt.Printf("%d sw1 c26 %T\n", k, x)
	}
}

func sw2(k int, v any) {
	switch x := v.(type) {
	default:
		fmt.Printf("%d sw2 default %T\n", k, x)
	case T14, T30:
		fmt.Printf("%d sw2 c2 %T\n", k, x)
	case *T20:
		fmt.Printf("%d sw2 c3 %T\n", k, x)
	case T11:
		fmt.Printf("%d sw2 c4 %T\n", k, x)
	case *T12:
		fmt.Printf("%d sw2 c5 %T\n", k, x)
	case *T27:
		fmt.Printf("%d sw2 c6 %T\n", k, x)
	case T18:
		fmt.Printf("%d sw2 c7 %T\n", k, x)
	case *T40, *T16:
		fmt.Printf("%d sw2 c9 %T\n", k, x)
	case rune, *T54, *int:
		fmt.Printf("%d sw2 c12 %T\n", k, x)
	case *T44:
		fmt.Printf("%d sw2 c13 %T\n", k, x)
	case *T30, *T39:
		fmt.Printf("%d sw2 c15 %T\n", k, x)
	case [1]any, T17, fmt.Stringer:
		fmt.Printf("%d sw2 c18 %T\n", k, x)
	case I4:
		fmt.Printf("%d sw2 c19 %T\n", k, x)
	case T37:
		fmt.Printf("%d sw2 c20 %T\n", k, x)
	case T13, interface {
		M0() int
		M2(int) int
	}:
		fmt.Printf("%d sw2 c22 %T\n", k, x)
	case *T38, interface{ M1() string }, *T41:
		fmt.Printf("%d sw2 c25 %T\n", k, x)
	case *T17:
		fmt.Printf("%d sw2 c26 %T\n", k, x)
	}
}

func sw3(k int, v any) {
	switch x := v.(type) {
	case T25:
		fmt.Printf("%d sw3 c1 %T\n", k, x)
	case *T52:
		fmt.Printf("%d sw3 c2 %T\n", k, x)
	case T1:
		fmt.Printf("%d sw3 c3 %T\n", k, x)
	default:
		fmt.Printf("%d sw3 default %T\n", k, x)
	case T49:
		fmt.Printf("%d sw3 c4 %T\n", k, x)
	case *T45:
		fmt.Printf("%d sw3 c5 %T\n", k, x)
	case IL, bool, T12:
		fmt.Printf("%d sw3 c8 %T\n", k, x)
	case struct{}:
		fmt.Printf("%d sw3 c9 %T\n", k, x)
	case byte:
		fmt.Printf("%d sw3 c10 %T\n", k, x)
	case T15, I2:
		fmt.Printf("%d sw3 c12 %T\n", k, x)
	case T39:
		fmt.Printf("%d sw3 c13 %T\n", k, x)
	case []byte, *T54:
		fmt.Printf("%d sw3 c15 %T\n", k, x)
	case *T8, T58:
		fmt.Printf("%d sw3 c17 %T\n", k, x)
	case IP:
		fmt.Printf("%d sw3 c18 %T\n", k, x)
	case T17:
		fmt.Printf("%d sw3 c19 %T\n", k, x)
	case float64, *T9, *T55:
		fmt.Printf("%d sw3 c22 %T\n", k, x)
	case T6, T32:
		fmt.Printf("%d sw3 c24 %T\n", k, x)
	case T20:
		fmt.Printf("%d sw3 c25 %T\n", k, x)
	case T55:
		fmt.Printf("%d sw3 c26 %T\n", k, x)
	}
}

func sw4(k int, v any) {
	switch x := v.(type) {
	default:
		fmt.Printf("%d sw4 default %T\n", k, x)
	case T58, IL:
		fmt.Printf("%d sw4 c2 %T\n", k, x)
	case *T4, T28, T23:
		fmt.Printf("%d sw4 c5 %T\n", k, x)
	case *T55:
		fmt.Printf("%d sw4 c6 %T\n", k, x)
	case *T43:
		fmt.Printf("%d sw4 c7 %T\n", k, x)
	case *T39:
		fmt.Printf("%d sw4 c8 %T\n", k, x)
	case T51:
		fmt.Printf("%d sw4 c9 %T\n", k, x)
	case *T16:
		fmt.Printf("%d sw4 c10 %T\n", k, x)
	case [1]any:
		fmt.Printf("%d sw4 c11 %T\n", k, x)
	case T38:
		fmt.Printf("%d sw4 c12 %T\n", k, x)
	case T15, chan int:
		fmt.Printf("%d sw4 c14 %T\n", k, x)
	case T8:
		fmt.Printf("%d sw4 c15 %T\n", k, x)
	case *T47:
		fmt.Printf("%d sw4 c16 %T\n", k, x)
	case IG[int]:
		fmt.Printf("%d sw4 c17 %T\n", k, x)
	case *T53:
		fmt.Printf("%d sw4 c18 %T\n", k, x)
	case *T5:
		fmt.Printf("%d sw4 c19 %T\n", k, x)
	case T22, *T14, IP:
		fmt.Printf("%d sw4 c22 %T\n", k, x)
	case T36, T37:
		fmt.Printf("%d sw4 c24 %T\n", k, x)
	case *T7:
		fmt.Printf("%d sw4 c25 %T\n", k, x)
	case *T56:
		fmt.Printf("%d sw4 c26 %T\n", k, x)
	}
}

func sw5(k int, v any) {
	switch x := v.(type) {
	case I01, T0:
		fmt.Printf("%d sw5 c2 %T\n", k, x)
	case T31, T1, T42:
		fmt.Printf("%d sw5 c5 %T\n", k, x)
	case func(int) int:
		fmt.Printf("%d sw5 c6 %T\n", k, x)
	case T10:
		fmt.Printf("%d sw5 c7 %T\n", k, x)
	default:
		fmt.Printf("%d sw5 default %T\n", k, x)
	case *T8, T56, nil:
		fmt.Printf("%d sw5 c10 %T\n", k, x)
	case T54:
		fmt.Printf("%d sw5 c11 %T\n", k, x)
	case *T18:
		fmt.Printf("%d sw5 c12 %T\n", k, x)
	case T6:
		fmt.Printf("%d sw5 c13 %T\n", k, x)
	case *T24:
		fmt.Printf("%d sw5 c14 %T\n", k, x)
	case []int, *T50, ISet:
		fmt.Printf("%d sw5 c17 %T\n", k, x)
	case *T54:
		fmt.Printf("%d sw5 c18 %T\n", k, x)
	case T59:
		fmt.Printf("%d sw5 c19 %T\n", k, x)
	case T32, T15, *T44:
		fmt.Printf("%d sw5 c22 %T\n", k, x)
	case float64, *T11, T35:
		fmt.Printf("%d sw5 c25 %T\n", k, x)
	case IES:
		fmt.Printf("%d sw5 c26 %T\n", k, x)
	}
}

func main() {
	var vs []any
	vs = append(vs, T0("a"))
	vs = append(vs, T0("b"))
	vs = append(vs, ptrTo(T0("a")))
	vs = append(vs, T1{"k": 1})
	vs = append(vs, T1(nil))
	vs = append(vs, ptrTo(T1{"k": 1}))
	vs = append(vs, T2{1, 2})
	vs = append(vs, T2{})
	vs = append(vs, ptrTo(T2{1, 2}))
	vs = append(vs, T3(65))
	vs = append(vs, T3(7))
	vs = append(vs, ptrTo(T3(65)))
	vs = append(vs, (*T3)(nil))
	vs = append(vs, T4{T3: ptrTo(T3(65)), T0: T0("a")})
	vs = append(vs, ptrTo(T4{T3: ptrTo(T3(65)), T0: T0("a")}))
	vs = append(vs, T5{T1: T1{"k": 1}, T2: ptrTo(T2{1, 2})})
	vs = append(vs, ptrTo(T5{T1: T1{"k": 1}, T2: ptrTo(T2{1, 2})}))
	vs = append(vs, T6{1, 2})
	vs = append(vs, T6{})
	vs = append(vs, ptrTo(T6{1, 2}))
	vs = append(vs, T7(65))
	vs = append(vs, T7(7))
	vs = append(vs, ptrTo(T7(65)))
	vs = append(vs, (*T7)(nil))
	vs = append(vs, T8(nil))
	vs = append(vs, ptrTo(T8(nil)))
	vs = append(vs, T9{"k": 1})
	vs = append(vs, T9(nil))
	vs = append(vs, ptrTo(T9{"k": 1}))
	vs = append(vs, (*T9)(nil))
	vs = append(vs, T10(66))
	vs = append(vs, ptrTo(T10(66)))
	vs = append(vs, T11{1})
	vs = append(vs, T11{[]int{1}})
	vs = append(vs, T11{})
	vs = append(vs, ptrTo(T11{1}))
	vs = append(vs, T12(3))
	vs = append(vs, T12(4))
	vs = append(vs, ptrTo(T12(3)))
	vs = append(vs, T13{})
	vs = append(vs, ptrTo(T13{}))
	vs = append(vs, T14{1, "x"})
	vs = append(vs, T14{})
	vs = append(vs, ptrTo(T14{1, "x"}))
	vs = append(vs, (*T14)(nil))
	vs = append(vs, T15("a"))
	vs = append(vs, T15("b"))
	vs = append(vs, ptrTo(T15("a")))
	vs = append(vs, T16(3))
	vs = append(vs, T16(4))
	vs = append(vs, ptrTo(T16(3)))
	vs = append(vs, T17{1, "x"})
	vs = append(vs, T17{})
	vs = append(vs, ptrTo(T17{1, "x"}))
	vs = append(vs, T18{T0: T0("a"), T9: T9{"k": 1}})
	vs = append(vs, T18{})
	vs = append(vs, ptrTo(T18{T0: T0("a"), T9: T9{"k": 1}}))
	vs = append(vs, (*T18)(nil))
	vs = append(vs, T19("a"))
	vs = append(vs, T19("b"))
	vs = append(vs, ptrTo(T19("a")))
	vs = append(vs, T20{1})
	vs = append(vs, T20{[]int{1}})
	vs = append(vs, T20{})
	vs = append(vs, ptrTo(T20{1}))
	vs = append(vs, T21("a"))
	vs = append(vs, T21("b"))
	vs = append(vs, ptrTo(T21("a")))
	vs = append(vs, T22{T16: ptrTo(T16(3)), T11: T11{1}})
	vs = append(vs, ptrTo(T22{T16: ptrTo(T16(3)), T11: T11{1}}))
	vs = append(vs, T23{T3: T3(65), T12: T12(3)})
	vs = append(vs, ptrTo(T23{T3: T3(65), T12: T12(3)}))
	vs = append(vs, (*T23)(nil))
	vs = append(vs, T24{T12: T12(3), T16: T16(3)})
	vs = append(vs, T24{})
	vs = append(vs, ptrTo(T24{T12: T12(3), T16: T16(3)}))
	vs = append(vs, T25{T3: T3(65)})
	vs = append(vs, ptrTo(T25{T3: T3(65)}))
	vs = append(vs, (*T25)(nil))
	vs = append(vs, T26{})
	vs = append(vs, ptrTo(T26{}))
	vs = append(vs, T27{T0: T0("a")})
	vs = append(vs, ptrTo(T27{T0: T0("a")}))
	vs = append(vs, (*T27)(nil))
	vs = append(vs, T28(1+2i))
	vs = append(vs, ptrTo(T28(1+2i)))
	vs = append(vs, T29{1, "x"})
	vs = append(vs, T29{})
	vs = append(vs, ptrTo(T29{1, "x"}))
	vs = append(vs, T30(1+2i))
	vs = append(vs, ptrTo(T30(1+2i)))
	vs = append(vs, T31{1})
	vs = append(vs, T31{"q"})
	vs = append(vs, ptrTo(T31{1}))
	vs = append(vs, T32(nil))
	vs = append(vs, ptrTo(T32(nil)))
	vs = append(vs, T33(nil))
	vs = append(vs, ptrTo(T33(nil)))
	vs = append(vs, T34{T2: T2{1, 2}, T21: T21("a")})
	vs = append(vs, T34{})
	vs = append(vs, ptrTo(T34{T2: T2{1, 2}, T21: T21("a")}))
	vs = append(vs, T35("a"))
	vs = append(vs, T35("b"))
	vs = append(vs, ptrTo(T35("a")))
	vs = append(vs, (*T35)(nil))
	vs = append(vs, T36{T20: ptrTo(T20{1}), T12: ptrTo(T12(3))})
	vs = append(vs, ptrTo(T36{T20: ptrTo(T20{1}), T12: ptrTo(T12(3))}))
	vs = append(vs, (*T36)(nil))
	vs = append(vs, T37(9))
	vs = append(vs, ptrTo(T37(9)))
	vs = append(vs, T38{1})
	vs = append(vs, T38{[]int{1}})
	vs = append(vs, T38{})
	vs = append(vs, ptrTo(T38{1}))
	vs = append(vs, T39{T37: T37(9), T1: T1{"k": 1}})
	vs = append(vs, ptrTo(T39{T37: T37(9), T1: T1{"k": 1}}))
	vs = append(vs, T40{1, 2})
	vs = append(vs, T40{})
	vs = append(vs, ptrTo(T40{1, 2}))
	vs = append(vs, T41{T3: ptrTo(T3(65))})
	vs = append(vs, ptrTo(T41{T3: ptrTo(T3(65))}))
	vs = append(vs, T42(1.5))
	vs = append(vs, ptrTo(T42(1.5)))
	vs = append(vs, T43{T19: T19("a"), T16: T16(3)})
	vs = append(vs, T43{})
	vs = append(vs, ptrTo(T43{T19: T19("a"), T16: T16(3)}))
	vs = append(vs, T44(true))
	vs = append(vs, ptrTo(T44(true)))
	vs = append(vs, T45{})
	vs = append(vs, ptrTo(T45{}))
	vs = append(vs, T46[int]{})
	vs = append(vs, ptrTo(T46[int]{}))
	vs = append(vs, T47(nil))
	vs = append(vs, ptrTo(T47(nil)))
	vs = append(vs, (*T47)(nil))
	vs = append(vs, T48[any]{})
	vs = append(vs, ptrTo(T48[any]{}))
	vs = append(vs, (*T48[any])(nil))
	vs = append(vs, T49(1.5))
	vs = append(vs, ptrTo(T49(1.5)))
	vs = append(vs, T50("a"))
	vs = append(vs, T50("b"))
	vs = append(vs, ptrTo(T50("a")))
	vs = append(vs, (*T50)(nil))
	vs = append(vs, T51{T28: ptrTo(T28(1 + 2i))})
	vs = append(vs, ptrTo(T51{T28: ptrTo(T28(1 + 2i))}))
	vs = append(vs, T52{T50: ptrTo(T50("a")), T29: T29{1, "x"}})
	vs = append(vs, ptrTo(T52{T50: ptrTo(T50("a")), T29: T29{1, "x"}}))
	vs = append(vs, T53(3))
	vs = append(vs, T53(4))
	vs = append(vs, ptrTo(T53(3)))
	vs = append(vs, T54(true))
	vs = append(vs, ptrTo(T54(true)))
	vs = append(vs, (*T54)(nil))
	vs = append(vs, T55{})
	vs = append(vs, ptrTo(T55{}))
	vs = append(vs, T56{T29: T29{1, "x"}, T17: T17{1, "x"}})
	vs = append(vs, T56{})
	vs = append(vs, ptrTo(T56{T29: T29{1, "x"}, T17: T17{1, "x"}}))
	vs = append(vs, (*T56)(nil))
	vs = append(vs, T57{T54: ptrTo(T54(true)), T29: T29{1, "x"}})
	vs = append(vs, ptrTo(T57{T54: ptrTo(T54(true)), T29: T29{1, "x"}}))
	vs = append(vs, T58("xy"))
	vs = append(vs, T58(nil))
	vs = append(vs, ptrTo(T58("xy")))
	vs = append(vs, T59{1, nil})
	vs = append(vs, T59{2, []int{3}})
	vs = append(vs, ptrTo(T59{1, nil}))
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

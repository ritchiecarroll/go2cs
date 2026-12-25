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

type T0 complex128

func (*T0) M4(p *int) *int { *p += 1; return p }

type T1 float64

func (T1) M3(v ...int) (int, error) { return len(v) + 2, nil }

func (*T1) M0() int { return 3 }

type T2 struct {
	A int
	B string
}

type T3 []int

func (T3) priv() int { return 4 * 3 }

type T4 [2]int

func (*T4) M3(v ...int) (int, error) { return len(v) + 5, nil }

type T5 struct {
	A int
	B string
}

func (T5) M4(p *int) *int { *p += 6; return p }

type T6 []byte

func (T6) M0() int { return 7 }

func (T6) Set(a int) { seen = append(seen, a+8) }

func (*T6) M1() string { return "m9" }

type T7 [1]any

type T8 chan int

func (T8) M3(v ...int) (int, error) { return len(v) + 10, nil }

func (T8) String() string { return "S11" }

type T9 struct {
	p int
	Q []int
}

func (T9) M4(p *int) *int { *p += 12; return p }

type T10 [1]any

func (*T10) String() string { return "S13" }

func (T10) M4(p *int) *int { *p += 14; return p }

func (T10) Len() int { return 15 * 2 }

type T11 rune

func (T11) M4(p *int) *int { *p += 16; return p }

func (*T11) M3(v ...int) (int, error) { return len(v) + 17, nil }

type T12 struct {
	T11
}

func (*T12) Set(a int) { seen = append(seen, a+18) }

func (T12) M1() string { return "m19" }

func (T12) M4(p *int) *int { *p += 20; return p }

type T13 int

func (T13) Unwrap() error { return nil }

func (T13) Len() int { return 22 * 2 }

type T14 struct{}

func (*T14) Set(a int) { seen = append(seen, a+23) }

type T15 complex128

type T16 struct {
	T5
	*T11
}

func (T16) Set(a int) { seen = append(seen, a+24) }

func (T16) Unwrap() error { return nil }

func (*T16) String() string { return "S26" }

func (*T16) Error() string { return "E27" }

type T17 struct {
	T10
	T11
	fmt.Stringer
}

type T18 struct {
	T9
	*T11
}

func (*T18) Error() string { return "E28" }

type T19 struct {
	T5
	C int
}

type T20 []int

type T21 map[string]int

func (T21) M1() string { return "m29" }

func (T21) Set(a int) { seen = append(seen, a+30) }

func (*T21) M3(v ...int) (int, error) { return len(v) + 31, nil }

type T22 int

func (T22) M0() int { return 32 }

func (T22) Unwrap() error { return nil }

func (*T22) M4(p *int) *int { *p += 34; return p }

func (*T22) Error() string { return "E35" }

type T23 struct {
	T10
	fmt.Stringer
}

type T24[E any] struct{ V E }

func (T24[E]) Error() string { return "E36" }

func (T24[E]) M2(a int) int { return a + 37 }

func (T24[E]) M4(p *int) *int { *p += 38; return p }

func (T24[E]) M3(v ...int) (int, error) { return len(v) + 39, nil }

type T25[E any] struct {
	N int
	P *E
}

func (T25[E]) M4(p *int) *int { *p += 40; return p }

type T26 int

type T27 struct{}

func (*T27) Unwrap() error { return nil }

func (*T27) Error() string { return "E42" }

type T28 float64

func (T28) Set(a int) { seen = append(seen, a+43) }

func (T28) Len() int { return 44 * 2 }

type T29 [2]int

type T30 struct {
	T26
	T10
	fmt.Stringer
}

type T31 struct {
	T29
	*T20
	I2
}

type T32 [1]any

func (T32) Unwrap() error { return nil }

func (*T32) Error() string { return "E46" }

func (T32) M1() string { return "m47" }

type T33 int

func (T33) priv() int { return 48 * 3 }

func (T33) Set(a int) { seen = append(seen, a+49) }

func (T33) M2(a int) int { return a + 50 }

func (*T33) String() string { return "S51" }

type T34 byte

type T35 float64

func (T35) M3(v ...int) (int, error) { return len(v) + 52, nil }

func (T35) Set(a int) { seen = append(seen, a+53) }

func (T35) M4(p *int) *int { *p += 54; return p }

func (*T35) Len() int { return 55 * 2 }

type T36[E any] []E

func (*T36[E]) Error() string { return "E56" }

func (*T36[E]) M0() int { return 57 }

func (*T36[E]) M1() string { return "m58" }

type T37 uint64

func (T37) priv() int { return 59 * 3 }

type T38 byte

func (*T38) M0() int { return 60 }

func (*T38) M1() string { return "m61" }

func (T38) priv() int { return 62 * 3 }

func (T38) M3(v ...int) (int, error) { return len(v) + 63, nil }

type T39 struct {
	p int
	Q []int
}

func (*T39) priv() int { return 64 * 3 }

type T40 struct {
	*T27
	T11
	fmt.Stringer
}

type T41 uint64

func (T41) priv() int { return 65 * 3 }

func (T41) Unwrap() error { return nil }

type T42 struct {
	T35
	I2
}

func (*T42) String() string { return "S67" }

func (T42) Set(a int) { seen = append(seen, a+68) }

func (T42) M1() string { return "m69" }

type T43 struct {
	A int
	B string
}

func (T43) String() string { return "S70" }

type T44 struct {
	T21
	*T41
	error
}

func (T44) Error() string { return "E71" }

func (*T44) M2(a int) int { return a + 72 }

func (*T44) M3(v ...int) (int, error) { return len(v) + 73, nil }

type T45 struct {
	T22
	*T3
}

func (T45) M0() int { return 74 }

func (*T45) M4(p *int) *int { *p += 75; return p }

func (T45) M2(a int) int { return a + 76 }

type T46 struct {
	*T2
	I2
}

type T47 struct {
	p int
	Q []int
}

func (T47) M2(a int) int { return a + 77 }

func (T47) priv() int { return 78 * 3 }

type T48 func(int) int

func (T48) Set(a int) { seen = append(seen, a+79) }

func (*T48) M1() string { return "m80" }

func (*T48) Error() string { return "E81" }

func (T48) String() string { return "S82" }

type T49 struct {
	T48
	T47
	fmt.Stringer
}

type T50 struct {
	p int
	Q []int
}

func (T50) String() string { return "S83" }

func (*T50) Unwrap() error { return nil }

func (T50) M4(p *int) *int { *p += 85; return p }

func (T50) M1() string { return "m86" }

type T51 func(int) int

func (T51) Error() string { return "E87" }

func (T51) M1() string { return "m88" }

type T52 bool

func (T52) String() string { return "S89" }

func (*T52) M3(v ...int) (int, error) { return len(v) + 90, nil }

type T53 chan int

type T54 rune

func (T54) Unwrap() error { return nil }

func (*T54) String() string { return "S92" }

type T55 struct {
	T37
	*T28
	C int
}

func (T55) M0() int { return 93 }

func (*T55) Unwrap() error { return nil }

type T56[E any] map[string]E

func (T56[E]) Error() string { return "E95" }

func (*T56[E]) M0() int { return 96 }

func (*T56[E]) String() string { return "S97" }

func (T56[E]) priv() int { return 98 * 3 }

type T57 struct {
	T15
	T28
	I2
}

type T58 struct {
	p int
	Q []int
}

func (T58) M4(p *int) *int { *p += 99; return p }

func (*T58) Unwrap() error { return nil }

func (T58) Len() int { return 101 * 2 }

func (*T58) M1() string { return "m102" }

type T59 []int

func (*T59) M4(p *int) *int { *p += 103; return p }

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
	case T8:
		fmt.Printf("%d sw0 c1 %T\n", k, x)
	case T6:
		fmt.Printf("%d sw0 c2 %T\n", k, x)
	case *T47, I3, *T55:
		fmt.Printf("%d sw0 c5 %T\n", k, x)
	default:
		fmt.Printf("%d sw0 default %T\n", k, x)
	case IL, T1:
		fmt.Printf("%d sw0 c7 %T\n", k, x)
	case T9:
		fmt.Printf("%d sw0 c8 %T\n", k, x)
	case *T29:
		fmt.Printf("%d sw0 c9 %T\n", k, x)
	case fmt.Stringer:
		fmt.Printf("%d sw0 c10 %T\n", k, x)
	case T47:
		fmt.Printf("%d sw0 c11 %T\n", k, x)
	case T36[string]:
		fmt.Printf("%d sw0 c12 %T\n", k, x)
	case T38, func(int) int, T25[int]:
		fmt.Printf("%d sw0 c15 %T\n", k, x)
	case *T49:
		fmt.Printf("%d sw0 c16 %T\n", k, x)
	case T16:
		fmt.Printf("%d sw0 c17 %T\n", k, x)
	case interface{ Unwrap() error }:
		fmt.Printf("%d sw0 c18 %T\n", k, x)
	case T52:
		fmt.Printf("%d sw0 c19 %T\n", k, x)
	case *T2:
		fmt.Printf("%d sw0 c20 %T\n", k, x)
	case *T45:
		fmt.Printf("%d sw0 c21 %T\n", k, x)
	case *T36[string]:
		fmt.Printf("%d sw0 c22 %T\n", k, x)
	case IES, bool:
		fmt.Printf("%d sw0 c24 %T\n", k, x)
	case *T31, T59:
		fmt.Printf("%d sw0 c26 %T\n", k, x)
	}
}

func sw1(k int, v any) {
	switch x := v.(type) {
	case T47, *T52, *T2:
		fmt.Printf("%d sw1 c3 %T\n", k, x)
	case T8:
		fmt.Printf("%d sw1 c4 %T\n", k, x)
	default:
		fmt.Printf("%d sw1 default %T\n", k, x)
	case IP, *T27:
		fmt.Printf("%d sw1 c6 %T\n", k, x)
	case byte, T16, *T31:
		fmt.Printf("%d sw1 c9 %T\n", k, x)
	case T28, *T10:
		fmt.Printf("%d sw1 c11 %T\n", k, x)
	case interface{ Unwrap() error }:
		fmt.Printf("%d sw1 c12 %T\n", k, x)
	case T13, I1, T53:
		fmt.Printf("%d sw1 c15 %T\n", k, x)
	case T24[T0]:
		fmt.Printf("%d sw1 c16 %T\n", k, x)
	case T51:
		fmt.Printf("%d sw1 c17 %T\n", k, x)
	case *T36[string]:
		fmt.Printf("%d sw1 c18 %T\n", k, x)
	case I4:
		fmt.Printf("%d sw1 c19 %T\n", k, x)
	case *T40:
		fmt.Printf("%d sw1 c20 %T\n", k, x)
	case error:
		fmt.Printf("%d sw1 c21 %T\n", k, x)
	case fmt.Stringer:
		fmt.Printf("%d sw1 c22 %T\n", k, x)
	case *T26:
		fmt.Printf("%d sw1 c23 %T\n", k, x)
	case *T9:
		fmt.Printf("%d sw1 c24 %T\n", k, x)
	case *T39:
		fmt.Printf("%d sw1 c25 %T\n", k, x)
	case *T44:
		fmt.Printf("%d sw1 c26 %T\n", k, x)
	}
}

func sw2(k int, v any) {
	switch x := v.(type) {
	case T50, T49, *T37:
		fmt.Printf("%d sw2 c3 %T\n", k, x)
	case I3:
		fmt.Printf("%d sw2 c4 %T\n", k, x)
	case *T44, []byte, T42:
		fmt.Printf("%d sw2 c7 %T\n", k, x)
	default:
		fmt.Printf("%d sw2 default %T\n", k, x)
	case chan int:
		fmt.Printf("%d sw2 c8 %T\n", k, x)
	case *T49, *T8, T0:
		fmt.Printf("%d sw2 c11 %T\n", k, x)
	case *T1, [2]int, *T48:
		fmt.Printf("%d sw2 c14 %T\n", k, x)
	case interface{ Unwrap() error }:
		fmt.Printf("%d sw2 c15 %T\n", k, x)
	case ISet, T38:
		fmt.Printf("%d sw2 c17 %T\n", k, x)
	case T15, T4, T10:
		fmt.Printf("%d sw2 c20 %T\n", k, x)
	case *T27, *T30:
		fmt.Printf("%d sw2 c22 %T\n", k, x)
	case T29, *T38:
		fmt.Printf("%d sw2 c24 %T\n", k, x)
	case *T57:
		fmt.Printf("%d sw2 c25 %T\n", k, x)
	case T40:
		fmt.Printf("%d sw2 c26 %T\n", k, x)
	}
}

func sw3(k int, v any) {
	switch x := v.(type) {
	default:
		fmt.Printf("%d sw3 default %T\n", k, x)
	case T29, *T19, *T59:
		fmt.Printf("%d sw3 c3 %T\n", k, x)
	case T16, T35, T42:
		fmt.Printf("%d sw3 c6 %T\n", k, x)
	case chan int:
		fmt.Printf("%d sw3 c7 %T\n", k, x)
	case I2, IP:
		fmt.Printf("%d sw3 c9 %T\n", k, x)
	case T21:
		fmt.Printf("%d sw3 c10 %T\n", k, x)
	case T56[int]:
		fmt.Printf("%d sw3 c11 %T\n", k, x)
	case *T55, map[string]int:
		fmt.Printf("%d sw3 c13 %T\n", k, x)
	case T13, *T44, *T45:
		fmt.Printf("%d sw3 c16 %T\n", k, x)
	case *T22, *T9:
		fmt.Printf("%d sw3 c18 %T\n", k, x)
	case T23:
		fmt.Printf("%d sw3 c19 %T\n", k, x)
	case T36[string], T18, *T4:
		fmt.Printf("%d sw3 c22 %T\n", k, x)
	case *T6, *T51, IL:
		fmt.Printf("%d sw3 c25 %T\n", k, x)
	case *T39:
		fmt.Printf("%d sw3 c26 %T\n", k, x)
	}
}

func sw4(k int, v any) {
	switch x := v.(type) {
	default:
		fmt.Printf("%d sw4 default %T\n", k, x)
	case T5:
		fmt.Printf("%d sw4 c1 %T\n", k, x)
	case *T49:
		fmt.Printf("%d sw4 c2 %T\n", k, x)
	case *T20, T21:
		fmt.Printf("%d sw4 c4 %T\n", k, x)
	case ISet, *T43, *T32:
		fmt.Printf("%d sw4 c7 %T\n", k, x)
	case *T59:
		fmt.Printf("%d sw4 c8 %T\n", k, x)
	case *T23:
		fmt.Printf("%d sw4 c9 %T\n", k, x)
	case *T8:
		fmt.Printf("%d sw4 c10 %T\n", k, x)
	case *T42, T49, *T15:
		fmt.Printf("%d sw4 c13 %T\n", k, x)
	case I1:
		fmt.Printf("%d sw4 c14 %T\n", k, x)
	case []int:
		fmt.Printf("%d sw4 c15 %T\n", k, x)
	case *T11:
		fmt.Printf("%d sw4 c16 %T\n", k, x)
	case *T19, T51:
		fmt.Printf("%d sw4 c18 %T\n", k, x)
	case [2]int:
		fmt.Printf("%d sw4 c19 %T\n", k, x)
	case *T18:
		fmt.Printf("%d sw4 c20 %T\n", k, x)
	case T1, []byte:
		fmt.Printf("%d sw4 c22 %T\n", k, x)
	case IL:
		fmt.Printf("%d sw4 c23 %T\n", k, x)
	case T34:
		fmt.Printf("%d sw4 c24 %T\n", k, x)
	case T14, map[string]int:
		fmt.Printf("%d sw4 c26 %T\n", k, x)
	}
}

func sw5(k int, v any) {
	switch x := v.(type) {
	case bool, fmt.Stringer:
		fmt.Printf("%d sw5 c2 %T\n", k, x)
	case *T57:
		fmt.Printf("%d sw5 c3 %T\n", k, x)
	case [2]int, *T32:
		fmt.Printf("%d sw5 c5 %T\n", k, x)
	default:
		fmt.Printf("%d sw5 default %T\n", k, x)
	case *T13, *T2, IES:
		fmt.Printf("%d sw5 c8 %T\n", k, x)
	case T19:
		fmt.Printf("%d sw5 c9 %T\n", k, x)
	case T0:
		fmt.Printf("%d sw5 c10 %T\n", k, x)
	case I0:
		fmt.Printf("%d sw5 c11 %T\n", k, x)
	case *T7, *T24[T0]:
		fmt.Printf("%d sw5 c13 %T\n", k, x)
	case *T59:
		fmt.Printf("%d sw5 c14 %T\n", k, x)
	case T28:
		fmt.Printf("%d sw5 c15 %T\n", k, x)
	case I3:
		fmt.Printf("%d sw5 c16 %T\n", k, x)
	case T35, chan int:
		fmt.Printf("%d sw5 c18 %T\n", k, x)
	case *T14, *T33, I0L:
		fmt.Printf("%d sw5 c21 %T\n", k, x)
	case T33:
		fmt.Printf("%d sw5 c22 %T\n", k, x)
	case *T27:
		fmt.Printf("%d sw5 c23 %T\n", k, x)
	case float64:
		fmt.Printf("%d sw5 c24 %T\n", k, x)
	case *T12:
		fmt.Printf("%d sw5 c25 %T\n", k, x)
	case *T20:
		fmt.Printf("%d sw5 c26 %T\n", k, x)
	}
}

func main() {
	var vs []any
	vs = append(vs, T0(1+2i))
	vs = append(vs, ptrTo(T0(1+2i)))
	vs = append(vs, (*T0)(nil))
	vs = append(vs, T1(1.5))
	vs = append(vs, ptrTo(T1(1.5)))
	vs = append(vs, T2{1, "x"})
	vs = append(vs, T2{})
	vs = append(vs, ptrTo(T2{1, "x"}))
	vs = append(vs, T3{1, 2})
	vs = append(vs, T3(nil))
	vs = append(vs, T3{})
	vs = append(vs, ptrTo(T3{1, 2}))
	vs = append(vs, T4{1, 2})
	vs = append(vs, T4{})
	vs = append(vs, ptrTo(T4{1, 2}))
	vs = append(vs, (*T4)(nil))
	vs = append(vs, T5{1, "x"})
	vs = append(vs, T5{})
	vs = append(vs, ptrTo(T5{1, "x"}))
	vs = append(vs, (*T5)(nil))
	vs = append(vs, T6("xy"))
	vs = append(vs, T6(nil))
	vs = append(vs, ptrTo(T6("xy")))
	vs = append(vs, T7{1})
	vs = append(vs, T7{"q"})
	vs = append(vs, ptrTo(T7{1}))
	vs = append(vs, (*T7)(nil))
	vs = append(vs, T8(nil))
	vs = append(vs, ptrTo(T8(nil)))
	vs = append(vs, (*T8)(nil))
	vs = append(vs, T9{1, nil})
	vs = append(vs, T9{2, []int{3}})
	vs = append(vs, ptrTo(T9{1, nil}))
	vs = append(vs, T10{1})
	vs = append(vs, T10{"q"})
	vs = append(vs, ptrTo(T10{1}))
	vs = append(vs, T11(66))
	vs = append(vs, ptrTo(T11(66)))
	vs = append(vs, (*T11)(nil))
	vs = append(vs, T12{T11: T11(66)})
	vs = append(vs, T12{})
	vs = append(vs, ptrTo(T12{T11: T11(66)}))
	vs = append(vs, (*T12)(nil))
	vs = append(vs, T13(3))
	vs = append(vs, T13(4))
	vs = append(vs, ptrTo(T13(3)))
	vs = append(vs, T14{})
	vs = append(vs, ptrTo(T14{}))
	vs = append(vs, T15(1+2i))
	vs = append(vs, ptrTo(T15(1+2i)))
	vs = append(vs, T16{T5: T5{1, "x"}, T11: ptrTo(T11(66))})
	vs = append(vs, ptrTo(T16{T5: T5{1, "x"}, T11: ptrTo(T11(66))}))
	vs = append(vs, (*T16)(nil))
	vs = append(vs, T17{T10: T10{1}, T11: T11(66)})
	vs = append(vs, ptrTo(T17{T10: T10{1}, T11: T11(66)}))
	vs = append(vs, (*T17)(nil))
	vs = append(vs, T18{T9: T9{1, nil}, T11: ptrTo(T11(66))})
	vs = append(vs, ptrTo(T18{T9: T9{1, nil}, T11: ptrTo(T11(66))}))
	vs = append(vs, T19{T5: T5{1, "x"}})
	vs = append(vs, T19{})
	vs = append(vs, ptrTo(T19{T5: T5{1, "x"}}))
	vs = append(vs, T20{1, 2})
	vs = append(vs, T20(nil))
	vs = append(vs, T20{})
	vs = append(vs, ptrTo(T20{1, 2}))
	vs = append(vs, T21{"k": 1})
	vs = append(vs, T21(nil))
	vs = append(vs, ptrTo(T21{"k": 1}))
	vs = append(vs, (*T21)(nil))
	vs = append(vs, T22(3))
	vs = append(vs, T22(4))
	vs = append(vs, ptrTo(T22(3)))
	vs = append(vs, (*T22)(nil))
	vs = append(vs, T23{T10: T10{1}})
	vs = append(vs, ptrTo(T23{T10: T10{1}}))
	vs = append(vs, (*T23)(nil))
	vs = append(vs, T24[T0]{})
	vs = append(vs, ptrTo(T24[T0]{}))
	vs = append(vs, T25[int]{})
	vs = append(vs, ptrTo(T25[int]{}))
	vs = append(vs, T26(3))
	vs = append(vs, T26(4))
	vs = append(vs, ptrTo(T26(3)))
	vs = append(vs, T27{})
	vs = append(vs, ptrTo(T27{}))
	vs = append(vs, T28(1.5))
	vs = append(vs, ptrTo(T28(1.5)))
	vs = append(vs, T29{1, 2})
	vs = append(vs, T29{})
	vs = append(vs, ptrTo(T29{1, 2}))
	vs = append(vs, T30{T26: T26(3), T10: T10{1}})
	vs = append(vs, ptrTo(T30{T26: T26(3), T10: T10{1}}))
	vs = append(vs, (*T30)(nil))
	vs = append(vs, T31{T29: T29{1, 2}, T20: ptrTo(T20{1, 2})})
	vs = append(vs, ptrTo(T31{T29: T29{1, 2}, T20: ptrTo(T20{1, 2})}))
	vs = append(vs, T32{1})
	vs = append(vs, T32{"q"})
	vs = append(vs, ptrTo(T32{1}))
	vs = append(vs, (*T32)(nil))
	vs = append(vs, T33(3))
	vs = append(vs, T33(4))
	vs = append(vs, ptrTo(T33(3)))
	vs = append(vs, (*T33)(nil))
	vs = append(vs, T34(65))
	vs = append(vs, T34(7))
	vs = append(vs, ptrTo(T34(65)))
	vs = append(vs, T35(1.5))
	vs = append(vs, ptrTo(T35(1.5)))
	vs = append(vs, T36[string]{})
	vs = append(vs, ptrTo(T36[string]{}))
	vs = append(vs, (*T36[string])(nil))
	vs = append(vs, T37(9))
	vs = append(vs, ptrTo(T37(9)))
	vs = append(vs, T38(65))
	vs = append(vs, T38(7))
	vs = append(vs, ptrTo(T38(65)))
	vs = append(vs, (*T38)(nil))
	vs = append(vs, T39{1, nil})
	vs = append(vs, T39{2, []int{3}})
	vs = append(vs, ptrTo(T39{1, nil}))
	vs = append(vs, T40{T27: ptrTo(T27{}), T11: T11(66)})
	vs = append(vs, ptrTo(T40{T27: ptrTo(T27{}), T11: T11(66)}))
	vs = append(vs, T41(9))
	vs = append(vs, ptrTo(T41(9)))
	vs = append(vs, T42{T35: T35(1.5)})
	vs = append(vs, ptrTo(T42{T35: T35(1.5)}))
	vs = append(vs, T43{1, "x"})
	vs = append(vs, T43{})
	vs = append(vs, ptrTo(T43{1, "x"}))
	vs = append(vs, (*T43)(nil))
	vs = append(vs, T44{T21: T21{"k": 1}, T41: ptrTo(T41(9))})
	vs = append(vs, ptrTo(T44{T21: T21{"k": 1}, T41: ptrTo(T41(9))}))
	vs = append(vs, (*T44)(nil))
	vs = append(vs, T45{T22: T22(3), T3: ptrTo(T3{1, 2})})
	vs = append(vs, ptrTo(T45{T22: T22(3), T3: ptrTo(T3{1, 2})}))
	vs = append(vs, T46{T2: ptrTo(T2{1, "x"})})
	vs = append(vs, ptrTo(T46{T2: ptrTo(T2{1, "x"})}))
	vs = append(vs, (*T46)(nil))
	vs = append(vs, T47{1, nil})
	vs = append(vs, T47{2, []int{3}})
	vs = append(vs, ptrTo(T47{1, nil}))
	vs = append(vs, T48(nil))
	vs = append(vs, ptrTo(T48(nil)))
	vs = append(vs, T49{T48: T48(nil), T47: T47{1, nil}})
	vs = append(vs, ptrTo(T49{T48: T48(nil), T47: T47{1, nil}}))
	vs = append(vs, T50{1, nil})
	vs = append(vs, T50{2, []int{3}})
	vs = append(vs, ptrTo(T50{1, nil}))
	vs = append(vs, (*T50)(nil))
	vs = append(vs, T51(nil))
	vs = append(vs, ptrTo(T51(nil)))
	vs = append(vs, (*T51)(nil))
	vs = append(vs, T52(true))
	vs = append(vs, ptrTo(T52(true)))
	vs = append(vs, (*T52)(nil))
	vs = append(vs, T53(nil))
	vs = append(vs, ptrTo(T53(nil)))
	vs = append(vs, T54(66))
	vs = append(vs, ptrTo(T54(66)))
	vs = append(vs, (*T54)(nil))
	vs = append(vs, T55{T37: T37(9), T28: ptrTo(T28(1.5))})
	vs = append(vs, ptrTo(T55{T37: T37(9), T28: ptrTo(T28(1.5))}))
	vs = append(vs, T56[int]{})
	vs = append(vs, ptrTo(T56[int]{}))
	vs = append(vs, T57{T15: T15(1 + 2i), T28: T28(1.5)})
	vs = append(vs, ptrTo(T57{T15: T15(1 + 2i), T28: T28(1.5)}))
	vs = append(vs, T58{1, nil})
	vs = append(vs, T58{2, []int{3}})
	vs = append(vs, ptrTo(T58{1, nil}))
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

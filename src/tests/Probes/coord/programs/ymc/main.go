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

type T0 uint64

func (T0) M3(v ...int) (int, error) { return len(v) + 1, nil }

type T1 int

func (*T1) Set(a int) { seen = append(seen, a+2) }

func (T1) M2(a int) int { return a + 3 }

func (T1) String() string { return "S4" }

func (T1) M1() string { return "m5" }

type T2 []byte

func (T2) M0() int { return 6 }

func (T2) String() string { return "S7" }

func (*T2) M4(p *int) *int { *p += 8; return p }

type T3 [2]int

func (T3) Error() string { return "E9" }

func (T3) M2(a int) int { return a + 10 }

func (*T3) Set(a int) { seen = append(seen, a+11) }

func (T3) M4(p *int) *int { *p += 12; return p }

type T4[E any] map[string]E

type T5 struct {
	A int
	B string
}

func (T5) priv() int { return 13 * 3 }

func (T5) M2(a int) int { return a + 14 }

func (T5) M4(p *int) *int { *p += 15; return p }

func (*T5) String() string { return "S16" }

type T6[E any] struct{ V E }

func (T6[E]) M2(a int) int { return a + 17 }

func (T6[E]) Unwrap() error { return nil }

func (T6[E]) M0() int { return 19 }

func (T6[E]) M3(v ...int) (int, error) { return len(v) + 20, nil }

type T7[E any] map[string]E

func (*T7[E]) Len() int { return 21 * 2 }

type T8 float64

func (*T8) M0() int { return 22 }

func (T8) Error() string { return "E23" }

type T9 string

func (T9) Unwrap() error { return nil }

func (T9) M3(v ...int) (int, error) { return len(v) + 25, nil }

type T10 string

func (*T10) Error() string { return "E26" }

type T11 []int

func (*T11) M2(a int) int { return a + 27 }

func (T11) Unwrap() error { return nil }

type T12 func(int) int

func (*T12) M4(p *int) *int { *p += 29; return p }

type T13 uint64

type T14[E any] [2]E

func (T14[E]) M4(p *int) *int { *p += 30; return p }

type T15 map[string]int

func (*T15) M2(a int) int { return a + 31 }

func (T15) String() string { return "S32" }

type T16 chan int

func (*T16) Unwrap() error { return nil }

func (T16) M0() int { return 34 }

type T17 struct {
	*T12
	T15
	I2
}

func (T17) Error() string { return "E35" }

func (*T17) M3(v ...int) (int, error) { return len(v) + 36, nil }

func (T17) M2(a int) int { return a + 37 }

type T18 func(int) int

func (*T18) Unwrap() error { return nil }

func (T18) M2(a int) int { return a + 39 }

func (T18) priv() int { return 40 * 3 }

func (T18) M4(p *int) *int { *p += 41; return p }

type T19 map[string]int

func (*T19) M3(v ...int) (int, error) { return len(v) + 42, nil }

type T20 struct {
	*T12
	error
}

type T21 struct {
	*T1
	C int
}

type T22 bool

type T23 struct{ I any }

func (*T23) M2(a int) int { return a + 43 }

type T24 func(int) int

func (*T24) M0() int { return 44 }

func (T24) M4(p *int) *int { *p += 45; return p }

type T25 struct {
	A int
	B string
}

func (T25) M4(p *int) *int { *p += 46; return p }

type T26 []int

type T27 struct {
	*T24
	T10
	I2
}

type T28[E any] struct{ V E }

func (*T28[E]) Unwrap() error { return nil }

func (T28[E]) M2(a int) int { return a + 48 }

func (T28[E]) Len() int { return 49 * 2 }

func (T28[E]) M1() string { return "m50" }

type T29 bool

func (*T29) String() string { return "S51" }

type T30 struct {
	A int
	B string
}

type T31 struct {
	T5
	T11
}

func (T31) Len() int { return 52 * 2 }

type T32 map[string]int

func (*T32) M0() int { return 53 }

func (*T32) Error() string { return "E54" }

func (*T32) Set(a int) { seen = append(seen, a+55) }

func (T32) M4(p *int) *int { *p += 56; return p }

type T33 int

func (*T33) Error() string { return "E57" }

func (T33) M0() int { return 58 }

func (*T33) priv() int { return 59 * 3 }

func (T33) Len() int { return 60 * 2 }

type T34 rune

func (*T34) Len() int { return 61 * 2 }

type T35 func(int) int

func (T35) M1() string { return "m62" }

type T36 int

func (*T36) M4(p *int) *int { *p += 63; return p }

func (T36) Len() int { return 64 * 2 }

func (T36) M0() int { return 65 }

type T37 struct {
	T26
}

func (T37) M3(v ...int) (int, error) { return len(v) + 66, nil }

func (T37) M4(p *int) *int { *p += 67; return p }

type T38 map[string]int

func (*T38) Unwrap() error { return nil }

func (*T38) Len() int { return 69 * 2 }

func (*T38) M4(p *int) *int { *p += 70; return p }

type T39[E any] [2]E

func (T39[E]) M2(a int) int { return a + 71 }

func (T39[E]) Len() int { return 72 * 2 }

func (T39[E]) Set(a int) { seen = append(seen, a+73) }

func (T39[E]) Unwrap() error { return nil }

type T40 struct {
	T35
}

type T41 complex128

type T42 struct {
	*T8
	T36
}

type T43 struct {
	T25
	*T12
	I2
}

type T44 bool

func (*T44) Error() string { return "E75" }

func (T44) String() string { return "S76" }

type T45 rune

func (*T45) M1() string { return "m77" }

func (T45) Set(a int) { seen = append(seen, a+78) }

func (T45) M4(p *int) *int { *p += 79; return p }

type T46[E any] func(E)

func (T46[E]) M1() string { return "m80" }

func (T46[E]) M4(p *int) *int { *p += 81; return p }

type T47 struct {
	T5
	T29
	C int
}

func (T47) Set(a int) { seen = append(seen, a+82) }

func (T47) String() string { return "S83" }

func (*T47) priv() int { return 84 * 3 }

type T48 complex128

func (T48) M1() string { return "m85" }

type T49 struct {
	*T24
	*T18
	fmt.Stringer
}

func (*T49) M3(v ...int) (int, error) { return len(v) + 86, nil }

func (T49) M1() string { return "m87" }

type T50[E any] func(E)

func (T50[E]) Unwrap() error { return nil }

func (T50[E]) M1() string { return "m89" }

func (T50[E]) Set(a int) { seen = append(seen, a+90) }

type T51 struct {
	T2
	T44
}

type T52 []int

func (T52) M2(a int) int { return a + 91 }

func (*T52) M0() int { return 92 }

func (T52) Unwrap() error { return nil }

func (*T52) Error() string { return "E94" }

type T53 struct {
	*T10
	error
}

func (*T53) Unwrap() error { return nil }

func (*T53) M3(v ...int) (int, error) { return len(v) + 96, nil }

type T54 []int

func (*T54) Unwrap() error { return nil }

func (*T54) Set(a int) { seen = append(seen, a+98) }

func (T54) M4(p *int) *int { *p += 99; return p }

type T55 struct {
	p int
	Q []int
}

func (T55) M2(a int) int { return a + 100 }

func (T55) Len() int { return 101 * 2 }

type T56 struct {
	p int
	Q []int
}

func (T56) priv() int { return 102 * 3 }

type T57 struct {
	T9
	T30
}

type T58 [2]int

func (*T58) Unwrap() error { return nil }

func (T58) M0() int { return 104 }

func (T58) priv() int { return 105 * 3 }

type T59[E any] []E

func (T59[E]) priv() int { return 106 * 3 }

type T60 rune

func (T60) Set(a int) { seen = append(seen, a+107) }

func (T60) M2(a int) int { return a + 108 }

type T61 uint64

func (*T61) Unwrap() error { return nil }

func (*T61) M4(p *int) *int { *p += 110; return p }

type T62[E any] struct{ V E }

func (*T62[E]) String() string { return "S111" }

func (T62[E]) M2(a int) int { return a + 112 }

type T63[E any] func(E)

func (T63[E]) Len() int { return 113 * 2 }

func (T63[E]) M3(v ...int) (int, error) { return len(v) + 114, nil }

type T64 bool

func (T64) Len() int { return 115 * 2 }

func (T64) M0() int { return 116 }

type T65 byte

func (T65) Unwrap() error { return nil }

func (T65) M0() int { return 118 }

type T66 rune

func (*T66) M2(a int) int { return a + 119 }

type T67 struct {
	*T36
	T34
	error
}

type T68 struct {
	T45
	T1
}

func (T68) priv() int { return 120 * 3 }

func (T68) M1() string { return "m121" }

func (*T68) Set(a int) { seen = append(seen, a+122) }

func (T68) M0() int { return 123 }

type T69 struct {
	p int
	Q []int
}

type T70[E any] []E

func (T70[E]) Set(a int) { seen = append(seen, a+124) }

type T71 []byte

func (T71) Len() int { return 125 * 2 }

func (T71) Set(a int) { seen = append(seen, a+126) }

type T72[E any] struct {
	N int
	P *E
}

func (T72[E]) M0() int { return 127 }

func (T72[E]) Len() int { return 128 * 2 }

func (*T72[E]) Error() string { return "E129" }

type T73[E any] func(E)

func (*T73[E]) M1() string { return "m130" }

func (*T73[E]) Set(a int) { seen = append(seen, a+131) }

func (*T73[E]) M3(v ...int) (int, error) { return len(v) + 132, nil }

type T74 struct{}

func (*T74) Len() int { return 133 * 2 }

func (T74) String() string { return "S134" }

func (*T74) M4(p *int) *int { *p += 135; return p }

type T75 struct {
	T15
	T44
	error
}

type T76 chan int

func (T76) Error() string { return "E136" }

type T77 struct {
	p int
	Q []int
}

func (*T77) M1() string { return "m137" }

func (*T77) M0() int { return 138 }

type T78 int

func (T78) Len() int { return 139 * 2 }

type T79 int

func (T79) Set(a int) { seen = append(seen, a+140) }

func (T79) M3(v ...int) (int, error) { return len(v) + 141, nil }

type T80 chan int

func (*T80) Error() string { return "E142" }

func (*T80) M1() string { return "m143" }

type T81 bool

func (T81) Len() int { return 144 * 2 }

type T82 struct {
	p int
	Q []int
}

func (*T82) M2(a int) int { return a + 145 }

func (*T82) Set(a int) { seen = append(seen, a+146) }

func (T82) M1() string { return "m147" }

func (*T82) priv() int { return 148 * 3 }

type T83 float64

func (*T83) Unwrap() error { return nil }

func (T83) Error() string { return "E150" }

type T84 struct{}

type T85 [1]any

func (*T85) Set(a int) { seen = append(seen, a+151) }

type T86 string

func (T86) M2(a int) int { return a + 152 }

func (*T86) Unwrap() error { return nil }

type T87 struct {
	A int
	B string
}

type T88 uint64

func (T88) M4(p *int) *int { *p += 154; return p }

func (T88) M0() int { return 155 }

func (T88) priv() int { return 156 * 3 }

type T89 []byte

func (*T89) Set(a int) { seen = append(seen, a+157) }

func (*T89) M3(v ...int) (int, error) { return len(v) + 158, nil }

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
	case T55:
		fmt.Printf("%d sw0 c1 %T\n", k, x)
	case T7[*int]:
		fmt.Printf("%d sw0 c2 %T\n", k, x)
	case T77:
		fmt.Printf("%d sw0 c3 %T\n", k, x)
	case IES:
		fmt.Printf("%d sw0 c4 %T\n", k, x)
	case T27:
		fmt.Printf("%d sw0 c5 %T\n", k, x)
	case *T18, *T45:
		fmt.Printf("%d sw0 c7 %T\n", k, x)
	default:
		fmt.Printf("%d sw0 default %T\n", k, x)
	case *T49:
		fmt.Printf("%d sw0 c8 %T\n", k, x)
	case struct {
		A int
		B string
	}:
		fmt.Printf("%d sw0 c9 %T\n", k, x)
	case T89, *T13, T22:
		fmt.Printf("%d sw0 c12 %T\n", k, x)
	case *T3:
		fmt.Printf("%d sw0 c13 %T\n", k, x)
	case [1]any:
		fmt.Printf("%d sw0 c14 %T\n", k, x)
	case T76, T72[string]:
		fmt.Printf("%d sw0 c16 %T\n", k, x)
	case T69:
		fmt.Printf("%d sw0 c17 %T\n", k, x)
	case *T30:
		fmt.Printf("%d sw0 c18 %T\n", k, x)
	case *T82:
		fmt.Printf("%d sw0 c19 %T\n", k, x)
	case *T64:
		fmt.Printf("%d sw0 c20 %T\n", k, x)
	case T53:
		fmt.Printf("%d sw0 c21 %T\n", k, x)
	case T64:
		fmt.Printf("%d sw0 c22 %T\n", k, x)
	case *T21, T56, *T2:
		fmt.Printf("%d sw0 c25 %T\n", k, x)
	case T19:
		fmt.Printf("%d sw0 c26 %T\n", k, x)
	}
}

func sw1(k int, v any) {
	switch x := v.(type) {
	case *T34:
		fmt.Printf("%d sw1 c1 %T\n", k, x)
	case *T62[[]int]:
		fmt.Printf("%d sw1 c2 %T\n", k, x)
	case *T76, *T57:
		fmt.Printf("%d sw1 c4 %T\n", k, x)
	default:
		fmt.Printf("%d sw1 default %T\n", k, x)
	case *T60, T45:
		fmt.Printf("%d sw1 c6 %T\n", k, x)
	case T33:
		fmt.Printf("%d sw1 c7 %T\n", k, x)
	case T11, T31, byte:
		fmt.Printf("%d sw1 c10 %T\n", k, x)
	case T54:
		fmt.Printf("%d sw1 c11 %T\n", k, x)
	case *T82, error:
		fmt.Printf("%d sw1 c13 %T\n", k, x)
	case T39[T0]:
		fmt.Printf("%d sw1 c14 %T\n", k, x)
	case chan int, *T52:
		fmt.Printf("%d sw1 c16 %T\n", k, x)
	case T22, *T5, T59[any]:
		fmt.Printf("%d sw1 c19 %T\n", k, x)
	case *T27, *T18:
		fmt.Printf("%d sw1 c21 %T\n", k, x)
	case struct{}:
		fmt.Printf("%d sw1 c22 %T\n", k, x)
	case T53:
		fmt.Printf("%d sw1 c23 %T\n", k, x)
	case *T14[*int], *T31, *T55:
		fmt.Printf("%d sw1 c26 %T\n", k, x)
	}
}

func sw2(k int, v any) {
	switch x := v.(type) {
	case T17:
		fmt.Printf("%d sw2 c1 %T\n", k, x)
	case interface{ Unwrap() error }:
		fmt.Printf("%d sw2 c2 %T\n", k, x)
	case I3:
		fmt.Printf("%d sw2 c3 %T\n", k, x)
	case *T56:
		fmt.Printf("%d sw2 c4 %T\n", k, x)
	case *T35:
		fmt.Printf("%d sw2 c5 %T\n", k, x)
	case T40:
		fmt.Printf("%d sw2 c6 %T\n", k, x)
	case *T1, T21:
		fmt.Printf("%d sw2 c8 %T\n", k, x)
	default:
		fmt.Printf("%d sw2 default %T\n", k, x)
	case *T79, T83:
		fmt.Printf("%d sw2 c10 %T\n", k, x)
	case T64:
		fmt.Printf("%d sw2 c11 %T\n", k, x)
	case *T26:
		fmt.Printf("%d sw2 c12 %T\n", k, x)
	case *T88:
		fmt.Printf("%d sw2 c13 %T\n", k, x)
	case *T89:
		fmt.Printf("%d sw2 c14 %T\n", k, x)
	case *T53:
		fmt.Printf("%d sw2 c15 %T\n", k, x)
	case T27:
		fmt.Printf("%d sw2 c16 %T\n", k, x)
	case T89:
		fmt.Printf("%d sw2 c17 %T\n", k, x)
	case *T25, T43, T74:
		fmt.Printf("%d sw2 c20 %T\n", k, x)
	case T85, I0L:
		fmt.Printf("%d sw2 c22 %T\n", k, x)
	case T12, T65, *T24:
		fmt.Printf("%d sw2 c25 %T\n", k, x)
	case T55:
		fmt.Printf("%d sw2 c26 %T\n", k, x)
	}
}

func sw3(k int, v any) {
	switch x := v.(type) {
	case I1, *T52:
		fmt.Printf("%d sw3 c2 %T\n", k, x)
	case T59[any], T0:
		fmt.Printf("%d sw3 c4 %T\n", k, x)
	default:
		fmt.Printf("%d sw3 default %T\n", k, x)
	case T26:
		fmt.Printf("%d sw3 c5 %T\n", k, x)
	case bool:
		fmt.Printf("%d sw3 c6 %T\n", k, x)
	case rune, T23:
		fmt.Printf("%d sw3 c8 %T\n", k, x)
	case T50[int]:
		fmt.Printf("%d sw3 c9 %T\n", k, x)
	case *T16:
		fmt.Printf("%d sw3 c10 %T\n", k, x)
	case *T77:
		fmt.Printf("%d sw3 c11 %T\n", k, x)
	case *T12:
		fmt.Printf("%d sw3 c12 %T\n", k, x)
	case *T51, *T30:
		fmt.Printf("%d sw3 c14 %T\n", k, x)
	case *T15:
		fmt.Printf("%d sw3 c15 %T\n", k, x)
	case T81, *T44:
		fmt.Printf("%d sw3 c17 %T\n", k, x)
	case *T78, T30:
		fmt.Printf("%d sw3 c19 %T\n", k, x)
	case T34:
		fmt.Printf("%d sw3 c20 %T\n", k, x)
	case *T22:
		fmt.Printf("%d sw3 c21 %T\n", k, x)
	case T63[string]:
		fmt.Printf("%d sw3 c22 %T\n", k, x)
	case interface{ M1() string }, *T18:
		fmt.Printf("%d sw3 c24 %T\n", k, x)
	case *T53:
		fmt.Printf("%d sw3 c25 %T\n", k, x)
	case *T57:
		fmt.Printf("%d sw3 c26 %T\n", k, x)
	}
}

func sw4(k int, v any) {
	switch x := v.(type) {
	case interface {
		M0() int
		M2(int) int
	}:
		fmt.Printf("%d sw4 c1 %T\n", k, x)
	case T62[[]int], I2, *T47:
		fmt.Printf("%d sw4 c4 %T\n", k, x)
	case T14[*int]:
		fmt.Printf("%d sw4 c5 %T\n", k, x)
	case *T80:
		fmt.Printf("%d sw4 c6 %T\n", k, x)
	case T21:
		fmt.Printf("%d sw4 c7 %T\n", k, x)
	case T24:
		fmt.Printf("%d sw4 c8 %T\n", k, x)
	default:
		fmt.Printf("%d sw4 default %T\n", k, x)
	case T36:
		fmt.Printf("%d sw4 c9 %T\n", k, x)
	case T40, *T60:
		fmt.Printf("%d sw4 c11 %T\n", k, x)
	case I01:
		fmt.Printf("%d sw4 c12 %T\n", k, x)
	case *T76:
		fmt.Printf("%d sw4 c13 %T\n", k, x)
	case float64, *T15, interface{ Unwrap() error }:
		fmt.Printf("%d sw4 c16 %T\n", k, x)
	case string:
		fmt.Printf("%d sw4 c17 %T\n", k, x)
	case I0, *T79:
		fmt.Printf("%d sw4 c19 %T\n", k, x)
	case T88:
		fmt.Printf("%d sw4 c20 %T\n", k, x)
	case *T66:
		fmt.Printf("%d sw4 c21 %T\n", k, x)
	case T35:
		fmt.Printf("%d sw4 c22 %T\n", k, x)
	case *T10:
		fmt.Printf("%d sw4 c23 %T\n", k, x)
	case *T11, *T39[T0]:
		fmt.Printf("%d sw4 c25 %T\n", k, x)
	case T61:
		fmt.Printf("%d sw4 c26 %T\n", k, x)
	}
}

func sw5(k int, v any) {
	switch x := v.(type) {
	case struct {
		A int
		B string
	}, *T20, T54:
		fmt.Printf("%d sw5 c3 %T\n", k, x)
	case T41:
		fmt.Printf("%d sw5 c4 %T\n", k, x)
	default:
		fmt.Printf("%d sw5 default %T\n", k, x)
	case interface{ M1() string }, *T30, T19:
		fmt.Printf("%d sw5 c7 %T\n", k, x)
	case *T80:
		fmt.Printf("%d sw5 c8 %T\n", k, x)
	case *T70[any]:
		fmt.Printf("%d sw5 c9 %T\n", k, x)
	case *T67:
		fmt.Printf("%d sw5 c10 %T\n", k, x)
	case T71:
		fmt.Printf("%d sw5 c11 %T\n", k, x)
	case T3:
		fmt.Printf("%d sw5 c12 %T\n", k, x)
	case T11:
		fmt.Printf("%d sw5 c13 %T\n", k, x)
	case T82, *T6[string]:
		fmt.Printf("%d sw5 c15 %T\n", k, x)
	case *T87:
		fmt.Printf("%d sw5 c16 %T\n", k, x)
	case *T19, *T15:
		fmt.Printf("%d sw5 c18 %T\n", k, x)
	case T13, *T17:
		fmt.Printf("%d sw5 c20 %T\n", k, x)
	case T60, func(int) int, *T48:
		fmt.Printf("%d sw5 c23 %T\n", k, x)
	case T46[T0], int, *T40:
		fmt.Printf("%d sw5 c26 %T\n", k, x)
	}
}

func main() {
	var vs []any
	vs = append(vs, T0(9))
	vs = append(vs, ptrTo(T0(9)))
	vs = append(vs, T1(3))
	vs = append(vs, T1(4))
	vs = append(vs, ptrTo(T1(3)))
	vs = append(vs, T2("xy"))
	vs = append(vs, T2(nil))
	vs = append(vs, ptrTo(T2("xy")))
	vs = append(vs, T3{1, 2})
	vs = append(vs, T3{})
	vs = append(vs, ptrTo(T3{1, 2}))
	vs = append(vs, T4[int]{})
	vs = append(vs, ptrTo(T4[int]{}))
	vs = append(vs, (*T4[int])(nil))
	vs = append(vs, T5{1, "x"})
	vs = append(vs, T5{})
	vs = append(vs, ptrTo(T5{1, "x"}))
	vs = append(vs, T6[string]{})
	vs = append(vs, ptrTo(T6[string]{}))
	vs = append(vs, T7[*int]{})
	vs = append(vs, ptrTo(T7[*int]{}))
	vs = append(vs, T8(1.5))
	vs = append(vs, ptrTo(T8(1.5)))
	vs = append(vs, T9("a"))
	vs = append(vs, T9("b"))
	vs = append(vs, ptrTo(T9("a")))
	vs = append(vs, (*T9)(nil))
	vs = append(vs, T10("a"))
	vs = append(vs, T10("b"))
	vs = append(vs, ptrTo(T10("a")))
	vs = append(vs, T11{1, 2})
	vs = append(vs, T11(nil))
	vs = append(vs, T11{})
	vs = append(vs, ptrTo(T11{1, 2}))
	vs = append(vs, T12(nil))
	vs = append(vs, ptrTo(T12(nil)))
	vs = append(vs, T13(9))
	vs = append(vs, ptrTo(T13(9)))
	vs = append(vs, T14[*int]{})
	vs = append(vs, ptrTo(T14[*int]{}))
	vs = append(vs, (*T14[*int])(nil))
	vs = append(vs, T15{"k": 1})
	vs = append(vs, T15(nil))
	vs = append(vs, ptrTo(T15{"k": 1}))
	vs = append(vs, T16(nil))
	vs = append(vs, ptrTo(T16(nil)))
	vs = append(vs, T17{T12: ptrTo(T12(nil)), T15: T15{"k": 1}})
	vs = append(vs, ptrTo(T17{T12: ptrTo(T12(nil)), T15: T15{"k": 1}}))
	vs = append(vs, (*T17)(nil))
	vs = append(vs, T18(nil))
	vs = append(vs, ptrTo(T18(nil)))
	vs = append(vs, (*T18)(nil))
	vs = append(vs, T19{"k": 1})
	vs = append(vs, T19(nil))
	vs = append(vs, ptrTo(T19{"k": 1}))
	vs = append(vs, T20{T12: ptrTo(T12(nil))})
	vs = append(vs, ptrTo(T20{T12: ptrTo(T12(nil))}))
	vs = append(vs, (*T20)(nil))
	vs = append(vs, T21{T1: ptrTo(T1(3))})
	vs = append(vs, ptrTo(T21{T1: ptrTo(T1(3))}))
	vs = append(vs, T22(true))
	vs = append(vs, ptrTo(T22(true)))
	vs = append(vs, T23{1})
	vs = append(vs, T23{[]int{1}})
	vs = append(vs, T23{})
	vs = append(vs, ptrTo(T23{1}))
	vs = append(vs, T24(nil))
	vs = append(vs, ptrTo(T24(nil)))
	vs = append(vs, (*T24)(nil))
	vs = append(vs, T25{1, "x"})
	vs = append(vs, T25{})
	vs = append(vs, ptrTo(T25{1, "x"}))
	vs = append(vs, (*T25)(nil))
	vs = append(vs, T26{1, 2})
	vs = append(vs, T26(nil))
	vs = append(vs, T26{})
	vs = append(vs, ptrTo(T26{1, 2}))
	vs = append(vs, T27{T24: ptrTo(T24(nil)), T10: T10("a")})
	vs = append(vs, ptrTo(T27{T24: ptrTo(T24(nil)), T10: T10("a")}))
	vs = append(vs, T28[T0]{})
	vs = append(vs, ptrTo(T28[T0]{}))
	vs = append(vs, T29(true))
	vs = append(vs, ptrTo(T29(true)))
	vs = append(vs, T30{1, "x"})
	vs = append(vs, T30{})
	vs = append(vs, ptrTo(T30{1, "x"}))
	vs = append(vs, T31{T5: T5{1, "x"}, T11: T11{1, 2}})
	vs = append(vs, T31{})
	vs = append(vs, ptrTo(T31{T5: T5{1, "x"}, T11: T11{1, 2}}))
	vs = append(vs, T32{"k": 1})
	vs = append(vs, T32(nil))
	vs = append(vs, ptrTo(T32{"k": 1}))
	vs = append(vs, T33(3))
	vs = append(vs, T33(4))
	vs = append(vs, ptrTo(T33(3)))
	vs = append(vs, T34(66))
	vs = append(vs, ptrTo(T34(66)))
	vs = append(vs, T35(nil))
	vs = append(vs, ptrTo(T35(nil)))
	vs = append(vs, T36(3))
	vs = append(vs, T36(4))
	vs = append(vs, ptrTo(T36(3)))
	vs = append(vs, T37{T26: T26{1, 2}})
	vs = append(vs, T37{})
	vs = append(vs, ptrTo(T37{T26: T26{1, 2}}))
	vs = append(vs, (*T37)(nil))
	vs = append(vs, T38{"k": 1})
	vs = append(vs, T38(nil))
	vs = append(vs, ptrTo(T38{"k": 1}))
	vs = append(vs, T39[T0]{})
	vs = append(vs, ptrTo(T39[T0]{}))
	vs = append(vs, T40{T35: T35(nil)})
	vs = append(vs, T40{})
	vs = append(vs, ptrTo(T40{T35: T35(nil)}))
	vs = append(vs, (*T40)(nil))
	vs = append(vs, T41(1+2i))
	vs = append(vs, ptrTo(T41(1+2i)))
	vs = append(vs, T42{T8: ptrTo(T8(1.5)), T36: T36(3)})
	vs = append(vs, ptrTo(T42{T8: ptrTo(T8(1.5)), T36: T36(3)}))
	vs = append(vs, T43{T25: T25{1, "x"}, T12: ptrTo(T12(nil))})
	vs = append(vs, ptrTo(T43{T25: T25{1, "x"}, T12: ptrTo(T12(nil))}))
	vs = append(vs, T44(true))
	vs = append(vs, ptrTo(T44(true)))
	vs = append(vs, T45(66))
	vs = append(vs, ptrTo(T45(66)))
	vs = append(vs, T46[T0](nil))
	vs = append(vs, ptrTo(T46[T0](nil)))
	vs = append(vs, T47{T5: T5{1, "x"}, T29: T29(true)})
	vs = append(vs, T47{})
	vs = append(vs, ptrTo(T47{T5: T5{1, "x"}, T29: T29(true)}))
	vs = append(vs, T48(1+2i))
	vs = append(vs, ptrTo(T48(1+2i)))
	vs = append(vs, T49{T24: ptrTo(T24(nil)), T18: ptrTo(T18(nil))})
	vs = append(vs, ptrTo(T49{T24: ptrTo(T24(nil)), T18: ptrTo(T18(nil))}))
	vs = append(vs, (*T49)(nil))
	vs = append(vs, T50[int](nil))
	vs = append(vs, ptrTo(T50[int](nil)))
	vs = append(vs, T51{T2: T2("xy"), T44: T44(true)})
	vs = append(vs, T51{})
	vs = append(vs, ptrTo(T51{T2: T2("xy"), T44: T44(true)}))
	vs = append(vs, T52{1, 2})
	vs = append(vs, T52(nil))
	vs = append(vs, T52{})
	vs = append(vs, ptrTo(T52{1, 2}))
	vs = append(vs, T53{T10: ptrTo(T10("a"))})
	vs = append(vs, ptrTo(T53{T10: ptrTo(T10("a"))}))
	vs = append(vs, T54{1, 2})
	vs = append(vs, T54(nil))
	vs = append(vs, T54{})
	vs = append(vs, ptrTo(T54{1, 2}))
	vs = append(vs, (*T54)(nil))
	vs = append(vs, T55{1, nil})
	vs = append(vs, T55{2, []int{3}})
	vs = append(vs, ptrTo(T55{1, nil}))
	vs = append(vs, T56{1, nil})
	vs = append(vs, T56{2, []int{3}})
	vs = append(vs, ptrTo(T56{1, nil}))
	vs = append(vs, T57{T9: T9("a"), T30: T30{1, "x"}})
	vs = append(vs, T57{})
	vs = append(vs, ptrTo(T57{T9: T9("a"), T30: T30{1, "x"}}))
	vs = append(vs, T58{1, 2})
	vs = append(vs, T58{})
	vs = append(vs, ptrTo(T58{1, 2}))
	vs = append(vs, (*T58)(nil))
	vs = append(vs, T59[any]{})
	vs = append(vs, ptrTo(T59[any]{}))
	vs = append(vs, T60(66))
	vs = append(vs, ptrTo(T60(66)))
	vs = append(vs, (*T60)(nil))
	vs = append(vs, T61(9))
	vs = append(vs, ptrTo(T61(9)))
	vs = append(vs, T62[[]int]{})
	vs = append(vs, ptrTo(T62[[]int]{}))
	vs = append(vs, T63[string](nil))
	vs = append(vs, ptrTo(T63[string](nil)))
	vs = append(vs, (*T63[string])(nil))
	vs = append(vs, T64(true))
	vs = append(vs, ptrTo(T64(true)))
	vs = append(vs, T65(65))
	vs = append(vs, T65(7))
	vs = append(vs, ptrTo(T65(65)))
	vs = append(vs, T66(66))
	vs = append(vs, ptrTo(T66(66)))
	vs = append(vs, (*T66)(nil))
	vs = append(vs, T67{T36: ptrTo(T36(3)), T34: T34(66)})
	vs = append(vs, ptrTo(T67{T36: ptrTo(T36(3)), T34: T34(66)}))
	vs = append(vs, T68{T45: T45(66), T1: T1(3)})
	vs = append(vs, T68{})
	vs = append(vs, ptrTo(T68{T45: T45(66), T1: T1(3)}))
	vs = append(vs, (*T68)(nil))
	vs = append(vs, T69{1, nil})
	vs = append(vs, T69{2, []int{3}})
	vs = append(vs, ptrTo(T69{1, nil}))
	vs = append(vs, T70[any]{})
	vs = append(vs, ptrTo(T70[any]{}))
	vs = append(vs, T71("xy"))
	vs = append(vs, T71(nil))
	vs = append(vs, ptrTo(T71("xy")))
	vs = append(vs, T72[string]{})
	vs = append(vs, ptrTo(T72[string]{}))
	vs = append(vs, T73[string](nil))
	vs = append(vs, ptrTo(T73[string](nil)))
	vs = append(vs, T74{})
	vs = append(vs, ptrTo(T74{}))
	vs = append(vs, T75{T15: T15{"k": 1}, T44: T44(true)})
	vs = append(vs, ptrTo(T75{T15: T15{"k": 1}, T44: T44(true)}))
	vs = append(vs, T76(nil))
	vs = append(vs, ptrTo(T76(nil)))
	vs = append(vs, (*T76)(nil))
	vs = append(vs, T77{1, nil})
	vs = append(vs, T77{2, []int{3}})
	vs = append(vs, ptrTo(T77{1, nil}))
	vs = append(vs, T78(3))
	vs = append(vs, T78(4))
	vs = append(vs, ptrTo(T78(3)))
	vs = append(vs, T79(3))
	vs = append(vs, T79(4))
	vs = append(vs, ptrTo(T79(3)))
	vs = append(vs, (*T79)(nil))
	vs = append(vs, T80(nil))
	vs = append(vs, ptrTo(T80(nil)))
	vs = append(vs, (*T80)(nil))
	vs = append(vs, T81(true))
	vs = append(vs, ptrTo(T81(true)))
	vs = append(vs, T82{1, nil})
	vs = append(vs, T82{2, []int{3}})
	vs = append(vs, ptrTo(T82{1, nil}))
	vs = append(vs, (*T82)(nil))
	vs = append(vs, T83(1.5))
	vs = append(vs, ptrTo(T83(1.5)))
	vs = append(vs, (*T83)(nil))
	vs = append(vs, T84{})
	vs = append(vs, ptrTo(T84{}))
	vs = append(vs, (*T84)(nil))
	vs = append(vs, T85{1})
	vs = append(vs, T85{"q"})
	vs = append(vs, ptrTo(T85{1}))
	vs = append(vs, T86("a"))
	vs = append(vs, T86("b"))
	vs = append(vs, ptrTo(T86("a")))
	vs = append(vs, T87{1, "x"})
	vs = append(vs, T87{})
	vs = append(vs, ptrTo(T87{1, "x"}))
	vs = append(vs, T88(9))
	vs = append(vs, ptrTo(T88(9)))
	vs = append(vs, T89("xy"))
	vs = append(vs, T89(nil))
	vs = append(vs, ptrTo(T89("xy")))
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

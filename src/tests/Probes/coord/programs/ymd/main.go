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

func (*T0) M4(p *int) *int { *p += 1; return p }

func (*T0) Set(a int) { seen = append(seen, a+2) }

func (T0) M0() int { return 3 }

type T1 string

func (T1) String() string { return "S4" }

type T2 bool

func (T2) M1() string { return "m5" }

type T3 struct {
	*T1
	*T0
	error
}

func (T3) M3(v ...int) (int, error) { return len(v) + 6, nil }

func (*T3) M4(p *int) *int { *p += 7; return p }

type T4 uint64

func (T4) M2(a int) int { return a + 8 }

func (T4) Error() string { return "E9" }

func (T4) priv() int { return 10 * 3 }

func (T4) String() string { return "S11" }

type T5 [2]int

func (*T5) Error() string { return "E12" }

type T6[E any] [2]E

func (T6[E]) priv() int { return 13 * 3 }

func (*T6[E]) Set(a int) { seen = append(seen, a+14) }

type T7 []int

func (*T7) priv() int { return 15 * 3 }

func (T7) Set(a int) { seen = append(seen, a+16) }

func (T7) M2(a int) int { return a + 17 }

type T8 [1]any

type T9 struct {
	T8
	*T5
	error
}

type T10 func(int) int

func (*T10) Len() int { return 18 * 2 }

func (*T10) M2(a int) int { return a + 19 }

func (T10) M3(v ...int) (int, error) { return len(v) + 20, nil }

type T11 float64

func (*T11) Unwrap() error { return nil }

type T12 chan int

func (T12) M0() int { return 22 }

func (*T12) M3(v ...int) (int, error) { return len(v) + 23, nil }

type T13 func(int) int

func (*T13) Unwrap() error { return nil }

type T14 []int

type T15 rune

func (T15) priv() int { return 25 * 3 }

func (T15) M0() int { return 26 }

type T16 string

type T17 struct {
	A int
	B string
}

func (*T17) M1() string { return "m27" }

func (T17) Set(a int) { seen = append(seen, a+28) }

func (*T17) priv() int { return 29 * 3 }

type T18 struct {
	A int
	B string
}

func (*T18) M1() string { return "m30" }

func (*T18) Set(a int) { seen = append(seen, a+31) }

func (T18) priv() int { return 32 * 3 }

func (T18) Error() string { return "E33" }

type T19 [1]any

type T20 bool

func (T20) M4(p *int) *int { *p += 34; return p }

func (*T20) Error() string { return "E35" }

type T21[E any] []E

func (T21[E]) M2(a int) int { return a + 36 }

type T22 []int

func (T22) priv() int { return 37 * 3 }

func (T22) M2(a int) int { return a + 38 }

func (*T22) M3(v ...int) (int, error) { return len(v) + 39, nil }

type T23[E any] struct {
	N int
	P *E
}

func (*T23[E]) Error() string { return "E40" }

type T24[E any] struct {
	N int
	P *E
}

func (T24[E]) Error() string { return "E41" }

func (T24[E]) M0() int { return 42 }

func (*T24[E]) Set(a int) { seen = append(seen, a+43) }

func (*T24[E]) String() string { return "S44" }

type T25[E any] struct{ V E }

func (T25[E]) M4(p *int) *int { *p += 45; return p }

func (T25[E]) M1() string { return "m46" }

type T26 struct {
	*T19
	*T17
	I2
}

func (T26) M2(a int) int { return a + 47 }

func (*T26) Unwrap() error { return nil }

type T27[E any] struct{ V E }

func (T27[E]) M3(v ...int) (int, error) { return len(v) + 49, nil }

type T28 []int

func (T28) M2(a int) int { return a + 50 }

func (T28) M4(p *int) *int { *p += 51; return p }

func (*T28) M1() string { return "m52" }

func (T28) Set(a int) { seen = append(seen, a+53) }

type T29 struct {
	A int
	B string
}

func (T29) Set(a int) { seen = append(seen, a+54) }

func (T29) Len() int { return 55 * 2 }

type T30[E any] func(E)

func (*T30[E]) Len() int { return 56 * 2 }

func (T30[E]) String() string { return "S57" }

type T31 [1]any

func (T31) String() string { return "S58" }

type T32 [2]int

type T33 struct{}

func (*T33) Len() int { return 59 * 2 }

func (T33) String() string { return "S60" }

type T34 struct {
	*T31
	error
}

type T35 struct {
	T19
	T17
	C int
}

func (*T35) M3(v ...int) (int, error) { return len(v) + 61, nil }

func (*T35) priv() int { return 62 * 3 }

type T36 struct {
	T12
	error
}

func (T36) M3(v ...int) (int, error) { return len(v) + 63, nil }

func (T36) Unwrap() error { return nil }

func (*T36) Len() int { return 65 * 2 }

func (T36) String() string { return "S66" }

type T37 int

func (T37) Error() string { return "E67" }

func (T37) String() string { return "S68" }

type T38 struct {
	*T7
	fmt.Stringer
}

type T39 bool

func (T39) priv() int { return 69 * 3 }

type T40 [2]int

func (T40) M4(p *int) *int { *p += 70; return p }

func (*T40) Unwrap() error { return nil }

func (*T40) M1() string { return "m72" }

func (*T40) Set(a int) { seen = append(seen, a+73) }

type T41[E any] func(E)

func (*T41[E]) M4(p *int) *int { *p += 74; return p }

func (T41[E]) M3(v ...int) (int, error) { return len(v) + 75, nil }

type T42[E any] func(E)

func (T42[E]) String() string { return "S76" }

func (*T42[E]) Unwrap() error { return nil }

func (*T42[E]) M3(v ...int) (int, error) { return len(v) + 78, nil }

type T43[E any] struct {
	N int
	P *E
}

func (T43[E]) Unwrap() error { return nil }

type T44 struct{}

func (T44) Len() int { return 80 * 2 }

func (*T44) M0() int { return 81 }

type T45 chan int

func (*T45) Unwrap() error { return nil }

func (*T45) priv() int { return 83 * 3 }

func (T45) String() string { return "S84" }

func (*T45) M2(a int) int { return a + 85 }

type T46 map[string]int

type T47 struct {
	*T33
	fmt.Stringer
}

type T48 struct {
	T32
	T0
	I2
}

type T49 complex128

type T50 map[string]int

func (T50) M4(p *int) *int { *p += 86; return p }

func (T50) String() string { return "S87" }

type T51 struct {
	A int
	B string
}

type T52 struct {
	*T12
	T7
}

func (T52) Error() string { return "E88" }

func (T52) Set(a int) { seen = append(seen, a+89) }

type T53 chan int

func (T53) M0() int { return 90 }

type T54 func(int) int

func (T54) priv() int { return 91 * 3 }

type T55 struct {
	T19
	I2
}

func (T55) priv() int { return 92 * 3 }

func (*T55) M3(v ...int) (int, error) { return len(v) + 93, nil }

type T56 bool

func (T56) Error() string { return "E94" }

func (T56) Unwrap() error { return nil }

func (*T56) M3(v ...int) (int, error) { return len(v) + 96, nil }

type T57 struct {
	T53
	T54
}

type T58 struct {
	*T28
	I2
}

type T59 map[string]int

func (*T59) Error() string { return "E97" }

func (T59) priv() int { return 98 * 3 }

type T60 func(int) int

func (*T60) M2(a int) int { return a + 99 }

func (T60) M4(p *int) *int { *p += 100; return p }

func (*T60) Unwrap() error { return nil }

func (T60) Error() string { return "E102" }

type T61 [2]int

func (*T61) M1() string { return "m103" }

func (T61) M4(p *int) *int { *p += 104; return p }

func (T61) M3(v ...int) (int, error) { return len(v) + 105, nil }

func (T61) M0() int { return 106 }

type T62[E any] struct {
	N int
	P *E
}

func (*T62[E]) M4(p *int) *int { *p += 107; return p }

func (*T62[E]) M3(v ...int) (int, error) { return len(v) + 108, nil }

func (T62[E]) M1() string { return "m109" }

func (T62[E]) M2(a int) int { return a + 110 }

type T63 [1]any

type T64 struct {
	T16
	error
}

type T65 bool

func (T65) M3(v ...int) (int, error) { return len(v) + 111, nil }

func (*T65) Error() string { return "E112" }

func (*T65) Set(a int) { seen = append(seen, a+113) }

type T66 [1]any

func (T66) Unwrap() error { return nil }

type T67 struct {
	T1
	C int
}

type T68 [1]any

func (*T68) Unwrap() error { return nil }

func (*T68) M3(v ...int) (int, error) { return len(v) + 116, nil }

func (T68) M0() int { return 117 }

type T69 struct {
	T19
	fmt.Stringer
}

func (*T69) M0() int { return 118 }

type T70 [1]any

func (T70) M4(p *int) *int { *p += 119; return p }

type T71 struct {
	*T14
	C int
}

func (T71) Unwrap() error { return nil }

type T72 struct {
	T33
	T54
	C int
}

type T73 int

type T74 [1]any

func (T74) Set(a int) { seen = append(seen, a+121) }

func (T74) Error() string { return "E122" }

type T75 chan int

func (*T75) Set(a int) { seen = append(seen, a+123) }

func (T75) M3(v ...int) (int, error) { return len(v) + 124, nil }

type T76 struct {
	A int
	B string
}

func (*T76) Len() int { return 125 * 2 }

type T77 float64

func (*T77) M0() int { return 126 }

func (T77) String() string { return "S127" }

type T78 int

func (T78) priv() int { return 128 * 3 }

func (T78) Error() string { return "E129" }

func (*T78) M4(p *int) *int { *p += 130; return p }

type T79 [2]int

func (T79) M4(p *int) *int { *p += 131; return p }

type T80 func(int) int

func (*T80) String() string { return "S132" }

func (*T80) Unwrap() error { return nil }

func (T80) M3(v ...int) (int, error) { return len(v) + 134, nil }

type T81 []int

func (*T81) Set(a int) { seen = append(seen, a+135) }

func (T81) Len() int { return 136 * 2 }

type T82 uint64

func (T82) M0() int { return 137 }

func (*T82) Unwrap() error { return nil }

func (T82) Error() string { return "E139" }

type T83 byte

func (T83) M0() int { return 140 }

func (*T83) M2(a int) int { return a + 141 }

type T84 struct{}

func (*T84) M2(a int) int { return a + 142 }

func (T84) String() string { return "S143" }

func (*T84) Error() string { return "E144" }

func (T84) M0() int { return 145 }

type T85 struct {
	T15
}

type T86 []int

func (T86) priv() int { return 146 * 3 }

func (T86) M1() string { return "m147" }

func (*T86) M0() int { return 148 }

func (*T86) Unwrap() error { return nil }

type T87[E any] [2]E

func (*T87[E]) String() string { return "S150" }

func (T87[E]) M4(p *int) *int { *p += 151; return p }

type T88 struct {
	*T73
	C int
}

type T89 complex128

func (*T89) String() string { return "S152" }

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
	case T50, T5, *T36:
		fmt.Printf("%d sw0 c3 %T\n", k, x)
	default:
		fmt.Printf("%d sw0 default %T\n", k, x)
	case T49, T64:
		fmt.Printf("%d sw0 c5 %T\n", k, x)
	case T59:
		fmt.Printf("%d sw0 c6 %T\n", k, x)
	case *T25[string], T54:
		fmt.Printf("%d sw0 c8 %T\n", k, x)
	case *T1, *T45, *T19:
		fmt.Printf("%d sw0 c11 %T\n", k, x)
	case []byte, *T71, T40:
		fmt.Printf("%d sw0 c14 %T\n", k, x)
	case nil:
		fmt.Printf("%d sw0 c15 %T\n", k, x)
	case T12, bool, *T79:
		fmt.Printf("%d sw0 c18 %T\n", k, x)
	case T51, I0, [1]any:
		fmt.Printf("%d sw0 c21 %T\n", k, x)
	case *T44, T36, I01:
		fmt.Printf("%d sw0 c24 %T\n", k, x)
	case T39:
		fmt.Printf("%d sw0 c25 %T\n", k, x)
	case T2:
		fmt.Printf("%d sw0 c26 %T\n", k, x)
	}
}

func sw1(k int, v any) {
	switch x := v.(type) {
	case T50:
		fmt.Printf("%d sw1 c1 %T\n", k, x)
	case T73:
		fmt.Printf("%d sw1 c2 %T\n", k, x)
	case T47:
		fmt.Printf("%d sw1 c3 %T\n", k, x)
	default:
		fmt.Printf("%d sw1 default %T\n", k, x)
	case T82, T53:
		fmt.Printf("%d sw1 c5 %T\n", k, x)
	case T76:
		fmt.Printf("%d sw1 c6 %T\n", k, x)
	case T19:
		fmt.Printf("%d sw1 c7 %T\n", k, x)
	case *T86:
		fmt.Printf("%d sw1 c8 %T\n", k, x)
	case *T46, *T79, interface {
		M0() int
		M2(int) int
	}:
		fmt.Printf("%d sw1 c11 %T\n", k, x)
	case *T81:
		fmt.Printf("%d sw1 c12 %T\n", k, x)
	case *T78:
		fmt.Printf("%d sw1 c13 %T\n", k, x)
	case fmt.Stringer:
		fmt.Printf("%d sw1 c14 %T\n", k, x)
	case T78, *T57, T38:
		fmt.Printf("%d sw1 c17 %T\n", k, x)
	case T26:
		fmt.Printf("%d sw1 c18 %T\n", k, x)
	case T58:
		fmt.Printf("%d sw1 c19 %T\n", k, x)
	case *T76:
		fmt.Printf("%d sw1 c20 %T\n", k, x)
	case *T70:
		fmt.Printf("%d sw1 c21 %T\n", k, x)
	case I1, T69:
		fmt.Printf("%d sw1 c23 %T\n", k, x)
	case *T47, error:
		fmt.Printf("%d sw1 c25 %T\n", k, x)
	case *T30[string]:
		fmt.Printf("%d sw1 c26 %T\n", k, x)
	}
}

func sw2(k int, v any) {
	switch x := v.(type) {
	case T61:
		fmt.Printf("%d sw2 c1 %T\n", k, x)
	case T17:
		fmt.Printf("%d sw2 c2 %T\n", k, x)
	case T84:
		fmt.Printf("%d sw2 c3 %T\n", k, x)
	case T14:
		fmt.Printf("%d sw2 c4 %T\n", k, x)
	case *T76:
		fmt.Printf("%d sw2 c5 %T\n", k, x)
	default:
		fmt.Printf("%d sw2 default %T\n", k, x)
	case T31, *T29:
		fmt.Printf("%d sw2 c7 %T\n", k, x)
	case *T88, float64, *T19:
		fmt.Printf("%d sw2 c10 %T\n", k, x)
	case *T30[string]:
		fmt.Printf("%d sw2 c11 %T\n", k, x)
	case *T51, *T21[*int]:
		fmt.Printf("%d sw2 c13 %T\n", k, x)
	case T0:
		fmt.Printf("%d sw2 c14 %T\n", k, x)
	case *T1, IG[int], *T46:
		fmt.Printf("%d sw2 c17 %T\n", k, x)
	case T15, T73:
		fmt.Printf("%d sw2 c19 %T\n", k, x)
	case T85, int, T43[int]:
		fmt.Printf("%d sw2 c22 %T\n", k, x)
	case *T60:
		fmt.Printf("%d sw2 c23 %T\n", k, x)
	case I2, interface{ M1() string }:
		fmt.Printf("%d sw2 c25 %T\n", k, x)
	case T32:
		fmt.Printf("%d sw2 c26 %T\n", k, x)
	}
}

func sw3(k int, v any) {
	switch x := v.(type) {
	case *T29, T18, IES:
		fmt.Printf("%d sw3 c3 %T\n", k, x)
	case T36:
		fmt.Printf("%d sw3 c4 %T\n", k, x)
	case *T57, T89:
		fmt.Printf("%d sw3 c6 %T\n", k, x)
	default:
		fmt.Printf("%d sw3 default %T\n", k, x)
	case *T14, *T3:
		fmt.Printf("%d sw3 c8 %T\n", k, x)
	case *T75:
		fmt.Printf("%d sw3 c9 %T\n", k, x)
	case *T31:
		fmt.Printf("%d sw3 c10 %T\n", k, x)
	case *T38, func(int) int, T2:
		fmt.Printf("%d sw3 c13 %T\n", k, x)
	case T16, T85, *T9:
		fmt.Printf("%d sw3 c16 %T\n", k, x)
	case [1]any:
		fmt.Printf("%d sw3 c17 %T\n", k, x)
	case T0, *T82:
		fmt.Printf("%d sw3 c19 %T\n", k, x)
	case IP:
		fmt.Printf("%d sw3 c20 %T\n", k, x)
	case T7:
		fmt.Printf("%d sw3 c21 %T\n", k, x)
	case *T80:
		fmt.Printf("%d sw3 c22 %T\n", k, x)
	case IL, T83, *T32:
		fmt.Printf("%d sw3 c25 %T\n", k, x)
	case *T88:
		fmt.Printf("%d sw3 c26 %T\n", k, x)
	}
}

func sw4(k int, v any) {
	switch x := v.(type) {
	case T35:
		fmt.Printf("%d sw4 c1 %T\n", k, x)
	case bool:
		fmt.Printf("%d sw4 c2 %T\n", k, x)
	case T61:
		fmt.Printf("%d sw4 c3 %T\n", k, x)
	case interface{ Unwrap() error }:
		fmt.Printf("%d sw4 c4 %T\n", k, x)
	default:
		fmt.Printf("%d sw4 default %T\n", k, x)
	case T70:
		fmt.Printf("%d sw4 c5 %T\n", k, x)
	case T73:
		fmt.Printf("%d sw4 c6 %T\n", k, x)
	case *T64, T57, *T51:
		fmt.Printf("%d sw4 c9 %T\n", k, x)
	case struct {
		A int
		B string
	}, T25[string], *T63:
		fmt.Printf("%d sw4 c12 %T\n", k, x)
	case T34, *int:
		fmt.Printf("%d sw4 c14 %T\n", k, x)
	case T12, T16, T10:
		fmt.Printf("%d sw4 c17 %T\n", k, x)
	case T38:
		fmt.Printf("%d sw4 c18 %T\n", k, x)
	case T6[*int], *T37:
		fmt.Printf("%d sw4 c20 %T\n", k, x)
	case T29, *T11:
		fmt.Printf("%d sw4 c22 %T\n", k, x)
	case T76, T14:
		fmt.Printf("%d sw4 c24 %T\n", k, x)
	case I0:
		fmt.Printf("%d sw4 c25 %T\n", k, x)
	case T23[any]:
		fmt.Printf("%d sw4 c26 %T\n", k, x)
	}
}

func sw5(k int, v any) {
	switch x := v.(type) {
	case T32:
		fmt.Printf("%d sw5 c1 %T\n", k, x)
	case map[string]int:
		fmt.Printf("%d sw5 c2 %T\n", k, x)
	case T9:
		fmt.Printf("%d sw5 c3 %T\n", k, x)
	case error, *T16:
		fmt.Printf("%d sw5 c5 %T\n", k, x)
	default:
		fmt.Printf("%d sw5 default %T\n", k, x)
	case T87[[]int], func(int) int, T7:
		fmt.Printf("%d sw5 c8 %T\n", k, x)
	case T15:
		fmt.Printf("%d sw5 c9 %T\n", k, x)
	case *T69:
		fmt.Printf("%d sw5 c10 %T\n", k, x)
	case T51:
		fmt.Printf("%d sw5 c11 %T\n", k, x)
	case T59:
		fmt.Printf("%d sw5 c12 %T\n", k, x)
	case T75:
		fmt.Printf("%d sw5 c13 %T\n", k, x)
	case *T51, T65:
		fmt.Printf("%d sw5 c15 %T\n", k, x)
	case T39:
		fmt.Printf("%d sw5 c16 %T\n", k, x)
	case *T5:
		fmt.Printf("%d sw5 c17 %T\n", k, x)
	case *T12:
		fmt.Printf("%d sw5 c18 %T\n", k, x)
	case T20, T73:
		fmt.Printf("%d sw5 c20 %T\n", k, x)
	case T47, *T8, *T39:
		fmt.Printf("%d sw5 c23 %T\n", k, x)
	case *T19:
		fmt.Printf("%d sw5 c24 %T\n", k, x)
	case *T0, *T63:
		fmt.Printf("%d sw5 c26 %T\n", k, x)
	}
}

func main() {
	var vs []any
	vs = append(vs, T0(true))
	vs = append(vs, ptrTo(T0(true)))
	vs = append(vs, (*T0)(nil))
	vs = append(vs, T1("a"))
	vs = append(vs, T1("b"))
	vs = append(vs, ptrTo(T1("a")))
	vs = append(vs, (*T1)(nil))
	vs = append(vs, T2(true))
	vs = append(vs, ptrTo(T2(true)))
	vs = append(vs, (*T2)(nil))
	vs = append(vs, T3{T1: ptrTo(T1("a")), T0: ptrTo(T0(true))})
	vs = append(vs, ptrTo(T3{T1: ptrTo(T1("a")), T0: ptrTo(T0(true))}))
	vs = append(vs, T4(9))
	vs = append(vs, ptrTo(T4(9)))
	vs = append(vs, T5{1, 2})
	vs = append(vs, T5{})
	vs = append(vs, ptrTo(T5{1, 2}))
	vs = append(vs, T6[*int]{})
	vs = append(vs, ptrTo(T6[*int]{}))
	vs = append(vs, (*T6[*int])(nil))
	vs = append(vs, T7{1, 2})
	vs = append(vs, T7(nil))
	vs = append(vs, T7{})
	vs = append(vs, ptrTo(T7{1, 2}))
	vs = append(vs, T8{1})
	vs = append(vs, T8{"q"})
	vs = append(vs, ptrTo(T8{1}))
	vs = append(vs, T9{T8: T8{1}, T5: ptrTo(T5{1, 2})})
	vs = append(vs, ptrTo(T9{T8: T8{1}, T5: ptrTo(T5{1, 2})}))
	vs = append(vs, (*T9)(nil))
	vs = append(vs, T10(nil))
	vs = append(vs, ptrTo(T10(nil)))
	vs = append(vs, T11(1.5))
	vs = append(vs, ptrTo(T11(1.5)))
	vs = append(vs, T12(nil))
	vs = append(vs, ptrTo(T12(nil)))
	vs = append(vs, T13(nil))
	vs = append(vs, ptrTo(T13(nil)))
	vs = append(vs, T14{1, 2})
	vs = append(vs, T14(nil))
	vs = append(vs, T14{})
	vs = append(vs, ptrTo(T14{1, 2}))
	vs = append(vs, (*T14)(nil))
	vs = append(vs, T15(66))
	vs = append(vs, ptrTo(T15(66)))
	vs = append(vs, T16("a"))
	vs = append(vs, T16("b"))
	vs = append(vs, ptrTo(T16("a")))
	vs = append(vs, T17{1, "x"})
	vs = append(vs, T17{})
	vs = append(vs, ptrTo(T17{1, "x"}))
	vs = append(vs, T18{1, "x"})
	vs = append(vs, T18{})
	vs = append(vs, ptrTo(T18{1, "x"}))
	vs = append(vs, T19{1})
	vs = append(vs, T19{"q"})
	vs = append(vs, ptrTo(T19{1}))
	vs = append(vs, T20(true))
	vs = append(vs, ptrTo(T20(true)))
	vs = append(vs, (*T20)(nil))
	vs = append(vs, T21[*int]{})
	vs = append(vs, ptrTo(T21[*int]{}))
	vs = append(vs, T22{1, 2})
	vs = append(vs, T22(nil))
	vs = append(vs, T22{})
	vs = append(vs, ptrTo(T22{1, 2}))
	vs = append(vs, T23[any]{})
	vs = append(vs, ptrTo(T23[any]{}))
	vs = append(vs, (*T23[any])(nil))
	vs = append(vs, T24[string]{})
	vs = append(vs, ptrTo(T24[string]{}))
	vs = append(vs, (*T24[string])(nil))
	vs = append(vs, T25[string]{})
	vs = append(vs, ptrTo(T25[string]{}))
	vs = append(vs, (*T25[string])(nil))
	vs = append(vs, T26{T19: ptrTo(T19{1}), T17: ptrTo(T17{1, "x"})})
	vs = append(vs, ptrTo(T26{T19: ptrTo(T19{1}), T17: ptrTo(T17{1, "x"})}))
	vs = append(vs, (*T26)(nil))
	vs = append(vs, T27[int]{})
	vs = append(vs, ptrTo(T27[int]{}))
	vs = append(vs, T28{1, 2})
	vs = append(vs, T28(nil))
	vs = append(vs, T28{})
	vs = append(vs, ptrTo(T28{1, 2}))
	vs = append(vs, T29{1, "x"})
	vs = append(vs, T29{})
	vs = append(vs, ptrTo(T29{1, "x"}))
	vs = append(vs, T30[string](nil))
	vs = append(vs, ptrTo(T30[string](nil)))
	vs = append(vs, T31{1})
	vs = append(vs, T31{"q"})
	vs = append(vs, ptrTo(T31{1}))
	vs = append(vs, (*T31)(nil))
	vs = append(vs, T32{1, 2})
	vs = append(vs, T32{})
	vs = append(vs, ptrTo(T32{1, 2}))
	vs = append(vs, T33{})
	vs = append(vs, ptrTo(T33{}))
	vs = append(vs, T34{T31: ptrTo(T31{1})})
	vs = append(vs, ptrTo(T34{T31: ptrTo(T31{1})}))
	vs = append(vs, T35{T19: T19{1}, T17: T17{1, "x"}})
	vs = append(vs, T35{})
	vs = append(vs, ptrTo(T35{T19: T19{1}, T17: T17{1, "x"}}))
	vs = append(vs, (*T35)(nil))
	vs = append(vs, T36{T12: T12(nil)})
	vs = append(vs, ptrTo(T36{T12: T12(nil)}))
	vs = append(vs, T37(3))
	vs = append(vs, T37(4))
	vs = append(vs, ptrTo(T37(3)))
	vs = append(vs, T38{T7: ptrTo(T7{1, 2})})
	vs = append(vs, ptrTo(T38{T7: ptrTo(T7{1, 2})}))
	vs = append(vs, T39(true))
	vs = append(vs, ptrTo(T39(true)))
	vs = append(vs, T40{1, 2})
	vs = append(vs, T40{})
	vs = append(vs, ptrTo(T40{1, 2}))
	vs = append(vs, T41[int](nil))
	vs = append(vs, ptrTo(T41[int](nil)))
	vs = append(vs, (*T41[int])(nil))
	vs = append(vs, T42[any](nil))
	vs = append(vs, ptrTo(T42[any](nil)))
	vs = append(vs, (*T42[any])(nil))
	vs = append(vs, T43[int]{})
	vs = append(vs, ptrTo(T43[int]{}))
	vs = append(vs, T44{})
	vs = append(vs, ptrTo(T44{}))
	vs = append(vs, (*T44)(nil))
	vs = append(vs, T45(nil))
	vs = append(vs, ptrTo(T45(nil)))
	vs = append(vs, T46{"k": 1})
	vs = append(vs, T46(nil))
	vs = append(vs, ptrTo(T46{"k": 1}))
	vs = append(vs, T47{T33: ptrTo(T33{})})
	vs = append(vs, ptrTo(T47{T33: ptrTo(T33{})}))
	vs = append(vs, T48{T32: T32{1, 2}, T0: T0(true)})
	vs = append(vs, ptrTo(T48{T32: T32{1, 2}, T0: T0(true)}))
	vs = append(vs, (*T48)(nil))
	vs = append(vs, T49(1+2i))
	vs = append(vs, ptrTo(T49(1+2i)))
	vs = append(vs, T50{"k": 1})
	vs = append(vs, T50(nil))
	vs = append(vs, ptrTo(T50{"k": 1}))
	vs = append(vs, T51{1, "x"})
	vs = append(vs, T51{})
	vs = append(vs, ptrTo(T51{1, "x"}))
	vs = append(vs, (*T51)(nil))
	vs = append(vs, T52{T12: ptrTo(T12(nil)), T7: T7{1, 2}})
	vs = append(vs, ptrTo(T52{T12: ptrTo(T12(nil)), T7: T7{1, 2}}))
	vs = append(vs, T53(nil))
	vs = append(vs, ptrTo(T53(nil)))
	vs = append(vs, T54(nil))
	vs = append(vs, ptrTo(T54(nil)))
	vs = append(vs, T55{T19: T19{1}})
	vs = append(vs, ptrTo(T55{T19: T19{1}}))
	vs = append(vs, (*T55)(nil))
	vs = append(vs, T56(true))
	vs = append(vs, ptrTo(T56(true)))
	vs = append(vs, (*T56)(nil))
	vs = append(vs, T57{T53: T53(nil), T54: T54(nil)})
	vs = append(vs, T57{})
	vs = append(vs, ptrTo(T57{T53: T53(nil), T54: T54(nil)}))
	vs = append(vs, T58{T28: ptrTo(T28{1, 2})})
	vs = append(vs, ptrTo(T58{T28: ptrTo(T28{1, 2})}))
	vs = append(vs, (*T58)(nil))
	vs = append(vs, T59{"k": 1})
	vs = append(vs, T59(nil))
	vs = append(vs, ptrTo(T59{"k": 1}))
	vs = append(vs, (*T59)(nil))
	vs = append(vs, T60(nil))
	vs = append(vs, ptrTo(T60(nil)))
	vs = append(vs, T61{1, 2})
	vs = append(vs, T61{})
	vs = append(vs, ptrTo(T61{1, 2}))
	vs = append(vs, T62[*int]{})
	vs = append(vs, ptrTo(T62[*int]{}))
	vs = append(vs, T63{1})
	vs = append(vs, T63{"q"})
	vs = append(vs, ptrTo(T63{1}))
	vs = append(vs, T64{T16: T16("a")})
	vs = append(vs, ptrTo(T64{T16: T16("a")}))
	vs = append(vs, T65(true))
	vs = append(vs, ptrTo(T65(true)))
	vs = append(vs, T66{1})
	vs = append(vs, T66{"q"})
	vs = append(vs, ptrTo(T66{1}))
	vs = append(vs, (*T66)(nil))
	vs = append(vs, T67{T1: T1("a")})
	vs = append(vs, T67{})
	vs = append(vs, ptrTo(T67{T1: T1("a")}))
	vs = append(vs, (*T67)(nil))
	vs = append(vs, T68{1})
	vs = append(vs, T68{"q"})
	vs = append(vs, ptrTo(T68{1}))
	vs = append(vs, T69{T19: T19{1}})
	vs = append(vs, ptrTo(T69{T19: T19{1}}))
	vs = append(vs, T70{1})
	vs = append(vs, T70{"q"})
	vs = append(vs, ptrTo(T70{1}))
	vs = append(vs, T71{T14: ptrTo(T14{1, 2})})
	vs = append(vs, ptrTo(T71{T14: ptrTo(T14{1, 2})}))
	vs = append(vs, T72{T33: T33{}, T54: T54(nil)})
	vs = append(vs, T72{})
	vs = append(vs, ptrTo(T72{T33: T33{}, T54: T54(nil)}))
	vs = append(vs, (*T72)(nil))
	vs = append(vs, T73(3))
	vs = append(vs, T73(4))
	vs = append(vs, ptrTo(T73(3)))
	vs = append(vs, (*T73)(nil))
	vs = append(vs, T74{1})
	vs = append(vs, T74{"q"})
	vs = append(vs, ptrTo(T74{1}))
	vs = append(vs, T75(nil))
	vs = append(vs, ptrTo(T75(nil)))
	vs = append(vs, (*T75)(nil))
	vs = append(vs, T76{1, "x"})
	vs = append(vs, T76{})
	vs = append(vs, ptrTo(T76{1, "x"}))
	vs = append(vs, T77(1.5))
	vs = append(vs, ptrTo(T77(1.5)))
	vs = append(vs, (*T77)(nil))
	vs = append(vs, T78(3))
	vs = append(vs, T78(4))
	vs = append(vs, ptrTo(T78(3)))
	vs = append(vs, (*T78)(nil))
	vs = append(vs, T79{1, 2})
	vs = append(vs, T79{})
	vs = append(vs, ptrTo(T79{1, 2}))
	vs = append(vs, T80(nil))
	vs = append(vs, ptrTo(T80(nil)))
	vs = append(vs, T81{1, 2})
	vs = append(vs, T81(nil))
	vs = append(vs, T81{})
	vs = append(vs, ptrTo(T81{1, 2}))
	vs = append(vs, (*T81)(nil))
	vs = append(vs, T82(9))
	vs = append(vs, ptrTo(T82(9)))
	vs = append(vs, T83(65))
	vs = append(vs, T83(7))
	vs = append(vs, ptrTo(T83(65)))
	vs = append(vs, T84{})
	vs = append(vs, ptrTo(T84{}))
	vs = append(vs, T85{T15: T15(66)})
	vs = append(vs, T85{})
	vs = append(vs, ptrTo(T85{T15: T15(66)}))
	vs = append(vs, T86{1, 2})
	vs = append(vs, T86(nil))
	vs = append(vs, T86{})
	vs = append(vs, ptrTo(T86{1, 2}))
	vs = append(vs, T87[[]int]{})
	vs = append(vs, ptrTo(T87[[]int]{}))
	vs = append(vs, T88{T73: ptrTo(T73(3))})
	vs = append(vs, ptrTo(T88{T73: ptrTo(T73(3))}))
	vs = append(vs, (*T88)(nil))
	vs = append(vs, T89(1+2i))
	vs = append(vs, ptrTo(T89(1+2i)))
	vs = append(vs, (*T89)(nil))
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

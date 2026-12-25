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

type T0 chan int

func (T0) Unwrap() error { return nil }

func (*T0) String() string { return "S2" }

func (*T0) priv() int { return 3 * 3 }

func (T0) M0() int { return 4 }

type T1 [1]any

func (T1) priv() int { return 5 * 3 }

func (*T1) Unwrap() error { return nil }

type T2 int

func (T2) Set(a int) { seen = append(seen, a+7) }

func (T2) M0() int { return 8 }

type T3 bool

func (*T3) M3(v ...int) (int, error) { return len(v) + 9, nil }

func (T3) M1() string { return "m10" }

func (T3) Unwrap() error { return nil }

func (T3) String() string { return "S12" }

type T4 struct {
	A int
	B string
}

func (T4) M0() int { return 13 }

type T5[E any] struct {
	N int
	P *E
}

func (T5[E]) Error() string { return "E14" }

type T6 struct {
	T1
	C int
}

type T7 struct {
	T4
	*T1
	error
}

func (T7) Unwrap() error { return nil }

func (T7) M1() string { return "m16" }

func (T7) M2(a int) int { return a + 17 }

type T8 struct {
	*T0
	T3
}

type T9 struct {
	*T2
	T0
	I2
}

func (T9) Set(a int) { seen = append(seen, a+18) }

func (*T9) M0() int { return 19 }

func (*T9) Error() string { return "E20" }

func (T9) Unwrap() error { return nil }

type T10 struct {
	T4
	I2
}

type T11 complex128

func (T11) M3(v ...int) (int, error) { return len(v) + 22, nil }

func (T11) priv() int { return 23 * 3 }

type T12 struct {
	*T0
}

type T13 complex128

func (T13) M0() int { return 24 }

type T14[E any] map[string]E

type T15 struct {
	*T3
}

type T16 struct {
	T4
	T1
	error
}

type T17 struct {
	T11
	*T3
}

type T18 struct{ I any }

func (T18) M1() string { return "m25" }

func (T18) priv() int { return 26 * 3 }

type T19 [2]int

func (T19) M1() string { return "m27" }

func (*T19) M4(p *int) *int { *p += 28; return p }

func (T19) Error() string { return "E29" }

func (*T19) Set(a int) { seen = append(seen, a+30) }

type T20 struct {
	*T13
	error
}

type T21 []int

type T22 []byte

type T23 struct {
	T3
	*T21
	C int
}

type T24 struct{}

func (T24) M4(p *int) *int { *p += 31; return p }

type T25[E any] struct {
	N int
	P *E
}

func (T25[E]) Unwrap() error { return nil }

func (T25[E]) priv() int { return 33 * 3 }

func (*T25[E]) M1() string { return "m34" }

type T26 struct {
	T13
	T4
	C int
}

type T27 rune

func (*T27) M2(a int) int { return a + 35 }

func (T27) M0() int { return 36 }

type T28 string

type T29 chan int

type T30 struct {
	*T2
}

type T31 struct {
	T0
	T13
	C int
}

type T32 struct{ I any }

type T33 struct {
	T0
}

type T34[E any] [2]E

func (T34[E]) M2(a int) int { return a + 37 }

func (T34[E]) M1() string { return "m38" }

func (T34[E]) Set(a int) { seen = append(seen, a+39) }

type T35 struct {
	T28
	*T21
	C int
}

func (*T35) String() string { return "S40" }

func (*T35) Error() string { return "E41" }

type T36[E any] map[string]E

func (*T36[E]) M2(a int) int { return a + 42 }

func (*T36[E]) Error() string { return "E43" }

type T37[E any] struct {
	N int
	P *E
}

func (*T37[E]) priv() int { return 44 * 3 }

type T38 struct {
	T3
	C int
}

type T39 struct {
	T32
	T4
}

func (*T39) M1() string { return "m45" }

type T40 bool

func (*T40) String() string { return "S46" }

type T41 rune

func (T41) Set(a int) { seen = append(seen, a+47) }

func (T41) priv() int { return 48 * 3 }

func (T41) M0() int { return 49 }

type T42 struct {
	T2
	*T0
	C int
}

func (T42) Set(a int) { seen = append(seen, a+50) }

func (T42) Unwrap() error { return nil }

type T43[E any] func(E)

func (T43[E]) M2(a int) int { return a + 52 }

type T44 complex128

func (*T44) M0() int { return 53 }

func (T44) M2(a int) int { return a + 54 }

func (*T44) M1() string { return "m55" }

type T45 [1]any

func (*T45) Len() int { return 56 * 2 }

func (T45) M3(v ...int) (int, error) { return len(v) + 57, nil }

func (T45) M4(p *int) *int { *p += 58; return p }

func (*T45) Set(a int) { seen = append(seen, a+59) }

type T46 func(int) int

func (*T46) Error() string { return "E60" }

type T47 string

func (T47) M1() string { return "m61" }

func (T47) String() string { return "S62" }

type T48 rune

func (*T48) M1() string { return "m63" }

type T49 complex128

func (T49) Error() string { return "E64" }

func (T49) M4(p *int) *int { *p += 65; return p }

func (T49) priv() int { return 66 * 3 }

func (T49) Unwrap() error { return nil }

type T50[E any] func(E)

func (*T50[E]) Error() string { return "E68" }

func (T50[E]) M4(p *int) *int { *p += 69; return p }

func (T50[E]) M0() int { return 70 }

type T51 bool

func (T51) Unwrap() error { return nil }

func (T51) M1() string { return "m72" }

func (T51) Error() string { return "E73" }

type T52 struct {
	*T27
	T2
	I2
}

type T53[E any] [2]E

type T54 complex128

func (T54) Error() string { return "E74" }

func (T54) M1() string { return "m75" }

type T55 struct {
	p int
	Q []int
}

func (T55) Len() int { return 76 * 2 }

func (*T55) M3(v ...int) (int, error) { return len(v) + 77, nil }

func (*T55) M1() string { return "m78" }

type T56[E any] map[string]E

func (T56[E]) M1() string { return "m79" }

type T57 struct {
	T22
	fmt.Stringer
}

func (*T57) M2(a int) int { return a + 80 }

type T58 struct {
	*T51
	*T29
	I2
}

func (T58) priv() int { return 81 * 3 }

func (T58) M4(p *int) *int { *p += 82; return p }

func (T58) Unwrap() error { return nil }

func (T58) M2(a int) int { return a + 84 }

type T59 struct{ I any }

func (T59) M4(p *int) *int { *p += 85; return p }

func (*T59) M1() string { return "m86" }

func (*T59) priv() int { return 87 * 3 }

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
	case *T24:
		fmt.Printf("%d sw0 c1 %T\n", k, x)
	case T51, T14[int], I0:
		fmt.Printf("%d sw0 c4 %T\n", k, x)
	default:
		fmt.Printf("%d sw0 default %T\n", k, x)
	case T6:
		fmt.Printf("%d sw0 c5 %T\n", k, x)
	case *T15:
		fmt.Printf("%d sw0 c6 %T\n", k, x)
	case T12:
		fmt.Printf("%d sw0 c7 %T\n", k, x)
	case T44, IL, *T33:
		fmt.Printf("%d sw0 c10 %T\n", k, x)
	case *T53[any], chan int:
		fmt.Printf("%d sw0 c12 %T\n", k, x)
	case *T43[[]int], IP:
		fmt.Printf("%d sw0 c14 %T\n", k, x)
	case byte, I0L, T57:
		fmt.Printf("%d sw0 c17 %T\n", k, x)
	case *T22, *T0:
		fmt.Printf("%d sw0 c19 %T\n", k, x)
	case nil, T22, struct{}:
		fmt.Printf("%d sw0 c22 %T\n", k, x)
	case [2]int:
		fmt.Printf("%d sw0 c23 %T\n", k, x)
	case *T41:
		fmt.Printf("%d sw0 c24 %T\n", k, x)
	case T55, *T26:
		fmt.Printf("%d sw0 c26 %T\n", k, x)
	}
}

func sw1(k int, v any) {
	switch x := v.(type) {
	default:
		fmt.Printf("%d sw1 default %T\n", k, x)
	case *T53[any], *T37[any]:
		fmt.Printf("%d sw1 c2 %T\n", k, x)
	case struct{}, T18:
		fmt.Printf("%d sw1 c4 %T\n", k, x)
	case T27, T29:
		fmt.Printf("%d sw1 c6 %T\n", k, x)
	case *T10, int:
		fmt.Printf("%d sw1 c8 %T\n", k, x)
	case *T56[[]int]:
		fmt.Printf("%d sw1 c9 %T\n", k, x)
	case *T45, T35, T47:
		fmt.Printf("%d sw1 c12 %T\n", k, x)
	case T22:
		fmt.Printf("%d sw1 c13 %T\n", k, x)
	case *T55, T17, IL:
		fmt.Printf("%d sw1 c16 %T\n", k, x)
	case T55:
		fmt.Printf("%d sw1 c17 %T\n", k, x)
	case I01:
		fmt.Printf("%d sw1 c18 %T\n", k, x)
	case interface{ M1() string }, *T20:
		fmt.Printf("%d sw1 c20 %T\n", k, x)
	case bool:
		fmt.Printf("%d sw1 c21 %T\n", k, x)
	case T34[string], *T9:
		fmt.Printf("%d sw1 c23 %T\n", k, x)
	case *T13:
		fmt.Printf("%d sw1 c24 %T\n", k, x)
	case error:
		fmt.Printf("%d sw1 c25 %T\n", k, x)
	case T31:
		fmt.Printf("%d sw1 c26 %T\n", k, x)
	}
}

func sw2(k int, v any) {
	switch x := v.(type) {
	case float64, *T41, *T23:
		fmt.Printf("%d sw2 c3 %T\n", k, x)
	case T41, *T51:
		fmt.Printf("%d sw2 c5 %T\n", k, x)
	default:
		fmt.Printf("%d sw2 default %T\n", k, x)
	case *T6, *T50[string], T8:
		fmt.Printf("%d sw2 c8 %T\n", k, x)
	case T30, T52:
		fmt.Printf("%d sw2 c10 %T\n", k, x)
	case byte:
		fmt.Printf("%d sw2 c11 %T\n", k, x)
	case T14[int], *T24, *T3:
		fmt.Printf("%d sw2 c14 %T\n", k, x)
	case *T44:
		fmt.Printf("%d sw2 c15 %T\n", k, x)
	case *T55:
		fmt.Printf("%d sw2 c16 %T\n", k, x)
	case *T17:
		fmt.Printf("%d sw2 c17 %T\n", k, x)
	case *T35:
		fmt.Printf("%d sw2 c18 %T\n", k, x)
	case T39:
		fmt.Printf("%d sw2 c19 %T\n", k, x)
	case *int:
		fmt.Printf("%d sw2 c20 %T\n", k, x)
	case T59:
		fmt.Printf("%d sw2 c21 %T\n", k, x)
	case T17, T42, T15:
		fmt.Printf("%d sw2 c24 %T\n", k, x)
	case *T48:
		fmt.Printf("%d sw2 c25 %T\n", k, x)
	case *T34[string]:
		fmt.Printf("%d sw2 c26 %T\n", k, x)
	}
}

func sw3(k int, v any) {
	switch x := v.(type) {
	case T48, int:
		fmt.Printf("%d sw3 c2 %T\n", k, x)
	default:
		fmt.Printf("%d sw3 default %T\n", k, x)
	case T25[[]int], T18:
		fmt.Printf("%d sw3 c4 %T\n", k, x)
	case *T9:
		fmt.Printf("%d sw3 c5 %T\n", k, x)
	case *T54:
		fmt.Printf("%d sw3 c6 %T\n", k, x)
	case *T20:
		fmt.Printf("%d sw3 c7 %T\n", k, x)
	case T35:
		fmt.Printf("%d sw3 c8 %T\n", k, x)
	case IL, *T48:
		fmt.Printf("%d sw3 c10 %T\n", k, x)
	case []int:
		fmt.Printf("%d sw3 c11 %T\n", k, x)
	case *T59, [2]int:
		fmt.Printf("%d sw3 c13 %T\n", k, x)
	case T4:
		fmt.Printf("%d sw3 c14 %T\n", k, x)
	case IP, *T50[string], *T12:
		fmt.Printf("%d sw3 c17 %T\n", k, x)
	case T28, T51, *T44:
		fmt.Printf("%d sw3 c20 %T\n", k, x)
	case *T58, T58:
		fmt.Printf("%d sw3 c22 %T\n", k, x)
	case T10:
		fmt.Printf("%d sw3 c23 %T\n", k, x)
	case float64:
		fmt.Printf("%d sw3 c24 %T\n", k, x)
	case T21:
		fmt.Printf("%d sw3 c25 %T\n", k, x)
	case *T17:
		fmt.Printf("%d sw3 c26 %T\n", k, x)
	}
}

func sw4(k int, v any) {
	switch x := v.(type) {
	case T35, *T9:
		fmt.Printf("%d sw4 c2 %T\n", k, x)
	case T5[any]:
		fmt.Printf("%d sw4 c3 %T\n", k, x)
	case T34[string]:
		fmt.Printf("%d sw4 c4 %T\n", k, x)
	case *T26:
		fmt.Printf("%d sw4 c5 %T\n", k, x)
	case interface {
		M0() int
		M2(int) int
	}:
		fmt.Printf("%d sw4 c6 %T\n", k, x)
	case *T41:
		fmt.Printf("%d sw4 c7 %T\n", k, x)
	default:
		fmt.Printf("%d sw4 default %T\n", k, x)
	case *T10:
		fmt.Printf("%d sw4 c8 %T\n", k, x)
	case interface{ M1() string }, *T5[any], int:
		fmt.Printf("%d sw4 c11 %T\n", k, x)
	case T8, *T59, T56[[]int]:
		fmt.Printf("%d sw4 c14 %T\n", k, x)
	case *T33:
		fmt.Printf("%d sw4 c15 %T\n", k, x)
	case *T50[string]:
		fmt.Printf("%d sw4 c16 %T\n", k, x)
	case *T30:
		fmt.Printf("%d sw4 c17 %T\n", k, x)
	case []byte, T59, *T35:
		fmt.Printf("%d sw4 c20 %T\n", k, x)
	case IP, *T1:
		fmt.Printf("%d sw4 c22 %T\n", k, x)
	case T32, chan int:
		fmt.Printf("%d sw4 c24 %T\n", k, x)
	case T18:
		fmt.Printf("%d sw4 c25 %T\n", k, x)
	case [2]int:
		fmt.Printf("%d sw4 c26 %T\n", k, x)
	}
}

func sw5(k int, v any) {
	switch x := v.(type) {
	case float64:
		fmt.Printf("%d sw5 c1 %T\n", k, x)
	default:
		fmt.Printf("%d sw5 default %T\n", k, x)
	case interface {
		M0() int
		M2(int) int
	}, [1]any, *T22:
		fmt.Printf("%d sw5 c4 %T\n", k, x)
	case *int, *T37[any]:
		fmt.Printf("%d sw5 c6 %T\n", k, x)
	case T7:
		fmt.Printf("%d sw5 c7 %T\n", k, x)
	case T15, *T17:
		fmt.Printf("%d sw5 c9 %T\n", k, x)
	case *T28, T22, I0:
		fmt.Printf("%d sw5 c12 %T\n", k, x)
	case *T13, *T53[any], T8:
		fmt.Printf("%d sw5 c15 %T\n", k, x)
	case T4:
		fmt.Printf("%d sw5 c16 %T\n", k, x)
	case T23, I0L, *T34[string]:
		fmt.Printf("%d sw5 c19 %T\n", k, x)
	case *T25[[]int]:
		fmt.Printf("%d sw5 c20 %T\n", k, x)
	case *T8:
		fmt.Printf("%d sw5 c21 %T\n", k, x)
	case T13:
		fmt.Printf("%d sw5 c22 %T\n", k, x)
	case *T4:
		fmt.Printf("%d sw5 c23 %T\n", k, x)
	case I01:
		fmt.Printf("%d sw5 c24 %T\n", k, x)
	case T34[string]:
		fmt.Printf("%d sw5 c25 %T\n", k, x)
	case *T33:
		fmt.Printf("%d sw5 c26 %T\n", k, x)
	}
}

func main() {
	var vs []any
	vs = append(vs, T0(nil))
	vs = append(vs, ptrTo(T0(nil)))
	vs = append(vs, (*T0)(nil))
	vs = append(vs, T1{1})
	vs = append(vs, T1{"q"})
	vs = append(vs, ptrTo(T1{1}))
	vs = append(vs, T2(3))
	vs = append(vs, T2(4))
	vs = append(vs, ptrTo(T2(3)))
	vs = append(vs, (*T2)(nil))
	vs = append(vs, T3(true))
	vs = append(vs, ptrTo(T3(true)))
	vs = append(vs, T4{1, "x"})
	vs = append(vs, T4{})
	vs = append(vs, ptrTo(T4{1, "x"}))
	vs = append(vs, T5[any]{})
	vs = append(vs, ptrTo(T5[any]{}))
	vs = append(vs, (*T5[any])(nil))
	vs = append(vs, T6{T1: T1{1}})
	vs = append(vs, T6{})
	vs = append(vs, ptrTo(T6{T1: T1{1}}))
	vs = append(vs, (*T6)(nil))
	vs = append(vs, T7{T4: T4{1, "x"}, T1: ptrTo(T1{1})})
	vs = append(vs, ptrTo(T7{T4: T4{1, "x"}, T1: ptrTo(T1{1})}))
	vs = append(vs, (*T7)(nil))
	vs = append(vs, T8{T0: ptrTo(T0(nil)), T3: T3(true)})
	vs = append(vs, ptrTo(T8{T0: ptrTo(T0(nil)), T3: T3(true)}))
	vs = append(vs, T9{T2: ptrTo(T2(3)), T0: T0(nil)})
	vs = append(vs, ptrTo(T9{T2: ptrTo(T2(3)), T0: T0(nil)}))
	vs = append(vs, (*T9)(nil))
	vs = append(vs, T10{T4: T4{1, "x"}})
	vs = append(vs, ptrTo(T10{T4: T4{1, "x"}}))
	vs = append(vs, T11(1+2i))
	vs = append(vs, ptrTo(T11(1+2i)))
	vs = append(vs, (*T11)(nil))
	vs = append(vs, T12{T0: ptrTo(T0(nil))})
	vs = append(vs, ptrTo(T12{T0: ptrTo(T0(nil))}))
	vs = append(vs, T13(1+2i))
	vs = append(vs, ptrTo(T13(1+2i)))
	vs = append(vs, (*T13)(nil))
	vs = append(vs, T14[int]{})
	vs = append(vs, ptrTo(T14[int]{}))
	vs = append(vs, (*T14[int])(nil))
	vs = append(vs, T15{T3: ptrTo(T3(true))})
	vs = append(vs, ptrTo(T15{T3: ptrTo(T3(true))}))
	vs = append(vs, T16{T4: T4{1, "x"}, T1: T1{1}})
	vs = append(vs, ptrTo(T16{T4: T4{1, "x"}, T1: T1{1}}))
	vs = append(vs, T17{T11: T11(1 + 2i), T3: ptrTo(T3(true))})
	vs = append(vs, ptrTo(T17{T11: T11(1 + 2i), T3: ptrTo(T3(true))}))
	vs = append(vs, T18{1})
	vs = append(vs, T18{[]int{1}})
	vs = append(vs, T18{})
	vs = append(vs, ptrTo(T18{1}))
	vs = append(vs, T19{1, 2})
	vs = append(vs, T19{})
	vs = append(vs, ptrTo(T19{1, 2}))
	vs = append(vs, T20{T13: ptrTo(T13(1 + 2i))})
	vs = append(vs, ptrTo(T20{T13: ptrTo(T13(1 + 2i))}))
	vs = append(vs, (*T20)(nil))
	vs = append(vs, T21{1, 2})
	vs = append(vs, T21(nil))
	vs = append(vs, T21{})
	vs = append(vs, ptrTo(T21{1, 2}))
	vs = append(vs, (*T21)(nil))
	vs = append(vs, T22("xy"))
	vs = append(vs, T22(nil))
	vs = append(vs, ptrTo(T22("xy")))
	vs = append(vs, (*T22)(nil))
	vs = append(vs, T23{T3: T3(true), T21: ptrTo(T21{1, 2})})
	vs = append(vs, ptrTo(T23{T3: T3(true), T21: ptrTo(T21{1, 2})}))
	vs = append(vs, T24{})
	vs = append(vs, ptrTo(T24{}))
	vs = append(vs, (*T24)(nil))
	vs = append(vs, T25[[]int]{})
	vs = append(vs, ptrTo(T25[[]int]{}))
	vs = append(vs, T26{T13: T13(1 + 2i), T4: T4{1, "x"}})
	vs = append(vs, T26{})
	vs = append(vs, ptrTo(T26{T13: T13(1 + 2i), T4: T4{1, "x"}}))
	vs = append(vs, T27(66))
	vs = append(vs, ptrTo(T27(66)))
	vs = append(vs, (*T27)(nil))
	vs = append(vs, T28("a"))
	vs = append(vs, T28("b"))
	vs = append(vs, ptrTo(T28("a")))
	vs = append(vs, T29(nil))
	vs = append(vs, ptrTo(T29(nil)))
	vs = append(vs, T30{T2: ptrTo(T2(3))})
	vs = append(vs, ptrTo(T30{T2: ptrTo(T2(3))}))
	vs = append(vs, (*T30)(nil))
	vs = append(vs, T31{T0: T0(nil), T13: T13(1 + 2i)})
	vs = append(vs, T31{})
	vs = append(vs, ptrTo(T31{T0: T0(nil), T13: T13(1 + 2i)}))
	vs = append(vs, T32{1})
	vs = append(vs, T32{[]int{1}})
	vs = append(vs, T32{})
	vs = append(vs, ptrTo(T32{1}))
	vs = append(vs, T33{T0: T0(nil)})
	vs = append(vs, T33{})
	vs = append(vs, ptrTo(T33{T0: T0(nil)}))
	vs = append(vs, (*T33)(nil))
	vs = append(vs, T34[string]{})
	vs = append(vs, ptrTo(T34[string]{}))
	vs = append(vs, T35{T28: T28("a"), T21: ptrTo(T21{1, 2})})
	vs = append(vs, ptrTo(T35{T28: T28("a"), T21: ptrTo(T21{1, 2})}))
	vs = append(vs, T36[[]int]{})
	vs = append(vs, ptrTo(T36[[]int]{}))
	vs = append(vs, T37[any]{})
	vs = append(vs, ptrTo(T37[any]{}))
	vs = append(vs, (*T37[any])(nil))
	vs = append(vs, T38{T3: T3(true)})
	vs = append(vs, T38{})
	vs = append(vs, ptrTo(T38{T3: T3(true)}))
	vs = append(vs, (*T38)(nil))
	vs = append(vs, T39{T32: T32{1}, T4: T4{1, "x"}})
	vs = append(vs, T39{})
	vs = append(vs, ptrTo(T39{T32: T32{1}, T4: T4{1, "x"}}))
	vs = append(vs, T40(true))
	vs = append(vs, ptrTo(T40(true)))
	vs = append(vs, (*T40)(nil))
	vs = append(vs, T41(66))
	vs = append(vs, ptrTo(T41(66)))
	vs = append(vs, T42{T2: T2(3), T0: ptrTo(T0(nil))})
	vs = append(vs, ptrTo(T42{T2: T2(3), T0: ptrTo(T0(nil))}))
	vs = append(vs, (*T42)(nil))
	vs = append(vs, T43[[]int](nil))
	vs = append(vs, ptrTo(T43[[]int](nil)))
	vs = append(vs, T44(1+2i))
	vs = append(vs, ptrTo(T44(1+2i)))
	vs = append(vs, T45{1})
	vs = append(vs, T45{"q"})
	vs = append(vs, ptrTo(T45{1}))
	vs = append(vs, (*T45)(nil))
	vs = append(vs, T46(nil))
	vs = append(vs, ptrTo(T46(nil)))
	vs = append(vs, T47("a"))
	vs = append(vs, T47("b"))
	vs = append(vs, ptrTo(T47("a")))
	vs = append(vs, T48(66))
	vs = append(vs, ptrTo(T48(66)))
	vs = append(vs, T49(1+2i))
	vs = append(vs, ptrTo(T49(1+2i)))
	vs = append(vs, T50[string](nil))
	vs = append(vs, ptrTo(T50[string](nil)))
	vs = append(vs, T51(true))
	vs = append(vs, ptrTo(T51(true)))
	vs = append(vs, (*T51)(nil))
	vs = append(vs, T52{T27: ptrTo(T27(66)), T2: T2(3)})
	vs = append(vs, ptrTo(T52{T27: ptrTo(T27(66)), T2: T2(3)}))
	vs = append(vs, T53[any]{})
	vs = append(vs, ptrTo(T53[any]{}))
	vs = append(vs, T54(1+2i))
	vs = append(vs, ptrTo(T54(1+2i)))
	vs = append(vs, T55{1, nil})
	vs = append(vs, T55{2, []int{3}})
	vs = append(vs, ptrTo(T55{1, nil}))
	vs = append(vs, T56[[]int]{})
	vs = append(vs, ptrTo(T56[[]int]{}))
	vs = append(vs, (*T56[[]int])(nil))
	vs = append(vs, T57{T22: T22("xy")})
	vs = append(vs, ptrTo(T57{T22: T22("xy")}))
	vs = append(vs, (*T57)(nil))
	vs = append(vs, T58{T51: ptrTo(T51(true)), T29: ptrTo(T29(nil))})
	vs = append(vs, ptrTo(T58{T51: ptrTo(T51(true)), T29: ptrTo(T29(nil))}))
	vs = append(vs, T59{1})
	vs = append(vs, T59{[]int{1}})
	vs = append(vs, T59{})
	vs = append(vs, ptrTo(T59{1}))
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

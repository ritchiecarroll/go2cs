package main

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
)

var trace []string

func tr(s string, v int) int { trace = append(trace, s); return v }

var (
	va = tr("a", vb+1)
	vb = tr("b", f0())
	vc = tr("c", 3)
	vd = func() int { return tr("d", vc) }()
	_  = tr("blank", 0)
	x1, x2 = two()
	tbl = map[string]func() int{"k": func() int { return va }}
	arrg = [...]int{5: tr("arr", 1), 2}
)

func f0() int          { return vc * 2 }
func two() (int, int)  { trace = append(trace, "two"); return 1, 2 }
func init()            { trace = append(trace, "init1") }
func init()            { trace = append(trace, "init2") }

type object struct{ event, params, out, ref int }
type Object interface{ ToString() string }

func (o object) ToString() string        { return fmt.Sprint("obj", o.event) }
func (o object) Equals(p object) bool    { return o.out == p.out }
func (o object) GetHashCode() int        { return 7 }
func (o object) GetType() string         { return "gt" }
func (o *object) Finalize()              { o.ref = 1 }
func (o object) MemberwiseClone() object { o.ref++; return o }
func (o object) Value() int              { return o.ref }
func (o object) Dispose()                {}
func (o object) Deconstruct() (int, int) { return 1, 2 }

type Value struct{ Value int }
type Box struct {
	Box   int
	val   any
	Item  int
	Count int
	Length int
	Key   string
}
type Excep struct{ Message string }

func (e Excep) Error() string { return "ex:" + e.Message }

type Task struct{ Name string }
type List[T any] struct{ Items []T }
type Func func(int) int
type Actn struct{ Func }

func (f Func) Invoke(i int) int { return f(i) + 1 }

type Console struct{}

func (Console) WriteLine(s string) { fmt.Println("console", s) }

type nested struct {
	a struct {
		b struct{ c int }
		d []struct{ e string }
	}
}

const (
	c0 = iota
	c1
	_
	c3 = "s"
	c4
	c5 = iota * 2
	c6
	c7, c8 = iota, -iota
	c9, c10
)

func try(name string, f func()) {
	defer func() { fmt.Println(name, recover()) }()
	f()
}

type P struct {
	x  int
	in struct{ y int }
	s  []int
	n  *P
	ar [4]int
}

func (p P) val() int   { return 1 }
func (p *P) ptr() int  { return 2 }
func (p *P) deref() int { return p.x }

var G int

func gen[T any](x T) T { return x }

func main() {
	fmt.Println(trace)
	fmt.Println(va, vb, vc, vd, x1, x2, tbl["k"](), arrg, len(arrg))
	fmt.Println(c0, c1, c3, c4, c5, c6, c7, c8, c9, c10)
	o := object{event: 1, params: 2, out: 3}
	var ob Object = o
	o.Finalize()
	fmt.Println(ob.ToString(), o.Equals(object{out: 3}), o.GetHashCode(), o.GetType(), o.ref, o.MemberwiseClone().ref, o.Value(), o)
	a, b := o.Deconstruct()
	fmt.Println(a, b, Value{3}.Value, Box{Box: 1, Item: 2, Count: 3, Length: 4, Key: "k"}, Excep{"m"}, Task{"t"}, List[int]{[]int{1}})
	ac := Actn{func(i int) int { return i * 2 }}
	fmt.Println(ac.Invoke(3), ac.Func(3))
	Console{}.WriteLine("x")
	var ns nested
	ns.a.b.c = 3
	ns.a.d = append(ns.a.d, struct{ e string }{"z"})
	fmt.Printf("%+v\n", ns)
	// shadowed builtins / predeclared
	{
		len := func(s string) int { return 42 }
		true := false
		nil := 5
		string := "str"
		int := 3.5
		append := "ap"
		new, make, cap := 1, 2, 3
		fmt.Println(len("x"), true, nil, string, int, append, new+make+cap)
	}
	{
		type int string
		var x int = "int is string"
		type error struct{ a uint8 }
		fmt.Println(x, error{4})
	}
	{
		fmt := "shadow"
		_ = fmt
	}
	{
		var lock, base, this, decimal, namespace, checked, stackalloc, foreach, virtual, get, set, value, var_, dynamic, async, await, nameof, record, typeof, yield int = 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20
		fmt.Println(lock + base + this + decimal + namespace + checked + stackalloc + foreach + virtual + get + set + value + var_ + dynamic + async + await + nameof + record + typeof + yield)
	}
	// discards that must still panic
	var np *P
	var nm map[string]int
	var ns2 []int
	var na *[4]int
	var nf func()
	var ni fmt.Stringer
	var an any = 1
	z := 0
	try("_=np.x", func() { _ = np.x })
	try("_=*np", func() { _ = *np })
	try("_=np.in.y", func() { _ = np.in.y })
	try("_=&np.x", func() { _ = &np.x })
	try("_=&np.in", func() { _ = &np.in })
	try("_=np.s", func() { _ = np.s })
	try("_=np.ar[1]", func() { _ = np.ar[1] })
	try("_=np.ar[:]", func() { _ = np.ar[:] })
	try("_=len(np.ar)", func() { _ = len(np.ar) })
	try("_=len(np.s)", func() { _ = len(np.s) })
	try("_=na[1]", func() { _ = na[1] })
	try("_=na[:]", func() { _ = na[:] })
	try("_=len(na)", func() { _ = len(na) })
	try("range na val", func() { for _, v := range na { _ = v } })
	try("_=nm", func() { _ = nm["a"] })
	try("_=ns[0]", func() { _ = ns2[0] })
	try("_=ns[0:1]", func() { _ = ns2[0:1] })
	try("_=1/z", func() { _ = 1 / z })
	try("_=an.(string)", func() { _ = an.(string) })
	try("_=an.(string) ok", func() { _, _ = an.(string) })
	try("nf()", func() { nf() })
	try("ni.String", func() { _ = ni.String })
	try("ni.String()", func() { ni.String() })
	try("np.val()", func() { np.val() })
	try("np.ptr()", func() { np.ptr() })
	try("np.deref()", func() { np.deref() })
	try("np.n.n", func() { p := &P{}; _ = p.n.n })
	try("write nil", func() { np.x = 1 })
	try("write nil nested", func() { p := &P{}; p.n.in.y = 1 })
	try("write nil arr", func() { np.ar[0] = 1 })
	try("write slice oob", func() { ns2[0] = 1 })
	try("arr var idx", func() { var a [3]int; i := 3; a[i] = 1 })
	try("neg idx", func() { a := []int{1}; i := -1; _ = a[i] })
	try("str idx", func() { s := "abc"; i := 3; _ = s[i] })
	try("str slice", func() { s := "abc"; i := 4; _ = s[i:] })
	try("str slice2", func() { s := "abc"; i, j := 2, 1; _ = s[i:j] })
	try("slice cap", func() { s := make([]int, 2, 4); i := 5; _ = s[:i] })
	try("slice3", func() { s := make([]int, 2, 4); i := 3; _ = s[0:i:2] })
	try("slice beyond len ok", func() { s := make([]int, 2, 4); fmt.Print(len(s[:4]), len(s[3:4]), " ") })
	try("slice start beyond len", func() { s := make([]int, 2, 4); i := 3; _ = s[i:] })
	try("idx uint big", func() { a := []int{1}; i := uint64(1 << 63); _ = a[i] })
	try("to array", func() { s := []int{1}; _ = [2]int(s) })
	try("to array ptr", func() { s := []int{1}; _ = (*[2]int)(s) })
	try("makechan", func() { n := -1; _ = make(chan int, n) })
	try("make cap", func() { n := 1; _ = make([]int, 2, n) })
	try("append nil", func() { var s []int; s = append(s); fmt.Print(s == nil, " ") })
	try("custom err", func() { panic(Excep{"q"}) })
	try("panic err val", func() { panic(fmt.Errorf("a %w", os.ErrExist)) })
	try("strings.Repeat neg", func() { strings.Repeat("x", -1) })
	try("overflow repeat", func() { strings.Repeat("xx", 1<<62) })
	// error strings of runtime.Error, type
	func() {
		defer func() {
			r := recover()
			e, ok := r.(interface{ RuntimeError() })
			fmt.Println(ok, e != nil, errors.Is(r.(error), r.(error)))
		}()
		_ = ns2[5]
	}()
	// struct with func compare to nil, maps nil etc
	fmt.Println(nf == nil, nm == nil, ns2 == nil, na == nil, ni == nil, np == nil, tbl["zz"] == nil)
	fmt.Println(gen("a")+gen("b"), gen(nf) == nil, gen(np) == nil, gen[any](nil) == nil, gen(ns2) == nil)
	sort.Strings(trace)
	fmt.Println(trace[0], G)
	s := fmt.Sprint
	fmt.Println(s("x", 1), strings.Map(func(r rune) rune { return r + 1 }, "HAL"))
	var i8 any = int8(5)
	switch v := i8.(type) {
	case int, int8:
		_, isInt8 := v.(int8)
		fmt.Printf("%T %v\n", v, isInt8)
	}
	// const kinds in any
	ty := func(v ...any) {
		for _, x := range v {
			fmt.Printf("%T ", x)
		}
		fmt.Println()
	}
	const u8 uint8 = 3
	const f32 float32 = 1.5
	const r = 'a'
	const mi Weird = 2
	ty(u8, u8+1, u8*2, ^u8, u8<<1, u8/2, f32, f32*2, r, r+1, r*1.0, mi, mi+1, mi<<2, uint16(1)+2, int8(3)*2, byte('a')-1, 1<<3, 1.0, 2.0*3, 1+0i, uint64(1)<<3, len("abc"), int64(5)/2, 'a'-'b', "a"+"b", !false, uint8(3)&1, float32(1)/3, -int16(4), rune('a')+1, uintptr(1)+1)
	xs := []any{u8 + 1, int8(1) + 1, uint16(5) - 1, float32(2) * 2}
	for _, x := range xs {
		switch x.(type) {
		case uint8:
			fmt.Print("u8 ")
		case int8:
			fmt.Print("i8 ")
		case uint16:
			fmt.Print("u16 ")
		case float32:
			fmt.Print("f32 ")
		default:
			fmt.Printf("other %T ", x)
		}
	}
	fmt.Println()
}

type Weird int16

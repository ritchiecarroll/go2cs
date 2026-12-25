// Syntax that gofmt keeps and people rarely write, part 2: literals, escapes, raw strings, comments in odd
// places, one-line bodies, blank identifiers, methods on every kind of defined type, const blocks, tags, aliases.
package main

import (
	"fmt"
	"reflect"
	"strings"
)

var calls []string

func note(s string) int { calls = append(calls, s); return len(calls) }

var _ = note("package blank 1")
var _, second = note("package blank 2"), note("second")
var _ int
var _ [3]string

const _ = 1

type _ struct{ a int }

func _() {}

type padded struct {
	_ int
	a int
	_ string
	b string
	_ [2]byte
}

type Int int
type Str string
type Flag bool
type Real float64
type Cplx complex128
type Sl []int
type Mp map[string]int
type Ch chan int
type Fn func(int) int
type Ar [3]int
type Em struct{}
type St struct{ a, b int }
type Ptr *St
type List[T any] []T
type Temp Real
type Iface interface{ M() string }

func (i Int) M() string                            { return fmt.Sprint("Int", int(i)) }
func (s Str) M() string                            { return "Str" + string(s) }
func (f Flag) M() string                           { return fmt.Sprint("Flag", bool(f)) }
func (r Real) M() string                           { return fmt.Sprint("Real", float64(r)) }
func (c Cplx) M() string                           { return fmt.Sprint("Cplx", real(c), imag(c)) }
func (s Sl) M() string                             { return fmt.Sprint("Sl", len(s)) }
func (s *Sl) push(v int)                           { *s = append(*s, v) }
func (m Mp) M() string                             { return fmt.Sprint("Mp", len(m)) }
func (m Mp) inc(k string)                          { m[k]++ }
func (c Ch) M() string                             { return fmt.Sprint("Ch", cap(c)) }
func (c Ch) put(v int) Ch                          { c <- v; return c }
func (f Fn) M() string                             { return fmt.Sprint("Fn", f(1)) }
func (f Fn) twice(x int) int                       { return f(f(x)) }
func (a Ar) M() string                             { return fmt.Sprint("Ar", a[0]+a[1]+a[2]) }
func (a *Ar) set(i, v int)                         { a[i] = v }
func (a Ar) with(i, v int) Ar                      { a[i] = v; return a }
func (Em) M() string                               { return "Em" }
func (s St) M() string                             { return fmt.Sprint("St", s.a, s.b) }
func (_ St) blank() string                         { return "blank receiver" }
func (St) none(_ int, _ string) (_ int, err error) { return }
func (l List[T]) M() string                        { return fmt.Sprint("List", len(l)) }
func (l List[T]) first() T                         { return l[0] }
func (t Temp) String() string                      { return fmt.Sprintf("%.1f°", float64(t)) }

type Base struct{ id int }

func (b Base) Id() int      { return b.id }
func (b *Base) SetId(v int) { b.id = v }

type BaseAlias = Base
type IntAlias = Int
type Tagged struct {
	BaseAlias `json:"base" x:"1"`
	IntAlias
	*strings.Builder `k:"ptr"`
	A                int    `json:"a,omitempty" xml:"a"`
	B                string "plain:\"quoted\" second:\"2\""
	C, D             bool   `multi:"both"`
	_                int    `blank:"tag"`
	E                []int  `odd:"a b	c\\d" empty:""`
}

type Weekday int

const (
	Sunday Weekday = iota
	Monday
	_
	Wednesday
	Saturday = iota + 1
)

const (
	KB, kbShift = 1 << (10 * (iota + 1)), iota
	MB, mbShift
	_, _
	TB, tbShift
)

const (
	a0 = iota * iota
	a1
	a2 int8 = iota + 1
	a3
	a4 = "s"
	a5
	a6         = iota
	a7 float32 = iota / 2
	a8
)

const (
	bit0, mask0 = 1 << iota, 1<<iota - 1
	bit1, mask1
	_, _
	bit3, mask3
)

const lone = iota
const huge = 1 << 100
const (
	typedRune  rune    = 'x'
	typedByte  byte    = 255
	typedFloat float32 = 1.0 / 3
	untypedMix         = 'a' + 1.0
	untypedStr         = "con" + "cat"
	typedBool  Flag    = 1 < 2
	shifted            = huge >> 98
	cplxConst          = 2i * 2i
)

func (d Weekday) String() string {
	return [...]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "?"}[min(int(d), 7)]
}

var n int

func try(name string, f func() string) {
	n++
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%02d %s | PANIC %v\n", n, name, r)
		}
	}()
	fmt.Printf("%02d %s | %s\n", n, name, f())
}

func main() {
	try("integer literals", func() string {
		return fmt.Sprint(0o17, 017, 0o17, 0b1010, 0b11, 0xFF, 0xff, 1_000_000, 0x_ff, 0b_1_0, 0o_7_7, 0_7, 1_0, 0xdead_beef, 0b1111_0000, 9_223_372_036_854_775_807, -0o10, 0x7fff_ffff_ffff_ffff)
	})
	try("float and imaginary literals", func() string {
		return fmt.Sprint(0x1p-2, 0x1.8p1, 0x1p+2, 0x.8p0, 0x1_0p0, 1e3, 1e-2, .5, 1., 1_0.2_5, 1_0e1_0, 0x1p-1074 > 0, 2i, 0b11i, 0o7i, 0x1p0i, 1_0i, .5i, 1e2i, 123i, 1.e+0, 6.02e23, 0.000_001)
	})
	try("rune literals", func() string {
		rs := []rune{'a', '\x41', '\u00e9', '\U0001F600', '\101', '\'', '\\', '\a', '\b', '\f', '\n', '\r', '\t', '\v', '\000', '\377', '\xff', '"', 'é', '世', '\u2028', '\ufeff'}
		return fmt.Sprint(rs, 'a'+1, 'z'-'a', string(rune('a'+2)), '\x00' == 0, len(string('\U0010FFFF')))
	})
	try("string escapes", func() string {
		s := "\x41\u00e9\U0001F600\101\"\\\a\b\f\n\r\t\v\000\377\xff'é世\u2028"
		return fmt.Sprintf("%q %d %x", s, len(s), "\xff\xfe\x00")
	})
	try("raw strings", func() string {
		a := `a\nb\t"q"\\ 'x' \x41 \u00e9`
		b := `line1
line2
	tabbed
`
		c := `` + `"` + `\`
		d := `é世` + "`" + `tick`
		return fmt.Sprintf("%q %q %q %q %d %d", a, b, c, d, len(a), len(b))
	})
	try("comments in odd places", func() string {
		x := /* before the value */ 5
		y := add3( /* first */ 1 /* after first */, 2, // end of line
			/* third */ 3)
		if /* before the condition */ x > 1 /* after it */ {
			y++ // trailing
		}
		z := []int{ /* empty-looking */ 1 /* one */, 2,
			// a whole line inside
			3 /* last */}
		s := "/* not a comment */ // nor this"
		r := `// raw */ /*`
		var t /* between name and type */ int = /**/ 7 /***/
		u := x /* a general comment */ + y
		return fmt.Sprint(x, y, z, s, r, t, u /* inside the call */) // after the statement
	})
	try("one-line bodies and semicolons", func() string {
		f := func() (int, int) { a := 1; b := 2; return a, b }
		type pair struct {
			a int
			b string
		}
		type both interface {
			M() string
			String() string
		}
		a, b := f()
		p := pair{1, "x"}
		var bt both = Temp(1.5)
		for i := 0; i < 2; i++ {
			a += i
		}
		if a > 1 {
			b++
		} else {
			b--
		}
		switch a {
		case 2:
			b += 10
			fallthrough
		case 3:
			b += 100
		default:
			b = 0
		}
		g := func() {}
		g()
		var (
			c = 1
			d = 2
		)
		return fmt.Sprint(a, b, p, bt, c, d)
	})
	try("blank identifiers", func() string {
		_ = note("local blank")
		_, y := two()
		x, _ := two()
		var _, z = two()
		var _ = note("var blank")
		m := map[string]int{"k": 1}
		v, _ := m["k"]
		_, ok := m["x"]
		ch := make(chan int, 2)
		ch <- 1
		ch <- 2
		_ = <-ch
		_, ok2 := <-ch
		cnt := 0
		for _ = range []int{1, 2} {
			cnt++
		}
		for _, _ = range []int{1, 2} {
			cnt++
		}
		for _ = range 3 {
			cnt++
		}
		f := func(_ int, _ string, c int) int { return c }
		g := func(int, string) (_ int, _ string) { return 4, "r" }
		h, _ := g(1, "")
		var s St
		r, err := s.none(1, "")
		var a any = 5
		_, isInt := a.(int)
		p := padded{a: 1, b: "x"}
		q := padded{a: 1, b: "x"}
		return fmt.Sprint(x, y, z, v, ok, ok2, cnt, f(1, "", 3), h, s.blank(), r, err, isInt, p == q, p, reflect.TypeOf(p).NumField(), generic[int](4), calls, second)
	})
	try("methods on every kind of defined type", func() string {
		sl := Sl{1}
		sl.push(2)
		(&sl).push(3)
		mp := Mp{}
		mp.inc("a")
		mp.inc("a")
		ar := Ar{1, 2, 3}
		ar.set(0, 10)
		ar2 := ar.with(1, 20)
		var fn Fn = func(x int) int { return x * 3 }
		ch := make(Ch, 2).put(1).put(2)
		vals := []Iface{Int(1), Str("s"), Flag(true), Real(1.5), Cplx(1 + 2i), sl, mp, ch, fn, ar, Em{}, St{1, 2}, List[string]{"a"}, &ar2, new(Em), &sl}
		var out []string
		for _, v := range vals {
			out = append(out, v.M())
		}
		var p Ptr = &St{3, 4}
		return strings.Join(out, ",") + fmt.Sprint(" ", fn.twice(2), len(ch), ar, ar2, List[int]{7, 8}.first(), p.a, (*p).b, Temp(21.55), Fn.twice(fn, 1), (*Ar).set != nil, Int.M(5))
	})
	try("const blocks and iota", func() string {
		const (
			inner = iota + 10
			inner2
		)
		return fmt.Sprint(Sunday, Monday, Wednesday, Saturday, int(Saturday), KB, kbShift, MB, mbShift, TB, tbShift, a0, a1, a2, a3, a4, a5, a6, a7, a8, bit0, mask0, bit1, mask1, bit3, mask3,
			lone, shifted, typedRune, typedByte, typedFloat, untypedMix, untypedStr, typedBool, cplxConst, inner, inner2, Weekday(9), fmt.Sprintf("%T %T %T %T", a2, a7, untypedMix, Monday))
	})
	try("struct tags and embedded aliases", func() string {
		t := Tagged{BaseAlias: BaseAlias{id: 1}, IntAlias: 2, Builder: &strings.Builder{}, A: 3}
		t.SetId(9)
		t.WriteString("w")
		rt := reflect.TypeOf(t)
		var tags []string
		for i := 0; i < rt.NumField(); i++ {
			f := rt.Field(i)
			tags = append(tags, fmt.Sprintf("%s|%v|%q", f.Name, f.Anonymous, string(f.Tag)))
		}
		fa, _ := rt.FieldByName("A")
		fb, _ := rt.FieldByName("B")
		fe, _ := rt.FieldByName("E")
		v, ok := fe.Tag.Lookup("empty")
		return strings.Join(tags, ";") + fmt.Sprint(" ", t.Id(), t.id, t.BaseAlias.id, t.M(), t.IntAlias, t.Len(), fa.Tag.Get("json"), fa.Tag.Get("xml"), fb.Tag.Get("plain"), fb.Tag.Get("second"), fe.Tag.Get("odd"), v, ok, rt.Field(0).Type, rt.Field(1).Type)
	})
}

func add3(a, b, c int) int { return a + b + c }

func two() (int, string) { return 7, "s" }

func generic[_ any](x int) int { return x * 2 }

func (t Temp) M() string { return "Temp" }

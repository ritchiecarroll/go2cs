// Constant operands: a narrow constant on the left of a shift by a variable, and large constants of a type defined over int.
package main

import "fmt"

type Size int
type Size2 Size
type SA = Size
type Small uint8
type Wide int64

const big Size = 1 << 40
const big2 Size2 = 1 << 41
const neg Size = -(1 << 40)
const little Size = 7

const (
	KB Size = 1 << (10 * (iota + 1))
	MB
	GB
	TB
	PB
)

const c8 uint8 = 200
const ci8 int8 = -100
const c16 uint16 = 60000
const cs Small = 200
const wide Wide = 1 << 40

func (s Size) String() string { return fmt.Sprint("Size(", int(s), ")") }

func sh(v any) string { return fmt.Sprintf("%T:%v", v, v) }

func takeSize(s Size) string      { return sh(s) }
func takeInt(i int) string        { return sh(i) }
func takeAny(v ...any) string     { return fmt.Sprint(len(v), sh(v[0])) }
func id[T any](v T) string        { return sh(v) }
func show(n int, f func() string) { fmt.Printf("%04d %s\n", n, f()) }

func u0001() string {
	n := 1
	return fmt.Sprint((uint8(200)+uint8(50))<<n, (uint8(200)+uint8(50))>>n, (c8+50)<<n, (c8+50)>>n, c8<<n, c8>>n)
}

func u0002() string {
	n := uint(2)
	a := (int8(-100) + int8(-20)) << n
	b := (int8(-100) + int8(-20)) >> n
	c := (ci8 - 20) << n
	d := -ci8 << n
	e := ^c8 << n
	return fmt.Sprint(a, b, c, d, e, sh(a), sh(e))
}

func u0003() string {
	n := 3
	a := (uint16(60000) + uint16(5000)) << n
	b := (c16 + 5000) >> n
	c := (c16 | 1) << n
	d := (c16 * 1) << uint8(n)
	return fmt.Sprint(a, b, c, d, sh(c))
}

func u0004() string {
	n := 1
	a := (cs + 50) << n
	b := (Small(200) + Small(50)) << n
	c := (cs + 50) >> n
	var x any = (cs + 50) << n
	return fmt.Sprint(a, b, c, sh(x), sh(a))
}

func u0005() string {
	n := 9
	var x any = (c8 + 50) << n
	var y any = (uint8(200) + uint8(50)) >> n
	z := []any{(c8 + 1) << n, (ci8 - 1) << n, (c16 + 1) << n}
	return fmt.Sprint(sh(x), sh(y), sh(z[0]), sh(z[1]), sh(z[2]))
}

func u0006() string {
	n := 1
	var u16 uint16 = uint16((c8 + 50) << n)
	i := int((c8+50)<<n) + 1
	f := float64((c8 + 50) << n)
	ok := (c8+50)<<n == 244
	arr := [300]int{244: 9}
	return fmt.Sprint(u16, i, f, ok, arr[(c8+50)<<n])
}

func u0007() string {
	n, m := 1, 2
	a := ((c8 + 50) << n) << m
	b := (c8 + 50) << n >> m
	c := (c8+50)<<n + (c8+50)<<m
	d := (c8 + 50) << (n + m)
	var e uint8 = 1
	e <<= n
	e += (c8 + 50) << n
	return fmt.Sprint(a, b, c, d, e)
}

func u0008() string {
	n := 2
	a := 1 << n
	var b uint8 = 1 << n
	var c uint8 = 255 << n
	d := uint8(255) << n
	e := uint8(1<<7) << n
	var f int64 = 1 << n
	return fmt.Sprint(a, b, c, d, e, f, sh(a), sh(d))
}

func u0009() (s string) {
	defer func() { s += fmt.Sprint(" r=", recover() != nil) }()
	n := -1
	s = "before"
	x := (c8 + 50) << n
	return fmt.Sprint(x)
}

func u0010() string {
	var x any = big | 1
	var y any = big
	var z any = big + 1
	var w any = -big
	return fmt.Sprint(sh(x), sh(y), sh(z), sh(w))
}

func u0011() string {
	var x any = big | 1
	_, isSize := x.(Size)
	_, isInt := x.(int)
	_, isStr := x.(fmt.Stringer)
	switch x.(type) {
	case int:
		return fmt.Sprint("int", isSize, isInt, isStr)
	case Size:
		return fmt.Sprint("Size", isSize, isInt, isStr)
	}
	return "none"
}

func u0012() string {
	return fmt.Sprint(takeAny(big|1), takeAny(big2|1, 2), takeAny(neg-1), takeAny(little|1), takeAny(TB), takeAny(TB|KB), takeAny(wide|1))
}

func u0013() string {
	return fmt.Sprint(takeSize(big|1), takeInt(int(big|1)), id(big|1), id(big2+1), id[Size](big+2), id(int64(big|1)), id(TB+MB))
}

func u0014() string {
	var s Size = big | 1
	var i int = int(big + 1)
	var j int64 = int64(big) + 1
	var a SA = big ^ 1
	t := big | 1
	t2 := big2 << 1
	return fmt.Sprint(s, i, j, a, t, t2, sh(t), sh(t2), sh(a))
}

func u0015() string {
	var x any = big | 1
	var y any = int(big | 1)
	a := x == big|1
	b := y == big|1
	c := x == any(big|1)
	d := y == any(int(big)|1)
	m := map[any]int{big | 1: 1, int(big | 1): 2, big2 | 1: 3}
	return fmt.Sprint(a, b, c, d, len(m), m[big|1], m[int(big|1)], m[Size2(big2|1)])
}

func u0016() string {
	var x any = big | 1
	r := ""
	switch x {
	case int(big | 1):
		r += "int"
	case big | 1:
		r += "Size"
	default:
		r += "none"
	}
	s := big | 1
	switch s {
	case big:
		r += " big"
	case big | 1:
		r += " big|1"
	case TB * 2:
		r += " 2TB"
	}
	return r
}

func u0017() string {
	b := Size(3) * TB
	r := ""
	switch {
	case b >= PB:
		r = "PB"
	case b >= TB:
		r = fmt.Sprint(b/TB, "TB")
	}
	return fmt.Sprint(r, float64(TB)/float64(GB), TB/GB, TB%1000, TB>>30, PB/TB, KB, MB, GB, TB, PB)
}

func u0018() string {
	var arr [big >> 38]int
	sl := make([]int, big>>37)
	sl[big>>39] = 5
	x := 1 << (big >> 38)
	const local = big | 3
	const local2 Size = local + 1
	var z any = local
	return fmt.Sprint(len(arr), len(sl), sl[1:big>>38], x, sh(z), local2)
}

func u0019() string {
	type rec struct {
		s Size
		a any
		p *Size
	}
	v := big | 1
	r := rec{big | 1, big | 2, &v}
	rs := []Size{big, big | 1, TB}
	ra := []any{big, big | 1, TB, neg}
	c := make(chan any, 2)
	c <- big | 1
	c <- neg | 1
	f := func() any { return big | 1 }
	g := func() (any, Size) { return TB | 1, TB | 2 }
	g1, g2 := g()
	return fmt.Sprint(r.s, sh(r.a), *r.p, rs, sh(ra[1]), sh(ra[3]), sh(<-c), sh(<-c), sh(f()), sh(g1), g2)
}

func u0020() string {
	var st fmt.Stringer = big | 1
	var e any = Size(1)<<40 | 1
	n := 40
	var d any = Size(1)<<n | 1
	return fmt.Sprint(st.String(), fmt.Sprint(big|1), fmt.Sprintf("%d %v %T", big|1, big|1, big|1), sh(e), sh(d), e == d)
}

func u0021() string {
	const hi = 1 << 40
	var x any = hi | 1
	var y any = Size(hi)
	var z any = Size(hi | 1)
	var w any = int(hi) + 1
	var u any = uint(hi) | 1
	var v any = uintptr(hi)
	return fmt.Sprint(sh(x), sh(y), sh(z), sh(w), sh(u), sh(v))
}

func u0022() string {
	x := []Size{1, 2}
	x = append(x, big|1, TB)
	y := append([]any{}, big|1, TB, big2)
	var p *Size = new(Size)
	*p = big | 1
	*p |= big << 1
	m := map[Size]string{big | 1: "a", TB: "b"}
	return fmt.Sprint(x, sh(y[0]), sh(y[1]), sh(y[2]), *p, len(m), m[big|1], m[TB])
}

func main() {
	for i, f := range []func() string{u0001, u0002, u0003, u0004, u0005, u0006, u0007, u0008, u0009, u0010, u0011, u0012, u0013, u0014, u0015, u0016, u0017, u0018, u0019, u0020, u0021, u0022} {
		show(i+1, f)
	}
}

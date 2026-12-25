// Builtin names used as parameters, results, locals, fields, receivers, methods, labels, type parameters and
// local types; the builtin itself is used again where the shadow ends.
package main

import "fmt"

type S struct{ len, cap, nil, true, string, int, error, any, iota, new, make int }

func (s S) sum() int {
	return s.len + s.cap + s.nil + s.true + s.string + s.int + s.error + s.any + s.iota + s.new + s.make
}
func (len S) first() int { return len.len }

type M struct{ v int }

func (m M) new() M         { m.v++; return m }
func (m M) append(v int) M { m.v += v; return m }
func (m M) error() string  { return "method error" }
func (m M) nil() bool      { return m.v == 0 }
func (m M) true() bool     { return false }
func (m M) string() string { return fmt.Sprint("M", m.v) }
func (s S) len2() int      { return len("builtin") + s.len }

type T struct{ append, copy, delete func() string }

func params(len int, cap string, nil bool, true int, string float64, int string, error int, any []int, iota int, new int, make int, append int) string {
	return fmt.Sprint(len, cap, nil, true, string, int, error, any, iota, new, make, append)
}

func results() (len int, cap string, err error, nil bool) {
	len = 5
	cap = "c"
	nil = true
	return
}

func pkgName(fmt string) string { return fmt + "!" }

func tp[any comparable, string interface{}](a any, b string) (any, string) { return a, b }

func tp2[int any](v int) int { return v }

func tp3[len, cap any](a len, b cap) string { return fmt.Sprint(a, b) }

func locals() string {
	xs := []int{1, 2, 3}
	n1 := len(xs)
	len := func(xs []int) int { return -1 }
	n2 := len(xs)
	nil := "nil string"
	true := false
	false := 1
	iota := "iota"
	string := 5
	int := "int"
	new := func() float64 { return 9.5 }
	append := func(a []float64, b ...float64) float64 { return 0.5 }
	make := 3
	copy, delete, panic, recover, print, cap, close, min, max, clear, complex, real, imag := 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13
	return fmt.Sprint(n1, n2, nil, true, false, iota, string, int, new(), append([]float64{1}, 2), make, copy+delete+panic+recover+print+cap+close+min+max+clear+complex+real+imag)
}

func localTypes() string {
	type error struct{ msg int }
	type any = float64
	type string []byte
	type int bool
	type bool uint8
	var e error = error{4}
	var a any = 2.5
	s := string("ab")
	var i int = 1 < 2
	var b bool = 200
	return fmt.Sprint(e.msg, a, s, len(s), i, b, fmt.Sprintf("%T %T %T %T", e, a, i, b))
}

func scopes() string {
	var out []string
	{
		len := 3
		cap := len * 2
		out = append(out, fmt.Sprint(len, cap))
	}
	out = append(out, fmt.Sprint(len("abcd"), cap(make([]int, 1, 5))))
	for len, cap := range []string{"a", "b"} {
		out = append(out, fmt.Sprint(len, cap))
	}
	var x interface{} = 5
	switch nil := x.(type) {
	case int:
		out = append(out, fmt.Sprint("int", nil+1))
	}
	if true := len(out); true > 2 {
		out = append(out, fmt.Sprint("init", true))
	}
	f := func(string int) (int int) {
		int = string * 2
		return
	}
	out = append(out, fmt.Sprint(f(4)))
	var p *int
	out = append(out, fmt.Sprint(p == nil, true, string(rune(65)), int(2.0)))
	g := func() (out []string) {
		nil := 0
		true := "yes"
		out = append(out, fmt.Sprint(nil, true))
		return
	}
	out = append(out, g()...)
	i := 0
len:
	for {
		i++
		if i > 2 {
			break len
		}
		continue len
	}
	goto new
new:
	out = append(out, fmt.Sprint("labels", i, len(out)))
	const iota = "local const"
	const (
		a = iota
		b
	)
	out = append(out, a, b)
	func() {
		defer func() {
			recover := recover()
			out = append(out, fmt.Sprint("recovered ", recover))
		}()
		panic := "text"
		panic += "!"
		var m map[int]int
		m[1] = len(panic)
	}()
	return fmt.Sprint(out)
}

func closures() string {
	len := 10
	add := func(cap int) func() int {
		return func() int {
			len += cap
			return len
		}
	}
	a := add(1)
	a()
	nil := []int{1}
	app := func(new int) []int { nil = append(nil, new); return nil }
	app(2)
	return fmt.Sprint(a(), len, app(3), cap(nil) >= 3)
}

func main() {
	s := S{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
	t := T{append: func() string { return "a" }, copy: func() string { return "c" }, delete: func() string { return "d" }}
	fmt.Println("01", s.sum(), s.first(), M{1}.new().v, M{1}.append(5).v, M{}.error(), M{}.nil(), M{}.true(), M{3}.string(), s.len2(), s.len, s.nil, s.true, s.any)
	fmt.Println("02", t.append()+t.copy()+t.delete())
	fmt.Println("03", params(1, "c", true, 2, 2.5, "i", 3, []int{4}, 5, 6, 7, 8))
	fmt.Println(results())
	fmt.Println("05", pkgName("x"))
	a, b := tp(1, "s")
	fmt.Println("06", a, b, tp2("v"), tp2(2.5), tp3(1, "z"))
	fmt.Println("07", locals())
	fmt.Println("08", localTypes())
	fmt.Println("09", scopes())
	fmt.Println("10", closures())
}

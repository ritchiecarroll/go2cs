package main

import "fmt"

// Each statement converts a variable to an interface and calls a closure that changes the variable. Go's compiler needs
// the address of a struct, a bool or a pointer for the conversion. It copies a local variable that stays in registers at
// its place, before the call, and reads any other variable after the calls. A captured variable stays in registers only
// when the compiler inlined the closure; an int and a string are always read after the calls.

type pair struct{ a, b int }
type word struct{ n int }
type tiny struct{ a, b uint8 }
type five struct{ a, b, c, d, e int }
type outer struct{ in pair }
type holder struct{ p *int }

func (p *pair) set() int { p.a = 9; return 1 }

func setThrough(p *pair) int { p.a = 9; return 1 }

//go:noinline
func call(f func() int) int { return f() }

func two(v any, n int) string { return fmt.Sprint(v, n) }

var kept func() int

func results() (any, int) {
	l := pair{1, 2}
	set := func() int { l.a = 9; return 1 }
	return l, set()
}

func parameter(l pair) {
	set := func() int { l.a = 9; return 1 }
	fmt.Println("a parameter", l, set())
}

func result() (l pair) {
	l = pair{1, 2}
	set := func() int { l.a = 9; return 1 }
	fmt.Println("a named result", l, set())
	return
}

func copied() {
	l := pair{1, 2}
	set := func() int { l.a = 9; return 1 }
	fmt.Println("a struct", l, set())
	l = pair{1, 2}
	fmt.Println("two calls", l, set(), l, set())
	l = pair{1, 2}
	fmt.Println("an argument", two(l, set()))
	l = pair{1, 2}
	list := []any{l, set()}
	fmt.Println("a slice literal", list)
	l = pair{1, 2}
	list = append([]any{}, l, set())
	fmt.Println("append", list)
	l = pair{1, 2}
	same, n := false, 0
	same, n = l == pair{1, 2}, set()
	fmt.Println("a comparison", same, n)
	l = pair{1, 2}
	fmt.Println("a map key", map[pair]int{{1, 2}: 10, {9, 2}: 90}[l]+set())
	l = pair{1, 2}
	again := func() int { return set() }
	fmt.Println("a closure in a closure", l, again())
	l = pair{1, 2}
	fmt.Println("a literal called in place", l, func() int { l.a = 9; return 1 }())

	v, n := results()
	fmt.Println("results", v, n)
	v, n = func() (any, int) {
		m := pair{3, 4}
		change := func() int { m.a = 9; return 1 }
		return m, change()
	}()
	fmt.Println("a literal's results", v, n)

	w := outer{pair{1, 2}}
	setField := func() int { w.in.a = 9; return 1 }
	fmt.Println("a field", w.in, setField())

	b := true
	setBool := func() int { b = false; return 1 }
	fmt.Println("a bool", b, setBool())

	t := tiny{1, 2}
	setTiny := func() int { t.a = 9; return 1 }
	fmt.Println("two bytes", t, setTiny())

	x, y := 1, 2
	p := &x
	setPointer := func() int { p = &y; return 1 }
	list = []any{p, setPointer()}
	fmt.Println("a pointer", *list[0].(*int))
	h := holder{&x}
	setHolder := func() int { h.p = &y; return 1 }
	list = []any{h, setHolder()}
	fmt.Println("a pointer in a struct", *list[0].(holder).p)
	h = holder{&x}
	fmt.Println("a field of a conversion", *any(h).(holder).p, setHolder())

	s := "ab"
	setString := func() int { s = "zz"; return 1 }
	list = append([]any{}, s[0], setString())
	fmt.Println("a string's byte", list)
}

func mixed() {
	l, n, s := pair{1, 2}, 1, "a"
	set := func() int { l.a, n, s = 9, 9, "z"; return 1 }
	fmt.Println("beside an int", l, n, set())
	l, n, s = pair{1, 2}, 1, "a"
	fmt.Println("beside a string", s, l, set())
	l, n, s = pair{1, 2}, 1, "a"
	fmt.Println("between the calls", set(), n, l, set(), s)
	l, n, s = pair{1, 2}, 1, "a"
	list := []any{n, l, s, set()}
	fmt.Println("in a literal", list)
	l, n, s = pair{1, 2}, 1, "a"
	fmt.Println("a field that is an int", l.a, l, set())
}

func readAfter() {
	parameter(pair{1, 2})
	result()

	{
		l := pair{1, 2}
		set := func() int { l.a = 9; return 1 }
		kept = set
		fmt.Println("a stored closure", l, set())
	}
	{
		l := pair{1, 2}
		set := func() int { defer func() {}(); l.a = 9; return 1 }
		fmt.Println("a closure with a defer", l, set())
	}
	{
		l := pair{1, 2}
		fmt.Println("a closure passed on", l, call(func() int { l.a = 9; return 1 }))
	}
	{
		l := pair{1, 2}
		var set func() int
		set = func() int { l.a = 9; return 1 }
		fmt.Println("a closure assigned later", l, set())
	}
	{
		l := pair{1, 2}
		fmt.Println("a pointer method", l, l.set())
		l = pair{1, 2}
		fmt.Println("its address", l, setThrough(&l))
	}
	{
		l := pair{1, 2}
		done := make(chan int)
		go func() { l.a = 9; done <- 1 }()
		fmt.Println("a goroutine", l, <-done)
	}
	{
		l := five{a: 1}
		set := func() int { l.a = 9; return 1 }
		fmt.Println("five fields", l, set())
	}
	{
		l := word{1}
		set := func() int { l.n = 9; return 1 }
		fmt.Println("one int in a struct", l, set())
	}
	{
		l := &pair{1, 2}
		set := func() int { l.a = 9; return 1 }
		fmt.Println("through a pointer", *l, set())
	}
	{
		l := []pair{{1, 2}}
		set := func() int { l[0].a = 9; return 1 }
		fmt.Println("a slice's element", l[0], set())
	}
}

func main() {
	copied()
	mixed()
	readAfter()
}

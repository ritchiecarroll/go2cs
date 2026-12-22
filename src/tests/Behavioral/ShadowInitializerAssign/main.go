package main

import (
	"errors"
	"fmt"
)

// In Go a new variable is not in scope until the statement that declares it ends, so inside its own initializer the
// name still means the outer variable: a function literal there that assigns the name assigns the outer one. C# lets
// a lambda assign the local it initializes, so naming the new variable instead built and lost the write.
//
// Each form is here twice, for an outer variable that nothing boxes and for one whose address is taken.

func run(f func()) int { f(); return 7 }

func fail(f func() error) error { return f() }

func forms() {
	x := 1
	{
		x := func() int { x = 5; return 7 }()
		fmt.Println("call:", x)
	}
	fmt.Println("call, outer:", x)

	{
		x := run(func() { x += 10 })
		fmt.Println("argument:", x)
	}
	fmt.Println("argument, outer:", x)

	{
		x := run(func() { run(func() { x = 20 }) })
		fmt.Println("two deep:", x)
	}
	fmt.Println("two deep, outer:", x)

	{
		var x = run(func() { x = 21 })
		fmt.Println("var:", x)
	}
	fmt.Println("var, outer:", x)

	{
		x := run(func() { x++ })
		fmt.Println("inc:", x)
	}
	fmt.Println("inc, outer:", x)

	{
		x := run(func() {
			defer func() { x *= 2 }()
			x -= 2
		})
		fmt.Println("deferred:", x)
	}
	fmt.Println("deferred, outer:", x)

	if x := run(func() { x = 30 }); x == 7 {
		fmt.Println("if:", x)
	} else if x := run(func() { x = 31 }); x == 8 {
		fmt.Println("else if:", x)
	}
	fmt.Println("if, outer:", x)

	for x := run(func() { x = 40 }); x < 9; x++ {
		fmt.Println("for:", x)
	}
	fmt.Println("for, outer:", x)

	switch x := run(func() { x = 50 }); x {
	case 7:
		fmt.Println("switch:", x)
	}
	fmt.Println("switch, outer:", x)

	for x := range run(func() { x = 60 }) - 5 {
		fmt.Println("range:", x)
	}
	fmt.Println("range, outer:", x)

	switch x := any(run(func() { x = 70 })).(type) {
	case int:
		fmt.Println("type switch:", x)
	}
	fmt.Println("type switch, outer:", x)

	switch x := run(func() { x = 71 }); y := any(x).(type) {
	case int:
		fmt.Println("type switch, init:", x, y)
	}
	fmt.Println("type switch, init, outer:", x)
}

func boxedForms() {
	x := 1
	p := &x
	{
		x := func() int { x = 5; return 7 }()
		fmt.Println("boxed call:", x)
	}
	fmt.Println("boxed call, outer:", x, *p)

	{
		x := run(func() { x += 10 })
		fmt.Println("boxed argument:", x)
	}
	fmt.Println("boxed argument, outer:", x, *p)

	{
		x := run(func() { run(func() { x = 20 }) })
		q := &x
		fmt.Println("boxed two deep:", x, *q)
	}
	fmt.Println("boxed two deep, outer:", x, *p)

	{
		var x = run(func() { x = 21 })
		fmt.Println("boxed var:", x)
	}
	fmt.Println("boxed var, outer:", x, *p)

	{
		x := run(func() {
			defer func() { x *= 2 }()
			x -= 2
		})
		fmt.Println("boxed deferred:", x)
	}
	fmt.Println("boxed deferred, outer:", x, *p)

	if x := run(func() { x = 30 }); x == 7 {
		fmt.Println("boxed if:", x)
	}
	fmt.Println("boxed if, outer:", x, *p)

	for x := run(func() { x = 40 }); x < 9; x++ {
		fmt.Println("boxed for:", x)
	}
	fmt.Println("boxed for, outer:", x, *p)

	switch x := run(func() { x = 50 }); x {
	case 7:
		fmt.Println("boxed switch:", x)
	}
	fmt.Println("boxed switch, outer:", x, *p)

	for x := range run(func() { x = 60 }) - 5 {
		fmt.Println("boxed range:", x)
	}
	fmt.Println("boxed range, outer:", x, *p)

	switch x := any(run(func() { x = 70 })).(type) {
	case int:
		fmt.Println("boxed type switch:", x)
	}
	fmt.Println("boxed type switch, outer:", x, *p)
}

// The everyday form: the closure reports through the outer err, the statement tests the new one.
func errs() error {
	var err error
	if err := fail(func() error { err = errors.New("inner"); return nil }); err != nil {
		fmt.Println("not reached", err)
	}
	fmt.Println("err, outer:", err)

	perr := &err
	if err := fail(func() error { err = errors.New("inner 2"); return errors.New("new") }); err != nil {
		fmt.Println("err:", err)
	}
	fmt.Println("boxed err, outer:", err, *perr)
	return err
}

// The assignment's target need not be the bare name.
type rec struct {
	n int
	s []int
}

func targets() {
	r := rec{1, []int{1, 2}}
	m := map[string]int{}
	pr := &rec{}
	i := 0
	{
		r := run(func() { r.n = 2; r.s[1] = 9; r.s = append(r.s, 3) })
		m := run(func() { m["k"] = 4; m["k"]++ })
		pr := run(func() { pr.n = 6; (*pr).s = []int{i}; pr = &rec{pr.n + 1, pr.s} })
		i := run(func() { i, _ = 3, 4 })
		fmt.Println("targets:", r, m, pr, i)
	}
	fmt.Println("targets, outer:", r, m, *pr, i)

	a, b := 1, 2
	{
		a, b := func() (int, int) { a, b = b, a; return 7, 8 }()
		fmt.Println("tuple:", a, b)
	}
	fmt.Println("tuple, outer:", a, b)

	if a, b := run(func() { a, b = b+10, a }), 0; a > b {
		fmt.Println("if, tuple:", a, b)
	}
	fmt.Println("if, tuple, outer:", a, b)

	// The outer variable has another type.
	name, done := "none", false
	pname := &name
	{
		name := run(func() { name = "set" })
		done := run(func() { done = !done })
		fmt.Println("types:", name, done)
	}
	fmt.Println("types, outer:", name, done, *pname)

	n, s := 1, "s"
	{
		n, s := func() (int, string) { n += 10; s += "!"; return n * 2, s + "?" }()
		fmt.Println("results:", n, s)
	}
	fmt.Println("results, outer:", n, s)

	// `:=` in the literal that reuses the literal's own variable, and `=` on the outer one beside it.
	{
		n := run(func() {
			k, err := 1, error(nil)
			n, err = k+100, errors.New("e")
			j, err := 2, err
			_, _ = j, err
		})
		fmt.Println("mixed:", n)
	}
	fmt.Println("mixed, outer:", n)
}

// The new variable is itself a func.
func funcs() {
	x := 1
	{
		x := func() int { x = 2; return 3 }
		fmt.Println("func:", x(), x())
	}
	fmt.Println("func, outer:", x)

	f := func() string { return "outer" }
	{
		f := func() string { f = func() string { return "replaced" }; return "inner" }
		fmt.Println("func over func:", f())
	}
	fmt.Println("func over func, outer:", f())
}

func param(x int, y *int) (res int) {
	{
		x := run(func() { x = 11 })
		y := run(func() { *y = 12; y = nil })
		res := run(func() { res = 13 })
		fmt.Println("param:", x, y, res)
	}
	return x + res
}

// A clause declares its variable for itself alone; a sibling clause assigns the outer one.
func selects(ch chan string) (out string) {
	s := "outer"
	select {
	case s := <-ch:
		s += "!"
		out = s
	default:
		s = "default"
	}
	return out + "/" + s
}

func boxedSelects(ch chan string) string {
	s, ok := "outer", false
	p := &s
	select {
	case s, ok := <-ch:
		s = s + "!"
		return fmt.Sprint(s, ok)
	default:
		s, ok = "default", true
	}
	return fmt.Sprint(s, *p, ok)
}

var global = 1

func globals() {
	{
		global := run(func() { global = 5 })
		fmt.Println("global:", global)
	}
	fmt.Println("global, outer:", global)
}

func gen[T any](v, w T) (T, T) {
	{
		v := func() T { v = w; return v }()
		_ = v
	}
	return v, w
}

func set(s []int, i, v int) { s[i] = v }

// A header statement that is not a declaration assigns or passes the variables in scope there.
func headers() {
	s, i := []int{0, 0, 0}, 0
	x := 1
	{
		s, i := []int{10, 20, 30}, 2
		if s[i] = 5; s[i] == 5 {
			fmt.Println("if", s)
		}
		if set(s, i, 6); i == 2 {
			fmt.Println("if call", s)
		}
		if s[i]++; i == 2 {
			fmt.Println("if inc", s)
		}
		switch s[i] = 7; i {
		case 2:
			fmt.Println("switch", s)
		}
		switch set(s, i, 8); i {
		case 2:
			fmt.Println("switch call", s)
		}
		switch s[i]++; i {
		case 2:
			fmt.Println("switch inc", s)
		}
		for s[i] = 1; s[i] < 3; s[i]++ {
			fmt.Println("for", s)
		}
		for set(s, i, 1); s[i] < 3; s[i] += 1 {
			fmt.Println("for call", s)
		}
		for s[i]++; s[i] < 6; s[i]++ {
			fmt.Println("for inc", s)
		}
		switch s[i] = 4; v := any(s[i]).(type) {
		case int:
			fmt.Println("ts", s, v)
		}
		switch set(s, i, 9); v := any(s[i]).(type) {
		case int:
			fmt.Println("ts call", s, v)
		}
		switch i = 1; any(i).(type) {
		case int:
			fmt.Println("ts plain", i)
		}
		switch y := i + 1; any(y).(type) {
		case int:
			fmt.Println("ts define", y)
		}
		x := 7
		ch := make(chan int, 1)
		if ch <- x; true {
			fmt.Println("send", <-ch)
		}
	}
	fmt.Println(s, i, x)
}

func main() {
	forms()
	boxedForms()
	fmt.Println(errs())
	targets()
	funcs()
	y := 1
	fmt.Println(param(1, &y), y)
	ch := make(chan string, 2)
	fmt.Println(selects(ch))
	fmt.Println(boxedSelects(ch))
	ch <- "a"
	ch <- "b"
	fmt.Println(selects(ch))
	fmt.Println(boxedSelects(ch))
	globals()
	fmt.Println(gen("a", "b"))
	headers()
}

package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// `return x` assigns a named result before the function returns. A function literal that is called later, or a pointer to
// the result, sees the value returned.
type Conn struct{ Name string }

func (c *Conn) Close() { fmt.Println("close", c != nil) }

var cleanups []func()

func cleanup(f func()) { cleanups = append(cleanups, f) }

func open(name string) (c *Conn) {
	cleanup(func() { c.Close() })
	return &Conn{name}
}

func openErr(name string) (c *Conn, err error) {
	cleanup(func() { fmt.Println("open", c != nil, err) })
	if name == "" {
		return nil, errors.New("no name")
	}
	return dial(name)
}

func dial(name string) (*Conn, error) { return &Conn{name}, nil }

type counter struct{ get func() int }

func newCounter() (n int, c counter) {
	c.get = func() int { return n }
	return 5, c
}

func pointer() (n int, p *int) {
	p = &n
	return 7, p
}

func array() (a [3]int, s []int, get func() int) {
	s = a[:]
	get = func() int { return a[1] }
	return [3]int{1, 2, 3}, s, get
}

func oneArray(keep *func() int) (a [2]int) {
	*keep = func() int { return a[0] + a[1] }
	return [2]int{3, 4}
}

func swap(keep *func() string) (a, b string) {
	a, b = "a", "b"
	*keep = func() string { return a + b }
	return b, a
}

func shorter(keep *func() string) (s string, n int, err error) {
	*keep = func() string { return fmt.Sprint(s, n, err) }
	return strings.ToUpper("x"), len(s), nil
}

func goroutine(start, done chan bool) (sum int) {
	go func() {
		<-start
		fmt.Println("sum", sum)
		done <- true
	}()
	for i := range 4 {
		if i == 3 {
			return i * 10
		}
	}
	return -1
}

func generic[T any](v T, keep *func() T) (r T) {
	*keep = func() T { return r }
	return v
}

func inLiteral() {
	var show func()
	f := func() (r []int, ok bool) {
		show = func() { fmt.Println("literal", r, ok) }
		return []int{1, 2}, true
	}
	f()
	show()
}

func throughHelper(keep *func()) (n int) {
	print := func() { fmt.Println("helper", n) }
	*keep = func() { print() }
	return 9
}

func helperOnly() (n int, err error) {
	add := func(d int) { n += d }
	add(2)
	add(3)
	return n * 2, nil
}

func kept(old bool) (v string) {
	v = "old"
	cleanup(func() { fmt.Println("kept", v) })
	if old {
		return v
	}
	switch _, found := os.LookupEnv("NAMED_RESULT_READ_AFTER_RETURN"); {
	case found:
		return "found"
	default:
		return "new"
	}
}

func runCleanups() {
	for _, f := range cleanups {
		f()
	}
	cleanups = nil
}

func main() {
	open("db")
	openErr("")
	openErr("db")
	kept(true)
	kept(false)
	runCleanups()

	n, c := newCounter()
	n++
	fmt.Println("counter", n, c.get())

	m, p := pointer()
	*p += 1
	fmt.Println("pointer", m, *p)

	a, s, get := array()
	s[1] = 20
	fmt.Println("array", a, s, get())

	var sum func() int
	b := oneArray(&sum)
	b[0] = 100
	fmt.Println("one array", b, sum())

	var both func() string
	x, y := swap(&both)
	fmt.Println("swap", x, y, both())

	var all func() string
	fmt.Println(shorter(&all))
	fmt.Println(all())

	start, done := make(chan bool), make(chan bool)
	fmt.Println(goroutine(start, done))
	start <- true
	<-done

	var g func() string
	fmt.Println(generic("t", &g), g())

	inLiteral()

	var h func()
	throughHelper(&h)
	h()
	fmt.Println(helperOnly())
}

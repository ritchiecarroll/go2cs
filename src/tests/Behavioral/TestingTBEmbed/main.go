// A struct that embeds testing.TB, as ginkgo's and testify's helpers and most test doubles do. TB has an unexported method, private,
// so embedding it is the one way for another package to implement it.
package main

import (
	"TestingTBEmbed/lib"
	"fmt"
	"testing"
)

type fake struct {
	testing.TB
	failed int
}

func (f *fake) Errorf(format string, args ...any) {
	f.failed++
	fmt.Printf("fake: "+format+"\n", args...)
}
func (f *fake) Helper() {}

type logger struct{ lines []string }

func (l *logger) Logf(format string, args ...any) {
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

// both has Logf from logger, which hides nothing of TB's but that one: TB's own Logf is as deep, so both writes it out.
type both struct {
	testing.TB
	*logger
}

func (b both) Logf(format string, args ...any) { b.logger.Logf(format, args...) }
func (b both) Name() string                    { return "both" }

type base struct{ fake }
type viaPointer struct{ *fake }
type viaBoth struct {
	*both
	n int
}
type overFake fake
type generic[T any] struct {
	testing.TB
	v T
}

func (g generic[T]) Name() string { return fmt.Sprintf("generic %v", g.v) }

// testingT is what testify's helpers take.
type testingT interface {
	Errorf(format string, args ...any)
}

func check(t testing.TB, ok bool, what string) {
	t.Helper()
	if !ok {
		t.Errorf("%s failed", what)
	}
}
func equal(t testingT, a, b any) bool {
	if a != b {
		t.Errorf("%v != %v", a, b)
	}
	return a == b
}
func isTB(v any) bool { _, ok := v.(testing.TB); return ok }

var _ testing.TB = (*testing.T)(nil)

func main() {
	f := &fake{}
	check(f, true, "first")
	check(f, false, "second")
	check(&base{*f}, false, "base")
	p := viaPointer{f}
	check(p, false, "pointer")
	fmt.Println(f.failed, equal(f, 1, 1), equal(p, 1, 2), f.failed)

	b := both{f, &logger{}}
	var t testing.TB = b
	t.Logf("%d lines", 1)
	t = viaBoth{&b, 2}
	t.Logf("%d lines", 2)
	fmt.Println(t.Name(), b.lines)
	check(t, false, "both")

	o := (*overFake)(f)
	o.TB = f
	check(o, false, "defined")
	g := generic[int]{f, 7}
	fmt.Println(g.Name(), testing.TB(&g).Name())
	check(g, false, "generic")

	fmt.Println(isTB(f), isTB(*f), isTB(p), isTB(b), isTB(&testing.T{}), isTB(logger{}), isTB(struct{ testing.TB }{f}))
	_, isT := g.TB.(*testing.T)
	fmt.Println(isT, g.TB == testing.TB(f))

	r := lib.New(f)
	check(r, false, "lib")
	fmt.Println(r.Name(), r.Count(), lib.Run(r, "helper"))
	var w testing.TB = wrapped{r}
	fmt.Println(w.Name(), isTB(w))
	func() {
		defer func() { fmt.Println("nil TB:", recover() != nil) }()
		new(fake).Name()
	}()
	fmt.Println(f.failed)

	// Another package's interface that embeds TB, asked for a struct of this one that has TB's methods from a testing.T.
	for _, v := range []any{&testing.T{}, holdsT{&testing.T{}}, &holdsT{&testing.T{}}, &holdsTValue{}, f, r, wrapped{r}, 1} {
		ok, name := lib.Asks(v)
		fmt.Printf("%T %v %s\n", v, ok, name)
	}
}

type holdsT struct{ *testing.T }
type holdsTValue struct{ testing.T }

// wrapped embeds another package's struct that embeds TB.
type wrapped struct{ *lib.Recorder }

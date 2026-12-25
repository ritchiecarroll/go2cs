package main

import (
	"errors"
	"fmt"
	"iter"
)

type shape struct {
	b    bool
	n    int
	u    byte
	in   inner
	name string
}

type inner struct{ x, y int }

type speaker interface{ speak() string }

type small byte

func (s small) speak() string { return fmt.Sprint("small ", byte(s)) }
func (i inner) speak() string { return fmt.Sprint("inner ", i.x, i.y) }

type bag struct {
	items []any
	says  []speaker
}

var (
	text   string
	flag   bool
	num    int
	one    shape
	byKey  map[string]shape
	flags  map[string]bool
	array  [2]byte
	ptr    *shape
	held   any
	voice  speaker
	shapes []shape
	theBag bag
	pbag   *bag
	fn     func() int
	ch     chan byte
)

func reset() {
	text, flag, num = "abc", false, 1
	one = shape{b: false, n: 1, u: 1, in: inner{1, 2}, name: "old"}
	byKey = map[string]shape{"k": one}
	flags = map[string]bool{"k": false}
	array = [2]byte{1, 2}
	ptr = &shape{n: 1, u: 1, name: "oldptr"}
	held = byte(1)
	voice = small(1)
	shapes = []shape{{u: 1, name: "old"}}
	theBag = bag{items: []any{"oldbag"}}
	pbag = &bag{items: []any{"oldpbag"}}
	fn = func() int { return 1 }
	ch = make(chan byte, 4)
	ch <- 1
	ch <- 2
}

//go:noinline
func set() string {
	text, flag, num = "zyx", true, 9
	one = shape{b: true, n: 9, u: 9, in: inner{9, 8}, name: "new"}
	byKey["k"] = one
	flags["k"] = true
	array = [2]byte{9, 8}
	ptr = &shape{n: 9, u: 9, name: "newptr"}
	held = byte(9)
	voice = small(9)
	shapes = []shape{{u: 9, name: "new"}}
	theBag = bag{items: []any{"newbag"}}
	pbag = &bag{items: []any{"newpbag"}}
	fn = func() int { return 9 }
	return "set"
}

//go:noinline
func setNumber() int { set(); return 77 }

//go:noinline
func setSpeaker() speaker { set(); return small(200) }

//go:noinline
func setError() error { set(); return errors.New("set") }

//go:noinline
func arr() [2]byte { return array }

//go:noinline
func use(name string, values []any) { fmt.Println("use", name, values) }

func line(name string, values ...any) { fmt.Println(name, values); reset() }

type code byte

func (c code) Error() string { return fmt.Sprint("code ", byte(c)) }

type alias = []any

func places() {
	reset()

	// append as each kind of operand.
	var s []any
	s = append(s, text[0], set())
	line("assign", s)
	t := append([]any{}, flags["k"], set())
	line("define", t)
	var u []any = append([]any{}, byKey["k"].in, set())
	line("var", u)
	if got := append([]any{}, text[0], set()); len(got) == 2 {
		line("if init", got)
	}
	if len(append([]any{}, text[0], set())) == 2 {
		line("if condition", text)
	}
	for i, value := range append([]any{}, text[0], set()) {
		fmt.Println("range", i, value)
	}
	reset()
	switch got := append([]any{}, text[0], set()); len(got) {
	case 2:
		line("switch init", got)
	}
	switch len(append([]any{}, flags["k"], set())) {
	case 2:
		line("switch tag", flag)
	}
	lists := [][]any{append([]any{}, text[0], set()), append([]any{}, text[0], setNumber())}
	line("in a literal", lists)
	pair := struct{ a, b []any }{append([]any{}, text[0], set()), append([]any{}, text[0])}
	line("in a struct", pair.a, pair.b)
	byName := map[string][]any{"a": append([]any{}, text[0], set())}
	line("in a map", byName)
	sink := make(chan []any, 1)
	sink <- append([]any{}, text[0], set())
	line("sent", <-sink)
	func() {
		defer use("deferred", append([]any{}, text[0], set()))
		fmt.Println("before the defer runs", text)
	}()
	reset()
	done := make(chan bool)
	go func(values []any) { fmt.Println("go", values); done <- true }(append([]any{}, text[0], set()))
	<-done
	reset()
	use("argument", append([]any{}, flags["k"], set()))
	reset()
	fmt.Println("variadic", append([]any{}, text[0], set()), text[0], setNumber())
	reset()
	x, y := append([]any{}, text[0], set()), append([]any{}, text[1], setNumber())
	line("two", x, y)
	x, y = append([]any{}, text[0]), append([]any{}, text[1], set())
	line("two, one call", x, y)
	x = append(x[:0], x[0], set())
	line("its own element", x)
	s = []any{byte(5)}
	s = append(s, s[0], set())
	line("interface element", s)
	theBag.items = append(theBag.items, text[0], set())
	line("field", theBag.items)
	pbag.items = append(pbag.items, text[0], set())
	line("pointer field", pbag.items)
	theBag.says = append(theBag.says, small(text[0]), setSpeaker())
	fmt.Println("says", theBag.says[0].speak(), theBag.says[1].speak())
	reset()
	var al alias
	al = append(al, text[0], set())
	line("alias", al)
	p := &s
	*p = append((*p)[:0], text[0], set())
	line("through a pointer", s)
	s = append(s[:0], num > 0 && !flag, text[0] == 'a', set())
	line("logical", s)
}

func kinds() {
	reset()
	line("held interface", append([]any{}, held, set()))
	line("speaker to any", append([]any{}, voice, set()))
	line("speaker to speaker", len(append([]speaker{}, voice, setSpeaker())), voice.speak())
	line("pointer variable", append([]any{}, ptr.name, ptr == nil, set()))
	line("deref", append([]any{}, *ptr, set()))
	line("slice element", append([]any{}, shapes[0], shapes[0].u, set()))
	line("array call element", append([]any{}, arr()[0], set()))
	line("array element", append([]any{}, array[0], array, set()))
	line("receive", append([]any{}, <-ch, set(), <-ch))
	line("assertion", append([]any{}, held.(byte), set()))
	line("func value call", append([]any{}, fn(), set(), fn()))
	line("func compare", append([]any{}, fn == nil, set()))
	line("nil and constants", append([]any{}, nil, 1, "c", true, 'x', set()))
	line("typed constant", append([]any{}, byte(7), small(8), set()))
	line("address", len(append([]any{}, &one, &byKey, set())), one.name)
	line("literal", append([]any{}, inner{num, num}, [1]byte{text[0]}, set()))
	line("address of a literal", *(append([]any{}, &inner{num, num}, set())[0].(*inner)))
	line("len", append([]any{}, len(text), len(byKey), text[0] > 'm', set()))
	line("string of a byte", append([]any{}, string(text[0]), string(text[:1]), set()))
	local := "abc"
	change := func() string { local = "zyx"; return "changed" }
	line("captured local", append([]any{}, local[0], change()))
	plain := "abc"
	line("plain local", append([]any{}, plain[0], set()))
	var errs []error
	errs = append(errs, code(array[1]), nil, setError())
	line("errors", errs)
	line("shift", append([]any{}, byte(1)<<num, 1<<num, set()))
	line("map of maps", append([]any{}, map[string]map[string]bool{"a": flags}["a"]["k"], set()))
	line("method result", append([]any{}, small(array[0]).speak(), small(array[0]), set()))
	line("three calls", append([]any{}, text[0], set(), flags["k"], setNumber(), array[0]+1, setNumber()))
}

func boxes[T any](m map[string]T, f func() string) []any { return append([]any{}, m["k"], f()) }

type wrap[T any] struct{ t T }

func boxesWrap[T any](m map[string]wrap[T], f func() string) []any {
	return append([]any{}, m["k"], f())
}

func pairOf[T any](m map[string]T, f func() string) (any, any) {
	return func() (any, any) { return m["k"], f() }()
}

func generics() {
	reset()
	line("type parameter boxed", boxes(flags, set))
	wrapped := map[string]wrap[bool]{"k": {false}}
	line("struct of a type parameter", boxesWrap(wrapped, func() string { wrapped["k"] = wrap[bool]{true}; return "set" }))
	a, b := pairOf(flags, set)
	line("literal in a generic", a, b)
}

func seq(yield func(int) bool) {
	for i := 0; i < 2; i++ {
		if !yield(i) {
			return
		}
	}
}

func pairs() iter.Seq2[any, any] {
	return func(yield func(any, any) bool) { yield(text[0], set()) }
}

type picker func() (any, any)

func call(pick func() (any, any)) (any, any) { return pick() }

func overRange() (any, any) {
	for range seq {
		return text[0], set()
	}
	return nil, nil
}

func literalOverRange() (byte, string) {
	a, b := func() (any, any) {
		for range seq {
			return text[0], set()
		}
		return nil, nil
	}()
	line("range over func in a literal", a, b)
	c, d := func() (any, any) {
		for i := range 2 {
			if i == 0 {
				return flags["k"], set()
			}
		}
		return nil, nil
	}()
	line("range over int in a literal", c, d)
	return text[0], set()
}

func literalInRange() (any, any) {
	for range seq {
		a, b := func() (byte, string) { return text[0], set() }()
		line("literal in a range over func", a, b)
	}
	return text[0], set()
}

var table = map[string]func() (any, any){
	"k": func() (any, any) { return text[0], set() },
}

var list = []picker{func() (any, any) { return flags["k"], set() }}

func literals() {
	reset()
	a, b := overRange()
	line("range over func", a, b)
	c, d := literalOverRange()
	line("of the function", c, d)
	a, b = literalInRange()
	line("of the function, two", a, b)
	a, b = call(func() (any, any) { return text[0], set() })
	line("callback", a, b)
	var pick picker = func() (any, any) { return byKey["k"].b, set() }
	a, b = pick()
	line("named func type", a, b)
	a, b = table["k"]()
	line("map of funcs", a, b)
	a, b = list[0]()
	line("slice of funcs", a, b)
	for x, y := range pairs() {
		line("yielded", x, y)
	}
	a, b = func() (any, any) {
		switch {
		case num == 1:
			if !flag {
				return text[0], set()
			}
		}
		return nil, nil
	}()
	line("in a switch", a, b)
	a, b = func() (any, any) {
		select {
		case v := <-ch:
			return v + array[0], set()
		}
	}()
	line("in a select", a, b)
	e, f, g := func() (any, speaker, error) { return text[0], small(array[0]), setError() }()
	line("three kinds", e, f.speak(), g)
	h, i := func() (any, int) { return fn, setNumber() }()
	line("func result", h.(func() int)(), i)
	j, k := func() (any, any) { return ptr, set() }()
	line("pointer result", j.(*shape).name, k)
	l, m := func() (any, any) { return *ptr, set() }()
	line("deref result", l.(shape).name, m)
	n, o := func() (any, any) { return held, set() }()
	line("interface result", n, o)
	q, r := func() (speaker, any) { return voice, set() }()
	line("speaker result", q.speak(), r)
	a, b = func() (any, any) { return func() (any, any) { return text[0], set() }() }()
	line("a call's results", a, b)
	a, b = func() (any, any) { return text[0], func() any { return set() }() }()
	line("a literal's call", a, b)
	w, z := func() (x, y any) {
		x, y = text[1], "y"
		return text[0], set()
	}()
	line("named", w, z)
	var once func(n int) (any, any)
	once = func(n int) (any, any) {
		if n == 0 {
			return text[0], set()
		}
		return once(n - 1)
	}
	a, b = once(2)
	line("recursive", a, b)
	a, b = shape{}.method()
	line("method", a, b)
}

func (s shape) method() (bool, string) {
	a, b := func() (any, any) { return s.b || flags["k"], set() }()
	line("in a value method", a, b)
	return flags["k"], set()
}

func main() {
	places()
	kinds()
	generics()
	literals()
}

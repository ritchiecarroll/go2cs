package main

import (
	"fmt"

	"example.com/x5/builtin"
	"example.com/x5/source"
)

type encoder interface{ Encode(string) string }

var encs = map[string]encoder{}

func init() { encs["json"] = &builtin.Json{} }

func deferred(n int) (printed any) {
	defer func() any {
		if r := recover(); r != nil {
			fmt.Println("recovered", r)
			return 1
		}
		return printed
	}()
	if n > 1 {
		panic("two")
	}
	printed = n
	return printed
}

func pick(source *source.Source, all []*source_) string {
	if source == nil {
		for _, a := range all {
			if a.s != nil {
				source = a.s
			}
		}
	}
	if source == nil {
		return "none"
	}
	return source.Body
}

type source_ struct{ s *source.Source }

func secure(source ...*source.Conf) func(o *int) error {
	return func(o *int) error {
		if len(source) > 1 {
			return fmt.Errorf("many")
		}
		if len(source) == 1 {
			*o = source[0].N
		}
		return nil
	}
}

func has[T string | []rune](r rune, s T) bool {
	for _, c := range []rune(s) {
		if c == r {
			return true
		}
	}
	return false
}

func two() (int, string) { return 3, "x" }

func more() {
	done := make(chan int, 4)
	go func() error { done <- 1; return nil }()
	fmt.Println(<-done)
	go func() (int, error) { done <- 2; return 1, nil }()
	fmt.Println(<-done)
	go func(n int) error { done <- n; return nil }(3)
	fmt.Println(<-done)
	defer func(n int) error { fmt.Println("d", n); return nil }(4)
	defer func() error { fmt.Println("nil only"); return nil }()
	defer func() (a int, err error) { fmt.Println("named"); a = 1; return }()
	defer func(n int, s string) error { fmt.Println("spread", n, s); return nil }(two())
	defer (func() int { fmt.Println("paren"); return 1 })()
}

type walker struct {
	source *source.Source
	next   *walker
}

func (source *walker) last(n int) string {
	for source.next != nil {
		source = source.next
	}
	return fmt.Sprint(source.source.Body, n)
}

func alias(source *source.Source, n int) (string, int) {
	source, m := next(source), n+1
	return source.Body, m
}

func next(s *source.Source) *source.Source { return &source.Source{Body: s.Body + "+"} }

func main() {
	more()
	w := &walker{&source.Source{Body: "1"}, &walker{&source.Source{Body: "2"}, nil}}
	fmt.Println(w.last(5))
	fmt.Println(alias(&source.Source{Body: "q"}, 1))
	fmt.Println(encs["json"].Encode("a"))
	fmt.Println(deferred(1), deferred(2))
	fmt.Println(pick(nil, nil), pick(nil, []*source_{{nil}, {&source.Source{Body: "b"}}}))
	var n int
	fmt.Println(secure()(&n), secure(&source.Conf{N: 4})(&n), n, secure(nil, nil)(&n))
	fmt.Println(has('é', "héy"), has('x', []rune("héy")))
}

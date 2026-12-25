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

func main() {
	fmt.Println(encs["json"].Encode("a"))
	fmt.Println(deferred(1), deferred(2))
	fmt.Println(pick(nil, nil), pick(nil, []*source_{{nil}, {&source.Source{Body: "b"}}}))
	var n int
	fmt.Println(secure()(&n), secure(&source.Conf{N: 4})(&n), n, secure(nil, nil)(&n))
	fmt.Println(has('é', "héy"), has('x', []rune("héy")))
}

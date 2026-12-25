package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

// A value of a wider interface goes into a struct field of a narrower one. Go converts it wherever it is written: by
// position, by name, in an embedded field, or in a literal inside a slice or map.

type counter struct{ n int }

func (c *counter) Set(n int)  { c.n = n }
func (c *counter) Value() int { return c.n }

type setter interface {
	Set(int)
	Value() int
}

type valuer interface{ Value() int }

type one struct{ v valuer }

type two struct {
	name string
	v    valuer
}

type embeds struct{ valuer }

type plain struct{ v interface{ Value() int } }

type generic[T any] struct {
	item T
	v    valuer
}

type source struct {
	r   io.Reader
	err error
}

type timeout interface {
	error
	Timeout() bool
}

type late struct{}

func (late) Error() string { return "too late" }
func (late) Timeout() bool { return true }

func wide(n int) setter { return &counter{n} }

func none() setter { return nil }

func main() {
	w := wide(1)
	a := one{w}
	b := &one{wide(2)}
	c := two{"c", wide(3)}
	d := embeds{w}
	e := plain{w}
	f := generic[string]{"f", wide(4)}

	w.Set(10)
	fmt.Println(a.v.Value(), b.v.Value(), c.name, c.v.Value(), d.Value(), e.v.Value(), f.item, f.v.Value())

	list := []one{{wide(5)}, {w}}
	table := map[string]*two{"x": {"y", wide(6)}}
	fmt.Println(list[0].v.Value(), list[1].v.Value(), table["x"].v.Value())

	var i interface {
		Value() int
		Set(int)
	} = w
	fmt.Println(one{i}.v.Value(), one{none()}.v == nil, a == one{w}, *b == one{w})

	if s, ok := a.v.(setter); ok {
		s.Set(11)
	}

	switch v := a.v.(type) {
	case *counter:
		fmt.Println("counter", v.n)
	default:
		fmt.Println("other")
	}

	var t timeout = late{}
	var rs io.ReadSeeker = strings.NewReader("text")
	s := source{rs, t}
	text, err := io.ReadAll(s.r)
	fmt.Println(string(text), err, s.err, errors.Is(s.err, late{}))
}

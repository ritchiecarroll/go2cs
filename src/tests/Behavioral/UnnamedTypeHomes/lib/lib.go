// Package lib writes the unnamed types first.
package lib

import (
	"io"
	"sync/atomic"
)

type Point struct{ X, Y int }

type Num = int

type hidden struct{ n int }

// Face has a method that writes an unnamed struct out.
type Face interface{ Get() struct{ A int } }

type P struct{ N int }

func (p P) Get() struct{ A int } { return struct{ A int }{p.N} }

// Add takes an unnamed struct that nothing else here writes.
func (p P) Add(by struct{ By int }) int { return p.N + by.By }

func Values() []any {
	x := struct{ X int }{1}
	tagged := struct {
		X int `json:"x"`
	}{2}
	nested := &struct{ In struct{ Y []byte } }{}
	nested.In.Y = []byte("in")
	var closer interface{ Close() error }
	count := func(rows ...struct{ X int }) (n int) { return len(rows) }
	return []any{
		&x, []struct{ X int }{{1}, {2}}, map[string]struct{ X int }{"a": {3}}, make(chan struct{ X int }, 1),
		[2]struct{ X int }{}, &tagged, nested, &struct{ Point }{Point{4, 5}}, &struct{ Num }{6}, &struct{ *atomic.Int32 }{},
		[]interface{ Close() error }{nil}, &closer, count, &struct{ A [2]int }{[2]int{7, 8}},
		struct{ X any }{"any"}, []struct{ R io.Reader }{{}}, []struct{ F func(n int) error }{{}},
	}
}

// Unshared holds what no other package can write.
func Unshared() []any {
	type Local struct{ X int }
	return []any{&struct{ x int }{1}, []struct{ H hidden }{{}}, &struct{ L Local }{}}
}

func Rows(rows []struct{ X int }) int { return len(rows) }

func Of[T any](v T) any { return &struct{ V T }{v} }

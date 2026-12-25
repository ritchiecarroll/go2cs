// Package words returns unexported aliases from exported functions.
package words

import "fmt"

type word = string
type list = []word
type Point struct{ X, Y int }

func (p Point) String() string { return fmt.Sprint("(", p.X, ",", p.Y, ")") }

type point = Point
type hidden struct{ n int }

func (h hidden) N() int { return h.n }

type h = hidden
type Pair[A, B any] struct {
	First  A
	Second B
}
type pair[T any] = Pair[T, word]
type table = map[word]point
type action = func(word) word
type ptr = *Point
type queue = chan word
type grid = [2][2]point

func Name(n int) word           { return [...]word{"zero", "one", "many"}[min(n, 2)] }
func Names() list               { return list{"a", "b"} }
func Origin() point             { return point{} }
func At(x, y int) ptr           { return &point{X: x, Y: y} }
func Hidden(n int) h            { return h{n} }
func Both[T any](v T) pair[T]   { return pair[T]{v, "w"} }
func Table() table              { return table{"o": {}, "p": {1, 2}} }
func Upper() action             { return func(w word) word { return w + "!" } }
func Queue() queue              { q := make(queue, 2); q <- "q1"; q <- "q2"; close(q); return q }
func Grid() grid                { return grid{{{1, 1}, {1, 2}}, {{2, 1}, {2, 2}}} }
func Two() (word, point, error) { return "two", point{2, 2}, nil }

package main

import "fmt"

type Label struct{ L string }

func (l *Label) Set(s string) { l.L = s }
func (l *Label) ID() string   { return l.L }

type Agent interface{ ID() string }

// A method constraint, not the pointer idiom: Count calls T's ID.
type Funcs[T Agent] struct{ Items []T }

func (f Funcs[T]) Count() int {
	n := 0
	for _, it := range f.Items {
		if it.ID() != "" {
			n++
		}
	}
	return n
}

type Setter[T any] interface {
	*T
	Set(string)
}

// The pointer idiom beside a method constraint.
type Mix[T any, PT Setter[T], U Agent] struct {
	v T
	u U
}

func (m *Mix[T, PT, U]) Put(s string) string {
	PT(&m.v).Set(s)
	return m.u.ID()
}

func main() {
	var m Mix[Label, *Label, *Label]
	m.u = &Label{L: "u"}
	fmt.Printf("%T %s\n", m, m.Put("z"))
	fs := Funcs[*Label]{Items: []*Label{{L: "a"}}}
	fmt.Printf("%T %d\n", fs, fs.Count())
}

package lib

import "fmt"

// Stream is a generic type whose parameters have the names of C# keywords.
type Stream[in, out any] struct {
	Map  func(in) out
	in   []in
	Last out
}

func New[in, out any](f func(in) out, start ...in) *Stream[in, out] {
	return &Stream[in, out]{Map: f, in: start}
}

func (s *Stream[in, out]) Push(v in) *Stream[in, out] { s.in = append(s.in, v); return s }

func (s *Stream[in, out]) All() []out {
	var r []out
	for _, in := range s.in {
		s.Last = s.Map(in)
		r = append(r, s.Last)
	}
	return r
}

func (s Stream[in, out]) String() string { return fmt.Sprintf("%d%+v", len(s.in), s.in) }

type Eventer[event any] interface{ Fire(event) event }

type Setter[object any] interface {
	*object
	Set(string)
}

func Build[object any, ref Setter[object]](s string) (o object) { ref(&o).Set(s); return }

func Fire[event any, E Eventer[event]](e E, v event) event { return e.Fire(v) }

type Num[operator ~int | ~float64] struct{ Sum operator }

func (n *Num[operator]) Add(v operator) { n.Sum += v }

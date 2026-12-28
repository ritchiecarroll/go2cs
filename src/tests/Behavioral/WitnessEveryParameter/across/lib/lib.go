package lib

import "WitnessEveryParameter/across/low"

func Count[T any, PT interface {
	*T
	Next() PT
}](p PT) (n int) {
	for ; p != nil; p = p.Next() {
		n++
	}
	return
}

func Chain[T any, PT low.Linked[T, PT]](n int) PT {
	var head PT
	for range n {
		head = PT(new(T)).Link(head)
	}
	return head
}

type Stack[T any, PT low.Linked[T, PT]] struct{ top PT }

func (s *Stack[T, PT]) Push(p PT)   { s.top = p.Link(s.top) }
func (s *Stack[T, PT]) Pop() (p PT) { p = s.top; s.top = s.top.Next(); return }
func (s Stack[T, PT]) Len() int     { return Count[T, PT](s.top) }
func (s Stack[T, PT]) Walk(f func(PT)) {
	for p := s.top; p != nil; p = p.Next() {
		f(p)
	}
}

func Last[T any, PT interface {
	*T
	Next() PT
}](p PT) PT {
	next := p.Next
	if q := next(); q != nil {
		return Last[T, PT](q)
	}
	return p
}

package main

import (
	"fmt"
	"reflect"
)

// Each type here has the name of a member that go2cs writes into the C# type of a defined slice or array. A C# member may
// not have the name of its type.

type grid [4]int

// view is defined over a named array.
type view grid

func (v *view) set(i, n int) { v[i] = n }
func (v view) sum() (n int) {
	for _, x := range v {
		n += x
	}
	return
}

// materializeValue is defined over an array.
type materializeValue [3]string

func (m *materializeValue) set(i int, s string) { m[i] = s }

// m_value is defined over a slice.
type m_value []int

func (m *m_value) add(n int) { *m = append(*m, n) }
func (m m_value) len() int   { return len(m) }

type holder struct {
	view    view
	m_value m_value
	names   materializeValue
}

func main() {
	var v view
	v.set(1, 7)
	w := v
	w[2] = 5
	fmt.Println(v, w, v.sum(), w.sum(), len(w), w[1:3], grid(w), v == w)
	fmt.Printf("%T %v\n", v, reflect.TypeOf(v).Name())

	var m materializeValue
	m.set(0, "a")
	n := m
	n.set(1, "b")
	fmt.Printf("%T %q %q\n", m, m, n[:2])

	var s m_value
	s.add(3)
	s.add(4)
	fmt.Printf("%T %v %d %v %s\n", s, s, s.len(), []int(s)[1:], reflect.TypeOf(s).Name())

	h := holder{v, s, n}
	h.view.set(0, 9)
	h.m_value.add(5)
	h.names.set(2, "c")
	fmt.Printf("%+v\n", h)
	fmt.Println(v, len(s), n, reflect.TypeOf(h).Field(1).Name)

	m_value, view := h.m_value, &h.view
	view.set(3, 8)
	fmt.Println(m_value, *view, h.view)
}

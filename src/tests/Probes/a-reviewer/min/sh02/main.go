// Methods and func-typed fields named like builtins.
package main

import "fmt"

type M struct{ v int }

func (m M) new() M         { m.v++; return m }
func (m M) append(v int) M { m.v += v; return m }
func (m M) error() string  { return "method error" }
func (m M) nil() bool      { return m.v == 0 }
func (m M) true() bool     { return false }
func (m M) string() string { return fmt.Sprint("M", m.v) }
func (m M) len() int       { return m.v * 10 }
func (m *M) delete()       { m.v = 0 }
func (m M) make() []int    { return make([]int, m.v) }

type T struct{ append, copy, delete func() string }

type I interface {
	len() int
	new() M
}

func main() {
	t := T{append: func() string { return "a" }, copy: func() string { return "c" }, delete: func() string { return "d" }}
	m := M{2}
	var i I = m
	f := m.len
	g := M.new
	r := fmt.Sprint(M{1}.new().v, M{1}.append(5).v, M{}.error(), M{}.nil(), M{}.true(), M{3}.string(), m.len(), len(m.make()), i.len(), i.new().v, f(), g(m).v)
	m.delete()
	fmt.Println(r, m.v, t.append()+t.copy()+t.delete())
}

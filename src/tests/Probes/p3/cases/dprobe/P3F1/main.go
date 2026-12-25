// Deferred calls on the receiver of a method: what is read at the defer statement and what at the return.
package main

import "fmt"

type closer interface{ Close() error }

type conn struct{ id string }

func (c *conn) Close() error { fmt.Println("  close", c.id); return nil }
func (c *conn) Touch()       {}

type val struct{ id string }

func (v val) Show()   { fmt.Println("  show", v.id) }
func (v *val) PShow() { fmt.Println("  pshow", v.id) }

type tab map[string]int

func (t tab) Dump() { fmt.Println("  dump", len(t)) }

type list []int

func (l list) Dump() { fmt.Println("  ldump", len(l)) }

type emb struct{ id string }

func (e *emb) Done()  { fmt.Println("  done", e.id) }
func (e *emb) Touch() {}

type srv struct {
	*emb
	id string
	c  closer
	p  *conn
	v  val
	pv *val
	fn func()
	t  tab
	l  list
}

func (s srv) show()   { fmt.Println("  srv", s.id) }
func (s *srv) touch() {}

func (s *srv) ifaceField() {
	fmt.Println("  have", s.c != nil)
	defer s.c.Close()
	s.c = &conn{"new"}
}

func (s *srv) ptrField() {
	s.p.Touch()
	defer s.p.Close()
	s.p = &conn{"new"}
}

func (s *srv) valField() {
	s.v.Show()
	defer s.v.Show()
	s.v.id = "new"
}

func (s *srv) valFieldWhole() {
	s.v.Show()
	defer s.v.Show()
	s.v = val{"new"}
}

func (s *srv) valFieldPtrMethod() {
	s.v.PShow()
	defer s.v.PShow()
	s.v.id = "new"
}

func (s *srv) selfVal() {
	s.touch()
	defer s.show()
	s.id = "new"
}

func (s srv) selfValRecv() {
	s.show()
	defer s.show()
	s.id = "new"
}

func (s *srv) fnField() {
	s.fn()
	defer s.fn()
	s.fn = func() { fmt.Println("  fn new") }
}

func (s *srv) embPtr() {
	s.Touch()
	defer s.Done()
	s.emb = &emb{"new"}
}

func (s *srv) mapField() {
	s.t.Dump()
	defer s.t.Dump()
	s.t = tab{"a": 1, "b": 2}
}

func (s *srv) sliceField() {
	s.l.Dump()
	defer s.l.Dump()
	s.l = append(s.l, 1, 2, 3)
}

func (s *srv) ptrFieldValMethod() {
	s.pv.Show()
	defer s.pv.Show()
	s.pv.id = "new"
}

func (s *srv) ptrFieldValMethodSwap() {
	s.pv.Show()
	defer s.pv.Show()
	s.pv = &val{"new"}
}

func (s *srv) nilPtrValMethod() {
	fmt.Println("  nil", s.pv == nil)
	defer s.pv.Show()
	fmt.Println("  body ran")
}

func (s *srv) two() {
	s.p.Touch()
	s.v.Show()
	defer s.p.Close()
	defer s.v.Show()
	s.p = &conn{"new"}
	s.v.id = "new2"
}

type box[T closer] struct{ c T }

func (b *box[T]) run(n T) {
	fmt.Println("  box")
	_ = b.c
	defer b.c.Close()
	b.c = n
}

func fresh() *srv {
	return &srv{emb: &emb{"old"}, id: "old", c: &conn{"old"}, p: &conn{"old"}, v: val{"old"}, pv: &val{"old"},
		fn: func() { fmt.Println("  fn old") }, t: tab{"a": 1}, l: list{1}}
}

func run(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panicked:", r)
		} else {
			fmt.Println(name, "returned")
		}
	}()
	f()
}

func main() {
	run("interface field", func() { fresh().ifaceField() })
	run("pointer field", func() { fresh().ptrField() })
	run("value field", func() { fresh().valField() })
	run("value field replaced", func() { fresh().valFieldWhole() })
	run("value field, pointer method", func() { fresh().valFieldPtrMethod() })
	run("receiver, value method", func() { fresh().selfVal() })
	run("value receiver, value method", func() { fresh().selfValRecv() })
	run("func field", func() { fresh().fnField() })
	run("embedded pointer", func() { fresh().embPtr() })
	run("map field", func() { fresh().mapField() })
	run("slice field", func() { fresh().sliceField() })
	run("pointer field, value method", func() { fresh().ptrFieldValMethod() })
	run("pointer field replaced, value method", func() { fresh().ptrFieldValMethodSwap() })
	run("nil pointer field, value method", func() { s := fresh(); s.pv = nil; s.nilPtrValMethod() })
	run("two", func() { fresh().two() })
	run("type parameter field, pointer", func() { (&box[*conn]{&conn{"old"}}).run(&conn{"new"}) })
	run("type parameter field, interface", func() { (&box[closer]{&conn{"old"}}).run(&conn{"new"}) })
}

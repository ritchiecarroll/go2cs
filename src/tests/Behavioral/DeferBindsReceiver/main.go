// DeferBindsReceiver guards when a deferred call reads its receiver. Go reads it at the defer statement:
// the pointer a field holds, a copy of the value a value method takes, the func a field holds. A method
// that defers a call on its own receiver can have the call written straight into its finally block, which
// runs at the return, so only a receiver whose address cannot change may take that form.
package main

import "fmt"

// latch is a mutex's shape without its rules.
type latch struct{ held bool }

func (l *latch) Lock()   { l.held = true }
func (l *latch) Unlock() { fmt.Println("    unlock", l.held); l.held = false }

type conn struct{ id string }

func (c *conn) Touch()     {}
func (c *conn) Close()     { fmt.Println("    close", c.id) }
func (c conn) Show()       { fmt.Println("    show", c.id) }
func (c *conn) Shut() bool { fmt.Println("    shut", c.id); return true }

type tags map[string]int

func (t tags) Touch()  {}
func (t tags) Print()  { fmt.Println("    tags", len(t), t["a"]) }
func (t *tags) Count() { fmt.Println("    count", len(*t)) }

type list []string

func (l list) Touch() {}
func (l list) Print() { fmt.Println("    list", len(l), l) }

type embedded struct{ conn }

type server struct {
	id string
	p  *conn
	v  conn
	pv *conn
	fn func()
	m  tags
	l  list
	in embedded
	mu latch
}

func (s *server) touch()   {}
func (s server) show()     { fmt.Println("    server", s.id) }
func (s *server) current() { fmt.Println("    current", s.id) }

// The receiver is a pointer field: Go closes the connection the field held at the defer.
func (s *server) pointerField() {
	s.p.Touch()
	defer s.p.Close()
	s.p = &conn{"new"}
}

func (s *server) pointerFieldResult() {
	s.p.Touch()
	defer s.p.Shut()
	s.p = &conn{"new"}
}

// A value method takes a copy of the receiver at the defer.
func (s *server) valueField() {
	s.v.Touch()
	defer s.v.Show()
	s.v.id = "new"
}

func (s *server) valueReceiver() {
	s.touch()
	defer s.show()
	s.id = "new"
}

func (s *server) valueThroughPointer() {
	s.pv.Touch()
	defer s.pv.Show()
	s.pv.id = "new"
}

func (s *server) valueReplaced() {
	s.pv.Touch()
	defer s.pv.Show()
	s.pv = &conn{"new"}
}

// A nil pointer panics at the defer, so the body after it does not run.
func (s *server) nilPointer() {
	s.pv.Touch()
	defer s.pv.Show()
	fmt.Println("    body ran")
}

func (s *server) funcField() {
	s.fn()
	defer s.fn()
	s.fn = func() { fmt.Println("    new func") }
}

func (s *server) mapField() {
	s.m.Touch()
	defer s.m.Print()
	s.m = tags{"a": 9, "b": 2}
}

func (s *server) sliceField() {
	s.l.Touch()
	defer s.l.Print()
	s.l = append(s.l, "new")
}

func (s *server) structInStruct() {
	s.in.Touch()
	defer s.in.Show()
	s.in.id = "new"
}

type wrapper struct {
	*conn
	n int
}

// Promoted through an embedded pointer.
func (w *wrapper) promoted() {
	w.Touch()
	defer w.Close()
	w.conn = &conn{"new"}
}

func (w *wrapper) promotedValue() {
	w.Touch()
	defer w.Show()
	w.conn.id = "new"
}

type holder struct{ w wrapper }

func (h *holder) deep() {
	h.w.Touch()
	defer h.w.Close()
	h.w.conn = &conn{"new"}
}

// Two defers, one of each kind: the order stays last in, first out.
func (s *server) both() {
	s.mu.Lock()
	defer s.mu.Unlock()
	defer s.current()
	defer s.p.Close()
	s.id = "both new"
	s.p = &conn{"new"}
}

func (s *server) conditional(on bool) {
	s.p.Touch()
	if on {
		defer s.p.Close()
	}
	s.p = &conn{"new"}
}

// A local with the receiver's name is not the receiver.
func (s *server) shadowed(other *server) {
	s.touch()
	{
		var s = other
		defer s.current()
	}
	s.id = "outer new"
}

// The receivers Go reaches by an address that cannot change keep reading the field at the return.
func (s *server) fixed() {
	s.v.Touch()
	defer s.v.Close()
	s.in.Touch()
	defer s.in.Close()
	s.m.Touch()
	defer s.m.Count()
	defer s.current()
	s.id, s.v.id, s.in.id, s.m = "new", "new", "new", tags{"x": 1, "y": 2, "z": 3}
}

type closer interface {
	Close()
	Pass(gate, done chan bool)
}

func (c *conn) Pass(gate, done chan bool) { <-gate; fmt.Println("    pass", c.id); done <- true }

// A deferred call on a field of a type parameter's type.
type box[T closer] struct {
	c T
}

func (b *box[T]) use(next T) {
	b.c.Close()
	defer b.c.Close()
	b.c = next
}

func (b *box[T]) spawn(next T, done chan bool) {
	gate := make(chan bool)
	go b.c.Pass(gate, done)
	b.c = next
	gate <- true
	<-done
}

type common struct{ v conn }

type sharing struct{ *common }

// The field itself is reached through the embedded pointer.
func (s *sharing) promotedField() {
	s.v.Touch()
	defer s.v.Close()
	s.common = &common{conn{"new"}}
}

type recoverer interface{ Recover() }

type guard struct{ name string }

func (g guard) Recover() { fmt.Println("    recovered by", g.name, recover()) }

type wrap struct{ recoverer }

// Recover is promoted from an embedded interface: it is still the deferred function.
func embeddedRecover() {
	w := wrap{guard{"local"}}
	defer w.Recover()
	panic("p1")
}

type nested struct{ w *wrap }

func (n *nested) fieldRecover() {
	defer n.w.Recover()
	n.w = nil
	panic("p2")
}

func newServer() *server {
	return &server{id: "s", p: &conn{"old"}, v: conn{"old"}, pv: &conn{"old"}, fn: func() { fmt.Println("    old func") },
		m: tags{"a": 1}, l: list{"old"}, in: embedded{conn{"old"}}}
}

func run(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("    panic:", r)
		}
	}()
	fmt.Println(name)
	f()
}

func main() {
	run("pointer field", func() { newServer().pointerField() })
	run("pointer field, result", func() { newServer().pointerFieldResult() })
	run("value field", func() { newServer().valueField() })
	run("value receiver", func() { newServer().valueReceiver() })
	run("value through pointer", func() { newServer().valueThroughPointer() })
	run("value replaced", func() { newServer().valueReplaced() })
	run("nil pointer", func() { s := newServer(); s.pv = nil; s.nilPointer() })
	run("func field", func() { newServer().funcField() })
	run("map field", func() { newServer().mapField() })
	run("slice field", func() { newServer().sliceField() })
	run("struct in struct", func() { newServer().structInStruct() })
	run("promoted", func() { (&wrapper{conn: &conn{"old"}}).promoted() })
	run("promoted value", func() { (&wrapper{conn: &conn{"old"}}).promotedValue() })
	run("deep", func() { (&holder{wrapper{conn: &conn{"old"}}}).deep() })
	run("both", func() { newServer().both() })
	run("conditional", func() { newServer().conditional(true); newServer().conditional(false) })
	run("shadowed", func() { newServer().shadowed(&server{id: "inner"}) })
	run("fixed", func() { newServer().fixed() })
	run("type parameter", func() { (&box[*conn]{c: &conn{"old"}}).use(&conn{"new"}) })
	run("type parameter, go", func() { (&box[*conn]{c: &conn{"old"}}).spawn(&conn{"new"}, make(chan bool)) })
	run("promoted field", func() { (&sharing{&common{conn{"old"}}}).promotedField() })
	run("embedded recover", embeddedRecover)
	run("field recover", func() { (&nested{&wrap{guard{"field"}}}).fieldRecover() })
	run("calls in the receiver", nestedReceiverCalls)
}

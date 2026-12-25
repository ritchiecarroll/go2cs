// Review probe library: sealed interfaces of several shapes and the types that meet them.
package lib

import (
	"errors"
	"fmt"
	"strconv"
)

type hidden struct{ n int }

type Level int

type Hide interface {
	hide(h hidden) hidden
	Name() string
}

type Tagged interface {
	tag(prefix string, n ...int) (string, error)
}

type Node interface {
	fmt.Stringer
	node()
}

type Sized interface{ size() Level }

type Both interface {
	Tagged
	Sized
}

type Fn interface{ run(f func(int) int) int }

type Ptr interface {
	self() *V
	set(name string)
}

type V struct{ N string }

func (v V) hide(h hidden) hidden { return hidden{h.n + len(v.N)} }
func (v V) Name() string         { return "name " + v.N }
func (v V) tag(prefix string, n ...int) (string, error) {
	if len(n) == 0 {
		return prefix + v.N, errors.New("no numbers")
	}
	return prefix + v.N + strconv.Itoa(len(n)), nil
}
func (v V) String() string          { return "V(" + v.N + ")" }
func (v V) node()                   {}
func (v V) size() Level             { return Level(len(v.N)) }
func (v V) run(f func(int) int) int { return f(len(v.N)) }

type P struct{ Count int }

func (p *P) size() Level { p.Count++; return Level(p.Count) }
func (p *P) self() *V    { return &V{N: strconv.Itoa(p.Count)} }
func (p *P) set(name string) {
	p.Count += len(name)
}

// Ask reports each sealed interface value meets, with what its methods answer.
func Ask(value any) string {
	out := ""
	if h, ok := value.(Hide); ok {
		out += " hide=" + strconv.Itoa(h.hide(hidden{1}).n) + "," + h.Name()
	}
	if t, ok := value.(Tagged); ok {
		a, errA := t.tag("a")
		b, errB := t.tag("b", 1, 2)
		out += " tag=" + a + "," + fmt.Sprint(errA) + "," + b + "," + fmt.Sprint(errB)
	}
	if n, ok := value.(Node); ok {
		n.node()
		out += " node=" + n.String()
	}
	if s, ok := value.(Sized); ok {
		out += " size=" + strconv.Itoa(int(s.size()))
	}
	if b, ok := value.(Both); ok {
		out += " both=" + strconv.Itoa(int(b.size()))
	}
	if f, ok := value.(Fn); ok {
		out += " run=" + strconv.Itoa(f.run(func(i int) int { return i * 10 }))
	}
	if p, ok := value.(Ptr); ok {
		p.set("xy")
		out += " ptr=" + p.self().N
	}
	if out == "" {
		return " none"
	}
	return out
}

// SizeOf answers a Sized value's size and is given the interface.
func SizeOf(s Sized) int { return int(s.size()) }

// AsSized asserts and returns the interface value, or nil.
func AsSized(value any) Sized {
	s, _ := value.(Sized)
	return s
}

// Package lib has interfaces with unexported methods, structs that hold them, and markers.
package lib

import "fmt"

var log []string

func note(s string) { log = append(log, s) }

// Flush gives what the unexported methods wrote since the last call.
func Flush() string {
	s := fmt.Sprint(log)
	log = nil
	return s
}

type Gate interface {
	Title() string
	lock() string
}
type Locker interface{ lock() string }
type Titler interface{ Title() string }
type Sealer interface{ seal() }
type Sealed interface{ sealed() }
type Tagged interface{ tag() int }

type Door struct{ N string }

func (d Door) Title() string { return d.N }
func (d Door) lock() string  { return d.N + ".lock" }
func (d Door) seal()         { note(d.N + " sealed") }

type PDoor struct {
	N     string
	Count int
}

func (d *PDoor) Title() string { return d.N }
func (d *PDoor) lock() string {
	d.Count++
	return fmt.Sprint(d.N, ".lock#", d.Count)
}
func (d *PDoor) seal() {
	d.Count++
	note(fmt.Sprint(d.N, " sealed#", d.Count))
}

type HoldsLocker struct{ Locker }
type HoldsTitler struct{ Titler }
type HoldsSealer struct{ Sealer }
type HoldsGate struct{ Gate }
type OtherLocker struct{ Locker }
type HolderOf[T any] struct {
	Locker
	V T
}

type Mark struct{}

func (Mark) sealed() {}

type CountingMark struct{}

func (CountingMark) sealed() { note("counted") }

type PMark struct{ N int }

func (*PMark) sealed() {}

type PCountingMark struct{ N int }

func (m *PCountingMark) sealed() {
	m.N++
	note(fmt.Sprint("counted#", m.N))
}

type TagMark struct{ T int }

func (m TagMark) tag() int { return m.T }

// Quiet has an empty seal of its own over the one of the interface it embeds.
type Quiet struct{ Sealer }

func (Quiet) seal() {}

// QuietNamed has Quiet's field and not its method: its seal is the embedded interface's.
type QuietNamed Quiet

type Loud struct{ Sealer }

func (l Loud) seal() {
	note("loud")
	if l.Sealer != nil {
		l.Sealer.seal()
	}
}

func Try(f func() string) (out string) {
	defer func() {
		if r := recover(); r != nil {
			out = "PANIC " + fmt.Sprint(r)
		}
	}()
	return f()
}

func Use(g Gate) string    { return Try(func() string { return g.Title() + " " + g.lock() }) }
func Lock(l Locker) string { return Try(func() string { return l.lock() }) }
func Seal(s Sealer) string {
	return Try(func() string {
		s.seal()
		return "seal " + Flush()
	})
}
func IsSealed(s Sealed) string {
	return Try(func() string {
		s.sealed()
		return "sealed " + Flush()
	})
}
func Tag(t Tagged) int { return t.tag() }

// Ask says which of the interfaces v has, and calls each one's unexported method.
func Ask(v any) string {
	out := ""
	if g, ok := v.(Gate); ok {
		out += "gate(" + Use(g) + ")"
	}
	if l, ok := v.(Locker); ok {
		out += "locker(" + Lock(l) + ")"
	}
	if s, ok := v.(Sealer); ok {
		out += "sealer(" + Seal(s) + ")"
	}
	if s, ok := v.(Sealed); ok {
		out += "sealed(" + IsSealed(s) + ")"
	}
	if t, ok := v.(Tagged); ok {
		out += fmt.Sprint("tag(", t.tag(), ")")
	}
	if out == "" {
		return "none"
	}
	return out
}

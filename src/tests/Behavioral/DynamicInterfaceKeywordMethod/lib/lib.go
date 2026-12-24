// Package lib seals its interfaces with methods named like C# keywords.
package lib

type Gate interface {
	Name() string
	lock() string
}

type Mark interface{ base() string }

type Door struct{ N string }

func (d Door) Name() string { return d.N }
func (d Door) lock() string { return d.N + ".lock" }

type Knob struct{ N string }

func (k *Knob) Name() string { return k.N }
func (k *Knob) lock() string { k.N += "+"; return k.N + ".lock" }

type Tag struct{ N int }

func (t Tag) base() string { return string(rune('a' + t.N)) }

type Holds struct{ Gate }

type HoldsPointer struct{ *Holds }

// Named has Gate from Holds, which it is defined over.
type Named Holds

type Both struct {
	Gate
	Mark
}

func Use(g Gate) string { return g.Name() + " " + g.lock() }

func Ask(v any) string {
	s := ""

	if g, ok := v.(Gate); ok {
		s += "gate " + g.lock()
	}

	if m, ok := v.(Mark); ok {
		s += " mark " + m.base()
	}

	return s
}

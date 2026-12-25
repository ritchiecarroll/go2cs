// Package lib seals its interfaces with methods named like C# keywords.
package lib2

type Gate interface {
	Name() string
	latch() string
}

type Mark interface{ mark1() string }

type Door struct{ N string }

func (d Door) Name() string  { return d.N }
func (d Door) latch() string { return d.N + ".lock" }

type Knob struct{ N string }

func (k *Knob) Name() string  { return k.N }
func (k *Knob) latch() string { k.N += "+"; return k.N + ".lock" }

type Tag struct{ N int }

func (t Tag) mark1() string { return string(rune('a' + t.N)) }

type Holds struct{ Gate }

type HoldsPointer struct{ *Holds }

type Both struct {
	Gate
	Mark
}

func Use(g Gate) string { return g.Name() + " " + g.latch() }

func Ask(v any) string {
	s := ""

	if g, ok := v.(Gate); ok {
		s += "gate " + g.latch()
	}

	if m, ok := v.(Mark); ok {
		s += " mark " + m.mark1()
	}

	return s
}

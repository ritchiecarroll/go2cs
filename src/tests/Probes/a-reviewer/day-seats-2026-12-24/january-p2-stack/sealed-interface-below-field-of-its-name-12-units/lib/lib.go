// Package lib has an interface that only it can implement.
package lib

type Sealed interface {
	Name() string
	sealed()
}

type Base struct{ N string }

func (b Base) Name() string { return b.N }
func (Base) sealed()        {}

type PBase struct{ N string }

func (b *PBase) Name() string { return "p:" + b.N }
func (*PBase) sealed()        {}

type Open interface{ Name() string }

func Describe(s Sealed) string { return "sealed:" + s.Name() }

func Is(v any) bool { _, ok := v.(Sealed); return ok }

func Kind(v any) string {
	switch x := v.(type) {
	case Sealed:
		return "S:" + x.Name()
	case Open:
		return "O:" + x.Name()
	}
	return "-"
}

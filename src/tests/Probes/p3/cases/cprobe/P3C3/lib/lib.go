// Review probe library: a sealed interface, a generic type that meets one, and a plain one.
package lib

type Sized interface{ size() int }

type GSized interface{ gsize() int }

type Named interface {
	Name() string
	sealed()
}

type V struct{ N string }

func (v V) size() int    { return len(v.N) }
func (v V) Name() string { return "lib " + v.N }
func (v V) sealed()      {}

type GV[T any] struct{ Items []T }

func (g GV[T]) gsize() int { return len(g.Items) }

func Ask(value any) string {
	out := ""
	if s, ok := value.(Sized); ok {
		out += " size=" + string(rune('0'+s.size()))
	}
	if g, ok := value.(GSized); ok {
		out += " gsize=" + string(rune('0'+g.gsize()))
	}
	if n, ok := value.(Named); ok {
		n.sealed()
		out += " named=" + n.Name()
	}
	if out == "" {
		return " none"
	}
	return out
}

func Take(s Sized) int { return s.size() * 10 }

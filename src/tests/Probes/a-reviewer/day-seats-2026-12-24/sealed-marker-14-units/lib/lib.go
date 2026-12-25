// Sealed interfaces: a method no other package can declare.
package lib

type T struct{}

func (T) sealed() {}

type P struct{ N int }

func (*P) sealed()      {}
func (p *P) Count() int { return p.N }

type Sealed interface{ sealed() }

type SealedCount interface {
	sealed()
	Count() int
}

type Named interface {
	Sealed
	Name() string
}

type Own[E any] struct{ V E }

func (Own[E]) sealed() {}

type OwnP[E any] struct{ V E }

func (*OwnP[E]) sealed() {}

func Is(v any) bool      { _, ok := v.(Sealed); return ok }
func IsCount(v any) bool { _, ok := v.(SealedCount); return ok }
func IsNamed(v any) bool { _, ok := v.(Named); return ok }

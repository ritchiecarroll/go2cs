package lib

type Box[V any] struct{ V V }

func (b *Box[V]) Get() V           { return b.V }
func (b *Box[V]) Set(v V)          { b.V = v }
func (b Box[V]) Val() V            { return b.V }
func (b Box[V]) Many(v ...V) []V   { return append([]V{b.V}, v...) }
func (b Box[V]) Map() map[string]V { return map[string]V{"k": b.V} }

type Outer[K any] struct {
	Box[K]
	N int
}

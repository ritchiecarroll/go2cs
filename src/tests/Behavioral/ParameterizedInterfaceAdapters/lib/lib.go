package lib

type Option[T any] interface{ Name() string }

type Getter[K, V any] interface{ Get() V }

type Some[T any] struct{ V T }

func (Some[T]) Name() string { return "lib some" }
func (s Some[T]) Get() T     { return s.V }

type Ptr[T any] struct{ V T }

func (p *Ptr[T]) Name() string { return "lib ptr" }
func (p *Ptr[T]) Get() []T     { p.V = *new(T); return []T{p.V} }

type One struct{}

func (One) Get() int { return 100 }

type J[T J[T]] interface{ Same(T) bool }

type Pick[T any] interface {
	Take(T) string
	Many(...T) int
	Two(int, T) string
}

func Ask[T J[T]](x T, y T) bool { return x.Same(y) }

type Duo[A, B any] struct {
	A A
	B B
}

func (d Duo[A, B]) First() A { return d.A }
func (d Duo[A, B]) Text() B  { return d.B }
func (d *Duo[A, B]) Set(v B) { d.B = v }

type Conv[A, B any] func(A) B

func (f Conv[A, B]) Text() B { return f(*new(A)) }

type Texter interface{ Text() string }

type Setter interface {
	Texter
	Set(string)
}

type Headed[K any] interface {
	First() K
	Text() string
}

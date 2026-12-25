package lib

type Setter[T any] interface {
	*T
	Set(string)
}

type SetGetter[T any] interface {
	*T
	Set(string)
	Get() string
}

type setter[T any] interface {
	*T
	Set(string)
}

type setGetter[T any] interface {
	*T
	Set(string)
	Get() string
}

func SetOne[T any, PT Setter[T]](p PT, s string) { p.Set(s) }

func setLow[T any, PT setter[T]](p PT, s string) { p.Set(s) }

// Exported, exported constraints: the bridge is in an exported function's body.
func Cover[T any, PT SetGetter[T]](s string) string {
	var v T
	SetOne[T, PT](&v, s)
	return PT(&v).Get()
}

// Exported function, unexported constraints.
func Low[T any, PT setGetter[T]](s string) string {
	var v T
	setLow[T, PT](&v, s)
	return PT(&v).Get()
}

// Exported constraint forwarded to an unexported one and back.
func Mixed[T any, PT SetGetter[T]](s string) string {
	var v T
	setLow[T, PT](&v, s)
	SetOne[T, PT](&v, s+"+")
	return PT(&v).Get()
}

// An exported generic type over the narrower constraint, returned from a function over the wider one.
type Box[T any, PT Setter[T]] struct{ Items []T }

func (b *Box[T, PT]) Put(s string) {
	var v T
	PT(&v).Set(s)
	b.Items = append(b.Items, v)
}

func Make[T any, PT SetGetter[T]](ss ...string) *Box[T, PT] {
	b := &Box[T, PT]{}
	for _, s := range ss {
		b.Put(s)
	}
	return b
}

// An exported generic type over the wider constraint with an exported field of the narrower type.
type Shelf[T any, PT SetGetter[T]] struct {
	Inner Box[T, PT]
	Last  string
}

func (s *Shelf[T, PT]) Add(x string) {
	s.Inner.Put(x)
	s.Last = PT(&s.Inner.Items[len(s.Inner.Items)-1]).Get()
}

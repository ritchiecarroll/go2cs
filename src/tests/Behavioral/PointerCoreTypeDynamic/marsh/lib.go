package marsh

// zap's shape: a marshaler interface, an encoder that takes it, and a generic type whose pointer-method type
// parameter's concrete pointer arrives from the importer.
type Marshaler interface {
	Marshal(enc *Encoder) error
}

type Encoder struct {
	out []string
}

func (e *Encoder) AppendObject(m Marshaler) error { return m.Marshal(e) }

func (e *Encoder) Add(s string) { e.out = append(e.out, s) }

func (e *Encoder) Lines() []string { return e.out }

type ArrayMarshaler interface {
	MarshalArray(enc *Encoder) error
}

// Values is zap.ObjectValues. Its constraint is spelled inline: a named one instantiated at a pointer in another
// package is a cross-package witness, which stage 1 of the shape witness does not place.
func Values[T any, P interface {
	*T
	Marshaler
}](values []T) ArrayMarshaler {
	return objectValues[T, P](values)
}

type objectValues[T any, P interface {
	*T
	Marshaler
}] []T

// A *T declared as P, and P passed on as the interface.
func (os objectValues[T, P]) MarshalArray(enc *Encoder) error {
	for i := range os {
		var p P = &os[i]
		if err := enc.AppendObject(p); err != nil {
			return err
		}
	}
	return nil
}

// A *T returned as P.
func (os objectValues[T, P]) First() P {
	return &os[0]
}

// An explicit conversion P(&x), assigned, then returned as the interface.
func (os objectValues[T, P]) Last() Marshaler {
	var p P
	p = P(&os[len(os)-1])
	return p
}

// The zero P is a nil *T: as the interface it is a non-nil interface over a typed nil.
func (os objectValues[T, P]) Nil() Marshaler {
	var p P
	var m Marshaler = p
	return m
}

func (os objectValues[T, P]) Any(i int) any {
	return &os[i]
}

func (os objectValues[T, P]) FirstMarshaler() Marshaler {
	return os.First()
}

func Inspect[T any, P interface {
	*T
	Marshaler
}](values []T) (first, last, nilM Marshaler, anyV any) {
	os := objectValues[T, P](values)
	return os.FirstMarshaler(), os.Last(), os.Nil(), os.Any(0)
}

// A methodless pointer core on a generic type: a *T stored into P.
type Holder[P *T, T any] struct{ p P }

func (h Holder[P, T]) Set(v *T) Holder[P, T] {
	h.p = v
	return h
}

func (h Holder[P, T]) IsNil() bool { return h.p == nil }

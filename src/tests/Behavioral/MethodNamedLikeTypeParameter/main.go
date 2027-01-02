package main

import "fmt"

// Go keeps a method's name and the name of a type parameter of its interface apart.

// The method returns the parameter, takes it, and names it inside other types.
type source[T any] interface{ T() T }

type store[K comparable, V any] interface {
	K() []K
	V(key K, more ...V) (V, error)
	all(func(K, V) bool) map[K]V
}

// The name comes from an embedded interface.
type named[T any] interface {
	source[T]
	name() string
}

// The parameter has a constraint with a method of its own.
type shower[T fmt.Stringer] interface {
	T(T) string
}

type cell[T any] struct{ v T }

func (c cell[T]) T() T         { return c.v }
func (c cell[T]) name() string { return fmt.Sprint("cell ", c.v) }

// The pointer has the method.
type slot[T any] struct{ v T }

func (s *slot[T]) T() T { return s.v }

type table[K comparable, V any] struct {
	keys   []K
	values map[K]V
}

func (t *table[K, V]) K() []K { return t.keys }

func (t *table[K, V]) V(key K, more ...V) (V, error) {
	if v, ok := t.values[key]; ok {
		return v, nil
	}
	if len(more) > 0 {
		return more[0], nil
	}
	var zero V
	return zero, fmt.Errorf("no %v", key)
}

func (t *table[K, V]) all(yield func(K, V) bool) map[K]V {
	for _, k := range t.keys {
		if !yield(k, t.values[k]) {
			break
		}
	}
	return t.values
}

type number int

func (n number) String() string { return fmt.Sprint("number ", int(n)) }

type asText struct{}

func (asText) T(n number) string { return n.String() }

func read[T any](s source[T]) T { return s.T() }

func readAs[T any, S source[T]](s S) T { return s.T() }

// A constraint whose method is named like a parameter of the function, or like the one its witness has.
type counted interface{ T() int }

type size int

func (s size) T() int { return int(s) }

// A generic pointer has a witness with the parameter of its own type.
type stack[T any] struct{ all []T }

func (s *stack[T]) T() int { return len(s.all) }

func count[T counted](all ...T) (n int) {
	for _, one := range all {
		n += one.T()
	}
	return
}

// The interface has no name, and the function's parameter is its own.
func isSource[T any](x any) bool {
	_, ok := x.(interface{ T() T })
	return ok
}

func sumKeys[K comparable, V any](s store[K, V]) (n int) {
	s.all(func(K, V) bool { n++; return true })
	return n + len(s.K())
}

// A struct that embeds the interface has its method.
type holder[T any] struct{ source[T] }

// The constraint of a pointer, and a wider one whose function calls the function of the first.
type setter[T any] interface {
	*T
	T(T)
}

type setGetter[T any] interface {
	*T
	T(T)
	W() T
}

type word struct{ s string }

func (w *word) T(v word) { w.s += v.s }
func (w *word) W() word  { return *w }

func setOne[T any, P setter[T]](to *T, v T) { P(to).T(v) }

func setAll[T any, P setGetter[T]](vs ...T) T {
	var all T
	for _, v := range vs {
		setOne[T, P](&all, v)
	}
	return P(&all).W()
}

func main() {
	c, p := cell[int]{7}, &slot[string]{"a"}
	fmt.Println(c.T(), p.T(), read[int](c), read[string](p), readAs[int](c), readAs[string](p))

	var n named[int] = c
	var wide source[int] = n
	fmt.Println(n.T(), n.name(), wide.T())

	var s store[string, int] = &table[string, int]{[]string{"x", "y"}, map[string]int{"x": 1, "y": 2}}
	v, err := s.V("x")
	w, werr := s.V("z")
	d, derr := s.V("z", 5)
	fmt.Println(s.K(), v, err, w, werr, d, derr, sumKeys(s))

	var show shower[number] = asText{}
	fmt.Println(show.T(3), count(size(7), size(8)), count(&stack[string]{[]string{"a", "b"}}))

	fmt.Println(setAll(word{"a"}, word{"b"}))

	// The dynamic value is found at run time.
	var x any = c
	r, ok := x.(source[int])
	_, other := x.(source[string])
	fmt.Println(r.T(), ok, other, isSource[int](x), isSource[string](p), isSource[int](p))

	h := holder[int]{c}
	f := h.T
	g := source[int].T
	fmt.Println(h.T(), f(), g(h), fmt.Sprintf("%T %T", h, x))

	defer func() { fmt.Println("nil", recover() != nil) }()
	var none source[int]
	none.T()
}

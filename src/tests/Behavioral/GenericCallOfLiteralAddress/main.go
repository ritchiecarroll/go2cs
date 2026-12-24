// GenericCallOfLiteralAddress passes the address of an anonymous struct literal to a generic function whose type
// arguments the emission writes out, as go-github's addOptions(u, &struct{ … }{…}) does. The type argument was emitted as
// raw Go and the conversion failed. The struct's lift is one C# type for every function that writes its text (shared).
package main

import (
	"fmt"
	"reflect"
	"strings"
)

type structPtr[T any] interface{ *T }

type ListOptions struct {
	Page int `url:"page"`
}

func addOptions[P structPtr[T], T any](path string, opts P) string {
	if opts == nil {
		return path
	}

	value := reflect.ValueOf(opts).Elem()
	parts := []string{}

	for i := range value.NumField() {
		parts = append(parts, fmt.Sprintf("%s=%v", value.Type().Field(i).Tag.Get("url"), value.Field(i)))
	}

	return path + "?" + strings.Join(parts, "&")
}

type Box[T any] struct{ Value T }

func box[T any](value T) Box[T] { return Box[T]{value} }

func count[P structPtr[T], T any](all ...P) string { return fmt.Sprintf("%d of %T", len(all), all) }

func both[P structPtr[T], T, U any](first P, second U) string {
	return fmt.Sprintf("%+v %+v", *first, second)
}

func set[P structPtr[T], T any](target P, value T) { *target = value }

type client struct{ base string }

func (c client) list(owner string) string {
	return addOptions(c.base+"/"+owner, &struct {
		Owner string `url:"owner"`
		Limit int    `url:"limit"`
	}{Owner: owner, Limit: 5})
}

func same() any {
	return &struct {
		Owner string `url:"owner"`
		Limit int    `url:"limit"`
	}{"other", 6}
}

func id[T any](v T) T { return v }

type number interface{ ~int | ~string }

type pair struct {
	A [2]int
	N int
}

// The struct of these functions has one Go text, `struct{ V T }`, and one lift. The first one's T holds no array, the
// others' can: a copy has to copy the array, whichever function stands first, by address and by value.
func narrow[T ~int](v T) T { return id(&struct{ V T }{v}).V }

func narrowValue[T number](v T) T { return id(struct{ V T }{v}).V }

func wide[T any](v T, mutate func(*T)) (T, T, T) {
	p := id(&struct{ V T }{v})
	d := id(*p)
	mutate(&d.V)
	c := *p
	mutate(&c.V)

	return p.V, d.V, c.V
}

func wideValue[T pair | int](v T, mutate func(*T)) (T, T) {
	s := id(struct{ V T }{v})
	d := id(s)
	mutate(&d.V)

	return s.V, d.V
}

// The wide function first.
func wideFirst[T any](v T, mutate func(*T)) (T, T) {
	s := id(struct{ W T }{v})
	d := s
	mutate(&d.W)

	return s.W, d.W
}

func narrowSecond[T ~int](v T) T {
	s := id(struct{ W T }{v})
	d := s
	d.W++

	return s.W + d.W
}

// Two type parameters, in one order and in the other.
func keyFirst[K number, V any](k K, v V, mutate func(*V)) string {
	p := id(&struct {
		Key   K
		Value V
	}{k, v})
	d := *p
	mutate(&d.Value)

	return fmt.Sprint(p.Key, p.Value, d.Value)
}

func valueFirst[V any, K number](k K, v V, mutate func(*V)) string {
	p := id(struct {
		Key   K
		Value V
	}{k, v})
	d := id(p)
	mutate(&d.Value)

	return fmt.Sprint(p.Key, p.Value, d.Value)
}

func entries[K number, V any](k K, v V) []struct {
	Key   K
	Value V
} {
	return []struct {
		Key   K
		Value V
	}{{k, v}}
}

// Methods of generic types, which name the parameters in their own order too.
type small[T number] struct{ v T }

func (s small[T]) get() T { return id(&struct{ V T }{s.v}).V }

type large[V any, K number] struct {
	k K
	v V
}

func (l large[V, K]) get(mutate func(*V)) (V, V) {
	p := id(&struct{ V V }{l.v})
	d := *p
	mutate(&d.V)

	return p.V, d.V
}

func (l large[V, K]) all() []struct {
	Key   K
	Value V
} {
	return append(entries(l.k, l.v), struct {
		Key   K
		Value V
	}{l.k, l.v})
}

// Go calls the struct one type wherever it is written.
func hold[T any](v T) any { return id(struct{ V T }{v}) }

func held1[T number](v any) bool {
	id(struct{ V T }{})
	_, ok := v.(struct{ V T })

	return ok
}

// P is a pointer in the first and a parameter like any other in the second.
func through[P structPtr[T], T any](p P) T { return *id(&struct{ Q P }{p}).Q }

func plain[P any](p P) P { return id(&struct{ Q P }{p}).Q }

func shared() {
	array := func(a *[2]int) { a[0] = 9 }

	fmt.Println(narrow(1), narrowValue("s"), narrowSecond(2), small[int]{3}.get())
	fmt.Println(wide([2]int{1, 2}, array))
	fmt.Println(wideValue(pair{[2]int{1, 2}, 3}, func(p *pair) { p.A[0] = 9 }))
	fmt.Println(wideFirst([2]int{1, 2}, array))
	fmt.Println(keyFirst("k", [2]int{1, 2}, array), valueFirst("k", [2]int{1, 2}, array), valueFirst(1, 2, func(n *int) { *n++ }))

	l := large[[2]int, string]{"k", [2]int{1, 2}}
	fmt.Println(l.get(array))

	for _, e := range l.all() {
		c := e
		c.Value[1] = 7
		fmt.Println(e, c)
	}

	fmt.Println(held1[int](hold(1)), held1[string](hold(1)))

	n := 5
	fmt.Println(through(&n), plain("p"))
}

func main() {
	shared()

	fmt.Println(addOptions("repos", &ListOptions{Page: 2}))
	fmt.Println(client{"repos"}.list("go"))

	var none *ListOptions
	fmt.Println(addOptions("none", none))

	held, ok := same().(*struct {
		Owner string `url:"owner"`
		Limit int    `url:"limit"`
	})
	fmt.Println(addOptions("same", held), ok)

	b := box(&struct{ A int }{1})
	b.Value.A++
	fmt.Printf("%T %d\n", b, b.Value.A)

	fmt.Println(count(&struct{ A int }{1}, &struct{ A int }{2}, b.Value))
	fmt.Println(both(&struct{ A int }{1}, struct{ B string }{"b"}))
	fmt.Println(both(&struct{ C []struct{ D int } }{}, []struct{ B string }{{"b"}}))
	fmt.Println(both((&struct{ E map[string]struct{ F bool } }{}), &[]struct{ G int }{{7}}))

	late := func() string { return addOptions("late", &struct{ When string }{"now"}) }
	fmt.Println(late())

	point := struct{ X, Y int }{1, 2}
	set(&point, struct{ X, Y int }{3, 4})
	fmt.Println(point)
}

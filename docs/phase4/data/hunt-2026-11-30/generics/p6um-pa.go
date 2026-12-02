package main

import "fmt"

type Pair [2]int

func (p Pair) Name() string   { return fmt.Sprint("pair", p[0], p[1]) }
func (p Pair) String() string { return fmt.Sprint("P", p[0]) }
func (p Pair) Key() int       { return p[0] }
func (p Pair) Extra() int     { return p[1] }

type Box struct{ n int }

func (b Box) Name() string   { return fmt.Sprint("box", b.n) }
func (b Box) String() string { return fmt.Sprint("B", b.n) }
func (b Box) Key() int       { return b.n }
func (b Box) Extra() int     { return b.n * 2 }

type Num int

func (n Num) Name() string { return fmt.Sprint("num", int(n)) }

type named interface {
	~struct{ n int } | ~[2]int
	Name() string
}

// The constraint written inline, with no name.
func inline[T interface {
	~struct{ n int } | ~[2]int
	Name() string
}](v T) string {
	return "[" + v.Name() + "]"
}

// The constraint on a generic type; a method calls through it.
type wrap[T named] struct{ v T }

func (w wrap[T]) Show() string { return "w:" + w.v.Name() }

// The constraint embedded in another, with one more method.
type named2 interface {
	named
	Extra() int
}

func embedded[T named2](v T) string { return fmt.Sprint(v.Name(), "+", v.Extra()) }

// The constraint embedded alone.
type alias interface{ named }

func aliased[T alias](v T) string { return "a:" + v.Name() }

// A method value, and the value converted to an ordinary interface.
type namer interface{ Name() string }

func methodValue[T named](v T) string {
	f := v.Name
	var n namer = v
	return f() + "/" + n.Name()
}

// Terms that are named types, with no tilde.
type exact interface {
	Pair | Box
	Name() string
}

func exactly[T exact](v T) string { return "e:" + v.Name() }

// With comparable beside the union and the method.
type cmp interface {
	comparable
	~struct{ n int } | ~[2]int
	Name() string
}

func same[T cmp](a, b T) string { return fmt.Sprint(a.Name(), a == b) }

// A numeric term beside a composite one.
type mixed interface {
	~int | ~[2]int
	Name() string
}

func mix[T mixed](v T) string { return "m:" + v.Name() }

// A generic constraint: the one shape the seat leaves on the composite arm.
type keyed[K comparable] interface {
	~struct{ n int } | ~[2]int
	Key() K
}

func key[T keyed[int]](v T) int { return v.Key() }

// The method-free union, unchanged by the seat.
type free interface {
	~struct{ n int } | ~[2]int
}

func plain[T free](v T) string { return fmt.Sprint(v) }

// Two type parameters, each with the constraint.
func two[A, B named](a A, b B) string { return a.Name() + "&" + b.Name() }

// A Stringer method in the union, printed through fmt.
type shown interface {
	~struct{ n int } | ~[2]int
	String() string
}

func show[T shown](v T) string { return fmt.Sprint(v, " ", v.String()) }

func main() {
	fmt.Println(inline(Pair{1, 2}), inline(Box{3}))
	fmt.Println(wrap[Pair]{Pair{4, 5}}.Show(), wrap[Box]{Box{6}}.Show())
	fmt.Println(embedded(Pair{7, 8}), embedded(Box{9}))
	fmt.Println(aliased(Pair{1, 1}), aliased(Box{2}))
	fmt.Println(methodValue(Pair{3, 3}), methodValue(Box{4}))
	fmt.Println(exactly(Pair{5, 5}), exactly(Box{6}))
	fmt.Println(same(Pair{1, 2}, Pair{1, 2}), same(Box{1}, Box{2}))
	fmt.Println(mix(Pair{9, 9}), mix(Num(7)))
	fmt.Println(key(Pair{8, 0}), key(Box{5}))
	fmt.Println(plain(Pair{1, 2}), plain(Box{3}))
	fmt.Println(two(Pair{1, 2}, Box{3}))
	fmt.Println(show(Pair{1, 2}), show(Box{3}))
}

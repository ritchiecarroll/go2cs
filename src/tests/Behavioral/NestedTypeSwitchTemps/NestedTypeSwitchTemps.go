package main

import "fmt"

// A type switch with no `v :=` binding names each interface, type-parameter, func or array label's
// pattern temp ᴛ<n>; a C# pattern variable is in scope for its whole switch section, so a binding-less
// type switch NESTED in another one's clause must not re-use an enclosing clause's temp name (CS0136).
// The shape is google.golang.org/protobuf's internal/filedesc desc_list.go path walk.

type A interface{ a() }

type B interface{ b() }

type ta struct{}

func (ta) a() {}

type tb struct{}

func (tb) b() {}

type tab struct{}

func (tab) a() {}

func (tab) b() {}

// Two levels, interface labels at both: the desc_list shape.
func nested(x, y any) string {
	switch x.(type) {
	case A:
		switch y.(type) {
		case A:
			return "AA"
		case B:
			return "AB"
		}
		return "A?"
	case B:
		switch y.(type) {
		case A:
			return "BA"
		case B:
			return "BB"
		}
		return "B?"
	}
	return "??"
}

// Three levels.
func deep(x, y, z any) string {
	switch x.(type) {
	case A:
		switch y.(type) {
		case B:
			switch z.(type) {
			case A:
				return "ABA"
			case B:
				return "ABB"
			}
			return "AB?"
		}
		return "A?"
	}
	return "?"
}

// Multi-type clauses stack one temp per label at both levels.
func multi(x, y any) string {
	switch x.(type) {
	case A, B:
		switch y.(type) {
		case A, B:
			return "m/m"
		case int:
			return "m/int"
		}
		return "m/?"
	}
	return "?"
}

// Array labels test their length through a temp of their own.
func arrays(x, y any) string {
	switch x.(type) {
	case [2]int:
		switch y.(type) {
		case [2]int:
			return "2/2"
		case [3]int:
			return "2/3"
		}
		return "2/?"
	case [3]int:
		switch y.(type) {
		case [2]int:
			return "3/2"
		}
		return "3/?"
	}
	return "?"
}

// Func labels take the same guard form as interface labels.
func funcs(x, y any) string {
	switch x.(type) {
	case func() int:
		switch y.(type) {
		case func() int:
			return "f/f"
		case A:
			return "f/A"
		}
		return "f/?"
	}
	return "?"
}

// A type-parameter label.
func generic[T any](x, y any) string {
	switch x.(type) {
	case T:
		switch y.(type) {
		case T:
			return "T/T"
		case A:
			return "T/A"
		}
		return "T/?"
	}
	return "?"
}

// The nested switch inside a closure in the outer clause.
func closure(x, y any) string {
	switch x.(type) {
	case A:
		f := func() string {
			switch y.(type) {
			case A:
				return "cA"
			case B:
				return "cB"
			}
			return "c?"
		}
		return f()
	}
	return "?"
}

// Sibling clauses each nest; the default arm nests too.
func siblings(x, y any) string {
	switch x.(type) {
	case A:
		switch y.(type) {
		case A:
			return "sAA"
		}
	case B:
		switch y.(type) {
		case B:
			return "sBB"
		}
	default:
		switch y.(type) {
		case A:
			return "sdA"
		}
	}
	return "s?"
}

// Controls: a bound outer or a bound inner switch names its own temp from the binding.
func boundOuter(x, y any) string {
	switch v := x.(type) {
	case A:
		v.a()
		switch y.(type) {
		case A:
			return "boA"
		}
		return "bo?"
	}
	return "?"
}

func boundInner(x, y any) string {
	switch x.(type) {
	case A:
		switch w := y.(type) {
		case B:
			w.b()
			return "biB"
		}
		return "bi?"
	}
	return "?"
}

// Control: a type switch inside a tagged switch.
func tagged(x any, k int) string {
	switch k {
	case len(fmt.Sprint(k)):
		switch x.(type) {
		case A:
			return "kA"
		}
	}
	return "k?"
}

func main() {
	fmt.Println(nested(ta{}, tb{}), nested(tb{}, ta{}), nested(ta{}, ta{}), nested(tb{}, tb{}), nested(ta{}, 1), nested(1, 2))
	fmt.Println(nested(tab{}, tb{}), nested(tab{}, tab{}))
	fmt.Println(deep(ta{}, tb{}, ta{}), deep(ta{}, tb{}, tb{}), deep(ta{}, tab{}, 0), deep(ta{}, ta{}, 0), deep(0, 0, 0))
	fmt.Println(multi(ta{}, tb{}), multi(tb{}, 1), multi(tab{}, "s"), multi(1, ta{}))
	fmt.Println(arrays([2]int{}, [2]int{}), arrays([2]int{}, [3]int{}), arrays([3]int{}, [2]int{}), arrays([3]int{}, 1), arrays([4]int{}, 1))
	fn := func() int { return 1 }
	fmt.Println(funcs(fn, fn), funcs(fn, ta{}), funcs(fn, 1), funcs(1, fn))
	fmt.Println(generic[int](1, 2), generic[int](1, ta{}), generic[int](1, "s"), generic[string](1, 2))
	fmt.Println(closure(ta{}, ta{}), closure(ta{}, tb{}), closure(ta{}, 1), closure(1, ta{}))
	fmt.Println(siblings(ta{}, ta{}), siblings(tb{}, tb{}), siblings(1, ta{}), siblings(1, 1), siblings(ta{}, tb{}))
	fmt.Println(boundOuter(ta{}, ta{}), boundOuter(ta{}, 1), boundInner(ta{}, tb{}), boundInner(ta{}, 1))
	fmt.Println(tagged(ta{}, 1), tagged(tb{}, 1))
}

package main

import "fmt"

// Types that the converted code declares under another name than Go's (record, Main) or with an @ (extension's C#
// name, internal), as type arguments under constraints with methods. The class that carries a pointer to such a type
// into the constraint is named after both types, by the names the converted code declares.

func (r *record) Len() int { return r.a }

type extension struct{ n int }

func (e *extension) Len() int { return e.n }

func (e *extension) Eq(o *extension) bool { return e.n == o.n }

type Main struct{ n int }

func (m *Main) Len() int { return m.n }

func (m *Main) Eq(o *Main) bool { return m.n == o.n }

type closed[T interface{}] struct{ v []T }

func (c *closed[T]) Len() int { return len(c.v) }

func (c *closed[T]) Eq(o *closed[T]) bool { return c == o }

type lock struct{ n int }

func (l *lock) Len() int { return l.n }

func (l *lock) Eq(o *lock) bool { return l.n == o.n }

// Constraints: one with a name of its own in C#, one that C# has as a keyword, one that names its type parameter.

type measured interface{ Len() int }

type union interface{ Len() int }

type not[T interface{}] interface{ Eq(T) bool }

func find[T measured](v interface{}) (T, bool) { found, ok := v.(T); return found, ok }

func lengthOf[T union](v interface{}) (int, bool) {
	if found, ok := v.(T); ok {
		return found.Len(), true
	}

	return 0, false
}

func firstOf[T union](list ...T) T { return list[0] }

// The same without an assertion to the type parameter, which the converted code calls through another class.

type counted interface{ Len() int }

type safe interface{ Len() int }

func countOf[T counted](v T) int { return v.Len() }

func safeCount[T safe](v T) int { return v.Len() }

func equal[T not[T]](a, b T) bool { return a.Eq(b) }

// internal is also a namespace of the converted standard library. Its methods have names that the package declares too.
type internal struct{ n int }

const measure, grow = 100, 10

func (i internal) measure(k int) int { return i.n*k + measure }

func (i *internal) grow() { i.n += grow }

type growing interface {
	measure(k int) int
	grow()
}

func grown[T growing](v T) int { v.grow(); return v.measure(1) }

func renamedTypes() {
	e, ok := find[*extension](&extension{1})
	fmt.Println("extension:", e.Len(), ok)
	r, ok := find[*record](&record{2})
	fmt.Println("record:", r.Len(), ok)
	m, ok := find[*Main](&Main{3})
	fmt.Println("Main:", m.Len(), ok)
	c, ok := find[*closed[int]](&closed[int]{[]int{1, 2, 3, 4}})
	fmt.Println("closed:", c.Len(), ok)
	none, ok := find[*Main](&extension{3})
	fmt.Println("none:", none == nil, ok)

	fmt.Println(lengthOf[*extension](&extension{5}))
	fmt.Println(lengthOf[*record](&record{6}))
	fmt.Println(lengthOf[*Main](&Main{7}))
	fmt.Println(lengthOf[*closed[string]](&closed[string]{}))
	fmt.Println(lengthOf[*lock](&lock{8}))
	fmt.Println(lengthOf[*lock](&Main{8}))
	fmt.Println(firstOf(&extension{9}).Len(), firstOf(&Main{10}, nil).Len(), firstOf(&lock{11}).Len())

	fmt.Println(countOf(&extension{12}), countOf(&record{13}), countOf(&Main{14}), countOf(c), countOf(&lock{15}))
	fmt.Println(safeCount(&extension{12}), safeCount(&record{13}), safeCount(&Main{14}), safeCount(c), safeCount(&lock{15}))

	fmt.Println(equal(&extension{1}, &extension{1}), equal(&Main{1}, &Main{2}), equal(c, c), equal(c, &closed[int]{}),
		equal(&lock{1}, &lock{1}))

	i := internal{1}
	i.grow()
	(&i).grow()
	fmt.Println("internal:", i.measure(2), internal.measure(i, 3), grown(&i), i.n)
	f := i.measure
	fmt.Println("internal, method value:", f(1), growing(&i).measure(0))
}

package main

import "fmt"

// C# refuses three CONTEXTUAL keywords as a type name — `file` (CS9056), `required` (CS9029)
// and `scoped` (CS9062) — and the converter escapes each one everywhere it writes it (`@file`),
// since the '@' form is valid in every position. go2cs-gen reads a type's name back from its
// SYMBOL, which carries the bare name, so every generated declaration or reference spelling a
// type name has to put the escape back. Reserved words already were (KeywordNamedTypes guards
// `fixed`, `lock`, `short`); a contextual keyword was not, and a Go type named `file` that
// implements an interface by value failed CS9056 in the generated `partial struct file`.
// The other contextual keywords C# bans as type names (`extension`, `record`, `closed`,
// `union`, `safe`), and four it reads as something else in a pattern or at the start of a local
// function (`not`, `from`, `partial`, `where`: patterns.go), never reach go2cs-gen bare: the
// converter Δ-renames a type so declared.

type sizer interface {
	size() int
}

type grower interface {
	grow(by int)
}

// file implements sizer by VALUE (the generated interface partial) and grower through a
// POINTER receiver (the pointer-receiver overloads).
type file struct {
	n int
}

func (f file) size() int { return f.n }

func (f *file) grow(by int) { f.n += by }

// folder embeds file, so file's methods are promoted onto it (the embedding generator).
type folder struct {
	file
	name string
}

// required is GENERIC and implements sizer by value: the generic partial at its open definition.
type required[T any] struct {
	items []T
}

func (r required[T]) size() int { return len(r.items) }

// scoped is a numeric defined type: converting between two defined types goes through the
// generated implicit-conversion operators, hosted on the type converted FROM, so toWidth puts
// one on scoped itself. It implements sizer by value too.
type scoped int16
type width uint32

func (s scoped) size() int { return int(s) * 2 }

func toScoped(w width) scoped { return scoped(w) }

func toWidth(s scoped) width { return width(s) }

// Width is EXPORTED, so its conversion to the unexported scoped is hosted on scoped, the less
// accessible side of the pair: a C# operator is public, and a public type cannot take an internal one.
type Width uint32

func scopedOf(w Width) scoped { return scoped(w) }

// table holds an array field, so its value copy is a generated deep clone.
type table struct {
	cells [3]file
}

// Types DEFINED OVER them, a chain and an instantiation among them, have their fields (charmbracelet/x's iterm2,
// `type File file`). The generator did not find the struct behind `@file`, and File had none (CS1061).
type File file
type Part File
type Strings required[string]
type wrapped[T any] required[T]
type Files []file

type cabinet struct {
	File
	spare Part
}

func total(items ...sizer) int {
	sum := 0
	for _, item := range items {
		sum += item.size()
	}
	return sum
}

func main() {
	f := file{n: 2}
	var g grower = &f
	g.grow(3)
	fmt.Println("file:", f.size(), f.n)

	d := folder{file: file{n: 7}, name: "docs"}
	d.grow(1)
	fmt.Println("folder:", d.name, d.size())

	r := required[string]{items: []string{"a", "b", "c"}}
	fmt.Println("required:", r.size())

	s := toScoped(width(21))
	fmt.Println("scoped:", s, s.size(), toWidth(s+1))
	fmt.Println("Width:", scopedOf(Width(5)), scopedOf(Width(5)).size())

	t := table{cells: [3]file{{n: 1}, {n: 2}, {n: 3}}}
	u := t
	u.cells[0].n = 10
	fmt.Println("table:", t.cells[0].n, u.cells[0].n)

	fmt.Println("total:", total(f, d, r, s, t.cells[2]))

	c := cabinet{File: File{n: 40}, spare: Part{n: 1}}
	c.n++
	p := &c.File.n
	*p++
	c.spare.n = c.n * 2
	fmt.Println("File:", c.File.n, c.spare.n, file(c.File).size(), File(c.spare).n)

	ss := Strings{items: []string{"x"}}
	ss.items = append(ss.items, "y")
	w := wrapped[int]{items: []int{7, 8, 9}}
	w.items[0]--
	fmt.Println("over an instantiation:", len(ss.items), required[string](ss).size(), w.items)

	fs := Files{{n: 1}, {n: 2}}
	fs[1].n = 20
	fmt.Println("Files:", fs[1].size(), len(fs))

	patterns()
}

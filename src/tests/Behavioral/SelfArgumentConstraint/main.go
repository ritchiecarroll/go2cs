// A pointer as the type argument of a constraint generic in it, f[T I[T]], where the constraint's methods do not name the
// parameter: the pair at the pointer itself has one witness.
package main

import (
	"SelfArgumentConstraint/lib"
	"fmt"
)

type sizer[T any] interface{ size() int }

type both[T any] interface {
	sizer[T]
	name() string
}

type file struct{ n int }

func (f *file) size() int    { return f.n }
func (f *file) name() string { return fmt.Sprint("file", f.n) }
func (f *file) Name() string { return f.name() }

type dir struct{ files []*file }

func (d *dir) size() (n int) {
	for _, f := range d.files {
		n += f.size()
	}
	return
}
func (d *dir) name() string { return "dir" }
func (d *dir) Name() string { return "Dir" }

type box[E any] struct{ e E }

func (b *box[E]) size() int    { return len(fmt.Sprint(b.e)) }
func (b *box[E]) name() string { return fmt.Sprint("box", b.e) }

func asSizer[T both[T]](x T) sizer[T] { return sizer[T](both[T](x)) }

func largest[T sizer[T]](xs []T) (best T) {
	for i, x := range xs {
		if i == 0 || x.size() > best.size() {
			best = x
		}
	}
	return
}

func byName[T both[T]](xs ...T) map[string]T {
	m := map[string]T{}
	for _, x := range xs {
		m[x.name()] = x
	}
	return m
}

type list[T both[T]] struct{ items []T }

func (l *list[T]) add(x T) *list[T] { l.items = append(l.items, x); return l }
func (l *list[T]) total() (n int) {
	for _, x := range l.items {
		n += x.size()
	}
	return
}

func main() {
	f, g := &file{3}, &file{5}
	i := asSizer(f)
	f.n = 4
	fmt.Println(i.size(), i.(*file) == f, i.(both[*file]).name())
	fmt.Printf("%T\n", i)
	fmt.Println(largest([]*file{f, g}) == g, largest([]*dir{}) == nil)
	fmt.Println(byName(f, g)["file5"] == g, len(byName[*dir]()))
	fmt.Println(new(list[*file]).add(f).add(g).total(), new(list[*dir]).add(&dir{[]*file{f, g}}).total())
	b := &box[int]{12345}
	fmt.Println(asSizer(b).size(), largest([]*box[int]{b, {1}}) == b, byName(&box[string]{"x"})["boxx"].e)
	w := lib.Wrap(f)
	fmt.Println(w.Name(), w.(*file) == f)
	out, names := lib.All(f, g)
	fmt.Println(out[1] == g, names)
	ds, dn := lib.All(&dir{})
	fmt.Println(len(ds), dn)
	var none *file
	fmt.Println(asSizer(none) == nil, asSizer(none).(*file) == nil)
}

package main

import "fmt"

type sizer interface{ size() int }

type file struct {
	n    int
	Name string
	data []byte
}

func (f file) size() int    { return f.n + len(f.data) }
func (f *file) grow(by int) { f.n += by }

type File file

func (f File) String() string { return fmt.Sprint("File ", f.n, " ", f.Name, " ", file(f).size()) }

type Part File
type Gen[T any] struct {
	F file
	V T
}
type required[T any] struct {
	items []T
	last  T
}

func (r required[T]) size() int { return len(r.items) }

type Required required[string]
type Wrapped[T any] required[T]
type OfFiles required[file]

type scoped struct {
	file
	level int
}
type Scoped scoped

type fixed struct{ v int }
type Fixed fixed

type Files []file
type Index map[string]file
type Row [2]file
type Rows Row
type holder struct {
	File
	r Required
}

func main() {
	f := File{n: 1, Name: "a", data: []byte("xy")}
	f.n++
	p := &f
	p.data = append(p.data, 'z')
	q := &p.Name
	*q = "b"
	fmt.Println(f, f.n, len(f.data), file(f).size())
	g := (*file)(p)
	g.grow(5)
	fmt.Println(f.n, p.n, g.Name)
	t := Part(f)
	t.n = 100
	fmt.Println(t.n, t.Name, f.n, File(t), file(t).n)
	r := Required{items: []string{"u"}, last: "w"}
	r.items = append(r.items, "v")
	fmt.Println(r.items, r.last, required[string](r).size())
	w := Wrapped[int]{[]int{1, 2}, 3}
	w.last++
	fmt.Println(w.last, w.items[1], required[int](w).size())
	o := OfFiles{items: []file{{n: 4}}, last: file{n: 9}}
	o.last.n++
	fmt.Println(o.items[0].n, o.last.n)
	s := Scoped{file: file{n: 7, Name: "in"}, level: 2}
	s.n += 2
	s.file.Name += "ner"
	fmt.Println(s.n, s.Name, s.level, scoped(s).size())
	x := Fixed{3}
	x.v *= 2
	fmt.Println(x.v, fixed(x))
	fs := Files{{n: 1}, {n: 2}}
	fs[1].n = 20
	ix := Index{"k": fs[1]}
	rw := Rows{{n: 5}, {n: 6}}
	rw[0].n++
	fmt.Println(fs[1].n, ix["k"].n, rw[0].n, len(rw), Row(rw)[1].size())
	h := holder{f, r}
	h.n++
	h.r.last = "z"
	fmt.Println(h.n, h.Name, h.File.Name, h.r.last, h)
	fmt.Println(Gen[File]{file(f), f}.V.Name, x == Fixed{6}, sizer(file(f)).size())
}

// Type parameters named like C# keywords where a field, an embed or a type of that name stands beside them.
package main

import (
	"fmt"

	"P54Q/lib"
)

type object struct{ id int }

func (o object) String() string { return fmt.Sprint("obj", o.id) }

type wrap[object any] struct {
	*lib.In[object]
	object object
	in     int
}

func (w *wrap[object]) all() (object, object, int) {
	w.in++
	in := w.in
	return w.object, w.Get(), in
}

func (w wrap[object]) lit() wrap[object] {
	return wrap[object]{In: w.In, object: w.object, in: w.in + 10}
}

type emb struct {
	object
	string
	in lib.In[string]
}

type sel[in any] struct{ emb }

func (s *sel[in]) bump(v in) (in, int, string) {
	s.object.id++
	s.emb.string += "+"
	s.in.Set("z")
	return v, s.object.id, s.string
}

func conv[in, out any](x in, f func(in) out) out { return f(x) }

func str[string any](v string) []string { return []string{v, v} }

func meet[object any](o object, e emb) (object, emb) {
	e.object.id++
	out := struct {
		object object
		in     int
	}{object: o, in: e.object.id}
	return out.object, e
}

func main() {
	w := &wrap[string]{In: lib.NewIn("a"), object: "o", in: 1}
	w.Set("b").Set("c")
	fmt.Println(w.all())
	l := w.lit()
	fmt.Println(l.object, l.in, l.Get(), l.Count(), l.In.In)
	e := emb{object{1}, "s", *lib.NewIn("q")}
	s := &sel[float64]{e}
	fmt.Println(s.bump(1.5))
	fmt.Println(s.in.Get(), s.in.Count(), s.object, s.string)
	fmt.Println(conv(3, func(i int) string { return fmt.Sprint(i * 2) }), str(1), str("x"))
	o, e2 := meet(object{9}, e)
	fmt.Println(o, e2.object, e2.string)
	ls := lib.MakeString(7, "t")
	ls.Put(8, "u")
	fmt.Println(ls.Both())
	fmt.Printf("%T %T %T %+v\n", w, s, ls, e.object)
}

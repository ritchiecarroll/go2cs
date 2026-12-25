// A variadic parameter with the name of the imported package its element type comes from. The body renames the parameter,
// because the name is the package's in the converted file, and the pack's own declaration has to use the same name.
package main

import (
	"fmt"

	"VariadicPackageName/meta"
)

type writer struct{ n int }

func (w *writer) add(ref int, meta ...meta.Meta) error {
	for ix, m := range meta {
		w.n += ix * m.Ref
	}
	if len(meta) > 0 {
		m := meta[0]
		w.n += m.Ref * ref
		for _, m := range meta[1:] {
			w.n += m.Ref
		}
	}
	return nil
}

func plain(meta meta.Meta) int { meta.Ref++; return meta.Ref }

func forward(w *writer, meta ...meta.Meta) error { return w.add(3, meta...) }

func keep(meta ...meta.Meta) []meta.Meta {
	meta = append(meta, meta[0])
	meta[0].Ref = 50
	return meta
}

func addr(meta ...meta.Meta) *meta.Meta { p := &meta[0]; p.Ref++; return p }

func capture(meta ...meta.Meta) func() int { return func() int { return len(meta) } }

func generic[T any](fmt ...T) int { return len(fmt) }

// blocking has an async twin.
func blocking(ch chan int, meta ...meta.Meta) (sum int) {
	go func() {
		for _, m := range meta {
			ch <- m.Ref
		}
		close(ch)
	}()
	for v := range ch {
		sum += v * len(meta)
	}
	return sum
}

type adder interface {
	add(ref int, meta ...meta.Meta) error
}

func through(a adder, meta ...meta.Meta) error { return a.add(1, meta...) }

func shadowed(meta ...int) (sum int) {
	for _, m := range meta {
		meta := m * 2
		sum += meta
	}
	return sum
}

func main() {
	w := &writer{}
	fmt.Println(w.add(2, meta.Meta{Ref: 1}, meta.Meta{Ref: 5}), w.n)
	fmt.Println(plain(meta.Meta{Ref: 4}), forward(w, meta.Meta{Ref: 1}), w.n)
	s := []meta.Meta{{Ref: 7}, {Ref: 8}}
	fmt.Println(keep(s...), s, *addr(s...), s, capture(s...)(), generic(1, 2), shadowed(1, 2, 3))
	fmt.Println(blocking(make(chan int), s...), through(w, s...), w.n)
	f := func(meta ...meta.Meta) int { return meta[len(meta)-1].Ref }
	fmt.Println(f(s...), meta.Zero())
}

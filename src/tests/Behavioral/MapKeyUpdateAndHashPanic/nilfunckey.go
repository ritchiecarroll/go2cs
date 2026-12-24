package main

import "fmt"

// A nil func of a defined type as the key of a map of interfaces: its dynamic type has no hash, so every operation panics and the
// map stays as it was. It was hashed and stored, and the next comparison panicked instead.
type nkHandler func(int)

type nkGeneric[E any] func(E)

type nkNamer func() string

func (nkNamer) String() string { return "namer" }

type nkBox struct{ v any }

func nkTry(what string, f func()) {
	defer func() { fmt.Println(what+":", recover()) }()
	f()
}

func nilFuncKeys() {
	for _, k := range []any{nkHandler(nil), nkGeneric[int](nil), nkGeneric[string](func(string) {}), nkBox{nkHandler(nil)}, [2]any{1, nkGeneric[nkBox](nil)}, fmt.Stringer(nkNamer(nil))} {
		fmt.Printf("%T\n", k)
		m := map[any]int{"a": 1}
		nkTry("increment", func() { m[k]++ })
		nkTry("store", func() { m[k] = 2 })
		nkTry("lookup", func() { fmt.Println(m[k]) })
		nkTry("delete", func() { delete(m, k) })
		nkTry("literal", func() { fmt.Println(len(map[any]bool{k: true})) })
		empty := map[any]int{}
		nkTry("lookup in an empty map", func() { fmt.Println(empty[k]) })
		nkTry("delete from an empty map", func() { delete(empty, k) })
		nkTry("store in an empty map", func() { empty[k] = 1 })
		var none map[any]int
		nkTry("lookup in a nil map", func() { fmt.Println(none[k]) })
		fmt.Println(len(m), len(empty))
	}

	names := map[fmt.Stringer]int{}
	nkTry("key of another interface", func() { names[nkNamer(nil)] = 1 })
	p := new(nkHandler)
	pointers := map[any]int{p: 1}
	pointers[p]++
	fmt.Println(len(names), pointers[p])
}

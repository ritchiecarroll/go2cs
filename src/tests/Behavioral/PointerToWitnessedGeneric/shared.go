package main

import (
	"fmt"

	"PointerToWitnessedGeneric/lib"
)

type leaf int

func (l leaf) Size() int { return int(l) }

func kind(v any) string {
	switch v.(type) {
	case *lib.Store[*num, *lib.Equal[*num]]:
		return "store of *num"
	case *lib.Store[*lib.Word, *lib.Equal[*lib.Word]]:
		return "store of *Word"
	}
	return "another type"
}

// shared: one Go type is one C# type, whichever package or generic function names it.
func shared() {
	fmt.Println(kind(lib.Made()), "/", kind(lib.Generic(&num{1})), "/", kind(lib.Generic(&lib.Word{S: "w"})))

	s := lib.Made().(*lib.Store[*lib.Word, *lib.Equal[*lib.Word]])
	s.Put(&lib.Word{S: "x"})
	fmt.Println(s.Comparator().Calls)

	o := lib.NewOuter[*num]()
	o.Store.Put(&num{7})
	_, there := o.Store.Put(&num{7})
	var same *lib.Store[*num, *lib.Equal[*num]] = o.Store
	fmt.Println(there, o.Own.Calls, same.Comparator() == &o.Own)

	x := &lib.Box[leaf]{In: 2}
	y := &lib.Box[*lib.Box[leaf]]{In: x}
	z := &lib.Box[*lib.Box[*lib.Box[leaf]]]{In: y}
	n := lib.Nest[leaf]{H: *y}
	n.H.In.In = 40
	fmt.Println(x.Size(), y.Size(), z.Size(), n.H.Size())
	fmt.Printf("%T\n%T\n", z, lib.Made())
}

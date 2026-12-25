// Structs with a method of their own named like another package's hidden method, beside the interface that has it.
package main

import (
	"fmt"

	"P55B/lib"
)

type mainLocker interface{ lock() string }

func useMain(m mainLocker) string { return "main:" + m.lock() }

type own1 struct{ lib.Holds }

func (own1) lock() string { return "main lock1" }

type own2 struct {
	*lib.HoldsLocker
	lib.HoldsTitler
}

func (own2) lock() string { return "main lock2" }

type own3 struct{ lib.HoldsLocker }

func (o own3) Title() string { return "own title" }
func (o *own3) lock() string { return "ptr main lock3" }

type mid struct{ lib.Locker }
type deep struct{ mid }

type shallow struct {
	lib.HoldsLocker
	deep
	lib.HoldsTitler
}

type field struct {
	lib.HoldsLocker
	lib.HoldsTitler
	Locker int
	Titler string
}

type over own2

func try(f func() string) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = fmt.Sprint("panic: ", r)
		}
	}()
	return f()
}

func main() {
	d, o, k := lib.Door{N: "d"}, lib.Door{N: "o"}, lib.Door{N: "k"}
	hl, ht := lib.HoldsLocker{Locker: o}, lib.HoldsTitler{Titler: d}
	a1 := own1{lib.Holds{Gate: d}}
	fmt.Println(1, lib.Use(a1), "|", lib.Use(&a1), "|", a1.lock(), "|", useMain(a1), "|", useMain(&a1), "|", lib.UseLocker(a1))
	a2 := own2{&hl, ht}
	fmt.Println(2, lib.Use(a2), "|", lib.Use(&a2), "|", a2.lock(), "|", useMain(a2), "|", useMain(&a2), "|", lib.UseLocker(&a2))
	a3 := own3{hl}
	fmt.Println(3, lib.Use(a3), "|", lib.Use(&a3), "|", a3.lock(), "|", useMain(&a3), "|", lib.UseLocker(a3), "|", lib.UseLocker(&a3))
	sh := shallow{hl, deep{mid{k}}, ht}
	fmt.Println(4, lib.Use(sh), "|", lib.Use(&sh), "|", lib.UseLocker(sh.deep), "|", lib.UseLocker(&sh.deep.mid))
	f := field{hl, ht, 1, "t"}
	fmt.Println(5, lib.Use(f), "|", lib.Use(&f), "|", f.Locker, f.Titler)
	ov := over(a2)
	fmt.Println(6, lib.Use(ov), "|", lib.Use(&ov), "|", lib.UseLocker(ov))
	n1 := own2{nil, ht}
	fmt.Println(7, try(func() string { return lib.Use(n1) }), "|", try(func() string { return lib.Use(&n1) }), "|", useMain(n1))
	n2 := own1{}
	fmt.Println(8, try(func() string { return lib.UseLocker(n2) }), "|", try(func() string { return lib.UseLocker(&n2) }), "|", useMain(&n2))
	for i, v := range []any{a1, &a1, a2, &a2, a3, &a3, sh, &sh, f, &f, ov, &ov} {
		g, isGate := v.(lib.Gate)
		m, isMain := v.(mainLocker)
		fmt.Print(i, " ", isGate, isMain)
		if isGate {
			fmt.Print(" ", lib.Use(g))
		}
		if isMain {
			fmt.Print(" ", useMain(m))
		}
		fmt.Println()
	}
}

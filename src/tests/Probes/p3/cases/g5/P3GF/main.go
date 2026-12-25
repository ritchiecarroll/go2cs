package main

import (
	"fmt"
	"hash/fnv"
	tm "time"
)

type count int

func (c count) String() string { return fmt.Sprintf("count(%d)", int(c)) }

// hash is hidden by the namespace of hash/fnv in package main.
type hash uint32

func (h hash) String() string { return fmt.Sprintf("hash(%d)", uint32(h)) }

func (h hash) next() func() hash {
	f := func() hash { return 7 }
	return func() hash { return f() + h }
}

func describe(v any) string { return fmt.Sprintf("%T %v", v, v) }
func kind(v any) string     { return fmt.Sprintf("%T", v) }

var pk = func() count { return 3 }

func generic[T any](v T) string {
	f := func() count { return 21 }
	return describe(f()) + " " + kind(f) + " " + kind(v)
}

func main() {
	type local int
	lf := func() local { return 4 }
	fmt.Println("local", lf(), kind(lf))

	named := func() (r count) { return 5 }
	fmt.Println("named result", describe(named()), kind(named))

	hf := func() hash { return 9 }
	fmt.Println("hidden", describe(hf()), kind(hf), describe(hash(1).next()()))

	al := func() tm.Duration { return 2500 }
	fmt.Println("import alias", describe(al()), kind(al))

	fmt.Println("package var", describe(pk()), kind(pk))
	fmt.Println("generic", generic("x"))

	now := func() count { return 6 }()
	fmt.Println("called at once", describe(now))

	var declared = func() count { return 13 }
	fmt.Println("var form", describe(declared()), kind(declared))

	a, b := func() count { return 14 }, func() hash { return 15 }
	fmt.Println("two at once", describe(a()), describe(b()), kind(a), kind(b))

	done := make(chan count, 1)
	sender := func() count { return 16 }
	go func() { done <- sender() }()
	fmt.Println("go", describe(<-done))

	func() {
		last := func() count { return 17 }
		defer func() { fmt.Println("deferred", describe(last())) }()
	}()

	sum := fnv.New32a()
	sum.Write([]byte("x"))
	fmt.Println("fnv", sum.Sum32())
}

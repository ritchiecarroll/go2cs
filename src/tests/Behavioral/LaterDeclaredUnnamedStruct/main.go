// A variable of an unnamed struct type, declared below its use or in another file, becomes an interface here.
package main

import (
	"fmt"

	"LaterDeclaredUnnamedStruct/lib"
)

type item struct{ n int }

func (i item) Name() string { return "item" }
func (i item) Size() int    { return i.n }

type counter struct{ n int }

func (c *counter) Name() string { c.n++; return fmt.Sprint("counter ", c.n) }

type output struct {
	both
	id int
}

func show(b both) string { return fmt.Sprint(b.Name(), " ", b.Size()) }

func pick(first bool) both {
	if first {
		return nop
	}

	return late
}

func main() {
	o := &output{both: nop, id: 3}
	fmt.Println(o.Name(), o.Size(), o.id)

	var b both = nop
	fmt.Println(b.Size(), b == both(nop), b == both(late))

	b = late
	fmt.Println(show(b), show(nop), show(pick(true)), show(pick(false)))

	// A pointer keeps the variable: a later write is seen.
	var p both = &late
	late.sizer = item{20}
	fmt.Println(show(p), show(b))

	list := []both{nop, late, &nop, item{5}}
	byName := map[string]both{"nop": nop}
	names := []namer{tick, tick}

	for _, one := range list {
		fmt.Print(one.Size(), " ")
	}

	fmt.Println(byName["nop"].Name(), names[0].Name(), names[1].Name())

	// The dynamic type is the unnamed struct itself.
	var a any = b
	_, isNop := a.(struct {
		namer
		sizer
	})
	fmt.Printf("%v %T\n", isNop, tick)

	// A struct with methods of its own only through a field of another package's interface.
	var n lib.Namer = far
	var s lib.Sizer = far
	fmt.Println(n.Name(), s.Size())

	// Another package's variable of an unnamed struct type.
	var m lib.Namer = lib.Pair
	fmt.Println(m.Name(), lib.Pair.Size())

	ch := make(chan both, 1)
	ch <- nop
	fmt.Println((<-ch).Size())
}

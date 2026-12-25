// P3 probe M2: an importer instantiates the library's idiom types and runs their methods.
package main

import (
	"fmt"

	"go2cs/P3M2/lib"
)

type thing struct{ n string }

func (t *thing) Name() string { return "thing " + t.n }

func main() {
	b := lib.Box[thing, *thing]{V: thing{"a"}}
	fmt.Println(lib.Local(), b.Size(), b.Ptr().Name(), b.Via().Name())
	b.Set(thing{"b"})
	p := b.Ptr()
	p.n = "c"
	fmt.Println(b.V.n, b.Via().Name())

	v := lib.Vals[thing, *thing]{{"x"}, {"y"}}
	v.At(1).n = "z"
	fmt.Println(v.Len(), v.At(0).Name(), v[1].n)

	lb := lib.Box[lib.Item, *lib.Item]{V: lib.Item{N: "i"}}
	fmt.Println(lb.Ptr().Name(), lb.Via().Name())
}

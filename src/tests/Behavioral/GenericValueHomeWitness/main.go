// A value type of the package that declares a generic constraint, whose methods settle the constraint only at the value
// type itself, a slice of its type parameter or not at all: `CloneableMap[K, V]` under `V Cloneable[V]`. Every package
// that names such an instantiation names one C# type for it, and the values pass between them.
package main

import (
	"fmt"
	"go2cs/GenericValueHomeWitness/dirty"
	"go2cs/GenericValueHomeWitness/mid"
)

type builder struct {
	dirs *dirty.Map[string, dirty.CloneableMap[string, string]]
	idx  *dirty.Map[string, dirty.CloneableMap[string, int]]
}

func main() {
	var b builder
	fmt.Println(b.dirs == nil)

	base := map[string]dirty.CloneableMap[string, string]{"d": {"f": "old"}}
	b.dirs = dirty.NewMap(base)
	b.dirs.Change("d", func(v dirty.CloneableMap[string, string]) { v["f"] = "new" })
	v, ok := b.dirs.Get("d")
	fmt.Println(v, ok, base["d"])

	b.idx = dirty.Default()
	mid.Bump(b.idx, "a")
	mid.Bump(dirty.Shared, "a")
	w, _ := b.idx.Get("a")
	fmt.Println(w, b.idx == dirty.Shared)

	l := dirty.Lists()
	c := l.Copy()
	c[0] = 9
	fmt.Println(c, l.V.Elems)
	var own dirty.Holder[dirty.List[string], []string]
	own.V.Elems = []string{"s"}
	fmt.Println(own.Copy())

	mid.Mark = dirty.Tagged()
	mid.Mark.V = "main"
	fmt.Println(mid.Mark.Name(), mid.Mark.U, dirty.Tagged().Name())
	fmt.Printf("%T\n%T\n%T\n", b.idx, own, mid.Mark)
	var a any = mid.Mark
	_, same := a.(dirty.Marked[dirty.Tag, int])
	fmt.Println(same)

	// The value at the constraint's own type, which an importer converts by its own adapter.
	var m dirty.Marker[int] = dirty.Tag("x")
	var n dirty.Marker[int] = dirty.Tag("x")
	seen := map[dirty.Marker[int]]int{m: 1}
	seen[n]++
	t, isTag := m.(dirty.Tag)
	fmt.Printf("%T %v %v %v %v %v\n", m, m == n, seen[m], m.Name(), t, isTag)
}

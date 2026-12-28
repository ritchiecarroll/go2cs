// A package named unlike its directory, with a directory below it that is named as the package and holds a package of
// that name: client-go's discovery/cached is `package memory`, and discovery/cached/memory is `package memory` too. Go
// tells them apart by their import paths. The first keeps its directory in its C# namespace, discovery.cached, with the
// class memory_package, and that is the full name the second has: a program that reached both stopped with CS0433. The
// package above now marks its directory, discovery.cachedΔ.
package main

import (
	"errors"
	"fmt"
	"reflect"

	above "ParentNamedAsChild/discovery/cached"
	"ParentNamedAsChild/discovery/cached/disk"
	below "ParentNamedAsChild/discovery/cached/memory"
	"ParentNamedAsChild/discovery/plain"
	boxes "ParentNamedAsChild/discovery/slice"
	"ParentNamedAsChild/discovery/slice/box"
)

// Getter is satisfied by the pointer types of both packages and by the value type of one.
type Getter interface{ Get(key string) string }

// both embeds a type of each package, of one name.
type both struct {
	*above.Store
	inner below.Store
}

func describe(name string, v any) {
	switch v.(type) {
	case *above.Store:
		fmt.Println(name, "is the store above")
	case *below.Store:
		fmt.Println(name, "is the store below")
	case above.Item:
		fmt.Println(name, "is an item above")
	case below.Item:
		fmt.Println(name, "is an item below")
	default:
		fmt.Println(name, "is neither")
	}
}

func main() {
	a, b := above.New(), below.New()
	a.Put("k", "above")
	b.Put("k", "below")

	for i, g := range []Getter{a, b, above.Item{Key: "k", Value: "v"}} {
		fmt.Printf("%d %T %s\n", i, g, g.Get("k"))
	}

	describe("a", a)
	describe("b", b)
	describe("an item", above.Item{})
	describe("an item", below.Item{})
	describe("a number", 1)

	fmt.Println(reflect.TypeOf(a) == reflect.TypeOf(b), reflect.TypeOf(a).String() == reflect.TypeOf(b).String())
	fmt.Println(reflect.TypeOf(*a).PkgPath(), reflect.TypeOf(*b).PkgPath())

	// The package above uses the one below, and hands its types on.
	fmt.Println(above.Below().Get("from above"), len(above.Copy(b)))
	var alias above.Lower = below.Item{Key: "x", Value: "y"}
	fmt.Println(alias.Key, alias.Value)

	w := both{Store: a}
	w.inner.Put("k", "inner")
	fmt.Println(w.Get("k"), w.inner.Get("k"))

	fmt.Println(errors.Is(above.ErrMissing, below.ErrMissing), above.ErrMissing, below.ErrMissing)
	fmt.Println(above.Map(func(i above.Item) string { return i.Key }, above.Item{Key: "p"}, above.Item{Key: "q"}))
	fmt.Println(disk.Open().Get("k"), plain.Name())

	// A directory whose name golib uses, with such a package below it.
	fmt.Println(boxes.Name(), box.Name())
}

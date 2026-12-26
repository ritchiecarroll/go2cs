// A map with an array key whose element is another map, a named array or a struct: the type of a value and the type
// written out are one, empty, nil or filled, under an alias or not.
package main

import (
	"fmt"
	"reflect"
)

type Grid [3]int

type Cell struct{ At [2]int }

type Two = map[[3]int]map[[2]byte]string

type ByGrid = map[[4]byte]Grid

func inner() {
	var none map[[3]int]map[[2]byte]string
	t := reflect.TypeFor[map[[3]int]map[[2]byte]string]()
	fmt.Println("two maps", reflect.TypeOf(none) == t, reflect.TypeOf(map[[3]int]map[[2]byte]string{}) == t,
		reflect.TypeOf(map[[3]int]map[[2]byte]string{{1}: {}}) == t, reflect.TypeOf(&none).Elem() == t)
	fmt.Println("two maps, alias", reflect.TypeOf(Two{}) == t, reflect.TypeOf(make(Two)) == t, reflect.TypeOf(Two(nil)) == t)
	fmt.Println(t.Key(), t.Key().Len(), reflect.Zero(t.Key()))

	g := reflect.TypeFor[ByGrid]()
	fmt.Println("named array", reflect.TypeOf(ByGrid{}) == g, reflect.TypeOf(map[[4]byte]Grid{}) == g, reflect.TypeOf(ByGrid(nil)) == g,
		reflect.TypeOf(ByGrid{{1}: {2}}) == g, g)
	m := reflect.MakeMap(g)
	m.SetMapIndex(reflect.Zero(g.Key()), reflect.Zero(g.Elem()))
	fmt.Println(m.Interface(), m.Type() == g)

	c := reflect.TypeFor[map[[2]int]Cell]()
	fmt.Println("struct", reflect.TypeOf(map[[2]int]Cell{}) == c, reflect.TypeOf(map[[2]int]Cell(nil)) == c, c)

	names := map[reflect.Type]string{t: "two maps", g: "named array", c: "struct"}
	fmt.Printf("%q %q %q\n", names[reflect.TypeOf(Two{})], names[reflect.TypeOf(ByGrid{})], names[reflect.TypeOf(map[[2]int]Cell{})])
}

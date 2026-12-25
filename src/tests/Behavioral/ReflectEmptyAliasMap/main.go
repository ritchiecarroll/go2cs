// A map that has no entry and is made under the name of an alias has the type its alias stands for: the lengths
// of the arrays in its key and its element come from the alias's own text.
package main

import (
	"fmt"
	"reflect"

	"ReflectEmptyAliasMap/lib"
)

type ID = [16]byte

type Set = map[[16]byte]bool

type SetOfID = map[ID]bool

type Points = map[string][2]int

type Table = map[[4]byte][3]int

type Keyed[K comparable] = map[K]string

type Again = Set

type Box struct {
	Seen Set
	At   Points
}

func same(name string, v any, t reflect.Type) {
	u := reflect.TypeOf(v)
	fmt.Println(name, u == t, u)
}

func literals() {
	same("set", Set{}, reflect.TypeFor[Set]())
	same("set, written out", Set{}, reflect.TypeFor[map[[16]byte]bool]())
	same("set with an entry", Set{{1}: true}, reflect.TypeFor[Set]())
	same("set of an alias", SetOfID{}, reflect.TypeFor[Set]())
	same("points", Points{}, reflect.TypeFor[Points]())
	same("points with an entry", Points{"a": {1, 2}}, reflect.TypeFor[Points]())
	same("table", Table{}, reflect.TypeFor[Table]())
	same("alias of an alias", Again{}, reflect.TypeFor[Set]())
	same("generic alias", Keyed[[2]int]{}, reflect.TypeFor[Keyed[[2]int]]())
	same("another package", lib.Set{}, reflect.TypeFor[lib.Set]())
	same("another package's points", lib.Points{}, reflect.TypeFor[lib.Points]())
	same("another package's generic alias", lib.Keyed[[5]int8]{}, reflect.TypeFor[lib.Keyed[[5]int8]]())
	same("made in another package", lib.New(), reflect.TypeFor[Set]())
}

func made() {
	same("made set", make(Set), reflect.TypeFor[Set]())
	same("made set with room", make(Set, 4), reflect.TypeFor[Set]())
	same("made points", make(Points), reflect.TypeFor[Points]())
	same("made table", make(Table), reflect.TypeFor[Table]())
	same("made generic alias", make(Keyed[[2]int]), reflect.TypeFor[Keyed[[2]int]]())
	same("made from another package", make(lib.Set), reflect.TypeFor[lib.Set]())
	same("made from another package's generic alias", make(lib.Keyed[[5]int8]), reflect.TypeFor[lib.Keyed[[5]int8]]())
}

func local() {
	type Seen = map[[3]int]string
	same("local", Seen{}, reflect.TypeFor[Seen]())
	same("made local", make(Seen), reflect.TypeFor[Seen]())
}

func uses() {
	names := map[reflect.Type]string{reflect.TypeFor[Set](): "set", reflect.TypeFor[Points](): "points"}
	fmt.Printf("%q %q %q\n", names[reflect.TypeOf(Set{})], names[reflect.TypeOf(make(Set))], names[reflect.TypeOf(Points{})])

	s := Set{}
	same("variable", s, reflect.TypeFor[Set]())
	s[ID{1}] = true
	same("filled", s, reflect.TypeFor[Set]())
	delete(s, ID{1})
	same("emptied", s, reflect.TypeFor[Set]())

	b := Box{Seen: Set{}, At: make(Points)}
	t := reflect.TypeFor[Box]()
	same("field", b.Seen, t.Field(0).Type)
	same("second field", b.At, t.Field(1).Type)

	p := &Set{}
	same("pointer", p, reflect.TypeFor[*Set]())
	fmt.Println(len(Set{}), len(*p), reflect.TypeOf(Set{}).Key().Len(), reflect.TypeOf(Points{}).Elem().Len())
	fmt.Println(reflect.DeepEqual(any(Set{}), any(map[[16]byte]bool{})), reflect.DeepEqual(b, Box{make(Set), Points{}}))

	list := []Set{{}, nil, {ID{2}: true}}
	fmt.Println(len(list), list[0] == nil, list[1] == nil, reflect.TypeOf(list[0]) == reflect.TypeOf(list[2]))
	byName := map[string]Points{"empty": {}}
	fmt.Println(reflect.TypeOf(byName["empty"]) == reflect.TypeFor[Points]())
}

func main() {
	literals()
	made()
	local()
	uses()
	inner()
}

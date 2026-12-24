// ReflectDefinedContainerDims: a DEFINED slice, map, chan or func type whose element chain reaches an
// unnamed array (as an element or a map key) carries that array's length in its own type. go2cs spells
// every [N]E as one array<E>, so the length has to ride the defined type itself; read from a value and
// from the type alone, each route must answer Go's length and one descriptor per Go type.
package main

import (
	"fmt"
	"reflect"
)

type quad [4]int32

type S [][3]int
type SP []*[2][3]int
type MS map[string][]*[3]int
type MK map[[2]int]int
type C chan [3]int
type F func([3]int)
type S2 []S
type T struct{ X S }
type SQ []quad
type SQ2 [][2]quad
type SM []map[[2]int]bool
type SA [][2]map[[3]int]bool
type AM [2]map[[3]int]bool
type CK chan []*map[[2]int]bool
type AM2 [2][3]map[[4]int]bool
type CR <-chan map[[2]int]bool

// A struct field of a defined type carries the key dims its declaration states.
type FM []map[[2]int]bool
type PFM struct{ F FM }

func l(t reflect.Type) (s string) {
	defer func() {
		if recover() != nil {
			s = "PANIC"
		}
	}()
	return fmt.Sprint(t.Len())
}

func row(name string, v, ty reflect.Type, walk func(reflect.Type) reflect.Type) {
	fmt.Println(name, "eq", v == ty, "len", l(walk(v)), l(walk(ty)), v.String())
}

func main() {
	elem := func(t reflect.Type) reflect.Type { return t.Elem() }
	elem3 := func(t reflect.Type) reflect.Type { return t.Elem().Elem().Elem() }
	key := func(t reflect.Type) reflect.Type { return t.Key() }
	in0 := func(t reflect.Type) reflect.Type { return t.In(0) }
	elemKey := func(t reflect.Type) reflect.Type { return t.Elem().Key() }

	row("S", reflect.TypeOf(S{{1, 2, 3}}), reflect.TypeFor[S](), elem)
	row("S nil", reflect.TypeOf(S(nil)), reflect.TypeFor[S](), elem)
	row("SP", reflect.TypeOf(SP{nil}), reflect.TypeFor[SP](), elem3)
	row("MS", reflect.TypeOf(MS{"a": nil}), reflect.TypeFor[MS](), elem3)
	row("MK", reflect.TypeOf(MK{{1, 2}: 3}), reflect.TypeFor[MK](), key)
	row("MK nil", reflect.TypeOf(MK(nil)), reflect.TypeFor[MK](), key)
	row("C", reflect.TypeOf(make(C)), reflect.TypeFor[C](), elem)
	row("F", reflect.TypeOf(F(func([3]int) {})), reflect.TypeFor[F](), in0)
	row("F nil", reflect.TypeOf(F(nil)), reflect.TypeFor[F](), in0)
	row("S2", reflect.TypeOf(S2{{{1, 2, 3}}}), reflect.TypeFor[S2](), func(t reflect.Type) reflect.Type { return t.Elem().Elem() })
	row("T.X", reflect.TypeOf(T{}).Field(0).Type, reflect.TypeFor[S](), elem)
	row("[]S elem", reflect.TypeOf([]S{nil}).Elem(), reflect.TypeFor[S](), elem)
	row("SliceOf(S)", reflect.SliceOf(reflect.TypeFor[S]()), reflect.TypeOf([]S{{{1, 2, 3}}}), func(t reflect.Type) reflect.Type { return t.Elem().Elem() })
	row("SQ", reflect.TypeOf(SQ{{}}), reflect.TypeFor[SQ](), elem)
	row("SQ2", reflect.TypeOf(SQ2{{}}), reflect.TypeFor[SQ2](), func(t reflect.Type) reflect.Type { return t.Elem().Elem() })
	fmt.Println("SQ2 outer", l(reflect.TypeFor[SQ2]().Elem()))
	// A map key inside the element chain. (A func parameter there is a known issue, pinned by the converter test.)
	row("SM", reflect.TypeOf(SM{{{1, 2}: true}}), reflect.TypeFor[SM](), elemKey)
	row("SM nil", reflect.TypeOf(SM(nil)), reflect.TypeFor[SM](), elemKey)
	row("SA", reflect.TypeOf(SA{{}}), reflect.TypeFor[SA](), func(t reflect.Type) reflect.Type { return t.Elem().Elem().Key() })
	row("AM", reflect.TypeOf(AM{}), reflect.TypeFor[AM](), elemKey)
	row("CK", reflect.TypeOf(make(CK)), reflect.TypeFor[CK](), func(t reflect.Type) reflect.Type { return t.Elem().Elem().Elem().Key() })
	row("AM2", reflect.TypeOf(AM2{}), reflect.TypeFor[AM2](), func(t reflect.Type) reflect.Type { return t.Elem().Elem().Key() })
	row("CR", reflect.TypeOf(CR(nil)), reflect.TypeFor[CR](), elemKey)
	row("PFM.F", reflect.TypeFor[PFM]().Field(0).Type, reflect.TypeFor[FM](), elemKey)

	// Values built from the type alone.
	fmt.Println("New(S elem)", reflect.New(reflect.TypeFor[S]().Elem()).Elem().Len())
	s := reflect.MakeSlice(reflect.TypeFor[S](), 2, 2)
	s.Index(1).Index(2).SetInt(7)
	fmt.Println("MakeSlice(S)", s.Index(0).Len(), s.Interface())
	m := reflect.MakeMap(reflect.TypeFor[MS]())
	m.SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf([]*[3]int{{4, 5, 6}}))
	fmt.Println("MakeMap(MS)", m.Len(), *m.Interface().(MS)["k"][0])
	fmt.Println("Zero(T)", reflect.Zero(reflect.TypeFor[T]()).Interface())

	overDefined()
}

// a type declared over a defined container has the container's lengths
type (
	Rows   [][2]int8
	Rows2  Rows
	Rows3  Rows2
	ByKey  map[string][2]int8
	ByKey2 ByKey
	Keyed  map[[2]int8]int
	Keyed2 Keyed
	Feed   chan [2]int8
	Feed2  Feed
	Ref    *[2]int8
	Ref2   Ref
	None   [][0]int
	None2  None
)

func same[T any](name string, value T) {
	var zero T
	t := reflect.TypeOf(value)
	fmt.Println(name, t == reflect.TypeOf(zero), t.Elem(), reflect.TypeOf(zero).Elem(), reflect.TypeFor[[]T]().Elem() == t)
}

func overDefined() {
	same("Rows2", Rows2{{1}})
	same("Rows3", Rows3{})
	same("ByKey2", ByKey2{"a": {1}})
	same("Keyed2", Keyed2{{1}: 1})
	same("Feed2", make(Feed2))
	same("Ref2", Ref2(&[2]int8{}))
	same("None2", None2{{}})
	fmt.Println(reflect.TypeFor[Rows3]().Elem(), reflect.TypeFor[ByKey2]().Elem(), reflect.TypeFor[Keyed2]().Key(), reflect.TypeFor[Feed2]().Elem(), reflect.TypeFor[Ref2]().Elem(), reflect.TypeFor[None2]().Elem())
	fmt.Printf("%#v %#v\n", []Rows2{{{1}}}, []ByKey2{{"a": {1}}, nil})
	fmt.Println(reflect.MakeSlice(reflect.TypeFor[Rows3](), 1, 1), reflect.New(reflect.TypeFor[Keyed2]().Key()).Elem())
	names := map[reflect.Type]string{reflect.TypeFor[ByKey2](): "ByKey2"}
	fmt.Println(names[reflect.TypeOf(ByKey2{"a": {1}})])
}

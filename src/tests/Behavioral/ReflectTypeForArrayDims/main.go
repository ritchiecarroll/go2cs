// ReflectTypeForArrayDims guards reflect.TypeFor[X]() where X is a CONCRETE type holding an
// UNNAMED array: [4]int32, [2][3]byte, [0]int, and an array reached through a pointer, a slice, a
// map value, a channel or a second array.
//
// C# spells every Go [N]T as one array<T>, so a descriptor built from the type argument alone has
// no length, and reflect.TypeFor refused by name for every one of these. Go's own TypeFor body is
// TypeOf((*X)(nil)).Elem(), and the typed nil carries X's dims, so the converter emits that body at
// the call site. Each row prints String, the level-by-level chain with every array's Len, and Size,
// then asserts the result IS the reflect.Type rebuilt with ArrayOf/SliceOf/MapOf/ChanOf/PointerTo.
//
// The named-array, struct and plain rows are controls: their descriptor never needed the call
// site. Two shapes keep today's TypeFor and either answer as Go does or refuse by name; either reads
// ok. The map-KEY row is one the typed nil cannot carry (the nil's walk follows a map's value, not
// its key). An array OF a named array ([2]quad) is the other: its typed nil would carry the named
// element's length too, and golib's reflect.New and Zero follow that cargo into the named element.
package main

import (
	"fmt"
	"reflect"
	"strings"
)

type quad [4]int32

type rec struct{ A [3]byte }

var i32 = reflect.TypeOf(int32(0))

func chain(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Array:
		return fmt.Sprintf("[%d]%s", t.Len(), chain(t.Elem()))
	case reflect.Pointer:
		return "*" + chain(t.Elem())
	case reflect.Slice:
		return "[]" + chain(t.Elem())
	case reflect.Chan:
		return "chan " + chain(t.Elem())
	case reflect.Map:
		return "map[" + chain(t.Key()) + "]" + chain(t.Elem())
	}
	return t.Kind().String()
}

func check(name string, f func() reflect.Type, want reflect.Type) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%-24s panic: %v\n", name, r)
		}
	}()
	t := f()
	fmt.Printf("%-24s %-22s %-22s size=%-3d same=%v\n", name, t.String(), chain(t), t.Size(), t == want)
}

func line(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%-24s panic: %v\n", name, r)
		}
	}()
	fmt.Printf("%-24s %v\n", name, f())
}

// answersOrRefuses reads ok when t is want with the chain wantChain, or when reading it refuses by
// name. The chain is read first: a refusal comes from a length, never from the comparison.
func answersOrRefuses(name string, f func() reflect.Type, want reflect.Type, wantChain string) {
	defer func() {
		if r := recover(); r != nil {
			if s := fmt.Sprint(r); strings.HasPrefix(s, "runtime error: ") && strings.Contains(s, "is not known") {
				fmt.Printf("%-24s ok\n", name)
				return
			}
			fmt.Printf("%-24s panic: %v\n", name, r)
		}
	}()
	t := f()
	if c := chain(t); c != wantChain || t != want {
		fmt.Printf("%-24s WRONG: %v %s\n", name, t, c)
		return
	}
	fmt.Printf("%-24s ok\n", name)
}

func main() {
	a4 := reflect.ArrayOf(4, i32)
	b3 := reflect.ArrayOf(3, reflect.TypeOf(byte(0)))

	fmt.Println("unnamed arrays:")
	check("[4]int32", func() reflect.Type { return reflect.TypeFor[[4]int32]() }, a4)
	check("[2][3]byte", func() reflect.Type { return reflect.TypeFor[[2][3]byte]() }, reflect.ArrayOf(2, b3))
	check("[0]int", func() reflect.Type { return reflect.TypeFor[[0]int]() }, reflect.ArrayOf(0, reflect.TypeOf(0)))
	check("*[4]int32", func() reflect.Type { return reflect.TypeFor[*[4]int32]() }, reflect.PointerTo(a4))
	check("[][4]int32", func() reflect.Type { return reflect.TypeFor[[][4]int32]() }, reflect.SliceOf(a4))
	check("map[string][4]int32", func() reflect.Type { return reflect.TypeFor[map[string][4]int32]() }, reflect.MapOf(reflect.TypeOf(""), a4))
	check("chan [3]byte", func() reflect.Type { return reflect.TypeFor[chan [3]byte]() }, reflect.ChanOf(reflect.BothDir, b3))
	check("[2]*[3]byte", func() reflect.Type { return reflect.TypeFor[[2]*[3]byte]() }, reflect.ArrayOf(2, reflect.PointerTo(b3)))

	fmt.Println("built from TypeFor:")
	check("New([4]int32).Elem()", func() reflect.Type { return reflect.New(reflect.TypeFor[[4]int32]()).Elem().Type() }, a4)
	check("Zero([2][3]byte)", func() reflect.Type { return reflect.Zero(reflect.TypeFor[[2][3]byte]()).Type() }, reflect.ArrayOf(2, b3))
	line("New([4]int32).Elem().Len()", func() any { return reflect.New(reflect.TypeFor[[4]int32]()).Elem().Len() })
	line("TypeFor == TypeOf(value)", func() any { return reflect.TypeFor[[4]int32]() == reflect.TypeOf([4]int32{}) })

	fmt.Println("controls:")
	check("quad", func() reflect.Type { return reflect.TypeFor[quad]() }, reflect.TypeOf(quad{}))
	check("rec", func() reflect.Type { return reflect.TypeFor[rec]() }, reflect.TypeOf(rec{}))
	check("int32", func() reflect.Type { return reflect.TypeFor[int32]() }, i32)

	fmt.Println("kept TypeFor (answers or refuses by name):")
	answersOrRefuses("map[[2]int32]bool", func() reflect.Type { return reflect.TypeFor[map[[2]int32]bool]() },
		reflect.MapOf(reflect.ArrayOf(2, i32), reflect.TypeOf(true)), "map[[2]int32]bool")
	answersOrRefuses("[2]quad", func() reflect.Type { return reflect.TypeFor[[2]quad]() },
		reflect.ArrayOf(2, reflect.TypeOf(quad{})), "[2][4]int32")
}

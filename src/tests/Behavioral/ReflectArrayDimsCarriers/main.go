// ReflectArrayDimsCarriers: the array lengths reflect reads where C# spells every [N]T as array<T>.
//
// A map KEY's lengths ride a typed nil pointer to the map (reflect.TypeFor, a conversion, a declared nil,
// the empty-interface boundary) and a live pointer reads them from the map it points at. The other sections
// are guards for routes that already answer as Go does: a non-empty interface holding an array, a DEFINED
// pointer type over an array, and a pointer to an array converted from unsafe.Pointer. The last section is an EMPTY
// array of arrays: it has no element to read the inner length from, and its own length is 0 all the same.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type quad [4]int

type I interface{ M() int }

type Arr4 [4]int

func (a Arr4) M() int { return len(a) }

type G[T any] [3]T

func (g G[T]) M() int { return len(g) }

type SA struct{ a [5]int16 }

func (s SA) M() int { return len(s.a) }

type SP struct{ p *[6]byte }

func (s SP) M() int { return 0 }

type P *[4]int

type holder struct {
	pm *map[[2]int32]bool
}

func line(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC")
		}
	}()
	fmt.Println(name, f())
}

func keyOf(t reflect.Type) string {
	return fmt.Sprint(t.String(), " key len ", t.Key().Len())
}

func main() {
	fmt.Println("map key, through a typed nil or a pointer:")
	line("TypeFor[map[[2]quad]int]", func() any { return keyOf(reflect.TypeFor[map[[2]quad]int]()) })
	line("TypeFor[map[[2]quad]int] key elem len", func() any { return reflect.TypeFor[map[[2]quad]int]().Key().Elem().Len() })
	line("TypeFor[map[[3]byte]string]", func() any { return keyOf(reflect.TypeFor[map[[3]byte]string]()) })
	line("TypeFor[map[[2]int32][3]byte] elem len", func() any { return reflect.TypeFor[map[[2]int32][3]byte]().Elem().Len() })
	line("TypeFor[map[[2]int32][3]byte]", func() any { return keyOf(reflect.TypeFor[map[[2]int32][3]byte]()) })
	line("TypeFor[*map[[2]int32]bool].Elem()", func() any { return keyOf(reflect.TypeFor[*map[[2]int32]bool]().Elem()) })
	line("TypeFor == TypeOf(make)", func() any { return reflect.TypeFor[map[[3]byte]string]() == reflect.TypeOf(make(map[[3]byte]string)) })
	line("MapOf(TypeFor key) == TypeFor", func() any {
		return reflect.MapOf(reflect.TypeFor[[3]byte](), reflect.TypeFor[string]()) == reflect.TypeFor[map[[3]byte]string]()
	})
	line("MakeMap(TypeFor) SetMapIndex", func() any {
		v := reflect.MakeMap(reflect.TypeFor[map[[3]byte]string]())
		v.SetMapIndex(reflect.ValueOf([3]byte{1, 2, 3}), reflect.ValueOf("x"))
		return v.Len()
	})
	line("(*map[[2]int32]bool)(nil)", func() any { return keyOf(reflect.TypeOf((*map[[2]int32]bool)(nil)).Elem()) })
	var pm *map[[2]int32]bool
	line("var pm *map[[2]int32]bool", func() any { return keyOf(reflect.TypeOf(pm).Elem()) })
	var h holder
	line("field pm into any", func() any { return keyOf(reflect.TypeOf(h.pm).Elem()) })
	m := make(map[[2]int32]bool)
	line("TypeOf(&m).Elem()", func() any { return keyOf(reflect.TypeOf(&m).Elem()) })
	pp := &m
	line("TypeOf(&pp).Elem().Elem()", func() any { return keyOf(reflect.TypeOf(&pp).Elem().Elem()) })
	h.pm = &m
	line("live field pm into any", func() any { return keyOf(reflect.TypeOf(h.pm).Elem()) })

	fmt.Println("non-empty interface:")
	var i I = Arr4{}
	line("I = Arr4{} len", func() any { return reflect.TypeOf(i).Len() })
	i = G[int]{}
	line("I = G[int]{}", func() any { return fmt.Sprint(reflect.TypeOf(i).String(), " len ", reflect.TypeOf(i).Len()) })
	i = SA{}
	line("I = SA{} field len", func() any { return reflect.TypeOf(i).Field(0).Type.Len() })
	i = SP{}
	line("I = SP{} field elem len", func() any { return reflect.TypeOf(i).Field(0).Type.Elem().Len() })
	line("I = SP{} ValueOf field elem len", func() any { return reflect.ValueOf(i).Field(0).Type().Elem().Len() })
	var ip I = (*Arr4)(nil)
	line("I = (*Arr4)(nil) elem len", func() any { return reflect.TypeOf(ip).Elem().Len() })

	fmt.Println("defined pointer type:")
	var p P
	line("var p P", func() any { return reflect.TypeOf(p).String() })
	line("var p P elem len", func() any { return reflect.TypeOf(p).Elem().Len() })
	line("TypeFor[P] elem len", func() any { return reflect.TypeFor[P]().Elem().Len() })
	line("P(&[4]int{..}) elem len", func() any { return reflect.TypeOf(P(&[4]int{1, 2, 3, 4})).Elem().Len() })
	line("P(nil) elem len", func() any { return reflect.TypeOf(P(nil)).Elem().Len() })

	fmt.Println("pointer to an array from unsafe.Pointer:")
	var a1 [4]*int
	x := 7
	a1[2] = &x
	q1 := (*[4]*int)(unsafe.Pointer(&a1))
	line("(*[4]*int) elem len", func() any { return reflect.TypeOf(q1).Elem().Len() })
	line("(*[4]*int) len, read", func() any { return fmt.Sprint(len(*q1), " ", *q1[2]) })
	a2 := [2]string{"x", "y"}
	q2 := (*[2]string)(unsafe.Pointer(&a2))
	line("(*[2]string) elem len", func() any { return reflect.TypeOf(q2).Elem().Len() })
	q2[1] = "z"
	line("(*[2]string) write lands", func() any { return a2[1] })
	var a3 [2][3]int32
	q3 := (*[2][3]int32)(unsafe.Pointer(&a3))
	line("(*[2][3]int32) elem", func() any {
		t := reflect.TypeOf(q3).Elem()
		return fmt.Sprint(t.String(), " size ", t.Size(), " len ", t.Len())
	})
	line("(*[2][3]int32) elem elem len", func() any { return reflect.TypeOf(q3).Elem().Elem().Len() })
	q3[1][2] = 9
	line("(*[2][3]int32) write lands", func() any { return a3[1][2] })
	line("(*[2][3]int32) ValueOf index len", func() any { return reflect.ValueOf(q3).Elem().Index(1).Len() })

	fmt.Println("an empty array of arrays:")
	e := [0][2]int{}
	line("[0][2]int len", func() any { return reflect.TypeOf(e).Len() })
	line("[0][2]int zero, new", func() any {
		return fmt.Sprint(reflect.Zero(reflect.TypeOf(e)).Len(), reflect.New(reflect.TypeOf(e)).Elem().Len())
	})
	line("[2][0][3]int", func() any {
		t := reflect.TypeOf([2][0][3]int{})
		return fmt.Sprint(t.Len(), t.Elem().Len())
	})
	line("[0]T", func() any { return fmt.Sprint(emptyLen[int](), emptyLen[[2]int](), emptyLen[quad]()) })
	line("array of a named one", func() any { return fmt.Sprintf("%T %d", [2]hollow{}, reflect.TypeOf([2]hollow{}).Len()) })
	line("a named one", func() any { return fmt.Sprintf("%T %v %#v", hollow{}, hollow{}, hollow{}) })
	line("a named one len, elem", func() any {
		t := reflect.TypeOf(hollow{})
		return fmt.Sprint(t.Len(), t.Elem(), reflect.ValueOf(hollow{}).Len(), reflect.DeepEqual(hollow{}, hollow{}))
	})
	line("a named one, empty inside", func() any { return fmt.Sprintf("%T %v %v", inner{}, inner{}, reflect.TypeOf(inner{}).Elem()) })
	line("a field of a named one", func() any { return fmt.Sprintf("%+v", struct{ H hollow }{}) })
}

type hollow [0][2]rune
type inner [2][0][3]string

func emptyLen[T any]() int {
	var v [0]T
	return reflect.TypeOf(v).Len()
}

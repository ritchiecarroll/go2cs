package main

import (
	"fmt"
	"reflect"
)

type N4 [4]int32

type S struct{ A [3]byte }

// desc walks the element chain and prints each array length, so a missing dim shows where it is lost.
func desc(t reflect.Type) string {
	s := t.Kind().String()
	switch t.Kind() {
	case reflect.Array:
		return fmt.Sprintf("%s[%d]{%s}", s, t.Len(), desc(t.Elem()))
	case reflect.Pointer, reflect.Slice:
		return s + "{" + desc(t.Elem()) + "}"
	case reflect.Map:
		return s + "{" + desc(t.Key()) + ":" + desc(t.Elem()) + "}"
	}
	return s
}

func show(name string, f func() reflect.Type) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: panic %v\n", name, r)
		}
	}()
	t := f()
	fmt.Printf("%s: %s %s size=%d\n", name, t.String(), desc(t), t.Size())
}

func main() {
	show("TypeFor[[4]int32]", func() reflect.Type { return reflect.TypeFor[[4]int32]() })
	show("TypeFor[[2][3]byte]", func() reflect.Type { return reflect.TypeFor[[2][3]byte]() })
	show("TypeFor[[0]int]", func() reflect.Type { return reflect.TypeFor[[0]int]() })
	show("TypeFor[*[4]int32]", func() reflect.Type { return reflect.TypeFor[*[4]int32]() })
	show("TypeFor[[][4]int32]", func() reflect.Type { return reflect.TypeFor[[][4]int32]() })
	show("TypeFor[map[string][4]int32]", func() reflect.Type { return reflect.TypeFor[map[string][4]int32]() })
	show("TypeFor[map[[2]int]bool]", func() reflect.Type { return reflect.TypeFor[map[[2]int]bool]() })
	show("TypeFor[[2]*[3]int]", func() reflect.Type { return reflect.TypeFor[[2]*[3]int]() })
	show("TypeFor[N4]", func() reflect.Type { return reflect.TypeFor[N4]() })
	show("TypeFor[S]", func() reflect.Type { return reflect.TypeFor[S]() })
	show("TypeFor[int]", func() reflect.Type { return reflect.TypeFor[int]() })
	show("control TypeOf((*[4]int32)(nil)).Elem()", func() reflect.Type { return reflect.TypeOf((*[4]int32)(nil)).Elem() })
	show("New(TypeFor[[4]int32]).Elem()", func() reflect.Type { return reflect.New(reflect.TypeFor[[4]int32]()).Elem().Type() })
	show("Zero(TypeFor[[2][3]byte])", func() reflect.Type { return reflect.Zero(reflect.TypeFor[[2][3]byte]()).Type() })
	show("ArrayOf(4,int32)==TypeFor", func() reflect.Type {
		fmt.Printf("  equal=%v\n", reflect.ArrayOf(4, reflect.TypeFor[int32]()) == reflect.TypeFor[[4]int32]())
		return reflect.TypeFor[[4]int32]()
	})
}

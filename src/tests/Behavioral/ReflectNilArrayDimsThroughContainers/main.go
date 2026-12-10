// ReflectNilArrayDimsThroughContainers guards a typed NIL pointer whose pointee reaches an array
// through a slice, a map value, a channel or a second pointer -- *[][4]T, *map[K][4]T,
// *map[K]*[4]T, *chan [5]T -- at every position the converter stamps a nil's array dims: an
// explicit conversion, a local and a field assignment, a return and a call argument.
//
// C# spells every Go [N]T as one array<T>, so the bridge carries array lengths as positional dims
// cargo on the descriptor: a slice, pointer, map or channel hands its dims down unshifted and an
// array consumes the head. A nil has no value to measure at any depth, so every array along the
// element chain must ride the nil itself. The converter's walk stopped at the first slice, map or
// channel and stamped nothing, so (*[][4]int32)(nil)'s Elem().Elem() was an array with no length:
// its Len read 0 and its Size 0, where Go answers 4 and 16.
//
// Each row prints String, the level-by-level chain and the innermost array's Size, then rebuilds
// the type from its leaf with ArrayOf/SliceOf/MapOf/ChanOf/PointerTo and asserts it IS the same
// reflect.Type. The named-array and struct rows are controls: their dims come from their own
// declarations, not from the nil.
//
// The last section takes reflect.New and reflect.Zero of an array type named only as a type
// argument. Go builds a [4]int32, and so does the C# side now that TypeFor emits Go's own body
// (ReflectTypeForArrayDims); a refusal by name still reads ok. A silent 0-length array does not.
package main

import (
	"fmt"
	"reflect"
	"strings"
)

type quad [4]int32

type box struct{ a [4]int32 }

type holder struct{ m *map[string][4]int32 }

// chain spells t level by level: each array with its length, each pointer, slice, map and channel
// by kind, down to the first type that is none of those.
func chain(t reflect.Type) string {
	var b strings.Builder
	for depth := 0; depth < 8; depth++ {
		switch t.Kind() {
		case reflect.Array:
			fmt.Fprintf(&b, "[%d]", t.Len())
		case reflect.Pointer:
			b.WriteString("*")
		case reflect.Slice:
			b.WriteString("[]")
		case reflect.Map:
			fmt.Fprintf(&b, "map[%s]", t.Key())
		case reflect.Chan:
			b.WriteString("chan ")
		default:
			b.WriteString(t.Kind().String())
			return b.String()
		}
		t = t.Elem()
	}
	return b.String()
}

// innermostArray follows Elem until the first array and returns it, or nil.
func innermostArray(t reflect.Type) reflect.Type {
	for depth := 0; depth < 8; depth++ {
		switch t.Kind() {
		case reflect.Array:
			return t
		case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Chan:
			t = t.Elem()
		default:
			return nil
		}
	}
	return nil
}

func show(name string, t, want reflect.Type) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%-30s panic: %v\n", name, r)
		}
	}()
	size := uintptr(0)
	if a := innermostArray(t); a != nil {
		size = a.Size()
	}
	fmt.Printf("%-30s %-24s %-28s size %d same %v\n", name, t, chain(t), size, t == want)
}

var i32 = reflect.TypeOf(int32(0))
var str = reflect.TypeOf("")
var a4 = reflect.ArrayOf(4, i32)

func retSliceArray() *[][4]int32 { return nil }

func retMapPtrArray() *map[string]*[4]int32 { return nil }

func argChanArray(p *chan [5]byte) reflect.Type { return reflect.TypeOf(p) }

func argSliceArray(p *[][4]int32) reflect.Type { return reflect.TypeOf(p) }

// lenOrRefusal prints ok when f answers want, or when it refuses by name with a runtime error that
// says the length is not known. Go answers; the C# side cannot see the length of an array type named
// only as a type argument and refuses. A silent wrong length -- the 0-length array New and Zero used
// to build -- prints the length it read.
func lenOrRefusal(name string, want int, f func() int) {
	defer func() {
		if r := recover(); r != nil {
			s := fmt.Sprint(r)
			if strings.HasPrefix(s, "runtime error: ") && strings.Contains(s, "is not known") {
				fmt.Printf("%-44s ok\n", name)
				return
			}
			fmt.Printf("%-44s panic: %v\n", name, r)
		}
	}()
	if n := f(); n != want {
		fmt.Printf("%-44s WRONG: len %d, want %d\n", name, n, want)
		return
	}
	fmt.Printf("%-44s ok\n", name)
}

func main() {
	sliceA4 := reflect.PointerTo(reflect.SliceOf(a4))
	mapA4 := reflect.PointerTo(reflect.MapOf(str, a4))
	mapPA4 := reflect.PointerTo(reflect.MapOf(str, reflect.PointerTo(a4)))
	chanA5 := reflect.PointerTo(reflect.ChanOf(reflect.BothDir, reflect.ArrayOf(5, reflect.TypeOf(byte(0)))))
	sliceSliceA4 := reflect.PointerTo(reflect.SliceOf(reflect.SliceOf(a4)))
	ptrPtrSlice := reflect.PointerTo(reflect.PointerTo(reflect.SliceOf(reflect.ArrayOf(2, a4))))

	fmt.Println("conversion:")
	show("(*[][4]int32)(nil)", reflect.TypeOf((*[][4]int32)(nil)), sliceA4)
	show("(*map[string][4]int32)(nil)", reflect.TypeOf((*map[string][4]int32)(nil)), mapA4)
	show("(*map[string]*[4]int32)(nil)", reflect.TypeOf((*map[string]*[4]int32)(nil)), mapPA4)
	show("(*chan [5]byte)(nil)", reflect.TypeOf((*chan [5]byte)(nil)), chanA5)
	show("(*[][][4]int32)(nil)", reflect.TypeOf((*[][][4]int32)(nil)), sliceSliceA4)
	show("(**[][2][4]int32)(nil)", reflect.TypeOf((**[][2][4]int32)(nil)), ptrPtrSlice)

	fmt.Println("assign, field, return, argument:")
	var h holder
	h.m = nil
	show("field assign", reflect.TypeOf(h.m), mapA4)
	var w *[][][4]int32
	w = nil
	show("assign", reflect.TypeOf(w), sliceSliceA4)
	show("return *[][4]int32", reflect.TypeOf(retSliceArray()), sliceA4)
	show("return *map[..]*[4]", reflect.TypeOf(retMapPtrArray()), mapPA4)
	show("argument *chan [5]byte", argChanArray(nil), chanA5)
	show("argument *[][4]int32", argSliceArray(nil), sliceA4)

	fmt.Println("controls:")
	show("(*[4]int32)(nil)", reflect.TypeOf((*[4]int32)(nil)), reflect.PointerTo(a4))
	show("(*[]quad)(nil)", reflect.TypeOf((*[]quad)(nil)), reflect.PointerTo(reflect.SliceOf(reflect.TypeOf(quad{}))))
	show("(*[]box)(nil)", reflect.TypeOf((*[]box)(nil)), reflect.PointerTo(reflect.SliceOf(reflect.TypeOf(box{}))))
	fmt.Println("box field:", chain(reflect.TypeOf((*[]box)(nil)).Elem().Elem().Field(0).Type))

	fmt.Println("New and Zero of an array type:")
	lenOrRefusal("New(TypeFor[[4]int32]()).Elem().Len()", 4, func() int { return reflect.New(reflect.TypeFor[[4]int32]()).Elem().Len() })
	lenOrRefusal("Zero(TypeFor[[4]int32]()).Len()", 4, func() int { return reflect.Zero(reflect.TypeFor[[4]int32]()).Len() })
	lenOrRefusal("Zero(TypeFor[[2][4]int32]()).Len()", 2, func() int { return reflect.Zero(reflect.TypeFor[[2][4]int32]()).Len() })
	lenOrRefusal("New(ArrayOf(4, int32)).Elem().Len()", 4, func() int { return reflect.New(a4).Elem().Len() })
	lenOrRefusal("Zero(TypeOf([4]int32{})).Len()", 4, func() int { return reflect.Zero(reflect.TypeOf([4]int32{})).Len() })
	lenOrRefusal("Zero(TypeFor[quad]()).Len()", 4, func() int { return reflect.Zero(reflect.TypeFor[quad]()).Len() })
}

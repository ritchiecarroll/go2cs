// ReflectGenericTypeFor guards reflect.TypeFor[T](), and its older spelling reflect.TypeOf((*T)(nil)).Elem(), inside a
// generic function whose type argument holds an array length: [3]int, but also [][3]int and map[[16]byte]bool.
//
// C# spells every Go [N]T as one array<T>, so the type argument alone does not say the length. The generic function takes
// a second type parameter that does (its array-dims companion), and the call site supplies it. Without it the type had no
// length: it was not the type of a value, and a map[reflect.Type] lookup found nothing.
package main

import (
	"encoding/json"
	"fmt"
	"reflect"

	"ReflectGenericTypeFor/lib"
)

type set = map[[16]byte]bool

type quad [4]int

type board map[[2]int][3]string

func lengths(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Array:
		return fmt.Sprintf("[%d]%s", t.Len(), lengths(t.Elem()))
	case reflect.Pointer:
		return "*" + lengths(t.Elem())
	case reflect.Slice:
		return "[]" + lengths(t.Elem())
	case reflect.Chan:
		return t.ChanDir().String() + " " + lengths(t.Elem())
	case reflect.Map:
		return "map[" + lengths(t.Key()) + "]" + lengths(t.Elem())
	}
	return t.String()
}

func typeFor[T any]() reflect.Type { return reflect.TypeFor[T]() }

func typeNil[T any]() reflect.Type { return reflect.TypeOf((*T)(nil)).Elem() }

func forward[T any]() reflect.Type { return typeFor[T]() }

func infer[T any](T) reflect.Type { return reflect.TypeFor[T]() }

func second[A, B any](A) reflect.Type { return reflect.TypeFor[B]() }

func closure[T any]() reflect.Type {
	f := func() reflect.Type { return reflect.TypeFor[T]() }
	return f()
}

// zero needs the length for the value and for the type.
func zero[T any]() (int, bool) {
	var v T
	return reflect.TypeOf(v).Len(), reflect.TypeOf(v) == reflect.TypeFor[T]()
}

func box[T any](v T) any { return v }

func same[T any](v T) bool { return reflect.TypeOf(v) == reflect.TypeFor[T]() }

// values asks for the type of v, of its address and of what is built over it, where v may be a nil that says no length.
func values[T any](name string, v T) {
	want := reflect.TypeFor[T]()
	var a any = v
	p := &v

	fmt.Println(name, lengths(want), same(v), reflect.TypeOf(&v).Elem() == want, reflect.TypeOf(p) == reflect.TypeFor[*T](),
		reflect.ValueOf(v).Type() == want, reflect.TypeOf(a) == want, reflect.TypeOf(box(v)) == want, reflect.TypeOf(new(T)).Elem() == want,
		reflect.TypeOf([]T{v}) == reflect.TypeFor[[]T](), reflect.TypeOf(map[string]T{}) == reflect.TypeFor[map[string]T](),
		reflect.TypeOf([]T(nil)).Elem() == want, typeFor[[]*T]() == reflect.TypeFor[[]*T](), reflect.TypeOf((*[]T)(nil)).Elem() == reflect.TypeFor[[]T](),
		names(v), lib.Is(v), fmt.Sprintf("%T", v) == fmt.Sprint(want))

	// Made here, empty: no element says a length either.
	made := make(map[string]T, 1)
	fmt.Println(reflect.TypeOf([]T{}) == reflect.TypeFor[[]T](), reflect.TypeOf(make([]T, 0, 2)) == reflect.TypeFor[[]T](),
		reflect.TypeOf(made) == reflect.TypeFor[map[string]T](), reflect.TypeOf(&made).Elem() == reflect.TypeFor[map[string]T](),
		reflect.TypeOf(make(chan T, 1)) == reflect.TypeFor[chan T](), reflect.TypeOf(make(map[string][]T)) == reflect.TypeFor[map[string][]T]())
}

func names[T any](v T) string {
	filed := map[reflect.Type]string{reflect.TypeFor[T](): "found"}
	return filed[reflect.TypeOf(v)]
}

// decode hands the address of a T to a function that fills it by its type.
func decode[T any](doc string) T {
	var v T
	if err := json.Unmarshal([]byte(doc), &v); err != nil {
		fmt.Println(err)
	}
	return v
}

func check[T any](name string, v T) {
	want := reflect.TypeOf(v)
	k, e := lib.Pair[string, T]()
	fmt.Println(name, lengths(want), typeFor[T]() == want, typeNil[T]() == want, forward[T]() == want, infer(v) == want,
		second[int, T](0) == want, closure[T]() == want, k == reflect.TypeOf(""), e == want)
}

func main() {
	check("array", [3]int{})
	check("two arrays", [2][3]int{})
	check("slice", [][3]int{})
	check("filled slice", [][3]int{{1}})
	check("nested slice", [][][5]bool{})
	check("pointer", new([3]int))
	check("channel", make(chan [3]int))
	check("map value", map[string][4]int{})
	check("map key", map[[16]byte]bool{})
	check("alias", set{})
	check("made alias", make(set))
	check("key and value", map[[2]int][][3]string{})
	check("slice of maps", []map[[7]int]bool{})
	check("named array", quad{})
	check("array of named", [2]quad{})
	check("named map", board{})
	check("no array", map[string]int{})

	fmt.Println(zero[[6]byte]())
	fmt.Println(zero[[2][3]byte]())

	values("nil slice", [][3]int(nil))
	values("empty slice", [][3]int{})
	values("nil nested slice", [][][3]int(nil))
	values("nil slice of pointers", []*[3]int(nil))
	values("nil pointer", (*[3]int)(nil))
	values("pointer to nil slice", new([][3]int))
	values("pointer to nil pointer", new(*[3]int))
	values("nil map value", map[string][4]int(nil))
	values("nil map key", map[[16]byte]bool(nil))
	values("nil alias", set(nil))
	values("empty alias", set{})
	values("nil channel", (chan [3]int)(nil))
	values("nil slice of maps", []map[[7]int][2]bool(nil))
	values("array", [3]int{1})
	values("named map", board(nil))
	values("no array", []int(nil))

	fmt.Println(decode[[][2]int]("[[1,2],[3,4]]"), decode[map[string][2]int](`{"a":[5,6]}`), decode[[2][3]int]("[[1,2,3]]"), lib.Decode[[][2]int]("[[7,8]]"))

	lib.Register[set]("set")
	lib.Register[map[[20]byte]bool]("sha1 set")
	lib.Register[[3]int]("three")
	lib.Register[[4]int]("four")
	lib.Register[[][3]int]("threes")
	lib.Register[string]("string")
	fmt.Println(lib.Lookup[set](), lib.Lookup[map[[20]byte]bool](), lib.Lookup[[3]int](), lib.Lookup[[4]int](), lib.Lookup[[][3]int](), lib.Lookup[string]())
	fmt.Println(lib.Of(set{}), lib.Of(map[[20]byte]bool{}), lib.Of([3]int{}), lib.Of([4]int{}), lib.Of([][3]int{}), lib.Of(""))
	fmt.Printf("%q %q\n", lib.Lookup[[5]int](), lib.Of(map[[21]byte]bool{}))

	// A TypeFor that is not called where it is named.
	f := reflect.TypeFor[[9]int]
	fmt.Println(lengths(f()), f() == reflect.TypeOf([9]int{}))
	defer reflect.TypeFor[[8]int]()
}

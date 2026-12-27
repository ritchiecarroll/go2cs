// GenericAliasConversion guards a conversion to an instance of a generic alias: Keyed[int](nil), List[int](s),
// Num[string](7). The alias has no C# type, so the instance's own type is written; the declaration's was, with the
// alias's type parameter in it, `(map<K, @string>)default` (CS0246), or the conversion was read as a call,
// `map<nint, @string>(m)` (CS1955). It also guards a string literal converted to an alias of []rune, and a string converted
// to an alias of a slice whose element type is a defined byte or rune.
package main

import (
	"fmt"
	"reflect"
	"unsafe"

	"GenericAliasConversion/lib"
)

type (
	Keyed[K comparable]                 = map[K]string
	List[T any]                         = []T
	Ptr[T any]                          = *T
	Fn[T any]                           = func(T) T
	Ch[T any]                           = chan T
	Recv[T any]                         = <-chan T
	Send[T any]                         = chan<- T
	Grid[T comparable]                  = map[[3]T]bool
	Nested[T any]                       = List[Ptr[T]]
	Address[T any]                      = unsafe.Pointer
	Num[T any]                          = int64
	Pair[T any]                         = [2]T
	Bytes[T any]                        = []byte
	Runes[T any]                        = []rune
	Str[T any]                          = string
	LibBox[T any]                       = lib.Box[T]
	LibKeyed[K comparable]              = lib.Keyed[K]
	LibSeq[T any]                       = lib.Seq[T]
	Two[K comparable, V any]            = map[K]V
	Swapped[K comparable, V comparable] = Two[V, K]
	Slot[T any]                         = map[string][3]T
)

type (
	quad   [4]int
	holder struct{ m Keyed[int] }
	myByte byte
	myRune rune
)

type (
	PlainRunes          = []rune
	DefinedBytes        = []myByte
	DefinedRunes        = []myRune
	GenericRunes[T any] = []myRune
)

func empty[K comparable]() (Keyed[K], List[K]) { return Keyed[K](nil), List[K](nil) }

func through[K comparable, V any](m map[K]V, k K) (V, int) {
	t := Two[K, V](m)
	none := Two[K, V](nil)
	return t[k], len(none)
}

func pairOf[T any](a, b T) Pair[T] {
	p := Pair[T]([2]T{a, b})
	q := p
	q[0] = b
	return p
}

func isNil(name string, v any) {
	fmt.Println(name, reflect.TypeOf(v), reflect.ValueOf(v).IsNil(), v == nil)
}

func value(name string, v any) { fmt.Printf("%s %T %v\n", name, v, v) }

func nils() {
	isNil("map", Keyed[int](nil))
	isNil("slice", List[int](nil))
	isNil("pointer", Ptr[int](nil))
	isNil("func", Fn[int](nil))
	isNil("chan", Ch[int](nil))
	isNil("receive", Recv[int](nil))
	isNil("send", Send[int](nil))
	isNil("array key", Grid[int](nil))
	isNil("nested", Nested[int](nil))
	isNil("two", Two[string, quad](nil))
	isNil("array element", Slot[int](nil))
	isNil("lib map", lib.Keyed[int](nil))
	isNil("lib func", lib.Hook[int](nil))
	isNil("alias of lib", LibKeyed[string](nil))
	fmt.Println(reflect.TypeOf(Slot[int](nil)).Elem(), Address[int](nil) == nil)
	fmt.Println((*lib.Keyed[int])(nil) == nil, (*Pair[int])(nil) == nil, (Two[int, int])(nil) == nil)

	m := Keyed[int](nil)
	l := List[string](nil)
	l = append(l, "a")
	fmt.Println(m == nil, len(m), m[3] == "", len(l), l)

	a, b := empty[string]()
	h := holder{m: Keyed[int](nil)}
	fmt.Println(a == nil, b == nil, h.m == nil)
}

func values() {
	fmt.Println(Keyed[int](map[int]string{1: "x"})[1], len(List[int]([]int{1, 2})))
	value("lib map", lib.Keyed[int](map[int]string{2: "b"}))
	value("swapped", Swapped[string, int](map[int]string{1: "z"}))

	f := Fn[int](func(i int) int { return i + 1 })
	h := lib.Hook[int](func(i int) (int, error) { return i * 2, nil })
	fmt.Println(f(2))
	fmt.Println(h(4))

	x := 5
	*Ptr[int](&x) = 6
	*(*int)(Address[int](&x))++
	fmt.Println(x)

	b := lib.Box[int]{V: 3}
	fmt.Println(lib.Boxed[int](b).V, LibBox[int](b).Get())

	i := 9
	value("number", Num[string](7))
	value("number of a variable", Num[string](i)+1)

	a := [2]int{1, 2}
	p := Pair[int](a)
	p[0] = 9
	fmt.Println(a, p, pairOf("a", "b"))

	s := Send[int](make(chan int, 1))
	s <- 1
	fmt.Println(len(s), reflect.TypeOf(s))
	fmt.Println(through(map[string]int{"k": 5}, "k"))

	count := LibSeq[int](func(yield func(int) bool) {
		for i := range 3 {
			if !yield(i) {
				return
			}
		}
	})

	for v := range count {
		fmt.Print(v, " ")
	}

	fmt.Println()
}

func strings() {
	const k = "ké"
	s := "héj"

	value("bytes", Bytes[int]("abc"))
	value("bytes of a variable", Bytes[int](s))
	value("runes", Runes[int]("héj"))
	value("runes of a variable", Runes[int](s))
	value("runes of a constant", Runes[int](k+"é"))
	value("string", Str[int](Runes[int](s))+Str[int]("lit"))

	value("plain", PlainRunes("héj"))
	value("plain, joined", PlainRunes("a"+"é"))
	value("plain, constant", PlainRunes(k))
	fmt.Println(PlainRunes("é")[0], len(PlainRunes("é")))

	fmt.Println(DefinedBytes("ab"), DefinedBytes(s), DefinedRunes("é"), DefinedRunes(s), GenericRunes[int]("é"))

	for i, r := range PlainRunes("éa") {
		fmt.Println(i, r)
	}

	b := []byte("xy")
	c := Str[int](b)
	b[0] = 'z'
	fmt.Println(c)
}

func main() {
	nils()
	values()
	strings()
}

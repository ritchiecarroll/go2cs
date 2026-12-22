package main

import "fmt"

// Conversions between a slice type parameter and a string, a slice or another type parameter.

type Bytes interface{ ~[]byte }
type MyByte byte
type Runes interface{ ~[]rune }

func toS[T Bytes](x T) string                          { return string(x) }
func toR[T Runes](x T) string                          { return string(x) }
func named[T []MyByte](x T) string                     { return string(x) }
func from[T ~[]byte](s string) T                       { return T(s) }
func lit[T ~[]byte]() T                                { return T("abc") }
func clone[T ~[]byte](b []byte) T                      { return T(append([]byte(nil), b...)) }
func either[T ~string | ~[]byte](x T) (string, []byte) { return string(x), []byte(x) }

type Text string
type Buf []byte

func toText[T ~[]byte](x T) Text       { return Text(x) }
func toBuf[T ~[]byte](x T) Buf         { return Buf(x) }
func toCore[T ~[]byte](x T) []byte     { return []byte(x) }
func fromBuf[T ~[]byte](b Buf) T       { return T(b) }
func fromText[T ~[]byte](s Text) T     { return T(s) }
func fromRunes[T ~[]rune](s string) T  { return T(s) }
func fromMine[T ~[]MyByte](s string) T { return T(s) }
func cross[A, B ~[]int](a A) B         { return B(a) }
func elems[S ~[]E, E any](s []E) S     { return S(s) }
func core[S ~[]E, E any](s S) []E      { return []E(s) }
func same[T ~[]byte](x T) T            { return T(x) }

type ints []int

func (s ints) Sum() (n int) {
	for _, v := range s {
		n += v
	}
	return n
}

const abc = "abc"

func konst[T ~[]byte]() T { return T(abc) }

func main() {
	fmt.Println(toS([]byte("hi")), toR([]rune("héy")), named([]MyByte{65, 66}))
	fmt.Println(from[[]byte]("x"), lit[[]byte](), clone[[]byte]([]byte{1, 2}))
	fmt.Println(either("s"))
	fmt.Println(either([]byte("t")))
	b := Buf("hello")
	fmt.Println(toText(b), string(toBuf([]byte("x"))), string(toCore(b)), string(fromBuf[Buf](b)), string(fromText[Buf]("tt")))
	fmt.Println(string(fromRunes[[]rune]("héy")), string(fromMine[[]MyByte]("AB")), string(konst[Buf]()))
	// The results share the operand's elements, except across a string.
	s := []int{1, 2, 3}
	i := elems[ints](s)
	i[0] = 10
	fmt.Println(s, i.Sum(), core(i)[0])
	j := cross[ints, []int](i)
	j[1] = 20
	fmt.Printf("%v %T %v\n", s, j, cap(core(i[:1])))
	c := toBuf(b)
	c[0] = 'j'
	fmt.Println(string(b), string(same(b)))
	t := toText(b)
	b[0] = 'c'
	fmt.Println(t, string(b))
	// A nil slice stays nil.
	fmt.Println(core(ints(nil)) == nil, elems[ints](nil) == nil, toBuf(Buf(nil)) == nil, toS([]byte(nil)) == "", len(from[Buf]("")), from[Buf]("") == nil)
	fmt.Println(string(toCore(append(Buf(nil), 'z'))) + toS([]byte("!")))
}

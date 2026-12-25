// []rune(s) and string(s) where s has a type parameter over strings and rune slices.
package main

import "fmt"

type S string
type R []rune
type myrune rune
type MR []myrune

type plain interface{ string | []rune }
type tilde interface{ ~string | ~[]rune }
type wide interface{ ~string | ~[]int32 }
type own interface{ string | []myrune }

func runes[T plain](s T) []rune   { return []rune(s) }
func text[T plain](s T) string    { return string(s) }
func runesT[T tilde](s T) []rune  { return []rune(s) }
func textT[T tilde](s T) string   { return string(s) }
func ints[T wide](s T) []int32    { return []int32(s) }
func named[T tilde](s T) R        { return R(s) }
func namedS[T tilde](s T) S       { return S(s) }
func ownText[T own](s T) string   { return string(s) }
func back[T tilde](s T) T         { return T([]rune(s)) }
func again[T tilde](s T) T        { return T(string(s)) }

func contains[T plain](r rune, s T) bool {
	for _, c := range []rune(s) {
		if c == r {
			return true
		}
	}
	return false
}

// first writes through the converted value: a rune slice shares its elements, a string does not.
func first[T tilde](s T) []rune {
	r := []rune(s)
	if len(r) > 0 {
		r[0] = 'X'
	}
	return r
}

type box[T tilde] struct{ v T }

func (b box[T]) Runes() []rune { return []rune(b.v) }
func (b box[T]) Text() string  { return string(b.v) }
func (b box[T]) Len() int      { return len([]rune(b.v)) + len(string(b.v)) }

func q(r []rune) string { return fmt.Sprintf("%q/%d/%v", r, len(r), r == nil) }

func main() {
	// 1: the two type arguments of the plain union
	fmt.Println(1, q(runes("héllo")), q(runes([]rune("wörld"))), text("héllo"), text([]rune("wörld")), contains('é', "héllo"), contains('ö', []rune("wörld")), contains('z', "héllo"))

	// 2: defined types
	fmt.Println(2, q(runesT(S("dé"))), q(runesT(R("fg"))), textT(S("dé")), textT(R("fg")), named("né"), named(R("mr")), namedS("s"), namedS(R("r")), fmt.Sprintf("%T %T", named("x"), namedS(R("y"))), ints(S("ab")), ints(R("cd")), ints([]int32{101, 102}))

	// 3: nil, empty, bytes that are not UTF-8, runes that are not valid
	var nilR []rune
	var nilN R
	fmt.Println(3, q(runes(nilR)), q(runes([]rune{})), q(runes("")), q(runesT(nilN)), text(nilR) == "", text("") == "", q(runes("a\xffb")), fmt.Sprintf("%q", text([]rune{'a', 0x110000, 0xD800, -1, 'b'})), fmt.Sprintf("%q", text("a\xffb")), len(text("a\xffb")))

	// 4: sharing
	sl := []rune("share")
	nm := R("named")
	str := "string"
	a, b, c := first(sl), first(nm), first(str)
	a[1] = 'Y'
	fmt.Println(4, string(sl), string(nm), str, string(a), string(b), string(c), cap(runes(sl[:2])), cap(runesT(nm[:3])))

	// 5: a generic struct's methods, a conversion back to the parameter
	fmt.Println(5, q(box[string]{"bé"}.Runes()), q(box[R]{R("br")}.Runes()), box[S]{"bs"}.Text(), box[[]rune]{[]rune("b4")}.Text(), box[string]{"é"}.Len(), back("bäck"), string(back(R("rb"))), again(S("ag")), string(again([]rune("ar"))), fmt.Sprintf("%T %T", back(S("t")), again(R("u"))))

	// 6: a union over a slice of a defined rune type
	fmt.Println(6, ownText("own"), ownText([]myrune{'m', 'é'}), ownText([]myrune(nil)) == "")
}

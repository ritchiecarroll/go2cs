// A type that embeds another package's type has that type's unexported methods, so it meets an interface of that package,
// and a type assertion there finds it. No value here is converted to such an interface: the assertion is the only use.
package main

import (
	"errors"
	"fmt"
	"reflect"

	"SealedInterfaceThroughEmbed/lib"
	"SealedInterfaceThroughEmbed/mid"
)

type byValue struct{ lib.V }
type byPointer struct{ *lib.V }
type counting struct{ lib.Counter }
type sharing struct{ *lib.Counter }
type deep struct{ byValue }
type throughMid struct{ mid.Mid }
type throughHidden struct{ lib.Holder }
type renamed byValue
type alias = byValue

// Exported has a method of its own named like one of each kind: Decode replaces V's, and seal does not.
type Exported struct{ lib.V }

func (Exported) Decode() string { return "own decode" }
func (Exported) seal() string   { return "own seal" }

// wrongDecode has another Decode than the interface asks for.
type wrongDecode struct{ lib.V }

func (wrongDecode) Decode() int { return 1 }

// server embeds a guard, a value and an interface, and meets one interface through each of the first two.
type server struct {
	lib.M
	lib.V
	error
}

type marked struct{ lib.M }
type markedAgain marked

type box[T any] struct {
	lib.V
	value T
}

// Mine is this package's own interface over lib's.
type Mine interface {
	lib.Sealed
	Extra() int
}

type extra struct{ lib.V }

func (*extra) Extra() int { return 7 }

// In each of the next types another method of a name lies deeper than the one Go selects.
type twice struct {
	byValue
	lib.V
}
type twiceDeep struct {
	*lib.V
	deep
}
type counterFirst struct {
	lib.Counter
	throughHidden
}

// Decode is text's, seal is V's.
type text struct{}

func (text) Decode() string { return "text decode" }

type mixed struct {
	text
	byValue
}

// Text's Decode is one level down, V's is direct.
type textBelow struct{ text }
type overText struct {
	textBelow
	lib.V
}

// Two pointer embeds hold each method, one of them deeper, beside a value embed that holds none.
type noText struct {
	text
	otherText
}
type otherText struct{}

func (otherText) Decode() string { return "other text" }

type twoPointers struct {
	*lib.Holder
	noText
	*lib.V
}
type counterPointer struct {
	*lib.Counter
	noText
	*lib.Holder
}

// go2cs-gen cannot read how deep DecodesBelow has Decode, so an assertion to lib.Sealed misses this type (Known issues). It
// has to build.
type besideInterface struct {
	lib.DecodesBelow
	byValue
}
type twiceAgain twice
type mixedAgain mixed
type twiceMid struct{ mid.Twice }

// tied has two of each, equally deep, so none.
type sibling struct{ lib.V }
type tied struct {
	byValue
	sibling
}
type twiceBox[T any] struct {
	byValue
	lib.V
	value T
}
type counterBox[T any] struct {
	lib.Counter
	value T
}

type plain struct{ Name string }

func show(name string, value any) {
	_, here := value.(lib.Sealed)
	_, mine := value.(Mine)
	fmt.Printf("%s: %s | %s | %t %t %t\n", name, lib.IsSealed(value), lib.Kind(value), mid.IsSealed(value), here, mine)
}

func main() {
	v := lib.V{Name: "v"}

	show("V", v)
	show("byValue", byValue{v})
	show("*byValue", &byValue{v})
	show("byPointer", byPointer{&v})
	show("*byPointer", &byPointer{&v})
	show("counting", counting{})

	counted := &counting{}
	show("*counting", counted)
	fmt.Println(counted.Count)

	shared := &lib.Counter{}
	show("sharing", sharing{shared})
	show("*sharing", &sharing{shared})
	fmt.Println(shared.Count)

	show("deep", deep{byValue{v}})
	show("throughMid", throughMid{mid.Mid{V: v}})
	show("*throughMid", &throughMid{mid.Mid{V: v}})
	show("throughHidden", throughHidden{lib.NewHolder("hidden")})
	show("renamed", renamed{v})
	show("alias", alias{v})

	own := Exported{v}
	show("Exported", own)
	show("*Exported", &own)
	fmt.Println(own.seal())

	show("wrongDecode", wrongDecode{v})
	show("server", server{V: v, error: errors.New("e")})
	show("*server", &server{V: v})
	show("marked", marked{})
	show("*marked", &marked{})
	show("markedAgain", markedAgain{})
	show("box", box[int]{V: v, value: 1})
	show("*box", &box[string]{V: v, value: "s"})

	low := lib.V{Name: "low"}
	show("twice", twice{byValue{low}, v})
	show("*twice", &twice{byValue{low}, v})
	show("twiceDeep", twiceDeep{&v, deep{byValue{low}}})
	show("*twiceDeep", &twiceDeep{&v, deep{byValue{low}}})
	show("counterFirst", counterFirst{})
	first := &counterFirst{throughHidden: throughHidden{lib.NewHolder("low")}}
	show("*counterFirst", first)
	fmt.Println(first.Count)
	show("mixed", mixed{byValue: byValue{v}})
	show("*mixed", &mixed{byValue: byValue{v}})
	show("overText", overText{V: v})
	show("*overText", &overText{V: v})
	beside := besideInterface{byValue: byValue{v}}
	fmt.Println(beside.Name, beside.byValue.Decode())

	holder := lib.NewHolder("holder")
	show("twoPointers", twoPointers{Holder: &holder, V: &v})
	show("*twoPointers", &twoPointers{Holder: &holder, V: &v})
	show("counterPointer", counterPointer{Counter: &lib.Counter{}, Holder: &holder})
	show("*counterPointer", &counterPointer{Counter: &lib.Counter{}, Holder: &holder})
	show("twiceAgain", twiceAgain{byValue{low}, v})
	show("*twiceAgain", &twiceAgain{byValue{low}, v})
	show("mixedAgain", mixedAgain{byValue: byValue{v}})
	show("mid.Twice", mid.Twice{V: v})
	show("*mid.Twice", &mid.Twice{V: v})
	show("twiceMid", twiceMid{mid.Twice{V: v}})
	show("tied", tied{byValue{v}, sibling{v}})
	show("*tied", &tied{byValue{v}, sibling{v}})
	show("twiceBox", twiceBox[int]{byValue: byValue{low}, V: v})
	show("*twiceBox", &twiceBox[int]{byValue: byValue{low}, V: v})
	show("counterBox", counterBox[int]{})
	show("*counterBox", &counterBox[int]{})
	show("*counterBox again", &counterBox[string]{})

	show("extra", extra{v})
	show("*extra", &extra{v})
	show("plain", plain{"p"})
	show("nil", nil)

	type local struct{ lib.V }
	show("local", local{v})
	show("*local", &local{v})

	sealed := reflect.TypeFor[lib.Sealed]()
	fmt.Println(reflect.TypeFor[byValue]().Implements(sealed), reflect.TypeFor[counting]().Implements(sealed), reflect.TypeFor[*counting]().Implements(sealed), reflect.TypeFor[plain]().Implements(sealed))

	_, isSealed := reflect.TypeAssert[lib.Sealed](reflect.ValueOf(&counting{}))
	_, isOther := reflect.TypeAssert[lib.Other](reflect.ValueOf(&counting{}))
	fmt.Println(isSealed, isOther)

	behindField(v)
	keywordMethods()
	unnamed(v)
}

type gated[T any] struct {
	lib.Gate
	value T
}
type inHall struct{ *lib.Hall }
type belowHall struct{ inHall }

// keywordMethods calls lib's lock, which this package cannot name, through a value and through a pointer of each type.
func keywordMethods() {
	door := lib.Door{Label: "door"}
	first := gated[int]{door, 1}
	second := inHall{&lib.Hall{Gate: door}}
	third := belowHall{second}
	fmt.Println(lib.Lock(first), lib.Lock(&first), lib.Lock(second), lib.Lock(&second), lib.Lock(third), lib.Lock(&third))
}

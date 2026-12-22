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
}

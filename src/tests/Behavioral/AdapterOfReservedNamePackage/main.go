// AdapterOfReservedNamePackage stores types of packages whose names go2cs reserves or renames in an interface of the
// program. The converter named the adapter from the renamed package, `Δbuiltin_Encoder…`, and go2cs-gen from the package's
// class, `builtin_Encoder…`, so github.com/nats-io/nats.go did not build (CS0246).
package main

import (
	"fmt"

	"AdapterOfReservedNamePackage/encoders/builtin"
	"AdapterOfReservedNamePackage/encoders/event"
	"AdapterOfReservedNamePackage/encoders/slice"
	tokens "AdapterOfReservedNamePackage/token"
)

type Encoder interface{ Encode(subject string) string }

type token struct{ kind int }

type parser struct{ current token }

func (p *parser) token() token { return p.current }

type decoder struct{ builtin.Decoder }

func main() {
	pointer, list, last := &builtin.Encoder{}, &slice.Encoder{}, &tokens.Encoder{}
	encoders := []Encoder{
		pointer,
		builtin.Plain{Name: "plain"},
		list,
		slice.Func(func(s string) string { return "func " + s }),
		&event.Encoder{},
		event.Level(4),
		last,
	}

	for _, encoder := range encoders {
		fmt.Printf("%T %s\n", encoder, encoder.Encode("x"))
	}

	fmt.Println(pointer.Count, *list, last.Last)

	var value any = pointer
	encoder, ok := value.(Encoder)
	fmt.Println(ok, encoder.Encode("y"), encoder == encoders[0], pointer.Count)

	d := decoder{builtin.Text("t:")}
	fmt.Println(d.Decode("data"))

	var decode builtin.Decoder = d
	fmt.Println(decode.Decode("more"))
	fmt.Println((&parser{token{7}}).token().kind)
}

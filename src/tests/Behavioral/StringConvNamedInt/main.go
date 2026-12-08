// Regression test: `string(x)` where x is a NAMED integer type (`type Delim rune`, encoding/json's
// Delim.String) is a code-point → UTF-8 conversion in Go. The named type renders as a [GoType]
// wrapper struct with no direct @string conversion, so the emitted `(@string)(d)` was CS0030. The
// converter now hops through the underlying integer first — `(@string)(rune)(d)` — matching Go's
// code-point semantics.
//
// The same hop applies when the operand is a TYPED CONSTANT of the named integer type
// (`type Character byte; const SequenceEntryCharacter Character = '-'`, goccy/go-yaml's token
// package, `string(SequenceEntryCharacter)`). The constant renders as the same [GoType] wrapper, so
// `(@string)SequenceEntryCharacter` was CS0030 until the constant branch took the hop too.
package main

import "fmt"

type Delim rune // named type over rune

type Code int // named type over int

type Character byte // named type over byte (goccy/go-yaml token.Character)

type Label string // named string target

type Rune rune // named type over rune

const (
	SequenceEntryCharacter Character = '-'
	SpaceCharacter         Character = ' '
)

const Star Delim = '*'

const Han Code = 0x4E2D

type Token struct {
	Value  string
	Origin string
}

func (d Delim) String() string { return string(d) }

func main() {
	d := Delim('{')
	fmt.Println(d.String()) // { (via string(d) on the receiver var)

	var d2 Delim = 65
	fmt.Println(string(d2)) // A (code point 65)

	var c Code = 0x4E2D         // a CJK code point
	fmt.Println(string(c))      // 中
	fmt.Println(len(string(c))) // 3 (UTF-8 byte length)

	// Typed constants of a named integer type.
	fmt.Println(string(SequenceEntryCharacter))                                // -
	fmt.Println(string(Star))                                                  // *
	fmt.Println(string(Han), len(string(Han)))                                 // 中 3
	fmt.Println(string(SequenceEntryCharacter) + string(SpaceCharacter) + "x") // - x
	fmt.Println(string(SequenceEntryCharacter + 1))                            // . (constant sum)
	fmt.Println(Label(SequenceEntryCharacter))                                 // - (named string target)

	tk := Token{Value: string(SequenceEntryCharacter), Origin: string(SpaceCharacter)}
	fmt.Printf("%q %q\n", tk.Value, tk.Origin) // "-" " "

	ch := SequenceEntryCharacter          // variable control
	fmt.Println(string(ch), string(ch+2)) // - /

	// The hop converts the whole operand: the sum wraps in the named byte type first.
	var hi Character = 255
	fmt.Printf("%q %q\n", string(hi+2), Label(hi+3)) // "\x01" "\x02"

	// A unary operand converts whole too: a cast bound to the operator would not parse as one.
	r := Rune('a')
	fmt.Printf("%q %q\n", string(-r), Label(-r)) // U+FFFD twice (a negative code point is invalid)
	var cb Character = 0xBE
	fmt.Printf("%q %q\n", string(^cb), Label(^cb)) // "A" "A" (^0xBE in a byte is 0x41)
}

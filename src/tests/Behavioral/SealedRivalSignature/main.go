// Program SealedRivalSignature embeds another package's type that has an unexported method, and declares a method of its
// own with that name and other parameters. The two names are different ones in Go, so the struct is still the other
// package's sealed interface, and main's method is no part of that.
package main

import (
	"fmt"

	"SealedRivalSignature/lib"
)

// own is an interface of main's: its do is main's do.
type own interface{ do() string }

// fewer has a do with no parameters, where lib's takes one.
type fewer struct{ lib.Base }

func (fewer) do() string { return "main do" }

// pointer has it on the pointer.
type pointer struct{ *lib.Noted }

func (*pointer) do() string { return "main pointer do" }

// memo is a struct in the place of lib's Note.
type memo struct{ text string }

// swapped has a do that takes a struct of main's and nothing else.
type swapped struct{ *lib.Noted }

func (swapped) do(m memo) string { return "main memo " + m.text }

// alone has a do and embeds nothing, so it is none of lib's.
type alone struct{}

func (alone) do(n int) string { return fmt.Sprint("alone ", n) }

// plain embeds and declares nothing.
type plain struct{ lib.Base }

func is(what string, v any) {
	_, doer := v.(lib.Doer)
	_, noter := v.(lib.Noter)
	_, pair := v.(lib.Pair)
	_, mine := v.(own)
	fmt.Println(what, doer, noter, pair, mine)
}

func main() {
	is("fewer", fewer{5})
	is("*fewer", &fewer{5})
	is("pointer", pointer{&lib.Noted{Name: "a"}})
	is("*pointer", &pointer{&lib.Noted{Name: "a"}})
	is("swapped", swapped{&lib.Noted{Name: "b"}})
	is("alone", alone{})
	is("plain", plain{7})

	fmt.Println(fewer{5}.do(), (&pointer{}).do(), swapped{}.do(memo{"x"}), alone{}.do(3))
	fmt.Println(lib.Call(plain{7}), lib.Call(lib.Base(1)), lib.CallNoter(&lib.Noted{Name: "c"}))
}

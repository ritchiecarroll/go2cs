package main

import (
	"fmt"

	"PredeclaredTypeNames/over"
)

// The types of package over from outside: through its results and fields, and by the two names that it exports.
func overInterfaces() {
	over.Show()
	ints := over.Ints()
	h := over.Holder{E: 1, I: ints[:2], R: nil}
	fmt.Println(ints[1], ints[2] == nil, h.E, len(h.I), h.R == nil, over.Record(), len(over.Errors()), len(over.Records()))
	fmt.Printf("%T %T %T\n", []over.System{1}, [2]over.Token{}, map[over.System]*over.Token{})
	_, system := any([]over.System{}).([]over.System)
	_, token := any([]over.System{}).([]over.Token)
	fmt.Println(system, token, over.Sum(over.Image(3)))
}

// Package hidden: a type of another package that has no exported name.
package hidden

import (
	"fmt"

	"WitnessEveryParameter/hidden/lib"
)

func own[T any, PT interface {
	*T
	Set(string)
}](v T) T {
	PT(&v).Set("own")
	return v
}

// Run runs it.
func Run() {
	v := lib.Fill(lib.Make(), "abc")
	fmt.Println(v.N())
	fmt.Println(lib.Of(lib.Ptr(), "abcd").N())
	fmt.Println(own(lib.Make()).N())
}

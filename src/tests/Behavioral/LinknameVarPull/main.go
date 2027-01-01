// The //go:linkname variable-pull behavioral test. `secret` is declared bodyless here and linkname-
// PULLED from LinknameVarPullLib.secret (a separate package, hence a separate C# assembly). Go aliases
// their storage; the converter emits `secret` as a forwarding property to the provider's now-public
// symbol and queues the provider for a project reference. Printing it proves the cross-assembly pull
// resolves at run time to the provider's value.
//
// `limit` and `brute` name constants of their targets. A constant is no symbol of the linker, so in Go each is a variable of
// this package alone, which starts at zero.
package main

import (
	"fmt"
	_ "unsafe" // for go:linkname

	"LinknameVarPullLib"
)

//go:linkname secret LinknameVarPullLib.secret
var secret string

//go:linkname limit LinknameVarPullLib.Limit
var limit int

//go:linkname brute internal/bytealg.MaxBruteForce
var brute int

// The functions of another package of the module, pulled by name.

//go:linkname advance LinknameVarPullLib.advance
func advance(m *LinknameVarPullLib.Meter, by int) int

//go:linkname read LinknameVarPullLib.level
func read(m *LinknameVarPullLib.Meter) (int, error)

func main() {
	fmt.Println(secret)

	fmt.Println(limit, brute)
	limit, brute = 3, limit+4
	fmt.Println(limit, brute)

	m := &LinknameVarPullLib.Meter{N: 1}
	fmt.Println(advance(m, 2), m.N)
	fmt.Println(read(m))
}

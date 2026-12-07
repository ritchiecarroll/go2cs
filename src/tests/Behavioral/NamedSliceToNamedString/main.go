// Regression test: a NAMED byte or rune slice converted to a DEFINED string type
// (`type IPFamily string`; k8s.io/utils/net's `IPFamily(ip)` over a net.IP). Both sides are
// [GoType] wrappers: the slice wrapper converts only to its underlying slice<byte>, and the
// string wrapper converts only from @string, so the direct `(IPFamily)ip` was CS0030. The
// converter now takes the same steps `string(ip)` takes, then the target's own conversion:
// `((IPFamily)(@string)(slice<byte>)ip)`.
package main

import (
	"fmt"

	"NamedSliceToNamedString/iplike"
)

type IPFamily string

func (f IPFamily) Kind() string { return "family " + string(f) }

type Bytes []byte // local named byte slice

type Letters []rune // local named rune slice

type myByte byte

type Digits []myByte // named slice of a defined byte type

func main() {
	ip := iplike.V4(65, 66)
	f := IPFamily(ip) // foreign named byte slice
	fmt.Println(f, len(f), f.Kind())

	fmt.Println(IPFamily(Bytes{67, 68}))          // local named byte slice
	fmt.Println(IPFamily(Letters{'h', 'é'}))      // local named rune slice
	fmt.Println(IPFamily(iplike.Runes{'中', '!'})) // foreign named rune slice
	fmt.Println(IPFamily(Digits{'4', '2'}))       // defined element type

	// Controls that already compile: unnamed slices and a plain string target.
	fmt.Println(IPFamily([]byte{69}), IPFamily([]rune{70}), string(ip), string(Bytes{71}))

	// The converted value is a full IPFamily: method call, comparison, map key.
	m := map[IPFamily]int{IPFamily(ip): 4}
	fmt.Println(m["AB"], IPFamily(ip) == "AB", IPFamily(ip[1:]).Kind())

	// A copy, as in Go: mutating the slice afterward leaves the string unchanged.
	b := Bytes{'x', 'y'}
	s := IPFamily(b)
	b[0] = 'z'
	fmt.Println(s, string(b))
}

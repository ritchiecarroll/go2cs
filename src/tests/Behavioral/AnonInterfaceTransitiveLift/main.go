// Program AnonInterfaceTransitiveLift fills a field of an anonymous interface type that package iface
// spells but does not lift: iface's Input is identical to rf's unmarshalInput, so iface reuses rf's
// lift of the struct and publishes none of its own. This program imports iface and reg, never rf, the
// way google.golang.org/protobuf's internal/fuzz/wirefuzz fills protoiface.UnmarshalInput's Resolver
// with protoregistry.GlobalTypes. The adapter from *reg.Types to the field's interface is named for
// rf's lift, found in iface's closure.
package main

import (
	"fmt"

	"AnonInterfaceTransitiveLift/iface"
	"AnonInterfaceTransitiveLift/reg"
)

func main() {
	in := iface.Input{Resolver: reg.Global, Depth: 1}
	v, err := in.Resolver.FindByName("ab")
	fmt.Println(v+in.Depth, err == nil)

	other := iface.Input{Resolver: &reg.Types{}, Depth: 2}
	w, _ := other.Resolver.FindByName("abcd")
	fmt.Println(w + other.Depth)

	var none iface.Input
	fmt.Println(none.Resolver == nil, none.Depth)
}

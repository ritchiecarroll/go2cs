// Guards a composite literal whose interface-typed slots hold values of a named type declared in ANOTHER package:
// golang.org/x/net/icmp's `parseFns = map[Type]func(...){ipv4.ICMPTypeEcho: parseEcho, ...}`, where Type is
// icmp's own interface and ipv4.ICMPType satisfies it only by method set. The map keys were emitted unconverted,
// and C# found no conversion from the foreign named type to the interface (CS1503, 30 errors in x/net/icmp).
package main

import (
	"fmt"
	"sort"

	"IfaceMapKeyCrossPackage/proto"
)

// Type is declared here, in the importer, as icmp.Type is.
type Type interface {
	Protocol() int
}

type local int

func (local) Protocol() int { return 2 }

// lptr satisfies Type through its POINTER method set: a local pointer key converts to the interface too.
type lptr struct{ n int }

func (p *lptr) Protocol() int { return 3 }

var lp = &lptr{n: 7}

var names = map[Type]string{
	proto.TypeEcho:      "echo",
	proto.TypeEchoReply: "echo reply",
	local(3):            "local",
	lp:                  "local pointer",
}

var byName = map[string]Type{
	"echo":  proto.TypeEcho,
	"local": local(4),
}

var ordered = []Type{proto.TypeEchoReply, proto.TypeEcho, local(5)}

type message struct {
	Type Type
	Code int
}

func describe(t Type) string { return fmt.Sprint(t, "/", t.Protocol()) }

func main() {
	fmt.Println("key:", names[proto.ICMPType(8)], names[proto.TypeEchoReply], names[local(3)], len(names))
	_, missing := names[proto.ICMPType(9)]
	fmt.Println("missing:", missing)
	fmt.Println("pointer key:", names[lp], names[&lptr{n: 7}] == "")

	keys := make([]string, 0, len(names))
	for k, v := range names {
		keys = append(keys, fmt.Sprint(k.Protocol(), ":", v))
	}
	sort.Strings(keys)
	fmt.Println("keys:", keys)

	fmt.Println("value:", byName["echo"], byName["echo"].Protocol(), byName["local"].Protocol())
	for i, t := range ordered {
		fmt.Println("slice:", i, t.Protocol())
	}

	m := message{Type: proto.TypeEcho, Code: 0}
	fmt.Println("field:", m.Type, m.Type.Protocol())

	var t Type = proto.ICMPType(0)
	fmt.Println("assign:", t, t == Type(proto.TypeEchoReply))
	fmt.Println("arg:", describe(proto.TypeEcho), describe(local(6)))
}

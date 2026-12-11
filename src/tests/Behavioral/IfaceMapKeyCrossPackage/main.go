// Guards a composite literal whose interface-typed slots hold values of a named type declared in ANOTHER package:
// golang.org/x/net/icmp's `parseFns = map[Type]func(...){ipv4.ICMPTypeEcho: parseEcho, ...}`, where Type is
// icmp's own interface and ipv4.ICMPType satisfies it only by method set. The map keys were emitted unconverted,
// and C# found no conversion from the foreign named type to the interface (CS1503, 30 errors in x/net/icmp).
//
// literalShapes widens the guard to the shapes P4 reported as H-MAPLIT-IFACE-KEY (`map[os.Signal]int{syscall.SIGTERM:
// 7}`, CS1503 before this fix): an interface declared in a THIRD package, keyed by a type from a fourth; a struct key;
// a defined map type; a nested map literal value; a function-local literal; and a key already typed as the interface,
// which must not be wrapped twice.
package main

import (
	"fmt"
	"os"
	"sort"
	"syscall"
	"time"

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

	literalShapes()
}

// pair is a same-package STRUCT key: a value of it converts to Type as the named integer does.
type pair struct{ a, b int }

func (p pair) Protocol() int { return p.a + p.b }

// signals is a DEFINED map type over an interface declared in os, keyed by syscall's Signal.
type signals map[os.Signal]int

var pkgSignals = map[os.Signal]string{syscall.SIGINT: "interrupt"}

func literalShapes() {
	local := map[os.Signal]int{syscall.SIGTERM: 15}
	fmt.Println("foreign iface:", local[syscall.SIGTERM], pkgSignals[syscall.SIGINT], len(local))

	defined := signals{syscall.SIGTERM: 7, syscall.SIGINT: 2}
	fmt.Println("defined map:", defined[syscall.SIGTERM], defined[syscall.SIGINT], len(defined))

	nested := map[string]map[os.Signal]int{"outer": {syscall.SIGTERM: 9}}
	fmt.Println("nested:", nested["outer"][syscall.SIGTERM])

	var already os.Signal = syscall.SIGTERM
	same := map[os.Signal]int{already: 1}
	fmt.Println("already iface:", same[already], same[syscall.SIGTERM])

	structs := map[Type]string{pair{1, 2}: "pair", proto.TypeEcho: "echo"}
	fmt.Println("struct key:", structs[pair{1, 2}], structs[pair{2, 1}] == "", structs[proto.TypeEcho])

	moment := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	stringers := map[fmt.Stringer]int{moment: 1, time.March: 3}
	fmt.Println("foreign struct key:", stringers[moment], stringers[time.Month(3)], len(stringers))
}

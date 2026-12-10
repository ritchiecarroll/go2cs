// Anonymous-interface identity across packages (W1): Go calls two anonymous interfaces with the same method set ONE
// type whichever package spells them and however (a method list or an embedding of a named interface), so a value
// moves between them with no conversion. The protobuf v1.36.12 shapes: a composite-literal FIELD typed by another
// package's anonymous interface, given a value of this package's identical one, in both directions.
package main

import (
	"fmt"

	lib "AnonIfaceIdentityLib"
)

// local spells the identical interface as a method list.
type local struct {
	resolver interface {
		FindByName(name string) (int, error)
		FindByNumber(n int) (string, error)
	}
}

// embedded spells it as an embedding of the named lib.Finder (filedesc's interface{ protoregistry.ExtensionTypeResolver }).
type embedded struct {
	TypeResolver interface{ lib.Finder }
}

// byName is a narrower local interface: converting a value of a FOREIGN anonymous lift to it needs an adapter whose
// name carries the lift's package (W8).
type byName interface {
	FindByName(name string) (int, error)
}

func main() {
	t := lib.Table{Base: 10}

	l := local{resolver: t}
	fmt.Println("method list -> lib field:", lib.Use(lib.Options{Resolver: l.resolver, Depth: 2}))

	e := embedded{TypeResolver: t}
	fmt.Println("embedding -> lib field:", lib.Use(lib.Options{Resolver: e.TypeResolver, Depth: 3}))

	back := local{resolver: lib.Options{Resolver: t}.Resolver}
	n, _ := back.resolver.FindByName("xy")
	fmt.Println("lib field -> local:", n)

	got := lib.Get(lib.Options{Resolver: e.TypeResolver})
	l2 := local{resolver: got}
	s, _ := l2.resolver.FindByNumber(5)
	fmt.Println("lib result -> local:", s)

	var nilLocal local
	fmt.Println("nil method list -> lib field:", lib.Use(lib.Options{Resolver: nilLocal.resolver}))
	fmt.Println("nil stays nil:", lib.Get(lib.Options{Resolver: nilLocal.resolver}) == nil)

	var bn byName = l.resolver
	k, _ := bn.FindByName("four")
	fmt.Println("foreign anonymous -> local named:", k)

	var bnNil byName = nilLocal.resolver
	fmt.Println("foreign anonymous nil -> local named stays nil:", bnNil == nil)

	var bn2 byName = lib.Get(lib.Options{Resolver: t})
	k2, _ := bn2.FindByName("x")
	fmt.Println("lib result -> local named:", k2)

	_, ok := got.(lib.Table)
	fmt.Printf("dynamic type survives: %v %T\n", ok, got)
}

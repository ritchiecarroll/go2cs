// Program SealedInterfaceForeignValue passes another package's values straight to that package's interfaces, whose
// methods are unexported: `lib.New(lib.WithName{"x"})`, where New takes an interface only lib can name. lib does not make
// most of these conversions itself, so this package's assembly has the adapter, and each method it calls is internal to
// lib's.
package main

import (
	"fmt"

	"SealedInterfaceForeignValue/lib"
	"SealedInterfaceForeignValue/mid"
)

// holder is main's own type, which embeds one of lib's that has the method from a field main cannot name.
type holder struct{ lib.Holder }

// shared does so through a pointer method.
type shared struct{ lib.SharedHits }

func main() {
	// An option: a function, a struct, and both.
	fmt.Println(lib.New(lib.OptionFunc(func(s *lib.Settings) { s.Name = "by function" })))
	fmt.Println(lib.New(lib.WithName{Name: "by value"}, &lib.WithName{Name: "by pointer"}))
	fmt.Println(lib.NewExported(lib.OptionFunc(func(s *lib.Settings) { s.Name = "exported" })))
	fmt.Println(lib.NewExported(lib.WithName{Name: "exported by value"}))

	// A value and a pointer. The pointer's own storage changes.
	named := lib.Named{Name: "a"}
	counter := lib.Counter{Count: 1}
	fmt.Println(lib.Describe(named), lib.Describe(&named))
	fmt.Println(lib.Describe(&counter), counter.Count)
	fmt.Println(lib.Describe(&counter), counter.Count)

	// Types of lib's that embed one with the method, by an exported field and by one main cannot name.
	fmt.Println(lib.Describe(lib.Wrapped{Named: named}), lib.Describe(lib.Twice{Wrapped: lib.Wrapped{Named: named}}))
	fmt.Println(lib.Describe(lib.NewHolder("b")), lib.Describe(lib.DeepHolder{Holder: lib.NewHolder("c")}))
	fmt.Println(lib.DescribeExported(lib.DeepHolder{Holder: lib.NewHolder("d")}), lib.Describe(lib.Renamed(lib.NewHolder("e"))))

	var hits lib.Hits
	sharedHits := lib.NewSharedHits(1)
	fmt.Println(lib.Describe(&hits), lib.Describe(&hits))
	fmt.Println(lib.Describe(sharedHits), lib.Describe(sharedHits), lib.Describe(&sharedHits))
	fmt.Println(lib.Describe(lib.NewHidden(3)))

	// Types with other underlying types, and a generic one.
	fmt.Println(lib.Describe(lib.Path{"x", "y"}))
	fmt.Println(lib.Describe(lib.Box[int]{Value: 1}), lib.Describe(&lib.Box[string]{}), lib.Describe(lib.BoxHolder[bool]{}))

	// Another package's types over lib's, one with a method of that name of its own.
	fmt.Println(lib.Describe(mid.Plain{Named: named}), lib.Describe(mid.Rival{Named: named}), mid.Rival{}.Describe())

	// main's own types over ones that have the method from a field main cannot name.
	fmt.Println(lib.Describe(holder{lib.NewHolder("f")}), lib.Describe(&holder{lib.NewHolder("g")}))
	fmt.Println(lib.Describe(shared{sharedHits}), lib.Describe(sharedHits))

	// lib makes one of these conversions too, and both answer alike.
	fmt.Println(lib.Own(named), lib.Describe(named))
	fmt.Println(lib.Asks(named), lib.Asks(&counter), lib.Asks(lib.NewHolder("h")))

	// The interface value holds what was put in it.
	var d lib.Describer = lib.Twice{Wrapped: lib.Wrapped{Named: named}}
	twice, ok := d.(lib.Twice)
	fmt.Println(twice.Name, ok, d == lib.Describer(lib.Twice{Wrapped: lib.Wrapped{Named: named}}))
	fmt.Printf("%T %v\n", d, d)

	// A nil pointer reaches the method of a pointer receiver only when it is called.
	defer func() { fmt.Println("recovered:", recover() != nil) }()
	var none *lib.Counter
	fmt.Println(lib.Describe(none))
}

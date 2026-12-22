// Program ForeignUnexportedPromotion meets another package's sealed interfaces the one way Go allows: by embedding a type
// of that package's which has the unexported methods. google.golang.org/grpc's CallOption is the case, which every
// client library implements by embedding grpc.EmptyCallOption. The converted method is internal to the other assembly, so
// the interface member calls it through .NET's UnsafeAccessor, on the embedded value itself.
package main

import (
	"fmt"

	"ForeignUnexportedPromotion/lib"
	"ForeignUnexportedPromotion/mid"
)

// retryOption is etcd's retryOption: grpc's empty option, and a field of its own.
type retryOption struct {
	lib.EmptyCallOption
	tries int
}

// named has a method before of its own, main's, beside the one it promotes, lib's: lib calls lib's.
type named struct{ lib.NamedOption }

func (named) before(note string) string { return "main's before, " + note }

// counting reaches pointer-receiver methods through a value it holds, so only *counting is a CallOption.
type counting struct{ lib.CountingOption }

// shared reaches them through a pointer it holds, so shared is one too.
type shared struct{ *lib.CountingOption }

// quiet reaches them on a type with no fields, by value and by pointer.
type quiet struct {
	lib.Quiet
	note string
}
type quietShared struct{ *lib.Quiet }

// twoLevels is two embeds away, the outer one main's own.
type inner struct{ lib.CountingOption }
type twoLevels struct{ inner }
type throughPointer struct{ *inner }

// EmptyCallOption has the embedded field's own name.
type EmptyCallOption struct{ lib.EmptyCallOption }

type square struct{ lib.Square }

// string is a method of main's own, beside lib's.
func (square) string() string { return "main's string" }

type sided struct {
	lib.Sides
	*lib.Labels
}

// tagged is a generic type of main's over lib's plain one.
type tagged[T any] struct {
	lib.NamedOption
	tag T
}

// cell and pair embed lib's generic type, at one instantiation and at their own.
type cell struct{ lib.Box[int] }
type pair[T any] struct {
	lib.Box[T]
	second T
}

// renamed is defined over a struct, so it has the struct's embeds. NamedOption is too, and has an embed's own name.
type renamed twoLevels
type NamedOption named
type elsewhere mid.Deep

// alias names lib's type, and the field of viaAlias.
type alias = lib.NamedOption
type viaAlias struct{ alias }

// local is main's interface over lib's: it adds a method.
type local interface {
	lib.CallOption
	Level() int
}

type leveled struct{ mid.Option }

func (l leveled) Level() int { return l.Option.Level }

func invoke(title string, options ...lib.CallOption) {
	log, err := lib.Invoke(options...)
	fmt.Println(title, log, err)
}

func inFunction[T any](tag T) lib.CallOption {
	type option struct {
		lib.NamedOption
		tag T
	}

	return option{lib.NamedOption{Name: fmt.Sprint("function ", tag)}, tag}
}

func newTagged[T any](name string, tag T) lib.CallOption {
	return tagged[T]{lib.NamedOption{Name: name}, tag}
}

func main() {
	invoke("empty:", retryOption{tries: 3}, &retryOption{})
	fmt.Println(lib.Invoke(retryOption{}))

	invoke("rival:", named{lib.NamedOption{Name: "value"}}, &named{lib.NamedOption{Name: "pointer"}})
	fmt.Println(named{}.before("called by name"))
	fmt.Println(lib.Prepare(named{lib.NamedOption{Name: "rival"}}))
	invoke("refused:", named{})

	c := &counting{}
	invoke("counting:", c, c)
	fmt.Println(c.Calls)

	s := shared{&lib.CountingOption{Calls: 100}}
	invoke("shared:", s, &s)
	fmt.Println(s.Calls)

	invoke("quiet:", &quiet{note: "n"}, quietShared{&lib.Quiet{}}, &quietShared{&lib.Quiet{}})

	t := &twoLevels{}
	p := throughPointer{&t.inner}
	invoke("two levels:", t, p, &p)
	fmt.Println(t.Calls, p.Calls)

	invoke("same name:", EmptyCallOption{}, &EmptyCallOption{})

	fmt.Println(lib.Describe(square{lib.Square{Label: "box"}}))
	fmt.Println(lib.Describe(&square{lib.Square{Label: "crate"}}), square{}.string())

	both := sided{lib.Sides{Count: 3}, &lib.Labels{Label: "abc"}}
	fmt.Println(lib.Side(both), lib.Side(&both), both.Label)

	invoke("generic:", newTagged("int", 1), newTagged("string", "s"), &tagged[bool]{lib.NamedOption{Name: "bool"}, true})

	d := &renamed{}
	invoke("defined over a struct:", d, NamedOption{lib.NamedOption{Name: "named"}}, elsewhere{mid.Option{NamedOption: lib.NamedOption{Name: "elsewhere"}}})
	fmt.Println(d.Calls)

	invoke("alias:", viaAlias{alias{Name: "alias"}})
	invoke("in a function:", inFunction(5), inFunction("five"))
	invoke("no name:", struct{ lib.NamedOption }{lib.NamedOption{Name: "struct"}}, &struct{ *lib.NamedOption }{&lib.NamedOption{Name: "pointer"}})

	x := &cell{}
	fmt.Println(lib.Get(cell{lib.Box[int]{Value: 7}}), lib.Store(x, 8), lib.Store(x, "no"), x.Value)

	y := &pair[string]{second: "2"}
	fmt.Println(lib.Get(pair[bool]{}), lib.Store(y, "one"), y.Value, y.second)

	invoke("another package's:", mid.Option{NamedOption: lib.NamedOption{Name: "mid"}}, &mid.Option{NamedOption: lib.NamedOption{Name: "*mid"}})
	invoke("deeper:", mid.Deep{Option: mid.Option{NamedOption: lib.NamedOption{Name: "deep"}}})

	counted := mid.Counted{CountingOption: &lib.CountingOption{}}
	invoke("another package's pointer:", counted, &counted)
	fmt.Println(counted.Calls)

	var l local = leveled{mid.Option{NamedOption: lib.NamedOption{Name: "local"}, Level: 2}}
	invoke("interface of main's:", l)
	fmt.Println(l.Level())

	var anonymous interface {
		lib.CallOption
		Level() int
	} = &leveled{mid.Option{NamedOption: lib.NamedOption{Name: "anonymous"}, Level: 4}}
	invoke("anonymous interface:", anonymous)

	log, err := lib.InvokeAs(retryOption{})
	fmt.Println("type argument:", log, err)
	log, err = lib.InvokeAs(c)
	fmt.Println("pointer type argument:", log, err, c.Calls)
	log, err = lib.InvokeAs(shared{&c.CountingOption})
	fmt.Println("pointer embed type argument:", log, err, c.Calls)

	var option lib.CallOption = named{lib.NamedOption{Name: "same"}}
	_, isNamed := option.(named)
	fmt.Println(option == lib.CallOption(named{lib.NamedOption{Name: "same"}}), isNamed)
	fmt.Printf("%T %v\n", option, option)

	defer func() { fmt.Println("nil embed:", recover() != nil) }()
	invoke("unreached:", shared{})
}

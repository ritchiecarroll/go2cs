package main

import "fmt"

// A method named with a C# keyword, promoted from an embedded interface. The generated code writes such a name escaped,
// and go2cs-gen has to find it among the interface's own, which have no escape.
type closer interface {
	Name() string
	sealed(n int) string
	lock() *door
}
type nameSealed interface {
	Name() string
	sealed(n int) string
}
type onlySealed interface{ sealed(n int) string }

type door struct{ name string }

func (d door) Name() string        { return d.name }
func (d door) sealed(n int) string { return fmt.Sprint(d.name, " sealed ", n) }
func (d door) lock() *door         { return &door{d.name + "+"} }

type turnstile struct{ count int }

func (g *turnstile) Name() string        { g.count++; return fmt.Sprint("gate ", g.count) }
func (g *turnstile) sealed(n int) string { g.count += n; return fmt.Sprint("gate sealed ", g.count) }
func (g *turnstile) lock() *door         { g.count++; return &door{fmt.Sprint(g.count)} }

type named struct{}

func (named) Name() string { return "named" }

type holdsCloser struct{ closer }
type belowCloser struct{ holdsCloser }
type belowPointer struct{ *holdsCloser }
type genericCloser[T any] struct {
	closer
	value T
}
type belowGeneric struct{ genericCloser[int] }

// Each method from another embed.
type twoEmbeds struct {
	onlySealed
	named
}
type genericTwo[T any] struct {
	onlySealed
	named
	value T
}
type holdsOnly struct{ onlySealed }
type twoBelow struct {
	holdsOnly
	*named
}

// sealed is the struct's own, and lock the interface's.
type ownSealed struct{ closer }

func (ownSealed) sealed(n int) string { return "own" }

func describe(what string, values ...nameSealed) {
	fmt.Print(what)

	for _, value := range values {
		fmt.Print(" | ", value.Name(), ", ", value.sealed(1))

		if c, ok := value.(closer); ok {
			fmt.Print(", ", c.lock().name)
		}

		if only, ok := value.(onlySealed); ok {
			sealed := only.sealed
			fmt.Print(", ", sealed(2))
		}
	}

	fmt.Println()
}

func promotedKeywords() {
	holds := holdsCloser{door{"front"}}
	counts := holdsCloser{&turnstile{}}
	generic := genericCloser[int]{door{"side"}, 1}

	describe("holdsCloser", holds, &holds, counts, &counts)
	describe("belowCloser", belowCloser{holds}, &belowCloser{counts})
	describe("belowPointer", belowPointer{&holds}, &belowPointer{&counts})
	describe("genericCloser", generic, &generic, &genericCloser[string]{&turnstile{10}, "s"})
	describe("belowGeneric", belowGeneric{generic}, &belowGeneric{generic})
	describe("twoEmbeds", twoEmbeds{door{"back"}, named{}}, &twoEmbeds{&turnstile{20}, named{}})
	describe("genericTwo", genericTwo[int]{door{"top"}, named{}, 1}, &genericTwo[string]{&turnstile{30}, named{}, "s"})
	describe("twoBelow", twoBelow{holdsOnly{door{"low"}}, &named{}}, &twoBelow{holdsOnly{&turnstile{40}}, &named{}})
	describe("ownSealed", ownSealed{door{"own door"}}, &ownSealed{&turnstile{50}})
}

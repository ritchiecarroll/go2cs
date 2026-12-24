// Package alias names another package's interface with an alias called System.
package alias

import (
	"fmt"

	"TypeNamedSystem/iface"
)

// An alias of the framework's name.
type System = iface.System

type holder struct {
	System
	n int
}

type pair[T System] struct{ a, b T }

func (p pair[T]) names() string { return p.a.Name() + p.b.Name() }

func use(s System, f func(System) string) string { return f(s) }

func Aliases() {
	var s System = iface.Impl(1)
	h := holder{s, 2}
	fmt.Println(h.Name(), h, use(h, func(s System) string { return s.String() }), pair[System]{s, h}.names())
	_, ok := any(h).(System)
	fmt.Println(ok)
}

// Package mt has a module path that is the end of `fmt`. Where the converter wrote a whole type as text, it cut
// "mt." out of `fmt.Stringer`, and the C# named a type `fStringer` that does not exist.
package mt

import (
	"fmt"
	"strings"
)

type label string

func (l label) String() string { return "label " + string(l) }

func apply(f func(fmt.Stringer) string, v fmt.Stringer) string { return f(v) }

func join(all ...fmt.Stringer) int { return len(all) }

// Run prints what each shape that names fmt.Stringer inside another type reads back.
func Run() {
	show := func(s fmt.Stringer) string { return s.String() }
	fmt.Println(apply(show, label("a")))

	byName := map[string]fmt.Stringer{"b": label("b")}
	fmt.Println(byName["b"])

	var writers []func(*strings.Builder, fmt.Stringer)
	writers = append(writers, func(w *strings.Builder, s fmt.Stringer) { w.WriteString(s.String()) })

	var b strings.Builder
	writers[0](&b, label("c"))
	fmt.Println(b.String())

	fmt.Println(join(label("d"), label("e")))
}

package main

import (
	"fmt"

	"go2cs/P3K2/lib"
)

type Label struct{ L string }

func (l *Label) Set(s string) { l.L = s }

type keep struct{ t lib.Tagged[Label, *Label] }

func main() {
	fmt.Println(lib.Home())

	// The home-instantiated type, written here with this package's type and with the library's.
	a := lib.Tagged[Label, *Label]{V: Label{L: "a"}}
	a.Ptr().Set("main")
	b := &lib.Tagged[lib.Mark, *lib.Mark]{}
	b.Ptr().Set("mark")
	fmt.Println(a.V, a.Size(), b.V)

	k := keep{t: lib.Tagged[Label, *Label]{V: Label{L: "k"}}}
	k.t.Ptr().Set("kept")
	s := []lib.Tagged[Label, *Label]{{V: Label{L: "s"}}}
	fmt.Println(k.t.V, s[0].V, len(s))

	// The type its home never instantiates.
	o := lib.Only[Label, *Label]{V: Label{L: "o"}}
	o.Ptr().Set("only")
	fmt.Println(o.V)
}

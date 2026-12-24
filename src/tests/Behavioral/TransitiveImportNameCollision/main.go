package main

import (
	"fmt"

	"TransitiveImportNameCollision/forked/atomic"
	"TransitiveImportNameCollision/forked/os"
	"TransitiveImportNameCollision/forked/reflect"
	"TransitiveImportNameCollision/wrap"
)

// Each fork shares its package NAME with the standard package its map type is built from, and this file
// imports only the forks, so the standard type is reached here only through the fork's declaration.
func main() {
	e := reflect.Equalities{}
	fmt.Println("plain:", e.Add(1).Add("s").Add(2).Len())

	s := atomic.Slots{}
	fmt.Println("generic:", s.Set("a", 7).Get("a"), s.Get("b"))

	m := os.Modes{"d": os.Dir(), "f": 0o644}
	fmt.Println("alias control:", m.Dirs())

	q := reflect.Eqs{1: 2}
	fmt.Println("reserved member:", q.Sum())

	g := reflect.Gts{}
	fmt.Println("reserved generic member:", g.Put(1, 3).Put(2, 4).Sum())

	importedControl()
	dotControl()

	wrap.Both()
	wrap.One()
	wrap.Sibling()
	wrap.Hidden()
	wrap.Boxes()
}

package main

import (
	"fmt"

	"example.com/f4/fatomic"
	"example.com/f4/fos"
	"example.com/f4/freflect"
)

// Each fork shares its package NAME with the standard package its map type is built
// from, so the standard type is reached here only through the fork.
func main() {
	e := reflect.Equalities{}
	fmt.Println(e.Len())

	s := atomic.Slots{}
	fmt.Println(s.Get("a"))

	m := os.Modes{}
	fmt.Println(m.Dirs())
}

package main

import (
	. "DotImportNameCollision/a/keys"
	"DotImportNameCollision/c/door"
)

// A file that dot-imports one of the two packages and imports neither by name: it reaches the other through the
// result of door.Open. The dot-imported package's types still need the name `keys`.

var names = map[string]*Key{}

func opened(named func(*Key) string, counts ...Count) (string, int, Count) {
	k := NewKey("reached")
	names[k.Name()] = k
	other := door.Open(9)
	var total Count
	for _, c := range counts {
		total += c
	}
	return named(names["reached"]), other.ID(), total
}

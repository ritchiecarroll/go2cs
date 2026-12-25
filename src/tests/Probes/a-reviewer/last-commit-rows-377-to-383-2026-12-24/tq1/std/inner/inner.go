// Package inner holds the types that std publishes under the same names.
package inner

type Funcs map[string]int

type Leaf struct{ N int }

func (l *Leaf) String() string { return "leaf" }
func (l Leaf) Kind() int       { return l.N }

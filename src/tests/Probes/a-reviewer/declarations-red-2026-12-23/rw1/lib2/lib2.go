// Package lib2 has a field Name at several depths.
package lib2

type hid interface{ Hid() string }

type inner struct {
	hid
	Name string
}

type plain struct{ Name string }

type mid struct{ inner }

type F1 struct{ Name string } // the field itself
type F2 plain                 // a defined type over an unexported struct with the field
type F3 mid                   // a defined type over an unexported struct that embeds the struct with the field
type F4 struct{ inner }       // a struct that embeds the unexported struct with the field
type F5[T any] struct {
	plain
	val T
}

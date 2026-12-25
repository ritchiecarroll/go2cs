// Package lib2 has a defined type over an unexported struct whose field Name lies in an embedded struct.
package lib2

type inner struct{ Name string }

type mid struct{ inner }

type F3 mid

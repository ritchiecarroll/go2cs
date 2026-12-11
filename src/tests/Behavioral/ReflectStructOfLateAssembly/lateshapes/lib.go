// Package lateshapes is the library half of the ReflectStructOfLateAssembly guard. It has no init and no package
// variables, so nothing loads its assembly before a function in it is first called, and it is the only package in the
// program that writes the unnamed struct types below.
package lateshapes

// Make returns a value of an unnamed struct type that only this package writes.
func Make() struct{ LateField7 int } { return struct{ LateField7 int }{7} }

// Pair returns a value of a second such type, with a tag and an unexported field.
func Pair() struct {
	A string `json:"a"`
	b int
} {
	return struct {
		A string `json:"a"`
		b int
	}{"x", 2}
}

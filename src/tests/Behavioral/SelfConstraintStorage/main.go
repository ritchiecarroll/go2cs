// A SELF-REFERENTIAL constraint (`T Lesser[T]`) over a T that is HELD: in a field, a slice, a map or another generic type.
// A pointer argument stays the pointer there, so the storage is the caller's own: a slice of pointers is passed and sorted
// in place, a pointer read back out is the one put in, and a map keyed by it finds it.
//
//   - storage.go: struct fields, and values read out of them.
//   - slices.go: slices and variadic lists, over a pointer and over a value.
//   - trees.go: a tree and a set over an ordered element.
//   - graph.go: a graph whose two constraints name each other.
//   - funcs.go: a T behind a func parameter or result, and the generics taken as func values.
package main

func main() {
	storage()
	overSlices()
	trees()
	graph()
	funcs()
}

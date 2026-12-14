// Package ylib is major version 2 spelled as a name.vN suffix (ylib.v2), as gopkg.in/yaml.v2 is
// `package yaml`.
package ylib

// Node has one name in both majors.
type Node struct{ Tag string }

func Parse(tag string) Node { return Node{Tag: tag + "@v2"} }

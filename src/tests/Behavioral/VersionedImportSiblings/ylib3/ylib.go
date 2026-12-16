// Package ylib is major version 3 spelled as a name.vN suffix (ylib.v3), as gopkg.in/yaml.v3 is
// `package yaml`.
package ylib

// Node has one name in both majors.
type Node struct{ Tag string }

func Parse(tag string) Node { return Node{Tag: tag + "@v3"} }

// Loaded is set by the package's init, so an importer's init hook names this major's own class.
var Loaded string

func init() { Loaded = "ylib.v3 loaded" }

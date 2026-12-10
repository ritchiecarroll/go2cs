// Package yaml stands in for gopkg.in/yaml.v3: its directory is yaml.v3 and its package name is yaml, so
// the two majors share a parent and a package name and differ only in the directory's version suffix.
package yaml

// Version reports which major answered.
func Version() int {
	return 3
}

// Doc is declared by both majors: one name, two types.
type Doc struct {
	Major int
}

// Node is an exported alias: an importer that names it renders the alias's TARGET, this package's class.
type Node = Doc

// Load returns this major's Doc.
func Load() Doc {
	return Doc{Major: 3}
}

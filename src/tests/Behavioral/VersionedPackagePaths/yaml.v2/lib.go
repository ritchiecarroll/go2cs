// Package yaml stands in for gopkg.in/yaml.v2: its directory is yaml.v2 and its package name is yaml, so
// the two majors share a parent and a package name and differ only in the directory's version suffix.
package yaml

// Version reports which major answered.
func Version() int {
	return 2
}

// Doc is declared by both majors: one name, two types.
type Doc struct {
	Major int
}

// Load returns this major's Doc.
func Load() Doc {
	return Doc{Major: 2}
}

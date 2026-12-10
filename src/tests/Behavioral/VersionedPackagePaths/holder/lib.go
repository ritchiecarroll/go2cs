// Package holder imports only the v2 majors. It is named for its directory, so its namespace is the module's
// own, and its `yaml` import sits beside the namespace the yaml.vN directories add under that same parent.
package holder

import (
	"VersionedPackagePaths/codec/v2"
	"VersionedPackagePaths/yaml.v2"
)

// Majors reports the majors this package was built against.
func Majors() (int, int) {
	return yaml.Version(), codec.Version()
}

// Doc returns a v2 Doc.
func Doc() yaml.Doc {
	return yaml.Load()
}

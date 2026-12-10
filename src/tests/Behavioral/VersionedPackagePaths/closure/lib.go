// Package closure imports the v3 majors directly and reaches the v2 majors only through holder, so its own
// compilation references both majors of each pair although its source names one.
package closure

import (
	"fmt"

	"VersionedPackagePaths/codec/v3"
	"VersionedPackagePaths/holder"
	"VersionedPackagePaths/yaml.v3"
)

// Report names the majors on both sides of the closure.
func Report() string {
	y2, c2 := holder.Majors()
	d := holder.Doc()

	return fmt.Sprintf("closure yaml %d %d codec %d %d doc %d", y2, yaml.Version(), c2, codec.Version(), d.Major)
}

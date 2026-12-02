// Package driver registers itself from its init function, as a database driver does.
package driver

import "PackageVarDriverInit/registry"

func init() { registry.Register("d", "ok") }

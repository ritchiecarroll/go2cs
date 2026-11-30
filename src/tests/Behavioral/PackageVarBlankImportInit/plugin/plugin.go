// Package plugin registers itself when it is initialized.
package plugin

import (
	"fmt"

	"PackageVarBlankImportInit/registry"
)

var _ = announce("plugin-var")

func announce(name string) bool {
	fmt.Println("plugin var initializer")
	return registry.Register(name)
}

func init() {
	fmt.Println("plugin init")
	registry.Register("plugin-init")
}

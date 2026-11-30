// Package mid reads base's variables from its own initializers.
package mid

import (
	"fmt"

	"PackageVarInitOrderPackages/base"
)

// Sum reads base after base is fully initialized.
var Sum = base.Trace("mid.Sum", base.First+base.Second+base.Third)

func init() { fmt.Println("init mid", Sum) }

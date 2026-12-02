// Package helperstart waits, in an initializer, for a goroutine that another package of the module starts.
package helperstart

import "PackageVarGoroutineForeignStart/runner"

var base = 3

// Doubled is computed on runner's goroutine from base.
var Doubled = runner.Run(func() int { return base * 2 })

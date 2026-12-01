// Package-variable initialization guard: an initializer that waits for a goroutine which another
// package starts, running a function this package hands it.
//
// Each imported package has one initializer of this shape, so each is the first of its package:
// sync.WaitGroup.Go (wgstart), a helper in another package of the module (helperstart, through
// runner) and time.AfterFunc (timerstart). Each goroutine reads the package's variable base while
// the initializer waits. Go prints 9, 6 and 6.
package main

import (
	"fmt"

	"PackageVarGoroutineForeignStart/helperstart"
	"PackageVarGoroutineForeignStart/timerstart"
	"PackageVarGoroutineForeignStart/wgstart"
)

func main() {
	fmt.Println(wgstart.Total, helperstart.Doubled, timerstart.Timed)
}

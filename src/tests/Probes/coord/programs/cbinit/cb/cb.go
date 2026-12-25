// Package cb makes a Windows callback while it initializes, as modernc.org/libc does, and one on demand.
package cb

import (
	"fmt"
	"os"
	"syscall"
)

type Named interface{ Name() string }

type thing struct{ n string }

func (t *thing) Name() string { return t.n }

var made any = &thing{"asserted in init"}

var Early uintptr

var Asserted string

func init() {
	fmt.Println("cb init")
	if v, ok := made.(Named); ok {
		Asserted = v.Name()
	} else {
		Asserted = "NOT ASSERTED"
	}
	if os.Getenv("CB_EARLY") == "1" {
		Early = syscall.NewCallback(func(a uintptr) uintptr { return a + 1 })
	}
}

func Late() uintptr { return syscall.NewCallback(func(a uintptr) uintptr { return a + 2 }) }

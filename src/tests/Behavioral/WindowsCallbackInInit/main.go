//go:build windows

// WindowsCallbackInInit guards issue 161: a callback that an imported package makes while it initializes.
//
// A Native AOT executable runs every module initializer before the entry point, an imported package's before the
// program's own. The package's initialization ran from there, at once, before the native code of its callback type was
// registered, and syscall.NewCallback panicked: "no native code for callback type". modernc.org/libc makes such a
// callback, so a program that uses modernc.org/sqlite stopped at its start. The initialization now waits for the
// program's entry point, as on the JIT, where this row passed before; so its published run is the one that tells.
package main

import (
	"fmt"

	"WindowsCallbackInInit/hook"
)

var early = hook.Count("main's variable")

func init() {
	hook.Count("main's init")
}

func main() {
	fmt.Println(hook.Order)
	fmt.Println("same callback:", hook.Made == hook.Make())
	fmt.Println("calls:", hook.Call(), "early:", early)
}

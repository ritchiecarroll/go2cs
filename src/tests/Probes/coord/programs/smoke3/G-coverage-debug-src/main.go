package main

import (
	"bytes"
	"fmt"
	"runtime/coverage"
	"runtime/debug"
)

func main() {
	// runtime/coverage's cfile imports internal/coverage/decodemeta, so this program loads that package at init.
	var meta bytes.Buffer
	fmt.Println("WriteMeta fails without -cover:", coverage.WriteMeta(&meta) != nil)
	fmt.Println("ClearCounters fails without -cover:", coverage.ClearCounters() != nil)

	old := debug.SetGCPercent(150)
	fmt.Println("SetGCPercent round trip:", debug.SetGCPercent(old))
}

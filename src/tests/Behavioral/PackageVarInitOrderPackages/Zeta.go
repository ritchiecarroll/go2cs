package main

import (
	"fmt"

	"PackageVarInitOrderPackages/base"
)

var X1 = base.Trace("main.X1", 5)

func init() { fmt.Println("init Zeta.go") }

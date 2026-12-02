package main

import (
	"fmt"

	"PackageVarInitOrderPackages/mid"
)

var Y1 = mid.Sum * 2

var Z1 = func() int { fmt.Println("init var main.Z1"); return 0 }()

func init() { fmt.Println("init alpha.go", Z1) }

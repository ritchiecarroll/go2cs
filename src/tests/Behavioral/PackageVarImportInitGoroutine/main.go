// Package-variable initialization guard: an imported package's init function that waits for a goroutine calling
// that package, in a program that .NET compiles with full optimization at once.
//
// With tiered compilation off, compiling the program's own module initializer already loads the packages it names,
// before the program has registered its initialization. The imported package must then still leave its init function
// to the program's entry point: run inside its module initializer, it would wait for ever, because the goroutine needs
// that module. The program starts itself again with each setting, which means nothing to the Go program.
package main

import (
	"fmt"
	"os"
	"os/exec"

	"PackageVarImportInitGoroutine/waits"
)

func main() {
	fmt.Println("result", waits.Result)

	if len(os.Args) > 1 {
		return
	}

	self, err := os.Executable()

	if err != nil {
		panic(err)
	}

	for _, setting := range []string{"DOTNET_TieredCompilation=0", "DOTNET_TC_QuickJit=0"} {
		child := exec.Command(self, "child")
		child.Env = append(os.Environ(), setting)
		out, err := child.CombinedOutput()
		fmt.Printf("%s: %s%v\n", setting, out, err)
	}
}

// Package-variable initialization guard: an initializer that waits for a goroutine which it starts indirectly.
//
// Each imported package has one initializer of this shape, so each is the first of its package. The goroutine reads the
// package's variable base while the initializer waits. As a C# field initializer it would run inside the class's type
// initializer, the read would wait for that to finish, and the program would never end.
package main

import (
	"fmt"

	"PackageVarGoroutineIndirectStart/funcstart"
	"PackageVarGoroutineIndirectStart/ifacestart"
	"PackageVarGoroutineIndirectStart/jobstart"
	"PackageVarGoroutineIndirectStart/returnedstart"
	"PackageVarGoroutineIndirectStart/taskstart"
	"PackageVarGoroutineIndirectStart/typestart"
)

func main() {
	fmt.Println("ifacestart", ifacestart.Answer)
	fmt.Println("funcstart", funcstart.Answer)
	fmt.Println("taskstart", taskstart.Answer)
	fmt.Println("jobstart", jobstart.Answer)
	fmt.Println("typestart", typestart.Answer)
	fmt.Println("returnedstart", returnedstart.Answer)
}

// The value of a method of a nil interface: Go panics where it is taken, whether or not it is called afterwards.
package main

import (
	"NilInterfaceMethodValue/bind"
	"NilInterfaceMethodValue/defined"
	"NilInterfaceMethodValue/values"
)

func main() {
	bind.Run()
	bind.RunUses()
	values.Run()
	defined.Run()
}

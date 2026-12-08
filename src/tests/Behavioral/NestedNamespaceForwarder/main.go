package main

import (
	"fmt"
	osexec "os/exec"

	"NestedNamespaceForwarder/lib"
)

// MainWrapper is the root-namespace case: package main's namespace go does not enclose go.os either.
type MainWrapper struct {
	*osexec.ExitError
}

type errorCoder interface {
	Error() string
	ExitCode() int
}

func main() {
	for _, line := range lib.Probe() {
		fmt.Println(line)
	}

	var m errorCoder = MainWrapper{&osexec.ExitError{}}
	fmt.Println(m.Error(), m.ExitCode())
}

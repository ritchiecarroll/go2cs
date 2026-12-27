// The start of golang.org/x/sys/cpu, for linux: its init reads the processor through assembly that differs per architecture.
package main

import (
	"fmt"
	"runtime"

	"golang.org/x/sys/cpu"
)

func main() {
	fmt.Println("started") // not reached if the start of package cpu stops the program

	switch runtime.GOARCH {
	case "arm64":
		fmt.Println("arm64 FP, ASIMD:", cpu.ARM64.HasFP, cpu.ARM64.HasASIMD) // true true on every arm64 Linux
	case "amd64":
		fmt.Println("amd64 SSE2:", cpu.X86.HasSSE2) // true on every amd64
	}
}

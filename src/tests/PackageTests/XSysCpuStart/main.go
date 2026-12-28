// The start of golang.org/x/sys/cpu and the auxiliary vector of golang.org/x/sys/unix, for linux.
package main

import (
	"fmt"
	"runtime"

	"golang.org/x/sys/cpu"
	"golang.org/x/sys/unix"
)

func main() {
	fmt.Println("started") // not reached if the start of package cpu stops the program

	switch runtime.GOARCH {
	case "arm64":
		fmt.Println("arm64 FP, ASIMD:", cpu.ARM64.HasFP, cpu.ARM64.HasASIMD) // true true on every arm64 Linux
	case "amd64":
		fmt.Println("amd64 SSE2:", cpu.X86.HasSSE2) // true on every amd64
	}

	vec, err := unix.Auxv()
	fmt.Println("Auxv", len(vec) > 4, err)

	for _, kv := range vec {
		if kv[0] == 6 { // AT_PAGESZ
			fmt.Println("AT_PAGESZ", int(kv[1]) == unix.Getpagesize())
		}
	}
}

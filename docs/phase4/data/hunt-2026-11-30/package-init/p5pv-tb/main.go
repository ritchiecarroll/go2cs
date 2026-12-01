package main

import (
	"fmt"

	"go2cs/probe/lib"
)

var started = stamp()

func stamp() string { return "started" }

func main() {
	fmt.Println(started, lib.UserAgent, lib.Agent())
}

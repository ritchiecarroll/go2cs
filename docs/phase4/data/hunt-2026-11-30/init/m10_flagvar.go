package main

import (
	"flag"
	"fmt"
)

var verbose = flag.Bool("v", false, "verbose output")

func main() {
	err := flag.CommandLine.Parse([]string{"-v"})
	fmt.Println("parse error:", err)
	fmt.Println("verbose:", *verbose)
}

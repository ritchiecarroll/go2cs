package main

import (
	"flag"
	"fmt"
)

var verbose = flag.Bool("v", false, "verbose output")

func main() {
	flag.Parse()
	fmt.Println("verbose:", *verbose)
}

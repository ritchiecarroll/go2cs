package main

import (
	"fmt"
	"os"
)

func Main() int {
	fmt.Println("in Main", len(os.Args))
	return 3
}

func main() {
	os.Exit(Main())
}

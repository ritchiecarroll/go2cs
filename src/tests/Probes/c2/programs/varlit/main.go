package main

import (
	"fmt"
	"log"
	"os"

	"example/varlit/lib"
)

func main() {
	a := lib.App{Log: log.New(os.Stdout, "", 0)}
	logger := a.Log
	logger.Println("one", 1)
	fmt.Println("done")
}

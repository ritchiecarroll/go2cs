package main

import (
	"log"
	"os"

	"example/ptrlog/loggers"
)

type app struct{ Log loggers.Logger }

func main() {
	a := &app{log.New(os.Stdout, "", 0)}
	logger := a.Log
	logger.Println("three", 1)
}

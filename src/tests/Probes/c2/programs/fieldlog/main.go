package main

import (
	"log"
	"os"

	"example/fieldlog/loggers"
)

type app struct{ Log loggers.Logger }

func (a *app) run() {
	logger := a.Log
	logger.Println("one", 1)
}

func main() { (&app{log.New(os.Stdout, "", 0)}).run() }

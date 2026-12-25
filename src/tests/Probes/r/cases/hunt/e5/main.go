package main

import "example.com/e5/loggers"

func main() {
	logger := loggers.New("> ")
	logger.Println("one", "two")
	logger.Println("one", 3)
	log := logger
	log.Println("four", "five", 6)
	other := logger
	other.Println("seven")
}

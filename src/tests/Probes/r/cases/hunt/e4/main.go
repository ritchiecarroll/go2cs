package main

import "example.com/e4/loggers"

type local interface{ Println(v ...any) }

func main() {
	logger := loggers.New("> ")
	logger.Println("one", "two")
	var l local = logger
	l.Println("local", 6)
}

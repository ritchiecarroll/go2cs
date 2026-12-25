package main

import "example.com/e1/loggers"

type app struct{ Log loggers.Logger }

type local interface{ Println(v ...any) }

func main() {
	a := &app{Log: loggers.New("> ")}
	logger := a.Log
	logger.Println("one", "two")
	func() {
		logger.Println("inner", 3)
		switch path := "x"; path {
		case "x":
			logger.Println("Source changed", path)
		}
	}()
	logger.Println("alone")
	a.Log.Println("field", 4)
	logger.Printf("%v %v\n", "fmt", 5)
	var l local = logger
	l.Println("local", 6)
}

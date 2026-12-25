package main

import (
	"fmt"

	"example.com/varlit/loggers"
)

type Own interface {
	Println(v ...any)
}

type app struct {
	Log loggers.Logger
	o   Own
}

func (a *app) run() {
	a.Log.Println("field")
	a.Log.Println("field", 1, 'c', 2.5, nil)
	a.o.Println("own", 2)
}

func main() {
	var logger loggers.Logger = loggers.New()
	logger.Println("one", 2)
	logger.Println("one")
	logger.Println("a"+"b", "c")
	logger.Println()
	logger.Errorln(3, "x", "y")
	logger.Printf("%s %d\n", "s", 4)
	logger.With("k", "v").Println("w", 5)
	loggers.New().Println("direct", 6)
	a := &app{Log: logger, o: logger}
	a.run()
	defer logger.Println("deferred", 7)
	done := make(chan bool)
	go func() { logger.Println("go", 8); close(done) }()
	<-done
	f := logger.Println
	f("mv", 9)
	const k = "const"
	logger.Println(k, k+"x", len(k))
	fmt.Println("end")
}

package main

import "example.com/varlit2/loggers"

type app struct{ Log loggers.Logger }

type wide struct{ *app }

func (a *app) run() {
	logger := a.Log
	logger.Println("one", 1)
	defer func() { a.Log.Println("again") }()
}

func use(a *app) {
	logger := a.Log
	logger.Println("two", 1)
}

func main() {
	a := &app{loggers.New()}
	a.run()
	use(a)
	logger := a.Log
	logger.Println("three", 1)
	w := wide{a}
	l := w.Log
	l.Println("four", 1)
	ls := []loggers.Logger{l}
	m := ls[0]
	m.Println("five", 1)
	for _, n := range ls {
		n.Println("six", 1)
	}
}

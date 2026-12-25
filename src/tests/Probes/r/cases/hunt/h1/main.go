package main

import (
	"log"
	"os"

	"example.com/h1/loggers"
)

type app struct {
	Log  loggers.Logger
	std  *log.Logger
	logs []loggers.Logger
	sub  *sub
}

type sub struct{ in app }

type embeds struct{ app }

func (a *app) logger() loggers.Logger { return a.Log }

func (a *app) open() (loggers.Logger, error) { return a.Log, nil }

func pick(a *app) loggers.Logger { return a.Log }

func same[T any](v T) T { return v }

func main() {
	a := &app{Log: loggers.New("> "), std: log.New(os.Stdout, "", 0)}
	a.logs = []loggers.Logger{a.Log}
	a.sub = &sub{in: *a}

	fromFunc := loggers.New("> ")
	fromFunc.Println("fromFunc", 1)
	fromPick := pick(a)
	fromPick.Println("fromPick", 1)
	var typed loggers.Logger = a.Log
	typed.Println("typed", 1)

	field := a.Log
	field.Println("field", 1)
	var untyped = a.Log
	untyped.Println("untyped", 1)
	again := field
	again.Println("again", 1)
	method := a.logger()
	method.Println("method", 1)
	tuple, _ := a.open()
	tuple.Println("tuple", 1)
	element := a.logs[0]
	element.Println("element", 1)
	for _, ranged := range a.logs {
		ranged.Println("ranged", 1)
	}
	deep := a.sub.in.Log
	deep.Println("deep", 1)
	e := embeds{*a}
	promoted := e.Log
	promoted.Println("promoted", 1)
	value := *a
	direct := value.Log
	direct.Println("direct", 1)
	generic := same(a.Log)
	generic.Println("generic", 1)
	std := a.std
	std.Println("std", 1)
	assigned := fromFunc
	assigned = a.Log
	assigned.Println("assigned", 1)
	if inner := a.Log; inner != nil {
		inner.Println("inner", 1)
	}
	switch s := any(a.Log).(type) {
	case loggers.Logger:
		s.Println("switched", 1)
	}
}

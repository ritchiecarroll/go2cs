package main

import (
	"net/http"
	"os"

	"example.com/h2/loggers"
)

type alias = loggers.App

type own struct{ App *loggers.App }

func main() {
	p := &loggers.App{Log: loggers.New("> ")}
	foreignField := p.Log
	foreignField.Println("foreignField", 1)
	w := loggers.Wrap{App: *p}
	foreignPromoted := w.Log
	foreignPromoted.Println("foreignPromoted", 1)
	pw := &w
	foreignPromotedPointer := pw.Log
	foreignPromotedPointer.Println("foreignPromotedPointer", 1)
	promotedMethod := w.Me()
	fromMethod := promotedMethod.Log
	fromMethod.Println("fromMethod", 1)
	var q *alias = p
	aliased := q.Log
	aliased.Println("aliased", 1)
	o := own{p}
	viaOwn := o.App.Log
	viaOwn.Println("viaOwn", 1)
	anon := &struct{ L loggers.Logger }{p.Log}
	fromAnon := anon.L
	fromAnon.Println("fromAnon", 1)
	srv := &http.Server{Addr: "x"}
	_ = srv
	_ = os.Args
}

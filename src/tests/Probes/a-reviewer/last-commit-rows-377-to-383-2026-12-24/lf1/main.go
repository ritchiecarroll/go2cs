// A literal given to another package's ...any through every kind of receiver: a field read directly, a variable declared
// from it, a copy, an element, a range variable, a generic call's result, a parameter, a promoted field, a method value.
package main

import (
	"fmt"

	"lf1/lib"
)

type App struct {
	Log  *lib.Logger
	Val  lib.Logger
	Logs []*lib.Logger
	ByN  map[string]*lib.Logger
}

type Outer struct {
	*App
	lib.Deep
}

func (a *App) method() string { return a.Log.Println("recv", 1) + " / " + a.Val.Value("recvval", 2.5) }

func param(a *App, l *lib.Logger) string {
	return a.Log.Println("param", 'x') + " / " + l.Println("direct", true, nil)
}

func byValue(a App) string {
	logger := a.Log
	return a.Log.Println("byvalue") + " / " + logger.Println("byvalue var", 3)
}

type name string

func (n name) String() string { return "name " + string(n) }

func main() {
	a := &App{Log: &lib.Logger{Name: "L"}, Val: lib.Logger{Name: "V"}}
	a.Logs = []*lib.Logger{a.Log, {Name: "L2"}}
	a.ByN = map[string]*lib.Logger{"k": a.Log}
	fmt.Println("01", a.Log.Println("one", 1))
	logger := a.Log
	fmt.Println("02", logger.Println("one", 1), logger.Printf("%s-%d", "two", 2))
	l2 := logger
	l3 := l2
	fmt.Println("03", l2.Println("copy"), l3.Println("copy of copy", "x", 1.5))
	fmt.Println("04", a.Logs[1].Println("element"), a.ByN["k"].Println("map element"))
	first := a.Logs[0]
	fmt.Println("05", first.Println("element var", 'r'))
	for i, l := range a.Logs {
		fmt.Println("06", i, l.Println("range", i))
	}
	for k, l := range a.ByN {
		fmt.Println("07", l.Println("range map", k))
	}
	fmt.Println("08", lib.Pick(a.Log).Println("generic"), lib.Pick(logger).Println("generic of var"), lib.Pick[*lib.Logger](a.Log).Println("generic written"))
	picked := lib.Pick(a.Log)
	fmt.Println("09", picked.Println("generic var", nil, fmt.Errorf("e")))
	fmt.Println("10", a.method(), "|", param(a, a.Log), "|", byValue(*a))
	val := a.Val
	pv := &a.Val
	fmt.Println("11", a.Val.Value("val"), val.Value("val var"), pv.Value("val ptr"), pv.Println("val ptr println"))
	o := &Outer{App: a, Deep: lib.Deep{Holder: lib.Holder{Log: &lib.Logger{Name: "D"}}}}
	ol := o.App.Log
	dl := o.Deep.Log
	hl := o.Holder.Log
	fmt.Println("12", o.App.Log.Println("promoted"), ol.Println("promoted var"), dl.Println("deep var"), hl.Println("holder var"), o.Holder.Log.Println("holder"))
	f := a.Log.Println
	g := logger.Println
	h := (*lib.Logger).Println
	fmt.Println("13", f("method value"), g("method value of var", 1), h(logger, "method expression"), lib.Free("free", "two"))
	anon := &struct{ Log *lib.Logger }{a.Log}
	al := anon.Log
	fmt.Println("14", anon.Log.Println("anonymous"), al.Println("anonymous var"))
	func() {
		inner := logger
		fmt.Println("15", inner.Println("closure"), func() string { return logger.Println("literal") }())
	}()
	var typed *lib.Logger = a.Log
	var ifc interface{ Println(...any) string } = a.Log
	fmt.Println("16", typed.Println("typed"), ifc.Println("interface", name("n")))
	if l := a.Log; l != nil {
		fmt.Println("17", l.Println("if"))
	}
	switch l := a.Logs[1]; {
	default:
		fmt.Println("18", l.Println("switch"))
	}
	x, y := a.Log, a.Logs[1]
	x, y = y, x
	const c = "constant"
	fmt.Println("19", x.Println("pair"), y.Println("pair", c), logger.Println(c, "a"+"b", `raw`, "esc\t\"q\""))
}

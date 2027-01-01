// CallerAcrossAnInterface reaches a logger that counts frames from another package, as logr's front end reaches its sinks: through an
// interface or a function value, in a loop, a switch, beside a defer or a closure, and from func literals. Each form is called 30,000
// times, as .NET optimizes the program meanwhile, and the logger names the function that Go names.
package main

import (
	"fmt"
	"runtime"

	"go2cs/CallerAcrossAnInterface/front"
	"go2cs/CallerAcrossAnInterface/sink"
)

var s front.Sink = &sink.Text{}
var ss = []front.Sink{s}

// Each front end is small, and goes on after the call.

func usePlain() string           { r := front.Plain(s, "x"); return r }
func useLoop() string            { r := front.Loop(ss, "x"); return r }
func useSwitch() string          { r := front.Switch(s, 0, "x"); return r }
func useFrontExpression() string { r := front.Expression(s, "x"); return r }
func useEmbedded() string        { r := front.Embedded(front.Wrap{Sink: s}, "x"); return r }
func useDeferred() string        { r := front.Deferred(s, "x"); return r }

func literal() func() string { return func() string { r := s.Info("x"); return r } }

func loopLiteral() func() string {
	return func() string {
		r := ""
		for _, s := range ss {
			r = s.Info("x")
		}
		return r
	}
}

var lit, loopLit = literal(), loopLiteral()

func useLiteral() string     { r := lit(); return r }
func useLoopLiteral() string { r := loopLit(); return r }
func useInPlace() string {
	r := func() string { r := s.Info("x"); return r }()
	return r
}

func useExpression() string {
	f := front.Sink.Info
	r := f(s, "x")
	return r
}

// A closure beside the call (P3's note on J619): the sink names the caller of where.
func where() string {
	n := 0
	add := func() { n++ }
	add()
	r := s.Info("x")
	return r
}
func useWhere() string { r := where(); return r }

// above names the function two frames above the literal that asks: front.Each's own frame, and the caller of it.
func above(skip int) string {
	pc, _, _, _ := runtime.Caller(skip + 1)
	return runtime.FuncForPC(pc).Name()
}

func useEach() string {
	r := ""
	front.Each(1, func(i int) { r = above(1) + " " + above(2) })
	return r
}

func main() {
	for _, u := range []struct {
		name string
		use  func() string
	}{{"plain", usePlain}, {"loop", useLoop}, {"switch", useSwitch}, {"deferred", useDeferred}, {"literal", useLiteral}, {"literal with a loop", useLoopLiteral}, {"in place", useInPlace}, {"expression", useExpression}, {"closure beside", useWhere}, {"each", useEach},
		{"expression in the front end", useFrontExpression}, {"embedded interface", useEmbedded}} {
		seen := map[string]int{}
		for range 30000 {
			seen[u.use()]++
		}
		fmt.Println(u.name, seen)
	}
}

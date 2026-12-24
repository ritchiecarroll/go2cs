// Uses the testing package from a program that is not a test binary: what it answers there, the names a
// symbol table such as yaegi's lists, and the flags that testing.Init defines.
package main

import (
	"flag"
	"fmt"
	"testing"
)

// Package variables are initialized before main.
var testingAtInit = testing.Testing()

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panics:", r)
		}
	}()
	f()
}

func match(pat, str string) (bool, error) { return pat == str, nil }

// table names every function of the package, as an interpreter's symbol table does.
var table = map[string]any{
	"AllocsPerRun":  testing.AllocsPerRun,
	"Benchmark":     testing.Benchmark,
	"CoverMode":     testing.CoverMode,
	"Coverage":      testing.Coverage,
	"Init":          testing.Init,
	"Main":          testing.Main,
	"MainStart":     testing.MainStart,
	"RegisterCover": testing.RegisterCover,
	"RunBenchmarks": testing.RunBenchmarks,
	"RunExamples":   testing.RunExamples,
	"RunTests":      testing.RunTests,
	"Short":         testing.Short,
	"Testing":       testing.Testing,
	"Verbose":       testing.Verbose,

	"Cover":              (*testing.Cover)(nil),
	"CoverBlock":         (*testing.CoverBlock)(nil),
	"InternalExample":    (*testing.InternalExample)(nil),
	"InternalFuzzTarget": (*testing.InternalFuzzTarget)(nil),
}

func main() {
	fmt.Println("testing:", testing.Testing(), testingAtInit)
	fmt.Printf("coverage: %q %v\n", testing.CoverMode(), testing.Coverage())
	fmt.Println("names:", len(table))

	try("Short", func() { fmt.Println(testing.Short()) })
	try("Verbose", func() { fmt.Println(testing.Verbose()) })
	try("RunExamples", func() { fmt.Println(testing.RunExamples(match, nil)) })
	fmt.Println("defined:", flag.Lookup("test.v") != nil)

	testing.Init()
	testing.Init()
	try("Short", func() { fmt.Println(testing.Short()) })
	flag.VisitAll(func(f *flag.Flag) {
		if f.Name != "test.parallel" { // the number of processors
			fmt.Printf("  -%s=%s: %s\n", f.Name, f.DefValue, f.Usage)
		}
	})

	flag.CommandLine.Parse([]string{"-test.short", "-test.run=none", "rest"})
	fmt.Println("parsed:", testing.Short(), testing.Verbose(), flag.Args())
	flag.Set("test.v", "true")
	flag.Set("test.short", "false")
	fmt.Println("set:", testing.Short(), testing.Verbose())

	fmt.Println("examples:", testing.RunExamples(match, nil))
	testing.RunBenchmarks(match, []testing.InternalBenchmark{{Name: "BenchmarkX"}})
	testing.RegisterCover(testing.Cover{Mode: "set", Blocks: map[string][]testing.CoverBlock{"a.go": {{Line0: 1, Stmts: 2}}}})

	e := testing.InternalExample{Name: "ExampleX", Output: "x", Unordered: true}
	b := testing.CoverBlock{Line0: 1, Col0: 2, Line1: 3, Col1: 4, Stmts: 5}
	fmt.Println(e.Name, e.Output, e.Unordered, e.F == nil, b)
	fmt.Println(testing.InternalFuzzTarget{Name: "FuzzX"}.Name)
}

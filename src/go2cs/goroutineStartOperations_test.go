// goroutineStartOperations_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// The initializer of X in each program waits for a goroutine that reads base, or does not start one. One that may must
// be relocated: as a C# field initializer it would hang (issue #105).
func TestInitializerMayStartAGoroutine(t *testing.T) {
	const runner = `package runner

type Task struct{ F func() int }

func (t Task) Run() int { return Go(t.F) }

type Job interface{ Do() int }

type Base struct{ Hook func() int }

func (b *Base) Fire() int { return Go(b.Hook) }

type Counter struct{ n int }

func (c *Counter) N() int { return c.n }

var Hook func() int
var Queue = make(chan func())
var Numbers = make(chan int)

func Go(f func() int) int              { c := make(chan int); go func() { c <- f() }(); return <-c }
func All(fs []func() int) int          { return Go(fs[0]) }
func RunJob(j Job) int                 { return Go(j.Do) }
func Do[J Job]() int                   { var j J; return Go(j.Do) }
func Any(v any) int                    { return Go(v.(Job).Do) }
func Starter() func(func() int) int    { return Go }
func Fire() int                        { return Go(Hook) }
func Parse(s string, n ...int) *Counter { return &Counter{len(s)} }
func One() int                         { return 1 }
`
	const start = `
func start() int { c := make(chan int); go func() { c <- two() }(); return <-c }
type starter interface{ begin() int }
type real struct{}
func (real) begin() int { return start() }
`
	const job = `
type job struct{ n int }
func (j job) Do() int { return base + j.n }
`
	tests := []struct {
		name, imports, body string
		starts              bool
	}{
		{"a go statement", "", start + `var X = start()`, true},
		{"an interface method", "", start + `var s starter = real{}
			var X = s.begin()`, true},
		{"an interface method in a function", "", start + `func use(s starter) int { return s.begin() }
			var X = use(&real{})`, true},
		{"an interface method of a type parameter", "", start + `func use[S starter]() int { var s S; return s.begin() }
			var X = use[real]()`, true},
		{"an embedded interface", "", start + `type outer struct{ starter }
			var o = outer{real{}}
			var X = o.begin()`, true},
		{"a func variable", "", start + `var f = start
			var X = f()`, true},
		{"a func in a map", "", start + `var fs = map[string]func() int{"a": start}
			var X = fs["a"]()`, true},
		{"a func in a field", "", start + `type hooks struct{ on func() int }
			func (h hooks) fire() int { return h.on() }
			var h = hooks{start}
			var X = h.fire()`, true},
		{"a literal in a variable", "", start + `var f = func() int { return start() }
			var X = f()`, true},
		{"a literal that a function returns", "", start + `func pick() func() int { return func() int { return start() } }
			var X = pick()()`, true},
		{"a method value", "", start + `var f = real{}.begin
			var X = f()`, true},
		{"a method expression", "", start + `var f = real.begin
			var X = f(real{})`, true},
		{"a method value of an interface", "", start + `var s starter = real{}
			var f = s.begin
			var X = f()`, true},
		{"an instance of a generic function", "", start + `func one[T any]() int { return start() }
			var f = one[int]
			var X = f()`, true},
		{"a func value that calls another", "", start + `var f = start
			var g = func() int { return f() }
			var X = g()`, true},
		{"a method value of the standard library", `"sync"`, `func wait() int { var wg sync.WaitGroup; run := wg.Go; run(func() { two() }); wg.Wait(); return 1 }
			var X = wait()`, true},
		{"a method value of another package", `"example.com/runner"`, `var t = runner.Task{F: two}
			var f = t.Run
			var X = f()`, true},
		{"a range over a func", "", start + `func each(yield func(int) bool) { yield(start()) }
			var seq = each
			func sum() (n int) { for v := range seq { n += v }; return }
			var X = sum()`, true},
		{"a String method that fmt calls", `"fmt"`, start + `func (real) String() string { return fmt.Sprint(start()) }
			var X = fmt.Sprintf("%v", real{})`, true},

		{"a func to another package", `"example.com/runner"`, `var X = runner.Go(two)`, true},
		{"a func in a struct of another package", `"example.com/runner"`, `var X = runner.Task{F: two}.Run()`, true},
		{"a value that holds a func", `"example.com/runner"`, `var t = runner.Task{F: two}
			var X = t.Run()`, true},
		{"funcs in a slice", `"example.com/runner"`, `var X = runner.All([]func() int{two})`, true},
		{"a value with a method", `"example.com/runner"`, job + `var X = runner.RunJob(job{1})`, true},
		{"a value with a method, as any", `"example.com/runner"`, job + `var X = runner.Any(job{1})`, true},
		{"a value with a method, in an interface", `"example.com/runner"`, job + `var j runner.Job = &job{1}
			var X = runner.RunJob(j)`, true},
		{"a type argument with a method", `"example.com/runner"`, job + `var X = runner.Do[job]()`, true},
		{"a func that another package returned", `"example.com/runner"`, `var X = runner.Starter()(two)`, true},
		{"a func in another package's variable", `"example.com/runner"`, `func fire() int { runner.Hook = two; return runner.Fire() }
			var X = fire()`, true},
		{"a func sent to another package", `"example.com/runner"`, `func ask() int { c := make(chan int); runner.Queue <- func() { c <- two() }; return <-c }
			var X = ask()`, true},
		{"a promoted method of another package", `"example.com/runner"`, `type own struct{ runner.Base }
			var o = &own{runner.Base{Hook: two}}
			var X = o.Fire()`, true},
		{"a promoted method behind an interface", `"example.com/runner"`, `type firer interface{ Fire() int }
			type own struct{ *runner.Base }
			var o firer = own{&runner.Base{Hook: two}}
			var X = o.Fire()`, true},
		{"a reader to os/exec", `"os/exec"`, `type src struct{}
			func (src) Read(p []byte) (int, error) { return base, nil }
			func cat() string { cmd := exec.Command("cat"); cmd.Stdin = src{}; out, _ := cmd.Output(); return string(out) }
			var X = cat()`, true},
		{"a func to time.AfterFunc", `"time"`, `func wait() int { c := make(chan int); time.AfterFunc(1, func() { c <- two() }); return <-c }
			var X = wait()`, true},

		{"a call", "", start + `var X = two()`, false},
		{"a func value, where nothing starts a goroutine", "", `var f = two
			var X = f()`, false},
		{"an interface method that starts nothing", "", start + `type other struct{}
			func (other) quiet() int { return base }
			type quieter interface{ quiet() int }
			var q quieter = other{}
			var X = q.quiet()`, false},
		{"plain values to another package", `"example.com/runner"`, `var X = runner.Parse("a", base).N()`, false},
		{"a func of another package", `"example.com/runner"`, `var X = runner.Go(runner.One)`, false},
		{"a number to another package's channel", `"example.com/runner"`, `func send() int { runner.Numbers <- base; return 1 }
			var X = send()`, false},
		{"a func that slices.SortFunc calls", `"slices"`, `func sorted() []int { v := []int{2, base}; slices.SortFunc(v, func(a, b int) int { return a - b }); return v }
			var X = sorted()`, false},
		{"a value that fmt prints", `"fmt"`, start + `var X = fmt.Sprint(struct{ n int }{base}, "a")`, false},
		{"a func value beside a function that starts one", "", start + `func use() int { return func() int { return start() }() }
			var f = two
			var X = f()`, false},
		{"a func value, where only what runs later makes one that starts", "", start + `func init() { g := start; g() }
			func later() { func(f func() int) { f() }(func() int { return start() }) }
			var f = two
			var X = f()`, false},
	}

	fset := token.NewFileSet()
	std := importer.ForCompiler(fset, "source", nil)

	check := func(path, src string, imp types.Importer) (*types.Package, *types.Info, *ast.File) {
		file, err := parser.ParseFile(fset, "/module/"+path+".go", src, 0)

		if err != nil {
			t.Fatalf("%s: %v\n%s", path, err, src)
		}

		info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
			Selections: map[*ast.SelectorExpr]*types.Selection{}, Instances: map[*ast.Ident]types.Instance{}}

		pkg, err := (&types.Config{Importer: imp}).Check(path, fset, []*ast.File{file}, info)

		if err != nil {
			t.Fatalf("%s: %v\n%s", path, err, src)
		}

		return pkg, info, file
	}

	runnerPkg, _, _ := check("example.com/runner", runner, std)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			src := "package lib\n"

			if test.imports != "" {
				src += "import " + test.imports + "\n"
			}

			src += "var base = 3\nfunc two() int { return base - 1 }\n" + test.body + "\n"

			pkg, info, file := check("example.com/lib", src, importerFunc(func(path string) (*types.Package, error) {
				if path == "example.com/runner" {
					return runnerPkg, nil
				}

				return std.Import(path)
			}))

			starts := newGoroutineStarts(fset, pkg, info, []*ast.File{file})

			for _, initializer := range info.InitOrder {
				if initializer.Lhs[0].Name() == "X" {
					if got := starts.mayStart(initializer.Rhs); got != test.starts {
						t.Errorf("may start a goroutine: %v, want %v\n%s", got, test.starts, src)
					}

					return
				}
			}

			t.Fatal("X has no initializer")
		})
	}
}

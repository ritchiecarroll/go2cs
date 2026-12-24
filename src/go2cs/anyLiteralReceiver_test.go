// anyLiteralReceiver_test.go - Gbtc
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
	"strings"
	"testing"
)

// A string literal passed to a method's `...any` stays bare only where go2cs-gen's interceptor generator can resolve
// the call. A variable declared from a generated member (`logger := a.Log`, a a pointer; a promoted field) hides its
// type from that generator, so the bare literal was left as it is: GO2CS0004, eleven times in hugo. Each literal below
// says which form it must take.
func TestABareAnyLiteralNeedsAResolvableReceiver(t *testing.T) {
	const source = `package p

import "example.com/loggers"

type app struct {
	Log  loggers.Logger
	logs []loggers.Logger
	byID map[string]loggers.Logger
	sub  *app
	ch   chan loggers.Logger
}

type embeds struct{ app }

func (a *app) logger() loggers.Logger { return a.Log }

func (a *app) open() (loggers.Logger, error) { return a.Log, nil }

func same[T any](v T) T { return v }

func (a *app) use(param *app, given loggers.Logger) (result *app) {
	given.Println("bare")
	ofReceiver := a.Log
	ofReceiver.Println("bare")
	ofElement := a.logs[0]
	ofElement.Println("bare")
	ofParam := param.Log
	func() { ofParam.Println("bare") }()
	anonymous := &struct{ Log loggers.Logger }{}
	ofAnonymous := anonymous.Log
	ofAnonymous.Println("bare")
	ofFunc := func(inner *app) {
		ofInner := inner.Log
		ofInner.Println("boxed")
	}
	ofFunc(a)
	ofResult := result.Log
	ofResult.Println("boxed")
	fromFunc := loggers.New()
	fromFunc.Println("bare")
	var typed loggers.Logger = a.Log
	typed.Println("bare")
	var untyped = a.Log
	untyped.Println("bare")
	method := a.logger()
	method.Println("bare")
	tuple, _ := a.open()
	tuple.Println("bare")
	value := app{}
	direct := value.Log
	direct.Println("bare")
	asserted := any(a.Log).(loggers.Logger)
	asserted.Println("bare")
	converted := loggers.Logger(a.Log)
	converted.Println("bare")
	switch s := any(a.Log).(type) {
	case loggers.Logger:
		s.Println("bare")
	}
	plainCopy := fromFunc
	plainCopy.Println("bare")
	theirs := loggers.Wrapped{}
	theirPromoted := theirs.Log
	theirPromoted.Println("bare")
	explicit := same[loggers.Logger](a.Log)
	explicit.Println("bare")
	ofResolved := same(fromFunc)
	ofResolved.Println("bare")

	local := a.sub
	local.Log.Println("boxed")
	field := local.Log
	field.Println("boxed")
	func() { field.Println("boxed") }()
	again := field
	again.Println("boxed")
	element := local.logs[0]
	element.Println("boxed")
	mapped, ok := local.byID["x"]
	_ = ok
	mapped.Println("boxed")
	for _, ranged := range local.logs {
		ranged.Println("boxed")
	}
	theirPointer := &theirs
	theirField := theirPointer.Log
	theirField.Println("boxed")
	deep := local.sub.Log
	deep.Println("boxed")
	received := <-local.ch
	received.Println("boxed")
	e := embeds{}
	promoted := e.Log
	promoted.Println("boxed")
	promotedMethod := e.logger()
	promotedMethod.Println("boxed")
	child := local.Log.Child()
	child.Println("boxed")
	generic := same(local.Log)
	generic.Println("boxed")
	if inner := local.Log; inner != nil {
		inner.Println("boxed")
	}

	return
}
`
	const loggers = `package loggers

type Logger interface {
	Println(v ...any)
	Child() Logger
}

type App struct{ Log Logger }

type Wrapped struct{ App }

func New() Logger { return nil }
`

	fset := token.NewFileSet()

	parse := func(name, text string) *ast.File {
		file, err := parser.ParseFile(fset, name, text, 0)

		if err != nil {
			t.Fatal(err)
		}

		return file
	}

	library, err := (&types.Config{}).Check("example.com/loggers", fset, []*ast.File{parse("l.go", loggers)}, nil)

	if err != nil {
		t.Fatal(err)
	}

	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{}, Instances: map[*ast.Ident]types.Instance{},
	}

	file := parse("p.go", source)
	config := types.Config{Importer: onePackageImporter{library, importer.Default()}}

	if _, err = config.Check("example.com/p", fset, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}

	collector := &hoistCollector{info: info, pkgPath: "example.com/p"}
	seen := map[string]int{}

	for _, decl := range file.Decls {
		funcDecl, ok := decl.(*ast.FuncDecl)

		if !ok || funcDecl.Name.Name != "use" {
			continue
		}

		collector.funcDecl = funcDecl

		var stack []ast.Node

		ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}

			if lit, isLit := n.(*ast.BasicLit); isLit && (lit.Value == `"bare"` || lit.Value == `"boxed"`) {
				want := strings.Trim(lit.Value, `"`)
				seen[want]++

				if got := collector.interceptableAnyArg(lit, stack); got != (want == "bare") {
					t.Errorf("%s: the literal must be %s", fset.Position(lit.Pos()), want)
				}
			}

			stack = append(stack, n)
			return true
		})
	}

	if seen["bare"] != 18 || seen["boxed"] != 17 {
		t.Errorf("read %d bare and %d boxed literals, want 18 and 17", seen["bare"], seen["boxed"])
	}
}

// onePackageImporter answers for one checked package and leaves the rest to next.
type onePackageImporter struct {
	pkg  *types.Package
	next types.Importer
}

func (i onePackageImporter) Import(path string) (*types.Package, error) {
	if path == i.pkg.Path() {
		return i.pkg, nil
	}

	return i.next.Import(path)
}

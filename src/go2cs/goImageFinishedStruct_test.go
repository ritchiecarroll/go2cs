// goImageFinishedStruct_test.go - Gbtc
// Copyright © 2027 The go2cs Authors. All rights reserved.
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

// A byte view of a struct becomes a copy only where nothing can tell the two apart. Each function of the fixture takes one view
// of a variable `s`; the names that begin with `finished` are those where nothing looks at s, or at a part of it, afterwards.
const finishedStructFixture = `package p

import "unsafe"

type S struct {
	N uint64
	P *uint64
	A [4]byte
	In struct{ M uint64 }
}

func (s *S) set()    {}
func (s S) get() int { return 0 }

const size = unsafe.Sizeof(S{})

func use(...any) {}

func finished() []byte        { s := S{N: 1}; s.A[1] = 2; s.In.M = 3; use(s.N, s.get(), s); return (*[size]byte)(unsafe.Pointer(&s))[:] }
func finishedSizeof() []byte  { var s S; return (*[size]byte)(unsafe.Pointer(&s))[:unsafe.Sizeof(s)] }
func finishedParam(s S) []byte { return (*[size]byte)(unsafe.Pointer(&s))[:] }
func finishedLoop() { for i := 0; i < 2; i++ { s := S{}; use((*[size]byte)(unsafe.Pointer(&s))[:]) } }
func finishedLiteral() { use(func() []byte { s := S{}; return (*[size]byte)(unsafe.Pointer(&s))[:] }) }
func finishedPointee(s S) []byte { use(&*s.P); s.P = nil; return (*[size]byte)(unsafe.Pointer(&s))[:] }

func usedAfter() { s := S{}; b := (*[size]byte)(unsafe.Pointer(&s))[:]; use(b, s.N) }
func writtenAfter() []byte { s := S{}; b := (*[size]byte)(unsafe.Pointer(&s))[:]; s.N = 1; return b }
func writtenBeside() (b []byte) { s := S{}; s.N, b = 1, (*[size]byte)(unsafe.Pointer(&s))[:]; return }
func loop() { s := S{}; for i := 0; i < 2; i++ { s.N++; use((*[size]byte)(unsafe.Pointer(&s))[:]) } }
func loopHeader() { for s := (S{}); s.N < 2; s.N++ { use((*[size]byte)(unsafe.Pointer(&s))[:]) } }
func rangeValue(l []S) { for _, s := range l { use((*[size]byte)(unsafe.Pointer(&s))[:]) } }
func jump() { s := S{}; again: use((*[size]byte)(unsafe.Pointer(&s))[:]); if size > 1 { goto again } }
func pointed() []byte { s := S{}; use(&s); return (*[size]byte)(unsafe.Pointer(&s))[:] }
func pointedField() []byte { s := S{}; use(&s.In.M); return (*[size]byte)(unsafe.Pointer(&s))[:] }
func pointedElement() []byte { s := S{}; use(&s.A[1]); return (*[size]byte)(unsafe.Pointer(&s))[:] }
func sliced() []byte { s := S{}; use(s.A[:]); return (*[size]byte)(unsafe.Pointer(&s))[:] }
func method() []byte { s := S{}; s.set(); return (*[size]byte)(unsafe.Pointer(&s))[:] }
func methodValue() []byte { s := S{}; f := s.set; f(); return (*[size]byte)(unsafe.Pointer(&s))[:] }
func captured() []byte { s := S{}; defer func() { use(s.N) }(); return (*[size]byte)(unsafe.Pointer(&s))[:] }
func viewCaptured() { s := S{}; f := func() []byte { return (*[size]byte)(unsafe.Pointer(&s))[:] }; use(f(), f()) }
func result() (s S) { use((*[size]byte)(unsafe.Pointer(&s))[:]); return }

var global S

func packageVariable() []byte { return (*[size]byte)(unsafe.Pointer(&global))[:] }
`

func TestAByteViewBecomesACopyOnlyOfAFinishedStruct(t *testing.T) {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, "p.go", finishedStructFixture, 0)

	if err != nil {
		t.Fatal(err)
	}

	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Uses:       map[*ast.Ident]types.Object{},
		Defs:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}

	config := types.Config{Importer: importer.Default(), Sizes: types.SizesFor("gc", "amd64")}

	if _, err := config.Check("p", files, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}

	views := 0

	for _, decl := range file.Decls {
		function, ok := decl.(*ast.FuncDecl)

		if !ok {
			continue
		}

		ast.Inspect(function, func(node ast.Node) bool {
			slice, ok := node.(*ast.SliceExpr)

			if !ok {
				return true
			}

			conversion, ok := slice.X.(*ast.CallExpr)

			if !ok {
				return true
			}

			views++
			use := conversion.Args[0].(*ast.CallExpr).Args[0].(*ast.UnaryExpr).X.(*ast.Ident)
			got := structIsFinishedAt(info, function, slice, use, info.Uses[use].(*types.Var))

			if want := strings.HasPrefix(function.Name.Name, "finished"); got != want {
				t.Errorf("%s: finished is %v, want %v", function.Name.Name, got, want)
			}

			return true
		})
	}

	if views != 23 {
		t.Errorf("the fixture has %d views, want 23", views)
	}
}

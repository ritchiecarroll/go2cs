// operandRegister_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards which captured locals gc keeps in registers, and so copies at their place where it needs an address
// (operandIsCopiedLocal): those that only closures it inlines capture. The behavioral row OperandOrderRegisters compares
// the order itself with `go run`.

package main

import (
	"go/ast"
	"go/types"
	"strings"
	"testing"
)

// TestOperandIsCopiedLocal: in the fixture gc copies every variable whose name starts with c, and reads every one that
// starts with r after the calls. A closure writes each of them.
func TestOperandIsCopiedLocal(t *testing.T) {
	const source = `package register

type pair struct{ a, b int }
type five struct{ a, b, c, d, e int }

var kept func()

func call(f func())        { f() }
func (p *pair) set()       { p.a = 9 }

func local() {
	cHeld, cTwice, cInPlace, cNested, cInner, cVar := pair{}, pair{}, pair{}, pair{}, pair{}, pair{}
	held := func() { cHeld.a = 9 }
	held()
	twice := func() { cTwice.a = 9 }
	twice()
	twice()
	func() { cInPlace.a = 9 }()
	first := func() { cNested.a = 9 }
	second := func() { first() }
	second()
	outer := func() { func() { cInner.a = 9 }() }
	outer()
	var declared = func() { cVar.a = 9 }
	declared()

	rStored, rPassed, rDefers, rGo, rLater, rAddress, rMethod := pair{}, pair{}, pair{}, pair{}, pair{}, pair{}, pair{}
	rNested, rDeferred, rNever, rRecovers := pair{}, pair{}, pair{}, pair{}
	stored := func() { rStored.a = 9 }
	kept = stored
	stored()
	call(func() { rPassed.a = 9 })
	defers := func() { defer call(nil); rDefers.a = 9 }
	defers()
	go func() { rGo.a = 9 }()
	defer func() { rDeferred.a = 9 }()
	var later func()
	later = func() { rLater.a = 9 }
	later()
	func() { rAddress.a = 9 }()
	_ = &rAddress
	func() { rMethod.set() }()
	inner := func() { rNested.a = 9 }
	kept = func() { inner() }
	never := func() { rNever.a = 9 }
	_ = never
	func() { recover(); rRecovers.a = 9 }()

	rFive, rArray, cFour, cOne := five{}, [2]bool{}, [4]struct{}{}, [1]pair{}
	func() { rFive.a = 9; rArray[0] = true; cFour = [4]struct{}{}; cOne[0].a = 9; _ = cFour }()
}

func signature(rParam pair) (rResult pair) {
	func() { rParam.a = 9; rResult.a = 9 }()
	return
}

func (rReceiver pair) method() {
	func() { rReceiver.a = 9 }()
}

func generic[T any](rGeneric, zero T) {
	rLocal := zero
	func() { rGeneric = zero; rLocal = zero; _ = rLocal }()
}

func costly() {
	rCostly, cCostly := pair{}, pair{}
	costs := func() { call(nil); call(nil); call(nil); rCostly.a = 9 }
	costs()
	costs()
	once := func() { call(nil); call(nil); call(nil); cCostly.a = 9 }
	once()
}
`

	dir := t.TempDir()
	writeModuleFiles(t, dir, map[string]string{"go.mod": "module example/register\n\ngo 1.26\n", "prod.go": source})
	production := loadProductionForDir(t, dir)

	if len(production.Errors) > 0 {
		t.Fatalf("the fixture does not type-check: %v", production.Errors)
	}

	file := production.Syntax[0]
	visitor := &Visitor{info: production.TypesInfo, fset: production.Fset, astFile: file}
	seen := 0

	ast.Inspect(file, func(node ast.Node) bool {
		ident, isIdent := node.(*ast.Ident)

		if !isIdent {
			return true
		}

		variable, isVariable := visitor.info.Defs[ident].(*types.Var)

		if !isVariable || variable.IsField() || len(ident.Name) < 2 || ident.Name[1] < 'A' || ident.Name[1] > 'Z' {
			return true
		}

		seen++

		if copied, want := visitor.operandIsCopiedLocal(ident), strings.HasPrefix(ident.Name, "c"); copied != want {
			t.Errorf("%s: copied at its place = %v, want %v", ident.Name, copied, want)
		}

		return true
	})

	if seen != 28 {
		t.Errorf("the fixture declares %d variables to check, want 28", seen)
	}
}

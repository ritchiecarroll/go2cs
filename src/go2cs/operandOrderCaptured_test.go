// operandOrderCaptured_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards which captured locals a call of the same statement can write (operandOrderSharedLocals): one that something
// writes after its declaration, by any form Go has, or whose address is taken; never one that is only read.

package main

import (
	"go/types"
	"strings"
	"testing"
)

// TestOperandOrderSharedLocals: in the fixture every variable whose name starts with w is written, or has its address
// taken, and every one that starts with r is not. All of them are captured, except the two whose names end in Alone.
func TestOperandOrderSharedLocals(t *testing.T) {
	const source = `package captured

type S struct {
	F int
	G [2]int
	H struct{ K int }
	P *S
	L []int
}

func (s *S) set(n int)     { s.F = n }
func (s S) get() int       { return s.F }
func use(...any)           {}
func pair() (int, int)     { return 1, 2 }

func written[A [2]int | [3]int](c chan int, wParam int, wGeneric A) (wResult int) {
	wAssign, wOp, wInc, wDec, wReuse, wRangeKey, wRangeValue, wSelect, wSelectOK := 0, 0, 0, 0, 0, 0, 0, 0, false
	var wSetOnce int
	wSetOnce = 1
	wField, wElement, wDeep, wMethod, wMethodValue, wAddress, wFieldAddress := S{}, [2]int{}, S{}, S{}, S{}, 0, S{}
	wSliced, wParen, wTuple, wInLiteral, wFieldRange := [2]int{}, 0, 0, 0, S{}
	wAlone, wAddressAlone := 0, 0

	func() {
		use(wParam, wGeneric, wResult, wAssign, wOp, wInc, wDec, wReuse, wRangeKey, wRangeValue, wSelect, wSelectOK, wSetOnce)
		use(wField, wElement, wDeep, wMethod, wMethodValue, wAddress, wFieldAddress, wSliced, wParen, wTuple, wFieldRange)
		wInLiteral++
	}()

	wAssign, wParam = 1, 1
	wOp += 1
	wInc++
	wDec--
	wReuse, rNew := pair()
	func() { use(rNew) }()

	for wRangeKey, wRangeValue = range []int{1} {
	}

	for wFieldRange.F = range 3 {
	}

	select {
	case wSelect, wSelectOK = <-c:
	}

	wField.F = 1
	wElement[1] = 1
	wDeep.G[1]++
	wDeep.H.K = 1
	wMethod.set(1)
	use(wMethodValue.set, &wAddress, &wFieldAddress.F, wSliced[:], &wAddressAlone)
	(wParen) = 1
	wTuple, _ = pair()
	wGeneric[0] = 1
	wAlone = 1
	use(wAlone)

	for wLoop := 0; wLoop < 2; wLoop++ {
		func() { use(wLoop) }()
	}

	return 1
}

func read(c chan int, rParam *S, rFunc func() int) int {
	rShort, rPointer, rSlice, rMap, rStruct := 0, &S{}, []int{1}, map[string]int{}, S{P: &S{}, L: []int{1}}
	var rVar int
	var rInit = 1

	for rKey, rValue := range []int{1} {
		func() { use(rKey, rValue) }()
	}

	select {
	case rCase, rCaseOK := <-c:
		func() { use(rCase, rCaseOK) }()
	}

	switch rSwitch := any(c).(type) {
	case int:
		func() { use(rSwitch) }()
	}

	func(rInner int) {
		func() { use(rInner) }()
	}(1)

	func() { use(rParam, rFunc(), rShort, rPointer, rSlice, rMap, rStruct, rVar, rInit) }()

	// What a pointer, a slice or a map holds is not the variable.
	rParam.F = 1
	rPointer.G[1]++
	rPointer.set(1)
	rSlice[0] = 1
	rMap["k"] = 1
	rStruct.P.F = 1
	rStruct.L[0] = 1
	use(rStruct.get(), &rSlice[0], rSlice[:], &rPointer.F)
	return rShort
}
`

	shared := func(goLine, source string) map[string]bool {
		dir := t.TempDir()
		writeModuleFiles(t, dir, map[string]string{"go.mod": "module example/captured\n\ngo " + goLine + "\n", "prod.go": source})
		production := loadProductionForDir(t, dir)

		if len(production.Errors) > 0 {
			t.Fatalf("the fixture does not type-check: %v", production.Errors)
		}

		visitor := &Visitor{info: production.TypesInfo, fset: production.Fset, astFile: production.Syntax[0]}
		names := map[string]bool{}

		for _, object := range production.TypesInfo.Defs {
			if variable, ok := object.(*types.Var); ok && !variable.IsField() {
				names[variable.Name()] = visitor.operandOrderSharedLocals()[variable]
			}
		}

		return names
	}

	check := func(names map[string]bool, perLoop bool) {
		for name, got := range names {
			var want bool

			switch {
			case name == "wAlone":
				want = false // written, but no other function can reach it
			case name == "rKey" || name == "rValue":
				want = perLoop // before Go 1.22 each pass writes the loop's one variable
			case len(name) > 1 && name[1] >= 'A' && name[1] <= 'Z':
				want = strings.HasPrefix(name, "w")
			default:
				continue
			}

			if got != want {
				t.Errorf("%s: shared %v, want %v", name, got, want)
			}
		}
	}

	names := shared("1.23", source)

	if len(names) < 45 {
		t.Fatalf("the fixture's variables were not found: %d", len(names))
	}

	check(names, false)

	// Ranging over an integer needs Go 1.22, so the older file ranges over a slice.
	check(shared("1.21", strings.ReplaceAll(source, "range 3 {", "range []int{1, 2, 3} {")), true)
}

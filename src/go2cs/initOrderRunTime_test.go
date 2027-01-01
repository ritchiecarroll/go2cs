// initOrderRunTime_test.go - Gbtc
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

// The value of each variable below is what a program built with go1.26.12 showed: an initializer before all of them, which
// reads them through an interface method, found the "linked" ones set, the "run time" ones zero and the "both" ones set
// with their computed parts zero. The behavioral row PackageVarBuiltLater holds the first two kinds beside go run.
func TestInitializersThatTheLinkerLaysOut(t *testing.T) {
	const source = `package p

import (
	"errors"
	"fmt"
	"regexp"
)

type cfg struct {
	n int
	m map[string]int
	e error
}
type num int
type table map[string]int

func (c cfg) get() int     { return c.n }
func (n num) String() string { return "" }
func same() int            { return 1 }
func generic[T any]() int  { return 1 }

var base = 7

var (
	linkedNumber = 5
	linkedText = "s"
	linkedBytes = []byte("abc")
	linkedRunes = []rune("abc")
	linkedConversion = num(3)
	linkedLength = len([2]int{})
	linkedError = errors.New("e")
	linkedLiteral = func() int { return base }
	linkedFunc = same
	linkedInstance = generic[int]
	linkedMethodExpr = cfg.get
	linkedAddress = &base
	linkedFieldAddress = &bothStruct.n
	linkedPointer = &cfg{n: 1, e: errors.New("x")}
	linkedEmptyPointer = &cfg{}
	linkedSlice = []int{1, 2}
	linkedEmptySlice = []string{}
	linkedPointers = []*cfg{{n: 1}, nil}
	linkedInterface any = 5
	linkedNamed fmt.Stringer = num(1)

	zeroNumber = 0
	zeroPointer = (*cfg)(nil)
	zeroStruct = cfg{}
	zeroArray = [2]int{}

	runTimeMap = make(map[string]int)
	runTimeMapLiteral = map[string]int{"a": 1}
	runTimeEmptyMap = map[string]int{}
	runTimeNamedMap = table(map[string]int{})
	runTimeChan = make(chan int)
	runTimeSlice = make([]int, 3)
	runTimeNew = new(cfg)
	runTimeRegexp = regexp.MustCompile("x+")
	runTimeErrorf = fmt.Errorf("e %d", 1)
	runTimeStruct = cfg{m: make(map[string]int)}
	runTimeCopy = base
	runTimeSum = base + 1
	runTimeConversion = num(base)
	runTimeSliced = bothArray[:]
	runTimeMethodValue = bothStruct.get
	runTimeIndex = linkedText[0]
	runTimeString = string(linkedBytes)
	runTimeCall = fmt.Sprint("x")

	bothStruct = cfg{n: 1, m: make(map[string]int)}
	bothArray = [2]int{1, base}
	bothPointer = &cfg{m: make(map[string]int)}
	bothMapPointer = &map[string]int{"a": 1}
	bothSlice = []map[string]int{{"a": 1}}
	bothInterface any = make(map[string]int)
)
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", source, 0)

	if err != nil {
		t.Fatal(err)
	}

	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{}}

	if _, err := (&types.Config{Importer: importer.ForCompiler(fset, "source", nil)}).Check("p", fset, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}

	kinds := []struct {
		prefix string
		parts  initParts
		seen   int
	}{
		{"linked", initParts{linked: true}, 20},
		{"zero", initParts{}, 4},
		{"runTime", initParts{runTime: true}, 18},
		{"both", initParts{linked: true, runTime: true}, 6},
	}

	for _, kind := range kinds {
		seen := 0

		for _, initializer := range info.InitOrder {
			variable := initializer.Lhs[0]

			if len(variable.Name()) < len(kind.prefix) || variable.Name()[:len(kind.prefix)] != kind.prefix {
				continue
			}

			seen++

			if got := initPartsOf(info, initializer.Rhs, variable.Type()); got != kind.parts {
				t.Errorf("%s: %+v, want %+v", variable.Name(), got, kind.parts)
			}
		}

		if seen != kind.seen {
			t.Errorf("%s: %d initializers, want %d", kind.prefix, seen, kind.seen)
		}
	}
}

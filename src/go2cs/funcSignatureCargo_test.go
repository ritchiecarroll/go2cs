// funcSignatureCargo_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/types"
	"testing"
)

// TestChainSigDims reads the signature text of each type a value of which can reach reflect: the func type itself and the
// chains whose elements reach one. A type that states nothing, a defined func type and a chain that states something else
// on the way have none.
func TestChainSigDims(t *testing.T) {
	const source = `package p

type Named func([2]int)
type Alias = func([2]int) <-chan int

var (
	f  func([2]int, <-chan int) (chan<- int, error)
	a  Alias
	n  func(f func(chan<- int) [2]int, s []func([3]int))
	s  []Alias
	m  map[string]*Alias
	p  **Alias
	c  chan Alias
	v  func(...Alias)
	none  func(chan int, []int) error
	named Named
	arr   [3]Alias
	key   map[[2]int]Alias
	dir   <-chan Alias
	elem  []<-chan int
)`

	expected := map[string]string{
		"f": "func([2],<-)(->,)",
		"a": "func([2])(<-)",
		"n": "func(func(->)([2]),func([3]))",
		"s": "func([2])(<-)",
		"m": "func([2])(<-)",
		"p": "func([2])(<-)",
		"c": "func([2])(<-)",
		"v": "func(func([2])(<-))",
	}

	scope := loadTypesFixture(t, source).Scope()

	for _, name := range scope.Names() {
		variable, ok := scope.Lookup(name).(*types.Var)

		if !ok {
			continue
		}

		if text := chainSigDims(variable.Type()); text != expected[name] {
			t.Errorf("chainSigDims(%s %s) = %q, want %q", name, variable.Type(), text, expected[name])
		}
	}
}

// TestResultSigDimsDirections reads the text a member states on its return value: a literal states its channels'
// directions there, and a member with a [GoSigChanDir] record leaves them to it.
func TestResultSigDimsDirections(t *testing.T) {
	const source = `package p

var (
	both    func(<-chan int, string) (chan<- int, [2]int)
	in      func(string, chan<- int)
	results func() [2]int
	none    func(chan int) error
)`

	scope := loadTypesFixture(t, source).Scope()

	for _, test := range []struct{ name, stated, recorded string }{
		{"both", "func(<-,)(->,[2])", "func()(,[2])"},
		{"in", "func(,->)", ""},
		{"results", "func()([2])", "func()([2])"},
		{"none", "", ""},
	} {
		signature := scope.Lookup(test.name).Type().(*types.Signature)

		if text := resultSigDims(signature, false); text != test.stated {
			t.Errorf("resultSigDims(%s, false) = %q, want %q", test.name, text, test.stated)
		}

		if text := resultSigDims(signature, true); text != test.recorded {
			t.Errorf("resultSigDims(%s, true) = %q, want %q", test.name, text, test.recorded)
		}
	}
}

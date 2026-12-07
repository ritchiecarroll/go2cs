// perLoopAnonRangeLift_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards a range loop in a file before go1.22 whose loop variable outlives an iteration and whose range
// operand is an anonymous-struct composite literal written inline. visitSharedVarRangeStmt declares the loop's
// one variable before the loop, and that declaration was written before the operand was converted, which is
// what lifts the anonymous struct; so it named no lifted type, deferred to the package registry (which never
// holds a function-local lift), and emitted the raw Go type. testify's assert tests (go 1.17) stopped there:
// "1 unresolved dynamic type(s) … assertion_order_test.cs(42): struct{collection interface{}; msg string}".
//
// The file's `//go:build go1.21` line is what selects one variable per loop (the module says go 1.23). The named
// element type is the control: it was lifted before the loop and reads the same before and after the fix.

package main

import (
	"regexp"
	"strings"
	"testing"
)

const perLoopAnonRangeFixture = `//go:build go1.21

package main

type named struct {
	n int
	s string
}

func Captured() []func() any {
	var fs []func() any
	for _, c := range []struct {
		collection interface{}
		msg        string
	}{{collection: 1, msg: "a"}} {
		fs = append(fs, func() any { return c.collection })
	}
	return fs
}

func Addressed() []*int {
	var ps []*int
	for _, c := range []struct {
		a int
		m string
	}{{1, "x"}} {
		ps = append(ps, &c.a)
	}
	return ps
}

func KeyEscapes() []*int {
	var ks []*int
	for i, c := range [2]struct{ v float64 }{{1.5}, {2.5}} {
		ks = append(ks, &i)
		_ = c
	}
	return ks
}

func Named() []*named {
	var ns []*named
	for _, c := range []named{{3, "z"}} {
		ns = append(ns, &c)
	}
	return ns
}

func main() {}
`

// perLoopHeapDecl captures the type a shared loop variable's box is declared with.
var perLoopHeapDecl = regexp.MustCompile(`ref var c = ref heap\(new ([^(]+)\(\), out var Ꮡc\);`)

func TestPerLoopInlineAnonStructRangeOperandIsLiftedBeforeItsDeclaration(t *testing.T) {
	isolateConverterPathGlobals(t)
	withDynamicTypeRegistry(t, func() {
		mainCs := convertFunnelFixture(t, "example.com/perloopanon", "perloopanon", perLoopAnonRangeFixture)

		if leftovers := rawGoStructText.FindAllString(mainCs, -1); len(leftovers) > 0 {
			t.Errorf("emission still carries raw Go struct text %q:\n%s", leftovers, mainCs)
		}

		decls := perLoopHeapDecl.FindAllStringSubmatch(mainCs, -1)

		// Captured, Addressed and Named box `c`; KeyEscapes boxes only its key.
		if len(decls) != 3 {
			t.Fatalf("expected 3 boxed `c` declarations, found %d:\n%s", len(decls), mainCs)
		}

		// Each anonymous box names the type its own range operand iterates, so the box and the operand are ONE C# type.
		for i, function := range []string{"Captured", "Addressed"} {
			lifted := decls[i][1]

			if !strings.Contains(mainCs, "struct "+lifted+" ") {
				t.Errorf("%s: the box names %q, which the emission never declares", function, lifted)
			}

			if !strings.Contains(mainCs, "range(slice<"+lifted+">(") {
				t.Errorf("%s: the box names %q but the range operand iterates another type:\n%s", function, lifted, mainCs)
			}
		}

		// The key-escaping loop declares its value by the array element's lifted type.
		if !regexp.MustCompile(`(?m)^\s+(\w+) c = default;\s*$`).MatchString(mainCs) {
			t.Errorf("KeyEscapes: the shared value is not declared by a C# type name:\n%s", mainCs)
		}

		// Control: a named element type, lifted before the loop on either converter.
		if decls[2][1] != "named" {
			t.Errorf("control: the named element's box is declared %q, want named", decls[2][1])
		}
	})
}

// TestPerLoopInlineAnonStructRangeOperandRecordsNoUnresolvedType is the half `-tests` gates on: a recorded
// unresolved type is what refuses the whole package.
func TestPerLoopInlineAnonStructRangeOperandRecordsNoUnresolvedType(t *testing.T) {
	isolateConverterPathGlobals(t)
	withDynamicTypeRegistry(t, func() {
		convertFunnelFixture(t, "example.com/perloopanonrec", "perloopanonrec", perLoopAnonRangeFixture)

		if unresolved := takeUnresolvedDynamicTypes(); len(unresolved) > 0 {
			t.Fatalf("conversion recorded %d unresolved dynamic type(s): %v", len(unresolved), unresolved)
		}
	})
}

// typeParamInterfaceConversion_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the edges of the type-parameter-to-interface route (interfaceConversion.go, typeParamReachesInterface;
// the explicit arm in convCallExpr.go) that the TypeParamInterfaceConversion behavioral row cannot hold, and pins
// the two known issues beside it (docs/KnownIssues.md, "A pointer type argument's zero value, or an explicit pointer
// instantiation, through a method constraint").

package main

import (
	"strings"
	"testing"
)

// A conversion whose TARGET is a type parameter (`U(v)`, both constrained by `~int` and a method) is no interface
// conversion: it keeps the numeric route, never the plain C# cast between two type parameters (CS0030). P3's SHOULD-FIX
// of 2026-12-02: the explicit interface arm took it and emitted `return ((U)v);`. The row cannot hold this shape while
// the union-with-method constraint itself does not compile at master.
func TestTypeParamTargetConversionKeepsItsNumericRoute(t *testing.T) {
	source := `package main

type num interface {
	~int
	Show() string
}

func toParam[T, U num](v T) U { return U(v) }

func main() {}
`
	emitted := strings.Join(convertWithoutComments(t, source), "\n")

	if !strings.Contains(emitted, "builtin.ConvertToType<U>(builtin.ConvertToUInt64<T>(v))") {
		t.Errorf("U(v) between two type parameters lost its numeric route:\n%s", emitted)
	}

	if strings.Contains(emitted, "((U)v)") {
		t.Errorf("U(v) between two type parameters emitted the C# cast between type parameters (CS0030):\n%s", emitted)
	}
}

// The pins. Each asserts today's emission for a shape the route does not cure, so a change to it is seen and the
// Known issues entry is revisited in the same change.
//
//  1. The zero value of a pointer type argument projected through the constraint proxy is a NULL proxy
//     (builtin.GoZero<T>() answers default for a proxy class), so converting it to an interface gives Go's nil
//     interface where Go gives a non-nil interface holding (*P)(nil): through the route (`zero` below, a constraint
//     with more methods than namer) and through the plain conversion (`zeroE`, a constraint that embeds namer;
//     master's emission, P3's FOUND 4).
//  2. An explicit pointer instantiation with no value argument (`zero[*P]()`) gets no proxy, since the non-self proxy
//     is taken only where the type parameter is a direct parameter or result (nonSelfConstraintProxy.go, the design's
//     ruling), so the box is the type argument and C# refuses it (CS0311). P3's FOUND 5, loud.
func TestTypeParamProxyZeroValueKnownIssuesArePinned(t *testing.T) {
	source := `package main

type namer interface{ Name() string }

type both interface {
	Name() string
	Extra() int
}

type embeds interface {
	namer
	Extra() int
}

type P struct{ n int }

func (p *P) Name() string { return "p" }
func (p *P) Extra() int   { return 9 }

func zero[T both]() namer       { var z T; return z }
func zeroE[T embeds](_ T) namer { var z T; return z }

func main() {
	println(zero[*P]() == nil, zeroE(&P{1}) == nil)
}
`
	emitted := strings.Join(convertWithoutComments(t, source), "\n")

	pins := []struct{ name, form string }{
		{"pin 1, the route over a null proxy", "T z = builtin.GoZero<T>();\n    return ((any)(z).OrTypedNilOf())?._<namer>();"},
		{"pin 1, the plain conversion of a null proxy (embedding constraint)", "T z = builtin.GoZero<T>();\n    return z;"},
		{"pin 1, the embedding call projects through the proxy", "zeroE<Pжembedsᴾ>("},
		{"pin 2, the explicit pointer instantiation binds the box", "zero<ж<P>>()"},
	}

	for _, pin := range pins {
		if !strings.Contains(emitted, pin.form) {
			t.Errorf("%s: the emission no longer reads %q; if the known issue is cured, update docs/KnownIssues.md and this pin together:\n%s", pin.name, pin.form, emitted)
		}
	}
}

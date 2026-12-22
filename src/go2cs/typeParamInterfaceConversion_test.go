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

// The zero value of a pointer type argument projected through a constraint proxy is a NULL proxy
// (builtin.GoZero<T>() answers default for a proxy class), where Go's is a typed nil pointer, so converting it to an
// interface gave Go's nil interface where Go gives a non-nil interface holding (*P)(nil): through the type-parameter
// route (`zero`, a constraint with more methods than namer) and through the plain conversion (`zeroE`, a constraint
// that embeds namer; P3's FOUND 4). The explicit pointer instantiation `zero[*P]()` did not build (CS0311, P3's
// FOUND 5) until the written instantiation took the proxy route too, which made the first shape reachable from it.
// Both are now refused by name at the instantiation (GO2CS2005, ruling 2), the return into an interface result
// being one of the conversions the refusal reads (docs/KnownIssues.md).
func TestTypeParamProxyZeroValueIsRefusedByName(t *testing.T) {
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
	println(zero[*P]() == nil) // REFUSED explicit
	println(zeroE(&P{1}) == nil) // REFUSED inferred
}
`
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":  "module example/zero\n\ngo 1.23\n",
		"main.go": source,
	})

	refusal := refuseNonSelfConstraintProxies(loadProductionForDir(t, dir))

	if refusal == nil {
		t.Fatal("neither instantiation was refused")
	}

	byLine := map[int]string{}

	for _, site := range refusal.sites {
		byLine[site.position.Line] += site.text + "\n"
	}

	for i, line := range strings.Split(source, "\n") {
		for _, marker := range []string{"REFUSED explicit", "REFUSED inferred"} {
			if strings.Contains(line, marker) && !strings.Contains(byLine[i+1], "is returned as the interface") {
				t.Errorf("%s (line %d): the zero value returned into namer is not refused by name:\n%s", marker, i+1, byLine[i+1])
			}
		}
	}

	if len(byLine) != 2 {
		t.Errorf("refused lines %d, want the two instantiations:\n%v", len(byLine), byLine)
	}
}

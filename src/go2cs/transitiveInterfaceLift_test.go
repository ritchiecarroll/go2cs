// transitiveInterfaceLift_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// An anonymous interface spelled by a package that took its enclosing struct from an import, and so published no lift
// of its own: google.golang.org/protobuf's protoiface.UnmarshalInput, whose Resolver field is protoreflect's
// unmarshalInputᴛ1_Resolver. A consumer that imports the spelling package alone must find the lift in that package's
// closure (transitiveInterfaceLift), and must refuse by name when the closure holds two (GO2CS2020).

// base holds the named type both interface spellings use, so the signatures are identical across packages.
const anonIfaceLiftBase = `package base

type FullName string
`

// anonIfaceLiftDeclarer is a package that declares and publishes the struct's lift, the role protoreflect plays.
func anonIfaceLiftDeclarer(name string) string {
	return `package ` + name + `

import "example.com/app/base"

type In = struct {
	Resolver interface {
		FindByName(name base.FullName) (int, error)
	}
	Depth int
}

func Depth(in In) int { return in.Depth }
`
}

// anonIfaceLiftMid spells the identical struct and reuses an import's lift of it, the role protoiface plays. It
// imports every package named in imports.
func anonIfaceLiftMid(imports ...string) string {
	var source strings.Builder

	source.WriteString("package mid\n\nimport (\n\t\"example.com/app/base\"\n")

	for _, name := range imports {
		source.WriteString("\t\"example.com/app/" + name + "\"\n")
	}

	source.WriteString(")\n\ntype Input = struct {\n\tResolver interface {\n\t\tFindByName(name base.FullName) (int, error)\n\t}\n\tDepth int\n}\n\n")

	for _, name := range imports {
		source.WriteString("var _ = " + name + ".Depth\n")
	}

	return source.String()
}

// The consumer imports mid alone and fills the field with a value of its own type, which takes an adapter named for
// the interface's lift.
const anonIfaceLiftMain = `package main

import (
	"fmt"

	"example.com/app/base"
	"example.com/app/mid"
)

type finder struct{ n int }

func (f *finder) FindByName(name base.FullName) (int, error) { return f.n + len(name), nil }

func main() {
	in := mid.Input{Resolver: &finder{40}, Depth: 1}
	v, _ := in.Resolver.FindByName("ab")
	fmt.Println(v + in.Depth)
}
`

func anonIfaceLiftFiles(declarers ...string) map[string]string {
	files := map[string]string{"base/base.go": anonIfaceLiftBase, "mid/mid.go": anonIfaceLiftMid(declarers...), "main.go": anonIfaceLiftMain}

	for _, name := range declarers {
		files[name+"/"+name+".go"] = anonIfaceLiftDeclarer(name)
	}

	return files
}

// drainLiftGates empties the process-global records both gates read, so one test's sites cannot fail another.
func drainLiftGates(t *testing.T) {
	t.Helper()
	_ = ambiguousImportedLiftError()
	_ = unresolvedDynamicTypeError()
	t.Cleanup(func() {
		_ = ambiguousImportedLiftError()
		_ = unresolvedDynamicTypeError()
	})
}

// One package in mid's closure publishes the lift: main names it, and no site is left as raw Go text.
func TestTransitiveInterfaceLiftIsAdapted(t *testing.T) {
	drainLiftGates(t)
	out := convertInlineModuleWith(t, "app", anonIfaceLiftFiles("a"), "")

	if mid := readGeneratedPackage(t, filepath.Join(out, "mid")); !strings.Contains(mid, "go.example.com.app.a_package.Inᴛ1") {
		t.Fatalf("PRECONDITION: mid does not reuse a's lift, so it publishes its own and there is nothing to search for:\n%s", mid)
	}

	main := readGeneratedPackage(t, out)

	if want := "go.example.com.app.a_package.Inᴛ1_Resolver"; !strings.Contains(main, want) {
		t.Errorf("main does not name a's lift of the Resolver interface; want %q:\n%s", want, main)
	}

	if err := ambiguousImportedLiftError(); err != nil {
		t.Errorf("one lift in the closure was reported ambiguous: %v", err)
	}

	if err := unresolvedDynamicTypeError(); err != nil {
		t.Errorf("a site was left as raw Go text: %v", err)
	}
}

// Two packages in mid's closure, neither importing the other, each publish the lift: the conversion is refused, naming
// both, rather than typing the value as whichever sorts first.
func TestTransitiveInterfaceLiftRefusesTwoCandidates(t *testing.T) {
	drainLiftGates(t)
	out := convertInlineModuleWith(t, "app", anonIfaceLiftFiles("a", "b"), "")

	if mid := readGeneratedPackage(t, filepath.Join(out, "mid")); strings.Contains(mid, "partial struct Inputᴛ") {
		t.Fatalf("PRECONDITION: mid lifts the struct itself, so main finds mid's own lift and there is no ambiguity:\n%s", mid)
	}

	err := ambiguousImportedLiftError()

	if err == nil {
		t.Fatalf("two lifts in the closure were not refused (want %s)", diagnosticImportedLiftAmbiguous)
	}

	text := err.Error()

	for _, want := range []string{diagnosticImportedLiftAmbiguous, "example.com.app.a_package.Inᴛ1_Resolver", "example.com.app.b_package.Inᴛ1_Resolver", "example.com/app: interface{FindByName"} {
		if !strings.Contains(text, want) {
			t.Errorf("the refusal does not name %q:\n%s", want, text)
		}
	}

	if strings.Count(text, "\n  ") != 1 {
		t.Errorf("want one refused interface, reported once however many sites use it:\n%s", text)
	}
}

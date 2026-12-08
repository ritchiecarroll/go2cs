// foreignUnexportedPtrEmbed_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

// A method promoted through an UNEXPORTED POINTER embed, called from ANOTHER package: lib's `Outer{base; *obj}` with
// `(*obj).IncO`, and main's `o.IncO()`. The cross-package pointer-embed hop spelled it through the field,
// `o.obj.Value.IncO()`, and `obj` is internal to lib's assembly: CS0122 (lane H, 2026-12-05). The hop's premise, "no
// generated forwarder", is a property of the OUTER struct's package: Outer and obj share one, so lib's generator
// emitted Outer's public forwarder, and the call goes to the outer value or box.

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestForeignUnexportedPointerEmbedCallsTheOuterForwarder(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

type obj struct{ o int }

func (p *obj) IncO() { p.o++ }

func (p obj) O() int { return p.o }

type Outer struct{ *obj }

func New() Outer { return Outer{&obj{}} }

func Own(o Outer) { o.IncO() }

type Obj struct{ n int }

func (p *Obj) IncN() { p.n++ }

type Wrap struct{ *Obj }

func NewWrap() Wrap { return Wrap{&Obj{}} }
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"

	"example.com/fieldaccess/lib"
)

func main() {
	o := lib.New()
	o.IncO()
	p := &o
	p.IncO()
	lib.Own(o)
	w := lib.NewWrap()
	w.IncN()
	fmt.Println(o.O())
}
`)

	out := convertFieldAccessModule(t, root)
	cs := readGenerated(t, filepath.Join(out, "main.cs"))
	lib := readGenerated(t, filepath.Join(out, "lib", "lib.cs"))

	// The value and the pointer call the outer type's forwarder; neither names the internal field.
	for _, want := range []string{"    o.IncO();", "    p.IncO();"} {
		if !strings.Contains(cs, want) {
			t.Errorf("want %q (the outer forwarder):\n%s", want, cs)
		}
	}

	if strings.Contains(cs, ".obj.") {
		t.Errorf("a call through the foreign unexported embed must not name its field (CS0122):\n%s", cs)
	}

	// Controls: an EXPORTED foreign pointer embed keeps its hop, and the declaring package's own call is unchanged.
	if !strings.Contains(cs, "w.Obj.Value.IncN();") {
		t.Errorf("control: an exported pointer embed keeps the field hop:\n%s", cs)
	}

	if !strings.Contains(lib, "o.IncO();") {
		t.Errorf("control: the declaring package's own call keeps its spelling:\n%s", lib)
	}
}

// derefInterfaceAssign_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

// A store into an INTERFACE slot through a star-deref whose operand is not a plain identifier (`*((*I)(p)) = v`,
// `*(p) = v`, `*f() = v`) read its interface-ness from getIdentifier, which yields nil for a paren or call operand, so
// the value skipped the interface conversion and its implement record was never minted: json-iterator v1.1.12's
// extension_tests `*((*MyInterface)(ptr)) = MyString(iter.ReadString())`, CS0029 (lane H, 2026-12-05).

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestDerefInterfaceStoreConvertsItsValue(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"
	"unsafe"
)

type Greeter interface{ Hello() string }

type node struct{ n int }

func (p *node) Hello() string { return "node" }

var slot Greeter

func slotPtr() *Greeter { return &slot }

func main() {
	var g Greeter
	ptr := unsafe.Pointer(&g)
	*((*Greeter)(ptr)) = &node{1}
	p := &g
	*(p) = &node{2}
	*slotPtr() = &node{3}
	var other Greeter = g
	*(p) = other
	var a any
	*(*any)(unsafe.Pointer(&a)) = 4
	fmt.Println(g.Hello(), slot.Hello(), a)
}
`)

	out := convertFieldAccessModule(t, root)
	cs := readGenerated(t, filepath.Join(out, "main.cs"))
	info := readGenerated(t, filepath.Join(out, PackageInfoFileName))

	// Each concrete store goes through the pointer adapter, and the conversion mints the record.
	if got := strings.Count(cs, ".ValueSlot = new nodeжGreeter(Ꮡ(new node("); got != 3 {
		t.Errorf("want the unsafe, paren and call-result stores through the adapter (3), got %d:\n%s", got, cs)
	}

	if !strings.Contains(info, "[assembly: GoImplement<node, Greeter>(Pointer = true)]") {
		t.Errorf("the deref store must mint the pointer implement record:\n%s", info)
	}

	// Controls: an interface-typed value is not wrapped again; an empty-interface target is untouched.
	if !strings.Contains(cs, "(p).ValueSlot = other;") {
		t.Errorf("an interface-typed value must not be wrapped:\n%s", cs)
	}

	anyStore := ""

	for _, line := range strings.Split(cs, "\n") {
		if strings.Contains(line, "(Ꮡa).ValueSlot = ") {
			anyStore = line
		}
	}

	if anyStore == "" {
		t.Fatalf("fixture must emit the empty-interface store:\n%s", cs)
	}

	if rhs := anyStore[strings.Index(anyStore, "= ")+2:]; strings.HasPrefix(rhs, "((") || strings.Contains(rhs, "ж") {
		t.Errorf("an empty-interface target takes no interface conversion: %q", anyStore)
	}
}

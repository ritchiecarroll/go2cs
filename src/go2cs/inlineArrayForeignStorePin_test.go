// inlineArrayForeignStorePin_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestInlineArrayForeignNonLiteralStorePinned pins what the converter writes today when a package stores an array
// VALUE that is not a literal (a variable, a call result, another inline field, a swap) into another package's
// inline array field. The declaring package converts the struct whole through unsafe.Pointer, so its [4]byte fields
// are held inline as go.arrays `array4<byte>`, which has no in-place copy: the stores below emit `.Assign` (and the
// swap `.Clone()` beside it), neither of which `array4<T>` declares, so the consumer does not compile. A comparison
// with such a value, `==` or a switch case, reads the field as an array<T> (inlineArrayValueRead.go) and is a control.
// docs/KnownIssues.md discloses it with the workaround. A literal store is the spelled face and is the control here:
// it emits the member's constructor. The pin exists so a change to this emission, the fix included, fails here and
// points at the entry, which must then be updated or retired.
func TestInlineArrayForeignNonLiteralStorePinned(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/inlinestore\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "mreqn", "mreqn.go"), `package mreqn

import "unsafe"

type Mreqn struct {
	Multiaddr [4]byte
	Address   [4]byte
	Ifindex   int32
}

func Bytes(m *Mreqn) []byte {
	return (*[12]byte)(unsafe.Pointer(m))[:]
}
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"

	"example.com/inlinestore/mreqn"
)

func four() [4]byte { return [4]byte{4, 4, 4, 4} }

func main() {
	var m, o mreqn.Mreqn
	arr := [4]byte{1, 2, 3, 4}
	m.Multiaddr = arr
	m.Address = four()
	o.Multiaddr = m.Multiaddr
	m.Multiaddr, m.Address = m.Address, m.Multiaddr
	o.Address = [4]byte{3: 9}
	fmt.Println(m.Multiaddr, m.Address, o.Multiaddr, o.Address, len(mreqn.Bytes(&m)))
	fmt.Println(m.Multiaddr == arr)
	switch m.Address {
	case arr:
		fmt.Println("arr")
	}
}
`)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	dir := filepath.Join(options.go2csPath, "src", "example.com", "inlinestore")
	lib := readGenerated(t, filepath.Join(dir, "mreqn", "mreqn.cs"))
	main := readGenerated(t, filepath.Join(dir, "main.cs"))

	const entry = "docs/KnownIssues.md#a-non-literal-array-stored-into-another-packages-inline-array-does-not-compile"

	if !strings.Contains(lib, "array4<byte> Multiaddr") || !strings.Contains(lib, "array4<byte> Address") {
		t.Fatalf("precondition: mreqn.Mreqn's arrays are no longer held inline, so this pin measures nothing\nmreqn.cs:\n%s", lib)
	}

	for _, arm := range []struct {
		name, want string
	}{
		{"a variable stores through Assign", "m.Multiaddr.Assign(arr);"},
		{"a call result stores through Assign", "m.Address.Assign(four());"},
		{"another inline field stores through Assign", "o.Multiaddr.Assign(m.Multiaddr);"},
		{"the swap clones both sides", "(var mᴛ2, var mᴛ4) = (m.Address.Clone(), m.Multiaddr.Clone());"},
		{"the swap stores through Assign", "mᴛ1.Assign(mᴛ2);"},
		{"the literal store is the member's constructor (control)", "o.Address = new array4<byte>(default, default, default, 9);"},
		{"an inline field compared with a variable is read as array<T> (control)", "fmt.Println(m.Multiaddr.ΔCopy() == arr);"},
		{"an inline field switched on with a variable case is read as array<T> (control)", "switch (m.Address.ΔCopy()) {"},
	} {
		if !strings.Contains(main, arm.want) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}

	if t.Failed() {
		t.Logf("this emission is disclosed at %s; if it changed, update or retire that entry with this test\nmain.cs:\n%s",
			entry, main)
	}
}

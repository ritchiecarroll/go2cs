// inlineArrayForeignStore_test.go - Gbtc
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

// A package stores an array VALUE that is not a literal (a variable, a call result, another inline field, a swap) into
// another package's inline array field. The declaring package converts the struct whole through unsafe.Pointer, so its
// [4]byte fields are held inline as go.arrays `array4<byte>`. The member copies the elements in place (Assign), and a
// swap reads both sides as array<T> copies first; before that, `array4<T>` declared neither and the module did not
// compile (CS1061).
var inlineForeignStoreModule = map[string]string{
	"mreqn/mreqn.go": `package mreqn

import "unsafe"

type Mreqn struct {
	Multiaddr [4]byte
	Address   [4]byte
	Ifindex   int32
}

func Bytes(m *Mreqn) []byte {
	return (*[12]byte)(unsafe.Pointer(m))[:]
}
`,
	"main.go": `package main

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
`,
}

func TestInlineArrayForeignNonLiteralStore(t *testing.T) {
	out := convertInlineModule(t, "inlinestore", inlineForeignStoreModule)
	lib := readGenerated(t, filepath.Join(out, "mreqn", "mreqn.cs"))
	main := readGenerated(t, filepath.Join(out, "main.cs"))

	if !strings.Contains(lib, "array4<byte> Multiaddr") || !strings.Contains(lib, "array4<byte> Address") {
		t.Fatalf("precondition: mreqn.Mreqn's arrays are no longer held inline, so this test measures nothing\nmreqn.cs:\n%s", lib)
	}

	for _, arm := range []struct {
		name, want string
	}{
		{"a variable stores through Assign", "m.Multiaddr.Assign(arr);"},
		{"a call result stores through Assign", "m.Address.Assign(four());"},
		{"another inline field stores through Assign", "o.Multiaddr.Assign(m.Multiaddr);"},
		{"the swap reads both sides first", "(var mᴛ2, var mᴛ4) = (m.Address.ΔCopy(), m.Multiaddr.ΔCopy());"},
		{"the swap stores through Assign", "mᴛ1.Assign(mᴛ2);"},
		{"the literal store is the member's constructor", "o.Address = new array4<byte>(default, default, default, 9);"},
		{"an inline field compared with a variable is read as array<T>", "fmt.Println(m.Multiaddr.ΔCopy() == arr);"},
		{"an inline field switched on with a variable case is read as array<T>", "switch (m.Address.ΔCopy()) {"},
	} {
		if !strings.Contains(main, arm.want) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}

	if t.Failed() {
		t.Logf("main.cs:\n%s", main)
	}
}

// The same module BUILT with the .NET SDK and run beside Go.
func TestInlineArrayForeignNonLiteralStoreRunsAsGo(t *testing.T) {
	dotnet := requireInlineBuild(t)
	want := goRunInlineModule(t, "inlinestore", inlineForeignStoreModule)
	out := convertInlineModule(t, "inlinestore", inlineForeignStoreModule)

	if built, err := buildConvertedInlineModule(t, dotnet, out); err != nil {
		t.Fatalf("the converted module does not build: %v\n%s", err, built)
	}

	if got := runConvertedInlineModule(t, dotnet, out); got != want || want == "" {
		t.Fatalf("go2cs differs from go:\n   go: %s\ngo2cs: %s", want, got)
	}
}

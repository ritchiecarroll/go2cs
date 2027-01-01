// inlineArrayNamed_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAnInlineArrayKeepsItsName: a struct laid over bytes holds `Src addr` as array4<byte>, which knows no name, so each use of the
// field brings addr back. Boxed without it, fmt.Println(h.Src) printed the bytes where Go calls addr's String (J525).
func TestAnInlineArrayKeepsItsName(t *testing.T) {
	module, out := t.TempDir(), t.TempDir()

	writeModuleFiles(t, module, map[string]string{
		"go.mod": "module example.com/app\n\ngo 1.24\n",
		"main.go": `package main

import "unsafe"

type addr [4]byte

func (a addr) String() string { return string(a[:]) }
func (a *addr) Set(v byte)    { a[0] = v }

type header struct {
	Ver uint32
	Src addr
	Raw [4]byte
	Tab [2]addr
	Mat [2][3]int16
}

func show(x any) bool { _, ok := x.(addr); return ok }

func main() {
	b := make([]byte, 32)
	h := (*header)(unsafe.Pointer(&b[0]))
	println(show(h.Src), show(h.Raw), show(h.Tab[1]))
	println(h.Src.String())
	h.Src.Set(5)
	a := h.Src
	h.Src = a
	h.Raw = a
	println(h.Src == a, h.Src == addr{5}, h.Raw == h.Src)
	k := header{Src: a, Tab: [2]addr{1: a}}
	k.Src.Set(1)
	println(k.Src[0], len(k.Tab), k.Mat[1][2])
}
`,
	})

	output, exit := runCLIExit(t, module, "-inline-arrays=+...", "-go2cspath", t.TempDir(), ".", out)

	if exit != 0 || strings.Contains(output, "GO2CS2009:") {
		t.Fatalf("exit %d:\n%s", exit, output)
	}

	text, err := os.ReadFile(filepath.Join(out, "main.cs"))

	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		"[GoInlineArrayNamed<addr>] public array4<byte> Src;",
		"public array4<byte> Raw;",
		"[GoInlineArrayNamed<array<addr>>] public array2<array4<byte>> Tab;",
		"[GoInlineArrayNamed<array<array<int16>>>] public array2<array3<int16>> Mat;", // no name in it: the type is there for a Native AOT program
		"show(new addr(h.Src.ΔCopy())), show(h.Raw.ΔCopy()), show(new addr(h.Tab[1].ΔCopy()))",
		"new addr(h.Src.ΔCopy()).String()",
		"h.ᏑSrc.ΔInlineArray<byte>().Reinterpret<array<byte>, addr>().Set(5);",
		"var a = new addr(h.Src.ΔCopy());",
		"h.Src = (array<byte>)a;",
		"h.Raw = (array<byte>)a;",
		"new addr(h.Src.ΔCopy()) == a, h.Src == new array4<byte>(5)",
		"Src: ((array<byte>)a).Clone(), Tab: new array2<array4<byte>>(default, ((array<byte>)a).Clone())",
		"ref var k = ref heap", // k.Src.Set(1) takes an address of k
	} {
		if !strings.Contains(string(text), want) {
			t.Errorf("main.cs lacks %q", want)
		}
	}

	if t.Failed() {
		t.Logf("%s", text)
	}
}

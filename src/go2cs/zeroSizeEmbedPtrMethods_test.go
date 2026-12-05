// zeroSizeEmbedPtrMethods_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

// The zero-size layout arc declares a zero-size EMBED readonly (laid out at Go's offset, its one C# byte overlays the
// neighbour). A POINTER-receiver method reached through it took its `ref` receiver from that field: CS0192, 40 times
// in json-iterator v1.1.12 (`int32Any struct{ baseAny; val int32 }`, every Any method on *baseAny; lane H,
// 2026-12-05), and the noCopy pattern's shape. The receiver now comes from the embed's generated accessor, the shared
// zero-size slot the arc already routes stores through.

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestZeroSizeEmbedPointerMethodTakesItsReceiverFromTheAccessor(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type baseAny struct{}

func (a *baseAny) Size() int { return 0 }

type int32Any struct {
	baseAny
	val int32
}

type plainAny struct {
	baseAny
}

type held struct{ n int }

func (h *held) Bump() { h.n++ }

type holder struct {
	held
	k int32
}

func main() {
	v := int32Any{val: 1}
	w := plainAny{}
	h := holder{}
	h.Bump()
	fmt.Println(v.Size(), v.baseAny.Size(), w.Size(), h.n)
}
`)

	out := convertFieldAccessModule(t, root)
	cs := readGenerated(t, filepath.Join(out, "main.cs"))

	// Vacuity: the arc made the embed readonly.
	if !strings.Contains(cs, "/*embed*/ internal readonly baseAny baseAny;") {
		t.Fatalf("fixture must carry a readonly zero-size embed:\n%s", cs)
	}

	// Both the promoted call and the explicit one take the accessor's ref.
	if got := strings.Count(cs, "int32Any.ᏑbaseAny(ref v).Size()"); got != 2 {
		t.Errorf("want the promoted and the explicit call through the accessor (2), got %d:\n%s", got, cs)
	}

	if strings.Contains(cs, "v.baseAny.Size()") {
		t.Errorf("a pointer method's ref receiver must not be the readonly field:\n%s", cs)
	}

	// Controls: a struct that is ALL zero-size takes no explicit layout (nothing readonly); a non-zero embed keeps the
	// plain member chain.
	if !strings.Contains(cs, "w.baseAny.Size()") {
		t.Errorf("an all-zero-size struct's embed is not readonly and keeps the member chain:\n%s", cs)
	}

	if !strings.Contains(cs, "h.held.Bump()") {
		t.Errorf("a non-zero embed keeps the member chain:\n%s", cs)
	}
}

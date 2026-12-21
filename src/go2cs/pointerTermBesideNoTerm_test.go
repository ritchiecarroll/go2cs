// pointerTermBesideNoTerm_test.go - Gbtc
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

// TestPointerTermBesideNoTermElementConverts guards a pointer term beside an embedded element that adds no term
// (`any`, `comparable`, a named interface of comparable): such an element leaves the type set as it is, so the
// constraint converts as the pointer term alone would. Both halves are pinned: interfacePointerTerm erases an exact
// term, including the common pair `[T any, P interface{ *T; comparable }]`, as it erases `[T *int]`, and
// interfaceCorePointerTerms constrains an approximate one to ICorePointer. Behavioral TypeParamPointerCoreConv runs
// the shapes against Go.
func TestPointerTermBesideNoTermElementConverts(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/noterm\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type node struct{ v int }

type Cmp interface{ comparable }

func incAny[T interface {
	*int
	any
}](p T) {
	*p += 1
}

func readCmp[T interface {
	~*node
	Cmp
}](p T) int {
	return (*p).v
}

func setPair[T any, P interface {
	*T
	comparable
}](t T) T {
	var a T
	p := P(&a)
	*p = t
	return *p
}

func main() {
	x := 1
	incAny(&x)
	_ = readCmp(&node{v: x}) + setPair[int](x)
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

	mainCs := strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "noterm", "main.cs")), "\r\n", "\n")

	for _, want := range []string{
		"internal static void incAny(ж<nint> Ꮡp)\n    /* where T : *int (erased: T renders as ж<nint>) */",
		"internal static nint readCmp<T>(T p)\n    where T : /* interface{~*example.com/noterm.node; example.com/noterm.Cmp} */ ICorePointer<T, node>",
		"internal static T setPair<T>(T t)\n    /* where P : *T (erased: P renders as ж<T>) */",
		"    var p = Ꮡa;\n",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("a pointer term beside a no-term element changed its emission: want %q in main.cs:\n%s", want, mainCs)
		}
	}
}

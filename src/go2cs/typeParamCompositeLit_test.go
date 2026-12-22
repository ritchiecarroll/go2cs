// typeParamCompositeLit_test.go - Gbtc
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

// TestCompositeLiteralOfATypeParameter pins the emission of a composite literal whose type is a type parameter. C# has no
// collection initializer for `new S{e}` (CS1929), and `new M{}` of a defined map type is a nil map. The behavioral
// program TypeParamCompositeLit runs each form.
func TestCompositeLiteralOfATypeParameter(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/tplit\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

func one[S ~[]E, E any](e E) S                           { return S{e} }
func none[S ~[]E, E any]() S                             { return S{} }
func rows[S ~[]int]() []S                                { return []S{{1}, {}} }
func ptrs[S ~[]int]() []*S                               { return []*S{{2}} }
func sum[S ~[]byte](a, b byte) S                         { return S{a + b} }
func table[M ~map[string]V, V any](v V) M                { return M{"k": v} }
func noTable[M ~map[K]V, K comparable, V any]() M        { return M{} }
func plain() ([]int, map[string]int)                     { return []int{3}, map[string]int{} }

func main() {
	fmt.Println(one[[]int](1), none[[]int](), rows[[]int](), *ptrs[[]int]()[0], sum[[]byte](200, 100))
	fmt.Println(table[map[string]int](1), noTable[map[string]int]())
	fmt.Println(plain())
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "tplit", "main.cs"))

	for _, want := range []string{
		"return S.Wrap(slice<E>([e.ΔCopy()]));",
		"return S.Wrap(slice<E>([]));",
		"return [S.Wrap(slice<nint>([1])), S.Wrap(slice<nint>([]))];",
		"return [Ꮡ(S.Wrap(slice<nint>([2])))];",
		"return S.Wrap(slice<byte>([(byte)(a + b)]));",
		`return builtin.MapToType<M, @string, V>(new map<@string, V>{["k"u8] = v.ΔCopy()});`,
		"return make<M>();",
		"{ return (slice<nint>([3]), new map<@string, nint>{}); }",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("expected %q in the emission:\n%s", want, mainCs)
		}
	}
}

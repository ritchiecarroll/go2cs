// genericElidedPointerElement_test.go - Gbtc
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

// TestGenericFunctionConvertsElidedPointerElements pins a type parameter's value written into an element literal whose
// type is left out and is a pointer, `[]*Box[T]{{V: x}}`. Such a literal's own type is the pointer, which has no fields,
// so the slot the value fills had no type, and the converter panicked (GO2CS2008) and wrote no file. The value is copied
// into the slot, and an interface slot keeps the copy at the function's entry.
func TestGenericFunctionConvertsElidedPointerElements(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/elidedptr\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type Box[T any] struct{ V T }

type Slot struct{ V any }

func keyed[T any](x T) []*Box[T] { return []*Box[T]{{V: x}} }

func positional[T any](x T) []*Box[T] { return []*Box[T]{{x}} }

func value[K comparable, T any](k K, x T) map[K]*Box[T] { return map[K]*Box[T]{k: {V: x}} }

func boxed[T any](x T) []*Slot { return []*Slot{{V: x}} }

func main() {
	println(len(keyed(1)), len(positional(1)), len(value("k", 1)), len(boxed(1)))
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

	mainCS := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "elidedptr", "main.cs"))

	for _, want := range []string{
		"keyed<T>(T x) { return [Ꮡ(new Box<T>(V: x.ΔCopy()))]; }",
		"positional<T>(T x) { return [Ꮡ(new Box<T>(x.ΔCopy()))]; }",
		"Ꮡ(new Box<T>(V: x.ΔCopy()))};",
		"    x = x.ΔCopy();\n\n    return [Ꮡ(new Slot(V: ",
	} {
		if !strings.Contains(strings.ReplaceAll(mainCS, "\r\n", "\n"), want) {
			t.Errorf("main.cs is missing\n  %s\n%s", want, mainCS)
		}
	}
}

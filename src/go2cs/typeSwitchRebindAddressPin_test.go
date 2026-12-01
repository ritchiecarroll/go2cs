// typeSwitchRebindAddressPin_test.go - Gbtc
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

// TestTypeSwitchRebindAddressEmissionPinned pins what the converter writes today for `&v` of a type switch's variable
// in an arm that re-binds it at the guard's interface type: the default arm, a multi-type arm, and a lone nil arm. The
// re-bind is a plain local (`var v = x;`), so `&v` boxes a copy of it (`Ꮡ(v)`), and a write through the pointer is
// lost: Go prints the written value and the converted program the old one. A single-type arm is right: its binding is
// heap-boxed when its address is taken (`ref var v = ref heap(…)`). docs/KnownIssues.md discloses it. The pin exists
// so a change to this emission, the fix included, fails here and points at the entry, which must then be updated or
// retired.
func TestTypeSwitchRebindAddressEmissionPinned(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/rebindaddr\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

func viaDefault(x any) any {
	switch v := x.(type) {
	case string:
		return v
	default:
		p := &v
		*p = 7
		return v
	}
}

func viaTyped(x any) int {
	switch v := x.(type) {
	case int:
		p := &v
		*p = 8
		return v
	}
	return 0
}

func main() {
	fmt.Println(viaDefault(1.5), viaTyped(1))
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

	dir := filepath.Join(options.go2csPath, "src", "example.com", "rebindaddr")
	main := readGenerated(t, filepath.Join(dir, "main.cs"))

	const entry = "docs/KnownIssues.md#taking-the-address-of-a-type-switch-variable-in-a-default-or-multi-type-case-writes-a-copy"

	for _, arm := range []struct {
		name, want string
	}{
		{"the default arm re-binds a plain local", "var v = x;"},
		{"its address boxes a copy", "var p = Ꮡ(v);"},
		{"the single-type arm heap-boxes its binding", "ref var v = ref heap("},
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

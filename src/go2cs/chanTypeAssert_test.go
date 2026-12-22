// chanTypeAssert_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the emitted forms of a type assertion and a type switch arm to an unnamed channel type, which must test the
// direction the value carries: chan T, <-chan T and chan<- T are one channel<T>. The answers are compared with Go by
// the ChanDirectionAssert behavioral test.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestChanTypeAssertForms(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/cta\n\ngo 1.23\n")

	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type defined chan int

type alias = <-chan int

func assert(v any) {
	a := v.(<-chan int)
	b, ok := v.(chan int)
	c, _ := v.(chan (<-chan int))
	d := v.(alias)
	e := v.(defined)
	f := v.(<-chan [2]int)
	g := v.(chan map[[3]int][4]int)
	_, _, _, _, _, _, _, _ = a, b, ok, c, d, e, f, g
}

func arms(v any) int {
	switch v.(type) {
	case chan<- int:
		return 1
	case chan int, <-chan int:
		return 2
	case defined:
		return 3
	case chan<- [2]int:
		return 4
	}
	return 0
}

func main() {
	assert(make(chan int))
	println(arms(nil))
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "cta", "main.cs"))

	for _, want := range []string{
		`var a = v._ᶜʰ</*<-*/channel<nint>>(GoChanDir.Recv);`,
		`v._ᶜʰ<channel<nint>>(ᐧ, GoChanDir.Both);`,
		`(ᐧ, GoChanDir.Both, GoChanDir.Recv);`,
		`HasDirection(GoChanDir.Send)`,
		`HasDirection(GoChanDir.Both)`,
		`HasDirection(GoChanDir.Recv)`,
		// An array in the element: its lengths are stated with the direction, the map key's by name.
		`._ᶜʰ</*<-*/channel<array<nint>>>([GoChanDir.Recv], dims: [2]);`,
		`([GoChanDir.Both], dims: [4], keyDims: [3]);`,
		`HasDirections([GoChanDir.Send], dims: [2])`,
		// CONTROL: a defined channel type is a C# type of its own.
		`var e = v._<defined>();`,
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("want %q:\n%s", want, mainCs)
		}
	}

	if got := strings.Count(mainCs, "_ᶜʰ<"); got != 6 {
		t.Errorf("%d direction-testing assertions, want 6 (the alias included, the defined type not):\n%s", got, mainCs)
	}
}

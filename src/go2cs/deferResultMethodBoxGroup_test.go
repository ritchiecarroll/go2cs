// deferResultMethodBoxGroup_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards a deferred call of a POINTER-receiver method WITH RESULTS, called with its arguments (klog
// k8s_references.go:197, `defer out.Write([]byte{']'})` with `out *bytes.Buffer`; atlas red, COORD
// 2026-12-10). The arity-N method-group path took the receiver's box group only for a method without
// results, so a result-returning one kept the deref-alias group `Ꮡout.Value.Write`, a `this ref`
// extension that makes no delegate (CS1503/CS1620/CS1615). golib's arity-N defer has Func overloads,
// so the box group binds. Controls: a NULLARY result-returning method keeps the lambda (golib's
// arity-0 defer takes an Action only), and so does a go statement (goǃ takes Actions only).
// Behavioral row: DeferPointerMethodResults.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestADeferredPointerMethodWithResultsBindsTheBoxGroup(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/drm\n\ngo 1.23\n")

	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"bytes"
	"fmt"
)

type acc struct{ n int }

func (a *acc) Add(x int) (int, error) { a.n += x; return a.n, nil }
func (a *acc) Get() int               { return a.n }

type holder struct{ buf bytes.Buffer }

func std(out *bytes.Buffer)  { defer out.Write([]byte{']'}); out.WriteString("[") }
func local(a *acc)           { defer a.Add(10); a.n++ }
func field(h *holder)        { defer h.buf.Write([]byte{')'}); h.buf.WriteString("(") }
func nullary(a *acc)         { defer a.Get(); a.n++ }
func spawn(a *acc, d chan bool) { go func() { d <- true }(); go a.Add(2) }

func main() {
	var b bytes.Buffer
	std(&b)
	a := &acc{}
	local(a)
	h := &holder{}
	field(h)
	nullary(a)
	d := make(chan bool)
	spawn(a, d)
	<-d
	fmt.Println(b.String(), a.n, h.buf.String())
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "drm", "main.cs"))

	for _, want := range []string{
		"defer(Ꮡout.Write, slice<byte>([(byte)']']), ref ᒐ);",
		"defer(Ꮡa.Add, (nint)10, ref ᒐ);",
		"defer(Ꮡh.Ꮡbuf.Write, slice<byte>([(byte)')']), ref ᒐ);",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("want %q: a deferred result-returning pointer method binds the box group:\n%s", want, mainCs)
		}
	}

	for _, unwanted := range []string{".Value.Write, ", ".Value.Add, ", ".Value.buf.Write, "} {
		if strings.Contains(mainCs, unwanted) {
			t.Errorf("unwanted %q: the deref-alias group of a `this ref` extension makes no delegate:\n%s", unwanted, mainCs)
		}
	}

	// CONTROLS: the nullary defer and the go statement keep their lambdas.
	for _, want := range []string{"defer(() => ", "goǃ(() => "} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("control: want %q unchanged:\n%s", want, mainCs)
		}
	}
}

// deferNilInterface_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the statement-time nil check of a deferred or spawned INTERFACE method call. Go reads the interface's method
// table at the statement, so a nil interface panics there; a lambda that read the receiver when it ran committed
// whatever followed the statement first. The outputs are compared with Go by the DeferNilInterface behavioral test.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestADeferredInterfaceCallChecksItsReceiverAtTheStatement(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/dni\n\ngo 1.23\n")

	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type closer interface {
	Flush()
	Close() error
	Sum(xs ...int) int
}

type file struct{ name string }

func (f file) Flush()            {}
func (f file) Close() error       { println("close", f.name); return nil }
func (f file) Sum(xs ...int) int { return len(xs) }

type wrap struct{ closer }

type outer struct{ *wrap }

type server struct{ conn closer }

func (s *server) serve() {
	println(s.conn != nil)
	defer s.conn.Close()
	s.conn = nil
}

func generic[T closer](c T) {
	defer c.Close()
}

func run(c closer, o outer, s []closer) {
	defer c.Flush()
	defer c.Close()
	defer c.Sum(1)
	defer o.Close()
	defer s[0].Close()
	go c.Flush()
	go c.Close()
	_ = c.Close
	f := file{"value"}
	defer f.Close()
}

func main() {
	c := closer(file{"f"})
	run(c, outer{&wrap{c}}, []closer{c})
	(&server{c}).serve()
	generic(file{"g"})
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "dni", "main.cs"))

	for _, want := range []string{
		`defer(c.Flush, ref ᒐ);`,
		`deferᶠ(c.Close, ref ᒐ);`,
		`defer((ᴛ0, ᴛ1) => ᴛ0.Sum(ᴛ1), builtin.nonnil(c), 1, ref ᒐ);`,
		`deferᶠ(oʗ1.wrap.Value.closer.Close, ref ᒐ);`,
		`deferᶠ(sʗ1[0].Close, ref ᒐ);`,
		`goǃ(c.Flush);`,
		`goǃ(ᴛ0 => ᴛ0.Close(), builtin.nonnil(c));`,
		`_ = (Func<error>)(builtin.nonnil(c).Close);`,
		// An interface field of the receiver is registered, not lowered into the finally, which reads it at exit.
		`deferᶠ(Ꮡs.Value.conn.Close, ref ᒐ);`,
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("want %q: Go panics at the statement for a nil interface:\n%s", want, mainCs)
		}
	}

	// CONTROL: a struct receiver has no method table to read, and C# has no method group over one (CS1113).
	if want := "defer(() => fʗ1.Close(), ref ᒐ);"; !strings.Contains(mainCs, want) {
		t.Errorf("want %q: a value receiver keeps the lambda:\n%s", want, mainCs)
	}
}

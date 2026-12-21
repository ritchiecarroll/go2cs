// closedGenericConstraintPointerPin_test.go - Gbtc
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

// TestClosedGenericConstraintPointerArgumentPinned pins the Known issue "A pointer type argument under an instantiated
// generic-interface constraint": a type parameter constrained by a CLOSED instantiation of a generic interface
// (`[S TSink[any]]`), instantiated at a pointer to a struct whose method has a pointer receiver. A non-generic
// constraint (`[S Sink]`) instantiates S as the pointer adapter, `tpRecv<sinkImplжSinkᴾ>(si)`; the instantiated
// generic interface gets no adapter, so the call passes the box bare and C# rejects it (CS0311: no implicit reference
// conversion from ж<sinkImpl> to TSink<object>), whatever the method's receiver. Passing an interface value instead
// (`var ts TSink[any] = si`) converts, builds and runs as in Go. The generic body passes a parameter, not a literal:
// a literal in the instantiated interface's any slot is GO2CS0005 at master (the GO2CS0005 seat cures it), and the
// fixture must build at master. A cure changes the second and third arms.
func TestClosedGenericConstraintPointerArgumentPinned(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/closedptr\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type Sink interface{ Put(item any) }

type TSink[T any] interface{ Put(item T) }

type sinkImpl struct{ got []any }

func (s *sinkImpl) Put(item any) { s.got = append(s.got, item) }

func tpRecv[S Sink](s S) { s.Put("x") }

func tpRecv2[S TSink[any]](s S, item any) { s.Put(item) }

func main() {
	si := &sinkImpl{}
	tpRecv(si)
	tpRecv2(si, 1)
	var ts TSink[any] = si
	tpRecv2(ts, 2)
	fmt.Println(si.got)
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

	main := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "closedptr", "main.cs"))

	for _, arm := range []struct {
		name, want string
	}{
		{"the non-generic constraint instantiates the pointer adapter", "tpRecv<sinkImplжSinkᴾ>(si);"},
		{"the closed generic constraint keeps the instantiated interface", "where S : TSink<any>"},
		{"the pointer argument is passed bare against it", "\n    tpRecv2(si, (nint)1);"},
		{"the interface-value workaround goes through the adapter", "TSink<any> ts = new sinkImplжTSink(si);"},
	} {
		if !strings.Contains(main, arm.want) {
			t.Errorf("%s: missing %q in:\n%s", arm.name, arm.want, main)
		}
	}
}

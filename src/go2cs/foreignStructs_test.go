// foreignStructs_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// A struct with pointer fields that a system call allocates carries the marker that gives those fields a getter and a
// setter (foreignStructs.go, issue 107), and no other struct does: the setter costs a test on every store. The row
// WindowsForeignStructFields runs the reads and stores; this test runs on every host.

package main

import (
	"go/build"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

const foreignStructsGo = `package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

type attribute struct{ Keyword, Value *uint16 }

type credential struct {
	Kind uint32
	Name *uint16
	List *attribute
}

// CONTROLS - no pointer field; a pointer to Go memory passed in; the address of the pointer to a function that is no
// system call.
type numbers struct{ A, B uint32 }
type passed struct{ Name *uint16 }
type kept struct{ Name *uint16 }

var proc = syscall.NewLazyDLL("advapi32.dll").NewProc("CredReadW")

func read() *credential {
	var p *credential
	proc.Call(uintptr(unsafe.Pointer(&p)))
	return p
}

func others(q *passed) *numbers {
	var p *numbers
	var k *kept
	proc.Call(uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(q)))
	keep(uintptr(unsafe.Pointer(&k)))
	return p
}

func keep(uintptr) {}

func name(p *credential) *uint16 { return p.Name }

func same(p *credential) *credential {
	fmt.Println(p == nil)
	return p
}

func value(p *credential) *uint16 {
	q := p.List
	return q.Value
}

func main() {
	fmt.Println(name(read()), same(nil), others(nil), value(nil), passed{}, kept{})
}
`

func TestAStructASystemCallAllocatesIsMarked(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/foreignstructs\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), foreignStructsGo)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      "windows/amd64",
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	output := filepath.Join(options.go2csPath, "src", "example.com", "foreignstructs")
	records := readGenerated(t, filepath.Join(output, "package_info.cs"))

	for name, want := range map[string]bool{"credential": true, "attribute": true, "numbers": false, "passed": false, "kept": false} {
		line := regexp.MustCompile(`(?m)^.*partial struct ` + name + ` .*$`).FindString(records)

		if line == "" {
			t.Errorf("%s has no record in package_info.cs", name)
		} else if marked := strings.Contains(line, "GoCgoStruct]"); marked != want {
			t.Errorf("%s marked = %v, want %v: %s", name, marked, want, line)
		}
	}

	mainCs := strings.ReplaceAll(readGenerated(t, filepath.Join(output, "main.cs")), "\r\n", "\n")

	// The parameter whose field is read is a pointer-typed local, so the read is the field's own; one that is only handed
	// on keeps its form.
	if body := emittedFunction(t, mainCs, "name"); strings.Contains(body, "DerefOrNull") || !strings.Contains(body, "return p.Name;") {
		t.Errorf("name: p.Name must read the field through the pointer:\n%s", body)
	}

	if body := emittedFunction(t, mainCs, "same"); strings.Contains(body, "heap(") {
		t.Errorf("same: a parameter that is only handed on needs no local:\n%s", body)
	}

	if body := emittedFunction(t, mainCs, "value"); !strings.Contains(body, "q.GoValue().Value") {
		t.Errorf("value: a field named like the pointer's own member must read from the decoded struct:\n%s", body)
	}
}

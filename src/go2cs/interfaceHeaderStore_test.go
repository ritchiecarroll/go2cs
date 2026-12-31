// interfaceHeaderStore_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the converter half of protobuf option 1 (COORD ruling 2026-12-06): a WHOLE store of an interface's
// (Type, Data) header through the interface variable, `*(*ifaceHeader)(unsafe.Pointer(&x)) = h`, is emitted through
// golib's committing HeaderStore.Store, and NOTHING ELSE is. The plain `.Value = h` writes through a ref golib's
// interface-header box cannot observe, so protoreflect's getIface lost its value.
//
// The scope half is the one that pays for the file: a struct is an interface's header when it has the SHAPE and the
// package views an interface through it, so a listNode-like two-word struct over a non-interface (runtime's listNode
// carries a GoFieldAccess record) and a padded shape over an interface keep their emission. A field store is committed
// after its statement, and the header struct over a non-interface takes the store too, which on any other box is the
// plain one.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInterfaceHeaderStoresCommitThroughAViewedInterfaceOnly(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/ifacehdr\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "unsafe"

// protoreflect's header: the shape, with its zero-size alignment blank.
type ifaceHeader struct {
	_    [0]any
	Type unsafe.Pointer
	Data unsafe.Pointer
}

// runtime's listNode shape: two words, never an interface's header.
type listNode struct{ prev, next unsafe.Pointer }

// A blank that takes storage moves the words, so it is not the header shape.
type padded struct {
	_    [1]uintptr
	Type unsafe.Pointer
	Data unsafe.Pointer
}

type named interface{ M() }

func whole(h ifaceHeader) (x any) {
	*(*ifaceHeader)(unsafe.Pointer(&x)) = h
	return x
}

func wholeNamed(h ifaceHeader) (x named) {
	*(*ifaceHeader)(unsafe.Pointer(&x)) = h
	return x
}

func controls(h ifaceHeader, n listNode, p padded) {
	var y any
	e := (*ifaceHeader)(unsafe.Pointer(&y))
	e.Type = h.Type

	var node listNode
	*(*listNode)(unsafe.Pointer(&node)) = n

	var w [2]unsafe.Pointer
	*(*ifaceHeader)(unsafe.Pointer(&w)) = h

	var z any
	*(*padded)(unsafe.Pointer(&z)) = p

	println(y == nil, z == nil, node.prev == nil, w[0] == nil)
}

func main() {
	controls(ifaceHeader{}, listNode{}, padded{})
	println(whole(ifaceHeader{}) == nil, wholeNamed(ifaceHeader{}) == nil)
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "ifacehdr", "main.cs"))

	const store = "global::go.golib.HeaderStore.Store("

	// The POSITIVE half: both whole stores over an interface commit, over `any` and over a non-empty interface.
	for _, fn := range []string{" whole(ifaceHeader", " wholeNamed(ifaceHeader"} {
		body := funcBody(t, mainCs, fn)

		if !strings.Contains(body, store) || !strings.Contains(body, ".Reinterpret<") {
			t.Errorf("a whole interface-header store in %s does not commit through %s:\n%s", fn, store, body)
		}
	}

	// The SCOPE half: the file holds no committing store but the two positive sites, the field store's and those through the
	// two structs of a header's shape that a pointer is converted to. On a box that is no header's each is the plain store.
	controls := funcBody(t, mainCs, " controls(ifaceHeader")

	if !strings.Contains(controls, "e.Type = h.Type;") || strings.Count(controls, headerStoreClass+".Commit(e);") != 1 {
		t.Errorf("a field store through an interface's header is not committed after it:\n%s", controls)
	}

	if !strings.Contains(controls, store+"Ꮡw.") {
		t.Errorf("the header struct over a non-interface does not take the committing store:\n%s", controls)
	}

	if got := strings.Count(controls, ".Value = "); got != 1 {
		t.Errorf("the padded struct must keep `.Value = ` (found %d):\n%s", got, controls)
	}

	if got := strings.Count(mainCs, headerStoreClass); got != 5 {
		t.Errorf("want exactly 5 committing stores in the file, found %d:\n%s", got, mainCs)
	}
}

// An unsafe.Pointer variable in a POSITIONAL literal is passed as written, as it is in a keyed one. `p.Value` is its
// number alone: `eface{typ, p}` then named no value, and the header `{p, n, n}` no memory (convCompositeLit.go).
func TestPositionalPointerElementKeepsWhatItPointsTo(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCs := convertHeaderStoreFixture(t, `package main

import "unsafe"

type eface struct{ typ, data unsafe.Pointer }

type node struct {
	next *node
	data unsafe.Pointer
}

func positional(t, p unsafe.Pointer) eface     { return eface{t, p} }
func paren(t, p unsafe.Pointer) eface          { return eface{(t), (p)} }
func keyed(t, p unsafe.Pointer) eface          { return eface{typ: t, data: p} }
func mixed(n *node, p unsafe.Pointer) node     { return node{n, p} }
func none() eface                              { return eface{nil, nil} }

func main() {
	var x int
	p := unsafe.Pointer(&x)
	println(positional(p, p).data == paren(p, p).data, keyed(p, p).typ == none().typ, mixed(nil, p).next == nil)
}
`)

	for name, want := range map[string]string{
		"positional": "new eface(t, p)",
		"paren":      "new eface((t), (p))",
		"keyed":      "new eface(typ: t, data: p)",
		"mixed":      "new node(n, p)",
		"none":       "new eface(default, default)",
	} {
		if body := funcBody(t, mainCs, " "+name+"("); !strings.Contains(body, want) {
			t.Errorf("%s does not emit %q:\n%s", name, want, body)
		}
	}
}

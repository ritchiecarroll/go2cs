// structTwinEmission_test.go - Gbtc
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

// TestStructTwinFieldEmission pins the emission of a field stored as a layout twin, and above all that its Go name is a
// get/set VALUE property: a property returning ref binds on a struct a call returned and writes to a temporary copy,
// silently, where the plain field is CS1612, so a ref property here would turn a compile error into a lost write. A
// field no cycle needs twinned stays the plain field.
func TestStructTwinFieldEmission(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/twinemit\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

// protobuf's descriptor shape: Messages.List closes the cycle.
type Message struct{ L1 MessageL1 }
type MessageL1 struct{ Messages Messages }
type Messages struct{ List []Message }

// An array of slices closes this one: the twin takes the array's initializer through its cell door.
type ArrA struct{ b ArrB }
type ArrB struct{ arr [2][]ArrA }

// A struct reaching only itself loads as it is: its field stays the plain field.
type Direct struct{ Kids []Direct }

// A field renamed for its struct's name (CS0542) is stored behind its C# name; the attribute keeps the Go name.
type RNode struct{ k RKids }
type RKids struct{ RKids []RNode }

// A twin keeps its field's dims comments: the element's before the cell, the key's in the property's type.
type DNode struct{ h DHolder }
type DHolder struct {
	M map[string][2]DNode
	P map[[2]int]DNode
}

func main() {
	_, _, _, _, _ = Message{}, ArrA{}, Direct{}, RNode{}, DNode{}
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "twinemit", "main.cs"))

	for _, want := range []string{
		`[global::go.golib.GoTwinField(typeof(slice<Message>), "List")] internal global::go.golib.GoSliceCell ᵂList;`,
		`public slice<Message> List { readonly get => global::go.golib.GoTwin.Slice<Message>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂList)); set => global::go.golib.GoTwin.Slice<Message>(ref ᵂList) = value; }`,
		`[global::go.golib.GoTwinField(typeof(array<slice<ArrA>>), "arr")] internal global::go.golib.GoArrayCell ᵂarr = global::go.golib.GoTwin.ArrayCell<slice<ArrA>>(new(2));`,
		`internal array<slice<ArrA>> arr { readonly get =>`,
		`public slice<Direct> Kids;`,
		`[global::go.golib.GoTwinField(typeof(slice<RNode>), "RKids")] internal global::go.golib.GoSliceCell ᵂΔRKids;`,
		`public slice<RNode> ΔRKids { readonly get => global::go.golib.GoTwin.Slice<RNode>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂΔRKids));`,
		`[global::go.golib.GoTwinField(typeof(map<@string, array<DNode>>), "M")] internal /*[2]*/ global::go.golib.GoMapCell ᵂM;`,
		`public map</*[2]*/ array<nint>, DNode> P { readonly get =>`,
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("missing %q in:\n%s", want, mainCs)
		}
	}

	for _, unwanted := range []string{"ref slice<Message> List", "ref array<slice<ArrA>> arr", "ᵂKids"} {
		if strings.Contains(mainCs, unwanted) {
			t.Errorf("unexpected %q in:\n%s", unwanted, mainCs)
		}
	}
}

// TestNamedWrapperTwinEmission pins O2b's emission. A named slice or channel type whose OWN value closes a struct
// cycle is stamped [GoTwinValue], which go2cs-gen reads to store the wrapper's m_value as its layout twin; a generic or
// anonymous struct's field closing one is a twin field, the generic one naming the unbound slice<> (CS0416 refuses a
// type parameter in an attribute argument). A named array is no by-value link (its wrapper holds a class), so nothing
// is stamped there, and a named slice in no cycle stays plain.
func TestNamedWrapperTwinEmission(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/wraptwin\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type Node struct{ Kids Nodes }
type Nodes []Node

type Job struct{ next Queue }
type Queue chan Job

type Tree[T any] struct{ kids Forest[T] }
type Forest[T any] []Tree[T]

type Branch struct{ kids Twigs }
type Twigs Branches
type Branches []Branch

type GA[T any] struct{ b GB[T] }
type GB[T any] struct{ list []GA[T] }

type AnonA struct{ s struct{ list []AnonB } }
type AnonB struct{ a AnonA }

type ArrA struct{ b Arr }
type Arr [2][]ArrA

type Plain []int

func main() {
	_, _, _, _, _, _, _, _ = Node{}, Job{}, Tree[int]{}, Branch{}, GA[int]{}, AnonA{}, ArrA{}, Plain{}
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "wraptwin", "main.cs"))

	for _, want := range []string{
		`[global::go.golib.GoTwinValue] partial struct Nodes /*[]Node*/;`,
		`[global::go.golib.GoTwinValue] partial struct Queue /*chan Job*/;`,
		`[global::go.golib.GoTwinValue] partial struct Forest<T>`,
		`[global::go.golib.GoTwinValue] partial struct Twigs /*Branches*/;`,
		`[global::go.golib.GoTwinField(typeof(slice<>), "list")] internal global::go.golib.GoSliceCell ᵂlist;`,
		`internal slice<GA<T>> list { readonly get => global::go.golib.GoTwin.Slice<GA<T>>(`,
		`[global::go.golib.GoTwinField(typeof(slice<AnonB>), "list")] internal global::go.golib.GoSliceCell ᵂlist;`,
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("missing %q in:\n%s", want, mainCs)
		}
	}

	for _, unwanted := range []string{"GoTwinValue] partial struct Branches", "GoTwinValue] partial struct Arr", "GoTwinValue] partial struct Plain", "ᵂb "} {
		if strings.Contains(mainCs, unwanted) {
			t.Errorf("unexpected %q in:\n%s", unwanted, mainCs)
		}
	}
}

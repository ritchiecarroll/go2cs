// addressReceiverOffExplicitAddress_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the receiver roots of normalizeDerefFieldAddressOperandsInLoad (addressDerefFieldOperand.go): a pointer
// method called off an explicit address converts exactly as Go's implicit spelling of the same call does. Before it,
// `(&d).Set(8)` with Set promoted through a value embed spelled the embed on the ж<> box, `(Ꮡd).inner.Set(8)`
// (CS1061), for every holder of the embed: a struct, a type defined over one, two hops down, a generic one, one
// declared in a function, and an address of a field or an element. `(&d).inner.Set(31)`, the field taken first, compiled
// to a box over a COPY of `d.inner` and dropped the write, as did the method value `(&d).inner.Set` bound off it. A
// dereference on a call's receiver path keeps its own form, which the `direct` control of
// addressDerefFieldOperand_test.go holds. The forms that converted before keep their emission byte for byte.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestMethodReceiverOffExplicitAddressIsTheImplicitForm(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/addrrecv\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

type base struct{ inner }

type defined base

type mid struct{ base }

type deep mid

type gbase[T any] struct {
	inner
	t T
}

type gdefined[T any] gbase[T]

type holder struct{ d defined }

func (i inner) Get() int { return i.v }

type pbase struct{ *inner }

type pdefined pbase

// The method promoted through a value embed, off an explicit address, beside its implicit twin.
func viaStruct() int {
	var b base
	(&b).Set(1)
	return b.v
}

func twinStruct() int {
	var b base
	b.Set(1)
	return b.v
}

func viaDefined() int {
	var d defined
	(&d).Set(1)
	return d.v
}

func twinDefined() int {
	var d defined
	d.Set(1)
	return d.v
}

func viaTwoHops() int {
	var d deep
	(&d).Set(1)
	return d.v
}

func twinTwoHops() int {
	var d deep
	d.Set(1)
	return d.v
}

func viaGeneric() int {
	var g gdefined[int]
	(&g).Set(1)
	return g.v
}

func twinGeneric() int {
	var g gdefined[int]
	g.Set(1)
	return g.v
}

func viaFuncLocal() int {
	type local base
	var l local
	(&l).Set(1)
	return l.v
}

func twinFuncLocal() int {
	type local base
	var l local
	l.Set(1)
	return l.v
}

func viaField() int {
	var h holder
	(&h.d).Set(1)
	return h.d.v
}

func twinField() int {
	var h holder
	h.d.Set(1)
	return h.d.v
}

func viaFieldPtr(h *holder) {
	(&h.d).Set(1)
}

func twinFieldPtr(h *holder) {
	h.d.Set(1)
}

func viaElem() int {
	var a [2]defined
	(&a[1]).Set(1)
	return a[1].v
}

func twinElem() int {
	var a [2]defined
	a[1].Set(1)
	return a[1].v
}

func viaDefer() int {
	var d defined
	func() { defer (&d).Set(1) }()
	return d.v
}

func twinDefer() int {
	var d defined
	func() { defer d.Set(1) }()
	return d.v
}

// The field taken off the explicit address first: the call's receiver is that field's address.
func viaFieldCall() int {
	var d defined
	(&d).inner.Set(1)
	return d.v
}

func twinFieldCall() int {
	var d defined
	d.inner.Set(1)
	return d.v
}

// A method VALUE off that field binds the field's address as well.
func viaFieldMethodValue() int {
	var d defined
	f := (&d).inner.Set
	f(1)
	return d.v
}

func twinFieldMethodValue() int {
	var d defined
	f := d.inner.Set
	f(1)
	return d.v
}

// Controls that converted at e1e1c70955, and keep their form: a value method, a method promoted through an
// embedded POINTER, a method value off the explicit address, and a method declared on the variable's own type.
func ctlValueMethod() int {
	var d defined
	return (&d).Get()
}

func ctlPointerEmbed() int {
	pd := pdefined{&inner{}}
	(&pd).Set(1)
	return pd.v
}

func ctlMethodValue() int {
	var d defined
	f := (&d).Set
	f(1)
	return d.v
}

func ctlDirect() int {
	var i inner
	(&i).Set(1)
	return i.v
}

func main() {
	ctlValueMethod()
	ctlPointerEmbed()
	ctlMethodValue()
	ctlDirect()
	viaStruct()
	twinStruct()
	viaDefined()
	twinDefined()
	viaTwoHops()
	twinTwoHops()
	viaGeneric()
	twinGeneric()
	viaFuncLocal()
	twinFuncLocal()
	viaField()
	twinField()
	viaFieldPtr(&holder{})
	twinFieldPtr(&holder{})
	viaElem()
	twinElem()
	viaDefer()
	twinDefer()
	viaFieldCall()
	twinFieldCall()
	viaFieldMethodValue()
	twinFieldMethodValue()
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "addrrecv", "main.cs"))

	// Each explicit form converts to its implicit twin's body, its own name aside (a function-local type and a
	// function literal are named for their enclosing function), and never spells a member on the box or a box over
	// a copy.
	for _, shape := range []string{"Struct", "Defined", "TwoHops", "Generic", "FuncLocal", "Field", "FieldPtr", "Elem",
		"Defer", "FieldCall", "FieldMethodValue"} {
		explicit := strings.ReplaceAll(emittedFunctionBody(t, mainCs, "via"+shape), "via"+shape, "F")
		implicit := strings.ReplaceAll(emittedFunctionBody(t, mainCs, "twin"+shape), "twin"+shape, "F")

		if explicit != implicit {
			t.Errorf("via%s: the explicit form converts to\n%s\nnot its implicit twin's\n%s", shape, explicit, implicit)
		}

		for _, never := range []string{").inner.", ").@base.", "Ꮡ(("} {
			if strings.Contains(explicit, never) {
				t.Errorf("via%s: %q in\n%s", shape, never, explicit)
			}
		}
	}

	// Each control's body is byte-identical to its emission at e1e1c70955.
	controls := []struct {
		function string
		want     []string
	}{
		{"ctlValueMethod", []string{"return (Ꮡd).Get();"}},
		{"ctlPointerEmbed", []string{"(Ꮡpd).Set(1);"}},
		{"ctlMethodValue", []string{"var recvʗ1 = (Ꮡd);", "var f = (nint p1) => recvʗ1.Set(p1);"}},
		{"ctlDirect", []string{"(Ꮡi).Set(1);"}},
	}

	for _, control := range controls {
		body := emittedFunctionBody(t, mainCs, control.function)

		for _, want := range control.want {
			if !strings.Contains(body, want) {
				t.Errorf("%s: want %q in\n%s", control.function, want, body)
			}
		}
	}
}

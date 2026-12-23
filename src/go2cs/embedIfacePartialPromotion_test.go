// embedIfacePartialPromotion_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

// A struct that shadows ONE of an embedded interface's methods with a different signature implements that interface
// in neither form, but Go still promotes every other method. The forwarders were minted only when T or *T
// implemented the whole interface, so such a struct got none: modern-go/reflect2's `safeType struct{ reflect.Type;
// … }` with `(*safeType) Elem() Type` forwarded its InterfaceType{ NumMethod() int } adapter to a NumMethod it never
// got (CS1929, lane H 2026-12-05, the wall in front of json-iterator). Promotion is per method; so are forwarders.

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPartiallyShadowedEmbeddedInterfacePromotesTheRest(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type Shape interface {
	Area() int
	Name() string
	Scale(k int) Shape
}

type square struct{ s int }

func (q square) Area() int         { return q.s * q.s }
func (q square) Name() string      { return "square" }
func (q square) Scale(k int) Shape { return square{q.s * k} }

type Areaer interface{ Area() int }

type shadowSig struct{ Shape }

func (s *shadowSig) Scale(k int) int { return k }

type shadowVal struct{ Shape }

func (s shadowVal) Name() int { return 7 }

type plain struct{ Shape }

type layer struct{ Shape }

func (l *layer) Scale(k int) int { return k }

func OrderLayers(l *layer) {
	type Dependency struct{ *layer }
	d := Dependency{l}
	var a Areaer = d
	fmt.Println(a.Area(), d.Name())
}

func main() {
	OrderLayers(&layer{square{7}})
	g, v := shadowSig{square{3}}, shadowVal{square{4}}
	var a, b Areaer = g, v
	var p Shape = plain{square{2}}
	fmt.Println(a.Area(), b.Area(), p.Name())
}
`)

	out := convertFieldAccessModule(t, root)
	cs := readGenerated(t, filepath.Join(out, "main.cs"))
	info := readGenerated(t, filepath.Join(out, PackageInfoFileName))

	// Every method the struct does not shadow is promoted, so it is forwarded.
	for _, want := range []string{
		"internal static nint Area(this shadowSig recvᴛ) => recvᴛ.Shape.Area();",
		"internal static @string Name(this shadowSig recvᴛ) => recvᴛ.Shape.Name();",
		"internal static nint Area(this shadowVal recvᴛ) => recvᴛ.Shape.Area();",
		"internal static Shape Scale(this shadowVal recvᴛ, nint k) => recvᴛ.Shape.Scale(k);",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("a promoted method of a partly shadowed embed must be forwarded (want %q):\n%s", want, cs)
		}
	}

	// A shadowed method is the struct's own; the embed's is never forwarded over it.
	if strings.Contains(cs, "Scale(this shadowSig recvᴛ") || strings.Contains(cs, "Scale(this ref shadowSig recvᴛ") {
		t.Errorf("shadowSig's own Scale must answer, not a forwarder to the embed:\n%s", cs)
	}

	if strings.Contains(cs, "Name(this shadowVal recvᴛ") || strings.Contains(cs, "Name(this ref shadowVal recvᴛ") {
		t.Errorf("shadowVal's own Name must answer, not a forwarder to the embed:\n%s", cs)
	}

	// Neither form implements Shape, so no record claims it; the unshadowed embed keeps its whole-interface record.
	for _, refused := range []string{"GoImplement<shadowSig, Shape>", "GoImplement<shadowVal, Shape>"} {
		if strings.Contains(info, refused) {
			t.Errorf("a struct implementing Shape in neither form must not record it (%s):\n%s", refused, info)
		}
	}

	if !strings.Contains(info, "[assembly: GoImplement<plain, Shape>(Promoted = true)]") {
		t.Errorf("an unshadowed embed must keep its whole-interface record:\n%s", info)
	}

	// A type declared in a function is internal whatever its lifted name reads as, and so is a forwarder that takes it:
	// a public one is CS0051 (gorm's migrator, ReorderModels' local Dependency).
	if want := "internal static nint Area(this OrderLayers_Dependency recvᴛ)"; !strings.Contains(cs, want) || strings.Contains(cs, "public static nint Area(this OrderLayers_Dependency") {
		t.Errorf("a forwarder of a function's own type must be internal (want %q):\n%s", want, cs)
	}
}

// A struct can embed one interface twice, itself and through a struct embed: distribution's registry/handlers has
// `Context struct{ *App; context.Context }`, whose App embeds context.Context as well. Go selects the direct field, so
// the methods are forwarded once, through it; they were written a second time as methods of the deeper embed (CS0111).
func TestAnInterfaceEmbeddedTwiceIsForwardedOnce(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type Shape interface {
	Area() int
	Name() string
}

type square struct{ s int }

func (q square) Area() int    { return q.s * q.s }
func (q square) Name() string { return "square" }

type app struct{ Shape }

type deepFirst struct {
	*app
	Shape
	k int
}

func (d *deepFirst) Name() string { return "deepFirst" }

type directFirst struct {
	Shape
	app
	k int
}

func (d directFirst) Name() string { return "directFirst" }

type above struct{ *deepFirst }

func main() {
	d := &deepFirst{&app{square{2}}, square{3}, 1}
	var a, b, c Shape = d, directFirst{square{4}, app{square{5}}, 2}, above{d}
	fmt.Println(a.Area(), a.Name(), b.Area(), b.Name(), c.Area(), c.Name())
}
`)

	cs := readGenerated(t, filepath.Join(convertFieldAccessModule(t, root), "main.cs"))

	// directFirst has its whole interface by value, so go2cs-gen writes its forwarders and the converter none.
	for forwarder, want := range map[string]int{" Area(this deepFirst recvᴛ)": 1, " Area(this above recvᴛ)": 1, " Area(this directFirst recvᴛ)": 0} {
		if count := strings.Count(cs, forwarder); count != want {
			t.Errorf("%q must be written %d time(s), found %d:\n%s", forwarder, want, count, cs)
		}
	}
}

// Another package's struct can embed an interface under a name that only that package can use: `Failure{ error }`, and an
// alias, `Named{ named }`. The interface itself can be named everywhere, so a struct that embeds one of them was recorded as
// an implementation of it through a member it does not have (CS0120, CS1061), also where nothing used the methods. The same
// embeds under an exported name keep their record.
func TestAnEmbedUnderAForeignUnexportedNameIsNotRecorded(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

type Shape interface{ Area() int }

type named = Shape

type Failure struct{ error }

type Named struct{ named }

type Box struct{ Shape }
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "example.com/fieldaccess/lib"

type byValue struct{ lib.Failure }

type byPointer struct{ *lib.Failure }

type below struct{ byValue }

type alias struct{ lib.Named }

type exported struct{ lib.Box }

type own struct{ error }

type overOwn struct{ own }

func main() { _, _, _, _, _, _ = byValue{}, byPointer{}, below{}, alias{}, exported{}, overOwn{} }
`)

	info := readGenerated(t, filepath.Join(convertFieldAccessModule(t, root), "package_info.cs"))

	for _, name := range []string{"byValue", "byPointer", "below", "alias"} {
		if strings.Contains(info, "GoImplement<"+name+", ") {
			t.Errorf("%s has no member for the embedded interface, so it takes no record:\n%s", name, info)
		}
	}

	for _, record := range []string{"GoImplement<exported, go.example.com.fieldaccess.lib_package.Shape>(Promoted = true)", "GoImplement<overOwn, error>(Promoted = true)"} {
		if !strings.Contains(info, "[assembly: "+record+"]") {
			t.Errorf("the record %q is missing:\n%s", record, info)
		}
	}
}

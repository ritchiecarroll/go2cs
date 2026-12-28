// structTwinEmission.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The emission of a struct field stored as a LAYOUT TWIN (structTwinFieldsOf chooses them). .NET refuses a struct that
// reaches itself through another struct and a generic struct; a field of golib's slice<T>, array<T>, map<K,V> or
// channel<T> that closes such a cycle is stored as golib's non-generic twin of the same layout (GoSliceCell and the
// rest) and reinterpreted in place, so the cycle no longer passes through a generic struct and the type loads:
//
//	[global::go.golib.GoTwinField(typeof(slice<Message>), "List")] internal global::go.golib.GoSliceCell ᵂList;
//	public slice<Message> List { readonly get => global::go.golib.GoTwin.Slice<Message>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂList)); set => global::go.golib.GoTwin.Slice<Message>(ref ᵂList) = value; }
//
// The Go field is a get/set VALUE property, not a ref-returning one. A property returning ref binds on a value that is
// not a variable (a struct a call returned) and writes to a temporary copy, silently, where the plain field is CS1612;
// a setter on such a value is CS1612 too, and taking it by ref is CS0206, so every write the plain field refused stays
// refused. A read anywhere, `f().List[0] = v` included (the slice header copies, its backing array is shared), is the
// plain field's. The code that needs the field BY REFERENCE (a field token, a pointer's field accessor, `&x.List`)
// reaches the twin through GoTwin's typed door instead (TwinFields in go2cs-gen).
//
// A named slice or channel type whose OWN value closes such a cycle has no field the converter writes: the converter
// stamps its declaration [GoTwinValue] (twinValueAttribute) and go2cs-gen stores the wrapper's m_value as the twin.

package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

// twinCell names the golib twin storing a field of the given Go type, and the GoTwin door reinterpreting it.
func twinCell(fieldType types.Type) (cell, door string, ok bool) {
	switch types.Unalias(fieldType).(type) {
	case *types.Slice:
		return "GoSliceCell", "Slice", true
	case *types.Array:
		return "GoArrayCell", "Array", true
	case *types.Map:
		return "GoMapCell", "Map", true
	case *types.Chan:
		return "GoChanCell", "Chan", true
	}

	return "", "", false
}

// twinTypeArguments answers the type arguments of a golib generic struct's C# spelling: `Message` for
// `slice<Message>`, `@string, Schema` for `map<@string, Schema>`.
func twinTypeArguments(csTypeName string) (string, bool) {
	open, end := strings.Index(csTypeName, "<"), strings.LastIndex(csTypeName, ">")

	if open < 0 || end <= open {
		return "", false
	}

	return csTypeName[open+1 : end], true
}

// structFieldTwin reports whether a field of the struct being declared is stored as a layout twin. The struct is a named one,
// generic or not, or the anonymous struct a lift declares.
func (v *Visitor) structFieldTwin(declaredStructType types.Type, name *ast.Ident) bool {
	return isStructTwinField(v.pkg, declaredStructType, twinFieldName(declaredStructType, name))
}

// twinFieldName is loadFieldName of a field as its declaration names it.
func twinFieldName(declaredStructType types.Type, name *ast.Ident) string {
	if structType, ok := derefStructUnderlying(declaredStructType); ok && name.Name == "_" {
		for i := range structType.NumFields() {
			if structType.Field(i).Pos() == name.Pos() {
				return loadFieldName(name.Name, i)
			}
		}
	}

	return name.Name
}

// twinValueAttribute marks a named slice or channel type whose OWN value closes a struct cycle .NET cannot load
// (`type Nodes []Node` under `type Node struct{ Kids Nodes }`). go2cs-gen then stores the wrapper's m_value as its
// layout twin, `[GoTwinField(typeof(slice<Node>), "m_value")] GoSliceCell ᵂm_value`, behind a private ref property
// named m_value that only the generated wrapper's own code names (InheritedTypeTemplate). It is "" for every other type.
func (v *Visitor) twinValueAttribute(identType types.Type) string {
	if isStructTwinField(v.pkg, identType, "") {
		return "[global::go.golib.GoTwinValue] "
	}

	return ""
}

// twinLogicalTypeOf is the type a twin's [GoTwinField] attribute names: the closed golib generic struct, or, when it
// mentions a type parameter of a generic owner (which C# refuses in an attribute, CS0416), the unbound one (`slice<>`).
// golib and go2cs-gen then read the closed type off the Go-named property beside the storage.
func twinLogicalTypeOf(fieldType types.Type, csTypeName, door string) string {
	if !mentionsTypeParam(fieldType, map[types.Type]bool{}) {
		return csTypeName
	}

	switch door {
	case "":
		// The unbound generic type: `Wrap<>`, `Pair<,>`.
		arguments, _ := twinTypeArguments(csTypeName)
		return csTypeName[:strings.Index(csTypeName, "<")] + "<" + strings.Repeat(",", topLevelCommas(arguments)) + ">"
	case "Map":
		return "map<,>"
	case "Chan":
		return "channel<>"
	case "Array":
		return "array<>"
	}

	return "slice<>"
}

// topLevelCommas counts the commas of a C# type argument list that part its own arguments.
func topLevelCommas(arguments string) int {
	depth, commas := 0, 0

	for i, r := range arguments {
		if opensChannelArrow(arguments, i) {
			continue
		}

		switch r {
		case '<', '(', '[':
			depth++
		case '>', ')', ']':
			depth--
		case ',':
			if depth == 0 {
				commas++
			}
		}
	}

	return commas
}

// typedNew names the type of a target-typed `new(…)`, which has no target as an argument of a generic method.
func typedNew(value, csTypeName string) string {
	if rest, ok := strings.CutPrefix(value, "new("); ok {
		return "new " + csTypeName + "(" + rest
	}

	return value
}

// fieldStandIn is the type a field of a generic type is stored as (structStandIn.go), or nil.
func (v *Visitor) fieldStandIn(declaredStructType types.Type, name *ast.Ident) types.Type {
	twin, _ := structTwinField(v.pkg, declaredStructType, twinFieldName(declaredStructType, name))
	return twin.standIn
}

// writeTwinField writes a twin field's storage and its value property. goName is the field's Go name, which the
// [GoTwinField] attribute carries for reflection; fieldName is its C# name, which names the property and, behind the
// twin marker, the storage (`ᵂΔKids` for a field renamed because it shares its struct's name), so go2cs-gen and golib
// find the property from the storage alone. dimsComment is the field's `/*[N]*/` dims comment, if any, written before
// the cell type, where go2cs-gen reads a field's dims; initializer is its ` = …` initializer, if any, which the twin
// takes through GoTwin's cell door.
func (v *Visitor) writeTwinField(target *strings.Builder, declaredStructType, fieldType types.Type, name *ast.Ident, csTypeName, fieldName, dimsComment, initializer, tagComment string) {
	goName, storage := name.Name, TwinFieldMarker+strings.TrimPrefix(fieldName, "@")

	// A generic type is stored as itself over a stand-in (structStandIn.go). Go writes into such a field and calls pointer
	// methods on it, so its property returns a reference.
	if standIn := v.fieldStandIn(declaredStructType, name); standIn != nil {
		cell := v.getCSharpTypeName(standIn)
		door := fmt.Sprintf("global::go.golib.GoTwin.Shape<%s, %s>", cell, csTypeName)

		if initializer != "" {
			value := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(initializer), "="))
			initializer = fmt.Sprintf(" = global::go.golib.GoTwin.ShapeCell<%s, %s>(%s)", cell, csTypeName, typedNew(value, csTypeName))
		}

		v.writeString(target, "[global::go.golib.GoTwinField(typeof(%s), \"%s\")] internal %s%s %s%s;%s", twinLogicalTypeOf(fieldType, csTypeName, ""), goName, dimsComment, cell, storage, initializer, tagComment)
		target.WriteString(v.newline)
		v.writeString(target, "[global::System.Diagnostics.CodeAnalysis.UnscopedRef] %s readonly ref %s %s => ref %s(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in %s));",
			getGoAccess(goName), csTypeName, fieldName, door, storage)

		return
	}

	cell, door, ok := twinCell(fieldType)
	arguments, hasArguments := twinTypeArguments(csTypeName)

	if !ok || !hasArguments {
		panic(fmt.Sprintf("go2cs: layout-twin field %s has no golib generic struct type (%s)", goName, csTypeName))
	}

	if initializer != "" {
		value := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(initializer), "="))
		initializer = fmt.Sprintf(" = global::go.golib.GoTwin.%sCell<%s>(%s)", door, arguments, value)
	}

	v.writeString(target, "[global::go.golib.GoTwinField(typeof(%s), \"%s\")] internal %sglobal::go.golib.%s %s%s;%s", twinLogicalTypeOf(fieldType, csTypeName, door), goName, dimsComment, cell, storage, initializer, tagComment)
	target.WriteString(v.newline)
	v.writeString(target, "%s %s %s { readonly get => global::go.golib.GoTwin.%s<%s>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in %s)); set => global::go.golib.GoTwin.%s<%s>(ref %s) = value; }",
		getGoAccess(goName), csTypeName, fieldName, door, arguments, storage, door, arguments, storage)
}

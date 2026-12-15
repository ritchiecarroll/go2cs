// visitMapType.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/ast"
	"go/types"
)

// Handles map types in context of a TypeSpec
func (v *Visitor) visitMapType(mapType *ast.MapType, identType types.Type, name string) {
	// An anonymous struct or interface the KEY or the VALUE reaches, at any depth of its composition
	// (`type M map[string]struct{ X int }`, `map[struct{ A, B int }]string`, `map[string]*struct{…}`), is lifted to a
	// named type first, named after the map as a named array's element is (visitArrayType). Unlifted, the map's
	// marker and every literal of the map named the raw `struct{…}`, and the conversion refused it as an unresolved
	// dynamic type (rc 1). The key and the value lift separately, so each takes a name of its own.
	v.liftDefinedTypeComponent(mapType.Key, name)
	v.liftDefinedTypeComponent(mapType.Value, name)
	v.emitDefinedMapType(v.info.TypeOf(mapType.Key), v.info.TypeOf(mapType.Value), identType, name)
}

// liftDefinedTypeComponent lifts the first anonymous struct (else interface) a defined map's key or value type, or a
// defined array's composed element type, reaches, as a named struct's field does (visitStructType):
// extractStructType and extractInterfaceType already exclude the empty struct and the empty interface, which map to
// EmptyStruct and any.
func (v *Visitor) liftDefinedTypeComponent(component ast.Expr, name string) {
	if structType, structIdentType := v.extractStructType(component); structType != nil && !v.liftedTypeExists(structType) {
		v.visitStructType(structType, structIdentType, name, nil, true, nil)
	} else if interfaceType, interfaceIdentType := v.extractInterfaceType(component); interfaceType != nil && !v.liftedTypeExists(interfaceType) {
		v.visitInterfaceType(interfaceType, interfaceIdentType, name, nil, true, nil)
	}
}

// emitDefinedMapType writes a defined map type's declaration from its key and value types. A defined type over
// an ALIAS of a map, protobuf's `type weakFields WeakFields` with `WeakFields = map[int32]protoreflect.ProtoMessage`,
// comes here too: a same-package alias through visitMapType (definedAliasTypeExpr.go), another package's through
// emitDefinedOverAliasTarget. It takes the same marker as the map literal would: before, it took the
// underlying's Go text, whose package PATHS go2cs-gen read as namespaces (`io.fs.FileMode`, CS0234).
func (v *Visitor) emitDefinedMapType(keyGoType, valueGoType types.Type, identType types.Type, name string) {
	// A defined map type — `type Grades map[string]int` — emits the `[GoType("map[K, V]")]
	// partial struct` forward declaration whose Map template go2cs-gen implements (the
	// generator's attribute format is comma-separated `map[K, V]`, not Go's `map[K]V`). The
	// old stub emitted only a comment, leaving the type undeclared (CS0246).
	keyType := convertToCSTypeName(v.getAliasQualifiedTypeName(keyGoType, false))
	valueType := convertToCSTypeName(v.getAliasQualifiedTypeName(valueGoType, false))
	access := v.consumePendingTypeAccess()

	// A map type declared inside a function body (`type M map[int]bool`, maps_test.go) cannot be a
	// method-body statement in C#; hoist it to member level (see liftLocalTypeDecl). A package-level
	// declaration is unaffected — target is v.outputBuilder and finish() is a no-op.
	preLiftName := name
	name, target, finish := v.liftLocalTypeDecl(name, identType)

	// Key/value were resolved ABOVE, i.e. before this declaration's own hoist registered its
	// lifted name — so a SELF-referential local type (`type recursiveMap map[string]recursiveMap`,
	// gob's encoder_test.go) rendered the source name, which no longer exists at member level
	// (CS0246 in the generated map partial). Re-resolve through liftedTypeMap whenever a hoist
	// actually renamed the declaration; a package-level declaration never renames, so its
	// emission is unchanged.
	if name != preLiftName {
		if keyGoType != nil {
			if lifted, ok := v.liftedTypeMap[keyGoType]; ok {
				keyType = lifted
			}
		}

		if valueGoType != nil {
			if lifted, ok := v.liftedTypeMap[valueGoType]; ok {
				valueType = lifted
			}
		}
	}

	if !v.inFunction {
		target.WriteString(v.newline)
	}
	v.writePendingTypeDoc(target)

	// A generic defined map (`type Set[T comparable] map[T]void`) declares its type parameters and their
	// constraints, as the array and slice shells do: without them the shell is a non-generic struct over an
	// unbound T. A non-generic map renders "" for both, so its emission is unchanged.
	typeParams, constraints := v.getGenericDefinition(identType)

	// A lifted function-local type's Go name rides its accessibility record where one is written.
	localName, localNameRecord := v.recordedLocalName(identType, getSanitizedIdentifier(name))

	v.recordTypeAccessibility("struct", getSanitizedIdentifier(name), typeParams, access, localNameRecord)
	goTypeAttr, goTypeComment := goTypeMarker(fmt.Sprintf("map[%s, %s]", rootGoTypeDescriptor(keyType), rootGoTypeDescriptor(valueType)))
	// The map's own array lengths ride the wrapper as type-level descriptor cargo, each as a comment directly
	// before the declaration: the KEY's as keyDimsComment (`/*key[2]*/`), then the element's as the dims comment
	// (definedContainerDimsComment). go2cs-gen records both on the type (MemberMarkers.KeyDimsOf, DimsOf). Both are
	// "" for a map whose key and element reach no unnamed array.
	keyDims := keyDimsComment(definedContainerKeyDims(identType))

	v.writeString(target, "%s%s%s%s%spartial struct %s%s%s%s;", localName, goTypeAttr, keyDims, definedContainerDimsComment(identType), access, getSanitizedIdentifier(name), typeParams, goTypeComment, constraints)
	v.writePendingTypeComment(target, identType)
	target.WriteString(v.newline)
	finish()
}

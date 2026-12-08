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
	"strconv"
	"strings"
)

// Handles map types in context of a TypeSpec
func (v *Visitor) visitMapType(mapType *ast.MapType, identType types.Type, name string) {
	// A defined map type — `type Grades map[string]int` — emits the `[GoType("map[K, V]")]
	// partial struct` forward declaration whose Map template go2cs-gen implements (the
	// generator's attribute format is comma-separated `map[K, V]`, not Go's `map[K]V`). The
	// old stub emitted only a comment, leaving the type undeclared (CS0246).
	keyType := convertToCSTypeName(v.getAliasQualifiedTypeName(v.info.TypeOf(mapType.Key), false))
	valueType := convertToCSTypeName(v.getAliasQualifiedTypeName(v.info.TypeOf(mapType.Value), false))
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
		if keyGoType := v.info.TypeOf(mapType.Key); keyGoType != nil {
			if lifted, ok := v.liftedTypeMap[keyGoType]; ok {
				keyType = lifted
			}
		}

		if valueGoType := v.info.TypeOf(mapType.Value); valueGoType != nil {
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
	// The map's own array lengths ride the wrapper as type-level descriptor cargo: the element's as the dims
	// comment (definedContainerDimsComment) and the KEY's as `[GoMapKeyDims(...)]`, which has no comment
	// spelling on a declaration. Both are "" for a map whose key and element reach no unnamed array.
	keyDimsAttr := ""

	if keyDims := definedMapKeyDims(identType); len(keyDims) > 0 {
		rendered := make([]string, len(keyDims))

		for i, dim := range keyDims {
			rendered[i] = strconv.FormatInt(dim, 10)
		}

		keyDimsAttr = "[GoMapKeyDims(" + strings.Join(rendered, ", ") + ")] "
	}

	v.writeString(target, "%s%s%s%s%spartial struct %s%s%s%s;", localName, goTypeAttr, keyDimsAttr, definedContainerDimsComment(identType), access, getSanitizedIdentifier(name), typeParams, goTypeComment, constraints)
	v.writePendingTypeComment(target, identType)
	target.WriteString(v.newline)
	finish()
}

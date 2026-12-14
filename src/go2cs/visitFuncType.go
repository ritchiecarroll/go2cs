// visitFuncType.go - Gbtc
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

// Handles function types in context of a TypeSpec
func (v *Visitor) visitFuncType(funcType *ast.FuncType, identType types.Type, name string) {

	var resultsSignature, parameterSignature string

	resultsSignature, parameterSignature = v.convFuncType(funcType)

	// The type parameters of a generic defined function type — `type Seq[V any] func(yield
	// func(V) bool)` (Go 1.23 iter) — live on the NAMED type, not the *ast.FuncType's signature,
	// so the generic definition must come from identType (as the struct/array paths do). Deriving
	// it from the signature emitted a NON-generic delegate (`delegate void Seq(Func<V, bool>…)`)
	// whose V was undefined (CS0246) while uses correctly said `Seq<V>` (CS0308).
	typeParams, constraints := v.getGenericDefinition(identType)

	// A func type declared inside a function body is lifted to member level, as every other local type kind is
	// (liftLocalTypeDecl): C# declares no delegate in a method body. Its Go name rides [GoLocalName], so reflection
	// prints `main.aFunc`, not the lifted `main.grouped_aFunc`. A package-level declaration is unchanged.
	localName := v.localNameAttrFor(identType)
	name, target, finish := v.liftLocalTypeDecl(name, identType)

	// The delegate's access follows its Go name at package level (getGoAccess: a Δ-led name is exported), as its
	// [GoName] stamp does (localNameAttrFor); a lifted local delegate keeps its emitted name's.
	access := getAccess(name)

	if named, ok := identType.(*types.Named); ok && !v.inFunction {
		access = getGoAccess(named.Obj().Name())

		// An unexported func type an exported declaration names is publicized, as every other type kind is
		// (visitTypeSpec's pendingTypeAccess): a public member whose signature holds an internal delegate is
		// CS0050/CS0051. sort's tests: `func OrderedBy(less ...lessFunc)`, exported, over `type lessFunc func(…)`.
		if packagePublicizedTypes[named.Obj()] {
			access = "public"
		}
	}

	if len(constraints) > 0 {
		constraints = fmt.Sprintf("%s%s%s", constraints, v.newline, v.indent(v.indentLevel))
	}

	if !v.inFunction {
		target.WriteString(v.newline)
	}

	v.writePendingTypeDoc(target)
	v.writeString(target, "%s%s delegate %s %s%s(%s)%s;", localName, access, resultsSignature, name, typeParams, parameterSignature, constraints)
	target.WriteString(v.newline)
	finish()
}

// visitDefinedFuncType is visitFuncType for a defined type over a named func type: the delegate is declared from the
// defined type's underlying signature. PROTOTYPE (P4 scout).
func (v *Visitor) visitDefinedFuncType(sig *types.Signature, identType types.Type, name string) {
	parameterSignature, _ := v.generateParametersSignature(sig, false)
	resultsSignature := v.generateResultSignature(sig)
	typeParams, constraints := v.getGenericDefinition(identType)
	localName := v.localNameAttrFor(identType)
	name, target, finish := v.liftLocalTypeDecl(name, identType)
	access := getAccess(name)

	if named, ok := identType.(*types.Named); ok && !v.inFunction {
		access = getGoAccess(named.Obj().Name())

		if packagePublicizedTypes[named.Obj()] {
			access = "public"
		}
	}

	if len(constraints) > 0 {
		constraints = fmt.Sprintf("%s%s%s", constraints, v.newline, v.indent(v.indentLevel))
	}

	if !v.inFunction {
		target.WriteString(v.newline)
	}

	v.writePendingTypeDoc(target)
	v.writeString(target, "%s%s delegate %s %s%s(%s)%s;", localName, access, resultsSignature, name, typeParams, parameterSignature, constraints)
	target.WriteString(v.newline)
	finish()
}

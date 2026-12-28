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
	v.writeFuncTypeDelegate(func() (string, string) { return v.convFuncType(funcType) }, identType, name)
}

// visitDefinedFuncType handles a DEFINED type over a named func type: btree's `type ItemIterator ItemIteratorG[Item]`,
// `type Twice Doubler`, `type Stop context.CancelFunc`. It declares a delegate of its own over the underlying
// signature, substituted, exactly as the type written over the literal `func(item Item) bool` declares. Go converts
// between it and its base explicitly and assigns a func literal to either, and a C# delegate does both; the wrapper
// struct this shape used to take is neither callable nor a lambda target (CS0149, CS1660).
func (v *Visitor) visitDefinedFuncType(signature *types.Signature, identType types.Type, name string) {
	v.writeFuncTypeDelegate(func() (string, string) {
		resultsSignature := v.generateResultSignature(signature)
		parameterSignature, _ := v.generateParametersSignature(signature, false)

		return resultsSignature, parameterSignature
	}, identType, name)
}

// writeFuncTypeDelegate writes the delegate declaration of the func type name. renderSignature gives its C# results
// and parameters; it runs once the name is lifted, so a local type that mentions itself, `type step func(int) step`,
// finds its lifted name (CS0246 on `step` before), as a local struct does.
func (v *Visitor) writeFuncTypeDelegate(renderSignature func() (string, string), identType types.Type, name string) {
	// The type parameters of a generic defined function type — `type Seq[V any] func(yield
	// func(V) bool)` (Go 1.23 iter) — live on the NAMED type, not the *ast.FuncType's signature,
	// so the generic definition must come from identType (as the struct/array paths do). Deriving
	// it from the signature emitted a NON-generic delegate (`delegate void Seq(Func<V, bool>…)`)
	// whose V was undefined (CS0246) while uses correctly said `Seq<V>` (CS0308).
	typeParams, constraints := v.getGenericDefinition(identType)
	typeParams = v.liftedDeclTypeParams(identType, typeParams)

	// A func type declared inside a function body is lifted to member level, as every other local type kind is
	// (liftLocalTypeDecl): C# declares no delegate in a method body. Its Go name rides [GoLocalName], so reflection
	// prints `main.aFunc`, not the lifted `main.grouped_aFunc`. A package-level declaration is unchanged.
	localName := v.localNameAttrFor(identType) + v.goTypeArgsAttr(identType)
	name, target, finish := v.liftLocalTypeDecl(name, identType)
	resultsSignature, parameterSignature := renderSignature()

	// The delegate's access follows its Go name at package level (getGoAccess: a Δ-led name is exported), as its
	// [GoName] stamp does (localNameAttrFor). A lifted local delegate is internal, as every other lifted local type
	// is: its own name, `Run_next`, starts with its function's, and a public one over a local or unexported type is
	// CS0058/CS0059.
	access := getAccess(name)

	if v.inFunction {
		access = "internal"
	} else if named, ok := identType.(*types.Named); ok {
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

	// The result's array lengths are stated on the declaration, as a parameter's are: `type HashFunc func([]byte) [32]byte`.
	// A func value states them on its method, so without them here reflect saw two types under one name.
	resultDims := ""

	if signature, ok := identType.Underlying().(*types.Signature); ok {
		resultDims = returnSigDimsAttribute(signature)
	}

	v.writePendingTypeDoc(target)
	v.writeString(target, "%s%s%s%s delegate %s %s%s(%s)%s;", localName, v.delegateShapeAttr(identType), resultDims, access, resultsSignature, getSanitizedIdentifier(name), typeParams, parameterSignature, constraints)
	target.WriteString(v.newline)
	finish()
}

// visitIdent.go - Gbtc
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
	"strings"
)

// Handles identity types in context of a TypeSpec
func (v *Visitor) visitIdent(ident *ast.Ident, identType types.Type, name string, lifted bool) {
	// An ALIAS is no type of its own: `type DA A1`, with `type A1 = pair[int]`, is a defined type over
	// pair[int], through any number of alias hops. Unaliased, it takes the named-type wrapper below; left as
	// the alias it fell to the underlying's raw Go text (`struct{A int; B int}`), which is no C# type.
	resolvedIdentType := types.Unalias(v.getIdentType(ident))

	underlyingIdentType := resolvedIdentType.Underlying()

	// A defined type over a NAMED type whose underlying is a struct/array/etc. (`type winlibcall
	// libcall`) must wrap the NAMED type, not its underlying — emitting the raw underlying
	// (`struct{fn uintptr; …}`) produces invalid C#. Use the named type's name so go2cs-gen's
	// InheritedTypeTemplate wraps a real type. Numeric/basic underlyings keep the `num:`/basic form
	// (`type MyInt int` → `num:nint`), which is the visually-closer mapping.
	goTypeName := underlyingIdentType.String()

	if named, ok := resolvedIdentType.(*types.Named); ok {
		if _, isBasic := underlyingIdentType.(*types.Basic); !isBasic {
			goTypeName = v.getFullyQualifiedTypeName(named, false)
		}
	}

	// A defined type over a named POINTER type (`type P2 P`, with `type P *pair`) is itself a pointer type: its
	// underlying is `*pair`, it has no methods, and it is nil-able and reaches the pointee's fields. It takes the
	// named pointer's own form, a `[GoType("ж<pair>")] partial struct` over the underlying pointer (visitTypeSpec's
	// StarExpr arm), never a struct wrapping P's class, which had none of the pointer's nil handling, field access
	// or conversions (CS0019, CS1061, CS0030).
	_, definedOverNamedPointer := underlyingIdentType.(*types.Pointer)

	if definedOverNamedPointer {
		goTypeName = v.getFullyQualifiedTypeName(underlyingIdentType, false)
	}

	csTypeName := convertToCSTypeName(goTypeName)

	var target *strings.Builder
	var preLiftIndentLevel int

	// Intra-function type declarations are not allowed in C#
	if lifted {
		if v.inFunction {
			target = &strings.Builder{}

			if !strings.HasPrefix(name, v.currentFuncName+"_") {
				name = fmt.Sprintf("%s_%s", v.currentFuncName, name)
			}

			preLiftIndentLevel = v.indentLevel
			v.indentLevel = 0
		}

		name = v.getUniqueLiftedTypeName(name)

		// `type num int` in a generic function binds the function's parameters, as every local defined type does
		// (localTypeUsedTypeParams); the declaration below writes the same list.
		v.liftedTypeMap[identType] = name + v.liftedDeclTypeParams(identType, "")
	}

	if target == nil {
		target = v.outputBuilder
	}

	if !v.inFunction {
		target.WriteString(v.newline)
	}
	v.writePendingTypeDoc(target)

	// A lifted function-local type's Go name rides its accessibility record where one is written.
	localName, localNameRecord := v.recordedLocalName(identType, getSanitizedIdentifier(name))
	definition := rootGoTypeDescriptor(csTypeName)

	// A defined type over a defined unsafe.Pointer type (`type Pointer2 Pointer`, with `type Pointer
	// unsafe.Pointer`) is the same kind of type as its base and takes its base's descriptor, the alias-free
	// `unsafe_package.Pointer` the SelectorExpr arm writes (visitTypeSpec). The generated `<X>.g.cs` reads
	// the descriptor without the file's `using` aliases, so `@unsafe.Pointer` does not resolve there
	// (CS0246), and the `num:` form gives a pointer the arithmetic set. Guarded by
	// NamedUnsafePointerAtomicAlias.
	if basic, ok := underlyingIdentType.(*types.Basic); ok && basic.Kind() == types.UnsafePointer {
		definition = rootGoTypeDescriptor("unsafe_package.Pointer")
	} else if isNumericType(underlyingIdentType) {
		definition = "num:" + definition
	}

	goTypeAttr, goTypeComment := goTypeMarker(definition)
	v.writeString(target, "%s%s%s", localName, v.twinValueAttribute(identType), goTypeAttr)

	// Consume any pending publicized-type access modifier (an unexported type used as an
	// exported field — CS0051/CS0052).
	access := v.consumePendingTypeAccess()

	if strings.HasPrefix(name, PointerPrefix) || definedOverNamedPointer {
		// Handle pointer types
		typeParams, constraints := v.namedPointerGenericDefinition(identType)
		v.recordTypeAccessibility("struct", getSanitizedIdentifier(name), typeParams, access, localNameRecord+v.goTypeArgsAttr(identType)+v.definedShapeAttr(identType))
		v.writeString(target, "%s%spartial struct %s%s%s%s;", overNamedDimsComment(identType), access, getSanitizedIdentifier(name), typeParams, goTypeComment, constraints)
		usesUnsafeCode = true
	} else {
		// A defined type over a struct that carries fixed-size ARRAY fields inherits the by-value
		// copy problem those fields cause (see wrapperValueCloneAttr): syscall's
		// `type IpMaskString IpAddressString` wraps a `[16]byte`, and `IpAddrString`'s own clone
		// needs a strongly-typed `Clone()` on it. The stamp rides the accessibility record where one
		// is written, so the declaration here reads as the bare `[GoType]` wrapper it is.
		//
		// A GENERIC defined type (`type ID[T any] int`) declares its type parameters and constraints, as
		// the array and map shells do; without them the declaration is a non-generic struct over the uses'
		// `ID<T>` (CS0308).
		typeParams, constraints := v.getGenericDefinition(identType)
		typeParams = v.liftedDeclTypeParams(identType, typeParams)
		inlineAttrs := v.recordTypeAccessibility("struct", getSanitizedIdentifier(name), typeParams, access, localNameRecord+v.definedShapeAttr(identType)+wrapperValueCloneAttr(identType)+v.tiedPromotionAttrs(identType))

		v.writeString(target, "%s%s%spartial struct %s%s%s%s;", inlineAttrs, overNamedDimsComment(identType), access, getSanitizedIdentifier(name), typeParams, goTypeComment, constraints)
	}

	v.writePendingTypeComment(target, identType)
	target.WriteString(v.newline)

	if lifted && v.inFunction {
		if v.currentFuncPrefix.Len() > 0 {
			v.currentFuncPrefix.WriteString(v.newline)
		}

		v.currentFuncPrefix.WriteString(target.String())
		v.indentLevel = preLiftIndentLevel
	}
}

func isNumericType(typ types.Type) bool {
	if typ, ok := typ.(*types.Basic); ok && typ != nil {
		kind := typ.Kind()

		return kind == types.Int || kind == types.Int8 || kind == types.Int16 || kind == types.Int32 || kind == types.Int64 ||
			kind == types.Uint || kind == types.Uint8 || kind == types.Uint16 || kind == types.Uint32 || kind == types.Uint64 ||
			kind == types.Float32 || kind == types.Float64 || kind == types.Complex64 || kind == types.Complex128 ||
			kind == types.Uintptr || kind == types.UnsafePointer
	}

	return false
}

// localTypeUsedTypeParams returns the names of the ENCLOSING function's type parameters that a
// lifted type binds, in the function's own declaration order. A function-local NAMED type of a
// generic function binds them ALL, as Go names it with every type argument and makes each
// instantiation a type of its own (ruled 2026-12-18); an anonymous type binds the ones it
// references, a local named type among them included. A local type of a function without type
// parameters binds none and lifts exactly as it always has (the 2026-08-23 scoping directive kept
// those byte-identical, and still does).
//
// Go's rule is what makes the "used" set well-defined: a local type may reference the enclosing
// function's type parameters and nothing else generic, so walking the type's own structure for
// *types.TypeParam objects owned by that function finds exactly the set the lifted declaration must
// bind.
func (v *Visitor) localTypeUsedTypeParams(t types.Type) []string {
	// The enclosing function's parameters, in declaration order — the order the lifted struct must
	// bind them in, since a use site renders arguments positionally.
	enclosing := v.enclosingFuncTypeParamNames()

	if len(enclosing) == 0 {
		return nil
	}

	declared := map[*types.TypeParam]bool{}

	used := map[string]bool{}

	var mentioned []string
	var walk func(types.Type, int)

	walk = func(current types.Type, depth int) {
		// Depth-bounded: a recursive local type (`type node struct { next *node }`) would other-
		// wise walk forever, and no type parameter hides deeper than a handful of levels.
		if current == nil || depth > 8 {
			return
		}

		switch shape := current.(type) {
		case *types.TypeParam:
			// A generic local type declares this one itself (`type box[K any] struct{ k K }`).
			if declared[shape] {
				return
			}

			// An ERASED parameter is not in the emitted generic parameter list: it renders as its pointer type, so a
			// local type over it binds what that pointer type mentions (`struct{ p P }` under `[P *T, T any]` binds
			// T, under `[P *cell]` nothing).
			if pointer, erased := v.typeParamErased(shape); erased {
				walk(pointer, depth+1)
				return
			}

			if name := shape.Obj().Name(); !used[name] {
				used[name] = true
				mentioned = append(mentioned, name)
			}
		case *types.Struct:
			for i := 0; i < shape.NumFields(); i++ {
				walk(shape.Field(i).Type(), depth+1)
			}
		case *types.Slice:
			walk(shape.Elem(), depth+1)
		case *types.Array:
			walk(shape.Elem(), depth+1)
		case *types.Pointer:
			walk(shape.Elem(), depth+1)
		case *types.Map:
			walk(shape.Key(), depth+1)
			walk(shape.Elem(), depth+1)
		case *types.Chan:
			walk(shape.Elem(), depth+1)
		case *types.Signature:
			if params := shape.Params(); params != nil {
				for i := 0; i < params.Len(); i++ {
					walk(params.At(i).Type(), depth+1)
				}
			}

			if results := shape.Results(); results != nil {
				for i := 0; i < results.Len(); i++ {
					walk(results.At(i).Type(), depth+1)
				}
			}
		case *types.Named:
			for i := 0; i < shape.TypeArgs().Len(); i++ {
				walk(shape.TypeArgs().At(i), depth+1)
			}

			// A FUNCTION-LOCAL named type binds every parameter of the function it is declared in, as Go names it
			// (`main.plain[int,string]` for `type plain struct{ n int }` in `func f[K comparable, V any]`): each
			// instantiation is a type of its own, so two lifts that bound only the parameters the type uses were one
			// C# type where Go has two. An erased parameter binds what its pointer type mentions.
			if functionLocalNamed(shape) {
				for _, typeParam := range localTypeEnclosingParams(shape.Origin()) {
					walk(typeParam, depth+1)
				}

				if shape.Origin() == shape {
					for i := range shape.TypeParams().Len() {
						declared[shape.TypeParams().At(i)] = true
					}
				}
			}

			walk(shape.Underlying(), depth+1)
		case *types.Alias:
			walk(shape.Rhs(), depth+1)
		}
	}

	walk(t, 0)

	if len(used) == 0 {
		return nil
	}

	// An anonymous struct's lift is shared by every function that writes the same text, whose parameters can stand in
	// another order (`[K, V any]` and `[V, K any]` over `struct{ A K; B V }`). A use names the arguments by position, so
	// the order is the one in which the struct itself mentions them.
	if _, anonymous := types.Unalias(t).(*types.Struct); anonymous {
		return mentioned
	}

	var ordered []string

	for _, name := range enclosing {
		if used[name] {
			ordered = append(ordered, name)
		}
	}

	return ordered
}

// enclosingFuncTypeParamNames is the type parameters in scope in the function being converted, in declaration order:
// a generic function's own, or a METHOD's receiver parameters as the receiver spells them (`func (o *OM[A, B])`
// binds A and B), which the converted method declares as its own (`Items<A, B>(this ж<OM<A, B>> Ꮡo)`). Read off
// the AST's own type-parameter list, a method had none, so a local type or anonymous struct over the receiver's
// parameters was lifted binding nothing (`Count_entry`, CS0246 on its `K`).
func (v *Visitor) enclosingFuncTypeParamNames() []string {
	typeParams := v.enclosingFuncTypeParams()
	names := make([]string, 0, len(typeParams))

	for _, typeParam := range typeParams {
		names = append(names, typeParam.Obj().Name())
	}

	return names
}

// enclosingFuncTypeParams is enclosingFuncTypeParamNames as the parameters themselves.
func (v *Visitor) enclosingFuncTypeParams() []*types.TypeParam {
	if v.currentFuncDecl == nil || v.currentFuncDecl.Name == nil {
		return nil
	}

	fn, ok := v.info.Defs[v.currentFuncDecl.Name].(*types.Func)

	if !ok {
		return nil
	}

	signature, ok := fn.Type().(*types.Signature)

	if !ok {
		return nil
	}

	typeParams := signature.TypeParams()

	if typeParams.Len() == 0 {
		typeParams = signature.RecvTypeParams()
	}

	params := make([]*types.TypeParam, 0, typeParams.Len())

	for i := range typeParams.Len() {
		params = append(params, typeParams.At(i))
	}

	return params
}

// liftedTypeParamList renders a lifted local type's type-parameter list, or the empty string when
// it binds none — the shape that keeps every non-generic lift byte-identical.
func liftedTypeParamList(params []string) string {
	if len(params) == 0 {
		return ""
	}

	return "<" + strings.Join(params, ", ") + ">"
}

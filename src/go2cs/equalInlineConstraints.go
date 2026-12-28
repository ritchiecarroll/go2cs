// equalInlineConstraints.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

// A constraint written in place lifts to a C# interface of its declaration's own: `type Acc[T interface{ Add(T) T }]`
// to `Acc_T<T>`, `func sum[T interface{ Add(T) T }]` to `sum_T<T>`. In Go the two constraints are one type, so a method
// of Acc calls sum with its own T. C# checks `T : sum_T<T>` by name and refuses it (CS0314), as it refuses a call from
// one such function to another. arrow-go writes a generic struct and its functions in this way.
//
// So equal constraints of one package have one lift, that of the first declaration, and it is public where the lift of
// one of them has to be. Equal means identical once each captured parameter is read as its place among the captured
// ones. A test file's constraint shares none with a production file's, whose lift is in another assembly.

// equalInlineConstraints maps an inline constraint to the equal one whose lift it takes, equalInlineConstraintMembers
// that one to all of them, and equalInlineConstraintPackages holds the packages these were collected for.
// equalInlineConstraintOwners is the first map for the key of a generic type's parameter (constraintLiftKey), which its
// methods find the lift by.
var (
	equalInlineConstraints        = map[*types.Interface]*types.Interface{}
	equalInlineConstraintMembers  = map[*types.Interface][]*types.Interface{}
	equalInlineConstraintPackages = map[*types.Package]bool{}
	equalInlineConstraintOwners   = map[string]*types.Interface{}
)

// collectEqualInlineConstraints finds pkg's equal inline constraints. The shape-witness selection runs it first, since
// the selection names the lifts before any file is visited.
func collectEqualInlineConstraints(pkg *packages.Package) {
	if pkg.TypesInfo == nil || equalInlineConstraintPackages[pkg.Types] {
		return
	}

	equalInlineConstraintPackages[pkg.Types] = true

	type class struct {
		form  types.Type
		test  bool
		first *types.Interface
	}

	var classes []class
	var places []*types.TypeParam

	add := func(typeParams *ast.FieldList, owner *types.Named, test bool) {
		if typeParams == nil {
			return
		}

		index := 0

		for _, field := range typeParams.List {
			at := index
			index += len(field.Names)
			interfaceType, ok := ast.Unparen(field.Type).(*ast.InterfaceType)

			if !ok {
				continue
			}

			iface, ok := pkg.TypesInfo.TypeOf(interfaceType).(*types.Interface)

			if !ok || iface.NumMethods() == 0 {
				continue
			}

			captured := mentionedTypeParams(iface)

			for len(places) < len(captured) {
				places = append(places, types.NewTypeParam(types.NewTypeName(token.NoPos, nil, "T", nil), types.NewInterfaceType(nil, nil).Complete()))
			}

			mapping := make(map[*types.TypeParam]types.Type, len(captured))

			for i, param := range captured {
				mapping[param] = places[i]
			}

			form := substituteTypeParams(iface, mapping)

			i := slices.IndexFunc(classes, func(c class) bool {
				return c.test == test && types.Identical(c.form, form) && sameEmbeds(c.form, form)
			})

			if i < 0 {
				classes = append(classes, class{form, test, iface})
				continue
			}

			first := classes[i].first
			equalInlineConstraints[iface] = first

			for ; owner != nil && at < index; at++ {
				equalInlineConstraintOwners[constraintLiftKey(owner, at)] = first
			}

			if equalInlineConstraintMembers[first] == nil {
				equalInlineConstraintMembers[first] = []*types.Interface{first}
			}

			equalInlineConstraintMembers[first] = append(equalInlineConstraintMembers[first], iface)
		}
	}

	for _, file := range pkg.Syntax {
		test := pkg.Fset != nil && strings.HasSuffix(pkg.Fset.Position(file.Package).Filename, "_test.go")

		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				add(decl.Type.TypeParams, nil, test)
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					if typeSpec, ok := spec.(*ast.TypeSpec); ok {
						var owner *types.Named

						if typeName, ok := pkg.TypesInfo.Defs[typeSpec.Name].(*types.TypeName); ok {
							owner, _ = typeName.Type().(*types.Named)
						}

						add(typeSpec.TypeParams, owner, test)
					}
				}
			}
		}
	}
}

// resetEqualInlineConstraints clears the state above (resetPackageState).
func resetEqualInlineConstraints() {
	equalInlineConstraints = map[*types.Interface]*types.Interface{}
	equalInlineConstraintMembers = map[*types.Interface][]*types.Interface{}
	equalInlineConstraintPackages = map[*types.Package]bool{}
	equalInlineConstraintOwners = map[string]*types.Interface{}
}

// equalInlineConstraintIsPublic reports whether the lift of t, an inline constraint, is public for an equal constraint
// that takes it.
func equalInlineConstraintIsPublic(t types.Type) bool {
	iface, ok := t.(*types.Interface)

	return ok && slices.ContainsFunc(equalInlineConstraintMembers[iface], func(member *types.Interface) bool {
		return sharedAnonTypeIsPublic(member) || isPublicizedLiftedType(member)
	})
}

// inlineConstraintLifted is the inline constraint whose lift stands for iface: iface, or the equal one that is lifted.
func inlineConstraintLifted(iface *types.Interface) *types.Interface {
	if lifted, ok := equalInlineConstraints[iface]; ok {
		return lifted
	}

	return iface
}

// equalInlineConstraintLift is the name of the lift iface shares with an equal constraint, or the deferred marker of one
// that no file has lifted yet. ok is false for a constraint that has a lift of its own.
func equalInlineConstraintLift(iface *types.Interface) (name string, ok bool) {
	lifted, ok := equalInlineConstraints[iface]

	if !ok {
		return "", false
	}

	if name = lookupConstraintLift(inlineConstraintKey(lifted)); name == "" {
		name = dynamicTypeMarker(inlineConstraintKey(lifted))
	}

	return name, true
}

// inlineConstraintLiftArgs is the type parameters of iface in the order the lift of lifted, which is iface or a constraint
// equal to it, declares them: `[A any, B interface{ From(A) B }]` and `[B interface{ From(A) B }, A any]` are equal, and
// the lift of the first is `Conv_B<A, B>`.
func inlineConstraintLiftArgs(iface, lifted *types.Interface) []*types.TypeParam {
	args := liftCapturedTypeParams(iface)

	if iface == lifted {
		return args
	}

	mentioned, places := mentionedTypeParams(iface), mentionedTypeParams(lifted)

	if len(mentioned) != len(places) {
		return args
	}

	for i, param := range liftCapturedTypeParams(lifted) {
		args[i] = mentioned[slices.Index(places, param)]
	}

	return args
}

// publishedInlineConstraintLifted is the constraint of another package that the lift published for typeParam (decl) was
// written for. The lift is named after its declaration, so it is typeParam's own unless the name is that of another
// declaration the package published it for.
func publishedInlineConstraintLifted(typeParam *types.TypeParam, decl inlineConstraintDecl, lifts map[inlineConstraintDecl]string) *types.Interface {
	own, _ := types.Unalias(typeParam.Constraint()).(*types.Interface)
	name := lifts[decl]

	named := func(owner string, param *types.TypeParam) bool {
		return strings.TrimPrefix(getSanitizedIdentifier(owner), "@")+"_"+param.Obj().Name() == name ||
			strings.TrimPrefix(getSanitizedFunctionName(owner), "@")+"_"+param.Obj().Name() == name
	}

	if own == nil || name == "" || named(decl.owner, typeParam) {
		return own
	}

	for other, lift := range lifts {
		if lift != name || other == decl {
			continue
		}

		if param := declaredTypeParam(typeParam.Obj().Pkg(), other); param != nil && named(other.owner, param) {
			if iface, ok := types.Unalias(param.Constraint()).(*types.Interface); ok {
				return iface
			}
		}
	}

	return own
}

// declaredTypeParam is the type parameter decl names in pkg, or nil.
func declaredTypeParam(pkg *types.Package, decl inlineConstraintDecl) *types.TypeParam {
	var params *types.TypeParamList

	switch obj := pkg.Scope().Lookup(decl.owner).(type) {
	case *types.TypeName:
		if named, ok := obj.Type().(*types.Named); ok {
			params = named.TypeParams()
		}
	case *types.Func:
		params = obj.Signature().TypeParams()
	}

	if decl.index >= params.Len() {
		return nil
	}

	return params.At(decl.index)
}

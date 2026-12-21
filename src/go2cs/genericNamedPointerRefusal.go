// genericNamedPointerRefusal.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The refusal BY NAME of a GENERIC named pointer type (`type G[T any] *T`) and of a defined type over an
// instantiation of one (`type G2 G[pair]`). A named pointer emits as a `[GoType("ж<T>")] partial struct` that
// go2cs-gen implements over the box, and that declaration takes no type parameters: `G<pair>` named a class of
// arity 0 (CS0308), so the package did not compile. A non-generic named pointer, and a defined type over one in
// the same package or another (`type P2 P`, `type B lib.P`), convert; the generic remainder is disclosed in
// docs/KnownIssues.md and refused here rather than written to fail at the C# build.

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/packages"
)

// genericNamedPointerSite is one refused declaration.
type genericNamedPointerSite struct {
	position token.Position
	text     string
}

// genericNamedPointerRefusal is the error refuseGenericNamedPointers returns: one canonical diagnostic per declaration.
type genericNamedPointerRefusal struct {
	pkgPath string
	sites   []genericNamedPointerSite
}

func (refusal *genericNamedPointerRefusal) Error() string {
	return fmt.Sprintf("package %s declares a generic named pointer type, or a type over one, which go2cs does not convert (%d declaration(s)); see the %s diagnostics",
		refusal.pkgPath, len(refusal.sites), diagnosticGenericNamedPointerRefused)
}

// report prints each refused declaration as a canonical diagnostic.
func (refusal *genericNamedPointerRefusal) report() {
	for _, site := range refusal.sites {
		reportDiagnostic(site.position.String(), diagnosticGenericNamedPointerRefused, site.text)
	}
}

// refuseGenericNamedPointers finds every type declaration of the package, at package level or in a function body,
// that declares a generic named pointer type or a defined type over an instantiated one, or, in a generic function's
// body, a pointer type over that function's type parameters (`type pt *T`), which lifts as a generic named pointer
// would. It returns nil when there is none.
func refuseGenericNamedPointers(pkg *packages.Package) *genericNamedPointerRefusal {
	if pkg.Types == nil || pkg.TypesInfo == nil {
		return nil
	}

	info := pkg.TypesInfo
	refusal := &genericNamedPointerRefusal{pkgPath: pkg.PkgPath}

	for _, file := range pkg.Syntax {
		for _, decl := range file.Decls {
			// The enclosing function's signature, for a pointer type declared in a generic function's body.
			var enclosing *types.Signature

			if funcDecl, ok := decl.(*ast.FuncDecl); ok {
				if fn, ok := info.Defs[funcDecl.Name].(*types.Func); ok {
					enclosing, _ = fn.Type().(*types.Signature)
				}
			}

			refusal.inspect(pkg, decl, enclosing)
		}
	}

	if len(refusal.sites) == 0 {
		return nil
	}

	return refusal
}

// inspect appends a site for each refused type declaration inside decl, whose enclosing function's signature is
// enclosing (nil for a declaration outside any function).
func (refusal *genericNamedPointerRefusal) inspect(pkg *packages.Package, decl ast.Decl, enclosing *types.Signature) {
	info := pkg.TypesInfo

	ast.Inspect(decl, func(node ast.Node) bool {
		typeSpec, ok := node.(*ast.TypeSpec)

		if !ok || typeSpec.Assign.IsValid() {
			return true
		}

		named, ok := info.Defs[typeSpec.Name].Type().(*types.Named)

		if !ok {
			return true
		}

		if _, isPointer := named.Underlying().(*types.Pointer); !isPointer {
			return true
		}

		var text string

		if named.TypeParams().Len() > 0 {
			text = fmt.Sprintf("type %s is a generic named pointer type, which go2cs does not convert: its pointer struct takes no type parameters; "+
				"declare the pointer type for each type argument the package uses (`type %sInt *int`), or use the pointer type `*T` directly (docs/KnownIssues.md#generic-named-pointer-refused)",
				typeSpec.Name.Name, typeSpec.Name.Name)
		} else if base, ok := types.Unalias(info.TypeOf(typeSpec.Type)).(*types.Named); ok && base.TypeArgs().Len() > 0 {
			text = fmt.Sprintf("type %s is defined over %s, an instantiation of a generic named pointer type, which go2cs does not convert; "+
				"define it over the pointer type it names (`type %s %s`; docs/KnownIssues.md#generic-named-pointer-refused)",
				typeSpec.Name.Name, types.TypeString(base, types.RelativeTo(pkg.Types)), typeSpec.Name.Name, types.TypeString(named.Underlying(), types.RelativeTo(pkg.Types)))
		} else if typeParam := boundTypeParamOf(named.Underlying(), enclosing); typeParam != nil {
			text = fmt.Sprintf("type %s is declared in a generic function and its pointer type names the function's type parameter %s, which go2cs does not convert: "+
				"a function-local type lifts with the function's type parameters, and its pointer type takes none; use the pointer type `%s` directly (docs/KnownIssues.md#generic-named-pointer-refused)",
				typeSpec.Name.Name, typeParam.Obj().Name(), types.TypeString(named.Underlying(), types.RelativeTo(pkg.Types)))
		} else {
			return true
		}

		refusal.sites = append(refusal.sites, genericNamedPointerSite{position: pkg.Fset.Position(typeSpec.Name.Pos()), text: text})

		return true
	})
}

// boundTypeParamOf returns the first type parameter of the generic function whose signature is enclosing that t
// names and the emitted function still binds, or nil. A type parameter the function ERASES (its constraint a single
// pointer term, `[P *cell]`) renders as its pointer type, so it binds what that pointer names instead: `*P` under
// `[P *cell]` names nothing, under `[P *T, T any]` it names T.
func boundTypeParamOf(t types.Type, enclosing *types.Signature) *types.TypeParam {
	if enclosing == nil {
		return nil
	}

	ownErased := map[*types.TypeParam]*types.Pointer{}

	for i := range enclosing.TypeParams().Len() {
		typeParam := enclosing.TypeParams().At(i)

		if pointer, erased := pointerCoreConstraint(typeParam); erased {
			ownErased[typeParam] = pointer
		}
	}

	var found *types.TypeParam

	// Each type is walked once, so the walk ends on a type that names itself through a local named type
	// (`type node struct{ next *node; v T }`), however deep its nesting.
	seen := map[types.Type]bool{}

	var walk func(types.Type)

	walk = func(current types.Type) {
		if found != nil || current == nil || seen[current] {
			return
		}

		seen[current] = true

		switch shape := current.(type) {
		case *types.TypeParam:
			if pointer, erased := ownErased[shape]; erased {
				walk(pointer)
				return
			}

			found = shape
		case *types.Pointer:
			walk(shape.Elem())
		case *types.Slice:
			walk(shape.Elem())
		case *types.Array:
			walk(shape.Elem())
		case *types.Map:
			walk(shape.Key())
			walk(shape.Elem())
		case *types.Chan:
			walk(shape.Elem())
		case *types.Struct:
			for i := range shape.NumFields() {
				walk(shape.Field(i).Type())
			}
		case *types.Signature:
			for i := range shape.Params().Len() {
				walk(shape.Params().At(i).Type())
			}

			for i := range shape.Results().Len() {
				walk(shape.Results().At(i).Type())
			}
		case *types.Named:
			for i := range shape.TypeArgs().Len() {
				walk(shape.TypeArgs().At(i))
			}

			// A type declared in the same function body lifts binding what IT names (`type np *node` over a local
			// `type node struct{ v T }` names T); a package-level type binds nothing of the function's.
			if object := shape.Obj(); object.Pkg() != nil && object.Parent() != nil && object.Parent() != object.Pkg().Scope() {
				walk(shape.Underlying())
			}
		case *types.Alias:
			walk(shape.Rhs())
		}
	}

	walk(t)

	return found
}

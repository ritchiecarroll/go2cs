// hiddenSystemNames.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

// packageHiddenSystemNames maps the C# framework type names the package being converted hides to the
// type-parameter counts it hides them at; set by resetPackageState. The converter writes the delegate a func
// type becomes (`Action`, `Func<…>`) and a frame's `catch (Exception …)` by their short names, as C# code
// does, and a Go type of the same name and type-parameter count is what C# finds first inside the package's
// class. See systemTypeName.
var packageHiddenSystemNames map[string][]int

// systemNamespaceName is the namespace's own name: a Go type called System hides it in turn.
const systemNamespaceName = "System"

// hiddenSystemNames collects packageHiddenSystemNames for pkg: the types and aliases of its package scope
// (with those of the package an external test package tests), the exported ones a dot import brings in, the
// name each import gives a file, and every type parameter. An import's name hides the framework type only in
// its own file, and a type parameter only inside its own declaration; naming the framework type in full
// elsewhere in that package is no more than longer. A type declared inside a function is lifted under that
// function's name and hides nothing.
func hiddenSystemNames(pkg *packages.Package) map[string][]int {
	hidden := map[string][]int{}

	hide := func(name string, arity int) {
		if (name == systemNamespaceName || systemCollidingTypeNames.Contains(name)) && !slices.Contains(hidden[name], arity) {
			hidden[name] = append(hidden[name], arity)
		}
	}

	add := func(object types.Object) {
		typeName, isType := object.(*types.TypeName)

		if !isType {
			return
		}

		arity := 0

		switch declared := typeName.Type().(type) {
		case *types.Named:
			if !typeName.IsAlias() {
				arity = declared.TypeParams().Len()
			}
		case *types.Alias:
			// The one alias that needs no care: `type Action = func()` is emitted as a global using of
			// System.Action, so the short name still names the delegate.
			if signature, isFunc := declared.Rhs().(*types.Signature); isFunc && typeName.Name() == "Action" &&
				signature.Params().Len() == 0 && signature.Results().Len() == 0 {
				return
			}
		}

		hide(typeName.Name(), arity)
	}

	for _, scope := range packageInfoTypeScopes(pkg.Types) {
		for _, name := range scope.Names() {
			add(scope.Lookup(name))
		}
	}

	for _, file := range pkg.Syntax {
		for _, spec := range file.Imports {
			imported := pkg.Imports[strings.Trim(spec.Path.Value, "\"`")]

			if imported == nil || imported.Types == nil {
				continue
			}

			switch {
			case spec.Name == nil:
				// The file names the package by a C# using alias, `using Action = …Action_package;`.
				hide(imported.Types.Name(), 0)
			case spec.Name.Name != ".":
				hide(spec.Name.Name, 0)
			default:
				scope := imported.Types.Scope()

				for _, name := range scope.Names() {
					if object := scope.Lookup(name); object.Exported() {
						add(object)
					}
				}
			}
		}
	}

	if pkg.TypesInfo != nil {
		for _, object := range pkg.TypesInfo.Defs {
			if object == nil {
				continue
			}

			if _, isTypeParam := object.Type().(*types.TypeParam); isTypeParam {
				add(object)
			}
		}
	}

	return hidden
}

// systemTypeName is how the converted code names a type of the System namespace that takes arity type
// parameters: by its short name, or in full (`System.Action`) in a package that has a type C# would find in
// its place.
func systemTypeName(name string, arity int) string {
	if !slices.Contains(packageHiddenSystemNames[name], arity) {
		return name
	}

	return systemNamespace() + name
}

// numericsConstraint is a type-parameter constraint of System.Numerics (`IAdditionOperators<T, T, T>`), named in
// full where the package hides the interface.
func numericsConstraint(constraint string) string {
	name, arguments, _ := strings.Cut(constraint, "<")

	if !slices.Contains(packageHiddenSystemNames[name], strings.Count(arguments, ",")+1) {
		return constraint
	}

	return systemNamespace() + "Numerics." + constraint
}

// systemNamespace is the System namespace as a qualifier, rooted where a Go type called System hides it.
func systemNamespace() string {
	if slices.Contains(packageHiddenSystemNames[systemNamespaceName], 0) {
		return "global::" + systemNamespaceName + "."
	}

	return systemNamespaceName + "."
}

// delegateTypeName is the name, without type arguments, of the C# delegate a func type with arity type
// arguments is written as: `Action` or `Func`, plain or of the variadic FAMILY (`Actionꓸꓸꓸ`, family ==
// EllipsisOperator). rootNested asks for the spelling that resolves at COMPILATION scope, outside
// `namespace go` (see renderCSFullTypeName), where the two root in DIFFERENT namespaces: the plain ones are
// the framework's, in System, and the variadic family is golib's, in the root namespace.
func delegateTypeName(rootNested bool, name, family string, arity int) string {
	if family == EllipsisOperator {
		if rootNested {
			return RootNamespace + "." + name + family
		}

		return name + family
	}

	// System's delegates end at sixteen parameters, and golib declares the longer ones in the root namespace.
	limit := 16

	if name == "Func" {
		limit++
	}

	switch {
	case arity > limit && rootNested:
		return RootNamespace + "." + name
	case arity > limit:
		return name
	case rootNested:
		return systemNamespace() + name
	}

	return systemTypeName(name, arity)
}

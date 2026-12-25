// predeclaredShadows.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
)

// Go lets a declaration take a predeclared name: `func pick[string any](s string) string` returns its own type
// parameter, and `nil := "s"` declares a variable. Two of those the emission cannot spell:
//
//   - a TYPE PARAMETER named like anything predeclared. A type name is rendered from its text, so `string` was the
//     Go string, and `any`, `int` or `len` rendered as nothing at all (CS1031). One named like a C# keyword is no better
//     off, `func conv[in, out any]`: its declaration is written from the name (CS1031, CS1960), and the '@' a variable
//     of that name takes does not survive go2cs-gen, which spells a type's parameters from symbols (typeParamNameTaken);
//   - a function-level `nil`. golib's nil is a member C# finds by its simple name, so a local of that name hides it for
//     the whole block, a use above the declaration included (CS0841); and rules throughout the converter read an
//     identifier spelled `nil` as the zero value, so `switch nil := x.(type)` wrote `case nint default:` (CS1003). A
//     local TYPE named nil keeps its name: it is lifted under a name of its own, and %T and reflect print it.
//
// Each takes the Δ prefix of any other rename, `Δstring` or `Δnil`, where the file is parsed and before go/types runs,
// as a blank type parameter takes its name (blankTypeParams.go). Every later pass then sees an ordinary name. The
// parser has already resolved each identifier within its function, so a rename reaches its own uses and no others.

// typeParamNameTaken reports whether a type parameter cannot keep this name in C#: Go predeclares it, C# has it as a keyword
// anywhere or where a type stands (csReservedTypeNames), or golib has taken it (`slice`, reserved).
func typeParamNameTaken(name string) bool {
	return types.Universe.Lookup(name) != nil || keywords.Contains(name) || csReservedTypeNames.Contains(name) || reserved.Contains(name)
}

// namePredeclaredShadows renames each type parameter whose name is taken (typeParamNameTaken), and each function-level
// declaration named nil, with their uses. filename is the file's own, whose directory holds the package's other files.
func namePredeclaredShadows(file *ast.File, filename string) {
	shadows := map[*ast.Object]bool{}
	typeParams := map[*ast.Object]bool{}

	markTypeParams := func(idents []*ast.Ident) {
		for _, ident := range idents {
			if ident != nil && ident.Obj != nil && typeParamNameTaken(ident.Name) {
				shadows[ident.Obj] = true
				typeParams[ident.Obj] = true
			}
		}
	}

	members := map[*ast.Object]bool{}
	literalKeys := map[*ast.Ident]bool{}

	// The identifiers to rename that the parser gives no object: a receiver's type parameters and their uses.
	shadowed := map[*ast.Ident]bool{}

	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncDecl:
			if n.Recv != nil && len(n.Recv.List) == 1 {
				receiverUses(file, n, shadowed)
			}

			markTypeParams(fieldListIdents(n.Type.TypeParams))
		case *ast.TypeSpec:
			markTypeParams(fieldListIdents(n.TypeParams))
		case *ast.StructType:
			for _, ident := range fieldListIdents(n.Fields) {
				members[ident.Obj] = true
			}
		case *ast.InterfaceType:
			for _, ident := range fieldListIdents(n.Methods) {
				members[ident.Obj] = true
			}
		case *ast.KeyValueExpr:
			if key, isIdent := n.Key.(*ast.Ident); isIdent {
				literalKeys[key] = true
			}
		}

		return true
	})

	// A package-level nil keeps its name: another file's use of it is not resolved here.
	nilKeys := false

	ast.Inspect(file, func(node ast.Node) bool {
		if ident, isIdent := node.(*ast.Ident); isIdent && ident.Name == "nil" && ident.Obj != nil &&
			(ident.Obj.Kind == ast.Var || ident.Obj.Kind == ast.Con) && !members[ident.Obj] && file.Scope.Lookup(ident.Name) != ident.Obj {
			shadows[ident.Obj] = true
			nilKeys = nilKeys || literalKeys[ident]
		}

		return true
	})

	if len(shadows) == 0 && len(shadowed) == 0 {
		return
	}

	// The parser resolves a literal's key like any other name, so `rec{nil: nil}` reads as two uses of a local nil. The key
	// of a struct literal is a field; that of a map, slice or array literal is a use.
	structKeys := map[*ast.Ident]bool{}

	if nilKeys {
		structKeys = structLiteralKeys(file, filename)
	}

	ast.Inspect(file, func(node ast.Node) bool {
		ident, isIdent := node.(*ast.Ident)

		// No type is a literal's key, so one that resolves to a type parameter is a field.
		if !isIdent || !shadowed[ident] && (!shadows[ident.Obj] || structKeys[ident] || literalKeys[ident] && typeParams[ident.Obj]) {
			return true
		}

		ident.Name = ShadowVarMarker + ident.Name

		blankTypeParamLock.Lock()
		blankTypeParamDefs[ident] = true
		blankTypeParamLock.Unlock()

		return true
	})
}

// receiverUses adds to shadowed the type parameters decl's receiver declares under a taken name, with their uses.
// The parser declares a receiver's type parameters in the method's scope and gives neither them nor their uses an
// object (go.dev/issue/50956), but it reports every other name it cannot resolve, a predeclared one included. So an
// identifier of that name which has no object and is not reported is a use, unless the parser never looks it up: a
// selected name, a literal's key, a label or the method's own name.
func receiverUses(file *ast.File, decl *ast.FuncDecl, shadowed map[*ast.Ident]bool) {
	recv := decl.Recv.List[0].Type

	if star, isPointer := recv.(*ast.StarExpr); isPointer {
		recv = star.X
	}

	// A parenthesized receiver's type parameters are not declared at all, so renaming one would leave its uses behind.
	if _, isParen := recv.(*ast.ParenExpr); isParen {
		return
	}

	names := map[string]bool{}

	for _, ident := range receiverTypeParamIdents(recv) {
		if ident != nil && typeParamNameTaken(ident.Name) {
			names[ident.Name] = true
		}
	}

	if len(names) == 0 {
		return
	}

	otherwise := map[*ast.Ident]bool{decl.Name: true}

	for _, ident := range file.Unresolved {
		otherwise[ident] = true
	}

	ast.Inspect(decl, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.SelectorExpr:
			otherwise[n.Sel] = true
		case *ast.KeyValueExpr:
			if key, isIdent := n.Key.(*ast.Ident); isIdent {
				otherwise[key] = true
			}
		case *ast.LabeledStmt:
			otherwise[n.Label] = true
		case *ast.BranchStmt:
			otherwise[n.Label] = true
		case *ast.Ident:
			if names[n.Name] && n.Obj == nil && !otherwise[n] {
				shadowed[n] = true
			}
		}

		return true
	})
}

// boundType is a type as the syntax writes it, with the type arguments of the generic declaration it is read in, by the
// name of the type parameter each one stands for. `[]T`, read in `type list[T any] []T` for `list[rec]`, has T bound to rec.
type boundType struct {
	expr ast.Expr
	args map[string]boundType
}

// structLiteralKeys returns the keys of file's struct literals, which name fields. A literal's type is read from the
// syntax: written out, or a name this package declares, in this file or, read only for this, in another file of its
// directory. An elided inner literal takes the element type of the literal around it, and where that is a type parameter
// of a generic type this package declares, the type argument the literal's type gives it (`list[rec]{{nil: nil}}`). A
// struct of another package is never asked for: its field named nil is not exported, so no literal here can set it.
// A generic type of another package is not read either, so an elided element of `lib.List[rec]` is not seen as a
// struct, and its key named nil is renamed with the variable (Known issues).
func structLiteralKeys(file *ast.File, filename string) map[*ast.Ident]bool {
	keys := map[*ast.Ident]bool{}

	var siblings map[string]*ast.TypeSpec

	// underlying answers the type literal the type names, through a pointer, parentheses, an instantiation, a type
	// parameter that has its argument and any number of type declarations; no expression when it names none of this
	// package's.
	underlying := func(named boundType) boundType {
		expr, args := named.expr, named.args

		// The type arguments of the instantiation the walk has just passed, for the declaration it names.
		var instance []boundType

		for range 100 { // a chain of declarations; an invalid cycle ends
			switch typed := expr.(type) {
			case *ast.ParenExpr:
				expr = typed.X
			case *ast.StarExpr:
				expr = typed.X
			case *ast.IndexExpr:
				instance = []boundType{{typed.Index, args}}
				expr = typed.X
			case *ast.IndexListExpr:
				instance = nil

				for _, index := range typed.Indices {
					instance = append(instance, boundType{index, args})
				}

				expr = typed.X
			case *ast.Ident:
				// Inside a generic declaration its type parameter's name is that parameter: nothing a type is written
				// with declares a name over it.
				if argument, isParam := args[typed.Name]; isParam {
					expr, args, instance = argument.expr, argument.args, nil
					continue
				}

				var spec *ast.TypeSpec

				if typed.Obj != nil {
					spec, _ = typed.Obj.Decl.(*ast.TypeSpec)
				} else if types.Universe.Lookup(typed.Name) == nil {
					if siblings == nil {
						siblings = packageTypeSpecs(file, filename)
					}

					spec = siblings[typed.Name]
				}

				if spec == nil {
					return boundType{}
				}

				// The declaration's own type parameters take the arguments, and no name of the place it was named in.
				args = map[string]boundType{}

				for i, param := range fieldListIdents(spec.TypeParams) {
					if param != nil && i < len(instance) {
						args[param.Name] = instance[i]
					}
				}

				expr, instance = spec.Type, nil
			default:
				return boundType{expr, args}
			}
		}

		return boundType{}
	}

	var mark func(literal *ast.CompositeLit, literalType boundType)

	markElided := func(expr ast.Expr, elementType boundType) {
		if literal, isLiteral := expr.(*ast.CompositeLit); isLiteral && literal.Type == nil {
			mark(literal, elementType)
		}
	}

	mark = func(literal *ast.CompositeLit, literalType boundType) {
		var keyType, elementType boundType

		resolved := underlying(literalType)

		switch typed := resolved.expr.(type) {
		case *ast.StructType:
			for _, element := range literal.Elts {
				if pair, isPair := element.(*ast.KeyValueExpr); isPair {
					if key, isIdent := pair.Key.(*ast.Ident); isIdent {
						keys[key] = true
					}
				}
			}

			return
		case *ast.ArrayType:
			elementType = boundType{typed.Elt, resolved.args}
		case *ast.MapType:
			keyType, elementType = boundType{typed.Key, resolved.args}, boundType{typed.Value, resolved.args}
		default:
			return
		}

		for _, element := range literal.Elts {
			if pair, isPair := element.(*ast.KeyValueExpr); isPair {
				markElided(pair.Key, keyType)
				element = pair.Value
			}

			markElided(element, elementType)
		}
	}

	ast.Inspect(file, func(node ast.Node) bool {
		if literal, isLiteral := node.(*ast.CompositeLit); isLiteral && literal.Type != nil {
			mark(literal, boundType{expr: literal.Type})
		}

		return true
	})

	return keys
}

// packageTypeSpecs returns the package-level types file's package declares, by name, read from the Go files beside it.
// Files for other platforms count too: a type two of them declare is a struct in both or in neither, in practice.
func packageTypeSpecs(file *ast.File, filename string) map[string]*ast.TypeSpec {
	specs := map[string]*ast.TypeSpec{}

	add := func(source *ast.File) {
		for _, decl := range source.Decls {
			if general, isGeneral := decl.(*ast.GenDecl); isGeneral {
				for _, spec := range general.Specs {
					if typeSpec, isType := spec.(*ast.TypeSpec); isType {
						specs[typeSpec.Name.Name] = typeSpec
					}
				}
			}
		}
	}

	names, _ := filepath.Glob(filepath.Join(filepath.Dir(filename), "*.go"))

	for _, name := range names {
		if source, _ := parser.ParseFile(token.NewFileSet(), name, nil, parser.SkipObjectResolution); source != nil && source.Name.Name == file.Name.Name {
			add(source)
		}
	}

	add(file)

	return specs
}

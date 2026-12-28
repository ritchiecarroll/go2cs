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
	"maps"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/tools/go/packages"
)

// Go lets a declaration take a predeclared name: `func pick[string any](s string) string` returns its own type
// parameter, and `nil := "s"` declares a variable. Two of those the emission cannot spell:
//
//   - a TYPE PARAMETER named like anything predeclared. A type name is rendered from its text, so `string` was the
//     Go string, and `any`, `int` or `len` rendered as nothing at all (CS1031). One named like a C# keyword is no better
//     off, `func conv[in, out any]`: its declaration is written from the name (CS1031, CS1960), and the '@' a variable
//     of that name takes does not survive go2cs-gen, which spells a type's parameters from symbols (typeParamNameTaken);
//   - a type parameter with the name of the type that declares it, `type Box[Box any] struct{ v Box }`. Go's hides the type
//     inside the declaration; C# refuses it (CS0694), and in a method's receiver, `Box[Box]`, both are written;
//   - a function-level `nil`. golib's nil is a member C# finds by its simple name, so a local of that name hides it for
//     the whole block, a use above the declaration included (CS0841); and rules throughout the converter read an
//     identifier spelled `nil` as the zero value, so `switch nil := x.(type)` wrote `case nint default:` (CS1003). A
//     local TYPE named nil keeps its name: it is lifted under a name of its own, and %T and reflect print it.
//
// Each takes the Δ prefix of any other rename, `Δstring` or `Δnil`, and one named as its type the ᴛ suffix, `Boxᴛ`, where the file is parsed and before go/types runs,
// as a blank type parameter takes its name (blankTypeParams.go). Every later pass then sees an ordinary name. The
// parser has already resolved each identifier within its function, so a rename reaches its own uses and no others.

// pastFieldNil spells the start value of a field of structType so that it reaches golib's nil. A field named nil, the struct's
// own or one that an embedded struct brings in, hides that name in the struct's body, so an array field's `new(1, () =>
// new(nil))` read the field (CS0236, J444). The name through golib's class is seen past it.
func (v *Visitor) pastFieldNil(structType types.Type, startValue string) string {
	if structType == nil || !strings.Contains(startValue, "new(nil)") {
		return startValue
	}

	if field, _, _ := types.LookupFieldOrMethod(structType, true, v.pkg, "nil"); field == nil {
		return startValue
	}

	return strings.ReplaceAll(startValue, "new(nil)", "new(builtin.nil)")
}

// typeParamNameTaken reports whether a type parameter cannot keep this name in C#: Go predeclares it, C# has it as a keyword
// anywhere or where a type stands (csReservedTypeNames), or golib has taken it (`slice`, reserved).
func typeParamNameTaken(name string) bool {
	return types.Universe.Lookup(name) != nil || keywords.Contains(name) || csReservedTypeNames.Contains(name) || reserved.Contains(name)
}

// namePredeclaredShadows renames each type parameter whose name is taken (typeParamNameTaken), and each function-level
// declaration named nil, with their uses. filename is the file's own, whose directory holds the package's other files.
func namePredeclaredShadows(file *ast.File, filename string, reader *declarationReader) {
	shadows := map[*ast.Object]bool{}
	typeParams := map[*ast.Object]bool{}

	// The type parameters with the name of their own type; in a receiver, their identifiers.
	ownNames := map[*ast.Object]bool{}
	ownNamed := map[*ast.Ident]bool{}

	// owner is the name of the type that declares the parameters, empty for a function's.
	markTypeParams := func(owner string, idents []*ast.Ident) {
		for _, ident := range idents {
			if ident != nil && ident.Obj != nil && (typeParamNameTaken(ident.Name) || ident.Name == owner) {
				shadows[ident.Obj] = true
				typeParams[ident.Obj] = true
				ownNames[ident.Obj] = ident.Name == owner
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
				receiverUses(file, n, shadowed, ownNamed)
			}

			markTypeParams("", fieldListIdents(n.Type.TypeParams))
		case *ast.TypeSpec:
			markTypeParams(n.Name.Name, fieldListIdents(n.TypeParams))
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
		structKeys = structLiteralKeys(file, filename, reader)
	}

	ast.Inspect(file, func(node ast.Node) bool {
		ident, isIdent := node.(*ast.Ident)

		// No type is a literal's key, so one that resolves to a type parameter is a field.
		if !isIdent || !shadowed[ident] && (!shadows[ident.Obj] || structKeys[ident] || literalKeys[ident] && typeParams[ident.Obj]) {
			return true
		}

		// ΔBox is the class go2cs-gen writes for a constraint Box, so a parameter of that name takes a suffix: Box<Boxᴛ>.
		if ownNames[ident.Obj] || ownNamed[ident] {
			ident.Name += TempVarMarker
		} else {
			ident.Name = ShadowVarMarker + ident.Name
		}

		blankTypeParamLock.Lock()
		blankTypeParamDefs[ident] = true
		blankTypeParamLock.Unlock()

		return true
	})
}

// receiverUses adds to shadowed the type parameters decl's receiver declares under a taken name, or its type's, with their uses,
// and to ownNamed those of the last kind. The parser declares a receiver's type parameters in the method's scope and gives neither them nor their uses an
// object (go.dev/issue/50956), but it reports every other name it cannot resolve, a predeclared one included. So an
// identifier of that name which has no object and is not reported is a use, unless the parser never looks it up: a
// selected name, a literal's key, a label, the method's own name or the receiver type's.
func receiverUses(file *ast.File, decl *ast.FuncDecl, shadowed, ownNamed map[*ast.Ident]bool) {
	recv := decl.Recv.List[0].Type

	if star, isPointer := recv.(*ast.StarExpr); isPointer {
		recv = star.X
	}

	// A parenthesized receiver's type parameters are not declared at all, so renaming one would leave its uses behind.
	if _, isParen := recv.(*ast.ParenExpr); isParen {
		return
	}

	var owner *ast.Ident

	switch typed := recv.(type) {
	case *ast.IndexExpr:
		owner, _ = typed.X.(*ast.Ident)
	case *ast.IndexListExpr:
		owner, _ = typed.X.(*ast.Ident)
	}

	names := map[string]bool{}

	for _, ident := range receiverTypeParamIdents(recv) {
		if ident != nil && (typeParamNameTaken(ident.Name) || owner != nil && ident.Name == owner.Name) {
			names[ident.Name] = true
		}
	}

	if len(names) == 0 {
		return
	}

	otherwise := map[*ast.Ident]bool{decl.Name: true, owner: true}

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
				ownNamed[n] = owner != nil && n.Name == owner.Name
			}
		}

		return true
	})
}

// boundType is a type as the syntax writes it, with the type arguments of the generic declaration it is read in, by the
// name of the type parameter each one stands for. `[]T`, read in `type list[T any] []T` for `list[rec]`, has T bound to rec.
// in is the file the type stands in, where its names are looked up.
type boundType struct {
	expr ast.Expr
	args map[string]boundType
	in   *typeSource
}

// typeSource is one Go file as structLiteralKeys reads it: its imports, its directory, and the types its package declares.
type typeSource struct {
	file   *ast.File
	dir    string
	reader *declarationReader

	declared map[string]declaredType // nil until a name is looked up in it
}

// declarationReader reads the type declarations of other files for one load, each package once. The parse runs inside
// packages.Load, which hands it no package it has found and none it has parsed, so the reader asks the go command itself, in
// the load's environment and with its build flags: a file that this build leaves out can declare the same name as another type.
type declarationReader struct {
	load *packages.Config

	lock     sync.Mutex
	packages map[string]*typeSource // by directory and pattern; nil where it was not found
}

// declaredType is a package-level type declaration and the file it stands in.
type declaredType struct {
	spec *ast.TypeSpec
	in   *typeSource
}

// structLiteralKeys returns the keys of file's struct literals, which name fields. A literal's type is read from the
// syntax: written out, or a name whose declaration is read only for this, in another file of its directory or in the
// directory of the package it is imported from. An elided inner literal takes the element type of the literal around it, and
// where that is a type parameter of a generic type, the type argument the literal's type gives it (`list[rec]{{nil: nil}}`,
// `lib.List[rec]{{nil: nil}}`). The declaration has to be read: in `lib.Counts[rec]{{nil: nil}}`, over a `[]map[int]int`, and
// `lib.List[rec]{{nil: nil}}` the same text is a map's key and a struct's field, and a key of type any reads Go's nil in silence
// where the variable of that name is meant. A declaration that cannot be found leaves the key a use, which does not
// type-check where it is a field.
func structLiteralKeys(file *ast.File, filename string, reader *declarationReader) map[*ast.Ident]bool {
	keys := map[*ast.Ident]bool{}
	source := &typeSource{file: file, dir: filepath.Dir(filename), reader: reader}

	// underlying answers the type literal the type names, through a pointer, parentheses, an instantiation, a type
	// parameter that has its argument and any number of type declarations; no expression where a declaration is not found.
	underlying := func(named boundType) boundType {
		expr, args, in := named.expr, named.args, named.in

		// The type arguments of the instantiation the walk has just passed, for the declaration it names.
		var instance []boundType

		for range 100 { // a chain of declarations; an invalid cycle ends
			var declaration declaredType

			switch typed := expr.(type) {
			case *ast.ParenExpr:
				expr = typed.X
				continue
			case *ast.StarExpr:
				expr = typed.X
				continue
			case *ast.IndexExpr:
				instance = []boundType{{expr: typed.Index, args: args, in: in}}
				expr = typed.X

				continue
			case *ast.IndexListExpr:
				instance = nil

				for _, index := range typed.Indices {
					instance = append(instance, boundType{expr: index, args: args, in: in})
				}

				expr = typed.X

				continue
			case *ast.Ident:
				// Inside a generic declaration its type parameter's name is that parameter: nothing a type is written
				// with declares a name over it.
				if argument, isParam := args[typed.Name]; isParam {
					expr, args, in, instance = argument.expr, argument.args, argument.in, nil
					continue
				}

				if typed.Obj != nil {
					if spec, isType := typed.Obj.Decl.(*ast.TypeSpec); isType {
						declaration = declaredType{spec, in}
					}
				} else if types.Universe.Lookup(typed.Name) == nil {
					declaration = in.lookup(typed.Name)
				}
			case *ast.SelectorExpr:
				if qualifier, isIdent := typed.X.(*ast.Ident); isIdent {
					declaration = in.lookupImported(qualifier.Name, typed.Sel.Name)
				}
			default:
				return boundType{expr: expr, args: args, in: in}
			}

			if declaration.spec == nil {
				return boundType{}
			}

			// The declaration's own type parameters take the arguments, and no name of the place it was named in.
			args = map[string]boundType{}

			for index, param := range fieldListIdents(declaration.spec.TypeParams) {
				if param != nil && index < len(instance) {
					args[param.Name] = instance[index]
				}
			}

			expr, in, instance = declaration.spec.Type, declaration.in, nil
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
			elementType = boundType{expr: typed.Elt, args: resolved.args, in: resolved.in}
		case *ast.MapType:
			keyType = boundType{expr: typed.Key, args: resolved.args, in: resolved.in}
			elementType = boundType{expr: typed.Value, args: resolved.args, in: resolved.in}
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
			mark(literal, boundType{expr: literal.Type, in: source})
		}

		return true
	})

	return keys
}

// lookup returns the package-level type name that source's package declares, or one that a dot import of source brings.
func (source *typeSource) lookup(name string) declaredType {
	if source == nil {
		return declaredType{}
	}

	if source.declared == nil {
		source.declared = map[string]declaredType{}

		if beside := source.reader.read(source.dir, ".", source.file.Name.Name); beside != nil {
			maps.Copy(source.declared, beside.declared)
		}

		source.declare(source)
	}

	if declaration, isDeclared := source.declared[name]; isDeclared {
		return declaration
	}

	for _, spec := range source.file.Imports {
		if spec.Name != nil && spec.Name.Name == "." {
			if declaration := source.imported(spec).lookup(name); declaration.spec != nil {
				return declaration
			}
		}
	}

	return declaredType{}
}

// lookupImported returns the type name of the package that source imports as qualifier.
func (source *typeSource) lookupImported(qualifier, name string) declaredType {
	for _, spec := range source.file.Imports {
		if spec.Name != nil && spec.Name.Name != qualifier {
			continue
		}

		// Without a name of its own an import has the one in the package's clause, which its path need not end in.
		if imported := source.imported(spec); imported != nil && (spec.Name != nil || imported.file.Name.Name == qualifier) {
			return imported.lookup(name)
		}
	}

	return declaredType{}
}

// imported returns the package that spec imports into source, by any one of its files; nil when it cannot be found.
func (source *typeSource) imported(spec *ast.ImportSpec) *typeSource {
	path, err := strconv.Unquote(spec.Path.Value)

	if err != nil || path == "C" || path == "unsafe" {
		return nil
	}

	return source.reader.read(source.dir, path, "")
}

// read returns the package that pattern names in dir, with the types its Go files of this build declare. name picks one of
// the packages that share a directory, whose test files count then; it is empty for an import, which has none.
func (reader *declarationReader) read(dir, pattern, name string) *typeSource {
	reader.lock.Lock()
	defer reader.lock.Unlock()

	key := dir + "\n" + pattern + "\n" + name

	if known, isKnown := reader.packages[key]; isKnown {
		return known
	}

	if reader.packages == nil {
		reader.packages = map[string]*typeSource{}
	}

	reader.packages[key] = nil

	found, err := packages.Load(&packages.Config{
		Mode:       packages.NeedName | packages.NeedFiles,
		Dir:        dir,
		Env:        reader.load.Env,
		BuildFlags: reader.load.BuildFlags,
		Tests:      name != "",
	}, pattern)

	if err != nil {
		return nil
	}

	var whole *typeSource

	declared := map[string]declaredType{}

	for _, pkg := range found {
		for _, filename := range pkg.GoFiles {
			file, _ := parser.ParseFile(token.NewFileSet(), filename, nil, parser.SkipObjectResolution)

			if file == nil || name != "" && file.Name.Name != name {
				continue
			}

			whole = &typeSource{file: file, dir: filepath.Dir(filename), reader: reader, declared: declared}
			whole.declare(whole)
		}
	}

	reader.packages[key] = whole

	return whole
}

// declare adds the package-level types of file to those source's package declares.
func (source *typeSource) declare(file *typeSource) {
	for _, decl := range file.file.Decls {
		if general, isGeneral := decl.(*ast.GenDecl); isGeneral {
			for _, spec := range general.Specs {
				if typeSpec, isType := spec.(*ast.TypeSpec); isType {
					source.declared[typeSpec.Name.Name] = declaredType{typeSpec, file}
				}
			}
		}
	}
}

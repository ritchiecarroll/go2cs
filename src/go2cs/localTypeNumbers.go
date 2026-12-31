// localTypeNumbers.go - Gbtc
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

	"golang.org/x/tools/go/packages"
)

// Go writes a type declared in a function with a number where the type is a type ARGUMENT: with `type loc struct{}` in
// main, `%T` of `G[loc]{}` is `main.G[main.loc·1]`, while `%T` of `loc{}` is `main.loc`. The number is the declaration's
// place among the defined types the package's function bodies declare, in file order (cmd/compile's collectDecls), so
// two types of one name are told apart. The converter stamps it on the types the package uses as a type argument, and
// golib's type naming writes it (GoReflect.TypeNaming.cs).

// packageLocalTypeNumbers holds Go's number of each function-local type the package names in a type argument.
var packageLocalTypeNumbers map[*types.TypeName]int

// collectLocalTypeNumbers fills packageLocalTypeNumbers for the package about to be converted.
func collectLocalTypeNumbers(pkg *packages.Package) {
	packageLocalTypeNumbers = nil

	if pkg.TypesInfo == nil {
		return
	}

	arguments := map[*types.TypeName]bool{}

	for _, instance := range pkg.TypesInfo.Instances {
		for i := range instance.TypeArgs.Len() {
			localTypesNamedIn(instance.TypeArgs.At(i), arguments)
		}
	}

	if len(arguments) == 0 {
		return
	}

	packageLocalTypeNumbers = map[*types.TypeName]int{}
	numbering := localTypeNumbering{info: pkg.TypesInfo, count: new(int), arguments: arguments}

	for _, file := range pkg.Syntax {
		ast.Walk(numbering, file)
	}
}

// localTypeNumbering is the walk of cmd/compile's declCollector: a type declaration below any block takes the next number.
type localTypeNumbering struct {
	info       *types.Info
	count      *int
	arguments  map[*types.TypeName]bool
	withinFunc bool
}

func (numbering localTypeNumbering) Visit(node ast.Node) ast.Visitor {
	switch n := node.(type) {
	case *ast.BlockStmt:
		numbering.withinFunc = true
	case *ast.TypeSpec:
		if n.Assign.IsValid() || !numbering.withinFunc {
			break
		}

		*numbering.count++

		if typeName, ok := numbering.info.Defs[n.Name].(*types.TypeName); ok && numbering.arguments[typeName] {
			packageLocalTypeNumbers[typeName] = *numbering.count
		}
	}

	return numbering
}

// localTypesNamedIn adds to found the function-local types that the text of t names.
func localTypesNamedIn(t types.Type, found map[*types.TypeName]bool) {
	switch typ := types.Unalias(t).(type) {
	case *types.Named:
		if functionLocalNamed(typ) {
			found[typ.Origin().Obj()] = true
		}

		for i := range typ.TypeArgs().Len() {
			localTypesNamedIn(typ.TypeArgs().At(i), found)
		}
	case *types.Pointer:
		localTypesNamedIn(typ.Elem(), found)
	case *types.Slice:
		localTypesNamedIn(typ.Elem(), found)
	case *types.Array:
		localTypesNamedIn(typ.Elem(), found)
	case *types.Chan:
		localTypesNamedIn(typ.Elem(), found)
	case *types.Map:
		localTypesNamedIn(typ.Key(), found)
		localTypesNamedIn(typ.Elem(), found)
	case *types.Tuple:
		for i := range typ.Len() {
			localTypesNamedIn(typ.At(i).Type(), found)
		}
	case *types.Signature:
		localTypesNamedIn(typ.Params(), found)
		localTypesNamedIn(typ.Results(), found)
	case *types.Struct:
		for i := range typ.NumFields() {
			localTypesNamedIn(typ.Field(i).Type(), found)
		}
	case *types.Interface:
		for i := range typ.NumMethods() {
			localTypesNamedIn(typ.Method(i).Type(), found)
		}
	}
}

// goLocalNameStamp renders the `[GoLocalName("<name>")] ` stamp of a function-local type, with Go's number of a type the
// package uses as a type argument, and the count of the enclosing function's parameters that a generic one lists ahead of
// its own (Go writes them before a semicolon, `main.box[string;int]`).
func (v *Visitor) goLocalNameStamp(named *types.Named) string {
	properties := ""

	if outer := len(v.localGenericOuterParams(named)); outer > 0 {
		properties += fmt.Sprintf(", Enclosing = %d", outer)
	}

	if number := packageLocalTypeNumbers[named.Origin().Obj()]; number > 0 {
		properties += fmt.Sprintf(", Number = %d", number)
	}

	return fmt.Sprintf("[GoLocalName(\"%s\"%s)] ", named.Obj().Name(), properties)
}

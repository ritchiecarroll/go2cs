// definedOverAliasTargetRefusal.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// A defined type over another package's alias of a func or struct literal, `type DF lib.FA` over `type FA = func(int) bool`,
// declares what the literal declares, and the emitters of these two kinds read the literal's syntax. No declaration of this
// package spells it, so it is written here from the go/types type, with the type information the loader would have
// recorded, and takes the alias's place in the declaration before anything reads it: the rest of the conversion sees
// `type DF func(int) bool`. A literal this package could not write, with a name another package does not export, stays the
// alias and is refused (definedOverAliasTargetRefusal.go).

package main

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"

	"golang.org/x/tools/go/packages"
)

// aliasTargetLiteral writes types as syntax at pos, as a file of pkg would, and records the nodes in info once the whole
// literal could be written.
type aliasTargetLiteral struct {
	pkg     *types.Package
	pos     token.Pos
	types   map[ast.Expr]types.TypeAndValue
	uses    map[*ast.Ident]types.Object
	defs    map[*ast.Ident]types.Object
	written bool
}

// writeAliasTargetLiteral answers target, a func or struct type, as a literal of pkg at pos, or nil where pkg cannot write it.
func writeAliasTargetLiteral(target types.Type, pkg *types.Package, info *types.Info, pos token.Pos) ast.Expr {
	w := &aliasTargetLiteral{pkg: pkg, pos: pos, types: map[ast.Expr]types.TypeAndValue{}, uses: map[*ast.Ident]types.Object{},
		defs: map[*ast.Ident]types.Object{}, written: true}

	literal := w.typeExpr(target)

	if !w.written {
		return nil
	}

	for expr, typeAndValue := range w.types {
		info.Types[expr] = typeAndValue
	}

	for ident, object := range w.uses {
		info.Uses[ident] = object
	}

	for ident, object := range w.defs {
		info.Defs[ident] = object
	}

	return literal
}

// nameable reports whether the package can write object's name.
func (w *aliasTargetLiteral) nameable(object types.Object) bool {
	return object.Pkg() == nil || object.Pkg() == w.pkg || object.Exported()
}

func (w *aliasTargetLiteral) typeExpr(t types.Type) ast.Expr {
	expr := w.unrecordedTypeExpr(t)

	if expr == nil {
		w.written = false
		return &ast.BadExpr{From: w.pos, To: w.pos}
	}

	// The information of a type expression has the mode of a type, which only go/types can set: read it off one.
	w.types[expr] = typeExprInfo(t)

	return expr
}

// typeExprInfo is what go/types records for an expression that denotes t.
func typeExprInfo(t types.Type) types.TypeAndValue {
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	pkg := types.NewPackage("p", "p")
	pkg.Scope().Insert(types.NewTypeName(token.NoPos, pkg, "t", types.Typ[types.Int]))
	expr := ast.NewIdent("t")

	if err := types.CheckExpr(token.NewFileSet(), pkg, token.NoPos, expr, info); err != nil {
		panic("@typeExprInfo - " + err.Error())
	}

	typeAndValue := info.Types[expr]
	typeAndValue.Type = t

	return typeAndValue
}

func (w *aliasTargetLiteral) named(object *types.TypeName, args *types.TypeList) ast.Expr {
	if !w.nameable(object) || object.Pkg() != nil && object.Parent() != object.Pkg().Scope() && !isTypeParamName(object) {
		return nil
	}

	name := &ast.Ident{NamePos: w.pos, Name: object.Name()}
	w.uses[name] = object

	var expr ast.Expr = name

	if object.Pkg() != nil && object.Pkg() != w.pkg {
		qualifier := &ast.Ident{NamePos: w.pos, Name: object.Pkg().Name()}
		w.uses[qualifier] = types.NewPkgName(w.pos, w.pkg, object.Pkg().Name(), object.Pkg())
		w.types[name] = typeExprInfo(object.Type())
		expr = &ast.SelectorExpr{X: qualifier, Sel: name}
	}

	switch args.Len() {
	case 0:
		return expr
	case 1:
		w.types[expr] = typeExprInfo(object.Type())
		return &ast.IndexExpr{X: expr, Lbrack: w.pos, Index: w.typeExpr(args.At(0)), Rbrack: w.pos}
	}

	w.types[expr] = typeExprInfo(object.Type())
	list := &ast.IndexListExpr{X: expr, Lbrack: w.pos, Rbrack: w.pos}

	for i := 0; i < args.Len(); i++ {
		list.Indices = append(list.Indices, w.typeExpr(args.At(i)))
	}

	return list
}

func isTypeParamName(object *types.TypeName) bool {
	_, isTypeParam := object.Type().(*types.TypeParam)
	return isTypeParam
}

func (w *aliasTargetLiteral) unrecordedTypeExpr(t types.Type) ast.Expr {
	switch t := t.(type) {
	case *types.Basic:
		if t.Kind() == types.UnsafePointer {
			return w.named(types.Unsafe.Scope().Lookup("Pointer").(*types.TypeName), nil)
		}

		object, isTypeName := types.Universe.Lookup(t.Name()).(*types.TypeName)

		if !isTypeName {
			return nil
		}

		return w.named(object, nil)
	case *types.Named:
		return w.named(t.Obj(), t.TypeArgs())
	case *types.Alias:
		return w.named(t.Obj(), t.TypeArgs())
	case *types.TypeParam:
		return w.named(t.Obj(), nil)
	case *types.Pointer:
		return &ast.StarExpr{Star: w.pos, X: w.typeExpr(t.Elem())}
	case *types.Slice:
		return &ast.ArrayType{Lbrack: w.pos, Elt: w.typeExpr(t.Elem())}
	case *types.Array:
		length := &ast.BasicLit{ValuePos: w.pos, Kind: token.INT, Value: strconv.FormatInt(t.Len(), 10)}
		w.types[length] = types.TypeAndValue{Type: types.Typ[types.UntypedInt], Value: constant.MakeInt64(t.Len())}

		return &ast.ArrayType{Lbrack: w.pos, Len: length, Elt: w.typeExpr(t.Elem())}
	case *types.Map:
		return &ast.MapType{Map: w.pos, Key: w.typeExpr(t.Key()), Value: w.typeExpr(t.Elem())}
	case *types.Chan:
		direction := map[types.ChanDir]ast.ChanDir{types.SendRecv: ast.SEND | ast.RECV, types.SendOnly: ast.SEND, types.RecvOnly: ast.RECV}

		return &ast.ChanType{Begin: w.pos, Dir: direction[t.Dir()], Value: w.typeExpr(t.Elem())}
	case *types.Signature:
		funcType := &ast.FuncType{Func: w.pos, Params: w.parameters(t.Params(), t.Variadic())}

		if t.Results().Len() > 0 {
			funcType.Results = w.parameters(t.Results(), false)
		}

		return funcType
	case *types.Struct:
		return w.structType(t)
	case *types.Interface:
		return w.interfaceType(t)
	}

	return nil
}

func (w *aliasTargetLiteral) parameters(tuple *types.Tuple, variadic bool) *ast.FieldList {
	list := &ast.FieldList{Opening: w.pos, Closing: w.pos}

	for i := 0; i < tuple.Len(); i++ {
		variable := tuple.At(i)
		field := &ast.Field{}

		if variadic && i == tuple.Len()-1 {
			slice, isSlice := variable.Type().(*types.Slice)

			if !isSlice {
				w.written = false
				return list
			}

			field.Type = &ast.Ellipsis{Ellipsis: w.pos, Elt: w.typeExpr(slice.Elem())}
			w.types[field.Type] = typeExprInfo(slice)
		} else {
			field.Type = w.typeExpr(variable.Type())
		}

		if variable.Name() != "" {
			field.Names = []*ast.Ident{w.definition(variable)}
		}

		list.List = append(list.List, field)
	}

	return list
}

func (w *aliasTargetLiteral) definition(variable *types.Var) *ast.Ident {
	name := &ast.Ident{NamePos: w.pos, Name: variable.Name()}
	w.defs[name] = variable

	return name
}

func (w *aliasTargetLiteral) structType(t *types.Struct) ast.Expr {
	list := &ast.FieldList{Opening: w.pos, Closing: w.pos}

	for i := 0; i < t.NumFields(); i++ {
		variable := t.Field(i)

		// Another package's unexported field, a blank one included, is no field this package could declare.
		if !w.nameable(variable) {
			w.written = false
			break
		}

		field := &ast.Field{Type: w.typeExpr(variable.Type())}

		if !variable.Embedded() {
			field.Names = []*ast.Ident{w.definition(variable)}
		}

		if tag := t.Tag(i); tag != "" {
			field.Tag = &ast.BasicLit{ValuePos: w.pos, Kind: token.STRING, Value: strconv.Quote(tag)}
		}

		list.List = append(list.List, field)
	}

	return &ast.StructType{Struct: w.pos, Fields: list}
}

func (w *aliasTargetLiteral) interfaceType(t *types.Interface) ast.Expr {
	list := &ast.FieldList{Opening: w.pos, Closing: w.pos}

	for i := 0; i < t.NumExplicitMethods(); i++ {
		method := t.ExplicitMethod(i)

		if !w.nameable(method) {
			w.written = false
			break
		}

		name := &ast.Ident{NamePos: w.pos, Name: method.Name()}
		w.defs[name] = method
		list.List = append(list.List, &ast.Field{Names: []*ast.Ident{name}, Type: w.typeExpr(method.Signature())})
	}

	for i := 0; i < t.NumEmbeddeds(); i++ {
		list.List = append(list.List, &ast.Field{Type: w.typeExpr(t.EmbeddedType(i))})
	}

	return &ast.InterfaceType{Interface: w.pos, Methods: list}
}

// writeAliasTargetLiterals gives each defined type of pkg over an alias of a func or struct literal that no declaration in
// pkg spells the literal itself, where pkg can write it.
func writeAliasTargetLiterals(pkg *packages.Package) {
	if pkg.Types == nil || pkg.TypesInfo == nil {
		return
	}

	info := pkg.TypesInfo
	specs := aliasTypeSpecs(info, pkg.Syntax)
	specOf := func(alias *types.TypeName) *ast.TypeSpec { return specs[alias] }

	for _, file := range pkg.Syntax {
		ast.Inspect(file, func(node ast.Node) bool {
			spec, isSpec := node.(*ast.TypeSpec)

			if !isSpec || spec.Assign.IsValid() {
				return true
			}

			alias, isAlias := info.TypeOf(definedOverAliasLiteral(spec.Type, info, specOf)).(*types.Alias)

			if !isAlias {
				return true
			}

			switch target := types.Unalias(alias).(type) {
			case *types.Signature, *types.Struct:
				if literal := writeAliasTargetLiteral(target, pkg.Types, info, spec.Type.Pos()); literal != nil {
					spec.Type = literal
				}
			}

			return true
		})
	}
}

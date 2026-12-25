// funcTypeParams.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// A type parameter whose constraint names a func type (`[F ~func(int) int]`) stays a C# type parameter, `where F : Delegate`, so
// a named func type passed for it keeps its identity (`%T`, its methods). C# gives such a parameter no call and no conversion, and
// Go writes neither: `f(1)`, `return func(…) …`, a range over f. makeFuncTypeParamConversionsExplicit writes the conversion Go
// makes at each of them into the syntax tree before anything reads it, `(func(int) int)(f)(1)`, and each of these conversions, and
// each one the program writes itself (`F(g)`, `Named(f)`), is golib's GoFuncConversion.As (convFuncTypeParamConversion).

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"regexp"

	"golang.org/x/tools/go/packages"
)

// typeParamFuncCore is the signature every term of a type parameter's constraint has, or nil: a constraint that names no func
// type, or func types of two signatures, whose values Go neither calls nor makes from a literal.
func typeParamFuncCore(t types.Type) *types.Signature {
	typeParam, ok := types.Unalias(t).(*types.TypeParam)

	if !ok {
		return nil
	}

	var core *types.Signature

	for _, term := range typeParamTermTypes(typeParam) {
		signature, ok := term.Underlying().(*types.Signature)

		if !ok || core != nil && !types.Identical(core, signature) {
			return nil
		}

		core = signature
	}

	return core
}

// liftedInFuncType matches a struct or interface written inside a func type, whose C# declaration is made where Go writes it.
var liftedInFuncType = regexp.MustCompile(`(struct|interface)\{[^}]`)

// typeParamIsFuncOnly reports whether a type parameter's constraint has type terms, all of them func types, and no methods: the
// constraint C# spells `Delegate`. A func type over a struct or interface written in place is not one of these.
func typeParamIsFuncOnly(typeParam *types.TypeParam) bool {
	if iface, ok := typeParam.Constraint().Underlying().(*types.Interface); !ok || iface.NumMethods() > 0 {
		return false
	}

	terms := typeParamTermTypes(typeParam)

	for _, term := range terms {
		if signature, ok := term.Underlying().(*types.Signature); !ok || liftedInFuncType.MatchString(signature.String()) {
			return false
		}
	}

	return len(terms) > 0
}

// funcTypeParamRewriter writes the conversions between a func-constrained type parameter and its func type into one package.
type funcTypeParamRewriter struct {
	info     *types.Info
	typeExpr types.TypeAndValue // a type expression's entry, whose unexported mode a synthesized one copies
	results  []*types.Tuple     // the results of the enclosing functions, innermost last
	missed   []ast.Expr         // where Go converts and no expression holds the value: a call's several results, a range's own variable
}

// makeFuncTypeParamConversionsExplicit rewrites the package's syntax and returns the places it could not.
func makeFuncTypeParamConversionsExplicit(pkg *packages.Package) []ast.Expr {
	used := false

	for _, object := range pkg.TypesInfo.Defs {
		if typeName, ok := object.(*types.TypeName); ok {
			if typeParam, ok := typeName.Type().(*types.TypeParam); ok && typeParamFuncTerm(typeParam) != nil {
				used = true
				break
			}
		}
	}

	if !used {
		return nil
	}

	rewriter := &funcTypeParamRewriter{info: pkg.TypesInfo}

	for _, tv := range pkg.TypesInfo.Types {
		if tv.IsType() {
			rewriter.typeExpr = tv
			break
		}
	}

	for _, file := range pkg.Syntax {
		ast.Walk(rewriter, file)
	}

	return rewriter.missed
}

// Visit rewrites the node's own slots before its children are visited. A synthesized conversion has the value as its child, so a
// value inside it is reached too.
func (r *funcTypeParamRewriter) Visit(node ast.Node) ast.Visitor {
	switch node := node.(type) {
	case *ast.FuncDecl:
		if node.Body != nil {
			r.walkBody(r.info.Defs[node.Name].Type().(*types.Signature), node.Body)
		}

		return nil
	case *ast.FuncLit:
		if signature, ok := r.info.TypeOf(node).(*types.Signature); ok {
			r.walkBody(signature, node.Body)
		}

		return nil
	case *ast.CallExpr:
		r.call(node)
	case *ast.RangeStmt:
		if core := typeParamFuncCore(r.info.TypeOf(node.X)); core != nil {
			node.X = r.convert(core, node.X)
		}

		if node.Tok == token.ASSIGN && node.Value != nil {
			if t, ok := coreTypeOf(r.info.TypeOf(node.X)).(interface{ Elem() types.Type }); ok && r.converts(r.info.TypeOf(node.Value), t.Elem()) {
				r.missed = append(r.missed, node.Value)
			}
		}
	case *ast.ReturnStmt:
		results := r.results[len(r.results)-1]

		if results.Len() == len(node.Results) {
			for i := range node.Results {
				r.assign(results.At(i).Type(), &node.Results[i])
			}
		} else if len(node.Results) == 1 {
			r.tuple(node.Results[0], func(i int) types.Type { return results.At(i).Type() })
		}
	case *ast.AssignStmt:
		if node.Tok != token.ASSIGN {
			break
		}

		if len(node.Lhs) == len(node.Rhs) {
			for i := range node.Rhs {
				r.assign(r.info.TypeOf(node.Lhs[i]), &node.Rhs[i])
			}
		} else {
			r.tuple(node.Rhs[0], func(i int) types.Type { return r.info.TypeOf(node.Lhs[i]) })
		}
	case *ast.ValueSpec:
		if node.Type == nil {
			break
		}

		target := r.info.TypeOf(node.Type)

		if len(node.Names) == len(node.Values) {
			for i := range node.Values {
				r.assign(target, &node.Values[i])
			}
		} else if len(node.Values) == 1 {
			r.tuple(node.Values[0], func(int) types.Type { return target })
		}
	case *ast.SendStmt:
		if channel, ok := coreTypeOf(r.info.TypeOf(node.Chan)).(*types.Chan); ok {
			r.assign(channel.Elem(), &node.Value)
		}
	case *ast.CompositeLit:
		r.composite(node)
	}

	return r
}

func (r *funcTypeParamRewriter) walkBody(signature *types.Signature, body *ast.BlockStmt) {
	r.results = append(r.results, signature.Results())
	ast.Walk(r, body)
	r.results = r.results[:len(r.results)-1]
}

func (r *funcTypeParamRewriter) call(call *ast.CallExpr) {
	callee := r.info.Types[call.Fun]

	if callee.IsType() {
		return // a conversion the program writes: convFuncTypeParamConversion reads its two types
	}

	signature := typeParamFuncCore(callee.Type)

	if signature != nil {
		call.Fun = r.convert(signature, call.Fun)
	} else if signature, _ = callee.Type.(*types.Signature); signature == nil {
		return
	}

	parameter := func(i int) types.Type { return argumentParameterType(signature, i, call.Ellipsis.IsValid()) }

	if len(call.Args) == 1 {
		if results, ok := r.info.TypeOf(call.Args[0]).(*types.Tuple); ok && results.Len() > 1 {
			r.tuple(call.Args[0], parameter)
			return
		}
	}

	for i := range call.Args {
		r.assign(parameter(i), &call.Args[i])
	}
}

func (r *funcTypeParamRewriter) composite(literal *ast.CompositeLit) {
	t := coreTypeOf(r.info.TypeOf(literal))

	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = coreTypeOf(pointer.Elem())
	}

	for i, element := range literal.Elts {
		slot := &literal.Elts[i]
		pair, keyed := element.(*ast.KeyValueExpr)

		if keyed {
			slot = &pair.Value
		}

		switch t := t.(type) {
		case *types.Struct:
			if !keyed {
				r.assign(t.Field(i).Type(), slot)
			} else if field, ok := r.info.Uses[pair.Key.(*ast.Ident)].(*types.Var); ok {
				r.assign(field.Type(), slot)
			}
		case interface{ Elem() types.Type }:
			r.assign(t.Elem(), slot)
		}
	}
}

// assign converts the value to target where Go assigns between a func-constrained type parameter and its func type.
func (r *funcTypeParamRewriter) assign(target types.Type, value *ast.Expr) {
	if r.converts(target, r.info.TypeOf(*value)) {
		*value = r.convert(target, *value)
	}
}

func (r *funcTypeParamRewriter) converts(target, source types.Type) bool {
	if target == nil || source == nil || types.Identical(target, source) {
		return false
	}

	if core := typeParamFuncCore(target); core != nil {
		return types.Identical(core, source.Underlying())
	}

	core := typeParamFuncCore(source)

	return core != nil && types.Identical(core, target.Underlying())
}

// tuple notes a call whose results reach slots, one of which needs a conversion: there is no expression to write it on.
func (r *funcTypeParamRewriter) tuple(call ast.Expr, target func(int) types.Type) {
	results, ok := r.info.TypeOf(call).(*types.Tuple)

	for i := 0; ok && i < results.Len(); i++ {
		if r.converts(target(i), results.At(i).Type()) {
			r.missed = append(r.missed, call)
			return
		}
	}
}

// convert is the conversion `target(value)` in the source position of value.
func (r *funcTypeParamRewriter) convert(target types.Type, value ast.Expr) ast.Expr {
	var typeExpr ast.Expr

	if typeParam, ok := types.Unalias(target).(*types.TypeParam); ok {
		name := &ast.Ident{NamePos: value.Pos(), Name: typeParam.Obj().Name()}
		r.info.Uses[name] = typeParam.Obj()
		typeExpr = name
	} else {
		typeExpr = &ast.FuncType{Func: value.Pos(), Params: &ast.FieldList{Opening: value.Pos(), Closing: value.Pos()}}
	}

	tv := r.typeExpr
	tv.Type = target
	r.info.Types[typeExpr] = tv

	call := &ast.CallExpr{Fun: typeExpr, Lparen: value.Pos(), Args: []ast.Expr{value}, Rparen: value.End() - 1}

	tv = r.info.Types[value]
	tv.Type = target
	r.info.Types[call] = tv

	return call
}

// coreTypeOf is the type a composite literal or a send reads t as: its underlying type, or a type parameter's one.
func coreTypeOf(t types.Type) types.Type {
	if t == nil {
		return nil
	}

	typeParam, ok := types.Unalias(t).(*types.TypeParam)

	if !ok {
		return t.Underlying()
	}

	if terms := typeParamTermTypes(typeParam); len(terms) > 0 {
		return terms[0].Underlying()
	}

	return nil
}

// convFuncTypeParamConversion renders a conversion between a func-constrained type parameter and a func type, either way round,
// as `global::go.golib.GoFuncConversion.As<Target>(value)`: the same func value as the target's delegate type, and nil for nil. A func literal and a
// method have no delegate type of their own, so they are made one of the func type first.
func (v *Visitor) convFuncTypeParamConversion(call *ast.CallExpr) (string, bool) {
	if len(call.Args) != 1 {
		return "", false
	}

	callee, ok := v.info.Types[call.Fun]

	if !ok || !callee.IsType() {
		return "", false
	}

	arg := call.Args[0]
	source := v.info.TypeOf(arg)
	core := typeParamFuncCore(callee.Type)

	if core == nil {
		if _, isFunc := callee.Type.Underlying().(*types.Signature); !isFunc || typeParamFuncCore(source) == nil {
			return "", false
		}
	} else if types.Identical(callee.Type, source) || argIsUntypedNil(arg, v.info) {
		return "", false
	}

	rendered := v.convExpr(arg, nil)

	if _, isLiteral := ast.Unparen(arg).(*ast.FuncLit); isLiteral || v.exprIsMethodGroup(arg) {
		rendered = fmt.Sprintf("new %s(%s)", v.getCSharpTypeName(core), rendered)
	}

	return fmt.Sprintf("global::go.golib.GoFuncConversion.As<%s>(%s)", v.getCSharpTypeName(callee.Type), rendered), true
}

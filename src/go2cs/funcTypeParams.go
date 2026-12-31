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
	"iter"
	"strings"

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

// typeParamIsFuncOnly reports whether a type parameter's constraint has type terms, all of them func types: the constraint C#
// spells `Delegate`. It may have methods too (interfaceTermsAreFuncs), which a shape witness calls.
func typeParamIsFuncOnly(typeParam *types.TypeParam) bool {
	iface, ok := typeParam.Constraint().Underlying().(*types.Interface)

	return ok && interfaceTermsAreFuncs(iface)
}

// interfaceTermsAreFuncs reports whether an interface has type terms, all of them func types (`interface{ ~func(); Name() string }`).
// Every type argument is a delegate then, which can implement no interface: beside methods, the C# interface says the methods alone.
func interfaceTermsAreFuncs(iface *types.Interface) bool {
	terms := constraintTermTypes(iface)

	for _, term := range terms {
		if _, ok := term.Underlying().(*types.Signature); !ok {
			return false
		}
	}

	return len(terms) > 0
}

// funcTermSignatures yields the signature of each func term of a type parameter's constraint.
func funcTermSignatures(typeParam *types.TypeParam) iter.Seq[*types.Signature] {
	return func(yield func(*types.Signature) bool) {
		for _, term := range typeParamTermTypes(typeParam) {
			// A defined func type spells its signature itself.
			if signature, ok := types.Unalias(term).(*types.Signature); ok && !yield(signature) {
				return
			}
		}
	}
}

// typeParamHasFuncTerm reports whether some term of a type parameter's constraint is a func type, `[F int | func()]`. A delegate has no
// parameterless constructor, so C# is not asked for one.
func typeParamHasFuncTerm(typeParam *types.TypeParam) bool {
	for _, term := range typeParamTermTypes(typeParam) {
		if _, ok := term.Underlying().(*types.Signature); ok {
			return true
		}
	}

	return false
}

// funcTypeParamRewriter writes the conversions between a func-constrained type parameter and its func type into one package.
type funcTypeParamRewriter struct {
	info     *types.Info
	typeExpr types.TypeAndValue // a type expression's entry, whose unexported mode a synthesized one copies
	results  []*types.Tuple     // the results of the enclosing functions, innermost last
}

// funcTypeParamTuples holds, for an expression of several values, the type of each that needs a conversion, by position, nil for the
// others (convFuncTypeParamTuple). The expression itself has the converted types.
var funcTypeParamTuples = map[ast.Expr][]types.Type{}

// makeFuncTypeParamConversionsExplicit rewrites the package's syntax.
func makeFuncTypeParamConversionsExplicit(pkg *packages.Package) {
	if pkg.Types == nil || pkg.TypesInfo == nil {
		return
	}

	used := false
	funcTypeParamTuples = map[ast.Expr][]types.Type{}

	for _, object := range pkg.TypesInfo.Defs {
		if typeName, ok := object.(*types.TypeName); ok {
			if typeParam, ok := typeName.Type().(*types.TypeParam); ok && typeParamHasFuncTerm(typeParam) {
				used = true
				break
			}
		}
	}

	if !used {
		return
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

		if t, ok := coreTypeOf(r.info.TypeOf(node.X)).(interface{ Elem() types.Type }); ok && node.Tok == token.ASSIGN {
			// A channel's element is the one variable of its range, `for f = range ch`.
			target := node.Value

			if _, isChan := t.(*types.Chan); isChan {
				target = node.Key
			}

			if target != nil && !isBlank(target) && r.converts(r.info.TypeOf(target), t.Elem()) {
				r.rangeValue(node, target, t.Elem())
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

// tuple converts the values of a call, or of a form that says ok, that reach slots of another type. No expression holds one of them
// alone, so the conversions are written around the whole (convFuncTypeParamTuple), which has the slots' types from here on.
func (r *funcTypeParamRewriter) tuple(call ast.Expr, target func(int) types.Type) {
	results, ok := r.info.TypeOf(call).(*types.Tuple)

	if !ok {
		return
	}

	sources := make([]types.Type, results.Len())
	variables := make([]*types.Var, results.Len())
	converted := false

	for i := range results.Len() {
		variables[i] = results.At(i)

		if slot := target(i); r.converts(slot, variables[i].Type()) {
			sources[i] = variables[i].Type()
			variables[i] = types.NewVar(variables[i].Pos(), variables[i].Pkg(), variables[i].Name(), slot)
			converted = true
		}
	}

	if !converted {
		return
	}

	funcTypeParamTuples[call] = sources
	tv := r.info.Types[call]
	tv.Type = types.NewTuple(variables...)
	r.info.Types[call] = tv
}

// rangeValue gives a range clause that assigns an element to a variable of another type, `for i, f = range fs`, variables of its own,
// and assigns from them where the body begins. The element goes to target.
func (r *funcTypeParamRewriter) rangeValue(node *ast.RangeStmt, target ast.Expr, elem types.Type) {
	assign := &ast.AssignStmt{Tok: token.ASSIGN, TokPos: node.TokPos}

	own := func(expr ast.Expr, name string) ast.Expr {
		if expr == nil || isBlank(expr) {
			return expr
		}

		t := r.info.TypeOf(expr)

		if expr == target {
			t = elem
		}

		variable := types.NewVar(expr.Pos(), nil, name, t)
		declared, used := &ast.Ident{NamePos: expr.Pos(), Name: name}, &ast.Ident{NamePos: expr.Pos(), Name: name}
		r.info.Defs[declared], r.info.Uses[used] = variable, variable

		tv := r.info.Types[expr]
		tv.Type = t
		r.info.Types[used] = tv

		assign.Lhs, assign.Rhs = append(assign.Lhs, expr), append(assign.Rhs, used)

		return declared
	}

	key, value := own(node.Key, "rangeKey"), own(node.Value, "rangeValue")
	node.Key, node.Value, node.Tok = key, value, token.DEFINE
	node.Body.List = append([]ast.Stmt{assign}, node.Body.List...)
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

// convFuncTypeParamTuple renders an expression of several values with the conversions of those that need one:
// `((Func<(nint, Func<nint>), (nint, F)>)(ᴛ => (ᴛ.Item1, global::go.golib.GoFuncConversion.As<F>(ᴛ.Item2))))(two())`.
func (v *Visitor) convFuncTypeParamTuple(expr ast.Expr, sources []types.Type, contexts []ExprContext) string {
	results := v.info.TypeOf(expr).(*types.Tuple)
	from, to, values := make([]string, len(sources)), make([]string, len(sources)), make([]string, len(sources))

	for i, source := range sources {
		values[i] = fmt.Sprintf("%s.Item%d", TempVarMarker, i+1)
		to[i] = v.getCSharpTypeName(results.At(i).Type())
		from[i] = to[i]

		if source != nil {
			from[i] = v.getCSharpTypeName(source)
			values[i] = fmt.Sprintf("global::go.golib.GoFuncConversion.As<%s>(%s)", to[i], values[i])
		}
	}

	return fmt.Sprintf("((Func<(%s), (%s)>)(%s => (%s)))(%s)", strings.Join(from, ", "), strings.Join(to, ", "), TempVarMarker, strings.Join(values, ", "), v.convExprCore(expr, contexts))
}

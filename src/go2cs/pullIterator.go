// pullIterator.go - Gbtc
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
	"strings"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"
)

// An iterator function whose literal only ever does `if !yield(x) { return }` says exactly what a C# iterator says
// with `yield return x`. It is written as one, and a loop over a call of it is a C# `foreach`, which reads as Go's
// loop does (J627):
//
//	return iter.Iterator(genFib_func1);
//
//	[GoFunc("genFib.func1")] static IEnumerable<nint> genFib_func1() { ... yield return a; ... }
//
//	foreach (var n in genFib()) { ... }
//
// The rule is decided from Go source alone, before range loops are lowered, so the package that declares an iterator
// and a package that ranges over it decide the same. It errs toward today's form. A function qualifies when
//
//   - its one result is iter.Seq or iter.Seq2 and is not named;
//   - it has no defer and calls no recover of its own;
//   - each of its returns is nil, a qualifying literal, or a call of a qualifying function, and not all are nil;
//
// and a literal qualifies when
//
//   - every use of its yield parameter is `if !yield(…) { return }`, `if !yield(…) { break }` directly in the loop
//     that is the literal's last statement, or a `yield(…)` that is the literal's last statement;
//   - no yield is inside a range over a function, whose body may be a lambda;
//   - it has no defer and calls no recover;
//   - no variable it uses has its address taken, which would make it a `ref` local: none may live across a yield.

// pullLiteral is what the emission of one qualifying literal needs: its yield statements and their element types.
type pullLiteral struct {
	yields   map[ast.Stmt]*ast.CallExpr
	elements *types.Tuple
}

var (
	pullFunctions = map[*types.Func]bool{}
	pullLiterals  = map[*ast.FuncLit]*pullLiteral{}
	pullLoops     = map[*ast.RangeStmt]bool{}
)

// pullLiteralOf answers what the emission of lit as a C# iterator needs, nil for every other literal.
func pullLiteralOf(lit *ast.FuncLit) *pullLiteral {
	rangeFuncLock.RLock()
	defer rangeFuncLock.RUnlock()

	return pullLiterals[lit]
}

// inPullLiteral reports whether pos stands in a literal that qualifies to be written as a C# iterator.
func inPullLiteral(pos token.Pos) bool {
	rangeFuncLock.RLock()
	defer rangeFuncLock.RUnlock()

	for lit := range pullLiterals {
		if lit.Pos() <= pos && pos < lit.End() {
			return true
		}
	}

	return false
}

// isPullLoop reports whether rangeStmt is emitted as a `foreach` over a qualifying iterator.
func isPullLoop(rangeStmt *ast.RangeStmt) bool {
	rangeFuncLock.RLock()
	defer rangeFuncLock.RUnlock()

	return pullLoops[rangeStmt]
}

type pullDecl struct {
	decl *ast.FuncDecl
	info *types.Info
}

type pullCollector struct {
	decls map[*types.Func]pullDecl
	done  map[*types.Func]bool // present: decided, or being decided (false until proved)
}

// collectPullIterators decides every function of the load that could be a pull iterator. Call it before anything
// rewrites the syntax.
func collectPullIterators(loaded []*packages.Package) {
	collector := &pullCollector{decls: map[*types.Func]pullDecl{}, done: map[*types.Func]bool{}}

	packages.Visit(loaded, nil, func(pkg *packages.Package) {
		if pkg.TypesInfo == nil {
			return
		}

		for _, file := range pkg.Syntax {
			for _, declaration := range file.Decls {
				if decl, ok := declaration.(*ast.FuncDecl); ok && decl.Body != nil {
					if function, ok := pkg.TypesInfo.Defs[decl.Name].(*types.Func); ok {
						collector.decls[function] = pullDecl{decl, pkg.TypesInfo}
					}
				}
			}
		}
	})

	rangeFuncLock.Lock()
	defer rangeFuncLock.Unlock()

	// The load before this one is converted. Dropping what was decided of it frees its packages: without this, a
	// run that converts for several platforms holds every platform's syntax and types at once.
	clear(pullFunctions)
	clear(pullLiterals)
	clear(pullLoops)

	for function := range collector.decls {
		collector.qualifies(function)
	}
}

// pullElements answers the element types of an iter.Seq or iter.Seq2 result, nil for any other signature.
func pullElements(signature *types.Signature) []types.Type {
	if signature == nil || signature.Results().Len() != 1 || signature.Results().At(0).Name() != "" {
		return nil
	}

	named, ok := types.Unalias(signature.Results().At(0).Type()).(*types.Named)

	if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != "iter" || named.Obj().Name() != "Seq" && named.Obj().Name() != "Seq2" {
		return nil
	}

	var elements []types.Type

	for i := range named.TypeArgs().Len() {
		elements = append(elements, named.TypeArgs().At(i))
	}

	return elements
}

// qualifies decides one function, and records it and its literals when it does. The caller holds rangeFuncLock.
func (c *pullCollector) qualifies(function *types.Func) bool {
	function = function.Origin()

	if result, found := c.done[function]; found {
		return result
	}

	c.done[function] = false
	source, found := c.decls[function]

	if !found {
		// Decided in an earlier load, or not a function with a body.
		c.done[function] = pullFunctions[function]
		return c.done[function]
	}

	signature, _ := function.Type().(*types.Signature)

	if pullElements(signature) == nil || hasDeferOrRecover(source.decl.Body, source.info) {
		return false
	}

	literals := map[*ast.FuncLit]*pullLiteral{}
	values, ok := 0, true

	inspectOwnStatements(source.decl.Body, func(node ast.Node) {
		statement, isReturn := node.(*ast.ReturnStmt)

		if !isReturn || !ok {
			return
		}

		if len(statement.Results) != 1 {
			ok = false
			return
		}

		result := ast.Unparen(statement.Results[0])

		if tv, known := source.info.Types[result]; known && tv.IsNil() {
			return
		}

		switch value := result.(type) {
		case *ast.FuncLit:
			literal := pullLiteralShape(value, source)

			if literal == nil {
				ok = false
				return
			}

			literals[value] = literal
		case *ast.CallExpr:
			callee := typeutil.StaticCallee(source.info, value)

			if callee == nil || !c.qualifies(callee) {
				ok = false
				return
			}
		default:
			ok = false
			return
		}

		values++
	})

	if !ok || values == 0 {
		return false
	}

	c.done[function] = true
	pullFunctions[function] = true

	for lit, literal := range literals {
		pullLiterals[lit] = literal
	}

	return true
}

// inspectOwnStatements walks body, leaving out the bodies of the function literals in it.
func inspectOwnStatements(body *ast.BlockStmt, visit func(ast.Node)) {
	ast.Inspect(body, func(node ast.Node) bool {
		if _, isLit := node.(*ast.FuncLit); isLit {
			return false
		}

		if node != nil {
			visit(node)
		}

		return true
	})
}

func isRecoverCall(node ast.Node, info *types.Info) bool {
	call, ok := node.(*ast.CallExpr)

	if !ok {
		return false
	}

	ident, ok := ast.Unparen(call.Fun).(*ast.Ident)

	if !ok || ident.Name != "recover" {
		return false
	}

	_, builtin := info.Uses[ident].(*types.Builtin)

	return builtin
}

func hasDeferOrRecover(body *ast.BlockStmt, info *types.Info) bool {
	found := false

	inspectOwnStatements(body, func(node ast.Node) {
		if _, isDefer := node.(*ast.DeferStmt); isDefer || isRecoverCall(node, info) {
			found = true
		}
	})

	return found
}

// pullLiteralShape answers the yield statements of lit when lit is a literal a C# iterator can say, else nil.
func pullLiteralShape(lit *ast.FuncLit, source pullDecl) *pullLiteral {
	info := source.info
	signature, _ := info.TypeOf(lit).(*types.Signature)

	if signature == nil || signature.Params().Len() != 1 || signature.Results().Len() != 0 || len(lit.Type.Params.List) != 1 ||
		len(lit.Type.Params.List[0].Names) != 1 || hasDeferOrRecover(lit.Body, info) {
		return nil
	}

	yield, _ := info.Defs[lit.Type.Params.List[0].Names[0]].(*types.Var)

	if yield == nil {
		return nil
	}

	yieldSignature, _ := yield.Type().Underlying().(*types.Signature)

	if yieldSignature == nil || yieldSignature.Variadic() || yieldSignature.Params().Len() < 1 || yieldSignature.Params().Len() > 2 {
		return nil
	}

	literal := &pullLiteral{yields: map[ast.Stmt]*ast.CallExpr{}, elements: yieldSignature.Params()}
	accepted := map[*ast.Ident]bool{}

	yieldCall := func(expr ast.Expr) (*ast.CallExpr, *ast.Ident) {
		call, ok := ast.Unparen(expr).(*ast.CallExpr)

		if !ok || len(call.Args) != yieldSignature.Params().Len() || call.Ellipsis.IsValid() {
			return nil, nil
		}

		ident, ok := ast.Unparen(call.Fun).(*ast.Ident)

		if !ok || info.Uses[ident] != yield {
			return nil, nil
		}

		return call, ident
	}

	// The loop that is the literal's last statement, which an unlabeled `break` of it leaves the literal by.
	var lastStatement ast.Stmt
	var lastLoop ast.Stmt

	if count := len(lit.Body.List); count > 0 {
		lastStatement = lit.Body.List[count-1]
		statement := lastStatement

		if labeled, ok := statement.(*ast.LabeledStmt); ok {
			statement = labeled.Stmt
		}

		switch statement.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			lastLoop = statement
		}
	}

	if expression, ok := lastStatement.(*ast.ExprStmt); ok {
		if call, ident := yieldCall(expression.X); call != nil {
			literal.yields[expression] = call
			accepted[ident] = true
		}
	}

	var stack []ast.Node

	ast.Inspect(lit.Body, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]
			return true
		}

		statement, isIf := node.(*ast.IfStmt)

		if isIf && len(stack) > 0 {
			// An `else if` is not a statement of its own in C#.
			parent, chained := stack[len(stack)-1].(*ast.IfStmt)
			isIf = !chained || parent.Else != statement
		}

		if isIf && statement.Init == nil && statement.Else == nil && len(statement.Body.List) == 1 {
			if not, ok := ast.Unparen(statement.Cond).(*ast.UnaryExpr); ok && not.Op == token.NOT {
				if call, ident := yieldCall(not.X); call != nil && leavesIterator(statement.Body.List[0], stack, lastLoop) {
					literal.yields[statement] = call
					accepted[ident] = true
				}
			}
		}

		stack = append(stack, node)
		return true
	})

	ok := len(literal.yields) > 0
	used := map[types.Object]bool{}

	// Every other use of yield, one in a function literal or a lambda-bodied loop, and every taken address, refuse.
	var walk func(node ast.Node, inside bool)
	walk = func(root ast.Node, inside bool) {
		ast.Inspect(root, func(node ast.Node) bool {
			switch value := node.(type) {
			case *ast.SendStmt, *ast.SelectStmt:
				ok = false
			case *ast.UnaryExpr:
				if value.Op == token.ARROW {
					ok = false
				}
			case *ast.Ident:
				if object, isVar := info.Uses[value].(*types.Var); isVar {
					used[object] = true

					if object == yield && (inside || !accepted[value]) {
						ok = false
					}
				}

				if object, isVar := info.Defs[value].(*types.Var); isVar {
					used[object] = true
				}
			case *ast.FuncLit:
				if !inside {
					walk(value.Body, true)
					return false
				}
			case *ast.RangeStmt:
				if t := info.TypeOf(value.X); t != nil {
					if _, isChan := t.Underlying().(*types.Chan); isChan {
						ok = false
					}
				}

				if !inside && rangeFuncYieldSignature(info.TypeOf(value.X)) != nil {
					walk(value, true)
					return false
				}
			}

			return true
		})
	}

	walk(lit.Body, false)

	if !ok {
		return nil
	}

	for object := range addressedVariables(source.decl.Body, info) {
		if used[object] {
			return nil
		}
	}

	return literal
}

// leavesIterator reports whether statement, the body of a `if !yield(…)`, ends the iterator: a bare return, or an
// unlabeled break whose innermost target is the literal's last statement. stack holds the `if`'s ancestors.
func leavesIterator(statement ast.Stmt, stack []ast.Node, lastLoop ast.Stmt) bool {
	switch leave := statement.(type) {
	case *ast.ReturnStmt:
		return len(leave.Results) == 0
	case *ast.BranchStmt:
		if leave.Tok != token.BREAK || leave.Label != nil || lastLoop == nil {
			return false
		}

		for i := len(stack) - 1; i >= 0; i-- {
			switch target := stack[i].(type) {
			case *ast.ForStmt, *ast.RangeStmt:
				return target == lastLoop
			case *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
				return false
			}
		}
	}

	return false
}

// addressedVariables answers the local variables of body whose address is taken, by `&` or by a call of a pointer
// method on the variable itself.
func addressedVariables(body *ast.BlockStmt, info *types.Info) map[types.Object]bool {
	addressed := map[types.Object]bool{}

	root := func(expr ast.Expr) {
		for {
			switch value := ast.Unparen(expr).(type) {
			case *ast.Ident:
				if object, ok := info.Uses[value].(*types.Var); ok && object.Parent() != nil && object.Parent() != object.Pkg().Scope() {
					addressed[object] = true
				}

				return
			case *ast.SelectorExpr:
				if _, pointer := info.TypeOf(value.X).Underlying().(*types.Pointer); pointer {
					return
				}

				expr = value.X
			case *ast.IndexExpr:
				if _, array := info.TypeOf(value.X).Underlying().(*types.Array); !array {
					return
				}

				expr = value.X
			default:
				return
			}
		}
	}

	ast.Inspect(body, func(node ast.Node) bool {
		switch value := node.(type) {
		case *ast.UnaryExpr:
			if value.Op == token.AND {
				root(value.X)
			}
		case *ast.SliceExpr:
			if t := info.TypeOf(value.X); t != nil {
				if _, array := t.Underlying().(*types.Array); array {
					root(value.X)
				}
			}
		case *ast.SelectorExpr:
			if selection := info.Selections[value]; selection != nil && selection.Kind() != types.FieldVal {
				if signature, ok := selection.Obj().Type().(*types.Signature); ok && signature.Recv() != nil {
					_, wants := signature.Recv().Type().Underlying().(*types.Pointer)
					_, has := info.TypeOf(value.X).Underlying().(*types.Pointer)

					if wants && !has {
						root(value.X)
					}
				}
			}
		}

		return true
	})

	return addressed
}

// isPullCall reports whether expr calls a qualifying iterator function.
func isPullCall(expr ast.Expr, info *types.Info) bool {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)

	if !ok {
		return false
	}

	callee := typeutil.StaticCallee(info, call)

	return callee != nil && pullFunctions[callee.Origin()]
}

// visitPullReturn writes a return of an iterator literal as a C# iterator local function, and a bare return inside one
// as `yield break`. It answers false for every other return.
func (v *Visitor) visitPullReturn(returnStmt *ast.ReturnStmt) bool {
	if v.pullYields != nil && len(returnStmt.Results) == 0 {
		v.outputBuilder.WriteString(v.newline)
		v.writeOutput("yield break;")

		return true
	}

	if len(returnStmt.Results) != 1 {
		return false
	}

	lit, ok := ast.Unparen(returnStmt.Results[0]).(*ast.FuncLit)

	if !ok {
		return false
	}

	literal := pullLiteralOf(lit)

	if literal == nil || v.currentFuncDecl == nil || v.holdsRefLocal(lit) {
		return false
	}

	goName := funcLitGoName(lit)

	if goName == "" {
		return false
	}

	name := getSanitizedIdentifier(v.currentFuncDecl.Name.Name) + "_" + goName[strings.LastIndex(goName, ".")+1:]
	resultType := v.getCSharpTypeName(v.currentFuncSignature.Results().At(0).Type())
	qualifier, _, found := strings.Cut(resultType, ".Seq")

	if !found {
		qualifier = "iter_package"
	}

	helper := "Iterator"

	if literal.elements.Len() == 2 {
		helper = "Iterator2"
	}

	captures := &strings.Builder{}
	context := DefaultLambdaContext()
	context.deferredDecls = captures
	context.pullName = name
	function := v.convFuncLit(lit, context)
	v.addRequiredUsing("System.Collections.Generic")

	pending := captures.String()
	v.outputBuilder.WriteString(pending)

	// The capture copies end their own line: a second newline would leave a blank line Go does not have.
	if !strings.HasSuffix(pending, v.newline) {
		v.outputBuilder.WriteString(v.newline)
	}

	v.writeOutput("return %s.%s(%s);", qualifier, helper, name)
	v.outputBuilder.WriteString(v.newline)
	v.writeOutput("%s", function)

	return true
}

// holdsRefLocal reports whether a variable declared in lit is emitted as a `ref` local or a span, neither of which may
// live across a `yield return`. The literal then stays a lambda, and a `foreach` over it runs it on a coroutine. No
// shape is known to reach that: the rule refuses a literal whose variable has its address taken, and no string in a
// qualifying literal is held as a view (markSStringEligible). The test stays, so that a new form of either stays a
// program that builds.
func (v *Visitor) holdsRefLocal(lit *ast.FuncLit) bool {
	held := false

	ast.Inspect(lit.Body, func(node ast.Node) bool {
		if ident, ok := node.(*ast.Ident); ok {
			if object, isVar := v.info.Defs[ident].(*types.Var); isVar && (v.identHasHeapBox(object, object.Type()) || v.sstringEligible[object]) {
				held = true
			}
		}

		return true
	})

	return held
}

// pullResultType answers the C# return type of the iterator a literal is written as.
func (v *Visitor) pullResultType(literal *pullLiteral) string {
	var elements []string

	for i := range literal.elements.Len() {
		elements = append(elements, v.getCSharpTypeName(literal.elements.At(i).Type()))
	}

	element := strings.Join(elements, ", ")

	if len(elements) > 1 {
		element = "(" + element + ")"
	}

	return "IEnumerable<" + element + ">"
}

// visitPullYield writes `yield return` for one yield statement of the iterator literal, with the arguments of its yield
// call as its values.
func (v *Visitor) visitPullYield(call *ast.CallExpr) {
	savedHoist := v.hoistedDecls
	hoist := &strings.Builder{}
	v.hoistedDecls = hoist
	savedDiscard := v.resultDiscardedExpr
	v.resultDiscardedExpr = call
	endOperandOrder := v.beginOperandOrder(nil, false, call)

	expr := v.convExpr(call, nil)

	endOperandOrder()
	v.resultDiscardedExpr = savedDiscard
	v.hoistedDecls = savedHoist

	values := expr[strings.Index(expr, "("):]

	if len(call.Args) == 1 {
		values = values[1 : len(values)-1]
	}

	if hoist.Len() > 0 {
		v.outputBuilder.WriteString(hoist.String())
	} else {
		v.outputBuilder.WriteString(v.newline)
	}

	v.outputBuilder.WriteString(v.indent(v.indentLevel))
	v.outputBuilder.WriteString("yield return " + values + ";")
}

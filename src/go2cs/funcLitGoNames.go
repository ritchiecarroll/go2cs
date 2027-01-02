// funcLitGoNames.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

// Every function literal is emitted with the name Go gives it, without its package, in a [GoFunc] attribute on the
// lambda or local function it becomes: `[GoFunc("(*ring).init.func1")] () => …`. The runtime's frame naming reads that
// name from the frame's method (golib GoFuncAttribute, runtime managed_impl.cs goFrameName), so runtime.FuncForPC and a
// traceback name a literal as Go does from metadata alone: no PDB, the same under Native AOT. The C# compiler's own name
// for the method (`<outer>b__X_Y`) cannot say which receiver type an outer method belongs to, and its numbering is a
// closure-group ordinal that matches Go's counter only by coincidence.
//
// Go names a literal for the function that declares it, measured on go1.26.11:
//
//	func outer()                  literal         -> outer.func1, nested in it -> outer.func1.1
//	func (r *ring) init()         literal         -> (*ring).init.func1
//	func (g gauge) Name()         literal         -> gauge.Name.func1
//	func (l *List[T]) Push()      literal         -> (*List[...]).Push.func1
//	func Map[T any]()             literal         -> Map[...].func1
//	the second `func init()`      literal         -> init.1.func1
//	var x = func() { … }          var initializer -> init.func1
//
// The counter is per declaring function: its direct literals in source order, each nested literal numbered within its
// parent. Literals in package-level var initializers share one package counter under the name `init`, numbered in
// INITIALIZATION order — types.Info.InitOrder, dependency order — not source order: a var declared first whose
// initializer reads a later one takes the later number (measured across two files). A `func init` is numbered among
// the package's `func init` declarations in compile order, which is pkg.Syntax order.
//
// In a generic function, Go also makes a function of its own for a VALUE that depends on the type parameters: a method
// value `b.Ptr` of a `*B[T]` or of a `T`, a method expression `(*B[T]).Ptr` and an instance `id[T]`. Each takes a number
// of the same counter, so a literal after it has the number Go gives it, and the lambda of such a value has Go's name.
//
// The name is the DECLARED one, Go's name with inlining off: Go renames a literal by its inlining (a literal in a method
// inlined into main is main.main.(*T).M.func1), which no conversion can predict. A literal this pass names nothing for
// is emitted without the attribute and the runtime falls back to the name it derives from the frame.

// packageFuncLitGoNames maps each function literal of the package being converted to its Go name without the package.
// Filled by collectFuncLitGoNames, which every driver runs from collectMovedInitVars, and reset per package.
var packageFuncLitGoNames = map[*ast.FuncLit]string{}

// packageClosureValueNames maps the selection of each method value and method expression that Go makes a function of its
// own, in a generic function, to that function's name: `g[...].func2`.
var packageClosureValueNames = map[*types.Selection]string{}

// keptRangeBody is the Go name of the body of a range-over-func loop kept on the coroutine, which has no function of
// its own here, and the Go name of the function literal whose method it is part of ("" for a declaration's).
type keptRangeBody struct{ name, holder string }

// packageKeptRangeBodies maps each kept loop of the package being converted to its body's names.
var packageKeptRangeBodies = map[*ast.RangeStmt]keptRangeBody{}

// packagePanicThunkNames maps each `defer panic(v)` of the package being converted to the Go name of its wrapper,
// without the package. Go compiles the statement into a closure, `<outer>.deferwrap<n>`, that a traceback shows because
// its callee is the panic (every other such wrapper is left out of one). Filled and reset with packageFuncLitGoNames.
var packagePanicThunkNames = map[*ast.DeferStmt]string{}

// collectFuncLitGoNames names every function literal in syntax, the whole package as the compiler sees it (a test
// variant's syntax holds its production files too, which is the file set Go numbers a test binary's literals over).
func collectFuncLitGoNames(info *types.Info, syntax []*ast.File) {
	names := map[*ast.FuncLit]string{}
	kept := map[*ast.RangeStmt]keptRangeBody{}
	values := map[*types.Selection]string{}
	thunks := map[*ast.DeferStmt]string{}
	initIndex := 0

	for _, file := range syntax {
		for _, decl := range file.Decls {
			funcDecl, ok := decl.(*ast.FuncDecl)

			if !ok || funcDecl.Body == nil {
				continue
			}

			outer := funcDeclGoName(info, funcDecl)

			if funcDecl.Recv == nil && funcDecl.Name.Name == "init" {
				outer = "init." + strconv.Itoa(initIndex)
				initIndex++
			}

			if outer == "" {
				continue
			}

			counter, ranges := 0, 0
			numberFuncLits(info, funcDecl.Body, false, outer, ".func", "", &counter, &ranges, names, kept, values)
			namePanicThunks(info, funcDecl.Body, outer, thunks)
		}
	}

	if info != nil {
		counter, ranges := 0, 0

		for _, initializer := range info.InitOrder {
			if initializer.Rhs != nil {
				numberFuncLits(info, initializer.Rhs, true, "init", ".func", "", &counter, &ranges, names, kept, values)
			}
		}
	}

	for lit, name := range names {
		if !isRangeFuncLit(lit) {
			namePanicThunks(info, lit.Body, name, thunks)
		}
	}

	packageLock.Lock()
	packagePanicThunkNames = thunks
	packageFuncLitGoNames = names
	packageKeptRangeBodies = kept
	packageClosureValueNames = values
	packageLock.Unlock()
}

// namePanicThunks names the wrapper of each `defer panic(v)` standing directly in body, the body of the function Go
// calls outer. Go numbers a function's wrapped go and defer statements together, in source order; a nested literal has
// a count of its own, and the body of a range-over-func loop counts with the function around it. A statement in code Go
// drops is not counted (inspectLive).
func namePanicThunks(info *types.Info, body *ast.BlockStmt, outer string, thunks map[*ast.DeferStmt]string) {
	if info == nil {
		return
	}

	wrapped := 0

	inspectLive(info, body, func(node ast.Node) bool {
		switch stmt := node.(type) {
		case *ast.FuncLit:
			return isRangeFuncLit(stmt)
		case *ast.GoStmt:
			if goWrapsCall(info, stmt.Call) {
				wrapped++
			}
		case *ast.DeferStmt:
			if goWrapsCall(info, stmt.Call) {
				wrapped++

				if ident, ok := ast.Unparen(stmt.Call.Fun).(*ast.Ident); ok && info.Uses[ident] == types.Universe.Lookup("panic") {
					thunks[stmt] = outer + ".deferwrap" + strconv.Itoa(wrapped)
				}
			}
		}

		return true
	})
}

// inspectLive is ast.Inspect over the code Go compiles: its front end drops the branch a constant condition rules out and
// the statements after a terminating one before it numbers a function's wrapped calls (cmd/compile/internal/noder,
// writer.go: stmts, ifStmt, forStmt, switchStmt).
func inspectLive(info *types.Info, root ast.Node, visit func(ast.Node) bool) {
	walk := func(nodes ...ast.Node) {
		for _, node := range nodes {
			if node != nil {
				inspectLive(info, node, visit)
			}
		}
	}

	statements := func(list []ast.Stmt) {
		lastLabel := -1

		for i, stmt := range list {
			if _, labeled := stmt.(*ast.LabeledStmt); labeled {
				lastLabel = i
			}
		}

		dead := false

		for i, stmt := range list {
			if dead && i > lastLabel {
				continue
			}

			walk(stmt)
			dead = goDropsWhatFollows(info, stmt)
		}
	}

	ast.Inspect(root, func(node ast.Node) bool {
		if node == nil || !visit(node) {
			return false
		}

		switch stmt := node.(type) {
		case *ast.BlockStmt:
			statements(stmt.List)
			return false
		case *ast.CaseClause:
			for _, expr := range stmt.List {
				walk(expr)
			}

			statements(stmt.Body)
			return false
		case *ast.CommClause:
			walk(stmt.Comm)
			statements(stmt.Body)
			return false
		case *ast.IfStmt:
			cond := staticBool(info, stmt.Cond)
			walk(stmt.Init, stmt.Cond)

			if cond >= 0 {
				walk(stmt.Body)
			}

			if cond <= 0 {
				walk(stmt.Else)
			}

			return false
		case *ast.ForStmt:
			if stmt.Cond != nil && staticBool(info, stmt.Cond) < 0 {
				walk(stmt.Init, stmt.Cond)
				return false
			}
		case *ast.SwitchStmt:
			if target, constant := constantSwitchTarget(info, stmt); constant {
				walk(stmt.Init, stmt.Tag)

				if target != nil {
					statements(target.Body)
				}

				return false
			}
		}

		return true
	})
}

// staticBool is the compiler's own reading of a condition: 1 always true, -1 always false, 0 unknown.
func staticBool(info *types.Info, cond ast.Expr) int {
	if value := info.Types[cond].Value; value != nil && value.Kind() == constant.Bool {
		if constant.BoolVal(value) {
			return 1
		}

		return -1
	}

	switch expr := cond.(type) {
	case *ast.UnaryExpr:
		if expr.Op == token.NOT {
			return -staticBool(info, expr.X)
		}
	case *ast.BinaryExpr:
		if expr.Op != token.LAND && expr.Op != token.LOR {
			return 0
		}

		// The value that decides the operator alone: false for &&, true for ||.
		decides := -1

		if expr.Op == token.LOR {
			decides = 1
		}

		x := staticBool(info, expr.X)

		if x == decides {
			return x
		}

		if y := staticBool(info, expr.Y); x == -decides || y == decides {
			return y
		}
	}

	return 0
}

// goDropsWhatFollows answers the compiler's terminates (writer.go): the statements after this one are dropped, up to the
// last label of the list.
func goDropsWhatFollows(info *types.Info, stmt ast.Stmt) bool {
	switch stmt := stmt.(type) {
	case *ast.BranchStmt:
		return stmt.Tok == token.GOTO
	case *ast.ReturnStmt:
		return true
	case *ast.ExprStmt:
		if call, ok := ast.Unparen(stmt.X).(*ast.CallExpr); ok {
			ident, ok := ast.Unparen(call.Fun).(*ast.Ident)
			return ok && info.Uses[ident] == types.Universe.Lookup("panic")
		}
	case *ast.IfStmt:
		cond := staticBool(info, stmt.Cond)
		return (cond < 0 || goDropsWhatFollows(info, stmt.Body)) &&
			(cond > 0 || stmt.Else != nil && goDropsWhatFollows(info, stmt.Else))
	case *ast.BlockStmt:
		for i := len(stmt.List) - 1; i >= 0; i-- {
			if _, empty := stmt.List[i].(*ast.EmptyStmt); !empty {
				return goDropsWhatFollows(info, stmt.List[i])
			}
		}
	}

	return false
}

// constantSwitchTarget answers the one clause the compiler keeps of a switch whose tag is constant (none is nil), and
// false where it keeps them all: the tag or a case before the match is not constant, or the match falls through.
func constantSwitchTarget(info *types.Info, stmt *ast.SwitchStmt) (*ast.CaseClause, bool) {
	tag := constant.MakeBool(true)

	if stmt.Tag != nil {
		if tag = info.Types[stmt.Tag].Value; tag == nil {
			return nil, false
		}
	}

	var target *ast.CaseClause

clauses:
	for _, node := range stmt.Body.List {
		clause := node.(*ast.CaseClause)

		if clause.List == nil {
			target = clause
		}

		for _, expr := range clause.List {
			value := info.Types[expr].Value

			if value == nil {
				return nil, false
			}

			if constant.Compare(tag, token.EQL, value) {
				target = clause
				break clauses
			}
		}
	}

	if target != nil && len(target.Body) > 0 {
		last := target.Body[len(target.Body)-1]

		for labeled, ok := last.(*ast.LabeledStmt); ok; labeled, ok = last.(*ast.LabeledStmt) {
			last = labeled.Stmt
		}

		if branch, ok := last.(*ast.BranchStmt); ok && branch.Tok == token.FALLTHROUGH {
			return nil, false
		}
	}

	return target, true
}

// goWrapsCall answers whether Go compiles a go or defer statement's call into a wrapper closure: every call but that of
// a function value or a function with neither parameters nor results (typecheck.normalizeGoDeferCall). A method call and
// a builtin are wrapped.
func goWrapsCall(info *types.Info, call *ast.CallExpr) bool {
	fun := ast.Unparen(call.Fun)

	if ident, ok := fun.(*ast.Ident); ok {
		if _, builtin := info.Uses[ident].(*types.Builtin); builtin {
			return true
		}
	}

	if selector, ok := fun.(*ast.SelectorExpr); ok {
		if selection := info.Selections[selector]; selection != nil && selection.Kind() == types.MethodVal {
			return true
		}
	}

	// An instance of a generic function is not a plain function name to the compiler, so it is wrapped.
	var generic ast.Expr

	switch instance := fun.(type) {
	case *ast.IndexExpr:
		generic = ast.Unparen(instance.X)
	case *ast.IndexListExpr:
		generic = ast.Unparen(instance.X)
	}

	if selector, ok := generic.(*ast.SelectorExpr); ok {
		generic = selector.Sel
	}

	if ident, ok := generic.(*ast.Ident); ok {
		if _, instantiated := info.Instances[ident]; instantiated {
			return true
		}
	}

	funType := info.TypeOf(fun)

	if funType == nil {
		return true
	}

	signature, ok := funType.Underlying().(*types.Signature)

	return !ok || signature.Params().Len()+signature.Results().Len() > 0
}

// panicThunkGoName answers the Go name recorded for the wrapper of deferStmt, or "" where it is not a `defer panic(v)`.
func panicThunkGoName(deferStmt *ast.DeferStmt) string {
	packageLock.Lock()
	defer packageLock.Unlock()

	return packagePanicThunkNames[deferStmt]
}

// numberFuncLits names the function literals directly under root `<outer><infix><n>`, counting n on from *counter in
// source order, and each literal nested directly in one of them `<its name>.<m>`, m counting from 1 within that
// literal. root itself is one of them when self is set: a var initializer can be a literal.
//
// The body of a lowered range-over-func loop is a literal of the pass that lowered it (rangeFuncLowering.go), and Go
// names it apart: `<outer>-range<n>`, n counting the function's range bodies on from *ranges, nested ones included.
// A literal inside a range body is named as if it stood in the function itself, so the walk reads through it. A
// range-over-func loop the pass kept on the coroutine has no literal, but Go numbers its body all the same, so the
// kept loop takes its number in source order and the lowered loops after it, or inside it, keep Go's numbers. Its
// name goes into kept with holder, the Go name of the literal whose method the body is part of ("" for the
// declaration's own), so that a frame on the body's lines can answer it (GoPositionMapAttribute.RangeBodies).
func numberFuncLits(info *types.Info, root ast.Node, self bool, outer, infix, holder string, counter, ranges *int,
	names map[*ast.FuncLit]string, kept map[*ast.RangeStmt]keptRangeBody, values map[*types.Selection]string) {
	called := map[ast.Node]bool{}
	generic := info != nil && strings.Contains(outer, "[...]")

	ast.Inspect(root, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			called[ast.Unparen(call.Fun)] = true
			return true
		}

		if expr, ok := node.(ast.Expr); ok && generic {
			if isDerivedInstance(info, expr) {
				if !called[expr] {
					*counter++
				}

				return false // a name and its type arguments hold no literal
			}

			if selectorExpr, ok := expr.(*ast.SelectorExpr); ok {
				if selection := info.Selections[selectorExpr]; isDerivedMethod(selection) && (selection.Kind() == types.MethodExpr || !called[expr]) {
					// The receiver is evaluated first, and a literal in it takes the earlier number.
					numberFuncLits(info, selectorExpr.X, true, outer, infix, holder, counter, ranges, names, kept, values)
					*counter++
					values[selection] = outer + infix + strconv.Itoa(*counter)

					return false
				}
			}
		}

		if rangeStmt, ok := node.(*ast.RangeStmt); ok && info != nil {
			if t := info.TypeOf(rangeStmt.X); rangeFuncYieldSignature(t) != nil || rangeFuncTypeParamOverFunc(t) {
				*ranges++
				kept[rangeStmt] = keptRangeBody{name: outer + "-range" + strconv.Itoa(*ranges), holder: holder}

				// Go rewrites the loop into a call of what it ranges over, so `range b.All` makes no method value.
				called[ast.Unparen(rangeStmt.X)] = true
			}

			return true
		}

		lit, ok := node.(*ast.FuncLit)

		if !ok || node == root && !self {
			return true
		}

		if isRangeFuncLit(lit) {
			*ranges++
			names[lit] = outer + "-range" + strconv.Itoa(*ranges)
			numberFuncLits(info, lit.Body, false, outer, infix, names[lit], counter, ranges, names, kept, values)

			return false
		}

		*counter++
		name := outer + infix + strconv.Itoa(*counter)
		names[lit] = name

		nested, nestedRanges := 0, 0
		numberFuncLits(info, lit, false, name, ".", name, &nested, &nestedRanges, names, kept, values)

		return false // the recursion above owns this literal's children
	})
}

// isDerivedInstance reports whether expr names an instance of a generic function whose type arguments depend on the type
// parameters of the function that expr stands in, written out (`id[T]`, `pkg.Clone[[]T]`) or inferred (`id`).
func isDerivedInstance(info *types.Info, expr ast.Expr) bool {
	switch index := expr.(type) {
	case *ast.IndexExpr:
		expr = ast.Unparen(index.X)
	case *ast.IndexListExpr:
		expr = ast.Unparen(index.X)
	}

	if selectorExpr, ok := expr.(*ast.SelectorExpr); ok {
		expr = selectorExpr.Sel
	}

	ident, ok := expr.(*ast.Ident)

	if !ok {
		return false
	}

	instance, ok := info.Instances[ident]

	if _, isFunc := info.Uses[ident].(*types.Func); !ok || !isFunc {
		return false
	}

	return anyDerived(instance.TypeArgs)
}

// isDerivedMethod reports whether selection is a method value or a method expression whose receiver, the type that
// declares the method, depends on the type parameters of the function the selection stands in. A method of an interface is
// none: Go has one wrapper for it, as it has for a type without type arguments. A method expression of a type parameter,
// `T.M`, is the method itself.
func isDerivedMethod(selection *types.Selection) bool {
	if selection == nil || selection.Kind() == types.FieldVal {
		return false
	}

	if _, ok := types.Unalias(selection.Recv()).(*types.TypeParam); ok {
		return selection.Kind() == types.MethodVal
	}

	recv := types.Unalias(selection.Obj().Type().(*types.Signature).Recv().Type())

	if pointer, ok := recv.(*types.Pointer); ok {
		recv = types.Unalias(pointer.Elem())
	}

	named, ok := recv.(*types.Named)

	return ok && !types.IsInterface(named) && anyDerived(named.TypeArgs())
}

// anyDerived reports whether a type argument depends on the type parameters of the function it is written in.
func anyDerived(typeArgs *types.TypeList) bool {
	for i := range typeArgs.Len() {
		if isDerivedType(typeArgs.At(i), map[types.Type]bool{}) {
			return true
		}
	}

	return false
}

// isDerivedType reports whether t uses a type parameter, or a type declared in a function: a local type of a generic
// function is another type in each instance, whether or not it names a type parameter. The caller's names are only counted
// in a generic function, where such a type is that function's own.
func isDerivedType(t types.Type, seen map[types.Type]bool) bool {
	t = types.Unalias(t)

	if seen[t] {
		return false
	}

	seen[t] = true

	switch typed := t.(type) {
	case *types.TypeParam:
		return true
	case *types.Named:
		if pkg := typed.Obj().Pkg(); pkg != nil && typed.Obj().Parent() != nil && typed.Obj().Parent() != pkg.Scope() {
			return true
		}

		return anyDerived(typed.TypeArgs())
	case *types.Map:
		return isDerivedType(typed.Key(), seen) || isDerivedType(typed.Elem(), seen)
	case interface{ Elem() types.Type }:
		return isDerivedType(typed.Elem(), seen)
	case *types.Signature:
		for _, tuple := range []*types.Tuple{typed.Params(), typed.Results()} {
			for i := range tuple.Len() {
				if isDerivedType(tuple.At(i).Type(), seen) {
					return true
				}
			}
		}
	case *types.Struct:
		for i := range typed.NumFields() {
			if isDerivedType(typed.Field(i).Type(), seen) {
				return true
			}
		}
	}

	return literalMentionsTypeParam(t)
}

// closureValueGoName answers the name of the function that Go makes of the method value or method expression, or "".
func closureValueGoName(selection *types.Selection) string {
	packageLock.Lock()
	defer packageLock.Unlock()

	return packageClosureValueNames[selection]
}

// funcDeclGoName spells a declaration the way Go names it in a literal's name: `outer`, `Map[...]`, `(*ring).init`,
// `gauge.Name`, `(*List[...]).Push`. A blank function, or a receiver whose type is not a plain (possibly generic) type
// name, answers "". The receiver is read from the type checker when info has the method (receiverGoName), and from
// the syntax otherwise.
func funcDeclGoName(info *types.Info, funcDecl *ast.FuncDecl) string {
	name := funcDecl.Name.Name

	if name == "_" {
		return ""
	}

	if funcDecl.Type.TypeParams != nil && funcDecl.Type.TypeParams.NumFields() > 0 {
		name += "[...]"
	}

	if funcDecl.Recv == nil || len(funcDecl.Recv.List) == 0 {
		return name
	}

	if receiver, ok := receiverGoName(info, funcDecl); ok {
		return receiver + "." + name
	}

	recvType := ast.Unparen(funcDecl.Recv.List[0].Type)
	pointer := false

	if star, ok := recvType.(*ast.StarExpr); ok {
		pointer = true
		recvType = ast.Unparen(star.X)
	}

	generic := false

	switch index := recvType.(type) {
	case *ast.IndexExpr:
		generic = true
		recvType = index.X
	case *ast.IndexListExpr:
		generic = true
		recvType = index.X
	}

	ident, ok := recvType.(*ast.Ident)

	if !ok {
		return ""
	}

	receiver := ident.Name

	if generic {
		receiver += "[...]"
	}

	if pointer {
		receiver = "(*" + receiver + ")"
	}

	return receiver + "." + name
}

// receiverGoName spells a method's receiver type as Go names it: by the defined type the receiver denotes. A receiver
// written through an alias is named by the type the method belongs to, as Go names it: `func (p NodePtr) M()` with
// `type NodePtr = *Node` and `func (n *AttrNode) M()` with `type AttrNode = Node` are both `(*Node).M`, where the
// receiver's syntax names the alias. It answers false when info does not have the method or its receiver is not a
// defined type, and the syntax decides.
func receiverGoName(info *types.Info, funcDecl *ast.FuncDecl) (string, bool) {
	if info == nil {
		return "", false
	}

	function, ok := info.Defs[funcDecl.Name].(*types.Func)

	if !ok || function.Signature().Recv() == nil {
		return "", false
	}

	recvType := types.Unalias(function.Signature().Recv().Type())
	pointer := false

	if star, ok := recvType.(*types.Pointer); ok {
		pointer = true
		recvType = types.Unalias(star.Elem())
	}

	named, ok := recvType.(*types.Named)

	if !ok {
		return "", false
	}

	receiver := named.Obj().Name()

	if named.Origin().TypeParams().Len() > 0 {
		receiver += "[...]"
	}

	if pointer {
		receiver = "(*" + receiver + ")"
	}

	return receiver, true
}

// funcLitGoName answers the Go name recorded for funcLit, or "" when the package pass named nothing for it.
func funcLitGoName(funcLit *ast.FuncLit) string {
	packageLock.Lock()
	defer packageLock.Unlock()

	return packageFuncLitGoNames[funcLit]
}

// litAttributePrefix is the attribute list every convFuncLit emission site writes ahead of a literal's lambda or local
// function: the literal's [GoFunc] name, after the no-inlining mark when the literal needs one (litNoInliningPrefix),
// in one list. C#'s lambda-attribute grammar places the list before everything else, including an explicit return type.
func (v *Visitor) litAttributePrefix(funcLit *ast.FuncLit, asIterator bool) string {
	var attributes []string

	// A literal written as a C# iterator (asIterator) is a method that only makes the object its body runs in
	// (MoveNext), so no frame of it is ever on a stack for the mark to keep (pullIterator.go). A literal that
	// qualifies and is still written as a lambda, for a `ref` local or a span it holds, keeps the mark.
	if !asIterator && v.litNoInliningPrefix(funcLit) != "" {
		attributes = append(attributes, "MethodImpl(MethodImplOptions.NoInlining)")
	}

	if name := funcLitGoName(funcLit); name != "" {
		attributes = append(attributes, "GoFunc("+csharpStringLiteral(name)+")")
	}

	// A literal's array results state their dims on its RETURN value: `[return: GoSigDims("func()([3])")] () => …`.
	// golib reads it off the lambda's method (GoReflect.FuncSigDims), as a declaration's results are read off
	// go2cs-gen's record.
	returnList := ""

	if signature, ok := v.info.TypeOf(funcLit).(*types.Signature); ok {
		returnList = returnSigDimsAttribute(signature)
	}

	if len(attributes) == 0 {
		return returnList
	}

	prefix := "["

	for i, attribute := range attributes {
		if i > 0 {
			prefix += ", "
		}

		prefix += attribute
	}

	return prefix + "] " + returnList
}

// attributedLiteralOpensCollection reports whether the elements of a C# collection expression (the text after its
// `[`) reach a function literal's attribute list before any other bracket. C# reads a `[` that could start an
// attributed lambda by parsing attribute lists from it (Roslyn's LanguageParser.IsPossibleLambdaExpression): each
// list ends at the first `[` or `]` it meets unless a token the surrounding context stops at comes first (a `new`
// does; a `default`, a `(` or a literal's own `[` does not), and when the last list it consumed is the literal's
// own, the lambda after it makes the whole collection read as that lambda. internal/profile's decoder tables,
// `[default, [GoFunc("init.func1")] (ж<buffer> b, message m) => {…}, …]`, failed that way (CS1001). Such a
// collection keeps the `new T[]{…}` form, whose braces are never read as attributes; the rule is the first bracket,
// not the context, so it does not depend on which tokens a context happens to stop at.
//
// Parentheses are read as an attribute's argument list and consumed whole, so a bracket inside them does not end the
// list: `[k(a[0]), [GoFunc("f.func1")] (nint v) => v]` fails too, and so does a method expression's wrapped lambda ahead
// of the literal. An element after the first that itself opens with `(` ends the attributes: no attribute starts there.
//
// A method value's lambda, `[GoWrapper("T.M-fm")] () => …`, is an element as a literal is. A method expression's stands
// inside the parentheses of its cast.
func attributedLiteralOpensCollection(elements string) bool {
	depth, elementStart := 0, false

	for i := 0; i < len(elements); i++ {
		switch rest := elements[i:]; {
		case strings.HasPrefix(rest, "//"):
			if end := strings.IndexByte(rest, '\n'); end >= 0 {
				i += end
			} else {
				return false
			}
		case strings.HasPrefix(rest, "/*"):
			if end := strings.Index(rest[2:], "*/"); end >= 0 {
				i += end + 3
			} else {
				return false
			}
		case strings.HasPrefix(rest, `"""`):
			if end := strings.Index(rest[3:], `"""`); end >= 0 {
				i += end + 5
			} else {
				return false
			}
		case rest[0] == '"' || rest[0] == '\'':
			verbatim := rest[0] == '"' && i > 0 && (elements[i-1] == '@' || i > 1 && elements[i-1] == '$' && elements[i-2] == '@')
			j := 1

			for j < len(rest) {
				if rest[j] == rest[0] {
					if verbatim && j+1 < len(rest) && rest[j+1] == '"' {
						j += 2
						continue
					}

					break
				}

				if rest[j] == '\\' && !verbatim {
					j++
				}

				j++
			}

			i += j
		case rest[0] == '(':
			if depth == 0 {
				elementStart = strings.HasSuffix(strings.TrimRight(elements[:i], " \t\r\n"), ",")
			}

			depth++
		case rest[0] == ')':
			depth--
		case rest[0] == ']':
			if depth <= 0 {
				return false
			}
		case rest[0] == '[':
			if strings.HasPrefix(rest, "[GoFunc(") || strings.HasPrefix(rest, "[MethodImpl(") || depth <= 0 && strings.HasPrefix(rest, "[GoWrapper(") {
				return true
			}

			if depth <= 0 || elementStart {
				return false
			}
		}
	}

	return false
}

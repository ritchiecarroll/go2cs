// sliceWideningWriteRefusals.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The refusal BY NAME of the element-wise []N widening where the callee may write the slice, checked before any file
// is written (docs/phase4/DESIGN-slice-widening-write-refusal.md).
//
// A generic parameter declared []N, N constrained by a method-set interface, given a []*T: convCallExpr passes the
// argument as an element-wise copy through the generated adapter (`widen<ж<T>, I>(all, elemᴛ0 => new TжI(elemᴛ0))`).
// The copy shares each element's box, so method calls reach the caller's objects, but it does not share the slice: an
// element assignment, an append into the backing array, a sort, or a hand-off to anything that does those, writes the
// copy. Go's `reverse(all)` reverses all; the converted program would leave it as it was, with no diagnostic. So a
// site whose callee is not PROVEN read-only for that parameter is refused with GO2CS2006.
//
// The trigger is elementWiseSliceWidening, the one function convCallExpr's emission calls too, so the gate examines
// every argument the emitter widens. The emitter also needs an adapter class for the pair, so it widens a subset of
// the arguments the trigger names; the gate examines them all.

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"math"
	"path/filepath"
	"sort"

	"golang.org/x/tools/go/packages"
)

// elementWiseSliceWidening reports whether argument i of callExpr takes convCallExpr's element-wise []N widening: the
// callee's declared parameter is a slice of a type parameter whose constraint is a method-set interface with methods,
// and the parameter is instantiated here with a slice of a pointer type that implements it. A slice spread into a
// variadic ...N (`names(items...)`) is such an argument too: it binds the whole []N. It returns the type parameter and
// the instantiated pointer element, or nil, nil.
func (v *Visitor) elementWiseSliceWidening(callExpr *ast.CallExpr, i int) (*types.TypeParam, *types.Pointer) {
	if i >= len(callExpr.Args) {
		return nil, nil
	}

	funcSignature := v.getFunctionSignature(callExpr)

	// A written instantiation, `lib.Walk[*item](xs)`, resolves to the INSTANTIATED signature, whose []N already reads
	// []*item; the declared []N is the generic function's own.
	switch ast.Unparen(callExpr.Fun).(type) {
	case *ast.IndexExpr, *ast.IndexListExpr:
		if fn, ok := v.info.ObjectOf(getCallFunIdent(callExpr.Fun)).(*types.Func); ok {
			if generic, ok := fn.Origin().Type().(*types.Signature); ok && generic.TypeParams().Len() > 0 && generic.Recv() == nil {
				funcSignature = generic
			}
		}
	}

	if funcSignature == nil {
		return nil, nil
	}

	spread := callExpr.Ellipsis.IsValid()
	paramType := argumentParameterType(funcSignature, i, spread)

	if paramType == nil {
		return nil, nil
	}

	declSlice, ok := paramType.Underlying().(*types.Slice)

	if !ok {
		return nil, nil
	}

	tp, ok := types.Unalias(declSlice.Elem()).(*types.TypeParam)

	if !ok {
		return nil, nil
	}

	iface, ok := tp.Constraint().Underlying().(*types.Interface)

	if !ok || iface.NumMethods() == 0 || !iface.IsMethodSet() {
		return nil, nil
	}

	var instParam types.Type

	if spread {
		if instSig, ok := v.info.TypeOf(callExpr.Fun).(*types.Signature); ok {
			instParam = argumentParameterType(instSig, i, true)
		}
	} else {
		instParam = v.instantiatedParamType(callExpr, i)
	}

	if instParam == nil {
		return nil, nil
	}

	instSlice, ok := instParam.Underlying().(*types.Slice)

	if !ok {
		return nil, nil
	}

	ptrElem, ok := types.Unalias(instSlice.Elem()).(*types.Pointer)

	if !ok {
		return nil, nil
	}

	// A constraint that names another type parameter (`[T any, M mover[T]]`) is met at the call's own type arguments.
	if constraint := v.wideningConstraint(callExpr, tp); constraint != nil {
		if closed, isInterface := constraint.Underlying().(*types.Interface); isInterface {
			iface = closed
		}
	}

	if !types.Implements(ptrElem, iface) {
		return nil, nil
	}

	return tp, ptrElem
}

// wideningConstraint is the constraint of the type parameter tp as the call instantiates it and as C# names it: closed
// over the call's type arguments where it is generic, and by the lift where it is written in place, whose name is
// another package's when the callee is. It is tp's own constraint where that is a plain named interface.
func (v *Visitor) wideningConstraint(callExpr *ast.CallExpr, tp *types.TypeParam) types.Type {
	funIdent := getCallFunIdent(callExpr.Fun)

	if funIdent == nil {
		return tp.Constraint()
	}

	fn, ok := v.info.ObjectOf(funIdent).(*types.Func)

	if !ok {
		return tp.Constraint()
	}

	signature, ok := fn.Origin().Type().(*types.Signature)
	index := tp.Index()

	if !ok || signature.TypeParams() == nil || index >= signature.TypeParams().Len() || signature.TypeParams().At(index) != tp {
		return tp.Constraint()
	}

	if _, constraint, ok := v.nonSelfConstraintShape(signature.TypeParams(), v.info.Instances[funIdent].TypeArgs, index); ok && constraint.resolved {
		return constraint.constraint
	}

	return tp.Constraint()
}

// sliceWideningSite is one argument the trigger names, with the callee's verdict for the receiving parameter.
type sliceWideningSite struct {
	position token.Position // the widened argument
	arg      string         // the argument as written
	text     string         // the diagnostic text; empty when the callee is proven read-only
}

// sliceWideningRefusal is the error refuseSliceWideningWrites returns: one canonical diagnostic per refused site.
type sliceWideningRefusal struct {
	pkgPath string
	sites   []sliceWideningSite
}

func (refusal *sliceWideningRefusal) Error() string {
	return fmt.Sprintf("package %s passes a slice through the element-wise []N widening where the copy may not stay the caller's slice (%d site(s)); see the %s diagnostics",
		refusal.pkgPath, len(refusal.sites), diagnosticSliceWideningRefused)
}

// report prints each refused site as a canonical diagnostic.
func (refusal *sliceWideningRefusal) report() {
	for _, site := range refusal.sites {
		reportDiagnostic(site.position.String(), diagnosticSliceWideningRefused, site.text)
	}
}

// refuseSliceWideningWrites finds every widened argument whose callee may write it or keep it past the call, and every
// widened call a defer or go statement runs later. It returns nil when there is none.
func refuseSliceWideningWrites(pkg *packages.Package) *sliceWideningRefusal {
	var refused []sliceWideningSite

	for _, site := range sliceWideningSites(pkg) {
		if site.text != "" {
			refused = append(refused, site)
		}
	}

	if len(refused) == 0 {
		return nil
	}

	return &sliceWideningRefusal{pkgPath: pkg.PkgPath, sites: refused}
}

// sliceWideningSites is every argument in the package that elementWiseSliceWidening names and the call copies, in source
// order, each with its verdict. An argument whose type parameter renders as the box (sliceWideningRoute's wideningNone)
// passes the caller's slice itself, so there is no copy to refuse.
func sliceWideningSites(pkg *packages.Package) []sliceWideningSite {
	if pkg.TypesInfo == nil {
		return nil
	}

	v := newGenericRouteVisitor(pkg)
	analysis := newSliceWriteAnalysis(pkg)

	var sites []sliceWideningSite

	// A call a defer or go statement runs: its arguments, the widened copy among them, are evaluated when the statement
	// runs and the call reads them later, after writes of the caller's that the copy does not see.
	later := map[*ast.CallExpr]string{}

	for _, file := range pkg.Syntax {
		ast.Inspect(file, func(node ast.Node) bool {
			switch stmt := node.(type) {
			case *ast.DeferStmt:
				later[stmt.Call] = "defer"
			case *ast.GoStmt:
				later[stmt.Call] = "go"
			}

			callExpr, ok := node.(*ast.CallExpr)

			if !ok {
				return true
			}

			for i, arg := range callExpr.Args {
				tp, _ := v.elementWiseSliceWidening(callExpr, i)

				if tp == nil || v.sliceWideningRoute(callExpr, tp) == wideningNone {
					continue
				}

				site := sliceWideningSite{position: pkg.Fset.Position(arg.Pos()), arg: types.ExprString(arg)}
				callee, _ := pkg.TypesInfo.Uses[calleeIdent(callExpr.Fun)].(*types.Func)

				var write string

				if keyword, ok := later[callExpr]; ok {
					name := types.ExprString(callExpr.Fun)

					if callee != nil {
						name = analysis.funcName(callee)
					}

					site.text = fmt.Sprintf("%s(...) receives %s as []%s in a %s statement: the widened copy is made when the statement runs, and the call reads it later, after writes to %s that the copy does not see",
						name, site.arg, tp.Obj().Name(), keyword, site.arg)

					sites = append(sites, site)
					continue
				}

				if callee == nil {
					write = "it is not a declared function, so its use of the slice is not known"
				} else {
					write = analysis.sliceArgWrite(callee.Origin(), i)
				}

				if write != "" {
					name := analysis.funcName(callee)
					site.text = fmt.Sprintf("%s(...) receives %s as []%s; %s may write it or keep it past the call: %s",
						name, site.arg, tp.Obj().Name(), name, write)
				} else if callback := analysis.callbackBeforeRead(callee.Origin(), i); callback != "" {
					name := analysis.funcName(callee)
					site.text = fmt.Sprintf("%s(...) receives %s as []%s; %s runs code its caller supplies and then reads the copy, which a write that code makes to %s does not reach: %s",
						name, site.arg, tp.Obj().Name(), name, site.arg, callback)
				}

				sites = append(sites, site)
			}

			return true
		})
	}

	sites = append(sites, funcValueWideningSites(pkg, v, analysis)...)

	sort.SliceStable(sites, func(a, b int) bool {
		if sites[a].position.Filename != sites[b].position.Filename {
			return sites[a].position.Filename < sites[b].position.Filename
		}

		return sites[a].position.Offset < sites[b].position.Offset
	})

	return sites
}

// calleeIdent is the identifier naming a call's function, through a selector, an explicit instantiation or
// parentheses; nil for any other callee expression.
func calleeIdent(fun ast.Expr) *ast.Ident {
	switch expr := fun.(type) {
	case *ast.Ident:
		return expr
	case *ast.SelectorExpr:
		return expr.Sel
	case *ast.IndexExpr:
		return calleeIdent(expr.X)
	case *ast.IndexListExpr:
		return calleeIdent(expr.X)
	case *ast.ParenExpr:
		return calleeIdent(expr.X)
	}

	return nil
}

// sliceParamKey names one parameter of one function declaration.
type sliceParamKey struct {
	fn    *types.Func
	index int
}

// noCycleDepth is the cycle depth of a verdict that assumed nothing about a function still being analysed.
const noCycleDepth = math.MaxInt

// sliceWriteAnalysis answers, for a function and one of its parameters, whether every use of that parameter in the
// function's body (closures included) is proven a READ of the caller's slice, following the slice through statically
// called declared functions. Anything not proven is a write. The rules are DESIGN-slice-widening-write-refusal.md's
// section 3.
type sliceWriteAnalysis struct {
	root  *packages.Package
	fset  *token.FileSet
	decls map[*types.Package]map[*types.Func]*ast.FuncDecl
	infos map[*types.Package]*types.Info
	memo  map[sliceParamKey]string
	depth map[sliceParamKey]int
}

func newSliceWriteAnalysis(root *packages.Package) *sliceWriteAnalysis {
	return &sliceWriteAnalysis{
		root:  root,
		fset:  root.Fset,
		decls: map[*types.Package]map[*types.Func]*ast.FuncDecl{},
		infos: map[*types.Package]*types.Info{},
		memo:  map[sliceParamKey]string{},
		depth: map[sliceParamKey]int{},
	}
}

// sliceArgWrite is "" when fn is proven read-only for its parameter index, else the first use that is not.
func (analysis *sliceWriteAnalysis) sliceArgWrite(fn *types.Func, index int) string {
	write, _ := analysis.classify(fn, index)
	return write
}

// funcName is fn's name as a diagnostic names it: qualified by its package when that is not the one converting.
func (analysis *sliceWriteAnalysis) funcName(fn *types.Func) string {
	if fn == nil {
		return "the callee"
	}

	if fn.Pkg() != nil && fn.Pkg() != analysis.root.Types {
		return fn.Pkg().Name() + "." + fn.Name()
	}

	return fn.Name()
}

// at is a position as a write reason names it: the file's base name and the line.
func (analysis *sliceWriteAnalysis) at(node ast.Node) string {
	position := analysis.fset.Position(node.Pos())
	return fmt.Sprintf("%s:%d", filepath.Base(position.Filename), position.Line)
}

// classify returns fn's verdict for its parameter index, and the smallest analysis depth of any function still being
// analysed that the verdict ASSUMED read-only (noCycleDepth when it assumed none). A recursive cycle adds no write of
// its own, so a parameter that reaches itself again is assumed read-only there; a read-only verdict that rests on an
// assumption about a function deeper in the cycle than itself is not memoised, because that function may still turn
// out to write. A write is a write whatever was assumed, and is always memoised.
func (analysis *sliceWriteAnalysis) classify(fn *types.Func, index int) (string, int) {
	key := sliceParamKey{fn, index}

	if write, ok := analysis.memo[key]; ok {
		return write, noCycleDepth
	}

	if depth, ok := analysis.depth[key]; ok {
		return "", depth
	}

	decl, info := analysis.source(fn)

	if decl == nil || decl.Body == nil || info == nil {
		write := fmt.Sprintf("the body of %s is not available to show it only reads the slice", analysis.funcName(fn))
		analysis.memo[key] = write
		return write, noCycleDepth
	}

	params := fn.Type().(*types.Signature).Params()

	if index >= params.Len() {
		write := fmt.Sprintf("%s has no parameter %d", analysis.funcName(fn), index)
		analysis.memo[key] = write
		return write, noCycleDepth
	}

	myDepth := len(analysis.depth)
	analysis.depth[key] = myDepth
	defer delete(analysis.depth, key)

	param := params.At(index)
	write, low := "", noCycleDepth

	var stack []ast.Node

	ast.Inspect(decl.Body, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]
			return false
		}

		if write != "" {
			return false
		}

		stack = append(stack, node)

		if ident, ok := node.(*ast.Ident); ok && info.Uses[ident] == param {
			useWrite, useLow := analysis.useWrite(info, stack)

			// A write is named before a read that is kept past the call: both refuse, and the write is the sharper reason.
			if useWrite == "" {
				useWrite = analysis.keptPastCall(stack)
			}

			write = useWrite
			low = min(low, useLow)
		}

		return true
	})

	if write != "" || low >= myDepth {
		analysis.memo[key] = write
		return write, noCycleDepth
	}

	return write, low
}

// source is fn's declaration and the types.Info that types it, from the package being converted or any package the
// load reached (the driver loads with LoadAllSyntax, so every dependency carries syntax). Nil when there is none.
func (analysis *sliceWriteAnalysis) source(fn *types.Func) (*ast.FuncDecl, *types.Info) {
	owner := fn.Pkg()

	if owner == nil {
		return nil, nil
	}

	decls, cached := analysis.decls[owner]

	if !cached {
		decls = map[*types.Func]*ast.FuncDecl{}

		if loaded := loadedPackageInGraph(analysis.root, owner); loaded != nil && loaded.TypesInfo != nil {
			for _, file := range loaded.Syntax {
				for _, decl := range file.Decls {
					if funcDecl, ok := decl.(*ast.FuncDecl); ok {
						if object, ok := loaded.TypesInfo.Defs[funcDecl.Name].(*types.Func); ok {
							decls[object] = funcDecl
						}
					}
				}
			}

			analysis.infos[owner] = loaded.TypesInfo
		}

		analysis.decls[owner] = decls
	}

	return decls[fn], analysis.infos[owner]
}

// loadedPackageInGraph is the loaded package whose types are target, searched from root through every import,
// transitively; nil when the load did not reach it.
func loadedPackageInGraph(root *packages.Package, target *types.Package) *packages.Package {
	seen := map[*packages.Package]bool{}
	queue := []*packages.Package{root}

	for len(queue) > 0 {
		pkg := queue[0]
		queue = queue[1:]

		if seen[pkg] {
			continue
		}

		seen[pkg] = true

		if pkg.Types == target {
			return pkg
		}

		paths := make([]string, 0, len(pkg.Imports))

		for path := range pkg.Imports {
			paths = append(paths, path)
		}

		sort.Strings(paths)

		for _, path := range paths {
			queue = append(queue, pkg.Imports[path])
		}
	}

	return nil
}

// keptPastCall is "" when the use of the parameter at the top of stack runs during the call, else how it may run after
// the call returns: inside a go statement, or inside a closure that is not called where it is written. A use that runs
// later reads the widened copy after the caller's writes that the copy does not see (Go's closure reads them).
func (analysis *sliceWriteAnalysis) keptPastCall(stack []ast.Node) string {
	for k := len(stack) - 2; k >= 0; k-- {
		switch node := stack[k].(type) {
		case *ast.GoStmt:
			return "it is used in a go statement at " + analysis.at(node)
		case *ast.FuncLit:
			if k > 0 {
				if call, ok := stack[k-1].(*ast.CallExpr); ok && call.Fun == node {
					continue
				}
			}

			return "it is captured by a closure at " + analysis.at(node) + " that may run after the call returns"
		}
	}

	return ""
}

// useWrite is "" when the use of the parameter at the top of stack is proven a read, else what it is, with the cycle
// depth of any verdict it borrowed from a callee.
func (analysis *sliceWriteAnalysis) useWrite(info *types.Info, stack []ast.Node) (string, int) {
	ident := stack[len(stack)-1].(*ast.Ident)
	parent := stack[len(stack)-2]

	var grandparent ast.Node

	if len(stack) >= 3 {
		grandparent = stack[len(stack)-3]
	}

	switch parent := parent.(type) {
	case *ast.AssignStmt:
		// The parameter itself on the left: rebinding the local writes nothing of the caller's slice. Later writes
		// through the rebound local are caught by their own rule.
		for _, lhs := range parent.Lhs {
			if lhs == ident {
				return "", noCycleDepth
			}
		}

		return "it is assigned to another variable at " + analysis.at(parent), noCycleDepth

	case *ast.RangeStmt:
		if parent.X == ident {
			return "", noCycleDepth
		}

	case *ast.BinaryExpr:
		if (parent.Op == token.EQL || parent.Op == token.NEQ) && (isNilOperand(info, parent.X) || isNilOperand(info, parent.Y)) {
			return "", noCycleDepth
		}

	case *ast.IndexExpr:
		if parent.X != ident {
			break
		}

		switch grandparent := grandparent.(type) {
		case *ast.AssignStmt:
			for _, lhs := range grandparent.Lhs {
				if lhs == parent {
					return "an element is assigned at " + analysis.at(grandparent), noCycleDepth
				}
			}
		case *ast.IncDecStmt:
			return "an element is incremented or decremented at " + analysis.at(grandparent), noCycleDepth
		case *ast.UnaryExpr:
			if grandparent.Op == token.AND {
				return "an element's address is taken at " + analysis.at(grandparent), noCycleDepth
			}
		}

		return "", noCycleDepth

	case *ast.SliceExpr:
		if parent.X != ident {
			break
		}

		// p[:0:0]: a zero-capacity view, through which nothing can reach the caller's backing array.
		if parent.Slice3 && isZeroLiteral(parent.High) && isZeroLiteral(parent.Max) && (parent.Low == nil || isZeroLiteral(parent.Low)) {
			return "", noCycleDepth
		}

		// p[a:b] read in place: a range operand, a len or cap argument, append's spread source, or the parameter's own
		// reslice (`p = p[1:]`).
		switch grandparent := grandparent.(type) {
		case *ast.AssignStmt:
			if len(grandparent.Lhs) == len(grandparent.Rhs) {
				for i, rhs := range grandparent.Rhs {
					if lhs, ok := grandparent.Lhs[i].(*ast.Ident); ok && rhs == parent && info.Uses[lhs] == info.Uses[ident] {
						return "", noCycleDepth
					}
				}
			}
		case *ast.RangeStmt:
			if grandparent.X == parent {
				return "", noCycleDepth
			}
		case *ast.CallExpr:
			if builtin, ok := info.Uses[calleeIdent(grandparent.Fun)].(*types.Builtin); ok {
				switch builtin.Name() {
				case "len", "cap":
					return "", noCycleDepth
				case "append":
					if grandparent.Ellipsis.IsValid() && len(grandparent.Args) == 2 && grandparent.Args[1] == parent {
						return "", noCycleDepth
					}
				}
			}
		}

		return "it is resliced and the reslice kept at " + analysis.at(parent), noCycleDepth

	case *ast.CallExpr:
		return analysis.callArgWrite(info, parent, ident)

	case *ast.ReturnStmt:
		return "it is returned at " + analysis.at(parent), noCycleDepth
	}

	return "it is used where a read is not proven at " + analysis.at(parent), noCycleDepth
}

// callArgWrite is useWrite for the parameter as an argument of call.
func (analysis *sliceWriteAnalysis) callArgWrite(info *types.Info, call *ast.CallExpr, ident *ast.Ident) (string, int) {
	if builtin, ok := info.Uses[calleeIdent(call.Fun)].(*types.Builtin); ok {
		switch builtin.Name() {
		case "len", "cap":
			return "", noCycleDepth
		case "append":
			if call.Ellipsis.IsValid() && len(call.Args) == 2 && call.Args[1] == ident {
				return "", noCycleDepth
			}

			return "it is append's destination at " + analysis.at(call), noCycleDepth
		case "copy":
			if len(call.Args) == 2 && call.Args[1] == ident {
				return "", noCycleDepth
			}

			return "it is copy's destination at " + analysis.at(call), noCycleDepth
		}

		return fmt.Sprintf("it is passed to the builtin %s at %s", builtin.Name(), analysis.at(call)), noCycleDepth
	}

	for argIndex, arg := range call.Args {
		if arg != ident {
			continue
		}

		callee, ok := info.Uses[calleeIdent(call.Fun)].(*types.Func)

		if !ok {
			return "it is passed to a call that is not a declared function at " + analysis.at(call), noCycleDepth
		}

		origin := callee.Origin()
		signature := origin.Type().(*types.Signature)

		if argIndex >= signature.Params().Len() || (signature.Variadic() && argIndex >= signature.Params().Len()-1) {
			return fmt.Sprintf("it is passed in the variadic position of %s at %s", analysis.funcName(origin), analysis.at(call)), noCycleDepth
		}

		write, low := analysis.classify(origin, argIndex)

		if write != "" {
			return fmt.Sprintf("it is passed to %s at %s, which may write it or keep it past the call: %s", analysis.funcName(origin), analysis.at(call), write), noCycleDepth
		}

		return "", low
	}

	return "it is called at " + analysis.at(call), noCycleDepth
}

// isNilOperand reports whether expr is the untyped nil.
func isNilOperand(info *types.Info, expr ast.Expr) bool {
	typeAndValue, ok := info.Types[expr]
	return ok && typeAndValue.IsNil()
}

// isZeroLiteral reports whether expr is the integer literal 0.
func isZeroLiteral(expr ast.Expr) bool {
	literal, ok := expr.(*ast.BasicLit)
	return ok && literal.Kind == token.INT && literal.Value == "0"
}

// callbackBeforeRead is "" when fn reads its parameter index without first making a call that can run code its
// caller supplies, else the first such call with the read it may precede. A call that can run caller code is any call
// that is not a call to a declared function or to a method of a concrete type: a func value of any provenance (a
// parameter, a local, a field, a map element, a parenthesized or instantiated func-typed expression), a method of an
// interface or a type parameter, or an interface method expression. The call may precede a read that is later in the
// source, or in a loop that holds both. During that call the caller's code can write the caller's slice, and the
// widened copy would not see it, so the callee's read after it can differ from Go's.
//
// The predicate over-approximates on purpose, and refuses loudly: a call that writes nothing, or a deferred call that
// runs after every read, is refused all the same. These are exempt, because no caller code runs in them or because
// the copy cannot differ there:
//   - the element type's own methods, called on an element or through a local that only ever holds one of them
//     (elementMethodLocals): they are the elements' methods, not code the caller hands in;
//   - a closure bound to a local whose only uses are blank assignments, so it is never called and never escapes;
//   - a read of only the slice's length or capacity (len, cap, or a range with no element variable), which the copy
//     shares with the caller's slice;
//   - a read in the call's own arguments, which is evaluated before the call runs.
//
// A function literal that reads the slice and is not called where it is written is refused already, as kept past
// the call (keptPastCall). A callback that a declared function fn calls reaches the caller's slice without passing
// this predicate, and is disclosed instead (docs/KnownIssues.md).
func (analysis *sliceWriteAnalysis) callbackBeforeRead(fn *types.Func, index int) string {
	decl, info := analysis.source(fn)

	if decl == nil || decl.Body == nil || info == nil {
		return ""
	}

	params := fn.Type().(*types.Signature).Params()

	if index >= params.Len() {
		return ""
	}

	slice := params.At(index)
	sliceType, ok := slice.Type().Underlying().(*types.Slice)

	if !ok {
		return ""
	}

	elem := sliceType.Elem()
	methods := elementMethodLocals(info, decl.Body, elem)

	type callback struct {
		call    *ast.CallExpr
		keyword string
		loops   []ast.Node
	}

	// A read records the function literals that enclose it: a read inside the call's own extent is an argument,
	// evaluated before the call runs, unless a literal inside the call holds it, when it runs during the call.
	type read struct {
		ident    *ast.Ident
		literals []ast.Node
	}

	var callbacks []callback
	var reads []read
	var stack []ast.Node

	ast.Inspect(decl.Body, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]
			return false
		}

		if literal, ok := node.(*ast.FuncLit); ok && unusedLocalClosure(info, decl.Body, literal, stack) {
			return false
		}

		stack = append(stack, node)

		if ident, ok := node.(*ast.Ident); ok && info.Uses[ident] == slice && !lengthOnlyRead(info, ident, stack) {
			var literals []ast.Node

			for _, enclosing := range stack {
				if _, ok := enclosing.(*ast.FuncLit); ok {
					literals = append(literals, enclosing)
				}
			}

			reads = append(reads, read{ident, literals})
		}

		if call, ok := node.(*ast.CallExpr); ok && callsCallerCode(info, call, elem, methods) {
			var loops []ast.Node
			keyword := ""

			for k, enclosing := range stack {
				switch enclosing := enclosing.(type) {
				case *ast.ForStmt, *ast.RangeStmt:
					loops = append(loops, enclosing)
				case *ast.DeferStmt:
					if k == len(stack)-2 && enclosing.Call == call {
						keyword = "defer"
					}
				case *ast.GoStmt:
					if k == len(stack)-2 && enclosing.Call == call {
						keyword = "go"
					}
				}
			}

			callbacks = append(callbacks, callback{call, keyword, loops})
		}

		return true
	})

	for _, cb := range callbacks {
		callee := types.ExprString(cb.call.Fun)

		for _, r := range reads {
			after := r.ident.Pos() >= cb.call.End()

			if !after && r.ident.Pos() > cb.call.Pos() {
				for _, literal := range r.literals {
					if literal.Pos() > cb.call.Pos() && literal.End() <= cb.call.End() {
						after = true
					}
				}
			}

			inLoop := false

			for _, loop := range cb.loops {
				if r.ident.Pos() >= loop.Pos() && r.ident.End() <= loop.End() {
					inLoop = true
				}
			}

			if !after && !inLoop {
				continue
			}

			switch {
			case cb.keyword == "defer":
				return fmt.Sprintf("it defers a call to %s at %s and reads the slice at %s; the order the two run in is not checked", callee, analysis.at(cb.call), analysis.at(r.ident))
			case cb.keyword == "go":
				return fmt.Sprintf("it starts %s in a go statement at %s, which can run while it reads the slice at %s", callee, analysis.at(cb.call), analysis.at(r.ident))
			case after:
				return fmt.Sprintf("it calls %s at %s before it reads the slice at %s", callee, analysis.at(cb.call), analysis.at(r.ident))
			default:
				return fmt.Sprintf("it calls %s at %s in a loop that reads the slice at %s", callee, analysis.at(cb.call), analysis.at(r.ident))
			}
		}
	}

	return ""
}

// callsCallerCode reports whether call can run code the enclosing function's caller supplies: every call except a
// conversion, a builtin, a function literal, a declared function (generic or not), a method of a concrete type, a
// method of elem, the widened slice's element type, or a local in methods (elementMethodLocals), which only ever holds
// one of elem's methods.
func callsCallerCode(info *types.Info, call *ast.CallExpr, elem types.Type, methods map[types.Object]bool) bool {
	fun := ast.Unparen(call.Fun)

	if tv, ok := info.Types[fun]; ok && tv.IsType() {
		return false
	}

	switch fun := fun.(type) {
	case *ast.FuncLit:
		return false
	case *ast.Ident:
		return !staticCallee(info.Uses[fun]) && !methods[info.Uses[fun]]
	case *ast.SelectorExpr:
		selection, ok := info.Selections[fun]

		if !ok {
			return !staticCallee(info.Uses[fun.Sel])
		}

		if selection.Kind() == types.FieldVal {
			return true
		}

		recv := types.Unalias(selection.Recv())

		if pointer, ok := recv.(*types.Pointer); ok {
			recv = types.Unalias(pointer.Elem())
		}

		if selection.Kind() == types.MethodVal && types.Identical(recv, elem) {
			return false
		}

		if _, ok := recv.(*types.TypeParam); ok {
			return true
		}

		// The method's own receiver decides, not the value it is selected through: an interface's method dispatches
		// to whatever the caller stored, including when it is promoted through a concrete struct that embeds the
		// interface (type Wrap struct{ Visitor }; w.Visit()).
		return interfaceMethod(selection.Obj())
	case *ast.IndexExpr:
		return !staticInstance(info, fun.X)
	case *ast.IndexListExpr:
		return !staticInstance(info, fun.X)
	}

	return true
}

// elementMethodLocals is the set of locals declared in body (never a parameter, whose first value is the caller's)
// whose every assignment is one of elem's own methods, as a method expression (T.M) or a method value (x.M with x of
// type elem), and whose address is never taken: calling one runs an element's method, not code the caller supplies.
func elementMethodLocals(info *types.Info, body *ast.BlockStmt, elem types.Type) map[types.Object]bool {
	verdict := map[types.Object]bool{}
	declared := map[types.Object]bool{}

	assign := func(name ast.Expr, value ast.Expr) {
		ident, ok := name.(*ast.Ident)

		if !ok {
			return
		}

		obj := info.Defs[ident]

		if obj != nil {
			declared[obj] = true
		} else {
			obj = info.Uses[ident]
		}

		if obj == nil {
			return
		}

		if ok, seen := verdict[obj]; seen && !ok {
			return
		}

		verdict[obj] = value != nil && isElementMethod(info, value, elem)
	}

	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			for k, name := range node.Lhs {
				if len(node.Lhs) == len(node.Rhs) {
					assign(name, node.Rhs[k])
				} else {
					assign(name, nil)
				}
			}
		case *ast.RangeStmt:
			// A range clause assigns its key and value from the ranged collection, never an element method.
			if node.Key != nil {
				assign(node.Key, nil)
			}

			if node.Value != nil {
				assign(node.Value, nil)
			}
		case *ast.ValueSpec:
			for k, name := range node.Names {
				if len(node.Names) == len(node.Values) {
					assign(name, node.Values[k])
				} else {
					assign(name, nil)
				}
			}
		case *ast.UnaryExpr:
			if ident, ok := ast.Unparen(node.X).(*ast.Ident); ok && node.Op == token.AND {
				if obj := info.Uses[ident]; obj != nil {
					verdict[obj] = false
				}
			}
		}

		return true
	})

	methods := map[types.Object]bool{}

	for obj, ok := range verdict {
		if _, isVar := obj.(*types.Var); ok && isVar && declared[obj] {
			methods[obj] = true
		}
	}

	return methods
}

// isElementMethod reports whether value is one of elem's own methods: a method expression T.M or a method value x.M.
func isElementMethod(info *types.Info, value ast.Expr, elem types.Type) bool {
	selector, ok := ast.Unparen(value).(*ast.SelectorExpr)

	if !ok {
		return false
	}

	selection, ok := info.Selections[selector]

	if !ok || selection.Kind() == types.FieldVal {
		return false
	}

	recv := types.Unalias(selection.Recv())

	if pointer, ok := recv.(*types.Pointer); ok {
		recv = types.Unalias(pointer.Elem())
	}

	return types.Identical(recv, elem)
}

// interfaceMethod reports whether obj is a method declared by an interface, whatever value it is selected through.
func interfaceMethod(obj types.Object) bool {
	method, ok := obj.(*types.Func)

	if !ok {
		return false
	}

	signature, ok := method.Type().(*types.Signature)

	if !ok || signature.Recv() == nil {
		return false
	}

	declared := types.Unalias(signature.Recv().Type())

	if pointer, ok := declared.(*types.Pointer); ok {
		declared = types.Unalias(pointer.Elem())
	}

	_, isInterface := declared.Underlying().(*types.Interface)
	return isInterface
}

// staticCallee reports whether a call through obj runs a known body: a declared function or a builtin.
func staticCallee(obj types.Object) bool {
	switch obj.(type) {
	case *types.Func, *types.Builtin:
		return true
	}

	return false
}

// staticInstance reports whether x, the operand of an instantiation, names a declared generic function.
func staticInstance(info *types.Info, x ast.Expr) bool {
	switch x := ast.Unparen(x).(type) {
	case *ast.Ident:
		return staticCallee(info.Uses[x])
	case *ast.SelectorExpr:
		if _, ok := info.Selections[x]; !ok {
			return staticCallee(info.Uses[x.Sel])
		}
	}

	return false
}

// unusedLocalClosure reports whether literal, about to be pushed onto stack, is the sole value bound to a local whose
// only uses in body are blank assignments (`_ = h`, which Go requires of a local never otherwise used): it is never
// called and never escapes, so no code in it runs.
func unusedLocalClosure(info *types.Info, body *ast.BlockStmt, literal *ast.FuncLit, stack []ast.Node) bool {
	if len(stack) == 0 {
		return false
	}

	var name *ast.Ident

	switch parent := stack[len(stack)-1].(type) {
	case *ast.AssignStmt:
		if parent.Tok == token.DEFINE && len(parent.Lhs) == 1 && len(parent.Rhs) == 1 && parent.Rhs[0] == literal {
			name, _ = parent.Lhs[0].(*ast.Ident)
		}
	case *ast.ValueSpec:
		if len(parent.Names) == 1 && len(parent.Values) == 1 && parent.Values[0] == literal {
			name = parent.Names[0]
		}
	}

	if name == nil || name.Name == "_" {
		return false
	}

	obj := info.Defs[name]

	if obj == nil {
		return false
	}

	blank := map[*ast.Ident]bool{}

	ast.Inspect(body, func(node ast.Node) bool {
		if assign, ok := node.(*ast.AssignStmt); ok && assign.Tok == token.ASSIGN && len(assign.Lhs) == 1 && len(assign.Rhs) == 1 && isBlank(assign.Lhs[0]) {
			if ident, ok := assign.Rhs[0].(*ast.Ident); ok {
				blank[ident] = true
			}
		}

		return true
	})

	for ident, used := range info.Uses {
		if used == obj && !blank[ident] {
			return false
		}
	}

	return true
}

// lengthOnlyRead reports whether ident, the top of stack, reads only its slice's length or capacity: the operand of
// len or cap, or the operand of a range with no element variable. The widened copy has the caller's length and
// capacity whatever the caller writes, so such a read cannot differ from Go's.
func lengthOnlyRead(info *types.Info, ident *ast.Ident, stack []ast.Node) bool {
	if len(stack) < 2 {
		return false
	}

	switch parent := stack[len(stack)-2].(type) {
	case *ast.CallExpr:
		if len(parent.Args) == 1 && parent.Args[0] == ident {
			if builtin, ok := info.Uses[calleeIdent(parent.Fun)].(*types.Builtin); ok {
				return builtin.Name() == "len" || builtin.Name() == "cap"
			}
		}
	case *ast.RangeStmt:
		return parent.X == ident && (parent.Value == nil || isBlank(parent.Value))
	}

	return false
}

// isBlank reports whether expr is the blank identifier.
func isBlank(expr ast.Expr) bool {
	ident, ok := expr.(*ast.Ident)
	return ok && ident.Name == "_"
}

// funcValueWideningSites is every generic function used as a VALUE whose wrapper widens a []T parameter, the variadic
// ...T among them, to the non-self proxy or to the constraint (nonSelfConstraintProxyFuncValue.go). Each call through the value copies the
// slice it is given, exactly as a call of the function does, so the callee is examined as for a call. The statement
// checks of a call do not apply: the copy is made when the call through the value runs, not when a defer or go
// statement is evaluated.
func funcValueWideningSites(pkg *packages.Package, v *Visitor, analysis *sliceWriteAnalysis) []sliceWideningSite {
	var sites []sliceWideningSite

	for _, file := range pkg.Syntax {
		callees := map[*ast.Ident]bool{}

		ast.Inspect(file, func(node ast.Node) bool {
			if callExpr, ok := node.(*ast.CallExpr); ok {
				if ident := calleeIdent(callExpr.Fun); ident != nil {
					callees[ident] = true
				}
			}

			return true
		})

		ast.Inspect(file, func(node ast.Node) bool {
			ident, ok := node.(*ast.Ident)

			if !ok || callees[ident] {
				return true
			}

			fn, _, routes, ok := v.constrainedFuncValue(ident)

			if !ok {
				return true
			}

			origin, ok := fn.Origin().Type().(*types.Signature)

			if !ok {
				return true
			}

			for i := range origin.Params().Len() {
				for t := range origin.TypeParams().Len() {
					typeParam := origin.TypeParams().At(t)

					route, converts := routes[typeParam]

					if !converts || route.kind == funcValueFuncResult || route.kind == funcValueSelfProxy || !typeParamIsSliceParameter(origin.Params().At(i).Type(), typeParam) {
						continue
					}

					name := analysis.funcName(fn)
					site := sliceWideningSite{position: pkg.Fset.Position(ident.Pos()), arg: ident.Name}
					what := fmt.Sprintf("its %s argument", origin.Params().At(i).Name())

					if write := analysis.sliceArgWrite(fn.Origin(), i); write != "" {
						site.text = fmt.Sprintf("%s used as a func value receives %s as []%s at every call through it; %s may write it or keep it past the call: %s",
							name, what, typeParam.Obj().Name(), name, write)
					} else if callback := analysis.callbackBeforeRead(fn.Origin(), i); callback != "" {
						site.text = fmt.Sprintf("%s used as a func value receives %s as []%s at every call through it; %s runs code its caller supplies and then reads the copy, which a write that code makes to the caller's slice does not reach: %s",
							name, what, typeParam.Obj().Name(), name, callback)
					}

					sites = append(sites, site)
				}
			}

			return true
		})
	}

	return sites
}

// arrayViewParams.go - Gbtc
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
)

// A VIEW PASSED TO A PARAMETER (docs/phase4/DESIGN-array-pointer-doors.md, section 24)
//
// `(*[N]E)(p)`, p an unsafe.Pointer, answers a view: a native window over the memory p names, which has no array<E>
// of its own, so its Value refuses by name. The doors read such a pointer element by element where it is written and
// through a local bound by it. A PARAMETER the pointer reaches dereferenced it once, wherever the caller's pointer came
// from: a ref-lowered parameter at the call (`f(ref (a).DerefOrNull())`), a boxed one at entry
// (`ref var a = ref Ꮡa.DerefOrNull();`). x/crypto/sha3's permute is the shape:
//
//	var a *[25]uint64
//	if cpu.IsBigEndian { a = new([25]uint64); … } else { a = (*[25]uint64)(unsafe.Pointer(&d.a)) }
//	keccakF1600(a)         // keccakF1600 indexes a[0] … a[24]
//
// The pass below finds, per package, the parameters a view can reach (a fixed point over the package's own calls),
// and two emissions read its answer: the ref-lowering classifier keeps such a position boxed, and the callee reads the
// parameter through its box with the doors' forms (`Ꮡa.ElementRef(i)`, the load and store helpers, the box's window
// for a range and a slice). Every box answers those forms, a managed one with `Value`, so the callee is right whatever
// a caller passes. A use the forms do not cover names the value alias, which keeps it, and that alias refuses by name
// for a view at entry, as before.
//
// The bound that stays: a call from ANOTHER package (an exported callee) and a view reaching the callee any other way
// (a struct field, a closure's captured variable, a function value) are not seen.

// arrayViewParamSets is the pass's answer for one package. carriers holds the variables a view may be assigned to;
// params holds the `*[N]E` parameters of the package's own functions and methods that a view may reach.
type arrayViewParamSets struct {
	carriers map[*types.Var]bool
	params   map[*types.Var]bool
}

// mayHoldView reports whether a variable may hold a view: a carrier, or a parameter a view reaches.
func (sets *arrayViewParamSets) mayHoldView(obj *types.Var) bool {
	return sets != nil && obj != nil && (sets.carriers[obj] || sets.params[obj])
}

// passesView reports whether an argument or a right side may answer a view: a view conversion, or a variable that may
// hold one. The fixed point below and the ref-lowering classifier read this one predicate.
func (sets *arrayViewParamSets) passesView(expr ast.Expr, info *types.Info) bool {
	if isArrayViewConversion(expr, info) {
		return true
	}

	ident, ok := ast.Unparen(expr).(*ast.Ident)

	if !ok {
		return false
	}

	obj, _ := info.Uses[ident].(*types.Var)

	return sets.mayHoldView(obj)
}

// arrayViewPointerType reports whether t is a pointer to an UNNAMED array whose element holds no reference in
// go2cs's model: the pointer a view answers for (keptArrayDoorLength's element test).
func arrayViewPointerType(t types.Type) bool {
	if t == nil {
		return false
	}

	ptr, ok := types.Unalias(t).(*types.Pointer)

	if !ok {
		return false
	}

	arr, ok := types.Unalias(ptr.Elem()).(*types.Array)

	return ok && !goImageReferenceBearing(arr.Elem(), map[types.Type]bool{})
}

// isArrayViewConversion reports whether expr, parentheses aside, is `(*[N]E)(p)` with p an unsafe.Pointer and the
// target a pointer arrayViewPointerType accepts. Which door renders it does not matter: each may answer a view.
func isArrayViewConversion(expr ast.Expr, info *types.Info) bool {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)

	if !ok || len(call.Args) != 1 {
		return false
	}

	if tv, ok := info.Types[call.Fun]; !ok || !tv.IsType() || !arrayViewPointerType(tv.Type) {
		return false
	}

	basic, ok := types.Unalias(info.TypeOf(call.Args[0])).Underlying().(*types.Basic)

	return ok && basic.Kind() == types.UnsafePointer
}

// collectArrayViewParams answers the carriers and the reached parameters for a package's syntax. A carrier is a
// variable some assignment or declaration gives a view conversion, a carrier or a reached parameter; a parameter is
// reached when a call to a function or method this package declares passes a view conversion, a carrier or a reached
// parameter at its position. A reached parameter passed on reaches the next, so the walk repeats until nothing is
// added.
func collectArrayViewParams(syntax []*ast.File, pkg *types.Package, info *types.Info) *arrayViewParamSets {
	sets := &arrayViewParamSets{carriers: map[*types.Var]bool{}, params: map[*types.Var]bool{}}
	declared := map[*types.Func]bool{}

	for _, file := range syntax {
		for _, decl := range file.Decls {
			if funcDecl, ok := decl.(*ast.FuncDecl); ok && funcDecl.Body != nil {
				if fn, ok := info.Defs[funcDecl.Name].(*types.Func); ok {
					declared[fn] = true
				}
			}
		}
	}

	// A pair `x = y` (or `x := y`, `var x = y`) whose right side is not a view itself may still carry one: a carrier or
	// a reached parameter copied into a local. Those pairs join the fixed point below.
	type copyPair struct {
		lhs *types.Var
		rhs ast.Expr
	}

	var copies []copyPair

	carry := func(lhs ast.Expr, rhs ast.Expr) {
		ident, ok := ast.Unparen(lhs).(*ast.Ident)

		if !ok {
			return
		}

		obj, ok := info.ObjectOf(ident).(*types.Var)

		if !ok || obj.IsField() || !arrayViewPointerType(obj.Type()) {
			return
		}

		if isArrayViewConversion(rhs, info) {
			sets.carriers[obj] = true
		} else if _, isIdent := ast.Unparen(rhs).(*ast.Ident); isIdent {
			copies = append(copies, copyPair{obj, rhs})
		}
	}

	var calls []*ast.CallExpr

	for _, file := range syntax {
		ast.Inspect(file, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.AssignStmt:
				if (node.Tok == token.ASSIGN || node.Tok == token.DEFINE) && len(node.Lhs) == len(node.Rhs) {
					for i := range node.Lhs {
						carry(node.Lhs[i], node.Rhs[i])
					}
				}
			case *ast.ValueSpec:
				if len(node.Names) == len(node.Values) {
					for i := range node.Names {
						carry(node.Names[i], node.Values[i])
					}
				}
			case *ast.CallExpr:
				calls = append(calls, node)
			}

			return true
		})
	}

	if len(calls) == 0 && len(copies) == 0 {
		return sets
	}

	isViewArg := func(arg ast.Expr) bool { return sets.passesView(arg, info) }

	for changed := true; changed; {
		changed = false

		for _, pair := range copies {
			if !sets.carriers[pair.lhs] && isViewArg(pair.rhs) {
				sets.carriers[pair.lhs] = true
				changed = true
			}
		}

		for _, call := range calls {
			callee, receiverArgs := staticPackageCallee(call, info)

			if callee == nil || callee.Pkg() != pkg || !declared[callee] {
				continue
			}

			params := callee.Type().(*types.Signature).Params()

			for argIndex, arg := range call.Args {
				i := argIndex - receiverArgs

				if i < 0 {
					continue
				}

				if i >= params.Len() || call.Ellipsis.IsValid() && i == params.Len()-1 {
					break
				}

				param := params.At(i)

				if sets.params[param] || !arrayViewPointerType(param.Type()) || !isViewArg(arg) {
					continue
				}

				sets.params[param] = true
				changed = true
			}
		}
	}

	return sets
}

// staticPackageCallee answers the function or method a call names directly, `f(…)`, `f[T](…)`, `f[T, U](…)`,
// `pkg.F(…)`, `x.m(…)` or the method expression `(*T).m(x, …)`, or nil for any other call (a function value, a
// conversion, a builtin, an interface method has no body to read). The answer is the declared function, never an
// instantiation, so a method of a generic type names the parameters its declaration holds. receiverArgs is 1 for a
// method expression, whose first argument is the receiver, so call.Args[i+receiverArgs] meets parameter i.
func staticPackageCallee(call *ast.CallExpr, info *types.Info) (callee *types.Func, receiverArgs int) {
	var fn *types.Func

	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		fn, _ = info.Uses[fun].(*types.Func)
	case *ast.SelectorExpr:
		fn, _ = info.Uses[fun.Sel].(*types.Func)

		if selection, ok := info.Selections[fun]; ok && selection.Kind() == types.MethodExpr {
			receiverArgs = 1
		}
	case *ast.IndexExpr:
		fn = indexedFuncName(fun.X, info)
	case *ast.IndexListExpr:
		fn = indexedFuncName(fun.X, info)
	}

	if fn == nil {
		return nil, 0
	}

	return fn.Origin(), receiverArgs
}

// indexedFuncName answers the function an explicit instantiation names, `f` of `f[T]` or `pkg.F` of `pkg.F[T]`.
func indexedFuncName(x ast.Expr, info *types.Info) *types.Func {
	switch name := ast.Unparen(x).(type) {
	case *ast.Ident:
		fn, _ := info.Uses[name].(*types.Func)
		return fn
	case *ast.SelectorExpr:
		fn, _ := info.Uses[name.Sel].(*types.Func)
		return fn
	}

	return nil
}

// packageArrayViewSets is the current package's answer, recorded beside the ref-lowering verdicts.
func packageArrayViewSets() *arrayViewParamSets {
	if packageRefLoweringResult == nil {
		return nil
	}

	return packageRefLoweringResult.ArrayViews
}

// isArrayViewParam reports whether x, parentheses aside, names a parameter of the current declaration that a view may
// reach (collectArrayViewParams).
func (v *Visitor) isArrayViewParam(x ast.Expr) bool {
	ident, ok := ast.Unparen(x).(*ast.Ident)

	if !ok || v.currentFuncDecl == nil {
		return false
	}

	sets := packageArrayViewSets()

	if sets == nil || len(sets.params) == 0 {
		return false
	}

	obj, ok := v.info.Uses[ident].(*types.Var)

	return ok && sets.params[obj] && v.paramReadsThroughBox(obj)
}

// arrayViewParamBox renders a reached parameter as its box, the pointer itself (`Ꮡa`), never the value alias.
func (v *Visitor) arrayViewParamBox(x ast.Expr) string {
	pointerContext := DefaultIdentContext()
	pointerContext.isPointer = true

	return v.convExpr(ast.Unparen(x), []ExprContext{pointerContext})
}

// arrayViewParamsOf answers the parameters of a declaration that a view may reach, in signature order. The receiver
// is never among them: the fixed point marks only parameters a call passes.
func (v *Visitor) arrayViewParamsOf(funcDecl *ast.FuncDecl, signature *types.Signature) []*types.Var {
	sets := packageArrayViewSets()

	if sets == nil || len(sets.params) == 0 || funcDecl == nil || funcDecl.Body == nil || signature == nil {
		return nil
	}

	var reached []*types.Var

	for i := 0; i < signature.Params().Len(); i++ {
		if param := signature.Params().At(i); sets.params[param] {
			reached = append(reached, param)
		}
	}

	return reached
}

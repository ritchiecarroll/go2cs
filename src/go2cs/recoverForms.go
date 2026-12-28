// recoverForms.go - Gbtc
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
)

// GO'S DIRECT-CALL RULE FOR recover (COORD ruling 2026-10-22, Option B). The spec: recover returns nil when it
// is not called directly by a deferred function. Whether a function IS "the deferred function" depends on how
// it was CALLED, not on where it was written: `defer catchError(&err)` recovers, while
// `defer func() { catchError(&err) }()` reads nil there and the panic continues. So the decision is made at run
// time, and the converter only marks the two ends of it:
//
//   - a named function whose body calls recover() opens with one line that takes golib's mark, and its recover
//     calls pass what it took:
//
//         var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?
//         ... recover(calledByDefer) ...
//
//   - every defer whose callee may be such a function registers with `recovers: true`, and golib marks the
//     thread just before that call (GoFrame.Recovering). A converter thunk between the registration and the
//     function is transparent: the function's first line is where the mark is taken.
//
// A function literal that IS the deferred literal (`defer func() { ... recover() ... }()`) is direct by
// construction and keeps `recover()`. A literal that is NOT (it reaches a defer through a func value) is checked
// by its caller at run time, `recoverChecked()`, which reads the stack only while a panic is waiting to be
// recovered. `defer recover()` counts as a call by the function that writes it, and runs when that function's own
// deferred calls do: golib's deferredRecover, called at the defer, takes the panic the function may recover, by the
// function's own form, `defer(builtin.deferredRecover(calledByDefer), ref ᒐ)`. A literal called where it is written is
// never the deferred function, so there the statement reads `defer(() => recover(calledByDefer: false), ref ᒐ)`.
//
// An EXPORTED function that calls recover takes no mark: another package can defer it, and that defer site cannot know to
// set one. It asks golib at the call instead, `recover(GoFrame.IsDeferredCall())`, which compares its name with the
// function that was deferred, and only while a panic waits (package main exports nothing and is exempt).
//
// STATED LIMITS. An exported function called by a deferred one of the SAME name (a method Close that calls another type's
// Close) cannot be told from it, and recovers though Go returns nil.
//
// A defer whose callee is DYNAMIC (a func value, a func-typed field, an interface method) is marked only when its
// signature matches a recovering function of this package (for an interface method, a recovering method of the
// same name): a dynamic call cannot be resolved, and an unmatched one cannot reach such a function. A dynamic callee may
// also be a function that does not recover and calls one that does, which must not take the mark: golib knows that by the
// name of the function that was deferred, and where the name does not say, that function clears the mark itself
// (collectMarkClearers).

type recoverForm int

const (
	recoverFormPlain         recoverForm = iota // `recover()`: the deferred literal itself
	recoverFormExported                         // `recover(GoFrame.IsDeferredCall())`: an exported function, deferred without a mark elsewhere
	recoverFormFlagged                          // `recover(calledByDefer)`: a named function that took the mark
	recoverFormChecked                          // `recoverChecked()`: a literal that is not the deferred literal
	recoverFormNeverDeferred                    // `recover(calledByDefer: false)`: `defer recover()` in a literal called where it is written
)

// recoverCallSite is one recover() call's form, and for recoverFormFlagged the local its function took the mark into.
type recoverCallSite struct {
	form  recoverForm
	local string
}

// Package-wide, computed once by collectRecoverForms and read by every file's Visitor.
var (
	packageRecoverForms       map[*ast.CallExpr]recoverCallSite // the recover() calls whose form is not recoverFormPlain
	packageRecovererFlagNames map[*ast.FuncDecl]string          // a function taking the mark -> its local's name
	packageDeferRecoverMarks  map[*ast.DeferStmt]bool           // a defer registered with `recovers: true`
	packageMarkClearers       map[*ast.FuncDecl]bool            // a function that clears the mark: it does not recover, and may be the deferred one
)

// recoverFlagLocalName is the local a recovering function takes golib's mark into: named for what it means at
// the recover call, `recover(calledByDefer)`.
const recoverFlagLocalName = "calledByDefer"

// collectRecoverForms classifies every recover() call and every defer statement of the package (see above).
func collectRecoverForms(files []FileEntry, pkg *types.Package, info *types.Info) {
	packageRecoverForms = make(map[*ast.CallExpr]recoverCallSite)
	packageRecovererFlagNames = make(map[*ast.FuncDecl]string)
	packageDeferRecoverMarks = make(map[*ast.DeferStmt]bool)
	packageMarkClearers = make(map[*ast.FuncDecl]bool)

	exportExempt := pkg != nil && pkg.Name() == "main"

	deferredRecovers := make(map[*ast.CallExpr]bool)
	directLiterals := make(map[*ast.FuncLit]bool)
	calledLiterals := make(map[*ast.FuncLit]bool)

	for _, entry := range files {
		ast.Inspect(entry.file, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if funcLit, ok := ast.Unparen(call.Fun).(*ast.FuncLit); ok {
					calledLiterals[funcLit] = true
				}
			}

			deferStmt, ok := n.(*ast.DeferStmt)

			if !ok {
				return true
			}

			if isBuiltinRecoverCall(deferStmt.Call, info) {
				deferredRecovers[deferStmt.Call] = true
			} else if funcLit, ok := ast.Unparen(deferStmt.Call.Fun).(*ast.FuncLit); ok {
				directLiterals[funcLit] = true
			}

			return true
		})
	}

	// The recovering named functions, and their signatures (receiver stripped) for the dynamic-callee match.
	recoverers := make(map[types.Object]bool)

	type recovererSignature struct {
		name    string
		method  bool
		generic bool
		sig     *types.Signature
	}

	var signatures []recovererSignature

	checkedLiteral := false
	madeRecoverer := false // a recovering function that reflect.MakeFunc can make a func of any type from

	for _, entry := range files {
		for _, decl := range entry.file.Decls {
			funcDecl, ok := decl.(*ast.FuncDecl)

			if !ok || funcDecl.Body == nil {
				continue
			}

			calls := directRecoverCalls(funcDecl.Body, info)

			if funcDecl.Name.IsExported() && !exportExempt {
				for _, call := range calls {
					packageRecoverForms[call] = recoverCallSite{form: recoverFormExported}
				}

				continue
			}

			if len(calls) == 0 {
				continue
			}

			local := recoverFlagName(funcDecl)
			packageRecovererFlagNames[funcDecl] = local

			for _, call := range calls {
				packageRecoverForms[call] = recoverCallSite{form: recoverFormFlagged, local: local}
			}

			if obj, ok := info.Defs[funcDecl.Name].(*types.Func); ok {
				recoverers[obj] = true

				if sig, ok := obj.Type().(*types.Signature); ok {
					generic := sig.TypeParams().Len() > 0 || sig.RecvTypeParams().Len() > 0
					signatures = append(signatures, recovererSignature{funcDecl.Name.Name, sig.Recv() != nil, generic, withoutReceiver(sig)})

					if isMakeFuncBody(sig) {
						madeRecoverer = true
					}
				}
			}
		}

		// Function literals: the deferred literal keeps recover(); any other is checked by its caller.
		ast.Inspect(entry.file, func(n ast.Node) bool {
			funcLit, ok := n.(*ast.FuncLit)

			if !ok || directLiterals[funcLit] {
				return true
			}

			for _, call := range directRecoverCalls(funcLit.Body, info) {
				if deferredRecovers[call] && calledLiterals[funcLit] {
					packageRecoverForms[call] = recoverCallSite{form: recoverFormNeverDeferred}
				} else {
					packageRecoverForms[call] = recoverCallSite{form: recoverFormChecked}
					checkedLiteral = true
				}
			}

			return true
		})
	}

	if len(recoverers) == 0 && !checkedLiteral {
		return
	}

	matchesRecoverer := func(callee types.Type, methodName string) bool {
		sig, ok := callee.Underlying().(*types.Signature)

		if !ok {
			return false
		}

		if madeRecoverer && methodName == "" {
			return true
		}

		plain := withoutReceiver(sig)

		for _, r := range signatures {
			if methodName != "" && (!r.method || r.name != methodName) {
				continue
			}

			if matchesSignature(plain, r.sig, r.generic) {
				return true
			}

			if r.method && isMethodExpressionOf(sig, r.name, r.sig, r.generic) {
				return true
			}
		}

		return false
	}

	// The functions that do not recover.
	helpers := make(map[*types.Func]*ast.FuncDecl)

	for _, entry := range files {
		for _, decl := range entry.file.Decls {
			if funcDecl, ok := decl.(*ast.FuncDecl); ok && funcDecl.Body != nil && len(directRecoverCalls(funcDecl.Body, info)) == 0 {
				if function, ok := info.Defs[funcDecl.Name].(*types.Func); ok {
					helpers[function] = funcDecl
				}
			}
		}
	}

	// The defers of a func value and of an interface's method, which may call any function of their type.
	var dynamicDefers []dynamicDefer

	for _, entry := range files {
		ast.Inspect(entry.file, func(n ast.Node) bool {
			deferStmt, ok := n.(*ast.DeferStmt)

			if !ok || deferredRecovers[deferStmt.Call] {
				return true
			}

			function, dynamic, method := deferCallee(deferStmt.Call.Fun, info)

			switch {
			case function != nil:
				if recoverers[function] {
					packageDeferRecoverMarks[deferStmt] = true
				} else if funcDecl := helpers[function]; funcDecl != nil && checkedLiteral && !deferredByName(function) {
					packageDeferRecoverMarks[deferStmt], packageMarkClearers[funcDecl] = true, true
				}
			case dynamic != nil:
				if signature, ok := dynamic.Underlying().(*types.Signature); ok {
					dynamicDefers = append(dynamicDefers, dynamicDefer{deferStmt, withoutReceiver(signature), method})

					if len(recoverers) > 0 && matchesRecoverer(dynamic, method) {
						packageDeferRecoverMarks[deferStmt] = true
					}
				}
			}

			return true
		})
	}

	if len(dynamicDefers) > 0 {
		recovererNames := make(map[string]bool)

		for _, r := range signatures {
			recovererNames[r.name] = true
		}

		collectMarkClearers(files, info, helpers, dynamicDefers, recovererNames, checkedLiteral)
	}
}

// dynamicDefer is a defer whose callee is known only when the statement runs: a func value of the signature, or the named
// method of an interface.
type dynamicDefer struct {
	stmt      *ast.DeferStmt
	signature *types.Signature
	method    string
}

// collectMarkClearers finds the functions that do not recover, that a marked dynamic defer may call, and that golib cannot
// tell by their name from a function they call, which would then take the mark. Each clears the mark in its first line
// (packageMarkClearers). They are a method used as a value, which is a closure without the method's name
// (`() => t.clean()`), and a function or method with the name of one that recovers, reached as a value or through an
// interface. Any other function that does not recover needs no line: golib sees its name.
//
// Where the package has a literal that is checked by its caller, a defer that may call such a method value, or that calls
// a function through a thunk (`defer(ᴛ0 => ᴛ0.clean(), t, ref ᒐ)`, deferredByName), is marked for that literal's sake
// alone: optimized code can leave no frame between golib and the literal, and only the mark, taken before, then says that
// the literal was not deferred.
func collectMarkClearers(files []FileEntry, info *types.Info, helpers map[*types.Func]*ast.FuncDecl, dynamicDefers []dynamicDefer,
	recovererNames map[string]bool, checkedLiteral bool) {
	// The methods that a marked defer may call through an interface: `defer i.M()`, and `f := i.M; defer f()`.
	clearMethodsNamed := func(name string, plain *types.Signature) {
		for function, funcDecl := range helpers {
			signature := function.Type().(*types.Signature)

			if signature.Recv() != nil && function.Name() == name && matchesSignature(plain, withoutReceiver(signature), signature.RecvTypeParams().Len() > 0) {
				packageMarkClearers[funcDecl] = true
			}
		}
	}

	for _, dynamic := range dynamicDefers {
		if dynamic.method != "" && packageDeferRecoverMarks[dynamic.stmt] {
			clearMethodsNamed(dynamic.method, dynamic.signature)
		}
	}

	called := make(map[ast.Expr]bool)

	for _, entry := range files {
		ast.Inspect(entry.file, func(n ast.Node) bool {
			var name *ast.Ident
			var value ast.Expr

			switch node := n.(type) {
			case *ast.CallExpr:
				called[calleeName(node.Fun)] = true
				return true
			case *ast.SelectorExpr:
				// Its name is no use of the function by itself.
				called[node.Sel] = true
				name, value = node.Sel, node
			case *ast.Ident:
				name, value = node, node
			default:
				return true
			}

			function, ok := info.Uses[name].(*types.Func)

			if !ok || called[value] {
				return true
			}

			funcDecl, declared := helpers[function.Origin()]
			signature, ok := info.TypeOf(value).(*types.Signature)

			if !ok || !declared && !isInterfaceMethod(function) {
				return true
			}

			generic := signature.TypeParams().Len() > 0
			method := function.Type().(*types.Signature).Recv() != nil

			if !method && !recovererNames[function.Name()] {
				return true
			}

			for _, dynamic := range dynamicDefers {
				if dynamic.method != "" || !matchesSignature(dynamic.signature, withoutReceiver(signature), generic) {
					continue
				}

				if checkedLiteral && method && declared {
					packageDeferRecoverMarks[dynamic.stmt] = true
				}

				if !packageDeferRecoverMarks[dynamic.stmt] {
					continue
				}

				if declared {
					packageMarkClearers[funcDecl] = true
				} else {
					clearMethodsNamed(function.Name(), withoutReceiver(signature))
				}
			}

			return true
		})
	}
}

// deferredByName reports whether a deferred call of a function hands golib the function itself, and not a thunk that hides
// its name: a function, or a method with a pointer receiver, that has no parameters and no results.
func deferredByName(function *types.Func) bool {
	signature := function.Type().(*types.Signature)

	if signature.Params().Len() > 0 || signature.Results().Len() > 0 {
		return false
	}

	if signature.Recv() == nil {
		return true
	}

	_, pointer := types.Unalias(signature.Recv().Type()).(*types.Pointer)

	return pointer
}

// calleeName is the name in a call's callee, `f` of `f(x)`, `(f)(x)` and `f[int](x)`, or the callee itself.
func calleeName(fun ast.Expr) ast.Expr {
	switch callee := ast.Unparen(fun).(type) {
	case *ast.IndexExpr:
		return ast.Unparen(callee.X)
	case *ast.IndexListExpr:
		return ast.Unparen(callee.X)
	default:
		return callee
	}
}

// deferCallee resolves a deferred call's callee: the function it names, or, where the callee is known only when the
// statement runs, the type of the func value, and the name of an interface's method. All are zero for a literal and a
// built-in.
func deferCallee(fun ast.Expr, info *types.Info) (function *types.Func, dynamic types.Type, method string) {
	fun = ast.Unparen(fun)

	// An instantiated generic callee (`f[T](x)`) is its base function; an element (`handlers[i](x)`) is a func value.
	switch indexed := fun.(type) {
	case *ast.IndexExpr:
		if info.Types[indexed.Index].IsType() {
			fun = ast.Unparen(indexed.X)
		}
	case *ast.IndexListExpr:
		fun = ast.Unparen(indexed.X)
	}

	switch callee := fun.(type) {
	case *ast.FuncLit:
		return nil, nil, ""
	case *ast.Ident:
		switch obj := info.Uses[callee].(type) {
		case *types.Func:
			return obj.Origin(), nil, ""
		case *types.Var:
			return nil, obj.Type(), ""
		default:
			return nil, nil, ""
		}
	case *ast.SelectorExpr:
		if selection, ok := info.Selections[callee]; ok {
			switch {
			case selection.Kind() == types.FieldVal:
				return nil, selection.Type(), ""
			case types.IsInterface(selection.Recv()), isInterfaceMethod(selection.Obj()):
				// The method's own receiver decides: a struct that embeds the interface promotes a dynamic call too.
				return nil, selection.Type(), callee.Sel.Name
			default:
				if named, ok := selection.Obj().(*types.Func); ok {
					return named.Origin(), nil, ""
				}

				return nil, nil, ""
			}
		}

		// A qualified identifier: a function of another package never takes this package's mark, and a
		// package-level func value of another package is dynamic.
		switch obj := info.Uses[callee.Sel].(type) {
		case *types.Var:
			return nil, obj.Type(), ""
		case *types.Func:
			return obj.Origin(), nil, ""
		default:
			return nil, nil, ""
		}
	default:
		return nil, info.TypeOf(fun), ""
	}
}

// isInterfaceMethod reports whether a selected method is declared by an interface.
func isInterfaceMethod(method types.Object) bool {
	signature, ok := method.Type().(*types.Signature)

	return ok && signature.Recv() != nil && types.IsInterface(signature.Recv().Type())
}

// directRecoverCalls returns the builtin recover() calls a function body makes itself, a `defer recover()` included:
// not those of a nested function literal.
func directRecoverCalls(body *ast.BlockStmt, info *types.Info) []*ast.CallExpr {
	var calls []*ast.CallExpr

	ast.Inspect(body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			if isBuiltinRecoverCall(node, info) {
				calls = append(calls, node)
			}
		}

		return true
	})

	return calls
}

// deferredRecoverCall renders the call a `defer recover()` statement registers, or "" for any other statement and for
// the form convCallExpr renders (recoverFormNeverDeferred).
func deferredRecoverCall(deferStmt *ast.DeferStmt, info *types.Info) string {
	if !isBuiltinRecoverCall(deferStmt.Call, info) {
		return ""
	}

	switch site := packageRecoverForms[deferStmt.Call]; site.form {
	case recoverFormExported:
		return "builtin.deferredRecover(GoFrame.IsDeferredCall())"
	case recoverFormFlagged:
		return fmt.Sprintf("builtin.deferredRecover(%s)", site.local)
	case recoverFormChecked:
		return "builtin.deferredRecoverChecked()"
	case recoverFormNeverDeferred:
		return ""
	default:
		return "builtin.deferredRecover()"
	}
}

func isBuiltinRecoverCall(call *ast.CallExpr, info *types.Info) bool {
	ident, ok := ast.Unparen(call.Fun).(*ast.Ident)

	if !ok || len(call.Args) != 0 {
		return false
	}

	builtin, ok := info.Uses[ident].(*types.Builtin)

	return ok && builtin.Name() == "recover"
}

// recoverFlagName names the local a recovering function takes the mark into: recoverFlagLocalName, unless the
// function already uses that identifier, when the converter's own ᒐ prefix keeps the two apart.
func recoverFlagName(funcDecl *ast.FuncDecl) string {
	taken := false

	ast.Inspect(funcDecl, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok && ident.Name == recoverFlagLocalName {
			taken = true
		}

		return !taken
	})

	if taken {
		return GoFrameVar + recoverFlagLocalName
	}

	return recoverFlagLocalName
}

// matchesSignature reports whether a func value of type value can hold a function of type sig. A generic one is held
// instantiated, so its shape decides alone: a mark too many costs nothing, since only a function that recovers reads it.
func matchesSignature(value, sig *types.Signature, generic bool) bool {
	return types.Identical(value, sig) || generic && value.Params().Len() == sig.Params().Len() &&
		value.Results().Len() == sig.Results().Len() && value.Variadic() == sig.Variadic()
}

// isMethodExpressionOf reports whether a func value of type value can hold a method expression of a method: `me := (*T).rec`
// takes the receiver as its first parameter, so its type is func(*T) where the method's own is func(). The first parameter's
// type must have a method of the name, which a promotion or an interface gives it too; plain is the method's signature
// without its receiver.
func isMethodExpressionOf(value *types.Signature, name string, plain *types.Signature, generic bool) bool {
	params := value.Params()

	if params.Len() == 0 || value.Variadic() && params.Len() == 1 {
		return false
	}

	rest := make([]*types.Var, 0, params.Len()-1)

	for i := 1; i < params.Len(); i++ {
		rest = append(rest, params.At(i))
	}

	if !matchesSignature(types.NewSignatureType(nil, nil, nil, types.NewTuple(rest...), value.Results(), value.Variadic()), plain, generic) {
		return false
	}

	methods := types.NewMethodSet(params.At(0).Type())

	for i := 0; i < methods.Len(); i++ {
		if methods.At(i).Obj().Name() == name {
			return true
		}
	}

	return false
}

// isMakeFuncBody reports whether a function has the type reflect.MakeFunc takes, func([]reflect.Value) []reflect.Value: the
// func made from it may have any type, and calling that func calls it.
func isMakeFuncBody(sig *types.Signature) bool {
	return sig.Params().Len() == 1 && sig.Results().Len() == 1 && !sig.Variadic() &&
		isReflectValueSlice(sig.Params().At(0).Type()) && isReflectValueSlice(sig.Results().At(0).Type())
}

func isReflectValueSlice(t types.Type) bool {
	slice, ok := t.Underlying().(*types.Slice)

	if !ok {
		return false
	}

	named, ok := types.Unalias(slice.Elem()).(*types.Named)

	return ok && named.Obj().Name() == "Value" && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "reflect"
}

// withoutReceiver is a signature's parameters and results alone, for comparing a method with a func value.
func withoutReceiver(sig *types.Signature) *types.Signature {
	return types.NewSignatureType(nil, nil, nil, sig.Params(), sig.Results(), sig.Variadic())
}

// hasRecoverMarkedDefer reports whether a function body registers a defer with `recovers: true` (see
// collectRecoverForms): defer-to-finally lowering leaves such a function as it was.
func (v *Visitor) hasRecoverMarkedDefer(body *ast.BlockStmt) bool {
	marked := false

	ast.Inspect(body, func(n ast.Node) bool {
		if deferStmt, ok := n.(*ast.DeferStmt); ok && packageDeferRecoverMarks[deferStmt] {
			marked = true
		}

		return !marked
	})

	return marked
}

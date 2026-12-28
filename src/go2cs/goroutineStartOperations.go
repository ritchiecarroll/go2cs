// goroutineStartOperations.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/build"
	"go/token"
	"go/types"
	"path/filepath"
)

// This file answers one question for collectMovedInitVars: may the initializer of a package variable start a goroutine
// that runs code of this package while the initializer runs?
//
// Such an initializer cannot be a C# field initializer. Field initializers run inside the class's type initializer, a
// goroutine that reads a static of the class waits until that has finished, and an initializer that waits for the
// goroutine then never returns. In ᴛᴛinit it runs after the type initializer.
//
// "May" is the right question, because a wrong yes costs one more init method in the C# text and a wrong no is a
// program that hangs. A goroutine starts here in one of these ways:
//
//   - a `go` statement;
//   - a call into a package outside the standard library that is given code of this package, or a call of such a
//     function through an interface or a func value: what that function does with the code is not looked at;
//   - a call into the standard library that is given code of this package and may run it on a goroutine
//     (goroutineStartingStdFuncs, goroutineStartingStdPackages);
//   - a call of a func value, where a literal or a function that an initializer, or what it reaches,
//     uses as a value does one of these;
//   - a call of a function or method of this package that does one of these, also through an interface, and also where a
//     package that was given the value calls the method (fmt calls String).
//
// "Code of this package" is a func, or a value with methods that this package declares: directly, in a field, an
// element, a pointer or a type argument, or behind an interface that a type of this package implements.

// goroutineStartingStdFuncs lists the standard-library functions that run a function argument on a goroutine, by
// types.Func.FullName. Census of GOROOT 1.26.11 (m17 review, 2026-12-01): every exported function or method with a
// function-typed or any-typed parameter, read for whether the argument runs on another goroutine. sync.WaitGroup.Go and
// testing's Run, RunParallel and Benchmark hold a `go` statement; time.AfterFunc runs f from a timer goroutine;
// context.AfterFunc starts one when the context is done; iter.Pull and Pull2 run the sequence on a coroutine, a
// goroutine of its own here (iter_impl.cs); SetFinalizer and AddCleanup run on the finalizer goroutine; synctest.Test
// runs f in a bubble goroutine; F.Fuzz runs each input through T.Run. A function that only calls its argument
// (slices.SortFunc, strings.Map, sync.Once.Do) is not here: it runs on the caller's goroutine.
var goroutineStartingStdFuncs = map[string]bool{
	"(*sync.WaitGroup).Go":     true,
	"time.AfterFunc":           true,
	"context.AfterFunc":        true,
	"iter.Pull":                true,
	"iter.Pull2":               true,
	"runtime.SetFinalizer":     true,
	"runtime.AddCleanup":       true,
	"(*testing.T).Run":         true,
	"(*testing.B).Run":         true,
	"(*testing.B).RunParallel": true,
	"testing.Benchmark":        true,
	"(*testing.F).Fuzz":        true,
	"testing/synctest.Test":    true,
}

// goroutineStartingStdPackages lists the standard-library packages whose functions run the handlers, drivers, readers
// and callbacks they are given on goroutines of their own. Census of GOROOT 1.26.12: the packages that hold a `go`
// statement outside their tests, without those whose goroutines run only their own code (os/signal, runtime/pprof,
// runtime/trace, internal/...) and those listed by function above.
var goroutineStartingStdPackages = map[string]bool{
	"crypto/tls":        true,
	"database/sql":      true,
	"net":               true,
	"net/http":          true,
	"net/http/fcgi":     true,
	"net/http/httptest": true,
	"net/http/httputil": true,
	"net/rpc":           true,
	"net/rpc/jsonrpc":   true,
	"os/exec":           true,
}

// goroutineStarts holds what the package's functions and initializers do that may start a goroutine.
type goroutineStarts struct {
	fset      *token.FileSet
	pkg       *types.Package
	info      *types.Info
	gorootSrc string

	named          []*types.Named          // the package's types that have methods
	foreign        map[*types.Package]bool // isForeign's answers
	storesForeign  bool                    // code of this package is put into a value of another package's type
	importsForeign bool                    // the package imports a package outside the standard library
	valueStarts    bool                    // a literal or a function that the package uses as a value starts a goroutine
	functionStarts func(*types.Func) bool  // the function, or one that it reaches, starts a goroutine
}

// startFacts is what one function body or initializer does.
type startFacts struct {
	starts         bool // it starts a goroutine itself, or hands code over to a function that may
	callsFuncValue bool
	calls          map[*types.Func]bool // the package's functions it names, and the methods it may reach dynamically
}

func newGoroutineStarts(fset *token.FileSet, pkg *types.Package, info *types.Info, syntax []*ast.File) *goroutineStarts {
	g := &goroutineStarts{fset: fset, pkg: pkg, info: info, gorootSrc: filepath.Join(build.Default.GOROOT, "src"), foreign: map[*types.Package]bool{}}

	for _, name := range pkg.Scope().Names() {
		if typeName, ok := pkg.Scope().Lookup(name).(*types.TypeName); ok && !typeName.IsAlias() {
			if named, ok := typeName.Type().(*types.Named); ok && !types.IsInterface(named) && types.NewMethodSet(types.NewPointer(named)).Len() > 0 {
				g.named = append(g.named, named)
			}
		}
	}

	for _, file := range syntax {
		ast.Inspect(file, func(n ast.Node) bool {
			if n != nil && !g.importsForeign {
				if ident, ok := n.(*ast.Ident); ok {
					if used, ok := info.Uses[ident].(*types.PkgName); ok && g.isForeign(used.Imported()) {
						g.importsForeign = true
					}
				}
			}

			g.noteStore(n)
			return true
		})
	}

	facts := map[*types.Func]startFacts{}

	for _, file := range syntax {
		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				if funcObj, ok := info.Defs[decl.Name].(*types.Func); ok && decl.Body != nil {
					facts[funcObj] = g.factsOf(decl.Body)

				}
			}
		}
	}

	// First without the calls of func values. If none of the values starts a goroutine then, calling one does not either.
	g.computeFunctionStarts(facts)

	if g.valueStarts = g.anyValueStarts(syntax, facts); g.valueStarts {
		g.computeFunctionStarts(facts)
	}

	return g
}

func (g *goroutineStarts) computeFunctionStarts(facts map[*types.Func]startFacts) {
	calls, starts := map[*types.Func]map[*types.Func]bool{}, map[*types.Func]bool{}

	for funcObj, fact := range facts {
		calls[funcObj] = fact.calls
		starts[funcObj] = fact.starts || fact.callsFuncValue && g.valueStarts
	}

	readsHoisted := func(*types.Func) bool { return false }
	g.functionStarts = computeFuncReach(calls, nil, nil, starts, readsHoisted).startsGoroutineOf
}

// anyValueStarts reports whether a func literal or a function that the package uses as a value, not only as what a call
// names, may start a goroutine. Only the initializers and the functions that they reach count: what main or an init
// function makes, it makes after every initializer has run.
func (g *goroutineStarts) anyValueStarts(syntax []*ast.File, facts map[*types.Func]startFacts) bool {
	found := false
	called := map[ast.Node]bool{} // the literal or the name that a call calls

	visit := func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			fun, name := calledName(n)

			if name != nil {
				called[name] = true
			} else {
				called[fun] = true
			}
		case *ast.FuncLit:
			found = found || !called[n] && g.mayStart(n.Body)
		case *ast.Ident:
			if funcObj, ok := g.info.Uses[n].(*types.Func); ok && !called[n] {
				found = found || g.functionValueStarts(funcObj)
			}
		}

		return !found
	}

	reached := map[*types.Func]bool{}
	var reach func(calls map[*types.Func]bool)

	reach = func(calls map[*types.Func]bool) {
		for funcObj := range calls {
			if !reached[funcObj] {
				reached[funcObj] = true
				reach(facts[funcObj].calls)
			}
		}
	}

	bodies := map[*types.Func]*ast.BlockStmt{}

	for _, file := range syntax {
		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				if funcObj, ok := g.info.Defs[decl.Name].(*types.Func); ok && decl.Body != nil {
					bodies[funcObj] = decl.Body
				}
			case *ast.GenDecl:
				if decl.Tok == token.VAR {
					ast.Inspect(decl, visit)
					reach(g.factsOf(decl).calls)
				}
			}
		}
	}

	for funcObj, body := range bodies {
		if reached[funcObj] {
			ast.Inspect(body, visit)
		}
	}

	return found
}

func (g *goroutineStarts) functionValueStarts(funcObj *types.Func) bool {
	if isInterfaceMethod(funcObj) {
		found := g.isStartingStd(funcObj)

		g.forEachImplementation(funcObj, func(method *types.Func) {
			found = found || g.functionValueStarts(method)
		})

		return found
	}

	if funcObj.Pkg() == g.pkg {
		return g.functionStarts(funcObj.Origin())
	}

	return g.isStartingStd(funcObj) || g.storesForeign && g.isForeign(funcObj.Pkg())
}

// mayStart reports whether node, an initializer's expression, may start a goroutine that runs code of this package.
func (g *goroutineStarts) mayStart(node ast.Node) bool {
	facts := g.factsOf(node)

	if facts.starts || facts.callsFuncValue && g.valueStarts {
		return true
	}

	for called := range facts.calls {
		if g.functionStarts(called) {
			return true
		}
	}

	return false
}

func (g *goroutineStarts) factsOf(node ast.Node) startFacts {
	facts := startFacts{calls: map[*types.Func]bool{}}

	ast.Inspect(node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.GoStmt:
			facts.starts = true
		case *ast.Ident:
			if funcObj, ok := g.info.Uses[n].(*types.Func); ok && funcObj.Pkg() == g.pkg {
				facts.calls[funcObj.Origin()] = true
			}
		case *ast.RangeStmt:
			if _, isFunc := g.underlying(n.X).(*types.Signature); isFunc {
				facts.callsFuncValue = true
			}
		case *ast.SendStmt:
			// A goroutine of the other package may wait for the func at the other end of its channel.
			if g.importsForeign && g.carriesCode(n.Value, nil) {
				facts.starts = true
			}
		case *ast.AssignStmt:
			// So may one that runs what the other package's variable holds.
			facts.starts = facts.starts || g.assignsForeign(n, g.isForeign)
		case *ast.CallExpr:
			g.noteCall(n, &facts)
		}

		return true
	})

	return facts
}

// calledName returns what call calls, without parentheses and type arguments, and the name in it, if it has one.
func calledName(call *ast.CallExpr) (ast.Expr, *ast.Ident) {
	fun := ast.Unparen(call.Fun)

	switch index := fun.(type) {
	case *ast.IndexExpr:
		fun = ast.Unparen(index.X)
	case *ast.IndexListExpr:
		fun = ast.Unparen(index.X)
	}

	switch target := fun.(type) {
	case *ast.Ident:
		return fun, target
	case *ast.SelectorExpr:
		return fun, target.Sel
	}

	return fun, nil
}

func (g *goroutineStarts) noteCall(call *ast.CallExpr, facts *startFacts) {
	if fact, ok := g.info.Types[ast.Unparen(call.Fun)]; ok && (fact.IsType() || fact.IsBuiltin()) {
		return
	}

	fun, name := calledName(call)

	if _, ok := fun.(*ast.FuncLit); ok {
		return // its body is part of the node
	}

	var receiver ast.Expr

	if selector, ok := fun.(*ast.SelectorExpr); ok && g.info.Selections[selector] != nil {
		receiver = selector.X
	}

	var callee *types.Func

	if name != nil {
		callee, _ = g.info.Uses[name].(*types.Func)
	}

	// What the call hands over, and the methods of this package that whoever gets it may call.
	handsCode := false

	for _, arg := range call.Args {
		handsCode = g.carriesCode(arg, facts.calls) || handsCode
	}

	if receiver != nil && (callee == nil || callee.Pkg() != g.pkg) {
		handsCode = g.carriesCode(receiver, facts.calls) || handsCode
	}

	if name != nil {
		if instance, ok := g.info.Instances[name]; ok {
			for i := range instance.TypeArgs.Len() {
				handsCode = g.typeCarriesCode(instance.TypeArgs.At(i), facts.calls, nil) || handsCode
			}
		}
	}

	switch {
	case callee == nil:
		// A func value: a function or a literal of this package, or what another package returned.
		facts.callsFuncValue = true
		facts.starts = facts.starts || handsCode && g.importsForeign

	case isInterfaceMethod(callee):
		// The method of any type of this package that could be behind the interface, or one of another package's.
		g.forEachImplementation(callee, func(method *types.Func) {
			if method.Pkg() == g.pkg {
				facts.calls[method.Origin()] = true
			} else if g.storesForeign && g.isForeign(method.Pkg()) {
				facts.starts = true
			}
		})

		facts.starts = facts.starts || handsCode && (g.importsForeign || g.isStartingStd(callee))

	case callee.Pkg() != g.pkg && handsCode:
		facts.starts = facts.starts || g.isForeign(callee.Pkg()) || g.isStartingStd(callee)
	}
}

// isForeign reports whether pkg is another package, outside the standard library.
func (g *goroutineStarts) isForeign(pkg *types.Package) bool {
	if pkg == nil || pkg == g.pkg || pkg == types.Unsafe {
		return false
	}

	if answer, ok := g.foreign[pkg]; ok {
		return answer
	}

	g.foreign[pkg] = true

	// The scope of a package read from source holds a declaration with a position. A package without one is read as
	// outside GOROOT: counting a call a start only relocates.
	for _, name := range pkg.Scope().Names() {
		if declFile := g.fset.Position(pkg.Scope().Lookup(name).Pos()).Filename; declFile != "" {
			g.foreign[pkg] = !isPathUnder(declFile, g.gorootSrc)
			break
		}
	}

	return g.foreign[pkg]
}

func (g *goroutineStarts) isStartingStd(callee *types.Func) bool {
	callee = callee.Origin()

	return callee.Pkg() != nil && !g.isForeign(callee.Pkg()) &&
		(goroutineStartingStdPackages[callee.Pkg().Path()] || goroutineStartingStdFuncs[callee.FullName()])
}

// noteStore notes a node that puts code of this package into a value of another package's type: a field of a composite
// literal, an assignment, or a conversion (`http.HandlerFunc(serve)`). A later call may hand over that value, whose
// own type does not show what is in it.
func (g *goroutineStarts) noteStore(n ast.Node) {
	if g.storesForeign {
		return
	}

	switch n := n.(type) {
	case *ast.CompositeLit:
		if !g.isForeignType(g.info.TypeOf(n)) {
			return
		}

		for _, elt := range n.Elts {
			if pair, ok := elt.(*ast.KeyValueExpr); ok {
				elt = pair.Value
			}

			g.storesForeign = g.storesForeign || g.carriesCode(elt, nil)
		}

	case *ast.AssignStmt:
		g.storesForeign = g.assignsForeign(n, func(*types.Package) bool { return true })

	case *ast.CallExpr:
		if fact, ok := g.info.Types[ast.Unparen(n.Fun)]; ok && fact.IsType() && len(n.Args) == 1 && g.isForeignType(fact.Type) {
			g.storesForeign = g.carriesCode(n.Args[0], nil)
		}
	}
}

// assignsForeign reports whether an assignment puts code of this package into a variable or a field that a package
// which matches declares.
func (g *goroutineStarts) assignsForeign(assign *ast.AssignStmt, matches func(*types.Package) bool) bool {
	if len(assign.Lhs) != len(assign.Rhs) {
		return false
	}

	for i, lhs := range assign.Lhs {
		if selector, ok := ast.Unparen(lhs).(*ast.SelectorExpr); ok {
			target := g.info.Uses[selector.Sel]

			if target != nil && target.Pkg() != g.pkg && matches(target.Pkg()) && g.carriesCode(assign.Rhs[i], nil) {
				return true
			}
		}
	}

	return false
}

func (g *goroutineStarts) isForeignType(t types.Type) bool {
	if t == nil {
		return false
	}

	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = pointer.Elem()
	}

	named, ok := types.Unalias(t).(*types.Named)

	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg() != g.pkg
}

// carriesCode reports whether the value of expr may hold code of this package. The methods that whoever gets the value
// may call are added to methods, where that is not nil.
func (g *goroutineStarts) carriesCode(expr ast.Expr, methods map[*types.Func]bool) bool {
	fact, ok := g.info.Types[expr]

	if !ok || fact.IsNil() || fact.Value != nil {
		return false
	}

	// A function of another package, by name.
	if selector, ok := ast.Unparen(expr).(*ast.SelectorExpr); ok && g.info.Selections[selector] == nil {
		if funcObj, ok := g.info.Uses[selector.Sel].(*types.Func); ok && funcObj.Pkg() != g.pkg {
			return false
		}
	}

	return g.typeCarriesCode(fact.Type, methods, nil)
}

func (g *goroutineStarts) typeCarriesCode(t types.Type, methods map[*types.Func]bool, seen map[types.Type]bool) bool {
	t = types.Unalias(t)

	if seen[t] {
		return false
	}

	if seen == nil {
		seen = map[types.Type]bool{}
	}

	seen[t] = true
	carries := false

	switch t := t.(type) {
	case *types.Signature, *types.TypeParam:
		return true

	case *types.Interface:
		return g.interfaceCarriesCode(t, methods)

	case *types.Named:
		for i := range t.TypeArgs().Len() {
			carries = g.typeCarriesCode(t.TypeArgs().At(i), methods, seen) || carries
		}

		if iface, ok := t.Underlying().(*types.Interface); ok {
			return g.interfaceCarriesCode(iface, methods) || carries
		}

		if t.Obj().Pkg() != g.pkg {
			// What another package's type holds of this package was put there.
			return carries || g.storesForeign && g.typeCarriesCode(t.Underlying(), nil, seen)
		}

		if set := types.NewMethodSet(types.NewPointer(t)); set.Len() > 0 {
			addMethods(set, g.pkg, methods)
			carries = true
		}

		return g.typeCarriesCode(t.Underlying(), methods, seen) || carries

	case *types.Pointer:
		return g.typeCarriesCode(t.Elem(), methods, seen)
	case *types.Slice:
		return g.typeCarriesCode(t.Elem(), methods, seen)
	case *types.Array:
		return g.typeCarriesCode(t.Elem(), methods, seen)
	case *types.Chan:
		return g.typeCarriesCode(t.Elem(), methods, seen)
	case *types.Map:
		carries = g.typeCarriesCode(t.Key(), methods, seen)
		return g.typeCarriesCode(t.Elem(), methods, seen) || carries

	case *types.Struct:
		for i := range t.NumFields() {
			carries = g.typeCarriesCode(t.Field(i).Type(), methods, seen) || carries
		}

	case *types.Tuple:
		for i := range t.Len() {
			carries = g.typeCarriesCode(t.At(i).Type(), methods, seen) || carries
		}
	}

	return carries
}

// interfaceCarriesCode: a type of this package may be behind the interface.
func (g *goroutineStarts) interfaceCarriesCode(iface *types.Interface, methods map[*types.Func]bool) bool {
	carries := g.storesForeign

	for _, named := range g.named {
		set := types.NewMethodSet(types.NewPointer(named))

		if implementsByName(set, iface) {
			addMethods(set, g.pkg, methods)
			carries = true
		}
	}

	return carries
}

// forEachImplementation calls visit with the method that each type of this package, which could be behind the
// interface, has for the interface method callee.
func (g *goroutineStarts) forEachImplementation(callee *types.Func, visit func(*types.Func)) {
	iface, ok := callee.Signature().Recv().Type().Underlying().(*types.Interface)

	for _, named := range g.named {
		set := types.NewMethodSet(types.NewPointer(named))

		if ok && !implementsByName(set, iface) {
			continue
		}

		if selection := set.Lookup(callee.Pkg(), callee.Name()); selection != nil {
			if method, ok := selection.Obj().(*types.Func); ok && !isInterfaceMethod(method) {
				visit(method)
			}
		}
	}
}

// implementsByName asks for the interface's methods by name alone, which holds for a generic type too.
func implementsByName(set *types.MethodSet, iface *types.Interface) bool {
	for i := range iface.NumMethods() {
		if set.Lookup(iface.Method(i).Pkg(), iface.Method(i).Name()) == nil {
			return false
		}
	}

	return true
}

func addMethods(set *types.MethodSet, pkg *types.Package, methods map[*types.Func]bool) {
	if methods == nil {
		return
	}

	for i := range set.Len() {
		if method, ok := set.At(i).Obj().(*types.Func); ok && method.Pkg() == pkg {
			methods[method.Origin()] = true
		}
	}
}

func (g *goroutineStarts) underlying(expr ast.Expr) types.Type {
	if t := g.info.TypeOf(expr); t != nil {
		return t.Underlying()
	}

	return nil
}

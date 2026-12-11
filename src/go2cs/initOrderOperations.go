// initOrderOperations.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// PackageInitFileName is the synthetic per-package file that carries the ordered static
// constructor for package-level vars whose initialization order cannot be reproduced by C#'s
// static-field-initializer execution order (see packageMovedInitVars). Named to not collide with
// any converted `<gofile>.cs` (no stdlib Go source file is named package_init.go).
const PackageInitFileName = "package_init.cs"

// packageMovedInitVars holds the package-level vars whose initializer must be RELOCATED into an
// ordered static constructor, mapped to their InitOrder ordinal. Go initializes package-level vars
// in dependency order (types.Info.InitOrder); C# runs static field initializers in textual order
// WITHIN a class part and in an unspecified order ACROSS parts (separate source files). So an
// initializer whose Go dependencies include a package var that is declared in a DIFFERENT file
// (cross-part order is undefined — syscall's `Stdin = getStdHandle(…)` read zsyscall_windows.go's
// `procGetStdHandle` while still nil), or LATER in the SAME file (a forward reference C# reads as
// the zero value), or that was itself relocated (its value is only assigned in the ctor, after
// every field initializer) cannot stay a C# field initializer. Those vars are emitted as BARE
// fields plus a tiny `initᴛ<name>()` method IN THEIR HOME FILE (so the rendered expression keeps
// the file's own using aliases), and a per-package `static <pkg>_package()` ctor (package_init.cs)
// calls the methods in InitOrder — which, because C# runs all static field initializers (every
// part) BEFORE any static-ctor body, is guaranteed to see every non-relocated dependency already
// initialized. Dependencies are resolved TRANSITIVELY through same-package function/method bodies
// and function literals, mirroring Go's own initialization-order analysis (spec: "references …
// directly or through function calls"). Keyed by the var's types.Object (interned per variable).
//
// A dependency is not only a package VAR. A Go CONSTANT whose C# form is an INITIALIZED FIELD —
// the string and GoBigConst residue that cannot be a get-only property
// (constEmittedAsInitializedField) — is an ordinary static field initializer too, so it carries
// the identical hazard even though Go treats it as compile-time and lists no initialization order
// for it at all. Every other const C# cannot declare `const` is emitted as a property and is
// order-free; see visitValueSpec.go's CONST arm.
var packageMovedInitVars map[types.Object]int

// packageMovedInitMethods maps each relocated initializer's InitOrder ordinal to the name of the
// per-file init method that performs the assignment; the package_init.cs ctor calls them in
// ordinal order.
var packageMovedInitMethods map[int]string

// packageTestInitHookMethod names the module initializer an internal test variant on the RECOMPILE
// model emits when its own _test.go files add relocated initializers to the production class
// (writeTestVariantInitFile). A C# class gets ONE static ctor across all its parts and production's
// package_init.cs already holds it, so the test side cannot declare a second; it forces that ctor
// and then runs its own relocations. The doubled marker keeps every real relocated-var method name
// (`init<ᴛ><name>`) out of the collision space.
//
// It was once a classic partial the production ctor called LAST, declared in package_init.cs under
// -tests only. That made package_init.cs -- a file -stdlib and -tests both write -- differ by mode
// (the H7 consolidated re-emit found internal/trace and runtime/windows flipping), and in the corpus
// nothing implemented it. Production now never mentions the test side (H7 ruling F).
var packageTestInitHookMethod = "init" + TempVarMarker + TempVarMarker + "tests"

// collectMovedInitVars flags the package-level var initializers that must be relocated into the
// ordered static constructor (see packageMovedInitVars). It walks types.Info.InitOrder — Go's
// dependency-sorted list of package-level initializers — resolving each initializer's same-package
// var dependencies transitively through called/referenced package functions (and func-literal
// bodies, which Go's own analysis also treats as references), then flags the initializer when a
// dependency is cross-file, a same-file forward reference, or itself already flagged.
func collectMovedInitVars(fset *token.FileSet, pkg *types.Package, info *types.Info, syntax []*ast.File) {
	// Decided here so every driver agrees: lazy vars (lazyPackageVarOperations.go), literal names (funcLitGoNames.go).
	collectLazyPackageVars(fset, pkg, info, syntax)
	collectFuncLitGoNames(info, syntax)
	collectAliasTypeSpecs(info, syntax)

	scope := pkg.Scope()

	// Per-function direct references: package-level vars read and package functions/methods
	// referenced by each function body in the package (methods included — their *types.Func is
	// the map key either way). Built over the FULL syntax set (including files skipped for
	// manual conversion — dependency analysis is about Go semantics, not emission).
	funcVarRefs := map[*types.Func]map[*types.Var]bool{}
	funcFuncRefs := map[*types.Func]map[*types.Func]bool{}
	funcConstRefs := map[*types.Func]map[*types.Const]bool{}
	funcStartsGoroutine := map[*types.Func]bool{}

	collectRefs := func(node ast.Node, vars map[*types.Var]bool, funcs map[*types.Func]bool, consts map[*types.Const]bool) {
		ast.Inspect(node, func(n ast.Node) bool {
			ident, ok := n.(*ast.Ident)

			if !ok {
				return true
			}

			switch obj := info.Uses[ident].(type) {
			case *types.Var:
				if obj.Parent() == scope {
					vars[obj] = true
				}
			case *types.Func:
				funcs[obj] = true
			case *types.Const:
				// Only a package-scope const that is emitted as an INITIALIZED FIELD carries an
				// initialization-order hazard; a real C# `const` is folded by the compiler, and a
				// get-only property re-evaluates at every read — both are order-free (see
				// constEmittedAsInitializedField).
				if obj.Parent() == scope && constEmittedAsInitializedField(obj) {
					consts[obj] = true
				}
			}

			return true
		})
	}

	for _, file := range syntax {
		for _, decl := range file.Decls {
			funcDecl, ok := decl.(*ast.FuncDecl)

			if !ok || funcDecl.Body == nil {
				continue
			}

			funcObj, ok := info.Defs[funcDecl.Name].(*types.Func)

			if !ok {
				continue
			}

			vars := map[*types.Var]bool{}
			funcs := map[*types.Func]bool{}
			consts := map[*types.Const]bool{}
			collectRefs(funcDecl.Body, vars, funcs, consts)
			funcStartsGoroutine[funcObj] = containsGoStmt(funcDecl.Body) || handsFuncToForeignCall(fset, info, pkg, funcDecl.Body)
			funcVarRefs[funcObj] = vars
			funcFuncRefs[funcObj] = funcs
			funcConstRefs[funcObj] = consts
		}
	}

	// Transitive closure: all package vars reachable from a function (cycle-safe, memoized).
	closureCache := map[*types.Func]map[*types.Var]bool{}
	inProgress := map[*types.Func]bool{}

	var funcClosure func(fn *types.Func) map[*types.Var]bool

	funcClosure = func(fn *types.Func) map[*types.Var]bool {
		if cached, ok := closureCache[fn]; ok {
			return cached
		}

		if inProgress[fn] {
			return nil // recursion cycle — the outer walk already accumulates these refs
		}

		directVars, hasBody := funcVarRefs[fn]

		if !hasBody {
			return nil // imported/bodyless (asm) function — no same-package var deps
		}

		inProgress[fn] = true
		result := map[*types.Var]bool{}

		for varObj := range directVars {
			result[varObj] = true
		}

		for callee := range funcFuncRefs[fn] {
			for varObj := range funcClosure(callee) {
				result[varObj] = true
			}
		}

		delete(inProgress, fn)
		closureCache[fn] = result

		return result
	}

	// Same transitive closure over the INITIALIZED-FIELD CONSTS a function reaches. A Go constant
	// whose value is a string (`const labelPipe label = "pipe"`), or whose magnitude escapes to
	// GoBigConst, has neither a C# `const` form nor a property form — it is emitted as a
	// `static readonly` FIELD (see constEmittedAsInitializedField), so it is subject to exactly
	// the cross-part field-initializer ordering C# leaves undefined, just like a package var.
	constClosureCache := map[*types.Func]map[*types.Const]bool{}
	constInProgress := map[*types.Func]bool{}

	var constClosure func(fn *types.Func) map[*types.Const]bool

	constClosure = func(fn *types.Func) map[*types.Const]bool {
		if cached, ok := constClosureCache[fn]; ok {
			return cached
		}

		if constInProgress[fn] {
			return nil // recursion cycle — the outer walk already accumulates these refs
		}

		directConsts, hasBody := funcConstRefs[fn]

		if !hasBody {
			return nil // imported/bodyless (asm) function — no same-package const deps
		}

		constInProgress[fn] = true
		result := map[*types.Const]bool{}

		for constObj := range directConsts {
			result[constObj] = true
		}

		for callee := range funcFuncRefs[fn] {
			for constObj := range constClosure(callee) {
				result[constObj] = true
			}
		}

		delete(constInProgress, fn)
		constClosureCache[fn] = result

		return result
	}

	// Tier C's extra edge: does a function TRANSITIVELY reach a body that reads a hoisted
	// string-literal field? Those fields are ordinary C# static field initializers declared above
	// their first-using function, so they are subject to the very cross-part ordering C# leaves
	// undefined — a package-level var initializer that calls such a function could observe
	// `default(@string)` ("") instead of the literal. Relocating that initializer into the ordered
	// static ctor closes the class, because C# runs EVERY static field initializer (all parts)
	// before any static-ctor body. Same memoized, cycle-safe shape as funcClosure above; keyed on
	// the same funcFuncRefs graph (see hoistedLiteralOperations.go §4.4).
	hoistReaderCache := map[*types.Func]bool{}
	hoistInProgress := map[*types.Func]bool{}

	var readsHoistedClosure func(fn *types.Func) bool

	readsHoistedClosure = func(fn *types.Func) bool {
		if cached, ok := hoistReaderCache[fn]; ok {
			return cached
		}

		if hoistInProgress[fn] {
			return false // recursion cycle — the outer walk already accumulates this edge
		}

		hoistInProgress[fn] = true
		result := funcReadsHoistedLiteral(fn)

		if !result {
			for callee := range funcFuncRefs[fn] {
				if readsHoistedClosure(callee) {
					result = true
					break
				}
			}
		}

		delete(hoistInProgress, fn)
		hoistReaderCache[fn] = result

		return result
	}

	// Does a function TRANSITIVELY start a goroutine? An initializer that does must not run as a field initializer of
	// a package outside GOROOT: field initializers run inside the class's type initializer (initPackageVars), and a
	// goroutine that reads a static of the class waits for that type initializer to finish, so an initializer that waits
	// for the goroutine never returns (hunt program m17). Relocated into ᴛᴛinit it runs after the type initializer; in a
	// program, on the startup thread. A function counts as a start when it holds a `go` statement, when it hands a
	// function value to a function or method of another package outside GOROOT (a module helper may run it on a
	// goroutine) or to a standard-library function that runs its argument on one (goroutineStartingStdFuncs), or when
	// it calls one that does. A library or test host runs ᴛᴛinit
	// inside its module initializer, where the read still waits (KnownIssues: package initialization outside the
	// standard library), and a goroutine started through an interface method or a function value this package calls is
	// not in this closure. Same memoized, cycle-safe shape as above.
	goroutineCache := map[*types.Func]bool{}
	goroutineInProgress := map[*types.Func]bool{}

	var startsGoroutineClosure func(fn *types.Func) bool

	startsGoroutineClosure = func(fn *types.Func) bool {
		if cached, ok := goroutineCache[fn]; ok {
			return cached
		}

		if goroutineInProgress[fn] {
			return false
		}

		goroutineInProgress[fn] = true
		result := funcStartsGoroutine[fn]

		if !result {
			for callee := range funcFuncRefs[fn] {
				if startsGoroutineClosure(callee) {
					result = true
					break
				}
			}
		}

		delete(goroutineInProgress, fn)
		goroutineCache[fn] = result

		return result
	}

	fileOf := func(pos token.Pos) string {
		if pos == token.NoPos {
			return ""
		}

		return fset.Position(pos).Filename
	}

	movedVars := map[*types.Var]bool{}

	// A package outside GOROOT also keeps the ORDER of its observable initializers (W2). Go runs every initializer in
	// InitOrder, so an initializer whose computation can be seen (observableInitializer) must not run before one that
	// precedes it. C# runs the field initializers of one file in text order, in an unspecified order across the files
	// of a partial class, and all of them before the relocated ones, so an observable initializer stays a field
	// initializer only while it shares the file of the first observable one and nothing before it was relocated.
	// The standard library is not touched: it keeps first-read initialization by ruling (owner, 2026-10-22).
	firstObservableFile := ""

	for ordinal, initializer := range info.InitOrder {
		// A var built on its first read (collectLazyPackageVars) has no place in the ordered ctor: its value cannot depend
		// on when it is built, and a reader that runs earlier simply builds it then.
		if len(initializer.Lhs) == 1 && isLazyPackageVar(initializer.Lhs[0]) {
			continue
		}

		// Direct references in the RHS — INCLUDING func-literal bodies: Go's analysis counts
		// references inside literals (and an IIFE literal actually executes at init time).
		directVars := map[*types.Var]bool{}
		directFuncs := map[*types.Func]bool{}
		directConsts := map[*types.Const]bool{}
		collectRefs(initializer.Rhs, directVars, directFuncs, directConsts)

		deps := map[*types.Var]bool{}
		constDeps := map[*types.Const]bool{}
		readsHoisted := false

		for varObj := range directVars {
			deps[varObj] = true
		}

		for constObj := range directConsts {
			constDeps[constObj] = true
		}

		for fn := range directFuncs {
			for varObj := range funcClosure(fn) {
				deps[varObj] = true
			}

			for constObj := range constClosure(fn) {
				constDeps[constObj] = true
			}

			if !readsHoisted && readsHoistedClosure(fn) {
				readsHoisted = true
			}
		}

		observable := currentPackageOutsideGoroot && observableInitializer(info, scope, initializer.Rhs)

		startsGoroutine := false

		// Only an initializer that runs something (observable) can start a goroutine while it runs; a function literal
		// held as a value starts nothing.
		if observable {
			startsGoroutine = containsGoStmt(initializer.Rhs) || handsFuncToForeignCall(fset, info, pkg, initializer.Rhs)

			for fn := range directFuncs {
				if startsGoroutine {
					break
				}

				startsGoroutine = startsGoroutineClosure(fn)
			}
		}

		if len(deps) == 0 && len(constDeps) == 0 && !readsHoisted && !observable {
			continue
		}

		// A hoisted-field reader on its own forces the move — the initializer need not depend on
		// any package var at all (`var greeting = greet()` where greet returns a hoisted literal).
		mustMove := readsHoisted || startsGoroutine

		if observable {
			lhsFile := fileOf(initializer.Lhs[0].Pos())

			if firstObservableFile == "" {
				firstObservableFile = lhsFile
			}

			if len(movedVars) > 0 || lhsFile != firstObservableFile {
				mustMove = true // an earlier initializer runs later in C#, or C# leaves the order across files open
			}
		}

		for _, lhs := range initializer.Lhs {
			lhsFile := fileOf(lhs.Pos())

			for dep := range deps {
				if movedVars[dep] {
					mustMove = true // depends on a relocated var — only the ctor assigns it
				} else if fileOf(dep.Pos()) != lhsFile {
					mustMove = true // cross-file: C# cross-part initializer order is undefined
				} else if dep.Pos() > lhs.Pos() {
					mustMove = true // same-file forward reference: C# reads the zero value
				}
			}

			// An initialized-FIELD const dependency is never itself relocatable (Go constants have
			// no initialization order), so only its DECLARATION SITE matters — the same two
			// hazards a var dependency has. `var pipeLabel = string(labelPipe) + "!"` reading a
			// named-string const declared in a later file is the surviving shape: the const's own
			// `static readonly` initializer may not have run, so the concatenation folds onto an
			// empty @string.
			for dep := range constDeps {
				if fileOf(dep.Pos()) != lhsFile {
					mustMove = true // cross-file: C# cross-part initializer order is undefined
				} else if dep.Pos() > lhs.Pos() {
					mustMove = true // same-file forward reference: C# reads the zero value
				}
			}
		}

		if !mustMove {
			continue
		}

		for _, lhs := range initializer.Lhs {
			movedVars[lhs] = true

			// Blank (`_`) initializers exist only for their (discarded) side effect/witness;
			// their value is never read, so their init order is immaterial. Leaving them inline
			// keeps the emission simple and never mis-orders a real reader. An OBSERVABLE one is
			// the exception: its effect is the point (`var _ = register(..)`), so it keeps its place.
			if lhs.Name() != "_" || observable {
				packageMovedInitVars[lhs] = ordinal
			}
		}
	}
}

// observableInitializer reports whether running a package-var initializer can be seen: a call, a method value, a
// receive, an index or a dereference, anything the lazy-var eligibility rules refuse (lazyInitializerRefusal). An
// initializer they accept builds a value nothing can observe being built, so when it runs does not matter.
//
// A call to one of orderInvisibleCalls, or to the builtin make or new, whose arguments are all constants or types is not
// observable either: it reads no package state and changes none, so `var ErrX = errors.New("x")` and
// `var cache = make(map[string]int)` stay field initializers wherever they are declared.
func observableInitializer(info *types.Info, scope *types.Scope, expr ast.Expr) bool {
	if orderInvisibleCall(info, expr) {
		return false
	}

	var deps []*types.Var
	return lazyInitializerRefusal(info, scope, expr, &deps) != ""
}

// orderInvisibleCalls are the standard-library functions whose call, over constant arguments, no program can observe
// running earlier or later than Go runs it: each builds and returns a new value from its arguments alone, reads no
// state another package can change and writes none. errors.New allocates an *errorString. fmt.Errorf formats its
// constant operands into a new error; with no error operand it wraps nothing, and its printer cache is internal to fmt.
//
// regexp.MustCompile and MustCompilePOSIX are order-invisible only over a pattern that compiles: the converter compiles
// the constant pattern with the same regexp package (orderInvisibleRegexps), and a pattern that does not compile panics,
// when that panic comes relative to the program's other initialization output being observable, so it stays ordered.
var orderInvisibleCalls = map[string]bool{
	"errors.New": true,
	"fmt.Errorf": true,
}

// orderInvisibleRegexps are the regexp constructors that panic on a pattern that does not compile, each with the compile
// function that decides it.
var orderInvisibleRegexps = map[string]func(string) (*regexp.Regexp, error){
	"regexp.MustCompile":      regexp.Compile,
	"regexp.MustCompilePOSIX": regexp.CompilePOSIX,
}

// regexpPatternCompiles reports whether call, a regexp constructor taking one pattern, is given a constant string that
// compile accepts.
func regexpPatternCompiles(info *types.Info, call *ast.CallExpr, compile func(string) (*regexp.Regexp, error)) bool {
	if len(call.Args) != 1 {
		return false
	}

	tv, ok := info.Types[call.Args[0]]

	if !ok || tv.Value == nil || tv.Value.Kind() != constant.String {
		return false
	}

	_, err := compile(constant.StringVal(tv.Value))
	return err == nil
}

// orderInvisibleCall reports whether expr is a call to one of orderInvisibleCalls, or to the builtin make or new, with
// every argument a constant or (for the builtins) a type, or to a regexp constructor over a constant pattern that
// compiles.
func orderInvisibleCall(info *types.Info, expr ast.Expr) bool {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)

	if !ok || call.Ellipsis.IsValid() {
		return false
	}

	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		builtin, ok := info.Uses[fun].(*types.Builtin)

		if !ok || (builtin.Name() != "make" && builtin.Name() != "new") {
			return false
		}
	case *ast.SelectorExpr:
		callee, ok := info.Uses[fun.Sel].(*types.Func)

		if !ok || callee.Pkg() == nil {
			return false
		}

		name := callee.Pkg().Path() + "." + callee.Name()

		if compile, isRegexp := orderInvisibleRegexps[name]; isRegexp {
			return regexpPatternCompiles(info, call, compile)
		}

		if !orderInvisibleCalls[name] {
			return false
		}
	default:
		return false
	}

	for _, argument := range call.Args {
		if tv, ok := info.Types[argument]; !ok || (tv.Value == nil && !tv.IsType()) {
			return false
		}
	}

	return true
}

// constEmittedAsInitializedField reports whether a package-scope Go CONSTANT is emitted as a C#
// `static readonly` FIELD WITH AN INITIALIZER — the only shape that carries an initialization-order
// hazard, because it is the only one whose value can be observed before it is assigned.
//
// The other two shapes cannot be: a real C# `const` is folded into every use site, and a get-only
// property (`internal static kind kindFile => 1;`) re-evaluates its expression on every read, so
// neither can ever hand back a zero value. That property form is what visitValueSpec.go's CONST arm
// emits for EVERY const C# cannot declare `const` — named types, uintptr, complex, untyped and
// out-of-int-range native ints alike — which is exactly why this predicate does not name them.
//
// Two forms stay initialized fields, because a property would rebuild an allocation on every read:
//
//   - a STRING-valued const (`static readonly @string s = "x"u8`, or a named-string wrapper such as
//     `const labelPipe label = "pipe"`) — the hoisted u8 literal;
//   - a const whose magnitude escapes every C# numeric type and falls to
//     `static readonly GoBigConst x = GoBigConst.Parse(…)` — a BigInteger parse.
//
// Mirrors those two emission decisions in visitValueSpec.go's CONST arm (the `constant.String` arm
// and `writeUntypedConst`). Where mirroring is not cheap it ERRS TOWARD `true`, because a false
// positive only costs one ordered relocation while a false negative reinstates the zero-value read
// this rule exists to prevent.
func constEmittedAsInitializedField(c *types.Const) bool {
	if c == nil {
		return false
	}

	switch c.Val().Kind() {
	case constant.String:
		// @string (and every [GoType("@string")] wrapper) is a struct holding a u8 literal, so a
		// string const is a `static readonly` field at package scope regardless of its Go type.
		return true
	case constant.Complex:
		// A complex const beyond its declared width falls to GoBigConst; a representable one is a
		// property. Distinguishing the two here would mean re-deriving exactComplexConstString's
		// per-width test, so take the safe side — package-level complex consts are vanishingly rare
		// and the only cost is a redundant relocation.
		return true
	case constant.Int:
		// GoBigConst.Parse is reached only when the value fits NEITHER int64 nor uint64; everything
		// narrower has a numeric C# form and therefore a property form.
		if _, exact := constant.Int64Val(c.Val()); exact {
			return false
		}

		_, exact := constant.Uint64Val(c.Val())

		return !exact
	case constant.Float:
		// Likewise: only a magnitude outside float64 (the `strconv.ParseFloat` failure the emission
		// tests) escapes to GoBigConst. Float64Val saturates to ±Inf there.
		value, _ := constant.Float64Val(c.Val())

		return math.IsInf(value, 0)
	}

	return false
}

// movedInitOrdinal reports whether obj is a relocated package-var initializer and, if so, its
// InitOrder ordinal (used to sequence the ctor's init-method calls).
func (v *Visitor) movedInitOrdinal(obj types.Object) (int, bool) {
	if packageMovedInitVars == nil || obj == nil {
		return 0, false
	}

	ordinal, ok := packageMovedInitVars[obj]
	return ordinal, ok
}

// packageInitMethodName composes the per-file init method name for a relocated var — the
// TempVarMarker makes a collision practically unreachable (ᴛ, U+1D1B, is an exotic glyph no
// real Go code uses — but it IS a Unicode letter, so a pathological Go identifier CAN contain
// it; see the marker-shape exposure note in ConversionStrategies-Reference.md), and a
// keyword-escaped var name (`@base`) drops its escape (the composed name is not a keyword).
func packageInitMethodName(csIDName string) string {
	return "init" + TempVarMarker + strings.TrimPrefix(csIDName, "@")
}

// recordMovedInitMethod registers a relocated initializer's per-file method for the ordered ctor.
func recordMovedInitMethod(ordinal int, methodName string) {
	packageLock.Lock()
	packageMovedInitMethods[ordinal] = methodName
	packageLock.Unlock()
}

// writePackageInitFile emits the synthetic per-package init file whose static constructor calls
// each relocated initializer's per-file init method in Go's InitOrder. When nothing was relocated it
// writes nothing, and retires a package_init.cs an EARLIER conversion generated at this path (see
// retireStalePackageInitFile). The methods live in their home files, so this file needs no using
// directives. It takes no conversion mode: -stdlib and -tests both write it, so it is the same file
// from either.
func writePackageInitFile(outputDir, packageNamespace, packageName string) error {
	if len(packageMovedInitMethods) == 0 && !packageEmitsInitChain {
		return retireStalePackageInitFile(outputDir)
	}

	packageClassName := getSanitizedImport(fmt.Sprintf("%s%s", packageName, PackageSuffix))

	var sb strings.Builder

	sb.WriteString("// Code generated by go2cs. DO NOT EDIT.\r\n")
	sb.WriteString("// Package-level variable initialization ordered to match Go's dependency order\r\n")

	if !packageEmitsInitChain {
		sb.WriteString("// (types.Info.InitOrder), where C#'s static field initializer order (undefined\r\n")
		sb.WriteString(fmt.Sprintf("// across partial class files) would differ. Each init%s method lives beside its\r\n", TempVarMarker))
		sb.WriteString("// variable's declaration; C# runs every static field initializer before this\r\n")
		sb.WriteString("// constructor body, so all non-relocated dependencies are already initialized.\r\n")
	} else {
		sb.WriteString(fmt.Sprintf("// (types.Info.InitOrder), with the imported packages first and the init functions last (%s).\r\n", PackageInitChainMethod))
		sb.WriteString(fmt.Sprintf("// Each init%s method lives beside its variable's declaration; the field initializers run first.\r\n", TempVarMarker))
	}

	sb.WriteString(fmt.Sprintf("namespace %s;\r\n\r\n", packageNamespace))
	sb.WriteString(fmt.Sprintf("partial class %s {\r\n", packageClassName))

	// Outside the standard library the relocated initializers run from ᴛᴛinit, and the class has
	// no static constructor (packageInitChain.go), so they run outside the class's type initializer:
	// a goroutine that one of them starts is not blocked behind it.
	if !packageEmitsInitChain {
		sb.WriteString(fmt.Sprintf("    static %s() {\r\n", packageClassName))
		writeOrderedInitCalls(&sb)
		sb.WriteString("    }\r\n")
	} else {
		for _, line := range packageInitChainLines(packageClassName) {
			sb.WriteString(line)
			sb.WriteString("\r\n")
		}
	}

	sb.WriteString(fmt.Sprintf("} // end %s\r\n", packageClassName))

	_, err := writeSourceIfChanged(filepath.Join(outputDir, PackageInitFileName), []byte(sb.String()))
	return err
}

// packageInitGeneratedHeader opens every package_init.cs writePackageInitFile emits, and is how a
// later conversion recognises one it may retire.
const packageInitGeneratedHeader = "// Code generated by go2cs. DO NOT EDIT.\r\n// Package-level variable initialization ordered to match Go's dependency order"

// retireStalePackageInitFile removes the package_init.cs an earlier conversion generated at outputDir
// when this conversion relocates nothing. Left in place, its static constructor still calls init
// methods this conversion no longer declares, and the package does not compile (CS0103): measured when
// plain string literals stopped a package-level initializer from reading a hoisted field, so it no
// longer needed relocating (LocalStringConstHoist's `initᴛgreeting`), and reachable by any user who
// converts once with -hoist-literals and once without. Only a file carrying the generated header is
// removed; a hand-written package_init.cs is never touched.
func retireStalePackageInitFile(outputDir string) error {
	path := filepath.Join(outputDir, PackageInitFileName)
	content, err := os.ReadFile(path)

	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	if !strings.HasPrefix(string(uniformLineEndings(bytes.TrimPrefix(content, []byte("\xef\xbb\xbf")))), packageInitGeneratedHeader) {
		return nil
	}

	return os.Remove(path)
}

// writeOrderedInitCalls appends the relocated init-method calls in InitOrder ordinal order.
func writeOrderedInitCalls(sb *strings.Builder) {
	ordinals := make([]int, 0, len(packageMovedInitMethods))

	for ordinal := range packageMovedInitMethods {
		ordinals = append(ordinals, ordinal)
	}

	sort.Ints(ordinals)

	for _, ordinal := range ordinals {
		sb.WriteString("        ")
		sb.WriteString(packageMovedInitMethods[ordinal])
		sb.WriteString("();\r\n")
	}
}

// writeTestVariantInitFile is writePackageInitFile's -tests mirror: the ordered initialization
// for a TEST variant's relocated package-level vars (collectMovedInitVars now runs in the test
// driver too — the three-drivers rule). Two shapes, both into a `*_test.cs`-suffixed file the
// production csproj's test-artifact exclusion already ignores:
//
//   - productionOwnsCtor: the INTERNAL variant on the recompile model when the production
//     package_init.cs exists -- that file already owns the class's single static-ctor slot, so the
//     test side emits a module initializer ([GoInit]) that forces the production static ctor and
//     then calls its own init methods. Test relocations therefore run after every production
//     relocation (semantically safe: production initializers can never depend on test vars), with
//     all static field initializers (every class part) already complete, before any test code runs.
//   - otherwise: the variant's class has no static ctor yet (the external `<pkg>_test` class, or
//     an internal variant whose production package had nothing to relocate) — emit the ordered
//     static constructor directly, exactly like package_init.cs.
func writeTestVariantInitFile(outputDir, fileName, packageNamespace, packageClassName string, productionOwnsCtor bool) error {
	if len(packageMovedInitMethods) == 0 {
		return nil
	}

	var sb strings.Builder

	sb.WriteString("// Code generated by go2cs. DO NOT EDIT.\r\n")
	sb.WriteString("// Test-variant package-level variable initialization ordered to match Go's\r\n")
	sb.WriteString(fmt.Sprintf("// dependency order (types.Info.InitOrder) — see package_init.cs. Each init%s\r\n", TempVarMarker))
	sb.WriteString("// method lives beside its variable's declaration in the converted test file.\r\n")
	sb.WriteString(fmt.Sprintf("namespace %s;\r\n\r\n", packageNamespace))
	sb.WriteString(fmt.Sprintf("partial class %s {\r\n", packageClassName))

	if productionOwnsCtor {
		sb.WriteString(fmt.Sprintf("    [GoInit] internal static void %s() {\r\n", packageTestInitHookMethod))
		sb.WriteString(fmt.Sprintf("        global::System.Runtime.CompilerServices.RuntimeHelpers.RunClassConstructor(typeof(%s).TypeHandle);\r\n", packageClassName))
	} else {
		sb.WriteString(fmt.Sprintf("    static %s() {\r\n", packageClassName))
	}

	writeOrderedInitCalls(&sb)
	sb.WriteString("    }\r\n")
	sb.WriteString(fmt.Sprintf("} // end %s\r\n", packageClassName))

	_, err := writeSourceIfChanged(filepath.Join(outputDir, fileName), []byte(sb.String()))
	return err
}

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

// handsFuncToForeignCall reports whether node, inside a function literal included, calls with an argument of function
// type (a literal, a function name, a method value) either a function or method of a package outside GOROOT other than
// pkg, which may run that function on a goroutine of its own, or a standard-library function in
// goroutineStartingStdFuncs. An initializer that does this is treated as starting a goroutine (m17 review).
func handsFuncToForeignCall(fset *token.FileSet, info *types.Info, pkg *types.Package, node ast.Node) bool {
	gorootSrc := filepath.Join(build.Default.GOROOT, "src")
	found := false

	ast.Inspect(node, func(n ast.Node) bool {
		if found {
			return false
		}

		call, ok := n.(*ast.CallExpr)

		if !ok {
			return true
		}

		fun := ast.Unparen(call.Fun)

		switch index := fun.(type) {
		case *ast.IndexExpr:
			fun = index.X
		case *ast.IndexListExpr:
			fun = index.X
		}

		var callee types.Object

		switch target := fun.(type) {
		case *ast.Ident:
			callee = info.Uses[target]
		case *ast.SelectorExpr:
			callee = info.Uses[target.Sel]
		}

		funcObj, ok := callee.(*types.Func)

		if !ok || funcObj.Pkg() == nil || funcObj.Pkg() == pkg {
			return true
		}

		funcObj = funcObj.Origin()

		// A callee with no source position is read as outside GOROOT: counting it a start only relocates.
		if declFile := fset.Position(funcObj.Pos()).Filename; declFile != "" && isPathUnder(declFile, gorootSrc) &&
			!goroutineStartingStdFuncs[funcObj.FullName()] {
			return true
		}

		for _, arg := range call.Args {
			if argType := info.TypeOf(arg); argType != nil {
				if _, isFunc := argType.Underlying().(*types.Signature); isFunc {
					found = true
					return false
				}
			}
		}

		return true
	})

	return found
}

// containsGoStmt reports whether node holds a `go` statement, inside a function literal included.
func containsGoStmt(node ast.Node) bool {
	found := false

	ast.Inspect(node, func(n ast.Node) bool {
		if _, isGo := n.(*ast.GoStmt); isGo {
			found = true
		}

		return !found
	})

	return found
}

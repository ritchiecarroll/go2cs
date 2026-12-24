// lazyPackageVarOperations.go - Gbtc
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
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

// Package-level VARS built on their FIRST READ (docs/DESIGN-lazy-static-data.md, ruled by COORD and the owner on
// 2026-10-22). Go's linker emits a table of constants and function values as static DATA, so it costs a Go program
// nothing at startup; the converted form was a field initializer (or a package_init.cs relocation) that the package's
// static constructor runs, JIT-compiling the whole table the first time ANY member of the package is touched. A lazy
// var is declared as a `ref` property over a holder class of its own, whose field initializer the CLR runs on the first
// read, exactly once; package_init.cs does not call it. A use site reads exactly as it did.
//
// WHICH VARS (collectLazyPackageVars): an ELIGIBLE initializer has a value that cannot depend on when it is computed and
// a computation nothing can observe (lazyInitializerRefusal states the six rules), and of the eligible vars a var is
// lazy when its initializer has at least lazyPackageVarNodeFloor nodes, or it reads a lazy var (closure: an eager reader
// would build the lazy var at class init and undo it), or it is an EXPORTED var a lazy initializer reads (it then needs
// its initial-value snapshot, below). A var whose address is taken is built lazily with its box in the holder, so `&X`
// before and after the first read is one address; a var whose address is taken is never READ by a lazy initializer.
//
// lazyPackageVars lists vars that MUST be lazy whatever their size (COORD's ruling (A): runtime's malloc dispatch
// tables, read only behind a const-false gate); a listed var the predicate refuses is refused by name at its declaration.
// runtime's chansendpc and chanrecvpc are small, but only the race detector's code reads them, and a function's PC is
// read off its delegate's Method: the first such read in a Native AOT program builds .NET's table of every method the
// program can reflect on, which was most of the start of a program that does nothing (J98).
var lazyPackageVars = map[string]map[string]bool{
	"runtime": {
		"mallocScanTable":   true,
		"mallocNoScanTable": true,
		"chansendpc":        true,
		"chanrecvpc":        true,
	},
}

// lazyPackageVarNodeFloor is the initializer size, in syntax nodes, from which an eligible var is worth its holder class:
// a bool or a short string costs less built eagerly than a class of its own. 20 keeps 97.5% of the eligible
// initializer mass in std at a third of the vars (the design note's census).
const lazyPackageVarNodeFloor = 20

// lazyVarFacts records what a lazy var's declaration needs beyond the plain holder.
type lazyVarFacts struct {
	// snapshot: an EXPORTED var a lazy initializer reads. An importer may assign it before that initializer runs, where
	// Go's init-time build saw its initial value, so its holder keeps the initial value apart (`initial`) and lazy
	// initializers read that.
	snapshot bool
}

// packageLazyVars holds the current package's lazy vars (collectLazyPackageVars); packageLazyVarRefusals the LISTED vars
// the predicate refused, with the reason their declaration panics with.
var (
	packageLazyVars        map[types.Object]*lazyVarFacts
	packageLazyVarRefusals map[types.Object]string
)

// isLazyPackageVar reports whether the package-level var is built on its first read.
func isLazyPackageVar(obj types.Object) bool {
	_, lazy := packageLazyVars[obj]
	return lazy
}

// lazyPackageVarSnapshot reports whether a lazy var keeps its initial value apart for lazy initializers.
func lazyPackageVarSnapshot(obj types.Object) bool {
	facts, lazy := packageLazyVars[obj]
	return lazy && facts.snapshot
}

func isListedLazyPackageVar(obj types.Object) bool {
	return obj != nil && obj.Pkg() != nil && lazyPackageVars[resolveGorootVendoredPath(obj.Pkg().Path())][obj.Name()]
}

// lazyCandidate is one package-level var with a single initializer, as the predicate sees it.
type lazyCandidate struct {
	obj      *types.Var
	nodes    int
	constant bool   // a constant-valued initializer: eligible to READ, never worth a holder (its emission arm is the constant one)
	reason   string // why it is ineligible; "" while eligible
	deps     []*types.Var
	copied   map[*types.Var]bool // the deps it reads by value, not as a slice operand
	resolved bool
	visiting bool
}

// collectLazyPackageVars decides which of the package's vars are built on their first read. Called at the top of
// collectMovedInitVars, so every driver (-stdlib, the hand-owned sibling pass, -tests) decides alike, and its mutation
// analysis reads the package's internal _test.go files in every mode: a -tests build compiles them into the package, and
// -stdlib must emit the same declarations as -tests.
func collectLazyPackageVars(fset *token.FileSet, pkg *types.Package, info *types.Info, syntax []*ast.File) {
	packageLazyVars = map[types.Object]*lazyVarFacts{}
	packageLazyVarRefusals = map[types.Object]string{}

	if pkg == nil || info == nil {
		return
	}

	scope := pkg.Scope()
	mutated, addressed, aliased := collectChangedPackageVars(fset, pkg, info, syntax)
	candidates := map[*types.Var]*lazyCandidate{}

	for _, initializer := range info.InitOrder {
		if len(initializer.Lhs) != 1 {
			for _, lhs := range initializer.Lhs {
				candidates[lhs] = &lazyCandidate{obj: lhs, reason: "it is declared with other names from one value", resolved: true}
			}

			continue
		}

		obj := initializer.Lhs[0]

		// A test file's own vars stay eager: only production declarations are emitted alike in both modes.
		if strings.HasSuffix(fset.Position(obj.Pos()).Filename, "_test.go") {
			continue
		}

		candidate := &lazyCandidate{obj: obj, copied: map[*types.Var]bool{}}
		sliced := map[ast.Expr]bool{}

		ast.Inspect(initializer.Rhs, func(n ast.Node) bool {
			if n != nil {
				candidate.nodes++
			}

			switch node := n.(type) {
			case *ast.SliceExpr:
				sliced[ast.Unparen(node.X)] = true
			case *ast.Ident:
				if v, ok := info.Uses[node].(*types.Var); ok && v.Parent() == scope && !sliced[node] {
					candidate.copied[v] = true
				}
			}

			return true
		})

		if tv, ok := info.Types[initializer.Rhs]; ok && tv.Value != nil {
			candidate.constant = true
		} else {
			candidate.reason = lazyInitializerRefusal(info, scope, initializer.Rhs, &candidate.deps)
		}

		// A hand-owned declaration (collectHandOwnedDecls) is not the converter's to shape, and what it holds when is not
		// the Go initializer's to say, so neither it nor a reader of it is built on first read.
		if packageHandOwnedVars[obj] {
			candidate.reason = "its declaration is hand-owned"
		}

		// A var in the converter's own box set (collectAddressedGlobals: `&X`, the pointer-receiver or capture-mode calls
		// that address it implicitly, io's blackHolePool.Get(), and the pointer-receiver method VALUES that do, `f := X.m`)
		// is built lazily WITH its box: the holder holds the box, and `&X` and `X` read through it
		// (writeLazyAddressedPackageVar). This scan's address is the wider one (it peels slice indexes, pointers and
		// embedded pointers, which need no box), so an address it sees and the converter does not box has no box to
		// carry, and that var stays eager.
		if candidate.reason == "" && addressed[obj] && !packageAddressedGlobals[obj] {
			candidate.reason = "its address is taken where the converter keeps no box for it"
		}

		candidates[obj] = candidate
	}

	var resolve func(candidate *lazyCandidate) bool

	resolve = func(candidate *lazyCandidate) bool {
		if candidate.resolved {
			return candidate.reason == ""
		}

		if candidate.visiting {
			candidate.reason = "its initializer reads vars in a cycle"
			return false
		}

		candidate.visiting = true

		for _, dep := range candidate.deps {
			if candidate.reason != "" {
				break
			}

			if mutated[dep] || packageAddressedGlobals[dep] {
				candidate.reason = fmt.Sprintf("it reads the var %s, which the package or its tests assign or take the address of", dep.Name())
				break
			}

			if aliased[dep] && candidate.copied[dep] {
				candidate.reason = fmt.Sprintf("it copies the var %s, whose storage a slice aliases", dep.Name())
				break
			}

			depCandidate, ok := candidates[dep]

			if !ok {
				candidate.reason = fmt.Sprintf("it reads the var %s, which has no initializer of its own", dep.Name())
				break
			}

			if !resolve(depCandidate) {
				candidate.reason = fmt.Sprintf("it reads the var %s, which is not eligible (%s)", dep.Name(), depCandidate.reason)
			} else if dep.Exported() && depCandidate.constant {
				// An importer can assign it, and a constant var has no holder to keep its initial value.
				candidate.reason = fmt.Sprintf("it reads the exported var %s, which an importer can assign and which has no holder to keep its initial value", dep.Name())
			}
		}

		candidate.visiting = false
		candidate.resolved = true

		return candidate.reason == ""
	}

	readers := map[*types.Var][]*lazyCandidate{}

	for _, candidate := range candidates {
		if resolve(candidate) {
			for _, dep := range candidate.deps {
				readers[dep] = append(readers[dep], candidate)
			}
		}
	}

	// The lazy set: a fixpoint, since a var can become lazy through a dep or a reader that only just did.
	lazy := map[*types.Var]bool{}

	for changed := true; changed; {
		changed = false

		for obj, candidate := range candidates {
			if lazy[obj] || candidate.reason != "" || candidate.constant {
				continue
			}

			include := candidate.nodes >= lazyPackageVarNodeFloor || isListedLazyPackageVar(obj)

			for _, dep := range candidate.deps {
				include = include || lazy[dep]
			}

			if obj.Exported() {
				for _, reader := range readers[obj] {
					include = include || lazy[reader.obj]
				}
			}

			if include {
				lazy[obj] = true
				changed = true
			}
		}
	}

	for obj := range lazy {
		packageLazyVars[obj] = &lazyVarFacts{}
	}

	for obj := range lazy {
		for _, dep := range candidates[obj].deps {
			if dep.Exported() {
				packageLazyVars[dep].snapshot = true
			}
		}
	}

	for obj, candidate := range candidates {
		if isListedLazyPackageVar(obj) && candidate.reason != "" {
			packageLazyVarRefusals[obj] = candidate.reason
		}
	}

	// Invariant: every exported var a lazy initializer reads is lazy, so its snapshot exists (the fixpoint makes it lazy;
	// resolve refuses a reader of an exported constant var, which never is).
	for obj := range lazy {
		for _, dep := range candidates[obj].deps {
			if dep.Exported() && !isLazyPackageVar(dep) {
				panic(fmt.Sprintf("@collectLazyPackageVars - lazy var %s reads the exported var %s, which is not lazy and has no initial-value snapshot", obj.Name(), dep.Name()))
			}
		}
	}
}

// lazyInitializerRefusal returns why an initializer cannot be built on its first read, or "" when it can, and records the
// same-package vars it reads in deps. ELIGIBLE: (1) constants, types, package functions and func literals (a func value,
// whose body does not run when it is made); (2) composite literals and &T{...} allocations of eligible parts; (3)
// conversions and operators over eligible operands; (4) reads of same-package vars that are themselves eligible and never
// mutated (collectLazyPackageVars checks deps; an exported one is read through its initial-value snapshot); (5) slices
// with constant bounds of such a var (slicing aliases, so it is the same alias whenever it is taken); (6) the entry PC of
// a function named directly (isFuncPCOfPackageFunc). Everything else
// refuses: a call, an imported package's var, an index or a dereference (each copies a value as it is at that moment), a
// method value (it binds its receiver now), a channel receive, a type assertion.
func lazyInitializerRefusal(info *types.Info, scope *types.Scope, expr ast.Expr, deps *[]*types.Var) string {
	if tv, ok := info.Types[expr]; ok && tv.Value != nil {
		return ""
	}

	switch node := expr.(type) {
	case *ast.BasicLit, *ast.FuncLit:
		return ""
	case *ast.ParenExpr:
		return lazyInitializerRefusal(info, scope, node.X, deps)
	case *ast.Ident:
		switch obj := info.Uses[node].(type) {
		case *types.Const, *types.TypeName, *types.Func, *types.Nil, nil:
			return ""
		case *types.Var:
			if obj.IsField() {
				return "" // a struct literal's key names the field it sets
			}

			if obj.Parent() == scope {
				*deps = append(*deps, obj)
				return ""
			}

			return fmt.Sprintf("its initializer reads %s, which is not a package var", obj.Name())
		default:
			return fmt.Sprintf("its initializer names %s", node.Name)
		}
	case *ast.SelectorExpr:
		if packageIdent, ok := node.X.(*ast.Ident); ok {
			if _, isPackage := info.Uses[packageIdent].(*types.PkgName); isPackage {
				switch info.Uses[node.Sel].(type) {
				case *types.Const, *types.TypeName, *types.Func:
					return ""
				case *types.Var:
					return fmt.Sprintf("its initializer reads the imported var %s.%s, which its package may change before the first read", packageIdent.Name, node.Sel.Name)
				}

				return fmt.Sprintf("its initializer names %s.%s", packageIdent.Name, node.Sel.Name)
			}
		}

		if selection, ok := info.Selections[node]; ok && selection.Kind() != types.FieldVal {
			return "its initializer takes a method value, which binds its receiver when it runs"
		}

		return "its initializer reads a field, which code may write before the first read"
	case *ast.CompositeLit:
		for _, element := range node.Elts {
			if refusal := lazyInitializerRefusal(info, scope, element, deps); refusal != "" {
				return refusal
			}
		}

		return ""
	case *ast.KeyValueExpr:
		if refusal := lazyInitializerRefusal(info, scope, node.Key, deps); refusal != "" {
			return refusal
		}

		return lazyInitializerRefusal(info, scope, node.Value, deps)
	case *ast.UnaryExpr:
		switch node.Op {
		case token.AND:
			if _, isLiteral := ast.Unparen(node.X).(*ast.CompositeLit); isLiteral {
				return lazyInitializerRefusal(info, scope, node.X, deps)
			}

			return "its initializer takes the address of storage"
		case token.ARROW:
			return "its initializer receives from a channel"
		}

		return lazyInitializerRefusal(info, scope, node.X, deps)
	case *ast.BinaryExpr:
		if refusal := lazyInitializerRefusal(info, scope, node.X, deps); refusal != "" {
			return refusal
		}

		return lazyInitializerRefusal(info, scope, node.Y, deps)
	case *ast.CallExpr:
		if tv, ok := info.Types[node.Fun]; ok && tv.IsType() && len(node.Args) == 1 {
			return lazyInitializerRefusal(info, scope, node.Args[0], deps)
		}

		if isFuncPCOfPackageFunc(info, node) {
			return ""
		}

		return "its initializer makes a call, which would run on the first read instead of at init"
	case *ast.SliceExpr:
		for _, bound := range []ast.Expr{node.Low, node.High, node.Max} {
			if bound != nil {
				if tv, ok := info.Types[bound]; !ok || tv.Value == nil {
					return "its initializer slices with a bound that is not a constant"
				}
			}
		}

		if _, isIdent := ast.Unparen(node.X).(*ast.Ident); !isIdent {
			return "its initializer slices something other than a var"
		}

		return lazyInitializerRefusal(info, scope, node.X, deps)
	case *ast.IndexExpr, *ast.IndexListExpr, *ast.StarExpr:
		return "its initializer indexes or dereferences storage, copying a value as it is at that moment"
	case *ast.TypeAssertExpr:
		return "its initializer makes a type assertion"
	}

	return fmt.Sprintf("its initializer is an expression of kind %T", expr)
}

// isFuncPCOfPackageFunc reports whether call is internal/abi's FuncPCABI0 or FuncPCABIInternal over a function named
// directly. The compiler answers those two itself (they are intrinsics): the function's entry address, a constant of the
// linked program, so the call is the same whenever it runs.
func isFuncPCOfPackageFunc(info *types.Info, call *ast.CallExpr) bool {
	selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)

	if !ok || len(call.Args) != 1 {
		return false
	}

	callee, ok := info.Uses[selector.Sel].(*types.Func)

	if !ok || callee.Pkg() == nil || callee.Pkg().Path() != "internal/abi" || (callee.Name() != "FuncPCABI0" && callee.Name() != "FuncPCABIInternal") {
		return false
	}

	argument, ok := ast.Unparen(call.Args[0]).(*ast.Ident)

	if !ok {
		return false
	}

	_, ok = info.Uses[argument].(*types.Func)
	return ok
}

// packageVarMutations finds the package vars the package ASSIGNS (assignment, increment, range assignment) or takes the
// address of, over its typed syntax and over its internal _test.go files, which -stdlib does not load: those are parsed
// here and matched by NAME, which can only refuse more (a local shadowing a package var's name reads as the var).
func packageVarMutations(fset *token.FileSet, pkg *types.Package, info *types.Info, syntax []*ast.File) (mutated, addressed, aliased map[*types.Var]bool) {
	mutated = map[*types.Var]bool{}
	addressed = map[*types.Var]bool{}
	aliased = map[*types.Var]bool{}
	scope := pkg.Scope()

	byName := func(ident *ast.Ident) *types.Var {
		v, _ := scope.Lookup(ident.Name).(*types.Var)
		return v
	}

	typed := func(ident *ast.Ident) *types.Var {
		v, _ := info.Uses[ident].(*types.Var)

		if v != nil && v.Parent() != scope {
			return nil
		}

		return v
	}

	// typeOf is the typed pass's info.TypeOf; nil for a test file parsed untyped, where only a bare var name has a type.
	visit := func(file *ast.File, resolve func(*ast.Ident) *types.Var, typeOf func(ast.Expr) types.Type) {
		root := func(expr ast.Expr) *types.Var {
			for {
				switch node := expr.(type) {
				case *ast.ParenExpr:
					expr = node.X
				case *ast.SelectorExpr:
					expr = node.X
				case *ast.IndexExpr:
					expr = node.X
				case *ast.IndexListExpr:
					expr = node.X
				case *ast.StarExpr:
					expr = node.X
				case *ast.Ident:
					return resolve(node)
				default:
					return nil
				}
			}
		}

		mark := func(expr ast.Expr, address bool) {
			if v := root(expr); v != nil {
				mutated[v] = true

				if address {
					addressed[v] = true
				}
			}
		}

		operandType := func(expr ast.Expr) types.Type {
			if typeOf != nil {
				return typeOf(expr)
			}

			if ident, ok := expr.(*ast.Ident); ok {
				if v := resolve(ident); v != nil {
					return v.Type()
				}
			}

			return nil
		}

		ast.Inspect(file, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.AssignStmt:
				if node.Tok != token.DEFINE {
					for _, lhs := range node.Lhs {
						mark(lhs, false)
					}
				}
			case *ast.IncDecStmt:
				mark(node.X, false)
			case *ast.RangeStmt:
				if node.Tok == token.ASSIGN {
					for _, e := range []ast.Expr{node.Key, node.Value} {
						if e != nil {
							mark(e, false)
						}
					}
				}
			case *ast.UnaryExpr:
				if node.Op == token.AND {
					mark(node.X, true)
				}
			case *ast.SliceExpr:
				// Slicing an array aliases its storage: a write through the slice changes the array, so a reader that copies it
				// copies whatever the slice has written by then.
				if t := operandType(node.X); t != nil {
					if _, isArray := t.Underlying().(*types.Array); isArray {
						if v := root(node.X); v != nil {
							aliased[v] = true
						}
					}
				}
			case *ast.SelectorExpr:
				// A pointer-receiver method called or taken as a value on an addressable operand takes its address.
				if typeOf == nil {
					break
				}

				if selection := info.Selections[node]; selection != nil && selection.Kind() == types.MethodVal {
					if signature, ok := selection.Obj().Type().(*types.Signature); ok && signature.Recv() != nil {
						_, pointerMethod := types.Unalias(signature.Recv().Type()).(*types.Pointer)

						if t := typeOf(node.X); pointerMethod && t != nil {
							if _, viaPointer := t.Underlying().(*types.Pointer); !viaPointer {
								mark(node.X, true)
							}
						}
					}
				}
			}

			return true
		})
	}

	seen := map[string]bool{}
	dirs := map[string]bool{}

	for _, file := range syntax {
		name := fset.Position(file.Pos()).Filename
		seen[filepath.Clean(name)] = true
		dirs[filepath.Dir(name)] = true
		visit(file, typed, info.TypeOf)
	}

	for dir := range dirs {
		names, _ := filepath.Glob(filepath.Join(dir, "*_test.go"))

		for _, name := range names {
			if seen[filepath.Clean(name)] {
				continue
			}

			source, err := os.ReadFile(name)

			if err != nil {
				continue
			}

			file, err := parser.ParseFile(token.NewFileSet(), name, source, parser.SkipObjectResolution)

			// Only the INTERNAL test files share the package's vars; an external _test package reaches only exported
			// ones, which the initial-value snapshot covers.
			if err != nil || file.Name.Name != pkg.Name() {
				continue
			}

			// `&(v)` addresses v, as the loaded files read it (addressOfParenOperand.go).
			unparenAddressOperands(file)

			visit(file, byName, nil)
		}
	}

	return mutated, addressed, aliased
}

// writeLazyPackageVar writes a lazy var as ONE line: today's exact eager declaration inside its marked holder,
// `[GoLazy] partial class lazyᴛ_Lu { internal static ж<RangeTable> _Lu = Ꮡ(new RangeTable(…)); }`, with writeTrailing
// putting the var's Go comment after it, so the Go name, the initializer and the comment stay together (COORD's ruling
// S1, the owner's steer: initialization noise out of the mainline). go2cs-gen's LazyHolderGenerator writes the `ref`
// accessor under the Go name, and for a snapshot var (`[GoLazy(Initial = true)]`) the holder's `initial` field.
func (v *Visitor) writeLazyPackageVar(access, csTypeName, csIDName, valExpr string, snapshot bool, writeTrailing func()) {
	marker := "GoLazy"

	if snapshot {
		marker = "GoLazy(Initial = true)"
	}

	v.writeOutput("[%s] partial class %s { %s static %s %s = %s; }", marker, lazyPackageVarHolder(csIDName), access, csTypeName, csIDName, valExpr)
	writeTrailing()
}

// writeLazyAddressedPackageVar writes a lazy var whose address is taken: today's two eager lines (writeAddressedGlobalDecl),
// the box field inside the var's marked holder, `[GoLazy] partial class lazyᴛX { internal static ж<T> ᏑX = new …(…); }`,
// then the var's `ref` property over the box, unchanged: `internal static ref T X => ref ᏑX.Value;`. go2cs-gen writes the
// box accessor, `ref ж<T> ᏑX => ref lazyᴛX.ᏑX`, so `&X` (ᏑX) and `X` read one box: the first of either builds it, and
// the address is the same before and after. A boxed holder never needs the initial snapshot: a var whose address is
// taken is refused as the dep of a lazy initializer.
func (v *Visitor) writeLazyAddressedPackageVar(access, csTypeName, csIDName, valExpr string, valueIsRefLike bool, writeTrailing func()) {
	boxDecl, refProperty := addressedGlobalDecl(access, csTypeName, csIDName, valExpr, valueIsRefLike)

	v.writeOutput("[GoLazy] partial class %s { %s }", lazyPackageVarHolder(csIDName), boxDecl)
	v.outputBuilder.WriteString(v.newline)
	v.writeOutput("%s", refProperty)
	writeTrailing()
}

// lazyPackageVarHolder names a lazy var's holder class: lazyᴛ<name>, beside the initᴛ<name> it replaces. A keyword-named
// var arrives escaped (`@null`); the glyph already de-keywords the composed name, so the escape is dropped, as the box
// name drops it (addressedGlobalDecl).
func lazyPackageVarHolder(csIDName string) string {
	return "lazy" + TempVarMarker + strings.TrimPrefix(csIDName, "@")
}

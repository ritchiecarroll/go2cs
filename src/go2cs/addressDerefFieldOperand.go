// addressDerefFieldOperand.go - Gbtc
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
	"go/token"
	"go/types"

	"golang.org/x/tools/go/packages"
)

// derefFieldAddressSite is one selector of an address operand's path rewritten from `(*x).f` to `x.f`.
type derefFieldAddressSite struct {
	selector *ast.SelectorExpr
}

// normalizeDerefFieldAddressOperandsInLoad rewrites, in every package one go/packages load returned (the imported
// ones too), each field selected off an explicit dereference on an address operand's path to Go's implicit
// spelling of the same field: `&(*r).c` is `&r.c`, `&(*q).in.x` is `&q.in.x`, `&(*(r)).a[1]` is `&r.a[1]`.
//
// The converter's address-of rules and the analyses that box what is address-taken (a pointer receiver's direct-ж
// form, bodyTakesReceiverFieldAddress) match the operand's SHAPE, rooted at a variable. The explicit dereference
// matched none of them past its first field: `&(*q).in.x` fell to `Ꮡ(value)`, a box over a COPY of `q.in`, and the
// write through the address was lost; `&(*q).a[0]` rendered `Ꮡ(q).a.at<C>(0)` (CS1061); on a pointer receiver even
// `&(*r).c` was `r.Ꮡc` over the `this ref` value (CS8917), since the method was never given its box. Rewriting the
// syntax, as the parentheses around an address operand are removed where the file is parsed
// (addressOfParenOperand.go), means every rule and every analysis sees the one form.
//
// It needs the types, so it runs after the load, beside the range-over-func lowering: `(*x).f` is `x.f` only where
// x is a pointer to a struct, whatever expression x is: a variable (`q`, `o.p`), a field reached through another
// dereference (`(*(*q).q).in.x`, whose inner `(*q).q` the walk then reaches as well), a dereferenced double pointer
// (`(**pp).in.x` is `(*pp).in.x`), a call (`(*f()).in.y`) or an index (`(*ps[0]).in.y`); Go evaluates x once in
// either spelling, and the rewrite moves it, never copies it. A field selected off an explicit ADDRESS of a variable
// is the variable's field too (`(&s).in.x` is `s.in.x`, and `(*&s).in.x` reaches it through both rewrites); a
// composite literal's is not addressable, and keeps its arm. A double pointer itself (`&(*pprev).alllink` over a
// `**m`) and a type parameter keep their dereference. A base holding a function literal is rewritten as any other
// (`(*func() *T { ... }()).in.x` is `func() *T { ... }().in.x`). The rewritten selector is checked apart and its
// Selection brought into each package's information (recordImplicitSelector), so it reads as Go records `x.f`
// (Indirect); a rewrite that would not check as the same field is not made. A pointer method's RECEIVER is an address
// operand as well, since the call takes its address: `(&d).inner.Set(1)` is `d.inner.Set(1)`, whose explicit form
// boxed a copy of `d.inner` and dropped the write, and `(&d).Set(1)` with Set promoted through value embeds is
// `d.Set(1)`, whose explicit form spelled the embed on the box (`(Ꮡd).inner.Set(1)`, CS1061). A dereference on the
// receiver's path is rewritten too -- `(*op).base.inner.Set` as a method value, an argument, a deferred or go call,
// or a call for its method's value boxed a copy of `(*op).base` -- and under a void call STATEMENT when the method
// takes its receiver as a box (rewriteBoxReceiverVoidStatements); a void call statement whose method takes its
// receiver by reference binds it in place through the ref chain and keeps its form. The void call statements are
// returned for that rewrite, which normalizeLoadSyntax runs once the load's syntax is final.
func normalizeDerefFieldAddressOperandsInLoad(loaded []*packages.Package) pendingBoxReceiverVoidStatements {
	sites := map[*ast.File][]derefFieldAddressSite{}
	holders := map[*ast.File][]*packages.Package{}
	var voidStatements []boxReceiverVoidStatement

	packages.Visit(loaded, nil, func(pkg *packages.Package) {
		if len(pkg.Syntax) == 0 || pkg.TypesInfo == nil || pkg.Types == nil || pkg.Fset == nil {
			return
		}

		for _, file := range pkg.Syntax {
			holders[file] = append(holders[file], pkg)
			fileSites, rewritten := sites[file]

			if !rewritten {
				fileSites, fileVoidStatements := rewriteDerefFieldAddressOperands(file, pkg.Fset, pkg.Types, pkg.TypesInfo)
				sites[file] = fileSites

				for _, selector := range fileVoidStatements {
					voidStatements = append(voidStatements, boxReceiverVoidStatement{selector, file, pkg.Fset, pkg.Types, pkg.TypesInfo})
				}

				continue
			}

			// Another package of the load (a test variant) holds the same tree: its information is brought to the
			// rewritten selectors too.
			recordRewrittenSites(pkg, fileSites)
		}
	})

	return pendingBoxReceiverVoidStatements{loaded, voidStatements, holders}
}

// normalizeLoadSyntax runs the load-time rewrites of the syntax, in the one order every driver shares, before anything
// reads a function body or a declaration: the files of a partly converted package that do not convert are dropped
// (keepPartialPackageFiles), `type PX (lib.ID[int])` and `box[(int)]` lose their parentheses (parenTypeSpec.go), and so does
// an assignment's target, `(*p), y = y, (*p)` (parenTargets.go; first, since the rewrites below read and make targets),
// and a variable that holds a pointer, `x := (p)` (parenPointerNames.go),
// a pointer read out of an unsafe.Pointer variable by the variable's address becomes a conversion of the variable
// (pointerWordDeref.go),
// the body that hides a pointer from escape analysis, `x := uintptr(p); return unsafe.Pointer(x ^ 0)`, returns p
// (noEscapeIdentity.go),
// a test's call of a promoted method that a test file declares names the embedded field (testDeclaredPromotion.go),
// `&(*r).c` becomes `&r.c` (normalizeDerefFieldAddressOperandsInLoad), range-over-func loops direct calls
// (rangeFuncLowering.go), a parenthesized method call `(o.Read)()` is `o.Read()` in each of parenRoots
// (parenMethodCalls.go; the -tests driver normalizes none), and LAST the void call statements whose method takes its
// receiver as a box (rewriteBoxReceiverVoidStatements). That class is read from the method bodies by the same scan the
// emitter runs (collectCaptureModeMethods), so it is asked of the syntax the emitter reads: a pointer method whose
// range-over-func body adds to its receiver takes a box only once the loop is a function literal capturing it, and a
// method whose only method value on its receiver is a parenthesized callee takes it by reference once the call is
// normalized. It returns the range-over-func lowering's counts.
func normalizeLoadSyntax(loaded, parenRoots []*packages.Package) map[*packages.Package]rangeFuncCounts {
	keepPartialPackageFiles(loaded)
	normalizeParenTypeSpecsInLoad(loaded)
	normalizeParenTargetsInLoad(loaded)
	normalizeParenPointerNamesInLoad(loaded)
	normalizePointerWordDerefsInLoad(loaded)
	normalizeNoEscapeIdentitiesInLoad(loaded)

	spellTestDeclaredPromotions(loaded)

	voidStatements := normalizeDerefFieldAddressOperandsInLoad(loaded)
	rangeFuncLoad := lowerRangeFuncLoopsInLoad(loaded)

	for _, pkg := range parenRoots {
		normalizeParenMethodCalls(pkg)
	}

	voidStatements.rewrite()

	return rangeFuncLoad
}

// rewriteDerefFieldAddressOperands rewrites the explicit dereferences and addresses on every address operand's path in
// file, and records each rewritten selector in info. It returns the rewritten selectors, and the void call statements'
// pointer method selectors whose receiver path keeps an explicit dereference, for rewriteBoxReceiverVoidStatements.
func rewriteDerefFieldAddressOperands(file *ast.File, fset *token.FileSet, pkg *types.Package, info *types.Info) ([]derefFieldAddressSite, []*ast.SelectorExpr) {
	var sites []derefFieldAddressSite
	var voidStatements []*ast.SelectorExpr

	// The selectors a call names as its function, and those a void call STATEMENT names, visited before the
	// selectors themselves.
	called := map[*ast.SelectorExpr]bool{}
	voidStatement := map[*ast.SelectorExpr]bool{}

	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.ExprStmt:
			if call, ok := ast.Unparen(node.X).(*ast.CallExpr); ok {
				if selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
					if signature, ok := info.TypeOf(selector).(*types.Signature); ok && signature.Results().Len() == 0 {
						voidStatement[selector] = true
					}
				}
			}
		case *ast.CallExpr:
			if selector, ok := ast.Unparen(node.Fun).(*ast.SelectorExpr); ok {
				called[selector] = true
			}
		case *ast.UnaryExpr:
			if node.Op == token.AND {
				sites = append(sites, rewriteDerefFieldAddressPath(ast.Unparen(node.X), false, fset, pkg, info)...)
			}
		case *ast.SelectorExpr:
			// A pointer method's call takes its receiver's address implicitly, so the receiver is an address operand
			// too: `(&d).inner.Set(1)` is `d.inner.Set(1)`, whose receiver the field rewrite reaches. A method
			// promoted through value embeds off an explicit address is the variable's method (`(&d).Set(1)` is
			// `d.Set(1)`), checked apart as the field is, in a CALL: a method value off the explicit address already
			// binds the box itself, and keeps its form. A dereference on the receiver's path is rewritten as on any
			// address operand's -- `(*dp).base.inner.Set` is `dp.base.inner.Set` -- since a method value, an argument, a
			// deferred or go call, or a call whose method returns a value otherwise takes the receiver's address off a
			// box over a COPY of `(*dp).base`. A void call STATEMENT whose method takes its receiver by reference binds
			// it in place through the ref chain (K5's `(*(r)).c.Inc()`, the address-chain hunt's cure), and keeps its
			// form; one whose method takes a BOX (sync.Mutex.Lock, sync.Once.Do) boxes a copy as the others do, and is
			// left to rewriteBoxReceiverVoidStatements, which knows the load's box-receiver methods.
			if !pointerMethodSelection(node, info) {
				break
			}

			if base, ok := explicitAddressPromotedMethodBase(node, info); ok && called[node] {
				explicit := node.X
				node.X = base

				if err := recordImplicitSelector(fset, pkg, node, info, info.Selections[node].Obj()); err != nil {
					node.X = explicit
				} else {
					sites = append(sites, derefFieldAddressSite{selector: node})
				}
			}

			sites = append(sites, rewriteDerefFieldAddressPath(ast.Unparen(node.X), voidStatement[node], fset, pkg, info)...)

			if voidStatement[node] && derefOnFieldPath(ast.Unparen(node.X), info) {
				voidStatements = append(voidStatements, node)
			}
		}

		return true
	})

	return sites, voidStatements
}

// rewriteDerefFieldAddressPath rewrites the explicit dereferences and addresses on one address operand's path, records
// each rewritten selector in info and returns them; addressesOnly leaves a dereference as it is. An index of a
// dereferenced pointer to an array, `(*ap)[1][0]` or `(*ap)[1].base.inner`, is the pointer's index, `ap[1][0]` and
// `ap[1].base.inner` (derefArrayIndexBase).
func rewriteDerefFieldAddressPath(operand ast.Expr, addressesOnly bool, fset *token.FileSet, pkg *types.Package, info *types.Info) []derefFieldAddressSite {
	var sites []derefFieldAddressSite

	for operand != nil {
		switch path := operand.(type) {
		case *ast.SelectorExpr:
			// Each rewrite removes one `*` or `&` from the base, so `(*&s).f` is `(&s).f` and then `s.f`.
			for rewritten := false; ; {
				base, ok := derefFieldAddressBase(path, info)

				if _, star := ast.Unparen(path.X).(*ast.StarExpr); !ok || (addressesOnly && star) {
					break
				}

				explicit := path.X
				path.X = base

				if err := recordImplicitSelector(fset, pkg, path, info, info.Selections[path].Obj()); err != nil {
					path.X = explicit
					break
				}

				if !rewritten {
					rewritten = true
					sites = append(sites, derefFieldAddressSite{selector: path})
				}
			}

			operand = ast.Unparen(path.X)
		case *ast.IndexExpr:
			if base, ok := derefArrayIndexBase(path, info); ok && !addressesOnly {
				path.X = base
			}

			operand = ast.Unparen(path.X)
		case *ast.IndexListExpr:
			operand = ast.Unparen(path.X)
		default:
			operand = nil
		}
	}

	return sites
}

// derefArrayIndexBase answers the pointer an index dereferences explicitly, `ap` of `(*ap)[1]`, when it points to an
// array: Go indexes the pointer itself, `ap[1]`, to the same element. The explicit form took the element's address off
// the dereferenced value: `&(*ap)[1][0]` was `Ꮡ(ap.Value)[1].at<nint>(0)`, an index of a box (CS0021); `&(*ap)[1]` was
// `Ꮡ(ap.Value).at<nint>(1)`, a box over a COPY of the array, whose elements a defined array type makes in that copy when
// it has none yet, so a write through the address was lost; and under a field it was `Ꮡ((ap.Value)[1].@base).Ꮡinner`, a
// box over a copy of the element's field. `ap[1]` reaches the element in place. The array may be a type parameter's core array, `p *A`
// with `[A ~[2]T]`, and the pointer a type parameter's core pointer, `[P ~*[2]T]`. A pointer to a slice indexes only
// through the dereference, and keeps its form.
func derefArrayIndexBase(index *ast.IndexExpr, info *types.Info) (ast.Expr, bool) {
	star, ok := ast.Unparen(index.X).(*ast.StarExpr)

	if !ok {
		return nil, false
	}

	pointerType := info.TypeOf(star.X)

	if pointerType == nil {
		return nil, false
	}

	// A defined pointer type, `type mids *[2]mid`, indexes as its underlying pointer does: `np[1]`.
	pointer, ok := pointerType.Underlying().(*types.Pointer)

	if !ok {
		// A type parameter whose core type is a pointer to an array, `[P ~*[2]T]`, indexes as that pointer does.
		typeParam, isTypeParam := types.Unalias(pointerType).(*types.TypeParam)

		if !isTypeParam {
			return nil, false
		}

		if pointer, ok = typeParamCorePointer(typeParam); !ok {
			return nil, false
		}
	}

	if _, isArray := pointerArrayCore(pointer); !isArray {
		return nil, false
	}

	return star.X, true
}

// derefOnFieldPath reports whether an address operand's path holds a field selected off an explicit dereference, or an
// index of a dereferenced pointer to an array, that rewriteDerefFieldAddressPath would rewrite.
func derefOnFieldPath(operand ast.Expr, info *types.Info) bool {

	for operand != nil {
		switch path := operand.(type) {
		case *ast.SelectorExpr:
			if _, ok := derefFieldAddressBase(path, info); ok {
				if _, star := ast.Unparen(path.X).(*ast.StarExpr); star {
					return true
				}
			}

			operand = ast.Unparen(path.X)
		case *ast.IndexExpr:
			if _, ok := derefArrayIndexBase(path, info); ok {
				return true
			}

			operand = ast.Unparen(path.X)
		case *ast.IndexListExpr:
			operand = ast.Unparen(path.X)
		default:
			operand = nil
		}
	}

	return false
}

// pendingBoxReceiverVoidStatements is the void call statements of one load whose receiver path keeps an explicit
// dereference, with the packages holding each file, until rewriteBoxReceiverVoidStatements reads their methods' class.
type pendingBoxReceiverVoidStatements struct {
	loaded     []*packages.Package
	statements []boxReceiverVoidStatement
	holders    map[*ast.File][]*packages.Package
}

func (pending pendingBoxReceiverVoidStatements) rewrite() {
	rewriteBoxReceiverVoidStatements(pending.loaded, pending.statements, pending.holders)
}

// boxReceiverVoidStatement is a void call statement's pointer method selector whose receiver path keeps an explicit
// dereference, with the information of the package that rewrote its file.
type boxReceiverVoidStatement struct {
	selector *ast.SelectorExpr
	file     *ast.File
	fset     *token.FileSet
	pkg      *types.Package
	info     *types.Info
}

// rewriteBoxReceiverVoidStatements rewrites the dereferences on the receiver path of each void call statement whose
// method takes its receiver as a BOX (direct-ж, captureModeOperations.go): `(*w).st.mu.Lock()` boxed a COPY of
// `(*w).st`, so the lock was taken on the copy and lost, where `w.st.mu.Lock()` takes `w.Ꮡst.Ꮡmu`. Which methods take a
// box is known only from their bodies, read after every rewrite of the syntax (normalizeLoadSyntax), so it is asked
// of the whole load here, with the
// per-package analysis state saved and restored; a rewrite can make the method it sits in take a box too (a pointer
// method calling a box method on its receiver's field), so it repeats until nothing more is rewritten. A load with
// no such statement asks nothing.
func rewriteBoxReceiverVoidStatements(loaded []*packages.Package, statements []boxReceiverVoidStatement, holders map[*ast.File][]*packages.Package) {
	for len(statements) > 0 {
		directBox := directBoxReceiverMethodsOfLoad(loaded)
		var kept []boxReceiverVoidStatement

		for _, statement := range statements {
			var method *types.Func

			if selection, ok := statement.info.Selections[statement.selector]; ok {
				method, _ = selection.Obj().(*types.Func)
			}

			if method == nil || !directBox[method.Origin()] {
				kept = append(kept, statement)
				continue
			}

			rewritten := rewriteDerefFieldAddressPath(ast.Unparen(statement.selector.X), false, statement.fset, statement.pkg, statement.info)

			// Another package of the load (a test variant) holds the same tree: its information is brought to the
			// rewritten selectors too.
			for _, other := range holders[statement.file][1:] {
				recordRewrittenSites(other, rewritten)
			}
		}

		if len(kept) == len(statements) {
			return
		}

		statements = kept
	}
}

// directBoxReceiverMethodsOfLoad answers the methods of every package of the load that take their receiver as a box,
// by the capture-mode scan and fixpoint collectCaptureModeMethods runs for one package, leaving that analysis's
// package state as it found it.
func directBoxReceiverMethodsOfLoad(loaded []*packages.Package) map[*types.Func]bool {
	savedCandidates, savedCaptureMode, savedDirectBox := captureModeCandidates, packageCaptureModeMethods, packageDirectBoxReceiverMethods

	defer func() {
		captureModeCandidates, packageCaptureModeMethods, packageDirectBoxReceiverMethods = savedCandidates, savedCaptureMode, savedDirectBox
	}()

	captureModeCandidates = nil
	packageCaptureModeMethods = map[*types.Func]bool{}
	packageDirectBoxReceiverMethods = map[*types.Func]bool{}

	packages.Visit(loaded, nil, func(pkg *packages.Package) {
		if pkg.TypesInfo == nil {
			return
		}

		for _, file := range pkg.Syntax {
			scanFileForCaptureModeMethods(file, pkg.TypesInfo)
		}
	})

	closeCaptureModeCandidates()

	return packageDirectBoxReceiverMethods
}

// recordRewrittenSites brings pkg's information to selectors another package of the load rewrote in a file both hold.
func recordRewrittenSites(pkg *packages.Package, sites []derefFieldAddressSite) {
	for _, site := range sites {
		var field types.Object

		if selection, ok := pkg.TypesInfo.Selections[site.selector]; ok {
			field = selection.Obj()
		}

		if err := recordImplicitSelector(pkg.Fset, pkg.Types, site.selector, pkg.TypesInfo, field); err != nil {
			showWarning("Address operand `%s` at %s did not check in package %s after its dereference was made implicit: %v",
				types.ExprString(site.selector), pkg.Fset.Position(site.selector.Pos()), pkg.PkgPath, err)
		}
	}
}

// pointerMethodSelection reports whether selector selects a method declared with a pointer receiver, whose call takes
// the address of its receiver implicitly.
func pointerMethodSelection(selector *ast.SelectorExpr, info *types.Info) bool {
	selection, ok := info.Selections[selector]

	if !ok || selection.Kind() != types.MethodVal {
		return false
	}

	method, ok := selection.Obj().(*types.Func)

	if !ok {
		return false
	}

	recv := method.Type().(*types.Signature).Recv()

	if recv == nil {
		return false
	}

	_, isPointer := types.Unalias(recv.Type()).(*types.Pointer)

	return isPointer
}

// explicitAddressPromotedMethodBase returns x for a pointer method selected off an explicit address `(&x)` of a
// variable where the method is promoted through embeds that are all values, so `(&x).M` is `x.M`. Every one of
// those embeds lives in x's own storage: through an embedded pointer the method's receiver is not x's at all, and the
// explicit form already converts as the implicit one does there. A composite literal is not addressable, and keeps
// its form.
func explicitAddressPromotedMethodBase(selector *ast.SelectorExpr, info *types.Info) (ast.Expr, bool) {
	prefix, ok := ast.Unparen(selector.X).(*ast.UnaryExpr)

	if !ok || prefix.Op != token.AND {
		return nil, false
	}

	base := ast.Unparen(prefix.X)

	if _, literal := base.(*ast.CompositeLit); literal {
		return nil, false
	}

	selection := info.Selections[selector]
	path := selection.Index()

	if len(path) < 2 {
		return nil, false
	}

	owner := info.TypeOf(base)

	for _, index := range path[:len(path)-1] {
		if owner == nil {
			return nil, false
		}

		structType, ok := types.Unalias(owner).Underlying().(*types.Struct)

		if !ok || index >= structType.NumFields() {
			return nil, false
		}

		owner = structType.Field(index).Type()

		if _, isPointer := types.Unalias(owner).Underlying().(*types.Pointer); isPointer {
			return nil, false
		}
	}

	switch base.(type) {
	case *ast.StarExpr, *ast.UnaryExpr:
		return &ast.ParenExpr{Lparen: base.Pos(), X: base, Rparen: base.End() - 1}, true
	}

	return base, true
}

// derefFieldAddressBase returns x for a field selected off `(*x)` where x's type is a pointer to a struct, or off an
// explicit address `(&x)` of a variable (`(&s).in` is `s.in`; never a composite literal, whose field is not
// addressable). The caller checks that the implicit `x.f` names the same field.
func derefFieldAddressBase(selector *ast.SelectorExpr, info *types.Info) (ast.Expr, bool) {
	var base ast.Expr

	switch prefix := ast.Unparen(selector.X).(type) {
	case *ast.StarExpr:
		base = ast.Unparen(prefix.X)
		baseType := info.TypeOf(base)

		if baseType == nil {
			return nil, false
		}

		pointer, ok := types.Unalias(baseType).Underlying().(*types.Pointer)

		if !ok {
			return nil, false
		}

		if _, ok := pointer.Elem().Underlying().(*types.Struct); !ok {
			return nil, false
		}
	case *ast.UnaryExpr:
		if prefix.Op != token.AND {
			return nil, false
		}

		base = ast.Unparen(prefix.X)

		if _, literal := base.(*ast.CompositeLit); literal {
			return nil, false
		}
	default:
		return nil, false
	}

	if selection, ok := info.Selections[selector]; !ok || selection.Kind() != types.FieldVal {
		return nil, false
	}

	// A base that is not a primary expression (`*pp` of `(**pp).in`, `&s` of `(*&s).in`) keeps the parentheses Go
	// would parse around it, `(*pp).in`, so no selector ever holds a bare prefix operand.
	switch base.(type) {
	case *ast.StarExpr, *ast.UnaryExpr:
		return &ast.ParenExpr{Lparen: base.Pos(), X: base, Rparen: base.End() - 1}, true
	}

	return base, true
}

// recordImplicitSelector checks the rewritten selector apart, in information of its own, and, when it names field
// (any field, for a nil one), brings into info only what the rewrite changed: the selector's Selection (now Go's
// record of `x.f`, Indirect) and Type, and the Type of a parenthesized base it introduced. The base's own nodes are
// unchanged, so their information stands: checking them again in info would declare a function literal's parameters
// and locals anew (`(*func() *T { ... }()).f`), which is why such a base was once declined (the review of
// 8894c5d336), and would record anew every type the base constructs.
func recordImplicitSelector(fset *token.FileSet, pkg *types.Package, selector *ast.SelectorExpr, info *types.Info, field types.Object) error {
	scratch := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}

	if err := types.CheckExpr(fset, pkg, selector.X.Pos(), selector, scratch); err != nil {
		return err
	}

	checked, ok := scratch.Selections[selector]

	if _, method := field.(*types.Func); !ok || (checked.Kind() != types.FieldVal && !(method && checked.Kind() == types.MethodVal)) {
		return fmt.Errorf("`%s` does not select a field", types.ExprString(selector))
	}

	if field != nil && funcOrigin(checked.Obj()) != funcOrigin(field) {
		return fmt.Errorf("`%s` selects %s, not %s", types.ExprString(selector), checked.Obj(), field)
	}

	info.Selections[selector] = checked

	if info.Types != nil {
		if typeAndValue, ok := scratch.Types[selector]; ok {
			info.Types[selector] = typeAndValue
		}

		if _, recorded := info.Types[selector.X]; !recorded {
			if typeAndValue, ok := scratch.Types[selector.X]; ok {
				info.Types[selector.X] = typeAndValue
			}
		}
	}

	return nil
}

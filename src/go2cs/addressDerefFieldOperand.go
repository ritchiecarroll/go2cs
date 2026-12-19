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
// or a call for its method's value boxed a copy of `(*op).base` -- except under a void call STATEMENT, which binds the
// receiver in place through the ref chain and keeps its form. It returns loaded, for the range-over-func lowering
// that follows it.
func normalizeDerefFieldAddressOperandsInLoad(loaded []*packages.Package) []*packages.Package {
	sites := map[*ast.File][]derefFieldAddressSite{}

	packages.Visit(loaded, nil, func(pkg *packages.Package) {
		if len(pkg.Syntax) == 0 || pkg.TypesInfo == nil || pkg.Types == nil || pkg.Fset == nil {
			return
		}

		for _, file := range pkg.Syntax {
			fileSites, rewritten := sites[file]

			if !rewritten {
				sites[file] = rewriteDerefFieldAddressOperands(file, pkg.Fset, pkg.Types, pkg.TypesInfo)
				continue
			}

			// Another package of the load (a test variant) holds the same tree: its information is brought to the
			// rewritten selectors too.
			for _, site := range fileSites {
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
	})

	return loaded
}

// rewriteDerefFieldAddressOperands rewrites the explicit dereferences on every address operand's path in file, and
// records each rewritten selector in info.
func rewriteDerefFieldAddressOperands(file *ast.File, fset *token.FileSet, pkg *types.Package, info *types.Info) []derefFieldAddressSite {
	var sites []derefFieldAddressSite

	// rewritePath rewrites the explicit dereferences and addresses on one address operand's path; addressesOnly
	// leaves a dereference as it is.
	rewritePath := func(operand ast.Expr, addressesOnly bool) {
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
				operand = ast.Unparen(path.X)
			case *ast.IndexListExpr:
				operand = ast.Unparen(path.X)
			default:
				operand = nil
			}
		}
	}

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
				rewritePath(ast.Unparen(node.X), false)
			}
		case *ast.SelectorExpr:
			// A pointer method's call takes its receiver's address implicitly, so the receiver is an address operand
			// too: `(&d).inner.Set(1)` is `d.inner.Set(1)`, whose receiver the field rewrite reaches. A method
			// promoted through value embeds off an explicit address is the variable's method (`(&d).Set(1)` is
			// `d.Set(1)`), checked apart as the field is, in a CALL: a method value off the explicit address already
			// binds the box itself, and keeps its form. A dereference on the receiver's path is rewritten as on any
			// address operand's -- `(*dp).base.inner.Set` is `dp.base.inner.Set` -- since a method value, an argument, a
			// deferred or go call, or a call whose method returns a value otherwise takes the receiver's address off a
			// box over a COPY of `(*dp).base`. A void call STATEMENT keeps the dereference: it binds the receiver in
			// place through the ref chain (K5's `(*(r)).c.Inc()`, the address-chain hunt's cure), and is right as it is.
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

			rewritePath(ast.Unparen(node.X), voidStatement[node])
		}

		return true
	})

	return sites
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

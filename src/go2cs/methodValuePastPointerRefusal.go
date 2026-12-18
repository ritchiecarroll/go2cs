// methodValuePastPointerRefusal.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The refusal BY NAME of a method value, or a deferred or spawned call, of a VALUE method promoted through a POINTER
// embed that lies past another package's UNEXPORTED embed (GO2CS2026): `pir := p.Read` over `type h struct{ *lib.In }`,
// `type In struct{ *counter }` in lib. Go binds a copy of the value the method is declared on, reached through those
// pointers when the binding runs (pointerPromotedValuePath), and the converted binding walks to it by name
// (`var recvʗ1 = p.In.Value.counter.Value;`). C# keeps the unexported embed `internal` to lib's assembly, so that walk
// does not compile (CS0122), and no shorter walk takes the same copy: stopping at the struct that holds the unexported
// embed copies the pointer, which shares the value Go copied. The walk is written whenever nameablePromotionPath can
// name every hop it keeps: an exported field Go promotes past the hop is named in its place, and a path of VALUE embeds
// from the hop on stops there, since a copy of that struct copies them. This refuses what is left, before any file is
// written. The cure is a binder go2cs-gen emits in lib, which takes the copy where the embed can be named
// (docs/KnownIssues.md#method-value-past-unexported-embed-refused).
//
// A deferred or spawned call, or a method value, of a POINTER method promoted through a pointer embed is refused the
// same way when the walk to the LAST pointer embed on its path passes such a hop: `defer h.Inc()` over
// `type h struct{ *lib.PtrIn }`, `type PtrIn struct{ *counter }`. Go binds the *counter at the statement, and the walk to
// it (`hʗ1.PtrIn.Value.counter.Inc`) names the unexported embed; the struct's generated forwarder would read the pointer
// at the call instead. The last pointer is the embed the method is promoted through, or the one whose pointee holds the
// value embed the method is declared on (`Chain2 -> *link2 -> Tally` with Plus on *Tally); a value hop below it is the
// forwarder's to walk, and a hop nameablePromotionPath names past is converted (pointerMethodFinalBox).
//
// A plain call `p.Read()` is not refused: it calls the generated forwarder, and Go's copy happens at the call there too.

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/packages"
)

// methodValuePastPointerSite is one refused binding.
type methodValuePastPointerSite struct {
	position token.Position
	text     string
}

// methodValuePastPointerRefusal is the error refuseMethodValuesPastPointer returns: one canonical diagnostic per site.
type methodValuePastPointerRefusal struct {
	pkgPath string
	sites   []methodValuePastPointerSite
}

func (refusal *methodValuePastPointerRefusal) Error() string {
	return fmt.Sprintf("package %s binds a value method promoted through a pointer, or defers or spawns a pointer method promoted through a pointer embed, past another package's unexported embed, which go2cs does not convert (%d site(s)); see the %s diagnostics",
		refusal.pkgPath, len(refusal.sites), diagnosticMethodValuePastPointerRefused)
}

// report prints each refused binding as a canonical diagnostic.
func (refusal *methodValuePastPointerRefusal) report() {
	for _, site := range refusal.sites {
		reportDiagnostic(site.position.String(), diagnosticMethodValuePastPointerRefused, site.text)
	}
}

// refuseMethodValuesPastPointer finds every method value, deferred call and go statement call of the package whose
// binding walk would name another package's unexported embed. It returns nil when there is none.
func refuseMethodValuesPastPointer(pkg *packages.Package) *methodValuePastPointerRefusal {
	if pkg.Types == nil || pkg.TypesInfo == nil {
		return nil
	}

	info := pkg.TypesInfo
	qualifier := types.RelativeTo(pkg.Types)
	refusal := &methodValuePastPointerRefusal{pkgPath: pkg.PkgPath}

	for _, file := range pkg.Syntax {
		// The selector of each call, and the statement that defers or spawns it: a call's selector binds nothing, a
		// deferred or spawned one binds its receiver at the statement.
		called := map[*ast.SelectorExpr]string{}

		ast.Inspect(file, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.DeferStmt:
				if selector, ok := ast.Unparen(n.Call.Fun).(*ast.SelectorExpr); ok {
					called[selector] = "defer"
				}
			case *ast.GoStmt:
				if selector, ok := ast.Unparen(n.Call.Fun).(*ast.SelectorExpr); ok {
					called[selector] = "go"
				}
			case *ast.CallExpr:
				if selector, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok {
					if _, seen := called[selector]; !seen {
						called[selector] = "call"
					}
				}
			}

			return true
		})

		ast.Inspect(file, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)

			if !ok || called[selector] == "call" {
				return true
			}

			path := pointerPromotedValuePath(info.Selections[selector])
			pointerMethod := false

			// A deferred or spawned call, or a method value, of a POINTER method binds the box of the last pointer
			// embed on its path (pointerMethodFinalBox), walked by name the same way: the embed the method is
			// promoted through, or the one whose pointee holds the value embed it is declared on.
			if path == nil {
				if boxPath := pointerPromotedBoxPath(info.Selections[selector]); boxPath != nil {
					path = boxPath
				} else if tail, lastPtr := pointerMethodValueTail(info.Selections[selector]); tail != nil && lastPtr >= 0 {
					path = tail[:lastPtr+1]
				}

				pointerMethod = path != nil
			}

			if path == nil {
				return true
			}

			hop := firstForeignUnexportedHop(pkg.Types, path)

			if hop < 0 {
				return true
			}

			walked := nameablePromotionPath(pkg.Types, info.TypeOf(selector.X), path)

			if pointerMethod {
				if len(walked) > 0 && walked[len(walked)-1] == path[len(path)-1] && firstForeignUnexportedHop(pkg.Types, walked) < 0 {
					return true
				}
			} else if len(walked) != len(path) {
				return true
			}

			pointer := path[hop]

			for _, field := range path[hop:] {
				if _, isPtr := types.Unalias(field.Type()).(*types.Pointer); isPtr {
					pointer = field
					break
				}
			}

			binding := fmt.Sprintf("the method value %s", types.ExprString(selector))

			switch called[selector] {
			case "defer":
				binding = fmt.Sprintf("the deferred call of %s", types.ExprString(selector))
			case "go":
				binding = fmt.Sprintf("the go statement's call of %s", types.ExprString(selector))
			}

			// The unexported embed may itself be the pointer: name it once.
			embeds := fmt.Sprintf("%s's unexported embed %s and the pointer embed %s", path[hop].Pkg().Path(), path[hop].Name(), pointer.Name())

			if pointer == path[hop] {
				embeds = fmt.Sprintf("%s's unexported pointer embed %s", path[hop].Pkg().Path(), path[hop].Name())
			}

			method := info.Selections[selector].Obj()
			declaring := promotionDeref(method.Type().(*types.Signature).Recv().Type())
			owner := path[hop].Pkg()

			if pointerMethod {
				literal := fmt.Sprintf("%s func() { %s(...) }()", called[selector], types.ExprString(selector))
				where := "statement"

				if called[selector] != "defer" && called[selector] != "go" {
					literal = fmt.Sprintf("func() { %s(...) }", types.ExprString(selector))
					where = "binding"
				}

				refusal.sites = append(refusal.sites, methodValuePastPointerSite{
					position: pkg.Fset.Position(selector.Sel.Pos()),
					text: fmt.Sprintf("%s binds *%s.%s, a pointer method promoted through %s, which go2cs does not convert: "+
						"Go binds the *%s it reaches, and the converted code cannot name %s's unexported embed to read that pointer; "+
						"call the method inside a func literal instead (`%s`), which reads the pointer at the call rather than at the %s "+
						"(docs/KnownIssues.md#method-value-past-unexported-embed-refused)",
						binding, types.TypeString(declaring, qualifier), method.Name(), embeds,
						types.TypeString(declaring, qualifier), owner.Path(), literal, where),
				})

				return true
			}

			refusal.sites = append(refusal.sites, methodValuePastPointerSite{
				position: pkg.Fset.Position(selector.Sel.Pos()),
				text: fmt.Sprintf("%s binds %s.%s, a value method promoted through %s, which go2cs does not convert: "+
					"Go binds a copy of the %s it reaches, and the converted code cannot name %s's unexported embed to take that copy; "+
					"call the method inside a func literal instead (`func() { %s(...) }`), which reads the %s at the call rather than at the binding "+
					"(docs/KnownIssues.md#method-value-past-unexported-embed-refused)",
					binding, types.TypeString(declaring, qualifier), method.Name(), embeds,
					types.TypeString(declaring, qualifier), owner.Path(), types.ExprString(selector), types.TypeString(declaring, qualifier)),
			})

			return true
		})
	}

	if len(refusal.sites) == 0 {
		return nil
	}

	return refusal
}

// firstForeignUnexportedHop is the index of the first embed on path that is unexported and declared in a package other
// than from, or -1.
func firstForeignUnexportedHop(from *types.Package, path []*types.Var) int {
	for i, field := range path {
		if !field.Exported() && field.Pkg() != nil && field.Pkg() != from {
			return i
		}
	}

	return -1
}

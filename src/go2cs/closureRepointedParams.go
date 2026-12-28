// closureRepointedParams.go - Gbtc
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
	"maps"
	"slices"
)

// closureRepointedPointerParams returns the pointer parameters (pointer-core type parameters included,
// see pointerOrPointerCoreParam) and a direct-ж pointer receiver of funcDecl that a func literal
// anywhere in its body ASSIGNS — `n = k` inside a closure, a deferred literal or a go-statement
// literal.
//
// Such a parameter cannot take the usual entry alias `ref var n = ref Ꮡn.DerefOrNull();`. Inside the
// literal the assignment repoints the box (`Ꮡn = k;`), because a C# closure cannot capture the ref
// local and so cannot re-alias it (CS8175); every later read of the alias in the enclosing body then
// still reads the OLD target. That is a silent wrong read, and an infinite loop when the body walks a
// structure until the closure moves it: `for len(n.kids) > 0 { n.each(func(k *node) bool { n = k;
// return true }) }`. Go has one variable, so the parameter keeps its box and every value read goes
// through it, in the body and in the literal alike: the box is the variable. With no alias the box
// takes the Go name, as for a parameter whose alias is dead (visitFuncDecl), so the emission reads
// `ж<node> n`, `n.DerefOrNull().kids` and `n = k`.
//
// A rebinding in the body itself is not in this set. The body's own assignment re-aliases in the
// same statement (`Ꮡn = n.kids[0]; n = ref Ꮡn.DerefOrNull();`, see visitAssignStmt), which keeps the
// alias current at every point the body can observe it.
//
// A ref-LOWERED parameter never reaches this question: any reference from inside a closure vetoes
// the lowering (refVetoX2Capture), and so does any assignment to it (refVetoX4Repoint).
func closureRepointedPointerParams(funcDecl *ast.FuncDecl, info *types.Info) map[types.Object]bool {
	if funcDecl == nil || funcDecl.Body == nil || info == nil {
		return nil
	}

	candidates := map[types.Object]bool{}

	addFields := func(fields *ast.FieldList) {
		if fields == nil {
			return
		}

		for _, field := range fields.List {
			for _, name := range field.Names {
				if name.Name == "" || name.Name == "_" {
					continue
				}

				if obj := info.Defs[name]; obj != nil && pointerOrPointerCoreParam(obj.Type()) {
					candidates[obj] = true
				}
			}
		}
	}

	addFields(funcDecl.Recv)
	addFields(funcDecl.Type.Params)

	if len(candidates) == 0 {
		return nil
	}

	var result map[types.Object]bool

	mark := func(expr ast.Expr) {
		ident, ok := ast.Unparen(expr).(*ast.Ident)

		if !ok {
			return
		}

		if obj := info.Uses[ident]; obj != nil && candidates[obj] {
			if result == nil {
				result = map[types.Object]bool{}
			}

			result[obj] = true
		}
	}

	ast.Inspect(funcDecl.Body, func(node ast.Node) bool {
		funcLit, isLit := node.(*ast.FuncLit)

		if !isLit {
			return true
		}

		// Every assignment anywhere inside the literal, nested literals included.
		ast.Inspect(funcLit.Body, func(inner ast.Node) bool {
			switch stmt := inner.(type) {
			case *ast.AssignStmt:
				if stmt.Tok != token.DEFINE {
					for _, lhs := range stmt.Lhs {
						mark(lhs)
					}
				}
			case *ast.RangeStmt:
				if stmt.Tok == token.ASSIGN {
					if stmt.Key != nil {
						mark(stmt.Key)
					}

					if stmt.Value != nil {
						mark(stmt.Value)
					}
				}
			}

			return true
		})

		return false
	})

	return result
}

// pointerOrPointerCoreParam reports whether a parameter of type t can take the pointer entry alias: a pointer, or a
// type parameter with a pointer core (`[P *T]`, a named `interface{ *T }`, the pointer-method idiom's `PT`), which is
// erased to its box like a plain pointer. A type parameter's underlying type is its constraint interface, so the
// pointer check alone left those out and their literal repoints were written as stores through the alias. The
// caller still decides with paramPointerType, which knows which type parameters the current declaration erases.
func pointerOrPointerCoreParam(t types.Type) bool {
	if _, isPtr := t.Underlying().(*types.Pointer); isPtr {
		return true
	}

	typeParam, ok := types.Unalias(t).(*types.TypeParam)

	if !ok {
		return false
	}

	if _, ok := pointerCoreConstraint(typeParam); ok {
		return true
	}

	_, ok = pointerMethodCore(typeParam)
	return ok
}

// paramReadsThroughBox reports whether obj is a pointer parameter of the current declaration that a
// func literal repoints (see closureRepointedPointerParams): it has no entry alias, and every value
// read renders through its box (`Ꮡn.DerefOrNull()`, Go-named `n.DerefOrNull()` once the function is
// complete).
func (v *Visitor) paramReadsThroughBox(obj types.Object) bool {
	return obj != nil && v.closureRepointedParams[obj]
}

// boxNameReadsThroughBox is paramReadsThroughBox keyed by the rendered box name (`Ꮡn`), for the
// assignment emitter, which holds only the rendered left-hand side. The name is unique only because
// two parameters of one declaration cannot share a name: any other box spelled the same within the
// declaration would also lose its re-alias here.
func (v *Visitor) boxNameReadsThroughBox(boxName string) bool {
	for obj := range v.closureRepointedParams {
		if AddressPrefix+obj.Name() == boxName {
			return true
		}
	}

	return false
}

// isPlainPointerType reports whether t is a pointer type: a receiver's classification, since a receiver is never an
// erased type parameter.
func isPlainPointerType(t types.Type) bool {
	_, isPointer := types.Unalias(t).(*types.Pointer)
	return isPointer
}

// addressTakenPointerParams returns the pointer parameters (and the pointer receiver) of funcDecl whose OWN address
// the body takes, `&p` anywhere, a func literal included. Go's `&p` is the address of the parameter variable that
// holds the pointer, so a write through it re-points p: `q := &p; *q = other`. The usual pointer-parameter form has
// no such variable to point at (the box `Ꮡp` IS the pointer, aliased by `ref var p = ref Ꮡp.DerefOrNull()`), and
// `&p` rendered `Ꮡ(p)`, a box over a copy of the pointee (CS0029 on the write; G's closure-capture hunt, C2). Such
// a parameter is declared as a pointer-typed LOCAL instead, boxed at entry like a heap-boxed value parameter (`ref
// var p = ref heap(pʗp, out var Ꮡp)`), so `&p` is the box `Ꮡp` and every other use renders as it would for a
// local pointer whose address is taken. An address that is only converted to unsafe.Pointer or printed does not count, and
// one converted on to a pointer type, `(*unsafe.Pointer)(unsafe.Pointer(&p))`, does, but where p's word is read in place.
//
// It also returns the parameters a slice's, string's or interface's header is stored through (headerStoredThroughParam) and those
// that point to a struct a system call allocates (foreignStructReadThroughParam), which are pointer-typed locals for other
// reasons. The value tells them apart: true is boxed at entry. Such a parameter needs the box only where a func literal names it
// and it is assigned another pointer, so any other is the C# parameter itself, `ж<@string> h`, which a literal captures: a box on
// every call cost the allocator's hot path one for a pointer that Go passes in a register (runtime's heapSetTypeSmallHeader).
//
// isPointer classifies a parameter's type: the declaration's own classification (paramPointerType) counts an ERASED
// type parameter (`p P` under `[P *cell]`, declared `ж<cell> Ꮡp`), whose `&p` is the same address of the variable.
// Classified by its Go type alone it was missed, so both forms were declared, the deref alias and the entry box, and
// p was declared twice (CS0128).
func addressTakenPointerParams(funcDecl *ast.FuncDecl, info *types.Info, isPointer func(types.Type) bool) map[types.Object]bool {
	if funcDecl == nil || funcDecl.Body == nil || info == nil {
		return nil
	}

	candidates := map[types.Object]bool{}

	for _, fields := range []*ast.FieldList{funcDecl.Recv, funcDecl.Type.Params} {
		if fields == nil {
			continue
		}

		for _, field := range fields.List {
			for _, name := range field.Names {
				if name.Name == "" || name.Name == "_" {
					continue
				}

				if obj := info.Defs[name]; obj != nil && isPointer(obj.Type()) {
					candidates[obj] = true
				}
			}
		}
	}

	if len(candidates) == 0 {
		return nil
	}

	result := addressTakenPointers(funcDecl.Body, candidates, info)

	for obj := range candidates {
		if headerStoredThroughParam(funcDecl.Body, obj, info) || foreignStructReadThroughParam(funcDecl.Body, obj, info) {
			if result == nil {
				result = map[types.Object]bool{}
			}

			param, isVar := obj.(*types.Var)
			result[obj] = result[obj] || isVar && paramReassigned(info, funcDecl.Body, param) && namedInFuncLit(funcDecl.Body, obj, info)
		}
	}

	return result
}

// namedInFuncLit reports whether a func literal inside body names obj.
func namedInFuncLit(body *ast.BlockStmt, obj types.Object, info *types.Info) bool {
	named := false

	ast.Inspect(body, func(node ast.Node) bool {
		if literal, isLit := node.(*ast.FuncLit); isLit {
			ast.Inspect(literal, func(inner ast.Node) bool {
				ident, isIdent := inner.(*ast.Ident)
				named = named || isIdent && info.Uses[ident] == obj
				return !named
			})
		}

		return !named
	})

	return named
}

// addressTakenPointers returns the candidates, pointer variables, whose own address body takes, `&p`, a func literal inside it
// included; nil for none.
func addressTakenPointers(body *ast.BlockStmt, candidates map[types.Object]bool, info *types.Info) map[types.Object]bool {
	// An address handed straight to unsafe.Pointer, or printed, is never written through as a `**T`: the unsafe layer's
	// own conventions (libcCall argument frames, FromBox, a func value reinterpreted from its word) are built on the
	// pointer-parameter form, and the runtime and syscall sites that take one (tracetype, newosproc, the darwin
	// pthread wrappers, callCleanup) compile and run as they are. Those addresses keep the form.
	unsafeOrPrinted := map[*ast.UnaryExpr]bool{}

	// The nodes the walk is inside, a node's parent at its end.
	var path []ast.Node

	ast.Inspect(body, func(node ast.Node) bool {
		if node == nil {
			path = path[:len(path)-1]
			return true
		}

		path = append(path, node)
		call, ok := node.(*ast.CallExpr)

		if !ok || convertedOnAndKept(path, info) {
			return true
		}

		conversion := false

		if tv, found := info.Types[call.Fun]; found && tv.IsType() {
			conversion = types.Identical(tv.Type, types.Typ[types.UnsafePointer])
		} else if ident, isIdent := ast.Unparen(call.Fun).(*ast.Ident); isIdent {
			if builtin, isBuiltin := info.Uses[ident].(*types.Builtin); isBuiltin {
				conversion = builtin.Name() == "print" || builtin.Name() == "println"
			}
		}

		if conversion {
			for _, arg := range call.Args {
				if unary, isUnary := ast.Unparen(arg).(*ast.UnaryExpr); isUnary && unary.Op == token.AND {
					unsafeOrPrinted[unary] = true
				}
			}
		}

		return true
	})

	var result map[types.Object]bool

	ast.Inspect(body, func(node ast.Node) bool {
		unary, ok := node.(*ast.UnaryExpr)

		if !ok || unary.Op != token.AND || unsafeOrPrinted[unary] {
			return true
		}

		if ident, ok := ast.Unparen(unary.X).(*ast.Ident); ok {
			if obj := info.Uses[ident]; obj != nil && candidates[obj] {
				if result == nil {
					result = map[types.Object]bool{}
				}

				result[obj] = true
			}
		}

		return true
	})

	return result
}

// literalPointerParamIsBoxedLocal reports whether param, a pointer parameter of the func literal whose body is given, has its
// own address taken there. It is a variable the literal declares at entry, as a declaration's is (addressTakenPointerParams):
// `ref var p = ref heap(pʗp, out var Ꮡp)`.
func (v *Visitor) literalPointerParamIsBoxedLocal(param types.Object, body ast.Node) bool {
	if boxed, found := v.literalPointerParamCache[param]; found {
		return boxed
	}

	block, isBlock := body.(*ast.BlockStmt)
	boxed := isBlock && addressTakenPointers(block, map[types.Object]bool{param: true}, v.info)[param]

	if v.literalPointerParamCache == nil {
		v.literalPointerParamCache = map[types.Object]bool{}
	}

	v.literalPointerParamCache[param] = boxed
	return boxed
}

// convertedOnAndKept reports whether the conversion at the end of path, `unsafe.Pointer(&p)`, is converted on to a pointer
// type, which names p's own word, and the result is not that word read where it stands, `*(*unsafe.Pointer)(unsafe.Pointer(&p))`.
func convertedOnAndKept(path []ast.Node, info *types.Info) bool {
	above := func() ast.Node {
		for path = path[:len(path)-1]; len(path) > 0; path = path[:len(path)-1] {
			if _, isParen := path[len(path)-1].(*ast.ParenExpr); !isParen {
				return path[len(path)-1]
			}
		}

		return nil
	}

	onward, isCall := above().(*ast.CallExpr)

	if !isCall || len(onward.Args) != 1 {
		return false
	}

	target, found := info.Types[onward.Fun]

	if !found || !target.IsType() {
		return false
	}

	if _, isPtr := target.Type.Underlying().(*types.Pointer); !isPtr {
		return false
	}

	star, isStar := above().(*ast.StarExpr)

	if !isStar || !isUnsafePointerPointerType(target.Type) {
		return true
	}

	switch user := above().(type) {
	case *ast.AssignStmt:
		return slices.ContainsFunc(user.Lhs, func(lhs ast.Expr) bool { return ast.Unparen(lhs) == star })
	case *ast.UnaryExpr:
		return user.Op == token.AND
	}

	return false
}

// pointerParamIsBoxedLocal reports whether obj is a pointer parameter or receiver of the current declaration that is
// declared as a heap-boxed local, for its own address is taken (see addressTakenPointerParams).
func (v *Visitor) pointerParamIsBoxedLocal(obj types.Object) bool {
	return v.pointerParamLocals()[obj]
}

// pointerParamIsLocal reports whether obj is a pointer parameter or receiver of the current declaration that is a
// pointer-typed local, boxed or not (see addressTakenPointerParams). It takes none of the pointer-parameter forms.
func (v *Visitor) pointerParamIsLocal(obj types.Object) bool {
	_, isLocal := v.pointerParamLocals()[obj]
	return isLocal
}

// pointerParamLocals returns addressTakenPointerParams of the current declaration. Memoized per declaration: the
// capture analysis asks before the declaration's parameter sets are built.
func (v *Visitor) pointerParamLocals() map[types.Object]bool {
	if v.currentFuncDecl == nil {
		return nil
	}

	if v.addressTakenPointerParamsDecl != v.currentFuncDecl {
		v.addressTakenPointerParamsDecl = v.currentFuncDecl
		v.addressTakenPointerParamsSet = addressTakenPointerParams(v.currentFuncDecl, v.info, func(t types.Type) bool {
			_, isPointer := v.paramPointerType(t)
			return isPointer
		})
		// One lowered to a C# ref has no box (refLoweringAnalysis): a store through it into a type parameter's value is a
		// plain one.
		maps.DeleteFunc(v.addressTakenPointerParamsSet, func(obj types.Object, _ bool) bool { return v.paramIsRefLoweredObj(obj) })
	}

	return v.addressTakenPointerParamsSet
}

// visitRangeStmt.go - Gbtc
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
	"strings"
)

// rangeVarRootIdent returns the identifier at the ROOT of a field/element access path
// (`test.x.n` → `test`), or nil when the path is not rooted in a plain identifier.
//
// Addressability in Go flows from the root variable through every VALUE hop, so a write to — or an
// address taken of — any part of that path needs the root itself to be addressable. C# models the
// same rule (CS1654/CS1655 name "fields of" the iteration variable), which is why the range-var
// triggers below must test the path ROOT rather than the immediate operand.
//
// The walk STOPS at the first hop through a POINTER: past a pointer the emitted access goes through
// the heap box (`ж<T>.Value`), which is an independent mutable lvalue, so the iteration variable's
// read-only-ness no longer reaches it and no copy is warranted. Indexing likewise only continues
// through an ARRAY (whose storage is in-place inside the struct); a slice or map index reaches a
// separate backing store and is therefore its own addressability root.
func (v *Visitor) rangeVarRootIdent(expr ast.Expr) *ast.Ident {
	for {
		switch e := expr.(type) {
		case *ast.Ident:
			return e
		case *ast.ParenExpr:
			expr = e.X
		case *ast.SelectorExpr:
			if v.exprHopIsPointer(e.X) {
				return nil
			}

			expr = e.X
		case *ast.IndexExpr:
			operandType := types.Unalias(v.info.TypeOf(e.X))

			if operandType == nil {
				return nil
			}

			if _, isArray := operandType.Underlying().(*types.Array); !isArray {
				return nil
			}

			expr = e.X
		default:
			return nil
		}
	}
}

// exprHopIsPointer reports whether an access path hop is through a pointer — see rangeVarRootIdent.
func (v *Visitor) exprHopIsPointer(expr ast.Expr) bool {
	exprType := types.Unalias(v.info.TypeOf(expr))

	if exprType == nil {
		return false
	}

	_, isPtr := exprType.Underlying().(*types.Pointer)

	return isPtr
}

// rangeVarNeedsMutableCopy reports whether the range key/value identifier must be copied into a
// mutable local in the loop body. Three triggers, each rooted at the range var via
// rangeVarRootIdent: (1) the var — or a field/element PATH rooted at it — is written (via `=`,
// `+=`, `-=`, `++`, as the target of an inner `for i = range …`); Go lets a range variable and its members be written (it is a per-iteration
// copy), but a C# `foreach` iteration variable is read-only and so are its fields (CS1656/CS1654);
// (2) a POINTER-RECEIVER method is called on the var or on a value path rooted at it — the emitted
// `[GoRecv]` form takes `this ref T`, and neither a foreach iteration variable nor its fields can
// bind ref (CS1657/CS1655 — dnsmessage's GoString, and the table-driven `test.x.String()` idiom
// that dominates the standard library's own tests); (3) the address of the var or of such a path is
// taken (`&test.x`), which likewise requires an addressable root. Such a var must be iterated
// through a temp and copied into a mutable local. A `:=` redeclaration shadows into a new object,
// so it is not counted (the object identity check excludes it).
func (v *Visitor) rangeVarNeedsMutableCopy(expr ast.Expr, body *ast.BlockStmt) bool {
	ident, ok := expr.(*ast.Ident)

	if !ok || ident.Name == "_" {
		return false
	}

	obj := v.info.ObjectOf(ident)

	if obj == nil {
		return false
	}

	found := false

	ast.Inspect(body, func(n ast.Node) bool {
		if found {
			return false
		}

		switch s := n.(type) {
		case *ast.AssignStmt:
			if s.Tok == token.DEFINE {
				return true
			}

			// A write to the range var itself, or through a field/element PATH rooted at it
			// (`dt.dll, _ = getString(…)`, debug/pe's importedSymbols; `test.x.n = 99`),
			// modifies the iteration variable or its members (CS1656/CS1654) — the
			// mutable-copy escape applies to both.
			for _, lhs := range s.Lhs {
				if root := v.rangeVarRootIdent(lhs); root != nil && v.info.ObjectOf(root) == obj {
					found = true
					return false
				}
			}
		case *ast.IncDecStmt:
			if root := v.rangeVarRootIdent(s.X); root != nil && v.info.ObjectOf(root) == obj {
				found = true
				return false
			}
		case *ast.RangeStmt:
			// An inner range that ASSIGNS the var (`for i = range 3`) writes it once per iteration.
			if s.Tok != token.ASSIGN {
				return true
			}

			for _, target := range []ast.Expr{s.Key, s.Value} {
				if root := v.rangeVarRootIdent(target); root != nil && v.info.ObjectOf(root) == obj {
					found = true
					return false
				}
			}
		case *ast.UnaryExpr:
			// Taking the address of the range var or of a value path rooted at it (`&test.x`)
			// requires an addressable root (CS1655 on a foreach var's fields).
			if s.Op == token.AND {
				if root := v.rangeVarRootIdent(s.X); root != nil && v.info.ObjectOf(root) == obj {
					found = true
					return false
				}
			}
		case *ast.SelectorExpr:
			// A pointer-receiver method selected on the (value-typed) range var — directly
			// (`q.GoString()`) or on a value path rooted at it (`test.x.String()`, the
			// table-driven test idiom) — binds the `[GoRecv]` `this ref` extension, which needs
			// a mutable lvalue (CS1657/CS1655 on a foreach var and its fields). A receiver that
			// is itself a POINTER dereferences through its box instead and stays legal, so it
			// is excluded.
			root := v.rangeVarRootIdent(s.X)

			if root == nil || v.info.ObjectOf(root) != obj {
				return true
			}

			sel, ok := v.info.Selections[s]

			if !ok || sel.Kind() != types.MethodVal {
				return true
			}

			if sig, ok := sel.Obj().Type().(*types.Signature); ok && sig.Recv() != nil {
				if _, recvIsPtr := types.Unalias(sig.Recv().Type()).(*types.Pointer); recvIsPtr {
					if _, recvExprIsPtr := types.Unalias(v.info.TypeOf(s.X)).(*types.Pointer); !recvExprIsPtr {
						found = true
						return false
					}
				}
			}
		}

		return true
	})

	return found
}

func (v *Visitor) visitRangeStmt(rangeStmt *ast.RangeStmt, target LabeledStmtContext) {
	namesInScope := len(v.tempVarNamesInScope)
	defer func() { v.tempVarNamesInScope = v.tempVarNamesInScope[:namesInScope] }()

	v.markRangeIterationVars(rangeStmt)

	// A file before go1.22 has one variable per loop: a loop whose variables outlive an iteration
	// declares them before the loop and assigns them each pass (loopVarVersion.go).
	if !v.sharedVarRanges[rangeStmt] {
		if idents := v.sharedRangeVarIdents(rangeStmt); len(idents) > 0 {
			v.visitSharedVarRangeStmt(rangeStmt, target, idents)
			return
		}
	}

	// A range-over-func loop that stays on a coroutine for a standing reason says which one (rangeFuncLowering.go).
	if reason := rangeFuncKeptReason(rangeStmt); reason != "" {
		v.outputBuilder.WriteString(v.newline)
		v.outputBuilder.WriteString(v.indent(v.indentLevel))
		v.outputBuilder.WriteString("// range over func on a coroutine: " + reason)
	}

	v.outputBuilder.WriteString(v.newline)

	// Everything the range EXPRESSION emits must land after this newline and before the `foreach`
	// header, which is written further below — record the splice point now.
	hoistPos := v.outputBuilder.Len()
	var ptrDeref string

	// A func literal inside the range expression — the table-driven test idiom
	// `for _, test := range []struct{ f func() }{{f: func(){ … bg … }}}` — emits its
	// captured-variable snapshot declarations (`var bgʗ1 = bg;`), which are STATEMENTS and cannot
	// appear in the composite-literal element position they would otherwise be written into
	// (context's TestAllocs/TestCause: CS1003/CS1026/CS1002 ×195, a whole-file syntax cascade).
	// Convert the range expression into a hoist buffer so those decls are spliced onto their own
	// lines before the loop, exactly as visitForStmt does for a for-condition. Save/restore guards
	// nesting (a range inside an expression that already established a sink).
	savedHoist := v.hoistedDecls
	hoistBuf := &strings.Builder{}
	v.hoistedDecls = hoistBuf
	// A pointer-to-array conversion over an unsafe.Pointer, ranged for its values, ranges the view door's window of
	// the whole array, a slice (arrayPointerElementDoor.go).
	rangeExpr, rangeWindowElem, isRangeWindow := v.arrayPointerRangeWindow(rangeStmt)

	// A field view ranged for its values ranges its own window (nativeFieldArrayView.go), and a parameter a view may
	// reach ranges its elements, an enumeration foreach takes without golib's range (arrayViewParams.go).
	rangeWindowIsElements := false

	if !isRangeWindow {
		rangeExpr, rangeWindowElem, isRangeWindow, rangeWindowIsElements = v.nativeFieldArrayViewRangeWindow(rangeStmt)
	}

	if !isRangeWindow {
		// Go reads the range operand after the calls in it (operandOrder.go).
		endOperandOrder := v.beginOperandOrder(nil, false, rangeStmt.X)
		rangeExpr = v.convExpr(rangeStmt.X, nil)
		endOperandOrder()
	}

	v.hoistedDecls = savedHoist

	if hoistBuf.Len() > 0 {
		// The buffer carries a leading newline+indent per decl and a trailing newline (convFuncLit
		// trims the trailing indent); the newline written above already opened the line, so drop the
		// buffer's leading one and splice the rest in ahead of anything the expression emitted.
		v.spliceOutput(hoistPos, strings.TrimPrefix(hoistBuf.String(), v.newline))
	}

	// Resolve a type ALIAS (*types.Alias, Go 1.22+ — fiat's `type p224UntypedFieldElement =
	// [4]uint64`) to the type it aliases: the arm dispatch below type-switches on the concrete
	// type, and an unhandled alias fell through every arm — silently emitting the ENTIRE loop
	// as a C# comment. Applied again after the pointer unwrap (the pointee may itself alias).
	rangeType := types.Unalias(v.getExprType(rangeStmt.X))

	if isRangeWindow {
		rangeType = types.NewSlice(rangeWindowElem)
	}

	// Ranging THROUGH a pointer shares the pointee — Go copies nothing there — so the array-value
	// snapshot below must not fire for it. Recorded here because the unwrap immediately makes
	// `isArray` true for a `*[N]T` operand, and ptrDeref cannot stand in for the test (it is cleared
	// again for a pointer PARAMETER, which the implicit-deref local has already dereferenced).
	rangedThroughPointer := false

	// A NAMED pointer type (`type Features *flagSet`) ranges through its wrapper's Value the same way.
	ptrType, ok := rangeType.Underlying().(*types.Pointer)

	// A type parameter whose core type is a pointer to an array (`[P ~*[3]int]`, `[P *[3]int]`) ranges through that
	// pointer too, and its Value is the array in both renders: an erased one is the box itself, and one with a core
	// pointer type is golib's ICorePointer, an IPointer. Its underlying type is its constraint, so the test above
	// misses it.
	if typeParam, isTypeParam := rangeType.(*types.TypeParam); isTypeParam && !ok {
		if ptrType, ok = v.typeParamErased(typeParam); !ok {
			ptrType, ok = v.unerasedCorePointerType(typeParam)
		}
	}

	if ok {
		rangedThroughPointer = true
		// A named pointer type itself named Value declares the member as NamedWrapperValue (pointerWrapperMember).
		ptrDeref = "." + v.pointerWrapperMember(rangeType, "Value")
		rangeType = types.Unalias(ptrType.Elem())

		// A deref-aliased pointer RECEIVER is the named wrapper itself, not a box, so this `.Value` is the
		// wrapper's underlying-value property, which a type named Value spells NamedWrapperValue.
		if v.exprIsDerefAliasedPointer(rangeStmt.X) {
			ptrDeref = "." + v.wrapperValueMember(ptrType.Elem())
		}

		// A pointer parameter is implicitly dereferenced to a value local in the body
		// (`ref var p = ref Ꮡp.Value`), so `p` already denotes the pointed-to value — ranging over
		// it must not add a second `.Value` (which would be applied to the value type, CS1061).
		if ident, ok := rangeStmt.X.(*ast.Ident); ok && v.isDerefdPointerParamIdent(ident) {
			ptrDeref = ""
		}

		// When the range expression is a pointer-typed TYPE CONVERSION it renders as a C# cast
		// `(ж<…>)(uintptr)(x)` (nistec's `range (*[43*32*2*4][8]byte)(*p256PrecomputedPtr)`). A cast
		// binds LOWER than member access, so the later `%s%s` = rangeExpr+ptrDeref would parse
		// `(ж<…>)(x).Value` as `(ж<…>)((x).Value)` — the `.Value` deref lands on the operand, not the
		// cast RESULT (CS1579/CS8130). Parenthesize so the deref applies to the whole cast.
		if ptrDeref != "" {
			if callExpr, ok := rangeStmt.X.(*ast.CallExpr); ok {
				// The call is a TYPE CONVERSION when its Fun is a type expression (`(*[N][8]byte)(x)`,
				// including the unsafe.Pointer-based pointer conversions isTypeConversion excludes) —
				// its C# rendering is a cast, which binds lower than the `.Value` deref appended below.
				if tv, ok := v.info.Types[callExpr.Fun]; ok && tv.IsType() {
					rangeExpr = fmt.Sprintf("(%s)", rangeExpr)
				}
			}
		}
	}

	// Get the underlying type if it's a named type. Remember the named-ness: a NAMED func
	// type renders as a C# DELEGATE whose range() adaptation needs the method group
	// (`range(seq.Invoke)` — see the yield-func emission below).
	rangeIsNamedType := false

	// The NAMED type itself, kept because rangeType is about to become its underlying. Go gives a
	// range-over-int loop variable the operand's OWN type, so the integer arm below names this as
	// range<T>'s type argument — without it the variable is typed by the underlying KIND and every
	// method on the named type stops binding.
	var rangeNamedType types.Type

	if named, ok := rangeType.(*types.Named); ok {
		rangeIsNamedType = true
		rangeNamedType = named
		rangeType = named.Underlying()
	}

	// Get the constraint type if it's a type parameter
	rangeOverStringTypeParam := false

	if typeParam, ok := rangeType.(*types.TypeParam); ok {
		rangeType = v.getConstraintType(typeParam)
		rangeOverStringTypeParam = typeParamIsByteSeqString(typeParam)
	}

	var isSlice, isArray, isMap, isChan, isStr, untypedStr, isInt, untypedInt bool
	var intBasic *types.Basic
	yieldFunc := -1

	// Slice type is expected to be most common, so this is checked first
	_, isSlice = rangeType.(*types.Slice)

	if !isSlice {
		_, isArray = rangeType.(*types.Array)
	}

	if !isSlice && !isArray {
		_, isMap = rangeType.(*types.Map)

		if !isMap {
			_, isChan = rangeType.(*types.Chan)
		}

		if !isMap && !isChan {
			yieldFunc = isYieldFunc(rangeType)
		}

		if !isMap && !isChan && yieldFunc == -1 {
			if basicType, ok := rangeType.(*types.Basic); ok {
				kind := basicType.Kind()

				// Go's range-over-integer (Go 1.22) accepts ANY integer type, not just `int`
				// — `for range atyp.Len` over a uintptr is legal, and internal/abi's
				// buildArrayCloneSeq (unique/clone.go) is the corpus site that proved it.
				// Recognizing only types.Int made every other integer kind fall through to the
				// "unexpected 'ast.RangeStmt' expression" arm below, which emits the whole
				// statement as a COMMENT — the loop silently vanished from the conversion.
				isInt = basicType.Info()&types.IsInteger != 0
				untypedInt = kind == types.UntypedInt

				if isInt {
					intBasic = basicType
				} else {
					isStr = kind == types.String || kind == types.UntypedString
					untypedStr = kind == types.UntypedString
				}
			}
		}
	}

	// A range over a type no arm above converts fails the file rather than emitting the loop as a comment: the visit's
	// recover reports it as GO2CS2008 and the run exits non-zero (droppedFiles.go). A warning and a commented-out loop
	// let the run exit 0 over a program that silently lost the loop. An operand that did not type-check is the one
	// exception: a package with type errors converts best-effort, its errors already reported (GO2CS1003), and the
	// invalid operand's loop stays a comment (untypedOperands.go).
	if !isSlice && !isArray && !isMap && !isChan && yieldFunc == -1 && !isInt && !isStr {
		if basic, ok := rangeType.(*types.Basic); ok && basic.Kind() == types.Invalid {
			rangeVal := v.getPrintedNode(rangeStmt)
			v.showWarning("@visitRangeStmt - range over an operand that did not type-check: %s", rangeVal)
			v.writeOutput("/* %s */", rangeVal)
			return
		}

		panic(fmt.Sprintf("@visitRangeStmt - unexpected 'ast.RangeStmt' expression at %s, ranging over %s: %s",
			v.fset.Position(rangeStmt.Pos()), rangeType, v.getPrintedNode(rangeStmt.X)))
	}

	var valExpr, valType, keyExpr, keyType string
	var assignVars bool

	// key/value in a slice or array: index/value
	// key/value in a map: key/value
	// key/value in a string: index/rune
	// channel: element only
	// int: value only
	// func(func() bool): yield only
	// func(func(V) bool): yield with value
	// func(func(K, V) bool): yield with key/value

	context := DefaultBlockStmtContext()
	context.format.useNewLine = false

	if rangeStmt.Key != nil {
		keyExpr = v.convExpr(rangeStmt.Key, writtenTargetContexts(rangeStmt.Key))
		assignVars = rangeStmt.Tok == token.ASSIGN || v.sharedVarRanges[rangeStmt]
	}

	if keyExpr == "" {
		keyExpr = "_"
	}

	if rangeStmt.Value != nil {
		valExpr = v.convExpr(rangeStmt.Value, writtenTargetContexts(rangeStmt.Value))
	}

	// A range ASSIGNMENT into a pointer parameter repoints it (`for _, n = range n.kids`), so it
	// writes the box and re-aliases the value var, as visitAssignStmt does for `n = …`.
	var rangeReAliases []string

	if rangeStmt.Tok == token.ASSIGN {
		var reAlias string

		if rangeStmt.Key != nil {
			if keyExpr, reAlias = v.rangeAssignPointerTarget(rangeStmt.Key, keyExpr); reAlias != "" {
				rangeReAliases = append(rangeReAliases, reAlias)
			}
		}

		if rangeStmt.Value != nil {
			if valExpr, reAlias = v.rangeAssignPointerTarget(rangeStmt.Value, valExpr); reAlias != "" {
				rangeReAliases = append(rangeReAliases, reAlias)
			}
		}
	}

	if valExpr == "" && !(isChan || isInt || yieldFunc == 0 || yieldFunc == 1) {
		valExpr = "_"
	}

	// A heap-boxed range variable (its address is taken, `for i := range s { p := &i }`) must be
	// boxed PER ITERATION (Go 1.22 per-iteration variable semantics: a stored `&i` must point to a
	// DISTINCT box each pass). Its heap decl is therefore deferred into the loop body and the foreach
	// iterates a temp var that is copied into the fresh box, rather than declaring the box once
	// before the loop (which would also clash with the foreach's own re-declaration of the same
	// name: CS0136). Captured here, emitted by each arm.
	//
	// Every arm defers. The range-over-FUNC arm was once excluded by an arm test rather than by any
	// property of the range: its yielded variable is per-iteration in Go exactly as a slice index
	// is, and its foreach declares the name itself, so the before-the-loop decl produced BOTH a
	// `ref var now = ref heap(new time.Time(), out var Ꮡnow);` and a `foreach (var now in
	// range(seq))` in one scope — CS0136, internal/synctest's `for now := range seq` inside a
	// goroutine. The string, chan and int arms were the same shape again: os's `for o := range
	// write` and `for linkKind := range testFileMax` met CS0136, and where the body iterated a temp
	// instead (an address-taken variable), ONE box served every pass, so each stored `&i` aliased
	// the final iteration's value.
	var keyHeapDecl, valHeapDecl string

	// If defining new variables, perform escape analysis on the key and value expressions
	if !assignVars {
		if keyExpr != "_" {
			// Get ident for key expression and check for heap allocation
			if ident, ok := rangeStmt.Key.(*ast.Ident); ok {
				keyHeapDecl = v.convertToHeapTypeDecl(ident, true)

				if keyHeapDecl == "" && !v.options.preferVarDecl {
					keyType = v.getCSharpTypeName(v.getExprType(rangeStmt.Key)) + " "
				}
			}
		}

		if len(valExpr) > 0 && valExpr != "_" {
			// Get ident for value expression and check for heap allocation
			if ident, ok := rangeStmt.Value.(*ast.Ident); ok {
				valHeapDecl = v.convertToHeapTypeDecl(ident, true)

				if valHeapDecl == "" && !v.options.preferVarDecl {
					valType = v.getCSharpTypeName(v.getExprType(rangeStmt.Value)) + " "
				}
			}
		}
	}

	var varInit string

	if v.options.preferVarDecl && !(keyExpr == "_" && (len(valExpr) == 0 || valExpr == "_")) {
		varInit = "var "
	}

	// A slice/array/map range VALUE of ARRAY type — and a map range KEY of ARRAY type — is a
	// fresh per-iteration COPY in Go, but the emitted foreach tuple element is a struct over a
	// shared T[] backing store, so writes through the variable would reach the container's
	// elements (and later container writes would show through the variable). Route such a
	// variable through the same iterate-a-temp mechanism as a reassigned var, appending the
	// strongly-typed `.Clone()` when it is copied into the variable. A channel range is
	// excluded: the SEND site clones (see visitSendStmt), and a buffered element is received
	// exactly once, so the received struct copy is already unaliased. A range over a function that stays
	// on a coroutine is not: the loop variable is a parameter of the body Go calls, which gets a copy, and
	// the iterator may yield one variable again and again.
	arrayCloneArm := isSlice || isArray || isMap || yieldFunc > 0
	keyIsArrayValue := arrayCloneArm && rangeStmt.Key != nil && keyExpr != "_" && typeMayNeedValueClone(v.rangedCopyType(rangeStmt, rangeStmt.Key)) && !v.genericBindUnobservable(rangeStmt.Key, rangeStmt.Body.Lbrace)
	valIsArrayValue := arrayCloneArm && rangeStmt.Value != nil && len(valExpr) > 0 && valExpr != "_" && typeMayNeedValueClone(v.rangedCopyType(rangeStmt, rangeStmt.Value)) && !v.genericBindUnobservable(rangeStmt.Value, rangeStmt.Body.Lbrace)

	keyCloneSuffix, valCloneSuffix := "", ""

	if keyIsArrayValue {
		keyCloneSuffix = valueCloneSuffix(v.rangedCopyType(rangeStmt, rangeStmt.Key))
	}

	if valIsArrayValue {
		valCloneSuffix = valueCloneSuffix(v.rangedCopyType(rangeStmt, rangeStmt.Value))
	}

	// Go evaluates the range EXPRESSION once before the loop, so ranging an array VALUE iterates a
	// COPY: a write to the container inside the body is invisible to every later iteration. The
	// emitted `array<T>` (and the generated named-array wrapper) is a struct over a shared T[]
	// backing, so the plain operand aliases the container and the loop reads the writes — the same
	// aliasing every other Go by-value array transfer answers with a copy, and the range expression
	// is simply the copy site nobody had emitted yet.
	//
	// The copy is RangeSnapshotMethod, not the `.Clone()` the other transfer sites take: a snapshot
	// cannot outlive its loop, which makes it Go's inline stack copy — zero mallocs, zero TotalAlloc
	// — and golib's counter mirrors runtime.MemStats.Mallocs, so charging it would disagree with Go
	// wherever an allocation assertion surrounds such a loop. See appendRangeSnapshot.
	//
	// Scoped exactly as gc's own rule is (cmd/compile/internal/walk/order.go's rangeStmt): the copy
	// is taken only when a VALUE iteration variable is present and not blank — with at most one
	// iteration variable and a constant length, Go does not evaluate the range expression at all, so
	// `for i := range a` reads the LIVE array through the index and must stay uncopied. Ranging a
	// POINTER to an array shares the pointee in Go too, and a slice's copy is its header, which the
	// struct assignment already is. exprReadsValueNeedingClone narrows the rest: only a read out of
	// EXISTING storage (ident, selector, index, deref) can alias — a composite literal, call result
	// or conversion is freshly constructed and reachable by no other name.
	snapshotted := false

	if isArray && !rangedThroughPointer && rangeStmt.Value != nil && len(valExpr) > 0 && valExpr != "_" && v.exprReadsValueNeedingClone(rangeStmt.X) {
		if typeIsTypeParam(v.getExprType(rangeStmt.X)) {
			// A type parameter's value has no snapshot method; it takes golib's ΔCopy, and none when the loop cannot
			// write it (genericRangeUnobservable).
			if !v.genericRangeUnobservable(rangeStmt) {
				rangeExpr = appendValueCopy(rangeExpr)
			}
		} else {
			rangeExpr = appendRangeSnapshot(rangeExpr)
		}

		snapshotted = true
	}

	// A slice's or array's foreach enumerator yields its VALUES, as a C# collection does, so Go's
	// (index, value) pair loop ranges golib's range(x): `foreach (var (i, v) in range(s))`, read as
	// Go's `range s`. A map's enumerator already yields its (key, value) pairs and stays bare. A
	// NAMED slice type names its element type, `range<Word>(x)`: inference cannot see through the
	// wrapper's conversion to slice<T>, and the interface overload it would bind instead boxes the
	// wrapper on every loop entry where the slice<T> overload allocates nothing. A named ARRAY type
	// keeps the plain spelling: its conversion to array<T> is a COPY, and a range through a pointer
	// to it must share the array, so it takes the interface overload, one box per loop; its value
	// ranges take the snapshot above, whose own range overload allocates nothing.
	pairExpr := rangeExpr + ptrDeref

	if (isSlice || isArray) && !rangeWindowIsElements {
		var typeArg string

		if sliceType, ok := rangeType.(*types.Slice); ok && rangeIsNamedType && !snapshotted {
			typeArg = fmt.Sprintf("<%s>", v.getCSharpTypeName(sliceType.Elem()))
		}

		pairExpr = fmt.Sprintf("range%s(%s)", typeArg, pairExpr)
	}

	// A newly-DEFINED range var that is reassigned in the body — or that receives a pointer-
	// receiver ([GoRecv] `this ref`) method call, or holds an ARRAY value (the by-value copy
	// above) — must become a mutable local: a C# foreach iteration variable is read-only
	// (CS1656) and cannot bind ref (CS1657). The string and slice/array/map emissions iterate
	// a temp and declare the var from it in the body (`foreach (var (_, rᴛ1) in s) { var r =
	// rᴛ1; … }`).
	keyNeedsCopy := !assignVars && (v.rangeVarNeedsMutableCopy(rangeStmt.Key, rangeStmt.Body) || keyIsArrayValue)
	valNeedsCopy := !assignVars && (v.rangeVarNeedsMutableCopy(rangeStmt.Value, rangeStmt.Body) || valIsArrayValue)

	// A blank iteration variable in a SCALAR foreach position (chan / int / single-value yield
	// ranges) must not be emitted as `_`: there C# declares a genuine read-only variable NAMED
	// `_` — not a discard — which shadows the discard idiom for the whole body, so a Go blank
	// assignment inside (`for range b.N { _ = Size(x) }`, encoding/binary's BenchmarkSize) becomes
	// an illegal write to the iteration variable (CS1656). Tuple positions keep `_` (a
	// deconstruction `_` IS a C# discard); scalar positions get a marked temp instead.
	scalarKeyExpr := keyExpr

	if keyExpr == "_" && (isChan || isInt || yieldFunc == 0 || yieldFunc == 1) {
		scalarKeyExpr = v.getTempVarName("_")
	}

	// The scalar foreach positions (chan and int ranges) take the same iterate-a-temp escape for a
	// variable the body WRITES (`for i := range n { i++ }`): a foreach iteration variable is
	// read-only (CS1656). Returns the name the foreach declares. No trailing blank line follows the
	// copy, which is not in the Go source.
	scalarIterExpr := func() string {
		// `for x = range ch` (and `for i = range n`) assigns an existing variable, as does a range
		// whose variable was declared before the loop (loopVarVersion.go): iterate a temp and copy it
		// in. A foreach that declared the variable's own name would redeclare it (CS0136).
		if assignVars && keyExpr != "_" {
			iterExpr := v.getTempVarName("i")

			if !v.options.preferVarDecl {
				keyType = v.getCSharpTypeName(v.getExprType(rangeStmt.Key)) + " "
			}

			context.innerPrefix = v.rangeAssignVar(rangeStmt, rangeStmt.Key, keyExpr, iterExpr, "")

			return iterExpr
		}

		// A heap-boxed variable takes the per-iteration box the yield-func arm emits: iterate a
		// temp, and open the body with a fresh box and the copy into it.
		if keyHeapDecl != "" {
			iterExpr := v.getTempVarName("i")

			if !v.options.preferVarDecl {
				keyType = v.getCSharpTypeName(v.getExprType(rangeStmt.Key)) + " "
			}

			bodyIndent := v.indent(v.indentLevel + 1)
			context.innerPrefix = fmt.Sprintf("%s%s%s%s", v.newline, bodyIndent, rangeBoxSeed(keyHeapDecl, keyExpr, iterExpr, v.newline+bodyIndent), v.newline)

			return iterExpr
		}

		if !keyNeedsCopy {
			return scalarKeyExpr
		}

		iterExpr := v.getTempVarName("i")
		decl := "var "

		if !v.options.preferVarDecl {
			keyType = v.getCSharpTypeName(v.getExprType(rangeStmt.Key)) + " "
			decl = ""
		}

		context.innerPrefix = fmt.Sprintf("%s%s%s%s = %s;", v.newline, v.indent(v.indentLevel+1), decl, keyExpr, iterExpr)

		return iterExpr
	}

	if isStr {
		// A plain-mode literal already renders the cached cast (packageCastLits, seat #51).
		if lit, isLit := rangeStmt.X.(*ast.BasicLit); untypedStr && !(isLit && isCastStringLiteral(lit)) {
			rangeExpr = fmt.Sprintf("(@string)%s", rangeExpr)
		}

		// A `~string` type parameter ranges as the string it is, by rune (its core type is string). Its
		// constraint, IByteSeq<T, byte>, enumerates nothing, so the loop reads it as its @string (golib's
		// ToGoString, which returns the @string a string argument already is, with no copy).
		if rangeOverStringTypeParam {
			rangeExpr = fmt.Sprintf("%s.ToGoString()", rangeExpr)
		}

		if assignVars || keyNeedsCopy || valNeedsCopy || keyHeapDecl != "" || valHeapDecl != "" {
			// `assignVars` copies into pre-existing vars (`r = rᴛ1;`); a reassigned DEFINE var is
			// declared from the temp (`var r = rᴛ1;`); a heap-boxed one is copied into its fresh
			// per-iteration box.
			var innerPrefix, tempKeyExpr, tempValExpr string
			bodyIndent := v.indent(v.indentLevel + 1)

			if keyExpr == "_" || (!assignVars && !keyNeedsCopy && keyHeapDecl == "") {
				tempKeyExpr = keyExpr
			} else if keyHeapDecl != "" {
				tempKeyExpr = v.getTempVarName("i")

				if !v.options.preferVarDecl {
					keyType = v.getCSharpTypeName(v.getExprType(rangeStmt.Key)) + " "
				}

				innerPrefix += fmt.Sprintf("%s%s%s", v.newline, bodyIndent, rangeBoxSeed(keyHeapDecl, keyExpr, tempKeyExpr, v.newline+bodyIndent))
			} else {
				tempKeyExpr = v.getTempVarName("i")
				decl := ""

				if !v.options.preferVarDecl {
					keyType = v.getCSharpTypeName(v.getExprType(rangeStmt.Key)) + " "
				} else if !assignVars {
					decl = "var "
				}

				innerPrefix += fmt.Sprintf("%s%s%s%s = %s;", v.newline, v.indent(v.indentLevel+1), decl, keyExpr, tempKeyExpr)
			}

			if valExpr == "_" || (!assignVars && !valNeedsCopy && valHeapDecl == "") {
				tempValExpr = valExpr
			} else if valHeapDecl != "" {
				tempValExpr = v.getTempVarName("r")

				if !v.options.preferVarDecl {
					valType = v.getCSharpTypeName(v.getExprType(rangeStmt.Value)) + " "
				}

				innerPrefix += fmt.Sprintf("%s%s%s", v.newline, bodyIndent, rangeBoxSeed(valHeapDecl, valExpr, tempValExpr, v.newline+bodyIndent))
			} else {
				tempValExpr = v.getTempVarName("r")
				decl := ""

				if !v.options.preferVarDecl {
					valType = v.getCSharpTypeName(v.getExprType(rangeStmt.Value)) + " "
				} else if !assignVars {
					decl = "var "
				}

				innerPrefix = v.rangePairStores(rangeStmt, innerPrefix, fmt.Sprintf("%s%s%s%s = %s;", v.newline, v.indent(v.indentLevel+1), decl, valExpr, tempValExpr))
			}

			v.writeOutput("foreach (%s(%s%s, %s%s) in %s%s)", varInit, keyType, tempKeyExpr, valType, tempValExpr, rangeExpr, ptrDeref)

			if innerPrefix != "" {
				context.innerPrefix = innerPrefix + v.newline
			}
		} else {
			v.writeOutput("foreach (%s(%s%s, %s%s) in %s%s)", varInit, keyType, keyExpr, valType, valExpr, rangeExpr, ptrDeref)
		}
	} else if isChan {
		if v.options.preferVarDecl {
			keyType = "var "
		}

		// A TYPE PARAMETER with a channel core (`[C ~chan E]`) is constrained to IChannel<E>, which enumerates as the
		// non-generic IEnumerable: name the element type, so foreach casts each value to it as Go types the variable.
		if tp, ok := types.Unalias(v.getType(rangeStmt.X, false)).(*types.TypeParam); ok {
			if core := typeParamChanCore(tp); core != nil {
				keyType = convertToCSTypeName(v.getAliasQualifiedTypeName(core.Elem(), false)) + " "
			}
		}

		iterExpr := scalarIterExpr()
		v.writeOutput("foreach (%s%s in %s%s)", keyType, iterExpr, rangeExpr, ptrDeref)
	} else if isInt {
		// A non-`int` integer width binds golib's GENERIC range<T>, since Go gives the iteration
		// variable the range operand's OWN type. T is named EXPLICITLY rather than inferred: Go's
		// `rune` and C#'s `int` are the same CLR type, so inference could not tell
		// `for i := range r` (yields rune) from `for i := range 3` (yields Go's int), and a NAMED
		// integer type (a converted `[GoType("num:…")]` struct) satisfies no generic-math interface
		// at all, so its operand is also cast down to the underlying width. `int` itself keeps the
		// bare `range(expr)` form — the overwhelmingly common case, emitted byte-identically.
		rangeTypeArg := ""

		if untypedInt {
			rangeExpr = fmt.Sprintf("@int(%s%s)", rangeExpr, ptrDeref)
			ptrDeref = ""
		} else if intBasic != nil && intBasic.Kind() != types.Int && rangeIsNamedType && rangeNamedType != nil {
			// A NAMED integer type is its OWN type argument, and the operand is passed through
			// unchanged. Go's rule is that the loop variable has the range operand's type, so
			// `for days := range absDays(1e6)` gives `days` the type `absDays` — and every method
			// on it must bind. Casting the operand down to the underlying width instead made the
			// variable a bare `ulong`: time's abs_test.go called `.split()`, `.date()` and
			// `.yearYday()` on it and every one failed CS1929, with three CS8130 deconstructions
			// downstream (six errors, one root).
			//
			// ⚠ THE CONSTRAINT ADMITS THIS, and that is measured rather than hoped. range<T>'s
			// bound is `struct, IComparisonOperators<T, T, bool>, IIncrementOperators<T>` — the
			// OPERATOR PAIR the loop body actually uses, narrowed to that on purpose so golib's
			// hand-written `uintptr` could bind (builtin.cs's own remark says so). A converted
			// `[GoType("num:…")]` type declares both, plus the rest of the arithmetic set, from
			// InheritedTypeTemplate — the comparison interface is gated only for `complex`, which
			// Go cannot range over. `default(T)` is the zero of a Go named integer exactly as it
			// is of the underlying, so the loop's start value is unchanged.
			//
			// The emission also READS like the Go, which is the tie-breaker the ruling named: the
			// alternative — declaring the loop variable as the named type over a widened range and
			// letting foreach's explicit conversion close the gap — spells two conversions where
			// Go spells none.
			// ⚠ SCOPE: this arm sits INSIDE the non-`int` width test, and deliberately. A named type
			// whose underlying is `int` already emits the BARE `range(expr)` form, where C#'s own
			// inference binds T to the named type and the variable is correctly typed — so it is
			// right today and naming the type argument there would move corpus bytes for nothing.
			// The defect is confined to the widths that spell the argument out.
			rangeTypeArg = fmt.Sprintf("<%s>", v.getCSharpTypeName(rangeNamedType))
		} else if intBasic != nil && intBasic.Kind() != types.Int {
			rangeTypeArg = fmt.Sprintf("<%s>", v.getCSharpTypeName(types.Default(intBasic)))
		}

		if v.options.preferVarDecl {
			keyType = "var "
		}

		iterExpr := scalarIterExpr()
		v.writeOutput("foreach (%s%s in range%s(%s%s))", keyType, iterExpr, rangeTypeArg, rangeExpr, ptrDeref)
	} else if yieldFunc > -1 {
		// A NAMED func type renders as a C# DELEGATE; golib's range() overloads take
		// Action<Func<…>>, and a distinct delegate type has no conversion — but its method
		// GROUP does: `range(seq.Invoke)`.
		invokeSuffix := ""
		rangeTypeArgs := ""

		if rangeIsNamedType {
			invokeSuffix = ".Invoke"
		}

		if rangeIsNamedType || v.exprIsMethodGroup(rangeStmt.X) {
			// C# cannot infer T from a method group's PARAMETERS: `range<nint>(countdown(5).Invoke)`, `range<nint>(seq)`.
			if sig, ok := rangeType.(*types.Signature); ok && sig.Params().Len() == 1 {
				if yieldSig, ok := sig.Params().At(0).Type().Underlying().(*types.Signature); ok && yieldSig.Params().Len() > 0 {
					var elems []string

					for i := range yieldSig.Params().Len() {
						elems = append(elems, v.getCSharpTypeName(yieldSig.Params().At(i).Type()))
					}

					rangeTypeArgs = fmt.Sprintf("<%s>", strings.Join(elems, ", "))
				}
			}
		}

		// A call of an iterator written as a C# iterator is ranged as it stands, as Go writes it (pullIterator.go).
		open := "try { "
		var sequence string

		if isPullLoop(rangeStmt) {
			open = ""
			sequence = rangeExpr + ptrDeref
		} else {
			// The iterator must meet a panic in the body as Go's does, and a break as a break: golib's RangeFuncLoop.
			loopName := v.getTempVarName("loop")
			v.writeOutput("var %s = new golib.RangeFuncLoop();%s", loopName, v.newline)
			sequence = fmt.Sprintf("range%s(%s%s%s, %s)", rangeTypeArgs, rangeExpr, ptrDeref, invokeSuffix, loopName)
			defer func() {
				v.outputBuilder.WriteString(fmt.Sprintf(" } catch (Exception ᒐe) when (%s.Unwinds(ᒐe)) { throw; }", loopName))
			}()
		}

		if yieldFunc == 0 {
			if v.options.preferVarDecl {
				keyType = "var "
			}

			v.writeOutput("%sforeach (object %s in %s)", open, scalarKeyExpr, sequence)
		} else if yieldFunc == 1 {
			if v.options.preferVarDecl {
				keyType = "var "
			}

			// A heap-boxed yielded variable takes the same per-iteration box the slice/array/map
			// arm emits (see deferRangeVarBox): the foreach iterates a temp and the body opens
			// with the fresh box and the copy into it. Declaring the box at the loop's own scope
			// instead put two declarations of the name in one scope — CS0136.
			iterExpr := scalarKeyExpr

			if keyHeapDecl != "" {
				iterExpr = v.getTempVarName("i")

				if !v.options.preferVarDecl {
					keyType = v.getCSharpTypeName(v.getExprType(rangeStmt.Key)) + " "
				}

				bodyIndent := v.indent(v.indentLevel + 1)
				context.innerPrefix = fmt.Sprintf("%s%s%s%s", v.newline, bodyIndent, rangeBoxSeed(keyHeapDecl, keyExpr, iterExpr+keyCloneSuffix, v.newline+bodyIndent), v.newline)
			} else if keyNeedsCopy || assignVars && keyExpr != "_" {
				// A yielded variable the body WRITES (go/build/constraint's `lit = lit[len("!"):]`)
				// takes the iterate-a-temp escape the slice/array/map arm applies: a foreach
				// iteration variable is read-only (CS1656). No trailing newline: the copy is not in
				// the Go source, so a blank line after it would be one the comment census counts as
				// unexplained.
				iterExpr = v.getTempVarName("i")
				decl := "var "

				if !v.options.preferVarDecl {
					keyType = v.getCSharpTypeName(v.getExprType(rangeStmt.Key)) + " "
					decl = ""
				}

				bodyIndent := v.indent(v.indentLevel + 1)
				context.innerPrefix = v.yieldedVarCopy(rangeStmt, assignVars, rangeStmt.Key, bodyIndent+decl, keyExpr, iterExpr, keyCloneSuffix)
			}

			v.writeOutput("%sforeach (%s%s in %s)", open, keyType, iterExpr, sequence)
		} else {
			// The two-value twin of the arm above; either yielded variable may be boxed.
			kExpr, vExpr := keyExpr, valExpr
			var innerPrefix string
			bodyIndent := v.indent(v.indentLevel + 1)

			if keyHeapDecl != "" {
				kExpr = v.getTempVarName("i")
				innerPrefix += fmt.Sprintf("%s%s%s", v.newline, bodyIndent, rangeBoxSeed(keyHeapDecl, keyExpr, kExpr+keyCloneSuffix, v.newline+bodyIndent))
			} else if keyNeedsCopy || assignVars && keyExpr != "_" {
				// A written yielded variable iterates a temp, as in the single-value arm.
				kExpr = v.getTempVarName("i")
				decl := "var "

				if !v.options.preferVarDecl {
					keyType = v.getCSharpTypeName(v.getExprType(rangeStmt.Key)) + " "
					decl = ""
				}

				innerPrefix += v.yieldedVarCopy(rangeStmt, assignVars, rangeStmt.Key, bodyIndent+decl, keyExpr, kExpr, keyCloneSuffix)
			}

			if valHeapDecl != "" {
				vExpr = v.getTempVarName("v")
				innerPrefix += fmt.Sprintf("%s%s%s", v.newline, bodyIndent, rangeBoxSeed(valHeapDecl, valExpr, vExpr+valCloneSuffix, v.newline+bodyIndent))
			} else if valNeedsCopy || assignVars && valExpr != "_" {
				vExpr = v.getTempVarName("v")
				decl := "var "

				if !v.options.preferVarDecl {
					valType = v.getCSharpTypeName(v.getExprType(rangeStmt.Value)) + " "
					decl = ""
				}

				innerPrefix += v.yieldedVarCopy(rangeStmt, assignVars, rangeStmt.Value, bodyIndent+decl, valExpr, vExpr, valCloneSuffix)
			}

			// The blank line after the prologue stays only where a box opened it; a bare copy
			// takes none, as in the single-value arm.
			if keyHeapDecl != "" || valHeapDecl != "" {
				context.innerPrefix = innerPrefix + v.newline
			} else if innerPrefix != "" {
				context.innerPrefix = innerPrefix
			}

			v.writeOutput("%sforeach (%s(%s%s, %s%s) in %s)", open, varInit, keyType, kExpr, valType, vExpr, sequence)
		}
	} else if (isSlice || isArray) && valExpr == "_" {
		// INDEX-ONLY: `for i := range x`, `for i, _ := range x` and `for range x` over a slice, an array or a pointer
		// to an array read no element in Go, so they range the length, `foreach (var i in range(len(x)))` -- Go 1.22's
		// `for i := range len(x)` -- which reads the length once and never an element. The (index, value) enumerator
		// the other arm binds reads every element even with the value discarded, into a stack temp:
		// crypto/internal/fips140cache's TestCache waited forever for an element that temp kept reachable. A pointer operand is passed as the pointer, with its
		// type's length (golib's range(ж<TArray>, nint)), so no `.Value` is spelled and a nil one ranges as Go's does.
		iterExpr := keyExpr
		decl := keyType

		if v.options.preferVarDecl {
			decl = "var "
		}

		switch {
		case keyExpr == "_":
			// A scalar foreach position cannot be `_` (see scalarKeyExpr).
			iterExpr = v.getTempVarName("_")

			if !v.options.preferVarDecl {
				decl = "nint "
			}
		case assignVars:
			// `for i = range x` assigns an existing variable: iterate a temp and copy it in.
			iterExpr = v.getTempVarName("i")

			if !v.options.preferVarDecl {
				decl = "nint "
			}

			context.innerPrefix = v.rangeAssignVar(rangeStmt, rangeStmt.Key, keyExpr, iterExpr, "")
		default:
			iterExpr = scalarIterExpr()

			if !v.options.preferVarDecl {
				decl = keyType
			}
		}

		// A pointer to an array ranges its type's length, N, passed beside the pointer: `range(p, 3)`. Go's length of a
		// `*[N]T` is the constant N, and an index-only range never dereferences the pointer, so a NIL one ranges N times;
		// golib's array keeps its length in the value, so only the converter knows N. The pointer is still evaluated once,
		// as Go evaluates a range operand holding a call. A pointer PARAMETER is already the dereferenced value -- its
		// ref-lowered form or its DerefOrNull entry alias -- and a pointer RECEIVER is the value it addresses too
		// (`this ref T b`), so either would range a REF, which is null for a nil pointer and faults where Go ranges N
		// times. Neither needs evaluating: with at most one iteration variable and a constant length, Go does not
		// evaluate the range operand at all. So each ranges the count itself, `range(N)` (runtime's pageBits.setAll,
		// image/jpeg's differ), and the box overload, which cannot bind a ref (CS0411), is never asked to.
		derefdValue := false

		if ident, ok := rangeStmt.X.(*ast.Ident); ok {
			derefdValue = v.isDerefdPointerReceiverIdent(ident) || v.identIsParameter(ident)
		}

		arrayType, isArrayPointee := rangeType.Underlying().(*types.Array)
		pointerType := v.info.TypeOf(rangeStmt.X)
		_, pointerIsCore := v.unerasedCorePointerType(pointerType)

		unevaluatedLength, isUnevaluated := int64(0), false

		if !rangedThroughPointer && rangeStmt.Value == nil {
			unevaluatedLength, isUnevaluated = v.unevaluatedArrayLength(rangeStmt.X)
		}

		switch {
		case isUnevaluated:
			// `for i := range h.a` through a pointer that may be nil: Go does not evaluate h.a (arrayLengthFold.go).
			v.writeOutput("foreach (%s%s in range(%s%s))", decl, iterExpr, v.goTextComment(rangeStmt.X), csNintLiteral(unevaluatedLength))
		case isArrayPointee && rangedThroughPointer && derefdValue:
			v.writeOutput("foreach (%s%s in range(%s%d))", decl, iterExpr, v.goTextComment(rangeStmt.X), arrayType.Len())
		case isArrayPointee && v.isInlineArrayExpr(rangeStmt.X) && !v.exprHasCallOrReceive(rangeStmt.X):
			// An inline array (a go.arrays member, inlineArrayEmission.go) ranges its constant length: golib's len
			// cannot see the family, and Go does not evaluate this operand.
			v.writeOutput("foreach (%s%s in range(%s%d))", decl, iterExpr, v.goTextComment(rangeStmt.X), arrayType.Len())
		case isArrayPointee && !rangedThroughPointer && v.arrayPointerConversionIsUnevaluated(rangeStmt.X):
			// `for i := range *(*A)(p)`: the type's length, and no memory (arrayPointerElementDoor.go).
			v.writeOutput("foreach (%s%s in range(%s%d))", decl, iterExpr, v.goTextComment(rangeStmt.X), arrayType.Len())
		case isArrayPointee && !rangedThroughPointer && v.nativeFieldArrayViewDerefIsUnevaluated(rangeStmt.X):
			// `for i := range *p`, p a field view: the same (nativeFieldArrayView.go).
			v.writeOutput("foreach (%s%s in range(%s%d))", decl, iterExpr, v.goTextComment(rangeStmt.X), arrayType.Len())
		case isArrayPointee && rangedThroughPointer && (isNamedPointerType(pointerType) || pointerIsCore):
			// `type P *[4]int`: P is a wrapper over the box, and a type parameter with one core pointer holds one, so neither
			// can infer the box overload's type argument (CS0411). Go evaluates the operand for a call or a receive in it only.
			if !v.exprHasCallOrReceive(rangeStmt.X) {
				v.writeOutput("foreach (%s%s in range(%s%d))", decl, iterExpr, v.goTextComment(rangeStmt.X), arrayType.Len())
			} else if pointerIsCore {
				v.writeOutput("foreach (%s%s in range(%s, %d))", decl, iterExpr, corePointerBox(rangeExpr), arrayType.Len())
			} else {
				v.writeOutput("foreach (%s%s in range<%s>(%s, %d))", decl, iterExpr, v.getCSharpTypeName(pointerType.Underlying().(*types.Pointer).Elem()), rangeExpr, arrayType.Len())
			}
		case isArrayPointee && rangedThroughPointer && ptrDeref != "":
			v.writeOutput("foreach (%s%s in range(%s, %d))", decl, iterExpr, rangeExpr, arrayType.Len())
		default:
			v.writeOutput("foreach (%s%s in range(%s(%s)))", decl, iterExpr, v.golibCall("len"), rangeExpr)
		}
	} else {
		// Handle slice, array, and map types
		if assignVars {
			var innerPrefix, tempKeyExpr, tempValExpr string

			if keyExpr == "_" {
				tempKeyExpr = "_"
			} else {
				var keyName string

				if isMap {
					keyName = "k"
				} else {
					keyName = "i"
				}

				tempKeyExpr = v.getTempVarName(keyName)

				if !v.options.preferVarDecl {
					keyType = v.getCSharpTypeName(v.getExprType(rangeStmt.Key)) + " "
				}

				innerPrefix += v.rangeAssignVar(rangeStmt, rangeStmt.Key, keyExpr, tempKeyExpr, keyCloneSuffix)
			}

			if valExpr == "_" {
				tempValExpr = "_"
			} else {
				tempValExpr = v.getTempVarName("v")

				if !v.options.preferVarDecl {
					valType = v.getCSharpTypeName(v.getExprType(rangeStmt.Value)) + " "
				}

				innerPrefix = v.rangePairStores(rangeStmt, innerPrefix, v.rangeAssignVar(rangeStmt, rangeStmt.Value, valExpr, tempValExpr, valCloneSuffix))
			}

			v.writeOutput("foreach (%s(%s%s, %s%s) in %s)", varInit, keyType, tempKeyExpr, valType, tempValExpr, pairExpr)

			if innerPrefix != "" {
				context.innerPrefix = innerPrefix + v.newline
			}
		} else if keyHeapDecl != "" || valHeapDecl != "" {
			// A heap-boxed range var: iterate a temp and, per iteration, allocate a fresh box and
			// copy the temp into it (Go 1.22 per-iteration semantics — a stored `&i` must point to a
			// distinct box each pass). A non-heap-boxed companion var declares directly as before.
			var innerPrefix, kExpr, vExpr string
			bodyIndent := v.indent(v.indentLevel + 1)

			if keyExpr == "_" {
				kExpr = "_"
			} else if keyHeapDecl != "" {
				name := "i"
				if isMap {
					name = "k"
				}
				kExpr = v.getTempVarName(name)
				innerPrefix += fmt.Sprintf("%s%s%s", v.newline, bodyIndent, rangeBoxSeed(keyHeapDecl, keyExpr, kExpr+keyCloneSuffix, v.newline+bodyIndent))
			} else if keyNeedsCopy {
				// The OTHER variable's heap decl routed the loop into this branch; a non-boxed
				// key that still needs a mutable/cloned copy takes the same iterate-a-temp
				// escape the dedicated branch below applies.
				name := "i"
				if isMap {
					name = "k"
				}
				kExpr = v.getTempVarName(name)
				decl := "var "

				if !v.options.preferVarDecl {
					keyType = v.getCSharpTypeName(v.getExprType(rangeStmt.Key)) + " "
					decl = ""
				}

				innerPrefix += fmt.Sprintf("%s%s%s%s = %s%s;", v.newline, bodyIndent, decl, keyExpr, kExpr, keyCloneSuffix)
			} else {
				kExpr = keyExpr
			}

			if valExpr == "_" || valExpr == "" {
				vExpr = "_"
			} else if valHeapDecl != "" {
				vExpr = v.getTempVarName("v")
				innerPrefix += fmt.Sprintf("%s%s%s", v.newline, bodyIndent, rangeBoxSeed(valHeapDecl, valExpr, vExpr+valCloneSuffix, v.newline+bodyIndent))
			} else if valNeedsCopy {
				// Same escape as the key arm above, for the value variable.
				vExpr = v.getTempVarName("v")
				decl := "var "

				if !v.options.preferVarDecl {
					valType = v.getCSharpTypeName(v.getExprType(rangeStmt.Value)) + " "
					decl = ""
				}

				innerPrefix += fmt.Sprintf("%s%s%s%s = %s%s;", v.newline, bodyIndent, decl, valExpr, vExpr, valCloneSuffix)
			} else {
				vExpr = valExpr
			}

			v.writeOutput("foreach (%s(%s%s, %s%s) in %s)", varInit, keyType, kExpr, valType, vExpr, pairExpr)

			if innerPrefix != "" {
				context.innerPrefix = innerPrefix + v.newline
			}
		} else {
			// A newly-DEFINED slice/array/map range var reassigned in the body must become a
			// mutable local: a C# foreach iteration variable is read-only (CS1656 — strconv
			// Atoi's `ch -= '0'`). Iterate a temp and declare the var from it in the body
			// (`foreach (var (_, vᴛ1) in s) { var ch = vᴛ1; … }`) — mirrors the string arm.

			if keyNeedsCopy || valNeedsCopy {
				var innerPrefix, tempKeyExpr, tempValExpr string
				bodyIndent := v.indent(v.indentLevel + 1)

				if keyExpr == "_" || !keyNeedsCopy {
					tempKeyExpr = keyExpr
				} else {
					name := "i"

					if isMap {
						name = "k"
					}

					tempKeyExpr = v.getTempVarName(name)
					decl := "var "

					if !v.options.preferVarDecl {
						keyType = v.getCSharpTypeName(v.getExprType(rangeStmt.Key)) + " "
						decl = ""
					}

					innerPrefix += fmt.Sprintf("%s%s%s%s = %s%s;", v.newline, bodyIndent, decl, keyExpr, tempKeyExpr, keyCloneSuffix)
				}

				if valExpr == "_" || valExpr == "" || !valNeedsCopy {
					tempValExpr = valExpr
				} else {
					tempValExpr = v.getTempVarName("v")
					decl := "var "

					if !v.options.preferVarDecl {
						valType = v.getCSharpTypeName(v.getExprType(rangeStmt.Value)) + " "
						decl = ""
					}

					innerPrefix += fmt.Sprintf("%s%s%s%s = %s%s;", v.newline, bodyIndent, decl, valExpr, tempValExpr, valCloneSuffix)
				}

				v.writeOutput("foreach (%s(%s%s, %s%s) in %s)", varInit, keyType, tempKeyExpr, valType, tempValExpr, pairExpr)

				if innerPrefix != "" {
					context.innerPrefix = innerPrefix + v.newline
				}
			} else {
				v.writeOutput("foreach (%s(%s%s, %s%s) in %s)", varInit, keyType, keyExpr, valType, valExpr, pairExpr)
			}
		}
	}

	// Option to use for loop instead of foreach
	//  else {
	// 	if keyExpr == "_" && !assignVars {
	// 		v.writeOutput("foreach (var %s in %s)", valExpr, rangeExpr)
	// 	} else {
	// 		if assignVars {
	// 			if keyExpr == "_" {
	// 				keyExpr = v.getTempVarName("i")
	// 				v.writeOutput("for (var %s = 0; %s < len(%s); %s++)", keyExpr, keyExpr, rangeExpr, keyExpr)
	// 			} else {
	// 				v.writeOutput("for (%s = 0; %s < len(%s); %s++)", keyExpr, keyExpr, rangeExpr, keyExpr)
	// 			}

	// 			if valExpr != "_" {
	// 				context.innerPrefix = fmt.Sprintf("%s%s%s = %s[%s];%s", v.newline, v.indent(v.indentLevel+1), valExpr, rangeExpr, keyExpr, v.newline)
	// 			}
	// 		} else {
	// 			v.writeOutput("for (var %s = 0; %s < len(%s); %s++)", keyExpr, keyExpr, rangeExpr, keyExpr)

	// 			if valExpr != "_" {
	// 				context.innerPrefix = fmt.Sprintf("%s%svar %s = %s[%s];%s", v.newline, v.indent(v.indentLevel+1), valExpr, rangeExpr, keyExpr, v.newline)
	// 			}
	// 		}
	// 	}
	// }

	// A labeled range loop carries the same `continue_<label>`/`break_<label>` targets a labeled
	// `for` does: a Go `continue L`/`break L` from a nested loop emits `goto continue_L`/`goto break_L`,
	// so the labels must exist — `continue_L:` at the end of the body, `break_L:` after the loop
	// (otherwise CS0159 "no such label"). Mirrors visitForStmt.
	if len(target.label) > 0 {
		context.innerSuffix = fmt.Sprintf("%s%s:;", v.newline, getContinueLabelName(target.label))
		context.outerSuffix = fmt.Sprintf("%s%s:;", v.newline, getBreakLabelName(target.label))
	}

	// The wrapped-continue label slot — a `do { … } while (false)` switch-break wrapper in the
	// body retargets a bare C# `continue`, so such a continue emits `goto` to a label at the end
	// of the foreach body instead; resolved to the label or dropped after the body emits
	// (see prepareLoopContinueTarget, mirrors visitForStmt).
	continueTarget, continueLabelMarker := v.prepareLoopContinueTarget()
	context.innerSuffix += continueLabelMarker

	// Range variables are per-iteration natively (foreach), so no copy-backs — but the entry
	// keeps an unlabeled `continue` in the body bound to the innermost loop's copy-backs (an
	// enclosing transformed for loop's must not leak through; see forClausePerIterVars).
	// The re-alias follows the assignments the arm above wrote into the body's prefix.
	if len(rangeReAliases) > 0 {
		reAliasLine := v.newline + v.indent(v.indentLevel+1) + strings.Join(rangeReAliases, " ")

		if strings.HasSuffix(context.innerPrefix, v.newline) {
			context.innerPrefix = strings.TrimSuffix(context.innerPrefix, v.newline) + reAliasLine + v.newline
		} else {
			context.innerPrefix += reAliasLine
		}
	}

	v.loopCopyBackStack = append(v.loopCopyBackStack, nil)
	v.continueTargetStack = append(v.continueTargetStack, continueTarget)
	v.visitBlockStmt(rangeStmt.Body, context)
	v.continueTargetStack = v.continueTargetStack[:len(v.continueTargetStack)-1]
	v.loopCopyBackStack = v.loopCopyBackStack[:len(v.loopCopyBackStack)-1]
	v.finalizeLoopContinueTarget(continueTarget, continueLabelMarker)
}

func isYieldFunc(t types.Type) int {
	// First check if it's a function type. A NAMED func type — a defined `type Seq
	// func(yield func(V) bool)` or a generic instantiation like iter.Seq[E] — carries the
	// signature as its UNDERLYING (checking the bare *types.Signature missed every named
	// range-over-func, which then bound golib's numeric range overloads — CS1503/CS8130).
	sig, ok := t.Underlying().(*types.Signature)

	if !ok {
		return -1
	}

	// Check if it has exactly one parameter
	params := sig.Params()

	if params.Len() != 1 {
		return -1
	}

	// Get the parameter type which should be a function
	paramType := params.At(0).Type()
	funcType, ok := paramType.(*types.Signature)

	if !ok {
		return -1
	}

	// Check if return type is bool
	results := funcType.Results()

	if results.Len() != 1 || !types.Identical(results.At(0).Type(), types.Typ[types.Bool]) {
		return -1
	}

	// Now check the parameters of the inner function
	innerParams := funcType.Params()

	if innerParams.Len() < 3 {
		return innerParams.Len()
	}

	return -1
}

// rangeAssignVar is one per-iteration store of a `for k, v = range x` loop (the range ASSIGNS existing variables) into
// the variable `rendered` from the iteration temporary. A variable that owns array storage takes the element IN PLACE
// (valueAssignMethod; DESIGN-array-reassign-in-place.md §8 C5), so a slice or a pointer taken from it before the loop
// sees each element, as in Go; any other variable is stored, with the clone suffix the caller computed.
func (v *Visitor) rangeAssignVar(rangeStmt *ast.RangeStmt, goExpr ast.Expr, rendered, temp, cloneSuffix string) string {
	if store, isHeader := v.headerStoreValue(goExpr, rangedType(rangeStmt, goExpr, v.info.TypeOf(rangeStmt.X)), temp); isHeader {
		return v.newline + v.indent(v.indentLevel+1) + store
	}

	if method := v.valueAssignMethodAt(goExpr); method != "" && !v.selectMapElementTarget(goExpr) {
		return fmt.Sprintf("%s%s%s;", v.newline, v.indent(v.indentLevel+1), v.valueAssignCall(method, v.valueAssignTarget(goExpr, v.info.TypeOf(goExpr), rendered), temp))
	}

	// A value stored into an interface is copied first, and the copy converts (rangedFuncValue).
	if v.rangedValueIntoInterface(rangeStmt, goExpr) {
		temp, cloneSuffix = temp+cloneSuffix, ""
	}

	return fmt.Sprintf("%s%s%s = %s%s;%s", v.newline, v.indent(v.indentLevel+1), rendered, v.rangedFuncValue(rangeStmt, goExpr, temp), cloneSuffix, v.headerFieldCommitAfter(goExpr))
}

// rangedFuncValue is the iteration temporary temp as the clause's variable goExpr takes it, the clause's key or its value:
// a func value of another func type converts, as an assignment statement converts it (funcValueForSlot). `for _, w =
// range fs`, fs a []func(string) int and w a defined func type of that signature, was CS0029. A value
// stored into an interface converts too (rangedValueIntoInterface), and so does a struct between two other packages' types.
func (v *Visitor) rangedFuncValue(rangeStmt *ast.RangeStmt, goExpr ast.Expr, temp string) string {
	source := rangedType(rangeStmt, goExpr, v.info.TypeOf(rangeStmt.X))

	if narrowed := v.chanDirNarrowedValue(v.info.TypeOf(goExpr), source, temp); narrowed != "" {
		return narrowed
	}

	if v.rangedValueIntoInterface(rangeStmt, goExpr) {
		return v.spreadResultForParam(v.info.TypeOf(goExpr), source, temp)
	}

	if moved, ok := v.foreignStructMoveCall(v.info.TypeOf(goExpr), source, temp); ok {
		return moved
	}

	return v.funcValueForResult(v.info.TypeOf(goExpr), source, temp)
}

// rangedCopyType is the type whose storage the clause copies into its variable goExpr: the variable's own, and for an
// interface variable the type of the value it takes, since the interface holds a copy (`var v any; for _, v = range s`).
func (v *Visitor) rangedCopyType(rangeStmt *ast.RangeStmt, goExpr ast.Expr) types.Type {
	declared, source := v.getExprType(goExpr), rangedType(rangeStmt, goExpr, v.info.TypeOf(rangeStmt.X))

	if isIface, _ := isInterface(declared); isIface && !typeIsTypeParam(declared) && source != nil {
		return source
	}

	return declared
}

// rangedType is the type of what the range over a value of type ranged gives goExpr, the clause's key or its value.
func rangedType(rangeStmt *ast.RangeStmt, goExpr ast.Expr, ranged types.Type) types.Type {
	key, value := rangeClauseTypes(ranged)

	if goExpr == rangeStmt.Value {
		return value
	}

	return key
}

// rangedValueIntoInterface reports whether the clause's existing variable goExpr is an interface that its iteration value
// converts into: the empty interface, where a nil pointer or func keeps its type (`for _, x = range ps`, with an x of
// type any), or one that takes an adapter.
func (v *Visitor) rangedValueIntoInterface(rangeStmt *ast.RangeStmt, goExpr ast.Expr) bool {
	declared, source := v.info.TypeOf(goExpr), rangedType(rangeStmt, goExpr, v.info.TypeOf(rangeStmt.X))

	if declared == nil || source == nil || types.Identical(declared, source) {
		return false
	}

	if _, isTypeParam := types.Unalias(declared).(*types.TypeParam); isTypeParam {
		return false
	}

	isIface, isEmpty := isInterface(declared)

	return isIface && (isEmpty || v.tupleElementNeedsInterfaceConversion(declared, source))
}

// rangeAssignPointerTarget renders a range ASSIGNMENT target that is a deref-aliased pointer
// parameter or direct-ж receiver as its box (`Ꮡn`), so the iteration repoints the pointer rather
// than writing a `ж<T>` into the value alias (CS0029). It returns the re-alias statement that keeps
// the alias current (`n = ref Ꮡn.DerefOrNull();`), or "" where no alias exists to re-alias: inside
// a func literal, which reads the parameter through its box, and for a parameter a func literal
// repoints (see closureRepointedPointerParams). Any other target is returned as rendered.
func (v *Visitor) rangeAssignPointerTarget(expr ast.Expr, rendered string) (string, string) {
	ident, ok := ast.Unparen(expr).(*ast.Ident)

	if !ok || ident.Name == "_" {
		return rendered, ""
	}

	obj := v.info.Uses[ident]

	if obj == nil || v.paramIsRefLoweredObj(obj) {
		return rendered, ""
	}

	isBoxedParam := false

	if v.exprIsCurrentDirectBoxReceiver(ident) {
		isBoxedParam = true
	} else if v.currentFuncSignature == nil || v.currentFuncSignature.Recv() != obj {
		if _, isRealPointer := v.paramPointerType(obj.Type()); isRealPointer && v.identIsParameter(ident) {
			isBoxedParam = true
		}
	}

	if !isBoxedParam {
		return rendered, ""
	}

	// The box is named exactly as visitFuncDecl declares it, from the Go name; the value alias may
	// carry a collision rename (`nΔ1`) that the box does not.
	box := AddressPrefix + obj.Name()

	if (v.lambdaCapture != nil && v.lambdaCapture.conversionInLambda) || v.paramReadsThroughBox(obj) {
		return box, ""
	}

	return box, fmt.Sprintf("%s = ref %s.%s;", rendered, box, NilDeferringDerefAccessor)
}

// rangeBoxSeed renders a range variable's per-iteration heap box and the copy of the iteration value into it, the
// box declaration first and lineIndent opening the copy's line. A box whose initializer is the zero of a type
// parameter, builtin.GoZero<T>(), is seeded with the value instead and takes no copy line: that zero is never seen,
// and builtin.GoZero<T>() refuses an array type argument by name, so `for _, v := range s { p := &v }` over a
// []T with T = [2]int panicked in a generic function the Go program runs cleanly.
func rangeBoxSeed(heapDecl, name, value, lineIndent string) string {
	const open, mark = "heap(", ", out var "
	if start := strings.Index(heapDecl, open+"builtin.GoZero<"); start >= 0 && strings.Count(heapDecl, open) == 1 {
		argStart := start + len(open)
		if end := strings.Index(heapDecl[argStart:], mark); end > 0 {
			arg := heapDecl[argStart : argStart+end]
			if strings.HasSuffix(arg, ">()") && strings.Count(arg, "(") == 1 {
				return heapDecl[:argStart] + value + heapDecl[argStart+end:]
			}
		}
	}
	return heapDecl + lineIndent + name + " = " + value + ";"
}

// writtenTargetContexts returns the contexts that render a target a statement other than an assignment writes, a range
// clause's (`for h.k = range s`) or a select receive's (`case h.k = <-ch:`), as the assignment target it is. A field of a
// pointer to an unnamed struct writes through `h.Value.k`, where the read form `(~h).k` is a copy (CS0131, CS1510), and
// a map stores its own copy of the key (see IndexExprContext.isAssignmentTarget).
func writtenTargetContexts(target ast.Expr) []ExprContext {
	lambdaContext := DefaultLambdaContext()
	lambdaContext.isAssignment = true

	switch ast.Unparen(target).(type) {
	case *ast.SelectorExpr:
		return []ExprContext{lambdaContext}
	case *ast.IndexExpr:
		indexContext := DefaultIndexExprContext()
		indexContext.isAssignmentTarget = true

		return []ExprContext{lambdaContext, indexContext}
	}

	return nil
}

// yieldedVarCopy copies the temp a range over a function iterates into the clause's variable: an assignment where the
// clause assigns one that exists (`for x = range seq`), else its declaration, which lead opens (indent and `var`).
// cloneSuffix copies the array storage the value holds.
func (v *Visitor) yieldedVarCopy(rangeStmt *ast.RangeStmt, assignVars bool, goExpr ast.Expr, lead, rendered, temp, cloneSuffix string) string {
	if assignVars {
		return v.rangeAssignVar(rangeStmt, goExpr, rendered, temp, cloneSuffix)
	}

	return fmt.Sprintf("%s%s%s = %s%s;", v.newline, lead, rendered, temp, cloneSuffix)
}

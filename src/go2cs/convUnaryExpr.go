// convUnaryExpr.go - Gbtc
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
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"strconv"
	"strings"
)

// lazyArrayBackingProjection returns the member access that must be appended to a NAMED
// fixed-size array expression before it is handed to golib's BY-VALUE element-aliasing overload
// `Ꮡ<T>(IArray<T> target, int index)` — `".Value"` when one is needed, `""` otherwise.
//
// The two-arg overload takes its target by value, so the CALL SITE boxes the wrapper and golib
// only ever sees that private copy. For golib's own `array<E>` — an eagerly-allocated readonly
// struct over a shared `E[]` — a copy shares the storage and everything aliases correctly, which
// is the reasoning the two `Ꮡ(x, i)` receiver arms below were written on. It does NOT hold for a
// go2cs-gen NAMED fixed-size array wrapper: that wrapper allocates its backing LAZILY
// (`Value => m_value ??= new array<E>(N)`), so over a still-zero wrapper the backing materializes
// on the boxing temp and the caller's storage is never written. Every element pointer taken that
// way names a fresh private array, and every write through it is silently lost — no concurrency
// required, and single-threaded reproducible (ElemAliasProbe arm5).
//
// `.Value` is the fix that needs nothing golib cannot already see: the wrapper's `Value` getter is
// a MUTATING struct member, so invoking it on the ref receiver (or on a field of it) runs the
// `??=` against the REAL storage, and the `array<E>` it hands back SHARES that backing. Both
// wrapper flavors carry it — a direct-array RHS (`type Mont [4]uint64`) yields `Value : array<E>`,
// and a named RHS (`type pallocBits pageBits`) yields the view wrapper whose `Value` is that named
// type, itself an `IArray<E>` over the same storage (writtenRHSIsUnnamedArray distinguishes them;
// neither needs distinguishing here, because both materialize in place and both bind the overload).
//
// The `.at<E>(i)` route — which publishes through the box and would also be correct — is NOT
// available at these two sites: a Go pointer receiver renders as `this ref T recv`, which has no
// `ж<>` box companion (see convSelectorExpr.go's direct-ж note), and that is exactly why these
// arms fall back to the two-arg overload in the first place.
//
// An UNNAMED `[N]E` base renders as golib `array<E>`, which has no `Value` member and needs none;
// it returns "" and the emission is unchanged.
func (v *Visitor) lazyArrayBackingProjection(baseType types.Type) string {
	if baseType == nil {
		return ""
	}

	named, isNamed := types.Unalias(baseType).(*types.Named)

	if !isNamed {
		return ""
	}

	if _, isArray := named.Underlying().(*types.Array); !isArray {
		return ""
	}

	return ".Value"
}

// convArrayIndex emits an array/slice index expression for the golib `ж.at<T>(…)`
// element-address accessor, whose int, nint and ulong overloads each bounds-check the index
// before any narrowing. A wide UNSIGNED index (uint/uint32/uint64/uintptr) takes `(ulong)` and
// binds `at(ulong)`, so it keeps its full value as Go's does (goPanicIndexU): a `(nint)` cast
// read an index at or above 2^63 as negative and reported `[-N]` without the length. It is a cast
// rather than bare because the C# expression can be wider than its Go type (a `uint % 2` is a
// C# long, which binds no overload bare), and widening to ulong loses no value. Any other
// non-`int` integer index (int64, or a small kind such as a `uint8`) keeps its explicit `(nint)`
// narrowing, which loses nothing. An `int` index, or an untyped int constant (which renders as a
// plain int literal), needs no cast.
func (v *Visitor) convArrayIndex(index ast.Expr) string {
	expr := v.convExpr(index, nil)

	// An integer TYPE PARAMETER converts to none of the three (CS1503) and takes the bridge a slice index takes.
	if tp, ok := types.Unalias(v.info.TypeOf(index)).(*types.TypeParam); ok && typeParamIsInteger(tp) {
		return v.numericCastOperand(index, expr, "nint")
	}

	if basic, ok := v.getType(index, true).(*types.Basic); ok {
		info := basic.Info()

		if info&types.IsInteger != 0 && info&types.IsUntyped == 0 && basic.Kind() != types.Int {
			switch basic.Kind() {
			case types.Uint, types.Uint32, types.Uint64, types.Uintptr:
				return fmt.Sprintf("(ulong)(%s)", expr)
			}

			return fmt.Sprintf("(nint)(%s)", expr)
		}
	}

	return expr
}

// boxAccessorType qualifies the struct type name in a box-field accessor (`Type.Ꮡfield`, used by
// `receiver.of(Type.Ꮡfield)`) with its package class ONLY when it would otherwise be shadowed by
// the `.of()` receiver variable of the same name — pervasive in runtime, where a local is routinely
// named after its own type: `m := getg().m; &m.park` → `m.of(runtime_package.m.Ꮡpark)`; a bare
// `m.Ꮡpark` binds to the variable `m` (a `ж<m>`), which has no `Ꮡpark` (CS1061). A converted struct
// is nested in its package's static class, so the qualifier is that class (`runtime_package.m`) —
// which a same-named local cannot shadow — not a bare `m` nor `go.m` (the struct is not a direct
// member of the `go` namespace). Qualifying only on a collision keeps every other box accessor
// unchanged (no golden churn, Go-like un-namespaced form preserved). A `Ꮡ`-prefixed receiver (`Ꮡx`)
// can never equal a bare type name, so those never qualify; an already-qualified cross-package type
// (contains '.') is returned unchanged.
//
// The receiver is only ONE of the ways the bare name can be captured. C# scopes a local to its whole
// enclosing block, so ANY variable named like the type — however unrelated to this accessor — owns
// the simple name at this point. poly1305's purego `mac` is the general case: `type mac struct{
// macGeneric }`, and `func (h *MAC) Sum(b []byte)` declares `var mac [TagSize]byte`, so the
// promoted-embed hop for `h.mac.Sum(&mac)` spells `Ꮡ(h.mac).of(mac.ᏑmacGeneric)` where `mac` binds to
// the `array<byte>` local (CS1061 ×2 — it errors in `Sum`/`Verify`, which declare that local, and not
// in `Write`, which does not). Go guarantees such a reference is unambiguous — inside the shadowed
// scope the type is not reachable by that name at all, so every bare occurrence the EMITTER produces
// is meant as the type — which makes package-qualifying it always value-correct. funcScopeVarNames
// carries the current function's declared variable names (see performVariableAnalysis).
// owner carries the accessor's declaring type when the call site has it, so the qualifier can name
// the class that actually DECLARES it (see boxAccessorQualifier); a nil owner keeps the production
// class, which is what every non-test conversion resolves to anyway.
func (v *Visitor) boxAccessorType(typeName, receiver string, owner types.Type) string {
	// An already-qualified cross-package type (contains '.') is left alone.
	if strings.Contains(typeName, ".") {
		return typeName
	}

	// A type the package declares under a renamed name (a C# reserved type name, a spelling the
	// emitter writes on its own) is named that way here too. Callers that pass the RAW Go name are
	// normalized here; callers that pass an already-sanitized name arrive Δ-prefixed already.
	if nameCollisions[typeName] {
		typeName = getCollisionAvoidanceIdentifier(typeName)
	}

	// Qualify the bare type name with its package static class (which a local variable can NEVER shadow)
	// in either case:
	//   - The type is COLLISION-renamed (Δ-prefixed): a Go local named after its type (`p`) is renamed
	//     to the SAME `Δp`, so any such local in the enclosing function shadows a bare `Δp.Ꮡfield`. At
	//     runtime malloc's `persistentalloc1`, `persistent = &mp.p.ptr().palloc` →
	//     `(~mp).p.ptr().of(Δp.Ꮡpalloc)` binds `Δp` to the local `Δp` declared just below (CS0841;
	//     CS1061 regardless). The receiver (`(~mp).p.ptr()`) is not the colliding local, so the receiver
	//     check alone misses it. A type is never shadow-renamed (types are package-level), so a
	//     Δ-prefixed accessor type is always a collision type — qualifying is always value-correct.
	//   - The type name equals the `.of()` RECEIVER variable (`m := getg().m; &m.park` →
	//     `m.of(runtime_package.m.Ꮡpark)`) — a bare `m.Ꮡpark` binds to the `ж<m>` variable `m` — or the
	//     receiver is that variable's lambda CAPTURE (`mʗ1`): inside `systemstack(func(){ notesleep(&m.park) })`
	//     the captured receiver renames to `mʗ1`, but the ENCLOSING local `m` is still visible to the
	//     lambda, so a bare `m.Ꮡpark` binds to it all the same (CS1061, runtime rwmutex `lockSlow`) —
	//     or the receiver is that variable's heap BOX (`Ꮡw`, a box-ref capture): the enclosing local
	//     `w` is likewise still visible inside the lambda. When that local's declared type IS the
	//     type named `w`, C#'s identical-simple-name rule happens to bind the type; but a box-ref'd
	//     local whose declared type differs (a pointer-typed `w := &w{…}`, declared `ж<w>`) has no
	//     such fallback — the bare name binds the variable (CS1061) — so the box-receiver render
	//     qualifies uniformly. The box-DEREF receiver (`Ꮡw.ValueSlot`, a heap-boxed pointer local
	//     read through its box inside a lambda) is the same case: the enclosing `ж<w>`-declared
	//     local `w` is visible and has no identical-simple-name fallback, so a bare `w.Ꮡpark`
	//     binds the uncapturable ref-local (CS8175/CS1061). The trailing `.` anchors the name
	//     boundary (`Ꮡmatch.Value` does not qualify type `m`).
	//   - A variable of that name is declared ANYWHERE in the enclosing function (the general form of
	//     the receiver cases above — the shadowing local need not participate in this accessor at all).
	if strings.HasPrefix(typeName, ShadowVarMarker) || typeName == receiver ||
		strings.HasPrefix(receiver, typeName+CapturedVarMarker) ||
		receiver == AddressPrefix+typeName ||
		strings.HasPrefix(receiver, AddressPrefix+typeName+".") ||
		v.funcScopeVarNames.Contains(typeName) {
		return v.boxAccessorQualifier(owner) + "." + typeName
	}

	return typeName
}

// boxAccessorQualifier names the static class that DECLARES the box accessor's owner type.
//
// Normally that is the production `<pkg>_package`. Under the white-box test model the emission unit
// is the bridge class instead, and a type contributed by an internal `_test.go` is nested THERE, not
// in the production class — so the production qualifier names nothing (CS0117). database/sql's
// `fakedb_test.go` declares `type table struct { mu sync.Mutex; … }` beside a colliding
// `func (db *fakeDB) table(string)`, which Δ-renames the type and therefore forces the qualification
// above on every `t.mu.Lock()` in the file: six sites spelled `sql_package.Δtable.Ꮡmu`, a class that
// has no such member. packageScopeClassName already draws exactly this production/bridge line for
// package-level VALUE references; a box accessor's owner type is the same question about a type.
//
// A nil or non-named owner (a lifted anonymous struct, whose name the call site resolves by other
// means) keeps the production class — unchanged behavior for every site that cannot name an object.
func (v *Visitor) boxAccessorQualifier(owner types.Type) string {
	if owner != nil {
		if pointer, ok := types.Unalias(owner).(*types.Pointer); ok {
			owner = pointer.Elem()
		}

		if named, ok := owner.(*types.Named); ok && named.Obj() != nil {
			return v.packageScopeClassName(named.Obj())
		}
	}

	return getSanitizedImport(packageName + PackageSuffix)
}

// isHeapBoxedExpr reports whether the expression refers to a variable that the
// converter has given a heap-boxed pointer companion (the "Ꮡname" form) — i.e. it
// escapes to the heap and is not an inherently heap-allocated type. Package-level
// value vars and non-escaping locals return false (their address must be taken via
// the Ꮡ(value) constructor form). Mirrors the escape check in convUnaryExpr.
func (v *Visitor) isHeapBoxedExpr(expr ast.Expr) bool {
	ident := getIdentifier(expr)

	if ident == nil {
		return false
	}

	// A package-level var whose address is taken is backed by a heap box (the
	// "Ꮡname" companion), same as an escaping local.
	if v.isAddressedGlobal(ident) {
		return true
	}

	obj := v.info.Defs[ident]

	if obj == nil {
		obj = v.info.Uses[ident]
	}

	if obj == nil {
		return false
	}

	return v.identHasHeapBox(obj, v.getIdentType(ident))
}

// boxBaseName returns the base name (without the `Ꮡ` prefix) of an address-taken var's heap box.
// The box name tracks how the value alias was renamed, and the two rename kinds use DIFFERENT box
// names:
//   - A type-COLLISION rename prepends the marker (`p` colliding with type `p` → `Δp`), but its box
//     keeps the RAW Go name — `ref var Δp = ref heap(new T(), out var Ꮡp)`. So a `&p` reference must
//     use the raw `Ꮡp`; `Ꮡ`+the alias (`ᏑΔp`) is not in scope (CS0103).
//   - A nested-scope SHADOW rename appends the marker + a counter (`i` → `iΔ1`, `iΔ2`), and its box
//     keeps the SHADOW name — `ref var iΔ1 = ref heap<nint>(out var ᏑiΔ1)`. So `&i` correctly uses
//     `ᏑiΔ1` (the alias), and must be left unchanged.
//
// Only the collision form (the alias is exactly `Δ`+rawname) is rewritten to the raw name; every
// other case (no rename, shadow rename, `@`-keyword escape) keeps the existing alias-derived box
// name — no churn.
func (v *Visitor) boxBaseName(ident *ast.Ident) string {
	base := strings.TrimPrefix(getSanitizedIdentifier(v.getIdentName(ident)), "@")

	// A deref-aliased pointer PARAMETER keeps its box under the RAW parameter name, whether the value
	// alias was collision-renamed (`Δp`) or SHADOW-renamed (`randΔ1`): the deref is
	// `ref var randΔ1 = ref Ꮡrand.Value` — the box `Ꮡrand` is named for the raw parameter, not the
	// value alias. This is UNLIKE an escaping LOCAL, whose shadow box keeps the RENDERED name
	// (`ᏑiΔ1`, handled by the alias-derived `base` below). So a shadow-renamed pointer param passed
	// as a pointer must reference `Ꮡrand`, not `ᏑrandΔ1` — testing/quick's `rand` (shadowing the
	// `rand` package) and crypto/rsa (CS0103, ~50 sites). The collision case already resolved to the
	// raw name via the `base` check below; this generalizes it to the shadow-rename case for params.
	if v.identIsParameter(ident) {
		if _, isPointer := types.Unalias(v.getIdentType(ident)).(*types.Pointer); isPointer {
			return ident.Name
		}
	}

	// A PACKAGE-LEVEL var is the exception to the collision rule: its box is declared beside it as `Ꮡ` plus the
	// RENDERED name (globalAddressOperations' box declaration), so a var collision-renamed for a same-named
	// method (`var tid atomic.Int32` beside `func (*TLS) tid()`, `tid`→`Δtid`) is boxed `ᏑΔtid`, and its
	// pointer-receiver call `tid.Add(1)` must name that box, not the raw `Ꮡtid` (CS0103, libc's musl TLS, W13).
	if v.identIsPackageVar(ident) {
		return base
	}

	if base == ShadowVarMarker+ident.Name {
		return ident.Name
	}

	return base
}

// identIsPackageVar reports whether the identifier resolves to a package-level var.
func (v *Visitor) identIsPackageVar(ident *ast.Ident) bool {
	obj := v.info.Uses[ident]

	if obj == nil {
		obj = v.info.Defs[ident]
	}

	varObj, ok := obj.(*types.Var)

	return ok && varObj.Pkg() != nil && varObj.Parent() == varObj.Pkg().Scope()
}

// lambdaBoxRefAddressForm renders `&m` / `&m.field` when `m` is a heap-boxed local captured by-box
// inside the lambda currently being converted (see LambdaCapture.boxRefVars). The address is taken
// through the box `Ꮡm` — a capturable reference — rather than the uncapturable ref-local alias.
// Returns ("", false) when the operand is not rooted at a box-ref var, so the caller falls through
// to the normal address handling.
// receiverValueFieldChain unwraps a `&recv.f1.f2...fn` selector chain rooted at the current pointer
// receiver, returning the hops OUTERMOST-LAST so emission can fold `.of(...)` left to right.
//
// The one-hop form `&recv.field` is the common case and was the only one the converter recognised
// until 2026-08-23. A DEEPER chain matched no arm and fell through to the `Ꮡ(value)` copy-box,
// which boxes a COPY -- golib's `Ꮡ(T)` ctor is documented as doing exactly that -- so every
// write through the returned pointer was silently dropped. Measured in
// `vendor/golang.org/x/net/dns/dnsmessage`'s `incrementSectionCount`, whose four
// `count = &b.header.<section>` sites made `*count++` increment a temporary: the DNS header's
// QDCOUNT stayed 0, so every message the Builder produced was rejected by any conformant parser and
// the failure surfaced three levels away as an unexplained lookup timeout. Corpus census at the fix:
// 4 write-context sites, all in that one function.
//
// EVERY INTERMEDIATE HOP MUST BE A VALUE STRUCT FIELD. A pointer-typed intermediate is already its
// own box and the pointer-variable arm field-refs through it correctly; routing it here would
// address the pointer's own storage instead of the pointee's field -- the mirror-image defect. The
// receiver is exempt from that test: it is a pointer by construction and the direct-ж box IS it.
func (v *Visitor) receiverValueFieldChain(selectorExpr *ast.SelectorExpr, recvName string) ([]*ast.SelectorExpr, bool) {
	hops := []*ast.SelectorExpr{selectorExpr}
	current := selectorExpr

	for {
		switch base := current.X.(type) {
		case *ast.Ident:
			// Receiver match is by OBJECT identity: a pointer LOCAL shadowing the receiver name must
			// not take this arm -- it would emit `Ꮡ`+raw, a box that does not exist for a
			// non-direct-ж method (CS0103). The rendered==raw check stays as the fallback defense
			// for an unresolvable ident.
			if !v.identResolvesToReceiver(base, recvName) || v.getIdentName(base) != base.Name {
				return nil, false
			}

			// A DEEP chain additionally requires the enclosing method to actually BE direct-ж, and
			// this guard is load-bearing: the box `Ꮡrecv` only exists when the method was marked,
			// and marking happens by scanning for an explicit `&recv.f1.f2` (bodyTakesReceiverFieldAddress).
			// An IMPLICIT address is invisible to that scan -- Go's `h.mac.Sum(&mac)`, where `Sum` is
			// promoted from an embedded field, takes `&h.mac.macGeneric` with no ast.UnaryExpr
			// anywhere -- so emitting the box form there names a receiver that does not exist
			// (CS0103, measured in vendor/golang.org/x/crypto/internal/poly1305). Declining leaves
			// those sites on their previous value-chain form, which is already correct for them: the
			// receiver is a `ref`, so `h.mac.macGeneric` reaches the real storage and writes land.
			//
			// The one-hop case deliberately skips this test, exactly as it always has: an explicit
			// `&recv.field` is always seen by the marking scan, so the box is always there.
			if len(hops) > 1 && !isDirectBoxReceiverMethod(v.currentFuncDecl, v.info) {
				return nil, false
			}

			return hops, true
		case *ast.SelectorExpr:
			selection, ok := v.info.Selections[base]

			if !ok || selection.Kind() != types.FieldVal {
				return nil, false
			}

			if _, isStruct := v.getType(base, true).(*types.Struct); !isStruct {
				return nil, false
			}

			hops = append([]*ast.SelectorExpr{base}, hops...)
			current = base
		default:
			return nil, false
		}
	}
}

// receiverFieldChainAddressForm renders receiverValueFieldChain's hops as
// `Ꮡrecv.of(T1.Ꮡf1).of(T2.Ꮡf2)...` -- the same `.of()` chaining the corpus already uses at
// hundreds of pointer-rooted sites, here rooted at the direct-ж receiver box. Declines when a hop's
// owner is not a named type, so a site never loses its previous emission to a half-built chain.
func (v *Visitor) receiverFieldChainAddressForm(recv *types.Var, recvName string, hops []*ast.SelectorExpr) (string, bool) {
	form := AddressPrefix + recvName

	for i, hop := range hops {
		var ownerType types.Type

		if i == 0 {
			ownerType = recv.Type()
		} else {
			ownerType = v.info.TypeOf(hop.X)
		}

		if pointer, ok := types.Unalias(ownerType).(*types.Pointer); ok {
			ownerType = pointer.Elem()
		}

		// The owner may be written through an alias, as a receiver `*AttrNode` is.
		if _, ok := types.Unalias(ownerType).(*types.Named); !ok {
			return "", false
		}

		fieldRef := fmt.Sprintf("%s.%s%s", v.boxAccessorType(convertToCSTypeName(v.getAliasQualifiedTypeName(ownerType, false)), "", ownerType), AddressPrefix, v.structFieldBoxName(hop.Sel, hop.X))
		form += v.fieldAddressStep(ownerType, hop, fieldRef)
	}

	return form, true
}

func (v *Visitor) lambdaBoxRefAddressForm(unaryExpr *ast.UnaryExpr) (string, bool) {
	if v.lambdaCapture == nil || !v.lambdaCapture.conversionInLambda {
		return "", false
	}

	switch operand := unaryExpr.X.(type) {
	case *ast.Ident:
		// &m → Ꮡm
		if v.isLambdaBoxRefVar(v.info.ObjectOf(operand)) {
			return AddressPrefix + v.boxBaseName(operand), true
		}
	case *ast.SelectorExpr:
		// &m.field → Ꮡm.of(Type.ᏑField). The box `Ꮡm` is the `ж<T>` to field-ref through when `m`
		// is a value struct (`Ꮡm` boxes the value) or a deref'd pointer PARAMETER/RECEIVER (`Ꮡm`
		// *is* the Go pointer). A heap-boxed pointer LOCAL is NOT this form: its box is one level
		// higher (a `ж<ж<T>>` — see isBoxedPointerLocal), and the `ж<T>` to field-ref through is
		// the HELD pointer, so it declines below and falls through to the pointer-variable field
		// arm, whose convIdent base render reads the box (`Ꮡc.ValueSlot.of(…)`) — the bare-box
		// form fed the `ж<ж<T>>` to `.of` (CS0411, runtime allocmcache's
		// `c.flushGen.Store(…)` inside systemstack).
		baseIdent, ok := operand.X.(*ast.Ident)

		if !ok || !v.isLambdaBoxRefVar(v.info.ObjectOf(baseIdent)) {
			return "", false
		}

		var typeName string
		var ownerType types.Type

		switch t := v.getType(operand.X, true).(type) {
		case *types.Struct:
			typeName = v.dynamicStructTypeName(operand.X)
		case *types.Pointer:
			if _, ok := t.Elem().Underlying().(*types.Struct); !ok {
				return "", false
			}

			if v.isBoxedPointerLocal(baseIdent) {
				return "", false
			}

			typeName = convertToCSTypeName(v.getAliasQualifiedTypeName(t.Elem(), false))
			ownerType = t.Elem()
		default:
			return "", false
		}

		boxName := v.boxBaseName(baseIdent)
		fieldRef := fmt.Sprintf("%s.%s%s", v.boxAccessorType(typeName, "", ownerType), AddressPrefix, v.structFieldBoxName(operand.Sel, operand.X))

		// The address property's owner is the struct either way: the value's type, or the pointer's element.
		return AddressPrefix + boxName + v.fieldAddressStep(v.getType(operand.X, false), operand, fieldRef), true
	}

	return "", false
}

func (v *Visitor) convUnaryExpr(unaryExpr *ast.UnaryExpr, context UnaryExprContext) string {
	// A sign over a COMPUTED float constant that names an untyped constant, `-(a1 + b2)`, folds whole as the
	// binary form does (convBinaryExpr): UntypedFloat's negation of the stepped sum printed -0.30000000000000004.
	// A sign over a bare reference (`-math.MaxFloat64`) is exact already and keeps its form.
	if unaryExpr.Op == token.SUB || unaryExpr.Op == token.ADD {
		if v.isComputedConstOperand(ast.Unparen(unaryExpr.X)) {
			if lit := v.foldedTypedNamedConstLiteral(unaryExpr); lit != "" {
				return lit
			}

			// `-(0.29 * 100)` and `-(4.0 / 2)` at an integer type (foldedMixedIntegerConstLiteral)
			if v.hasFractionalConstStep(unaryExpr) || v.hasFloatQuotient(unaryExpr) {
				if lit := v.foldedMixedIntegerConstLiteral(unaryExpr); lit != "" {
					return lit
				}
			}
		}
	}

	// A sign or complement over an untyped literal step past int64, `-(1 << 63)`, has no operator form
	// C# can compute in an integer slot: the inner shift renders in int32, whose count C# masks, and
	// negating the result overflows at compile time (CS0220). The binary root folds such a constant
	// whole (overflowingConstLiteral); a unary root does the same. A float slot needs nothing: the
	// operand renders as a float literal there, and `-(9223372036854775808D)` is exact.
	//
	// So does a narrow unsigned slot whose operand C# widens past it: `var b uint8 = -(-0x4000000000000000 >> 60)`
	// emitted nint arithmetic, which converts to no narrower unsigned type (CS0266). The binary root folds
	// that already, for the same reason (the narrow unsigned arm of overflowingConstLiteral).
	//
	// Only where the sign itself has nothing to work on, though. In `-(1<<63 - 1)` the operand is a constant
	// C# holds (the binary root folds it to `9223372036854775807L`) and so is the result, so the sign stays
	// written as Go has it: `-(9223372036854775807L)`. The whole expression folds when the operand or the
	// result lies outside int64, which is where C# has no signed literal to negate or no signed result to hold.
	if (v.constExprHasUnrenderableLiteralStep(unaryExpr) && v.unaryConstLeavesInt64(unaryExpr)) || v.narrowUnsignedConstOperandExceeds(unaryExpr) {
		if lit := v.overflowingConstLiteral(unaryExpr); lit != "" {
			return lit
		}
	}

	// A complement around a shift by a named constant runs in C#'s `int` in a float slot too:
	// `var v float64 = ^(1 << b63)` was 2147483647. A sign keeps its place before the float literal of the operand.
	if unaryExpr.Op == token.XOR && v.rendersInt32ConstShift(unaryExpr) {
		if lit := v.floatContextConstLiteral(unaryExpr); lit != "" {
			return lit
		}
	}

	core := v.convUnaryExprCore(unaryExpr, context)

	// `-0.0` is the exact constant 0 in Go; C# would keep the sign (literalFloatConstFold.go)
	if folded := v.foldedNegatedZeroConst(unaryExpr, core); folded != "" {
		return folded
	}

	// A TYPED-integer constant UNARY expression whose operand fold has widened the emitted
	// arithmetic to `long` carries its own narrowing cast — the exact counterpart of the binary
	// root's treatment in convBinaryExpr, and the ONLY place the cast can go: go/types types just
	// the unary node and leaves its constant operand untyped (see widenedConstExprCastType).
	if castType := v.widenedConstExprCastType(unaryExpr); castType != "" && !wholeExprIsCastOfType(core, castType) {
		return uncheckedIfBeyond32Bit(castType, core, nativeIntCastBeyond32Bit(castType, v.info.Types[unaryExpr].Value))
	}

	// A NON-constant narrow-integer result whose consumer is not wrap-invariant narrows itself back
	// to Go's width, and a constant one that lands in an interface or type-parameter slot takes its
	// Go type (see markNarrowArithmeticContexts)
	return v.narrowArithmeticSelfCast(unaryExpr, core)
}

// unaryConstLeavesInt64 reports whether the operand or the result of a constant integer unary expression
// lies outside int64, or either value is not known. A sign over an operand C# cannot hold as a signed
// literal (`-(1 << 63)`), or one whose result C# cannot hold (`-(-1 << 63)`), has no operator form.
func (v *Visitor) unaryConstLeavesInt64(unaryExpr *ast.UnaryExpr) bool {
	for _, expr := range []ast.Expr{unaryExpr.X, unaryExpr} {
		tv, ok := v.info.Types[expr]

		if !ok || tv.Value == nil {
			return true
		}

		val := constant.ToInt(tv.Value)

		if val.Kind() != constant.Int {
			return true
		}

		if _, exact := constant.Int64Val(val); !exact {
			return true
		}
	}

	return false
}

// unparenAddressChain returns expr with the parentheses removed from its chain of field selections and index
// expressions (`(s.st).hits` becomes `s.st.hits`, `(s).hits` becomes `s.hits`), or expr itself when the chain has none.
// Parentheses around any other operand, such as the `(*p)` of `(*p).f`, stay.
// A rebuilt node takes the original's type facts, so every later lookup reads it as the expression it replaces.
func (v *Visitor) unparenAddressChain(expr ast.Expr) ast.Expr {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		// Only parentheses around a part of the chain itself: `(*p).f` keeps its own, which other arms read.
		switch inner := v.unparenAddressChain(e.X).(type) {
		case *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr:
			return inner
		}

		return expr
	case *ast.SelectorExpr:
		inner := v.unparenAddressChain(e.X)

		if inner == e.X {
			return e
		}

		rebuilt := &ast.SelectorExpr{X: inner, Sel: e.Sel}
		v.copyExprFacts(e, rebuilt)

		return rebuilt
	case *ast.IndexExpr:
		inner := v.unparenAddressChain(e.X)

		if inner == e.X {
			return e
		}

		rebuilt := &ast.IndexExpr{X: inner, Lbrack: e.Lbrack, Index: e.Index, Rbrack: e.Rbrack}
		v.copyExprFacts(e, rebuilt)

		return rebuilt
	}

	return expr
}

// copyExprFacts records for a rebuilt expression node the type and selection facts of the node it replaces.
func (v *Visitor) copyExprFacts(original, rebuilt ast.Expr) {
	if tv, ok := v.info.Types[original]; ok {
		v.info.Types[rebuilt] = tv
	}

	if original, ok := original.(*ast.SelectorExpr); ok {
		if selection, ok := v.info.Selections[original]; ok {
			v.info.Selections[rebuilt.(*ast.SelectorExpr)] = selection
		}
	}
}

// unerasedCorePointerType reports the core pointer type of a type parameter with one core pointer type that is not
// erased where it is met (typeParamCorePointer): its value is golib's ICorePointer, whose Box is that pointer.
func (v *Visitor) unerasedCorePointerType(t types.Type) (*types.Pointer, bool) {
	typeParam, ok := types.Unalias(t).(*types.TypeParam)

	if !ok {
		return nil, false
	}

	if _, erased := v.typeParamErased(typeParam); erased {
		return nil, false
	}

	return typeParamCorePointer(typeParam)
}

// typeParamPointerCore reports the pointer a TYPE PARAMETER stands for: erased (paramPointerType) or with one core
// pointer type (unerasedCorePointerType). A plain pointer is not one.
func (v *Visitor) typeParamPointerCore(t types.Type) (*types.Pointer, bool) {
	if _, isTypeParam := types.Unalias(t).(*types.TypeParam); !isTypeParam {
		return nil, false
	}

	if pointer, ok := v.paramPointerType(t); ok {
		return pointer, true
	}

	return v.unerasedCorePointerType(t)
}

// typeParamPointerToStruct reports whether expr is a type parameter, erased or with one core pointer type, whose
// pointer is to a struct: the root of `&(*p).f` and `&(*p).in.f`, which pointerToStruct does not see, since a type
// parameter's underlying type is its constraint.
func (v *Visitor) typeParamPointerToStruct(expr ast.Expr) bool {
	t := v.getType(expr, false)

	pointer, ok := v.paramPointerType(t)

	if _, isPointer := types.Unalias(t).(*types.Pointer); isPointer {
		return false
	}

	if !ok {
		pointer, ok = v.unerasedCorePointerType(t)
	}

	if !ok {
		return false
	}

	_, isStruct := pointer.Elem().Underlying().(*types.Struct)

	return isStruct
}

// corePointerBox is the box an ICorePointer operand holds, `(p?.Box)`: null-safe, because a zero-valued type parameter
// is a C# null, and a primary expression a member can be taken on.
func corePointerBox(rendered string) string {
	return "(" + rendered + "?.Box)"
}

// pointerToStruct reports whether t is a pointer -- plain or a named pointer type -- to a struct.
func pointerToStruct(t types.Type) bool {
	if t == nil {
		return false
	}

	ptr, ok := types.Unalias(t).Underlying().(*types.Pointer)

	if !ok {
		return false
	}

	_, isStruct := ptr.Elem().Underlying().(*types.Struct)

	return isStruct
}

func (v *Visitor) convUnaryExprCore(unaryExpr *ast.UnaryExpr, context UnaryExprContext) string {
	// Check if the unary expression is a pointer dereference
	if unaryExpr.Op == token.AND {
		// `&(s.st).hits` and `&(s).hits` name the same storage as `&s.st.hits` and `&s.hits`: the arms below walk a
		// field or element chain without parentheses, and a parenthesized hop fell to the last line's `Ꮡ(…)`,
		// which boxes a COPY, so a write through the address (a pointer method, `(s.st).hits.Add(1)`) was lost.
		if operand := v.unparenAddressChain(unaryExpr.X); operand != unaryExpr.X {
			rebuilt := &ast.UnaryExpr{OpPos: unaryExpr.OpPos, Op: token.AND, X: operand}
			v.copyExprFacts(unaryExpr, rebuilt)
			unaryExpr = rebuilt
		}

		// The address of an element of `(*A)(p)`, p an unsafe.Pointer, is the element door's pointer
		// (arrayPointerElementDoor.go).
		if door, ok := v.arrayPointerElementAddressDoor(unaryExpr); ok {
			return door
		}

		// Inside a lambda, a captured heap-boxed local is referenced through its box (the ref-local
		// alias `ref var m = ref Ꮡm.Value` can't be captured — CS8175). Build address forms from the
		// box name directly, bypassing the value-rewrite that renders the box as `Ꮡm.Value`.
		if boxForm, ok := v.lambdaBoxRefAddressForm(unaryExpr); ok {
			return boxForm
		}

		// `&*p` is p: the address of the variable a pointer indirection denotes is the pointer itself. No arm
		// took it, so it fell to the last line of this arm, `Ꮡ(<*p>)`, which boxes a COPY of the pointee, and
		// every write through the result was lost -- for any pointer. ccgo spells the member of a C union that
		// is the whole object this way, `*(*uint64)(unsafe.Pointer(&*(*struct{ Fi [0]uint64; Ff float64 })(p)))
		// <<= n` (libc's fmod and remquo; sqlite-cs W9b, the third form). Render the pointer operand as its box.
		// Go still evaluates `*p`, so a nil p panics HERE, as the copy form's dereference did: golib's nilcheck
		// returns the box after that check. A type parameter whose only type is a pointer (`[P *T]`) is erased
		// to that pointer, so it is the box already (paramPointerType). A NAMED pointer type (`type P *T`) is a
		// generated wrapper over the box and the expression yields a plain `*T`, so its operand is converted
		// to the box first. The pointer constraints the erasure declines (`~*T`, a union, one with methods:
		// pointerCoreConstraint) keep the old form here as they keep theirs everywhere.
		if star, ok := ast.Unparen(unaryExpr.X).(*ast.StarExpr); ok {
			// &C.x, which cmd/cgo writes &(*_Cvar_x): the C variable's box, never nil (cgo item 3).
			if _, isVariable := cgoVariableReference(star.X); isVariable {
				return v.convExpr(ast.Unparen(star.X), nil)
			}

			operandType := types.Unalias(v.getType(star.X, false))
			pointerType, isBox := v.paramPointerType(operandType)

			// A type parameter with one core pointer type that is not erased (`[P ~*T]`) holds its box behind golib's
			// ICorePointer: `&*p` is that box, `(p?.Box)`, null when p is, so nilcheck panics as Go does.
			if !isBox {
				if _, core := v.unerasedCorePointerType(operandType); core {
					operand := ast.Unparen(star.X)
					return corePointerBox(memberOperand(operand, v.convExpr(operand, nil))) + ".nilcheck()"
				}
			}

			if !isBox {
				pointerType, _ = operandType.Underlying().(*types.Pointer)
			}

			if pointerType != nil {
				pointerContext := DefaultIdentContext()
				pointerContext.isPointer = true

				// `&*(p)` is `&*p`: parentheses around the operand would drop the pointer context and render a
				// parameter's deref alias instead of its box (`(*(p)).Wrap(3)`, P3's read of F2).
				operand := ast.Unparen(star.X)
				pointer := memberOperand(operand, v.convExpr(operand, []ExprContext{pointerContext}))

				if !isBox {
					elemTypeName := convertToCSTypeName(v.getAliasQualifiedTypeName(pointerType.Elem(), false))
					pointer = fmt.Sprintf("((%s<%s>)%s)", PointerPrefix, elemTypeName, pointer)
				}

				return pointer + ".nilcheck()"
			}
		}

		// Since pointer-based receiver functions are converted to C# as ref-based
		// extension functions, we handle these cases separately
		var recv *types.Var
		var recvName string
		var refRecv bool
		var isRecvPointer bool

		if v.currentFuncSignature != nil {
			recv = v.currentFuncSignature.Recv()

			// Check if current function is a receiver function
			if recv != nil {
				// Get the receiver type
				recvType := v.currentFuncSignature.Recv().Type()

				// Check if receiver is a pointer type
				if _, ok := types.Unalias(recvType).(*types.Pointer); ok {
					isRecvPointer = true
					recvName = recv.Name()
				}
			}
		}

		// Address of a field of the pointer receiver: &x.field. The receiver is a
		// pointer, so the selector target's type is a pointer (not a struct) and the
		// struct-field handling below would miss it. Taking `Ꮡ(x.field)` would box a
		// copy (the ж(in T) ctor copies), so writes through the pointer would be lost
		// — e.g. sync/atomic's `func (x *Int32) Store(v) { StoreInt32(&x.v, v) }`.
		// Use the field-ref form so the pointer aliases the real field. The method is emitted
		// with the box AS its receiver (`this ж<T> Ꮡx`, see packageDirectBoxReceiverMethods),
		// so we field-ref through that parameter box (direct-ж). This replaces the older static
		// ThreadLocal capture, which is a shared static reassigned per call and races across
		// threads for distinct receivers — broken for concurrent types like sync/atomic.
		if isRecvPointer {
			if selectorExpr, ok := unaryExpr.X.(*ast.SelectorExpr); ok {
				// The receiver match is by OBJECT identity (identResolvesToReceiver): a pointer
				// LOCAL shadowing the receiver name must not take this arm — it would emit `Ꮡ`+raw,
				// a box that does not exist for a non-direct-ж method (CS0103). The shadow falls
				// through to the pointer-variable arm below, which field-refs through the local
				// itself (`cΔ1.of(…)`). The rendered==raw check stays as the fallback defense for
				// an unresolvable ident (the shadow pass Δ-renames an inner same-named binding,
				// while the receiver always renders under its raw name).
				// The chain may be DEEPER than one hop -- `&b.header.questions`, where `header` is a
				// VALUE struct field of the receiver. Each hop gets its own `.of(...)`; a single-hop
				// chain reproduces the original form byte for byte, so no existing site moves.
				if hops, ok := v.receiverValueFieldChain(selectorExpr, recvName); ok {
					if form, ok := v.receiverFieldChainAddressForm(recv, recvName, hops); ok {
						// Direct-ж: the receiver box is the parameter `Ꮡx` (see
						// packageDirectBoxReceiverMethods), so field-ref through it directly. No
						// static ThreadLocal -- that form races across threads for distinct
						// receivers (broken for concurrent types like sync/atomic).
						return form
					}
				}

			}
		}

		// Address of a field of a pointer *variable* that is not the receiver: `&e.v` where `e` is
		// a `*entry` identifier, OR `&o.h.wait` where `o.h` is a pointer-typed FIELD, OR a pointer
		// RVALUE — a pointer-returning CALL (`&getg().schedlink`) or a pointer ELEMENT index
		// (`&batch[i].schedlink`). The base is already a box `ж<T>`, so field-ref through it directly —
		// `e.of(Type.ᏑField)` / `getg().of(Type.ᏑField)` — without the `Ꮡ(value)` copy form (which boxes
		// a COPY, so writes are lost — critical for an atomic field reached through a pointer chain,
		// where the lost write silently corrupts behavior). A more complex pointer expression (a deref
		// of an `unsafe.Pointer` cast, etc.) is none of these, so it keeps the old form. The receiver
		// case is handled above and a value-struct field falls through to the struct branch below.
		if selectorExpr, ok := unaryExpr.X.(*ast.SelectorExpr); ok {
			base := selectorExpr.X

			// `&(*p).f` is Go's explicit spelling of `&p.f`: the dereference names the struct the
			// pointer already boxes, so take the field through the POINTER, exactly as the implicit
			// form does. Rendering the dereferenced VALUE instead fell to the struct arm below, whose
			// `Ꮡ(value).of(…)` boxes a COPY of the struct, and every write through the result was
			// lost -- for a plain `*T` and a named `type P *T` alike. A dereference that is itself a
			// pointer (`&(*pprev).alllink` over a `**m`) keeps the deref-base arm below.
			if star, ok := ast.Unparen(base).(*ast.StarExpr); ok && (pointerToStruct(v.getType(star.X, false)) || v.typeParamPointerToStruct(star.X)) {
				base = star.X
			}

			_, baseIsIdent := base.(*ast.Ident)
			_, baseIsSelector := base.(*ast.SelectorExpr)
			_, baseIsIndex := base.(*ast.IndexExpr)

			// A genuine pointer-returning CALL (`getg()`) is a postfix expression `.of(…)` chains off
			// cleanly. A type-CONVERSION to a pointer (`(*T)(p)`, `(*T)(unsafe.Pointer(p))`) yields the box
			// just the same, so its field is taken through that box too; its rendering is made a postfix
			// operand first (postfixOperand), since a C# cast binds looser than `.of(…)`. It used to keep
			// the `Ꮡ(value)` form, which boxes a COPY of the struct: every write through `&(*T)(p).f` was
			// lost -- sqlite's mutex owner stores, libc's pthread owner CAS and ccgo's union writes
			// `*(*int32)(unsafe.Pointer(&(*TMem)(unsafe.Pointer(p)).Fu)) = n` (sqlite-cs W9b).
			baseIsCall := false
			baseIsConversion := false
			if call, ok := ast.Unparen(base).(*ast.CallExpr); ok {
				baseIsConversion = v.callExprIsTypeConversion(call)
				baseIsCall = !baseIsConversion
			}

			// A TYPE-ASSERTION base — `&c.(*UDPConn).conn` (net's udpsock_test, reaching the
			// promoted `conn.Write`): the assert renders as the postfix `c._<ж<UDPConn>>()`, which
			// IS the box, so `.of(…)` chains off it exactly as off a pointer-returning call.
			// Without it the `Ꮡ(value)` fallback named a `.conn` member `ж<UDPConn>` does not have
			// (CS1061) — and, had it bound, would have boxed a COPY.
			_, baseIsTypeAssert := base.(*ast.TypeAssertExpr)

			// A DEREF base — `&(*pprev).alllink` where pprev is `**m` (runtime proc.go's allm
			// walk): the star of a double pointer renders `pprev.Value`, itself the ж<m> box, and
			// field-refs through `.of(…)` cleanly (postfix on postfix).
			baseIsStar := false
			{
				unwrapped := base

				for {
					if paren, ok := unwrapped.(*ast.ParenExpr); ok {
						unwrapped = paren.X
						continue
					}

					break
				}

				_, baseIsStar = unwrapped.(*ast.StarExpr)

				// A RECEIVE of a pointer, `(<-ch).base.inner`, renders as the postfix `ᐸꟷ(ch)`, which IS the box, so it
				// takes the deref base's form. It fell to the struct arm's `Ꮡ(value)`, a box over a COPY of
				// `(<-ch).base`, and a box method called through it wrote the copy.
				if receive, ok := unwrapped.(*ast.UnaryExpr); ok && receive.Op == token.ARROW {
					baseIsStar = true
				}
			}

			if baseIsIdent || baseIsSelector || baseIsCall || baseIsConversion || baseIsIndex || baseIsStar || baseIsTypeAssert {
				// A NAMED pointer type (`type P *T`) is a pointer through its underlying type: its
				// generated wrapper declares the same `of` a ж<T> does, so the field-ref form applies
				// unchanged. Matching only *types.Pointer sent `&pp.f` to the struct arm, which
				// rendered a `pp.f` the wrapper does not have.
				ptrType, ok := types.Unalias(v.getType(base, false)).Underlying().(*types.Pointer)

				// A type parameter whose only type is a pointer is erased to that pointer (paramPointerType), so it takes
				// the plain pointer's form; one with a core pointer type that is not erased takes it through its box,
				// `(p?.Box)`. A type parameter's underlying type is its constraint, so neither is a *types.Pointer above.
				erasedParam, coreParam := false, false

				if !ok {
					if pointer, erased := v.paramPointerType(v.getType(base, false)); erased {
						ptrType, ok, erasedParam = pointer, true, true
					} else if pointer, core := v.unerasedCorePointerType(v.getType(base, false)); core {
						ptrType, ok, coreParam = pointer, true, true
					}
				}

				if ok {
					if _, ok := ptrType.Elem().Underlying().(*types.Struct); ok {
						structExpr := v.convExpr(base, nil)

						if baseIsConversion {
							structExpr = postfixOperand(structExpr)
						}

						if coreParam {
							structExpr = corePointerBox(memberOperand(base, structExpr))
						}

						// A pointer *parameter* is deref'd to a value alias (`ref var s = ref Ꮡs.Value`),
						// so its box is `Ꮡs` — field-ref through the box. A pointer *local* or a
						// pointer *field* already holds/yields the box directly, so it is used as-is.
						// The box keeps the RAW parameter name: a collision/shadow-renamed param `p`→`Δp`
						// is `ref var Δp = ref Ꮡp.Value`, so its box is `Ꮡp`, not `ᏑΔp` (CS0103). boxBaseName
						// yields the raw name when shadow-renamed and the sanitized name otherwise (no churn).
						//
						// Only a PLAIN `*T` parameter is deref-aliased that way: a named pointer type's
						// parameter is its generated wrapper, already the box (`P pp`, no `Ꮡpp`).
						if baseIdent, ok := base.(*ast.Ident); ok && v.identIsParameter(baseIdent) {
							if _, plain := types.Unalias(v.getType(base, false)).(*types.Pointer); plain || erasedParam {
								structExpr = AddressPrefix + v.boxBaseName(baseIdent)
							}
						}

						typeName := convertToCSTypeName(v.getAliasQualifiedTypeName(ptrType.Elem(), false))
						fieldRef := fmt.Sprintf("%s.%s%s", v.boxAccessorType(typeName, structExpr, ptrType.Elem()), AddressPrefix, v.structFieldBoxName(selectorExpr.Sel, selectorExpr.X))
						// The address property is ж<T>'s: a named pointer type's wrapper declares `of`, not it (Δof when the
						// type itself is named `of`; pointerWrapperMember).
						if _, plain := types.Unalias(v.getType(base, false)).(*types.Pointer); !plain && !erasedParam && !coreParam {
							return fmt.Sprintf("%s.%s(%s)", structExpr, v.pointerWrapperMember(v.getType(base, false), "of"), fieldRef)
						}

						return structExpr + v.fieldAddressStep(ptrType.Elem(), selectorExpr, fieldRef)
					}
				}
			}
		}

		// Check if the unary expression is an address of a structure field
		if selectorExpr, ok := unaryExpr.X.(*ast.SelectorExpr); ok {
			if _, ok := v.getType(selectorExpr.X, true).(*types.Struct); ok {
				if isRecvPointer {
					// Check if selector's target is the receiver — by OBJECT identity: a pointer
					// receiver's ident types as *T (never a bare struct), so a name match here could
					// only ever be a value-struct LOCAL shadowing the receiver name, which must keep
					// the heap-box `.of(…)` routing below, not the copy-boxing receiver form
					// (identResolvesToReceiver).
					if ident, ok := selectorExpr.X.(*ast.Ident); ok && v.identResolvesToReceiver(ident, recvName) {
						refRecv = true
					}
				}

				if refRecv {
					// For a receiver reference to a structure field, we use the "Ꮡ(StructType.Field)" syntax
					return fmt.Sprintf("%s(%s.%s)", AddressPrefix, v.convExpr(selectorExpr.X, nil), removeLeadingSanitizationMarker(v.convExpr(selectorExpr.Sel, nil)))
				} else {
					// For a structure field, we use the "ж.of(StructType.ᏑField)" syntax.
					// dynamicStructTypeName resolves anonymous struct types lifted in
					// another file of the package (e.g. `&cpu.X86.HasADX`).
					structExpr := v.convExpr(selectorExpr.X, nil)
					typeName := v.dynamicStructTypeName(selectorExpr.X)
					fieldRef := fmt.Sprintf("%s.%s%s", v.boxAccessorType(typeName, "", nil), AddressPrefix, v.structFieldBoxName(selectorExpr.Sel, selectorExpr.X))
					step := v.fieldAddressStep(v.getType(selectorExpr.X, false), selectorExpr, fieldRef)

					// When the base is itself a VALUE field reached through a pointer field —
					// `&gp.m.mLockProfile.waitTime`, base `gp.m.mLockProfile` a value field of the
					// pointer `gp.m` — recurse to take the base's address through the pointer
					// (`gp.m.of(mType.ᏑmLockProfile)`), then field-ref this level: `.of(…ᏑwaitTime)`.
					// The same applies when the base is a value field-chain rooted at a deref-aliased
					// pointer PARAMETER/RECEIVER — `&Δp.scav.index`, base `Δp.scav` rooted at the `*pageAlloc`
					// receiver — recurse through its box `Ꮡp.of(pageAlloc.Ꮡscav)`, then `.of(…Ꮡindex)`.
					// In both cases the `Ꮡ(value)` fallback would copy the chain, losing writes (atomic
					// corruption). (The single-field root `&Δp.scav` is handled directly by the receiver /
					// param-deref branches above; only the multi-level chain needs this recursion.)
					if v.exprIsValueFieldOfPointer(selectorExpr.X) || v.exprIsValueFieldOfDerefdPointerRoot(selectorExpr.X) ||
						v.exprIsValueFieldOfPointerConversion(selectorExpr.X) {
						baseAddr := v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: selectorExpr.X}, DefaultUnaryExprContext())
						return baseAddr + step
					}

					// When the base is a slice/array ELEMENT — `&p.Inst[pc].Out` (regexp's
					// onePassCopy) — its address is the element-ALIASING form the index branch
					// below renders (`Ꮡ(s, i)` for a slice, `.at<E>(i)` for an array/pointer-to-
					// array), so recurse for it and field-ref this level. The `Ꮡ(value)` fallback
					// at the end of this arm boxes a COPY of the ELEMENT, and every write through
					// the returned pointer is silently dropped — the same class the slice, array
					// and pointer-to-array branches below already call out by name (tabwriter's
					// empty lines, flate's literals-only levels 2-9, crc32's all-zero tables),
					// reached here through a promoted or ordinary FIELD of the element instead of
					// through the element itself.
					//
					// This was latent while go2cs-gen held a promoted embed in a shared `ж<T>` box:
					// the embed's reference semantics meant a copied element still pointed at the
					// origin's embedded storage, so a write through `Ꮡ(elem).of(T.ᏑPromoted)` reached
					// the real element by accident. Making an embed an INLINE field (1ae49db8a) was
					// correct and removed that accident, which is what surfaced this — regexp's
					// `p_A_Other := &p.Inst[pc].Out` stopped patching the program and
					// TestCompileOnePass lost two one-pass rewrites. That commit fixed the sibling
					// arm (a promoted pointer-receiver CALL descending a copy box); this is the
					// address-of-FIELD arm of the same defect.
					//
					// Ordered BEFORE the heap-boxed branch, which recurses identically for an
					// IndexExpr base — a boxed base reaches the same emission either way, so no
					// existing site moves.
					if indexExpr, ok := selectorExpr.X.(*ast.IndexExpr); ok && v.exprIsIndexableElement(indexExpr) {
						// A field reached through an EMBEDDED POINTER of an element of an array that has no box of its
						// own (`&r[1].e`, `r` a local array whose element embeds `*E`) lives behind that pointer, so the
						// element's copy reaches the same storage: `Ꮡ(r[1]).of(T.Ꮡe)`. Recursing for the element's address
						// named a box the array does not have (`Ꮡr.at<T>(1)`, CS0103; G's address-chain root K3).
						if selection := v.info.Selections[selectorExpr]; selection != nil && selection.Indirect() && !v.arrayOperandRoutesThroughBox(indexExpr) {
							if baseType := v.info.TypeOf(indexExpr.X); baseType != nil {
								if _, isArray := baseType.Underlying().(*types.Array); isArray {
									return fmt.Sprintf("%s(%s)%s", AddressPrefix, structExpr, step)
								}
							}
						}

						baseAddr := v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: selectorExpr.X}, DefaultUnaryExprContext())
						return baseAddr + step
					}

					// When the base is a VALUE-FIELD CHAIN over an element -- `&ah.arr[1].base.inner`, base
					// `ah.arr[1].base` -- the element arm below sees only a base that IS the index, and the
					// root arms see only the chain's root: one field past the element converted through the
					// element's address, `ah.at(arrs.Ꮡsh, 1).Ꮡmu`, but from the second field on the base
					// matched nothing and the `Ꮡ(value)` fallback boxed a COPY of `ah.arr[1].base`. A box
					// method's write through it was lost, a lock taken on it was not held, and a method that
					// stored its receiver kept a pointer to the copy. Recurse for the base's address, which
					// reaches the element's own aliasing form, and field-ref this level.
					if v.valueFieldChainRootsAtIndexableElement(selectorExpr.X) {
						// The field itself may lie behind an EMBEDDED POINTER (`&r[1].mid.n`, `mid` embedding `*Base`), and
						// the chain under it may have no box, since the address leaves the local through that pointer. A
						// copy of the base shares the pointer, as in the element arm above: `Ꮡ(r[1].mid).of(Mid.Ꮡn)`.
						if selection := v.info.Selections[selectorExpr]; selection != nil && selection.Indirect() && !v.arrayOperandRoutesThroughBox(selectorExpr.X) {
							return fmt.Sprintf("%s(%s)%s", AddressPrefix, structExpr, step)
						}

						baseAddr := v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: selectorExpr.X}, DefaultUnaryExprContext())
						return baseAddr + step
					}

					// A field of ANOTHER package's exported var -- `&lib.S.N`, `&lib.S.Inner.F`, or the
					// receiver of a pointer-receiver call through the field (`lib.S.WG.Add(1)`). The owner
					// boxes the var (markExportedBoxOnlyGlobals), so the field reference roots on that box:
					// recurse for the base's address (`&lib.S` is the cross-package arm's `lib.ᏑS`) and
					// field-ref this level, `lib.ᏑS.of(lib.Holder.ᏑN)`. The `Ꮡ(value).of(...)` fallback
					// below takes the field of a COPY: a write through it is lost, and two calls take two
					// different copies (`lib.S.WG.Add(1); lib.S.WG.Done()` panicked "sync: negative
					// WaitGroup counter", CrossPackageExportedVarAddress).
					if v.rootsAtImportedBoxedGlobal(selectorExpr.X) {
						baseAddr := v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: selectorExpr.X}, DefaultUnaryExprContext())
						return baseAddr + step
					}

					if v.isHeapBoxedExpr(selectorExpr.X) {
						// When the base is itself a nested field selector or an array/slice index —
						// `&work.sweepWaiters.lock` (field of a field) or `&stackpool[i].item.mu`
						// (field of an indexed element) of a boxed global — recurse to build the base's
						// address through `.of(...)` / `.at<T>(i)` chaining, e.g.
						// `Ꮡwork.of(workType.ᏑsweepWaiters).of(…Ꮡlock)` /
						// `Ꮡstackpool.at<T>(i).of(…Ꮡmu)`. Prefixing `Ꮡ` onto `work.sweepWaiters` /
						// `stackpool[i]` instead binds to the box variable (`Ꮡwork` / `Ꮡstackpool`,
						// whose value has no such member / no indexer) → CS1061 / CS0021.
						switch selectorExpr.X.(type) {
						case *ast.SelectorExpr, *ast.IndexExpr:
							baseAddr := v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: selectorExpr.X}, DefaultUnaryExprContext())
							return baseAddr + step
						}

						// The operand already has a heap-boxed pointer companion (e.g. an
						// escaping local `Ꮡs`): use the identifier form "Ꮡs.of(...)". A LOCAL's
						// box keeps the RAW identifier name — a collision-renamed local (`slice`
						// → `Δslice`, reflect SliceOf) declares `ref heap<T>(out var Ꮡslice)`,
						// so the companion is `Ꮡslice`, not `ᏑΔslice` (CS0103 ×2). An addressed
						// GLOBAL is the OPPOSITE: its static box companion is declared with the
						// renamed identifier (runtime's `var sweep sweepdata` Δ-renames to
						// `Δsweep` and boxes as `ᏑΔsweep`), so a global keeps the rendered name.
						boxExpr := structExpr

						if baseIdent, ok := selectorExpr.X.(*ast.Ident); ok {
							if obj := v.info.ObjectOf(baseIdent); obj != nil && (obj.Pkg() == nil || obj.Parent() != obj.Pkg().Scope()) {
								boxExpr = v.boxBaseName(baseIdent)
							} else {
								boxExpr = v.globalBoxOperand(baseIdent, boxExpr)
							}
						}

						return AddressPrefix + boxExpr + step
					}

					// When the base lives behind a pointer its chain crosses -- a field promoted through an
					// embedded pointer (`&r.e.f`), a map's pointer value (`&m[k].f.g`), a slice element
					// under a pointer (`&(*p)[i].f.g`) -- take the base's own address through that hop and
					// field-ref this level. The `Ꮡ(value)` fallback below boxes a COPY of the base, so the
					// write lands in the copy (the address-chain hunt's A1).
					if v.addressBaseCrossesPointerHop(selectorExpr.X) {
						// When the base's OWN selection is the hop -- `r.e` promoted through an embedded `*E`
						// -- a copy of the base's base shares that pointer, and everything past it lives in
						// the pointee: `Ꮡ(r).of(Outer.Ꮡe)` is the real `e`. Stopping there keeps the address
						// off whatever holds `r` (an array element of a local the source never addresses has
						// no box to name). A base's base that is itself a POINTER (`m[k].e`, `mk().e`) is not
						// copied: the recursion below reaches the pointer arm, `m[k].of(Outer.Ꮡe)`.
						if inner, ok := ast.Unparen(selectorExpr.X).(*ast.SelectorExpr); ok {
							_, innerBaseIsPointer := types.Unalias(v.getType(inner.X, false)).Underlying().(*types.Pointer)

							if selection := v.info.Selections[inner]; !innerBaseIsPointer && selection != nil && selectionCrossesEmbeddedPointer(selection) {
								innerTypeName := v.dynamicStructTypeName(inner.X)
								innerFieldRef := fmt.Sprintf("%s.%s%s", v.boxAccessorType(innerTypeName, "", nil), AddressPrefix, v.structFieldBoxName(inner.Sel, inner.X))
								innerStep := v.fieldAddressStep(v.getType(inner.X, false), inner, innerFieldRef)
								addr := fmt.Sprintf("%s(%s)%s%s", AddressPrefix, v.convExpr(inner.X, nil), innerStep, step)
								v.addressPointerHopNode = selectorExpr

								return addr
							}
						}

						baseAddr := v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: selectorExpr.X}, DefaultUnaryExprContext())
						v.addressPointerHopNode = selectorExpr // after the base, which may record its own hop

						return baseAddr + step
					}

					// The operand is an addressable value with no pointer companion (e.g.
					// a package-global struct var): construct the pointer on the fly with
					// the "Ꮡ(value).of(...)" call form (mirrors the whole-value case below).
					return fmt.Sprintf("%s(%s)%s", AddressPrefix, structExpr, step)
				}
			}
		}

		// Check if the unary expression is an address of an indexed array or slice
		if indexExpr, ok := unaryExpr.X.(*ast.IndexExpr); ok {
			exprType := v.getType(indexExpr.X, true)
			ident := getIdentifier(indexExpr.X)
			// An element of a TYPE PARAMETER's array is aliased through the array's box, `Ꮡa.at<E>(i)`: see
			// coreArrayElementBox.
			if box, elem, ok := v.coreArrayElementBox(indexExpr.X); ok {
				return fmt.Sprintf("%s.at<%s>(%s)", box, v.getCSharpTypeName(elem), v.convArrayIndex(indexExpr.Index))
			}

			// An element of a TYPE PARAMETER's slice, `&s[i]` with `[S ~[]E]`, is aliased as a plain slice's is, by
			// `Ꮡ(s, i)` over the ISlice<E> the parameter is constrained to. Its underlying type is its constraint, so
			// the slice branch below does not see it, and the naive fallback boxed a COPY of the element
			// (`Ꮡ(s[i])`): every write through the pointer was lost.
			if v.isTypeParamSlice(indexExpr.X) {
				return fmt.Sprintf("%s(%s, %s)", AddressPrefix, v.convExpr(indexExpr.X, nil), v.fullValueIndexOperand(indexExpr.Index))
			}

			// `&t[i]` where t is a POINTER to an ARRAY (Go auto-derefs the index — `(*t)[i]`): the
			// element lives in the pointed-to array on the heap. `t` already IS the `ж<[N]E>` box,
			// so alias the element THROUGH THE BOX with `t.at<E>(i)` — ж's `at` materializes the
			// lazy array backing on the REAL storage first, then returns an element pointer over the
			// shared backing. The naive fallback further below boxes `Ꮡ(t.Value[i])` — a COPY of the
			// element — silently dropping every write through the returned pointer (hash/crc32
			// slicingMakeTable's `simplePopulateTable(poly, &t[0])` left the CRC tables all-zeros —
			// TestGolden/TestSlicing). A pointer-to-SLICE cannot reach here (Go does not auto-deref
			// `*[]E` for indexing; it is written `(*t)[i]`, a StarExpr the slice branch handles).
			ptr, isPtr := types.Unalias(exprType).(*types.Pointer)

			// A type parameter whose type is a pointer to an array, erased (`[P *[3]int]`, rendered ж<[N]E>) or with one
			// core pointer type (`[P ~*[3]int]`, an ICorePointer whose Box is the ж<[N]E>), aliases the element through
			// that box the same way. Its underlying type is its constraint, so the test above does not see it, and the
			// naive fallback boxed a COPY of the element (`Ꮡ(p[1])`, `Ꮡ(p.Value[1])`): a write through it was lost.
			corePointerBase := false

			if !isPtr {
				xType := v.getType(indexExpr.X, false)

				if ptr, isPtr = v.paramPointerType(xType); !isPtr {
					ptr, isPtr = v.unerasedCorePointerType(xType)
					corePointerBase = isPtr
				}
			}

			if isPtr {
				if arrayType, isArray := pointerArrayCore(ptr); isArray {
					// The pointer RECEIVER is the one base with NO box to go through: a Go pointer
					// receiver renders as `this ref T recv`, so `recv.at<E>(i)` names a member the
					// value does not have (CS1061). It needs no box — a named fixed-array type is
					// generated as `IArray<E>` over a shared backing `E[]`, so the two-arg
					// element-aliasing overload aliases correctly on the wrapper itself. Exactly the
					// treatment the receiver's array FIELD already gets in the array branch below,
					// for the same reason. (A deref-aliased pointer PARAMETER and a box-valued LOCAL
					// both DO have a box and keep the `.at<E>(i)` form.)
					//
					// Reached only since `&recv[i].field` began recursing here for its base — before
					// that it took the struct-field arm's `Ꮡ(value)` fallback, a box over a COPY of
					// the element, which is what made runtime-shaped `semtable.rootFor` (`&t[i].root`)
					// hand every caller a pointer into a throwaway copy.
					//
					// The base must be the receiver IDENTIFIER ITSELF, not merely rooted at it — the
					// same object-identity-vs-root-identifier rule the slice and array branches below
					// state, and for the same reason inverted: `getIdentifier` walks a selector chain
					// to its root, so `&p.chunks[l1][l2]` (runtime's pageAlloc.chunkOf) and
					// `&u.inlTree[uf.index]` (symtabinl) report the receiver as their root while their
					// actual base — a pointer-to-array FIELD — is a genuine `ж<[N]E>` rvalue that DOES
					// have a box and must keep `.at<E>(i)`. Boxing those through the two-arg overload
					// hands it a `ж<array<E>>` where it wants an `IArray<E>`, which does not bind.
					//
					// The receiver may be parenthesized: a call's `(r)[1].Inc()` reaches here as `&(r)[1]`
					// (the parse removes the parentheses only from an `&` the source writes).
					baseIsRecvIdent := false
					if baseIdent, isIdent := ast.Unparen(indexExpr.X).(*ast.Ident); isIdent {
						baseIsRecvIdent = isRecvPointer && v.identResolvesToReceiver(baseIdent, recvName)
					}

					if baseIsRecvIdent {
						// ...but a NAMED array wrapper's backing is LAZY, so the by-value overload
						// would materialize it on the call site's boxing temp and leave the receiver's
						// storage virgin — `semtable.rootFor` handed every caller a pointer into a
						// throwaway 251-entry array, so every semaphore-queue mutation through it was
						// lost. `.Value` runs the wrapper's own mutating getter against the REAL
						// storage first (see lazyArrayBackingProjection).
						return fmt.Sprintf("%s(%s%s, %s)", AddressPrefix, v.convExpr(indexExpr.X, nil), v.lazyArrayBackingProjection(ptr.Elem()), v.fullValueIndexOperand(indexExpr.Index))
					}

					elemCSType := v.scopeCheckedCSTypeName(arrayType.Elem())
					// Render the base in POINTER context so it yields the `ж<[N]E>` BOX (`Ꮡtab` for a
					// deref-aliased pointer PARAMETER, or the box-valued LOCAL `t` from `@new`), not the
					// deref value alias `tab` (a bare `[N]E` value has no `at`, CS1061).
					boxIdentContext := DefaultIdentContext()
					boxIdentContext.isPointer = true

					// A core pointer type parameter's box is its Box, `(p?.Box).at<E>(i)`.
					if corePointerBase {
						return fmt.Sprintf("%s.at<%s>(%s)", corePointerBox(memberOperand(indexExpr.X, v.convExpr(indexExpr.X, nil))), elemCSType, v.convArrayIndex(indexExpr.Index))
					}

					// A NAMED pointer-to-array type itself named `at` declares the member as Δat (pointerWrapperMember).
					return fmt.Sprintf("%s.%s<%s>(%s)", v.parenthesizeConversionBase(indexExpr.X, v.convExpr(indexExpr.X, []ExprContext{boxIdentContext})), v.pointerWrapperMember(v.getType(indexExpr.X, false), "at"), elemCSType, v.convArrayIndex(indexExpr.Index))
				}
			}

			// Object identity, not name: a slice/array LOCAL shadowing the receiver name must
			// keep the element-aliasing `Ꮡ(x, index)` form below — the receiver form `Ꮡ(x[i])`
			// boxes a COPY of the element, silently dropping writes (identResolvesToReceiver).
			if ident != nil && isRecvPointer && v.identResolvesToReceiver(ident, recvName) {
				// Index target is an identifier matching the receiver name
				refRecv = true
			}

			// The slice element-address form applies to ANY slice-typed base expression, not just a
			// bare identifier: a method-CALL result (`&b.stk()[0]`, runtime mprof.go — `b` a pointer
			// local, so `getIdentifier` is nil) previously fell through to the ARRAY branch below
			// (a slice's type name also starts with "["), whose naive fallback textually prefixed
			// `Ꮡ` onto the postfix chain — `Ꮡb.stk().at<uintptr>(0)` binds as `(Ꮡb).stk()…`,
			// referencing a box that does not exist (CS0103).
			if _, ok := exprType.Underlying().(*types.Slice); ok {
				// refRecv is computed from the ROOT identifier of the index base (getIdentifier walks
				// selector chains), so a slice FIELD of the receiver — `&b.lines[i]`, whose base
				// `b.lines` roots at the receiver `b` — matches it too. But the receiver copy-form
				// `Ꮡ(b.lines[i])` boxes a COPY of the element via `Ꮡ(T)` and silently drops writes
				// back through the pointer: tabwriter's terminateCell does `line := &b.lines[len-1];
				// *line = append(*line, c)`, and the append's length write never lands in b.lines, so
				// every line stays empty (empty formatted output). The copy-form is valid ONLY when the
				// receiver is DIRECTLY the slice (`indexExpr.X` is the bare receiver ident); any other
				// slice base — a field, a call result, a local — must use the element-aliasing two-arg
				// `Ꮡ(x, index)` form, which shares the backing array (see ж.ValueSlot's array-index ref).
				_, indexBaseIsRecvIdent := indexExpr.X.(*ast.Ident)

				if refRecv && indexBaseIsRecvIdent {
					// For a receiver reference to a slice, we use the "Ꮡ(slice[index])" syntax
					return fmt.Sprintf("%s(%s[%s])", AddressPrefix, v.convExpr(indexExpr.X, nil), v.convExpr(indexExpr.Index, nil))
				}
				// For address of an indexed reference into slice we use the "Ꮡ(x, index)" syntax.
				// The golib element-address overloads take `int`/`nint`, so an unsigned/wide index
				// (`&pclntable[funcoff]`, funcoff uint32) is cast to int (CS1503 otherwise).
				return fmt.Sprintf("%s(%s, %s)", AddressPrefix, v.convExpr(indexExpr.X, nil), v.fullValueIndexOperand(indexExpr.Index))
			}

			typeName := v.getAliasQualifiedTypeName(exprType, false)

			if strings.HasPrefix(typeName, "[") {
				// Same object-identity rule the slice branch above applies, for the same reason:
				// refRecv is computed from the ROOT identifier, so an array FIELD of the receiver —
				// `&d.hashHead[h]`, rooting at the receiver `d` — matched it too and took the copy-
				// form. `Ꮡ(d.hashHead[h])` binds the one-arg `Ꮡ(T)` overload, which boxes a COPY
				// of the ELEMENT, so every write through the pointer is silently dropped: flate's
				// deflate() does `hh := &d.hashHead[hash&hashMask]; … *hh = uint32(d.index +
				// d.hashOffset)`, the hash heads stayed all-zero, findMatch was never reached (its
				// `d.chainHead-d.hashOffset >= minIndex` guard fails at 0-1), and levels 2-9 emitted
				// LITERALS ONLY — valid deflate streams ~2.3x larger than Go's (a 256x256 PNG went
				// 36,760 -> 134,644 bytes). The copy-form is valid ONLY when the receiver is DIRECTLY
				// the array (`indexExpr.X` is the bare receiver ident); any other array base must take
				// an element-aliasing form that shares the backing storage. Mirrors the pointer-to-
				// array case at the top of this branch (crc32's all-zero slicing tables) and the slice
				// case (tabwriter's empty lines).
				_, indexBaseIsRecvIdent := indexExpr.X.(*ast.Ident)

				if refRecv {
					if indexBaseIsRecvIdent {
						// For a receiver reference to an array, we use the "Ꮡ(array[index])" syntax
						return fmt.Sprintf("%s(%s[%s])", AddressPrefix, v.convExpr(indexExpr.X, nil), v.convExpr(indexExpr.Index, nil))
					}

					// An array FIELD of the receiver takes the same element-aliasing two-arg form the
					// slice branch uses, NOT the `.of(field)`/`.at<T>(i)` box machinery below: that route
					// fires on `baseIsPointer` (the Go receiver type IS `*T`), but a Go pointer receiver
					// renders as `this ref T recv`, which has NO box companion — so it emitted `Ꮡr.of(…)`
					// for `&r.Ints[reg]` (internal/abi) and every other ref-receiver field, CS0103. The
					// two-arg overload needs no box and aliases correctly regardless: `array<T>` is a
					// readonly struct wrapping an eagerly-allocated `T[]`, so evaluating the field copies
					// only the wrapper and the copy SHARES element storage (same reasoning as the
					// array-PARAMETER case below) — EXCEPT when the field's type is a NAMED array,
					// whose wrapper allocates its backing lazily and would materialize it on that
					// copy. `.Value` materializes in place first; see lazyArrayBackingProjection.
					return fmt.Sprintf("%s(%s%s, %s)", AddressPrefix, v.convExpr(indexExpr.X, nil), v.lazyArrayBackingProjection(v.getType(indexExpr.X, false)), v.fullValueIndexOperand(indexExpr.Index))
				} else {
					// For an indexed reference into an array, we use the "ж.at<T>(index)" syntax.
					// Prefer the readable file-local package alias for the element type
					// (`.at<atomic.Int32>`) when this file imports the element's package, falling back
					// to the FULLY-QUALIFIED (namespace-rooted) form otherwise: `.at<@internal.runtime.
					// atomic_package.Pointer<…>>` resolves inside `namespace go;` without a `using
					// <pkg>` alias, which the calling file may not import (a Go file can index an
					// atomic-typed array field of a struct without ever naming the element type → no
					// `using atomic` → CS0246). getScopeCheckedTypeName makes that choice per cross-package
					// type. A current-package or basic element renders identically (no churn).
					goFullTypeName := v.getScopeCheckedTypeName(exprType)
					csTypeName := convertToCSTypeName(goFullTypeName[strings.Index(goFullTypeName, "]")+1:])

					// An ANONYMOUS-struct element is lifted to a synthesized name keyed by the element
					// EXPRESSION (e.g. `mheap.central[i]` → `mheap_central`), which neither the
					// array-type-name string-parse nor getCSharpTypeName(type) recovers — a complex element
					// (e.g. a `pad [const]byte` field) renders as a raw/malformed `struct{…}` (invalid
					// C# → masking parse error). Resolve it through dynamicStructTypeName(indexExpr),
					// the same per-expression registry the `.of(…)` field path uses.
					if arrayType, ok := exprType.Underlying().(*types.Array); ok {
						if _, isStruct := arrayType.Elem().Underlying().(*types.Struct); isStruct {
							if _, isNamed := arrayType.Elem().(*types.Named); !isNamed {
								if lifted := v.dynamicStructTypeName(indexExpr); lifted != "" {
									csTypeName = lifted
								}
							}
						}
					}

					// When the array is a FIELD of a heap-boxed value — `&trace.stackTab[i]` where
					// `trace` is an address-taken global — or a field of a POINTER — `&mp.future[i]`
					// where `mp` is a `*memRecord` — its address must go through the box-field accessor,
					// not a naive `Ꮡ` prefix on `mp.future` (which binds to `Ꮡ(~mp)`, whose box value
					// type has no `future` → CS1061). Take the array field's address recursively, which
					// renders `mp.of(memRecord.Ꮡfuture)` / `Ꮡtrace.of(…ᏑstackTab)`, then index it with
					// `.at<T>(i)`.
					if sel, ok := indexExpr.X.(*ast.SelectorExpr); ok {
						baseIsPointer := false

						if baseType := v.info.TypeOf(sel.X); baseType != nil {
							_, baseIsPointer = baseType.Underlying().(*types.Pointer)
						}

						// The base check must see through NESTED value fields to the chain ROOT:
						// `&pp.wbBuf.buf[0]` (runtime mwbbuf.go) roots at the pointer `pp` through the
						// value field `wbBuf` — the one-level check (sel.X = `pp.wbBuf`, a struct) missed
						// it and fell to the naive `Ꮡ` prefix (`Ꮡpp.wbBuf…`, CS1061 on the box). The
						// recursive `&field` machinery below already renders multi-hop of-chains
						// (`pp.of(Δp.ᏑwbBuf).at(wbBuf.Ꮡbuf, 0)`), so route any chain whose root is a
						// pointer (or heap-boxed) through it; intermediate POINTER hops already fired the
						// one-level check on their own segment.
						chainRootIsPointer := false

						if !baseIsPointer {
							root := ast.Expr(sel.X)

							for {
								if inner, ok := root.(*ast.SelectorExpr); ok {
									root = inner.X
									continue
								}

								break
							}

							if rootType := v.info.TypeOf(root); rootType != nil {
								_, chainRootIsPointer = rootType.Underlying().(*types.Pointer)
							}

							// A chain rooted at the dereference of a type parameter with a core pointer type,
							// `&(*p).arr[1]` (Go has no `p.arr` for a type parameter), roots on that pointer's box,
							// `(p?.Box).at(holder.Ꮡarr, 1)`, as `&(*p).f` does (typeParamPointerToStruct). It fell
							// to the naive form below, `Ꮡ(p.Value).arr.at<nint>(1)`: the address of a copy's
							// field, and `at` on an array value (CS1061).
							if star, ok := ast.Unparen(root).(*ast.StarExpr); ok && !chainRootIsPointer {
								chainRootIsPointer = v.typeParamPointerToStruct(star.X)
							}
						}

						// An array that IS, or is a value field of, ANOTHER package's exported var
						// (`&lib.Arr[1]`, `&lib.S.Arr[i]`) roots on the owner's box the same way: the
						// recursion renders `lib.ᏑArr` (the cross-package arm) or `lib.ᏑS.of(…ᏑArr)`. Its
						// base `lib` is a package name, which neither pointer check above can see, so it
						// fell to the naive fallback at the end of this branch, `Ꮡlib.Arr.at<E>(i)`, a name
						// nothing declares (CS0103, CrossPackageExportedVarAddress).
						// A chain rooted at an index of a marked C struct (`&s[i].arr[j]`, door B) roots on the element's box.
						if v.isHeapBoxedExpr(sel) || baseIsPointer || chainRootIsPointer || v.rootsAtImportedBoxedGlobal(sel) || cgoStructIndexRoot(sel) || v.arrayOperandRoutesThroughBox(sel) {
							// The field's address stays the accessor's view, the fusion below takes its accessor
							// (fieldAddressFused); a level below it may read its address property.
							outerFused := v.fieldAddressFused
							v.fieldAddressFused = sel
							arrayAddr := v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: indexExpr.X}, DefaultUnaryExprContext())
							v.fieldAddressFused = outerFused
							index := v.convArrayIndex(indexExpr.Index)

							// Combine the field-address `of(field)` with the element-address into a single
							// `base.at(field, i)` call. The combined golib overload INFERS the element type
							// from the field accessor, dropping the explicit `.at<E>(i)` type argument — so
							// `Ꮡx.of(counters.Ꮡc).at<atomic.Int32>(0)` becomes `Ꮡx.at(counters.Ꮡc, 0)`.
							// arrayAddr is the recursively-rendered field address `base.of(Type.Ꮡfield)`;
							// rewrite its trailing `.of(field)` only when the field segment is parenthesis-
							// free (a plain `Type.Ꮡfield` accessor), so the final `)` provably matches the
							// last `.of(`. Any other shape falls back to the explicit chained form.
							// A NAMED array field (`type Arr [2]S; f Arr`) gives the fused overload no element type to infer
							// from its accessor (`Ꮡr.at(R.Ꮡf, 1)`, CS0411; G's address-chain root K1), so it keeps the explicit
							// `Ꮡr.of(R.Ꮡf).at<S>(1)` form below.
							_, fieldIsNamedArray := types.Unalias(v.getType(indexExpr.X, false)).(*types.Named)

							if ofIndex := strings.LastIndex(arrayAddr, ".of("); !fieldIsNamedArray && ofIndex != -1 && strings.HasSuffix(arrayAddr, ")") {
								field := arrayAddr[ofIndex+len(".of(") : len(arrayAddr)-1]

								if !strings.ContainsAny(field, "()") {
									base := arrayAddr[:ofIndex]
									return fmt.Sprintf("%s.at(%s, %s)", base, field, index)
								}
							}

							return fmt.Sprintf("%s.at<%s>(%s)", arrayAddr, csTypeName, index)
						}
					}

					// A NESTED index base — `&cache.entries[ck][i]` (runtime symtab.go), a 2-D array
					// reached through a pointer — is an *ast.IndexExpr*, not a SelectorExpr, so the
					// field-routing above never sees it. When its own element address routes through the
					// box machinery (recursively: `(~cache).entries[ck]` → `cache.at(pcvalueCache.Ꮡentries,
					// ck)`), chain the outer element address onto it the same way; a plain value 2-D index
					// keeps the naive form below (no churn).
					if innerIndex, ok := indexExpr.X.(*ast.IndexExpr); ok {
						innerNeedsBoxRouting := false

						if innerSel, ok := innerIndex.X.(*ast.SelectorExpr); ok {
							root := ast.Expr(innerSel.X)

							for {
								if inner, ok := root.(*ast.SelectorExpr); ok {
									root = inner.X
									continue
								}

								break
							}

							if rootType := v.info.TypeOf(root); rootType != nil {
								_, innerNeedsBoxRouting = rootType.Underlying().(*types.Pointer)
							}

							if !innerNeedsBoxRouting {
								innerNeedsBoxRouting = v.isHeapBoxedExpr(innerSel)
							}
						} else if innerIdent, ok := innerIndex.X.(*ast.Ident); ok {
							// The inner base can also be a bare heap-escaped IDENT rather than a
							// selector — `&ack[me][i%3]` over a `[2][3]int32` local captured by a
							// goroutine literal. Its own element address now routes through the box
							// (`Ꮡack.at<array<int32>>(me)`), so the OUTER element address must chain
							// onto that; without this the pair fell to the naive prefix and emitted
							// `ᏑᏑack.Value[me].at<int32>(…)` — CS0103, the 2-D sibling of the
							// single-index case below.
							if obj := v.info.ObjectOf(innerIdent); obj != nil && v.identEscapesHeap[obj] {
								innerNeedsBoxRouting = true
							}
						}

						if !innerNeedsBoxRouting {
							// The inner index itself: a SLICE element (`&r[1][1]` over a slice of arrays) is its own box.
							innerNeedsBoxRouting = v.arrayOperandRoutesThroughBox(innerIndex)
						}

						if innerNeedsBoxRouting {
							arrayAddr := v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: indexExpr.X}, DefaultUnaryExprContext())
							return fmt.Sprintf("%s.at<%s>(%s)", arrayAddr, csTypeName, v.convArrayIndex(indexExpr.Index))
						}
					}

					// An ARRAY-typed PARAMETER has no heap box: params are cloned by value in the
					// preamble (`value = value.Clone();`) but never escape-analyzed, so the naive
					// box prefix names a box that does not exist (`Ꮡvalue`, CS0103 — syscall
					// SetsockoptInet4Addr, `&value[0]` on `value [4]byte`). Box a COPY of the
					// wrapper struct instead: `Ꮡ(value).at<byte>(0)` — array<T> wraps a T[]
					// reference, so the copy SHARES element storage with the cloned parameter and
					// element reads/writes through the pointer stay behaviorally correct.
					if ident, ok := indexExpr.X.(*ast.Ident); ok && v.identIsParameter(ident) {
						if obj := v.info.ObjectOf(ident); obj == nil || !v.identEscapesHeap[obj] {
							return fmt.Sprintf("%s(%s).at<%s>(%s)", AddressPrefix, v.convExpr(indexExpr.X, nil), csTypeName, v.convArrayIndex(indexExpr.Index))
						}
					}

					// A heap-escaped array LOCAL owns an identity box — `ref var X = ref
					// heap<array<E>>(out var ᏑX)` — and its DEFAULT render is that box's value alias
					// (`ᏑX.Value`, the form a closure that captured it must use, since C# cannot
					// capture a ref local). Textually prefixing `Ꮡ` onto that composes two box
					// spellings into one name that was never declared: `&X[me]` inside a goroutine
					// literal emitted `ᏑᏑX.Value.at<int32>(me)` — CS0103, the same naive-prefix
					// hazard the slice and pointer-to-array branches above each record. Alias the
					// element THROUGH the box exactly as the pointer-to-array branch does: render
					// the base in POINTER context to get `ᏑX`, then `.at<E>(i)`. ж's `at` reads
					// through `Value` and returns a pointer over the SHARED backing, so writes
					// through it land in the escaped storage (a `Ꮡ(X[i])` copy-form would drop them).
					if ident, ok := indexExpr.X.(*ast.Ident); ok {
						if obj := v.info.ObjectOf(ident); obj != nil && v.identEscapesHeap[obj] {
							boxIdentContext := DefaultIdentContext()
							boxIdentContext.isPointer = true

							return fmt.Sprintf("%s.at<%s>(%s)", v.convExpr(indexExpr.X, []ExprContext{boxIdentContext}), csTypeName, v.convArrayIndex(indexExpr.Index))
						}
					}

					return fmt.Sprintf("%s%s.at<%s>(%s)", AddressPrefix, v.convExpr(indexExpr.X, nil), csTypeName, v.convArrayIndex(indexExpr.Index))
				}
			}
		}

		// Check if unary target is a pointer to a pointer. `Ꮡ(value)` boxes a COPY of the
		// pointer — acceptable only when no identity box exists. An ADDRESSED GLOBAL (or a
		// heap-escaped local) of pointer type has one (`Ꮡallm`, a ж<ж<m>>), and the copy form
		// would silently orphan writes through the double pointer (runtime proc.go's allm walk
		// REMOVES entries via `*pprev = mp.alllink` from `pprev := &allm`) — fall through to
		// the identity-box branches below for those.
		if _, ok := types.Unalias(v.getType(unaryExpr.X, true)).(*types.Pointer); ok {
			identityBoxed := false

			if ident := getIdentifier(unaryExpr.X); ident != nil {
				if v.isAddressedGlobal(ident) {
					identityBoxed = true
				} else if obj := v.info.ObjectOf(ident); obj != nil && (v.identEscapesHeap[obj] || v.pointerParamIsBoxedLocal(obj)) {
					// A pointer parameter whose own address is taken is boxed at entry (addressTakenPointerParams).
					identityBoxed = true
				}
			}

			if !identityBoxed {
				return fmt.Sprintf("%s(%s)", AddressPrefix, v.convExpr(unaryExpr.X, nil))
			}
		}

		// A package-QUALIFIED selector naming ANOTHER package's package-level VALUE var — `&pkg.V`,
		// written or synthesized for a pointer-receiver call (`syscall.ForkLock.RLock()`). The copy
		// wrap below (`Ꮡ(pkg.V)`, golib's Ꮡ<T>(T) = new StandardBox<T>(target)) boxes a COPY, so a
		// lock taken through one fresh box is released through another: measured on darwin as
		// os.Pipe's `fatal error: sync: RUnlock of unlocked RWMutex` (2026-09-03), and hidden on
		// every other platform by the hand-owned mutex's lazily shared state — a copy taken AFTER the
		// real var's first use shares it. Bind the OWNER's box when the owner's emission declares one
		// (importedGlobalIsBoxed: the owner's own predicate over the owner's own syntax), exactly as
		// the same-package path binds `ᏑForkLock`. A var the owner leaves unboxed keeps the render
		// below; the owner arm (markExportedBoxOnlyGlobals) makes that a var whose methods all have
		// a `ref T` primary, for which the box-free call is the in-place one.
		if selectorExpr, ok := unaryExpr.X.(*ast.SelectorExpr); ok && v.selectorBasePackageObj(selectorExpr) != nil {
			if varObj, ok := v.info.ObjectOf(selectorExpr.Sel).(*types.Var); ok && varObj.Pkg() != nil && varObj.Parent() == varObj.Pkg().Scope() {
				if _, isPtr := types.Unalias(varObj.Type()).(*types.Pointer); !isPtr && importedGlobalIsBoxed(varObj) {
					// The owner declares the box beside the var under the var's DECLARED name, so a var the owner
					// collision-renamed (`var Tid` beside `func (*T) Tid()`, declared `ΔTid`) is boxed `ᏑΔTid`: take the
					// renamed member from the owner's published `const:` record, as a value reference does (W13's
					// importer arm; `lib.ᏑTid` was CS0117).
					member := strings.TrimPrefix(getSanitizedIdentifier(varObj.Name()), "@")

					if renamed, ok := v.foreignRenamedValueMember(varObj); ok {
						member = renamed
					}

					return fmt.Sprintf("%s.%s%s", v.convExpr(selectorExpr.X, nil), AddressPrefix, member)
				}
			}
		}

		// Check if unary target is not a variable or a field
		if _, ok := unaryExpr.X.(*ast.Ident); !ok {
			// Thread the enclosing statement's hoist target into the operand — a
			// `&composite` with a func-literal FIELD value otherwise dumps its capture
			// decls inline in the ctor argument list (elf file.go, CS1003 ×6).
			var xContexts []ExprContext

			if context.deferredDecls != nil {
				hoistLambdaContext := DefaultLambdaContext()
				hoistLambdaContext.deferredDecls = context.deferredDecls
				xContexts = []ExprContext{hoistLambdaContext}
			}

			return fmt.Sprintf("%s(%s)", AddressPrefix, v.convExpr(unaryExpr.X, xContexts))
		}

		var hasHeapBox bool
		ident := getIdentifier(unaryExpr.X)

		obj := v.info.Defs[ident]

		if obj == nil {
			obj = v.info.Uses[ident]
		}

		if obj != nil {
			hasHeapBox = v.identHasHeapBox(obj, v.getIdentType(ident))
		}

		// A package-level var whose address is taken is backed by a heap box, so its
		// "Ꮡname" companion already exists — reference it directly rather than boxing a copy.
		// Strip a leading '@' keyword-escape: the box name is `Ꮡ`+raw (e.g. `Ꮡbase`), since
		// `Ꮡ@base` is not a valid identifier (a '@' is only valid as a leading prefix).
		if v.isAddressedGlobal(ident) {
			return AddressPrefix + strings.TrimPrefix(v.globalBoxOperand(ident, v.convExpr(unaryExpr.X, nil)), "@")
		}

		if hasHeapBox {
			// If the variable escapes to heap, its `Ꮡname` box already exists. The box keeps the
			// RAW Go name (`ref var Δp = ref heap(new T(), out var Ꮡp)`), so reference it by the raw
			// name — `convExpr` yields the shadow-renamed value alias (`Δp`), giving `ᏑΔp` which is
			// not in scope (CS0103). boxBaseName is a no-op when nothing is shadow-renamed (no churn).
			return AddressPrefix + v.boxBaseName(ident)
		}

		// Otherwise, call the address of function to get a pointer reference
		return fmt.Sprintf("%s(%s)", AddressPrefix, v.convExpr(unaryExpr.X, nil))
	}

	if unaryExpr.Op == token.ARROW {
		// A receive from a TYPE PARAMETER with a channel core (`[C ~chan E]`): C is constrained to IChannel<E>, which
		// declares the typed receive and its comma-ok twin, so it takes the method form. The operator form needs a
		// channel<T> and cannot bind a type parameter.
		if tp, ok := types.Unalias(v.getType(unaryExpr.X, false)).(*types.TypeParam); ok && typeParamChanCore(tp) != nil {
			var tupleResult string

			if context.isTupleResult {
				tupleResult = OverloadDiscriminator
			}

			return fmt.Sprintf("%s.Receive(%s)", v.convExpr(unaryExpr.X, nil), tupleResult)
		}

		// Check if the unary expression is channel receive operation
		if _, ok := v.getType(unaryExpr.X, true).(*types.Chan); ok {
			var tupleResult string

			if v.chanOperatorSpelling(unaryExpr.X) {
				if context.isTupleResult {
					tupleResult = ", " + OverloadDiscriminator
				}

				// A NAMED channel operand names the element type explicitly — generic
				// inference cannot see through the wrapper (see namedChanElemTypeArg).
				return fmt.Sprintf("%s%s(%s%s)", ChannelLeftOp, v.namedChanElemTypeArg(unaryExpr.X), v.convExpr(unaryExpr.X, nil), tupleResult)
			}

			if context.isTupleResult {
				tupleResult = OverloadDiscriminator
			}

			return fmt.Sprintf("%s.Receive(%s)", v.convExpr(unaryExpr.X, nil), tupleResult)
		}
	}

	if unaryExpr.Op == token.XOR {
		operand := v.convExpr(unaryExpr.X, nil)

		// `^T(0)` — the all-ones idiom (os exec_windows' `^syscall.Handle(0)`): the constant
		// conversion folds to the bare literal, so `~0` loses the named type where the
		// parameter needs T (CS1503 ×2). Re-impose the named wrapper on a CONSTANT operand;
		// a plain-basic constant keeps the bare form (no churn).
		if tv, ok := v.info.Types[unaryExpr.X]; ok && tv.Value != nil {
			if named, ok := types.Unalias(tv.Type).(*types.Named); ok {
				if _, isBasic := named.Underlying().(*types.Basic); isBasic {
					return fmt.Sprintf("~((%s)%s)", v.getCSharpTypeName(named), operand)
				}
			}
		}

		// Go's `^x` has x's OWN type, so for a sub-int UNSIGNED type the complement wraps to that
		// width: `^uint16(5)` is 65530. C# promotes `byte`/`ushort` to `int` before applying `~`,
		// making the same expression -6 — identical in the low 16 bits, but every WIDENING use
		// then carries the sign bits. compress/flate's stored-block header is exactly that shape:
		// `writeBits(int32(^uint16(length)), 16)` became `writeBits((int32)(~(uint16)length), 16)`,
		// and writeBits' `bits |= uint64(b) << nbits` sign-extended the negative int across the
		// whole 64-bit accumulator, so every level-0 (NoCompression) stream was garbage and the
		// decoder rejected it ("flate: corrupt input before offset 59"). Truncate back to the
		// operand's own type.
		//
		// Only unsigned uint8/uint16 need this. A SIGNED narrow type is already value-correct
		// (C#'s `~` of a sign-extended operand equals the sign-extended Go result), and every type
		// at least 32 bits wide (`uint`, `uint32`, `uint64`, `uintptr`, the signed widths) keeps
		// its own type under C#'s `~`. A NAMED type routes through its golib wrapper's operator.
		if basic, isBasic := types.Unalias(v.getType(unaryExpr.X, false)).(*types.Basic); isBasic {
			if basic.Kind() == types.Uint8 || basic.Kind() == types.Uint16 {
				// A CONSTANT operand makes the whole thing a C# constant expression, and a
				// narrowing constant conversion is CHECKED at compile time: `~(ushort)0` promotes
				// to the `int` -1, and `(ushort)(-1)` is a hard CS0221 however correct the runtime
				// truncation would be. The all-ones idiom is exactly that shape —
				// dnsmessage's `int(^uint16(0))` bounds check, ×7 — so state `unchecked` there.
				// A variable operand needs nothing: C#'s default context is already unchecked, and
				// the extra keyword would only add noise at flate's `^uint16(length)` sites.
				if tv, ok := v.info.Types[unaryExpr.X]; ok && tv.Value != nil {
					return fmt.Sprintf("unchecked((%s)(~%s))", convertToCSTypeName(v.getAliasQualifiedTypeName(basic, false)), operand)
				}

				return fmt.Sprintf("((%s)(~%s))", convertToCSTypeName(v.getAliasQualifiedTypeName(basic, false)), operand)
			}
		}

		return "~" + operand
	}

	// A negated integer-valued float constant used in an integer context — `math.Inf(-1.0)`,
	// where Inf takes an int — must emit the integer form (`-1`), not `-1.0D` (CS1503). The
	// inner literal alone looks like a float (the conversion happens at the unary level), so this
	// mirrors the convBasicLit FLOAT case but keyed off the unary expression's resolved type.
	if unaryExpr.Op == token.SUB {
		if lit, ok := unaryExpr.X.(*ast.BasicLit); ok && lit.Kind == token.FLOAT {
			if tv, ok := v.info.Types[unaryExpr]; ok && tv.Type != nil && tv.Value != nil {
				if basic, ok := tv.Type.Underlying().(*types.Basic); ok && basic.Info()&types.IsInteger != 0 {
					return tv.Value.ExactString()
				}
			}
		}
	}

	// Go folds `-literal` into ONE constant, but convBasicLit classifies the POSITIVE operand
	// alone: `[]int32{-2147483648}` sees 2147483648 > MaxInt32 → `-(nint)2147483648L`, which has
	// no implicit conversion back to int32 (CS0266, internal/fuzz mutator's interesting32), and
	// the int64 minimum's operand routes through the unsigned branch to `-(nuint)…UL`, where C#
	// does not even define unary minus (CS0023). Classify the range on the UNARY expression's
	// resolved constant — the sign-folded value — mirroring the FLOAT arm above. The exact int32
	// minimum in an int32-typed context emits the plain negated literal (C# special-cases the
	// negated decimal int-min as an int constant, digit separators included), and the exact int64
	// minimum emits `-9223372036854775808L` (the matching long special case), cast for a Go-int
	// (nint) context since long→nint has no implicit conversion. Decimal source formatting is
	// preserved; hex/binary re-render as decimal — C# has no signed special case for those forms
	// (`-0x80000000` binds as a long-typed expression). Everything else keeps the default path
	// untouched: an operand within int32 never had a problem, an int32-min folded into a WIDER
	// context (`var x int64 = -2147483648`) compiles as `-(nint)…L` today (nint converts
	// implicitly to long) and — in an `any` slot — keeps Go-int values boxed as nint.
	//
	// The operand of a LARGER constant expression stays untyped, `-0x8000000000000000 >> 63`: the int64
	// minimum there took the default path and its `-(nuint)…UL` (CS0023), while the same literal alone was
	// right. It takes the Go-int arm, the form every other untyped literal past int32 has
	// (`unchecked((nint)0x4000000000000000L)`), so the step is computed in 64 bits as Go computes it exactly
	// and the operand keeps Go's default type beside a variable. Parentheses around the literal,
	// `-(0x8000000000000000)`, change nothing in Go and take the same arms.
	if unaryExpr.Op == token.SUB {
		if lit, ok := ast.Unparen(unaryExpr.X).(*ast.BasicLit); ok && lit.Kind == token.INT {
			if opval, err := strconv.ParseInt(lit.Value, 0, 64); err != nil || opval > math.MaxInt32 {
				if tv, ok := v.info.Types[unaryExpr]; ok && tv.Type != nil && tv.Value != nil {
					if basic, ok := tv.Type.Underlying().(*types.Basic); ok && basic.Info()&types.IsInteger != 0 && basic.Info()&types.IsUnsigned == 0 {
						if folded, exact := constant.Int64Val(constant.ToInt(tv.Value)); exact {
							negated := "-" + lit.Value

							if len(lit.Value) > 1 && lit.Value[0] == '0' {
								negated = strconv.FormatInt(folded, 10) // includes the sign
							}

							if folded == math.MinInt32 && basic.Kind() == types.Int32 {
								return negated
							}

							if folded == math.MinInt64 {
								if basic.Kind() == types.Int64 {
									return negated + "L"
								}

								if basic.Kind() == types.Int || basic.Kind() == types.UntypedInt {
									// Beyond int32 by construction, so unchecked (CS8778).
									return fmt.Sprintf("unchecked((nint)(%sL))", negated)
								}
							}
						}
					}
				}
			}
		}
	}

	if unaryExpr.Op == token.SUB && v.isUnsignedType(unaryExpr.X) {
		// C# forbids unary minus on an unsigned operand (CS0023). Go's `-x` on an
		// unsigned value is two's-complement negation that wraps mod 2^N (e.g. the
		// `x & -x` lowest-set-bit idiom in math/bits). `(T)0 - x` has identical
		// wrap-around semantics and keeps the unsigned type T.
		typeName := convertToCSTypeName(v.getAliasQualifiedTypeName(v.getType(unaryExpr.X, false), false))
		return fmt.Sprintf("((%s)0 - %s)", typeName, v.convExpr(unaryExpr.X, nil))
	}

	if unaryExpr.Op == token.NOT && v.isNamedBooleanType(unaryExpr.X) {
		// C# forbids `!` on a NAMED boolean type (a defined type whose underlying is `bool`,
		// e.g. go/constant's `boolVal`), because the `[GoType("bool")]` struct that models it
		// has an implicit `bool` conversion but no `operator!` (CS0023). Go's `!y` on such a
		// value negates and KEEPS the named type (`case boolVal: return !y`, returned as the
		// `Value` interface). Emit `(T)(!(bool)y)` — cast to the underlying `bool`, negate, then
		// cast back to T — which preserves the named type so the result still satisfies the
		// interface. A plain `bool` operand keeps the bare `!x` form below (no golden churn).
		typeName := convertToCSTypeName(v.getAliasQualifiedTypeName(v.getType(unaryExpr.X, false), false))
		return fmt.Sprintf("((%s)(!(bool)%s))", typeName, v.convExpr(unaryExpr.X, nil))
	}

	if lit := v.signedBigConstLiteral(unaryExpr); lit != "" {
		return lit
	}

	op, operand := unaryExpr.Op.String(), v.convExpr(unaryExpr.X, nil)

	if unaryExpr.Op == token.ADD && v.unaryPlusLosesType(unaryExpr.X) {
		return operand
	}

	// A sign over an operand whose rendering starts with the SAME sign character must keep a
	// separator. Go reads gofmt's `- -a` as two negations; C# lexes `--a` as a PRE-DECREMENT (and
	// `++a` as a pre-increment), which mutates a, and `--1` or `--k` over a constant does not
	// compile (CS1059, CS0200). The space is gofmt's own spelling, and every other shape, `-a`
	// included, keeps the bare form.
	if (op == "-" || op == "+") && strings.HasPrefix(operand, op) {
		return op + " " + operand
	}

	return op + operand
}

// signedBigConstLiteral is the value of a signed reference to a constant past 64 bits, `-huge` with
// `const huge = 1 << 70`, in a float or complex slot, or "" for any other expression. The constant is a BigInteger in
// C#, so its negation is one too, which converts to no numeric type implicitly (CS0266).
func (v *Visitor) signedBigConstLiteral(unaryExpr *ast.UnaryExpr) string {
	if unaryExpr.Op != token.SUB && unaryExpr.Op != token.ADD || !v.isBigIntegerBackedConstRef(ast.Unparen(unaryExpr.X)) {
		return ""
	}

	tv := v.info.Types[unaryExpr]

	if tv.Value == nil || tv.Type == nil {
		return ""
	}

	basic, ok := tv.Type.Underlying().(*types.Basic)

	if !ok || basic.Info()&types.IsUntyped != 0 || basic.Info()&(types.IsFloat|types.IsComplex) == 0 {
		return ""
	}

	isFloat32 := basic.Kind() == types.Float32 || basic.Kind() == types.Complex64
	suffix := "D"

	if isFloat32 {
		suffix = "F"
	}

	return v.withFoldedConstSource(unaryExpr, exactFloatText(constant.Real(tv.Value), "", isFloat32)+suffix)
}

// unaryPlusLosesType reports whether C# has no unary plus that yields the operand's own type. Go's `+x` is x, with x's
// type. C# declares the operator for its built-in real types only, so over a defined type (`type celsius float64`) or
// uintptr it converts x to the underlying type first: `+c` then printed 20 instead of c's String(), and `d := +c` did
// not build (CS0266). Over a complex value or a type parameter there is no operator at all (CS0023). A literal carries
// the type of its context and keeps its sign.
func (v *Visitor) unaryPlusLosesType(expr ast.Expr) bool {
	if _, isLiteral := ast.Unparen(expr).(*ast.BasicLit); isLiteral {
		return false
	}

	basic, isBasic := types.Unalias(v.info.TypeOf(expr)).(*types.Basic)

	return !isBasic || basic.Kind() == types.Uintptr || basic.Info()&types.IsUntyped == 0 && basic.Info()&types.IsComplex != 0
}

// isNamedBooleanType reports whether the expression's DECLARED type is a defined (named) type
// whose underlying type is `bool` — e.g. `type boolVal bool`. The predeclared `bool` itself, and
// untyped bool constants, return false: C#'s `!`/`&&`/`||` apply to those directly, so only a named
// bool (modeled as a `[GoType("bool")]` struct with no logical operators) needs the cast-through-bool
// form. Shared by convUnaryExpr (`!`) and convBinaryExpr (`&&`/`||`).
func (v *Visitor) isNamedBooleanType(expr ast.Expr) bool {
	if tv, ok := v.info.Types[expr]; ok && tv.Type != nil {
		if _, isNamed := tv.Type.(*types.Named); !isNamed {
			return false
		}

		if basic, ok := tv.Type.Underlying().(*types.Basic); ok {
			return basic.Info()&types.IsBoolean != 0
		}
	}

	return false
}

// parenthesizeConversionBase wraps a rendered index BASE in parentheses when the Go expression it
// came from is a CONVERSION, so a member access appended to it binds to the conversion's RESULT.
//
// A Go conversion renders as a C# CAST, and a cast binds LOOSER than member access. 1.24
// runtime/lock_spinbit.go's key8 returns `&(*[goarch.PtrSize]uint8)(unsafe.Pointer(p))[0]` — the
// address of an element of a pointer-to-array conversion — and the base rendered as
// `(ж<array<uint8>>)(uintptr)(unsafe.Pointer.FromPinnedBox(Ꮡp))`. Appending `.at<uint8>(0)` to
// that parses as the two casts applied to `(…).at<uint8>(0)`: `at` runs on the unsafe.Pointer
// rather than on the array pointer, and the whole expression types as `ж<array<uint8>>` against a
// declared `ж<uint8>` — CS0029 ×2 per flavour, which is exactly the pair the compiler names.
//
// The test is go/types', not the rendered text: a CallExpr is a conversion exactly when its Fun
// denotes a TYPE. A genuine call returning `*[N]E` renders as `f(…)`, already a primary expression
// that member access binds to correctly, so it is left alone and no existing emission moves.
func (v *Visitor) parenthesizeConversionBase(base ast.Expr, rendered string) string {
	callExpr, ok := base.(*ast.CallExpr)

	if !ok {
		return rendered
	}

	if tv, ok := v.info.Types[callExpr.Fun]; !ok || !tv.IsType() {
		return rendered
	}

	return "(" + rendered + ")"
}

// memberOperand makes a rendered operand safe to take a member on. A name, a selection and an index are primary
// expressions already; a call is one unless it is a conversion that renders as a C# cast (postfixOperand); anything
// else (`~pp`, a second indirection) becomes one parenthesized group.
func memberOperand(operand ast.Expr, rendered string) string {
	switch ast.Unparen(operand).(type) {
	case *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr:
		return rendered
	case *ast.CallExpr:
		return postfixOperand(rendered)
	}

	if isFullyParenthesized(rendered) {
		return rendered
	}

	return "(" + rendered + ")"
}

// postfixOperand makes a rendered pointer CONVERSION safe to take a member on: a C# cast (`(ж<T>)p`) binds looser
// than `.of(…)` or `.Ꮡf`, so it is parenthesized; a conversion that renders as a call (`@unsafe.Pointer.To<T>(p)`,
// `Ꮡt.Reinterpret<A, B>()`) or is already one parenthesized group is returned unchanged.
func postfixOperand(expr string) string {
	if strings.HasPrefix(expr, "(") && !isFullyParenthesized(expr) {
		return "(" + expr + ")"
	}

	return expr
}

// exprIsValueFieldOfPointerConversion reports whether expr is a VALUE struct field, at any depth of further value
// fields, of a pointer CONVERSION: `(*T)(p).in` in `&(*T)(p).in.cnt`. Its address is the conversion's box field-viewed
// down the chain, so the struct arm takes it through the address-of machinery rather than `Ꮡ(value)`, which boxes a
// COPY and loses every write through the result (sqlite-cs W9b).
func (v *Visitor) exprIsValueFieldOfPointerConversion(expr ast.Expr) bool {
	for {
		sel, ok := ast.Unparen(expr).(*ast.SelectorExpr)
		if !ok {
			return false
		}

		if selection := v.info.Selections[sel]; selection == nil || selection.Kind() != types.FieldVal {
			return false
		}

		if pointerToStruct(v.getType(sel.X, false)) {
			call, ok := ast.Unparen(sel.X).(*ast.CallExpr)
			return ok && v.callExprIsTypeConversion(call)
		}

		expr = sel.X
	}
}

// arrayOperandRoutesThroughBox reports whether the operand of an array index, walked down through value fields, array
// elements and parentheses, reaches a place that has a box of its own: a SLICE element (`Ꮡ(s, i)`), a field reached
// through a pointer or an embedded pointer, a heap-boxed local, or an addressed package variable. The address of an
// array element under such a chain is that box's element (`Ꮡ(local, 1).at(row.Ꮡcells, 2)`). Without it the chain
// fell to the naive prefix, `Ꮡlocal[1].cells.at<nint>(2)`, a box nothing declares (CS0103: P3's `&slice[i].arr[j]`,
// G's address-chain roots K3, K4 and K7), or `at` on an array value (CS1061, a pointer parameter's slice field).
func (v *Visitor) arrayOperandRoutesThroughBox(expr ast.Expr) bool {
	for {
		expr = ast.Unparen(expr)

		switch x := expr.(type) {
		case *ast.SelectorExpr:
			selection := v.info.Selections[x]

			if selection == nil || selection.Kind() != types.FieldVal {
				return false
			}

			if selection.Indirect() {
				return true
			}

			if baseType := v.info.TypeOf(x.X); baseType != nil {
				if _, isPointer := baseType.Underlying().(*types.Pointer); isPointer {
					return true
				}
			}

			if v.isHeapBoxedExpr(x) {
				return true
			}

			expr = x.X
		case *ast.IndexExpr:
			baseType := v.info.TypeOf(x.X)

			if baseType == nil {
				return false
			}

			// A type parameter that stands for a pointer to an array, erased (`[P *[2][3]int]`) or with one core pointer
			// type (`[P ~*[2][3]int]`), is that pointer's box (`Ꮡp.at<array<nint>>(1)`, `(p?.Box).at<array<nint>>(1)`),
			// as a plain pointer is below. Its underlying type is its constraint, so `&p[1][2]` and `&p[1].in[0]` fell to
			// the naive prefix (`Ꮡp.Value[1].at<nint>(2)`, CS0103; `p[1].at<nint>(2)`, CS1061).
			if pointer, ok := v.typeParamPointerCore(baseType); ok {
				_, pointsAtArray := pointer.Elem().Underlying().(*types.Array)

				return pointsAtArray
			}

			// A type parameter's slice (`[S ~[]row]`) is a slice here too, though its underlying type is its constraint.
			if v.isTypeParamSlice(x.X) {
				return true
			}

			switch base := baseType.Underlying().(type) {
			case *types.Slice:
				return true
			case *types.Array:
				expr = x.X
			case *types.Pointer:
				// A POINTER to an array (`pr := &[2]row{}; &pr[1].cells[2]`) is itself the box: `pr.at<row>(1)…`.
				_, pointsAtArray := base.Elem().Underlying().(*types.Array)

				return pointsAtArray
			default:
				return false
			}
		case *ast.Ident:
			if v.isAddressedGlobal(x) {
				return true
			}

			obj := v.info.ObjectOf(x)

			return obj != nil && v.identEscapesHeap[obj]
		default:
			return false
		}
	}
}

// isTypeParamSlice reports whether expr is a value of a type parameter whose core type is a slice, `s` with `[S ~[]E]`.
func (v *Visitor) isTypeParamSlice(expr ast.Expr) bool {
	typeParam, ok := types.Unalias(v.getType(expr, false)).(*types.TypeParam)

	return ok && typeParamSliceCore(typeParam) != nil
}

// coreArrayElementBox answers the box an element of a TYPE PARAMETER's array is aliased through, and the element type,
// for the two bases that hold such an array: a boxed local, parameter or named result `a A` (the box `Ꮡa`), and the
// dereference of a pointer to one, `(*p)[i]` with `p *A` (the pointer's box). `[A ~[2]T]` renders as an `IArray<T>`
// whose box serves `ж<A>.at<T>(i)` over the array's shared backing. The array branch below reads an array from its
// type's name and the pointer branch from the pointer's element, so neither sees a type parameter, and the naive
// fallback boxed a COPY of the element (`Ꮡ(a[1])`, `Ꮡ((p)[1])`): a write through the element's address, or through a
// field under it, was lost. An element that is itself a type parameter's array takes its box from the outer
// element, from a slice element (`Ꮡ(ss, 1)`) or from a struct field (`Ꮡh.Ꮡrow`), each of which the naive fallback
// also boxed over a copy (`Ꮡ(ss[1][2])`, `Ꮡ(h.row[2])`).
func (v *Visitor) coreArrayElementBox(x ast.Expr) (string, types.Type, bool) {
	boxIdentContext := DefaultIdentContext()
	boxIdentContext.isPointer = true

	switch base := ast.Unparen(x).(type) {
	case *ast.Ident:
		if _, isTypeParam := types.Unalias(v.getType(base, false)).(*types.TypeParam); !isTypeParam {
			return "", nil, false
		}

		core, ok := arrayCore(v.getType(base, false))

		// The box is spelled exactly when the declaration created it: the same predicate decides both.
		if obj := v.info.ObjectOf(base); !ok || obj == nil || !v.identHasHeapBox(obj, v.getType(base, false)) {
			return "", nil, false
		}

		return v.convExpr(base, []ExprContext{boxIdentContext}), core.Elem(), true
	case *ast.StarExpr:
		pointer, ok := types.Unalias(v.getType(base.X, false)).(*types.Pointer)

		if !ok {
			return "", nil, false
		}

		if _, isTypeParam := types.Unalias(pointer.Elem()).(*types.TypeParam); !isTypeParam {
			return "", nil, false
		}

		core, ok := pointerArrayCore(pointer)

		if !ok {
			return "", nil, false
		}

		return v.convExpr(base.X, []ExprContext{boxIdentContext}), core.Elem(), true
	case *ast.IndexExpr:
		// An element that is itself a type parameter's array, `a[1]` with `[A ~[2]B, B ~[3]int]`: its box is the outer
		// element's, `Ꮡa.at<B>(1)`, so `&a[1][2]` is `Ꮡa.at<B>(1).at<nint>(2)` over the same shared backing.
		if _, isTypeParam := types.Unalias(v.getType(base, false)).(*types.TypeParam); !isTypeParam {
			return "", nil, false
		}

		core, ok := arrayCore(v.getType(base, false))

		if !ok {
			return "", nil, false
		}

		outerBox, outerElem, ok := v.coreArrayElementBox(base.X)

		if ok {
			box := fmt.Sprintf("%s.at<%s>(%s)", outerBox, v.getCSharpTypeName(outerElem), v.convArrayIndex(base.Index))

			return box, core.Elem(), true
		}

		// An element of a SLICE of the type parameter's arrays, `ss[1]` with `ss []B`: the element's own box,
		// `Ꮡ(ss, 1)`, as a slice of a concrete array gives it, so `&ss[1][2]` is `Ꮡ(ss, 1).at<nint>(2)` over the
		// slice's backing.
		if _, isSlice := types.Unalias(v.getType(base.X, false)).Underlying().(*types.Slice); isSlice || v.isTypeParamSlice(base.X) {
			return v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: base}, DefaultUnaryExprContext()), core.Elem(), true
		}

		return "", nil, false
	case *ast.SelectorExpr:
		// A struct FIELD that holds the type parameter's array, `h.row` with `holder[B]`: the field's own box,
		// `Ꮡh.Ꮡrow` (go2cs-gen's accessor for `Ꮡh.of(holder<B>.Ꮡrow)`), as a concrete array field gives it, so
		// `&h.row[2]` is `Ꮡh.Ꮡrow.at<nint>(2)` over the field's storage. The field's address takes the same path as
		// `&h.row` written in Go.
		if _, isTypeParam := types.Unalias(v.getType(base, false)).(*types.TypeParam); !isTypeParam {
			return "", nil, false
		}

		core, ok := arrayCore(v.getType(base, false))

		if !ok {
			return "", nil, false
		}

		if selection := v.info.Selections[base]; selection == nil || selection.Kind() != types.FieldVal {
			return "", nil, false
		}

		return v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: base}, DefaultUnaryExprContext()), core.Elem(), true
	}

	return "", nil, false
}

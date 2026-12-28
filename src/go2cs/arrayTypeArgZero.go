// arrayTypeArgZero.go - Gbtc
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
	"slices"
	"strconv"
	"strings"
)

// THE UNSIZED ZERO: loud where an array type argument's zero value would be silently short.
//
// C# spells every Go `[N]E` as the one `array<E>`, whose length lives in the INSTANCE, so the zero value of a type
// parameter instantiated with an array has no length to build from. The array-dims companion (arrayDimsCompanion.go)
// carries the length into an unexported generic FUNCTION. Two zero sites it does not reach:
//
//   - a METHOD of a generic type: its type parameters are the receiver's, and a method's arity is what interfaces
//     and method values bind, so it takes no companion; and
//   - the zero of a STRUCT that holds a type parameter by value (`var c Cell[T]`, a miss of `map[K]Cell[T]`): the
//     companion sizes a bare T only.
//
// golib's builtin.GoZero<T>() and @new<T>() panic by name for an unnamed array T and are the plain zero for every
// other type argument (COORD ruling 2026-12-01, the hunt's g27 family), so a bare type parameter's zero keeps the line
// it always had. A struct holding type parameters reads builtin.GoZero<S, T1, ...>() and @new<S, T1, ...>(), which
// test each held parameter the same way. A NAMED array type argument converts to a wrapper that knows its own length
// and is not short. A map read cannot use the indexer's own miss zero, which must not panic, so a read whose value a
// miss shows passes builtin.GoZero as its miss factory; a read whose value is not seen builds nothing visible and is
// left alone: a blank value (`_, ok := m[k]`), an ok-guarded one (`if v, ok := m[k]; ok { ... }` or `ok && x`, with v
// unread in the else branch) and a `!ok || x` guard with v unread in the body (maps.Equal).
//
// A CONCRETE instantiation (`var c Cell[[2]int]`, outside any generic) has no type parameter to test at run time and
// is warned at conversion instead (reportArrayTypeArgStructs, GO2CS2019). And where a program instantiates a type or a function
// whose code builds such a zero, `Queue[[2]int]` with `var zero T` in Pop, the same code says so at the instantiation, before the
// program runs and panics (unsizedZeroUse.go).

// unsizedZeroMaxParams is the most type parameters golib's builtin.GoZero and @new overloads test beside the zero type.
const unsizedZeroMaxParams = 3

// unsizedZeroParams returns the type parameters whose array type argument would leave t's zero value short: t itself
// when it is a type parameter with no array-dims companion (an empty list when it has one), or each type parameter a
// struct t holds by value, through nested structs and arrays. isParam reports that t is a type parameter.
func (v *Visitor) unsizedZeroParams(t types.Type) (params []*types.TypeParam, isParam bool) {
	if t == nil {
		return nil, false
	}

	if typeParam, ok := types.Unalias(t).(*types.TypeParam); ok {
		if v.arrayDimsCompanionFor(typeParam) != "" || !typeParamMayBeUnnamedArray(typeParam) || typeParamArrayCore(typeParam) != nil {
			return nil, true
		}

		return []*types.TypeParam{typeParam}, true
	}

	if _, isStruct := t.Underlying().(*types.Struct); !isStruct {
		return nil, false
	}

	return unsizedParamsHeld(t), false
}

// unsizedParamsHeld returns the type parameters t holds by value, through nested structs and arrays, whose type argument
// can be an unnamed array.
func unsizedParamsHeld(t types.Type) (params []*types.TypeParam) {
	seen := map[types.Type]bool{}

	var walk func(types.Type)

	walk = func(t types.Type) {
		t = types.Unalias(t)

		if typeParam, ok := t.(*types.TypeParam); ok {
			if typeParamMayBeUnnamedArray(typeParam) && typeParamArrayCore(typeParam) == nil && !slices.Contains(params, typeParam) {
				params = append(params, typeParam)
			}

			return
		}

		if seen[t] {
			return
		}

		seen[t] = true

		switch underlying := t.Underlying().(type) {
		case *types.Struct:
			for i := range underlying.NumFields() {
				walk(underlying.Field(i).Type())
			}
		case *types.Array:
			walk(underlying.Elem())
		}
	}

	walk(t)

	return params
}

// typeParamMayBeUnnamedArray reports whether an unnamed array can be typeParam's type argument: its constraint declares
// no method, since an array has none, and every element of its type set admits an array (no terms at all, a union with
// an array term, or an embedded constraint that admits one). `any` and `comparable` do; `~int | ~float64`, `cmp.Ordered`
// and a constraint with a method do not, so the zero of a struct holding such a parameter needs no test.
func typeParamMayBeUnnamedArray(typeParam *types.TypeParam) bool {
	iface, ok := typeParam.Constraint().Underlying().(*types.Interface)

	return !ok || iface.NumMethods() == 0 && typeSetMayHold(iface, 0, func(term types.Type) bool {
		_, isArray := term.(*types.Array)
		return isArray
	})
}

// typeSetMayHold reports whether every element of a constraint admits a type whose underlying type is of the kind isKind
// names. A constraint of methods alone names no type, and admits every kind.
func typeSetMayHold(iface *types.Interface, depth int, isKind func(types.Type) bool) bool {
	if iface.IsMethodSet() || depth > 8 {
		return true
	}

	termMayBeKind := func(t types.Type) bool {
		if underlying, isIface := t.Underlying().(*types.Interface); isIface {
			return typeSetMayHold(underlying, depth+1, isKind)
		}

		return isKind(t.Underlying())
	}

	for i := range iface.NumEmbeddeds() {
		admits := false

		if union, isUnion := iface.EmbeddedType(i).(*types.Union); isUnion {
			for j := range union.Len() {
				admits = admits || termMayBeKind(union.Term(j).Type())
			}
		} else {
			admits = termMayBeKind(iface.EmbeddedType(i))
		}

		if !admits {
			return false
		}
	}

	return true
}

// unsizedZeroTypeArgs renders the type-argument list of the builtin.GoZero or @new call that tests t's zero: t alone
// for a type parameter, t and each held parameter for a struct, or "" when t's zero needs no test.
func (v *Visitor) unsizedZeroTypeArgs(t types.Type) string {
	params, isParam := v.unsizedZeroParams(t)

	if len(params) == 0 {
		return ""
	}

	if isParam {
		return v.getCSharpTypeName(t)
	}

	if len(params) > unsizedZeroMaxParams {
		v.showWarning("go2cs: the zero value of %s holds %d type parameters; only the first %d are tested for an array type argument",
			types.TypeString(t, nil), len(params), unsizedZeroMaxParams)

		params = params[:unsizedZeroMaxParams]
	}

	names := []string{v.getCSharpTypeName(t)}

	for _, param := range params {
		names = append(names, v.getCSharpTypeName(param))
	}

	return strings.Join(names, ", ")
}

// unsizedStructZero renders the zero of a struct t that holds a type parameter by value as builtin.GoZero<t, T1, ...>(),
// or "" when t is no such struct (a bare type parameter's zero is builtin.GoZero<T>() already; see typeParamZero).
func (v *Visitor) unsizedStructZero(t types.Type) string {
	if _, isParam := types.Unalias(t).(*types.TypeParam); isParam {
		return ""
	}

	if typeArgs := v.unsizedZeroTypeArgs(t); typeArgs != "" {
		return fmt.Sprintf("builtin.GoZero<%s>()", typeArgs)
	}

	// No array can be the type argument, `Cell[T]` with T under a constraint that has a method, but a struct that holds one can:
	// its zero is built, which `default` is not.
	if _, isStruct := t.Underlying().(*types.Struct); isStruct && typeArgMayHoldArray(t, 0) {
		return fmt.Sprintf("golib.GoTypeArgZero.Of<%s>()", v.getCSharpTypeName(t))
	}

	return ""
}

// unsizedStructNew renders `new(t)` of a struct that holds a type parameter by value as @new<t, T1, ...>(), or "" when
// t is no such struct.
func (v *Visitor) unsizedStructNew(t types.Type) string {
	if zero := v.arrayCoreZero(t); zero != "" {
		return fmt.Sprintf("%s(%s)", AddressPrefix, zero)
	}

	if _, isParam := types.Unalias(t).(*types.TypeParam); isParam {
		return ""
	}

	if typeArgs := v.unsizedZeroTypeArgs(t); typeArgs != "" {
		return fmt.Sprintf("@new<%s>()", typeArgs)
	}

	return ""
}

// namedResultInitializer renders the initial value of the named result param: its zero, unless the zero is one an array
// type argument would make panic and the body's first statement overwrites it unread, as a cache's
//
//	func (c *Cache[K, V]) Get(k K) (v V, ok bool) { v, ok = c.m[k]; return }
//
// does. Go never shows that zero, and the panic came even where the map had the value. body is nil where generated code
// reads the results behind the source's back (deferred calls), and the zero then stays.
func (v *Visitor) namedResultInitializer(param *types.Var, body *ast.BlockStmt) string {
	if v.unsizedZeroTypeArgs(param.Type()) != "" && v.firstStatementOverwrites(body, param) {
		return "default!"
	}

	return v.zeroValueInitializer(param.Type())
}

// firstStatementOverwrites reports whether body starts by assigning variable, without reading it, in a function that
// defers nothing: a panic in the assignment then leaves with no result for anyone to read.
func (v *Visitor) firstStatementOverwrites(body *ast.BlockStmt, variable *types.Var) bool {
	if body == nil || len(body.List) == 0 {
		return false
	}

	assign, isAssign := body.List[0].(*ast.AssignStmt)

	if !isAssign || assign.Tok != token.ASSIGN {
		return false
	}

	overwritten := false

	for _, target := range assign.Lhs {
		if ident, isIdent := ast.Unparen(target).(*ast.Ident); isIdent && v.info.Uses[ident] == variable {
			overwritten = true
		} else if nodeUsesObject(v.info, target, variable) {
			return false
		}
	}

	for _, value := range assign.Rhs {
		if nodeUsesObject(v.info, value, variable) {
			return false
		}
	}

	return overwritten && !bodyDefers(body)
}

// bodyDefers reports whether body has a defer statement of its own, outside any function literal in it.
func bodyDefers(body *ast.BlockStmt) bool {
	defers := false

	ast.Inspect(body, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.DeferStmt:
			defers = true
		}

		return !defers
	})

	return defers
}

// unsizedMapReadZero renders the miss factory of a map read whose element's zero a type parameter can leave short, the
// method group builtin.GoZero<...>, or "" when it cannot or when the read's value is never seen on a miss
// (collectUnsizedZeroExemptReads).
func (v *Visitor) unsizedMapReadZero(elemType types.Type, indexExpr *ast.IndexExpr) string {
	if indexExpr != nil && v.unsizedZeroExempt[indexExpr] {
		return ""
	}

	if typeArgs := v.unsizedZeroTypeArgs(elemType); typeArgs != "" {
		return fmt.Sprintf("builtin.GoZero<%s>", typeArgs)
	}

	return ""
}

// collectUnsizedZeroExemptReads marks the file's comma-ok map reads whose value a miss never shows: a blank value,
// and an `if v, ok := m[k]; ok` whose else branch does not read v.
func (v *Visitor) collectUnsizedZeroExemptReads(file *ast.File) {
	v.unsizedZeroExempt = map[*ast.IndexExpr]bool{}

	commaOkRead := func(lhs []ast.Expr, rhs []ast.Expr) (*ast.IndexExpr, bool) {
		if len(lhs) != 2 || len(rhs) != 1 {
			return nil, false
		}

		indexExpr, ok := ast.Unparen(rhs[0]).(*ast.IndexExpr)

		return indexExpr, ok
	}

	isBlank := func(expr ast.Expr) bool {
		ident, ok := expr.(*ast.Ident)
		return ok && ident.Name == "_"
	}

	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.AssignStmt:
			if indexExpr, ok := commaOkRead(n.Lhs, n.Rhs); ok && isBlank(n.Lhs[0]) {
				v.unsizedZeroExempt[indexExpr] = true
			}
		case *ast.ValueSpec:
			if len(n.Names) == 2 && n.Names[0].Name == "_" && len(n.Values) == 1 {
				if indexExpr, ok := ast.Unparen(n.Values[0]).(*ast.IndexExpr); ok {
					v.unsizedZeroExempt[indexExpr] = true
				}
			}
		case *ast.IfStmt:
			init, ok := n.Init.(*ast.AssignStmt)

			if !ok || init.Tok != token.DEFINE {
				break
			}

			indexExpr, ok := commaOkRead(init.Lhs, init.Rhs)

			if !ok {
				break
			}

			value, valueOk := init.Lhs[0].(*ast.Ident)
			okIdent, okOk := init.Lhs[1].(*ast.Ident)

			if !valueOk || !okOk || v.info.Defs[okIdent] == nil {
				break
			}

			// The branch a miss reaches, where the value must not be read. `ok` or `ok && x` reaches the then-branch only
			// on a hit, so a miss reaches the else; `!ok` or `!ok || x` reaches the else only on a hit, so a miss reaches
			// the then-branch. Every later operand of such a chain runs only on a hit, so it may read the value (maps.Equal:
			// `if v2, ok := m2[k]; !ok || v1 != v2 { return false }`).
			var missBranch ast.Node

			switch {
			case isOkIdent(v.info, chainHead(n.Cond, token.LAND), okIdent):
				missBranch = n.Else
			case isNotOkIdent(v.info, chainHead(n.Cond, token.LOR), okIdent):
				missBranch = n.Body
			default:
				return true
			}

			valueObj := v.info.Defs[value]

			if valueObj == nil || missBranch == nil || !nodeUsesObject(v.info, missBranch, valueObj) {
				v.unsizedZeroExempt[indexExpr] = true
			}
		}

		return true
	})
}

// collectUnsizedNewStores pairs `p := new(T)` with a `*p = x` on the very next statement of the same list, where T's
// zero a type parameter can leave short (unsizedZeroTypeArgs), x has type T and does not read p. Go reads the zero
// nowhere in between, so the pair emits as one box built from x, `var p = Ꮡ(x);`, and the refusal @new<T>() makes for
// an array type argument does not fire on a zero that is never seen (unique's newEntryNode: `k := new(T); *k = key`).
func (v *Visitor) collectUnsizedNewStores(file *ast.File) {
	v.unsizedNewStores = map[*ast.CallExpr]*ast.AssignStmt{}
	v.unsizedNewStoreStmts = map[ast.Stmt]bool{}

	pair := func(list []ast.Stmt) {
		for i := 0; i+1 < len(list); i++ {
			define, ok := list[i].(*ast.AssignStmt)

			if !ok || define.Tok != token.DEFINE || len(define.Lhs) != 1 || len(define.Rhs) != 1 {
				continue
			}

			pointer, ok := define.Lhs[0].(*ast.Ident)
			call, callOk := ast.Unparen(define.Rhs[0]).(*ast.CallExpr)

			if !ok || !callOk || len(call.Args) != 1 {
				continue
			}

			if fun, ok := ast.Unparen(call.Fun).(*ast.Ident); !ok || fun.Name != "new" {
				continue
			}

			if builtin, ok := v.info.Uses[ast.Unparen(call.Fun).(*ast.Ident)].(*types.Builtin); !ok || builtin.Name() != "new" {
				continue
			}

			typeArg, ok := v.info.Types[call.Args[0]]

			if !ok || !typeArg.IsType() || v.unsizedZeroTypeArgs(typeArg.Type) == "" {
				continue
			}

			store, ok := list[i+1].(*ast.AssignStmt)

			if !ok || store.Tok != token.ASSIGN || len(store.Lhs) != 1 || len(store.Rhs) != 1 {
				continue
			}

			star, ok := ast.Unparen(store.Lhs[0]).(*ast.StarExpr)

			if !ok {
				continue
			}

			target, ok := ast.Unparen(star.X).(*ast.Ident)
			pointerObj := v.info.Defs[pointer]

			if !ok || pointerObj == nil || v.info.Uses[target] != pointerObj || nodeUsesObject(v.info, store.Rhs[0], pointerObj) {
				continue
			}

			if valueType := v.info.TypeOf(store.Rhs[0]); valueType == nil || !types.Identical(valueType, typeArg.Type) {
				continue
			}

			v.unsizedNewStores[call] = store
			v.unsizedNewStoreStmts[store] = true
		}
	}

	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.BlockStmt:
			pair(n.List)
		case *ast.CaseClause:
			pair(n.Body)
		case *ast.CommClause:
			pair(n.Body)
		}

		return true
	})
}

// chainHead returns the leftmost operand of a chain of op (`a && b && c` is `(a && b) && c`, whose head is a), which
// Go evaluates first; every other operand runs only when the head did not decide the chain.
func chainHead(expr ast.Expr, op token.Token) ast.Expr {
	for {
		binary, ok := ast.Unparen(expr).(*ast.BinaryExpr)

		if !ok || binary.Op != op {
			return ast.Unparen(expr)
		}

		expr = binary.X
	}
}

// isOkIdent reports whether expr names the variable okIdent defines.
func isOkIdent(info *types.Info, expr ast.Expr, okIdent *ast.Ident) bool {
	ident, ok := ast.Unparen(expr).(*ast.Ident)
	return ok && info.Uses[ident] != nil && info.Uses[ident] == info.Defs[okIdent]
}

// isNotOkIdent reports whether expr is `!ok` for the variable okIdent defines.
func isNotOkIdent(info *types.Info, expr ast.Expr, okIdent *ast.Ident) bool {
	unary, ok := ast.Unparen(expr).(*ast.UnaryExpr)
	return ok && unary.Op == token.NOT && isOkIdent(info, unary.X, okIdent)
}

// nodeUsesObject reports whether node reads obj anywhere.
func nodeUsesObject(info *types.Info, node ast.Node, obj types.Object) bool {
	found := false

	ast.Inspect(node, func(n ast.Node) bool {
		if found {
			return false
		}

		if ident, ok := n.(*ast.Ident); ok && info.Uses[ident] == obj {
			found = true
		}

		return true
	})

	return found
}

// reportArrayTypeArgStructs warns at each instantiation in file of a generic struct that holds a type parameter by
// value, with an unnamed array type argument at that parameter (GO2CS2019). Its zero value (a var, new, make, a map
// miss, a literal that leaves the field out) holds a length-0 array, and no type parameter is left to test at run
// time. A named array type argument is not short, and is not warned.
func (v *Visitor) reportArrayTypeArgStructs(file *ast.File) {
	type site struct {
		pos  token.Pos
		text string
	}

	var sites []site

	for ident, instance := range v.info.Instances {
		if ident.Pos() < file.Pos() || ident.Pos() > file.End() || instance.TypeArgs == nil {
			continue
		}

		named, isNamed := instance.Type.(*types.Named)

		if !isNamed {
			continue
		}

		origin := named.Origin()
		structType, isStruct := origin.Underlying().(*types.Struct)

		if !isStruct {
			continue
		}

		typeParams := origin.TypeParams()

		for i := range min(typeParams.Len(), instance.TypeArgs.Len()) {
			arg := instance.TypeArgs.At(i)

			if _, isArray := types.Unalias(arg).(*types.Array); !isArray || !typeHoldsTypeParam(structType, typeParams.At(i)) {
				continue
			}

			// A constraint that states the array type states its length, and the field starts from it (arrayCoreZero).
			if typeParamArrayCore(typeParams.At(i)) != nil {
				continue
			}

			sites = append(sites, site{ident.Pos(), fmt.Sprintf(
				"%s holds its type parameter %s by value, and the type argument %s is an array: the zero value of %s[...] "+
					"(a var, new, make, a map miss, a literal that leaves the field out) holds a length-0 array, because C# keeps "+
					"an array's length in the value and not in its type; %s, or give the field a value",
				origin.Obj().Name(), typeParams.At(i).Obj().Name(), types.TypeString(arg, nil), origin.Obj().Name(), arrayTypeArgWayRound(types.TypeString(arg, nil)))})

			break
		}
	}

	slices.SortFunc(sites, func(a, b site) int { return int(a.pos - b.pos) })

	for _, s := range sites {
		reportWarningDiagnostic(v.fset.Position(s.pos).String(), diagnosticArrayTypeArgStructZero, s.text)
	}
}

// typeHoldsTypeParam reports whether t holds typeParam by value, through nested structs and arrays.
func typeHoldsTypeParam(t types.Type, typeParam *types.TypeParam) bool {
	seen := map[types.Type]bool{}

	var holds func(types.Type) bool

	holds = func(t types.Type) bool {
		t = types.Unalias(t)

		if t == typeParam {
			return true
		}

		if _, isParam := t.(*types.TypeParam); isParam || seen[t] {
			return false
		}

		seen[t] = true

		switch underlying := t.Underlying().(type) {
		case *types.Struct:
			for i := range underlying.NumFields() {
				if holds(underlying.Field(i).Type()) {
					return true
				}
			}
		case *types.Array:
			return holds(underlying.Elem())
		}

		return false
	}

	return holds(t)
}

// arrayCoreZero renders the zero value of a type parameter whose constraint states one array type, `[T ~[4]byte]` or
// `[T [4]byte]`, or "" for any other type. The length its type argument's C# type does not carry is the constraint's, so the
// zero is golib's ArrayZero, which leaves a defined array type its own. A parameter that an array-dims companion
// serves keeps that one, which gives the same value.
//
// A struct that holds such a parameter by value builds it in a field initializer, which its parameterless constructor runs.
// A struct written inside a function, or unnamed, has none: one C# struct can serve functions with different constraints. Its
// zero names the fields where it is made, `new f_loc<T>(v: ...)`.
func (v *Visitor) arrayCoreZero(t types.Type) string {
	if core := typeArgArrayCore(t); core != nil {
		if v.arrayDimsCompanionFor(t) != "" {
			return ""
		}

		return fmt.Sprintf("builtin.ArrayZero<%s, %s>(%s)", v.getCSharpTypeName(t), v.getCSharpTypeName(core.Elem()),
			v.arrayZeroValueArgs(strconv.FormatInt(core.Len(), 10), core))
	}

	if t == nil || hasFieldInitializers(t) {
		return ""
	}

	structType, isStruct := t.Underlying().(*types.Struct)

	if !isStruct || !holdsArrayCore(t, 0) {
		return ""
	}

	var zeros []string

	for i := range structType.NumFields() {
		field := structType.Field(i)

		if field.Name() == "_" {
			continue
		}

		zero := v.arrayCoreFieldZero(field.Type())

		// The constructor builds the zero of a field that names no type parameter.
		if zero == "" {
			continue
		}

		zeros = append(zeros, fmt.Sprintf("%s: %s", structFieldParameterName(field.Name(), getCoreSanitizedIdentifier(field.Name()), t), zero))
	}

	return fmt.Sprintf("new %s(%s)", v.getCSharpTypeName(t), strings.Join(zeros, ", "))
}

// arrayCoreFieldZero renders the zero of a field of a struct whose zero arrayCoreZero writes out, or "" where the field's type
// holds no type parameter by value. A parameter that an array can be, and whose length nothing states, is refused by name
// there as anywhere (typeParamZero).
func (v *Visitor) arrayCoreFieldZero(t types.Type) string {
	if array, isArray := types.Unalias(t).(*types.Array); isArray {
		if params, _ := v.unsizedZeroParams(array.Elem()); len(params) == 0 && !holdsArrayCore(array.Elem(), 0) {
			return ""
		}

		return fmt.Sprintf("new(%s)", v.arrayZeroValueArgs(strconv.FormatInt(array.Len(), 10), array))
	}

	if zero := v.typeParamZero(t); zero != "" || !holdsArrayCore(t, 0) {
		return zero
	}

	return "new()"
}

// constructedStructZero renders the zero of a struct whose constructor builds it. One that holds both a type parameter
// arrayCoreZero sizes and one that nothing does, `pair[A, B]` with A ~[2]int and B any, has the second tested by golib, since
// its constructor alone would leave it short.
func (v *Visitor) constructedStructZero(t types.Type) string {
	if startsFromArrayCore(t) {
		if zero := v.unsizedStructZero(t); zero != "" {
			return zero
		}
	}

	return "new()"
}

// fieldStartValue renders the initializer of a struct's field that `default` would leave short of its Go type, or "": a
// directional channel's nil, and the zeros of a type parameter whose constraint states an array type, which start as
// `x [4]byte` does. A lifted struct's zero names the latter where it is made (arrayCoreZero).
func (v *Visitor) fieldStartValue(t types.Type, lifted bool) string {
	if zero := v.arrayCoreZero(t); zero != "" && !lifted {
		return zero
	}

	return v.chanDirNilValue(t)
}

// startsFromArrayCore reports whether t is a package-level struct with a field that fieldStartValue gives such zeros, at any
// depth: `new()` runs the initializers, and `default` does not.
func startsFromArrayCore(t types.Type) bool {
	return t != nil && hasFieldInitializers(t) && holdsArrayCore(t, 0)
}

// typeArgArrayCore returns the array type that t, a type parameter, stands for by its constraint, or nil.
func typeArgArrayCore(t types.Type) *types.Array {
	if t == nil {
		return nil
	}

	if typeParam, isParam := types.Unalias(t).(*types.TypeParam); isParam {
		return typeParamArrayCore(typeParam)
	}

	return nil
}

// holdsArrayCore reports whether t is a type parameter with an array core, or holds one by value.
func holdsArrayCore(t types.Type, depth int) bool {
	if typeArgArrayCore(t) != nil {
		return true
	}

	if _, isParam := types.Unalias(t).(*types.TypeParam); isParam || depth > 32 {
		return false
	}

	switch underlying := t.Underlying().(type) {
	case *types.Array:
		return holdsArrayCore(underlying.Elem(), depth+1)
	case *types.Struct:
		for i := range underlying.NumFields() {
			if underlying.Field(i).Name() != "_" && holdsArrayCore(underlying.Field(i).Type(), depth+1) {
				return true
			}
		}
	}

	return false
}

// hasFieldInitializers reports whether t is a struct declared at package level, whose fields start from initializers in its own
// C# declaration, with the constraints of its own type parameters.
func hasFieldInitializers(t types.Type) bool {
	named, isNamed := types.Unalias(t).(*types.Named)

	return isNamed && named.Obj().Pkg() != nil && named.Obj().Parent() == named.Obj().Pkg().Scope()
}

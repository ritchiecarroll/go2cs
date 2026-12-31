// foreignUnexportedPromotionRefusal.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The conversions to an interface whose UNEXPORTED method the value satisfies only through a method promoted from another
// package: which of them travel in a record of their own (foreignPromotionRecord.go), and the refusal BY NAME of those
// the converted adapter cannot follow, checked before any file is written (GO2CS2016).
//
// Go qualifies an unexported method name by its package. `type U struct{ lib.T }` with `func (U) m()` declares two
// methods m: lib.T's (lib.m), promoted, and U's own (main.m). An interface of lib's that declares m is satisfied by
// lib.m, so `lib.CallM(u)` calls lib.m. go2cs-gen's adapter maps an interface member by its bare name, and lib.T's m is
// internal to lib's assembly, so from the names alone the adapter would call main.m, or, where U has no m, stub it: a
// no-op for a method with no results, and a zero value for a method that returns one.
//
// So the converter records the method and the embeds that lead to it in exactly two cases: (a) the source type has a
// method of that bare name of its own, and (b) the unexported method returns a value. A pair where one method is of
// either kind carries its other promoted methods too. A pair whose methods all return nothing and have no own-named rival
// keeps the stub, which is a no-op: that is the sealed-marker idiom every generated gRPC server uses
// (`type server struct{ pb.UnimplementedGreeterServer }`, whose mustEmbedUnimplementedGreeterServer() is promoted from pb
// and does nothing). What that leaves silent is a void marker whose Go body has an effect (docs/KnownIssues.md names it).
//
// Two shapes of (a) and (b) are refused, because the adapter cannot make the call:
//   - The embeds cross a field the converting package cannot reach, an unexported field of another package
//     (`type T struct{ impl }` in lib, embedded in main). A promotion through an embedded INTERFACE field crosses one the
//     same way, and is refused with it, unless a struct of lib's that main can reach has the method in C# from an interface
//     further down (holderPromotes). Where every field is reachable that promotion needs no record: the adapter forwards
//     to the field's interface member, which is public in C# and dispatches to the dynamic value's own method, the method
//     Go calls (crypto/internal/rand's reader embeds drbg.DefaultReader and is converted to it).
//   - The method belongs to a generic type and its signature names that type's own parameters (`func (Of[T]) v() T`).
//     The call names the method by its signature, which is written over the parameters where the interface's is written
//     over the arguments.
//
// Promotion from a type of the SAME package is neither recorded nor refused: both sides are in one assembly, and Go's
// name qualification agrees with the bare name there.
//
// The gate examines the conversions the source writes: assignment (a redeclared variable of := included), a typed var,
// a call argument, a return value, each of them from a multi-value call too, a composite literal element, a channel
// send, an explicit conversion, an equality comparison, a switch case against its tag, a map index or delete key, a
// range assignment, and a type argument checked against its constraint. A type assertion asks at run time and records
// no adapter, so it is outside the gate (docs/KnownIssues.md names that case).

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

// foreignUnexportedPromotionSite is one refused conversion.
type foreignUnexportedPromotionSite struct {
	position token.Position
	text     string
}

// foreignUnexportedPromotionRefusal is the error refuseForeignUnexportedPromotions returns: one canonical diagnostic per
// refused site.
type foreignUnexportedPromotionRefusal struct {
	pkgPath string
	sites   []foreignUnexportedPromotionSite
}

func (refusal *foreignUnexportedPromotionRefusal) Error() string {
	return fmt.Sprintf("package %s converts a value to an interface whose unexported method it satisfies only through a method promoted from another package (%d site(s)); see the %s diagnostics",
		refusal.pkgPath, len(refusal.sites), diagnosticForeignUnexportedPromotionRefused)
}

// report prints each refused site as a canonical diagnostic.
func (refusal *foreignUnexportedPromotionRefusal) report() {
	for _, site := range refusal.sites {
		reportDiagnostic(site.position.String(), diagnosticForeignUnexportedPromotionRefused, site.text)
	}
}

// foreignUnexportedPromotionKey identifies one converted value: a multi-value call yields one value per result, all at
// the call's position.
type foreignUnexportedPromotionKey struct {
	pos   token.Pos
	index int
}

// refuseForeignUnexportedPromotions finds every refused conversion in pkg. It returns nil when there is none.
func refuseForeignUnexportedPromotions(pkg *packages.Package) *foreignUnexportedPromotionRefusal {
	if pkg.TypesInfo == nil || pkg.Types == nil {
		return nil
	}

	info := pkg.TypesInfo
	seen := map[foreignUnexportedPromotionKey]bool{}
	var sites []foreignUnexportedPromotionSite

	// checkType refuses converting a value of type source, at pos, to target.
	checkType := func(pos token.Pos, index int, source, target types.Type) {
		key := foreignUnexportedPromotionKey{pos, index}

		if source == nil || target == nil || seen[key] {
			return
		}

		if _, isTypeParam := target.(*types.TypeParam); isTypeParam {
			// A value passed for a type parameter is not converted to an interface; its type argument is checked
			// against the constraint at the instantiation below.
			return
		}

		if text := foreignUnexportedPromotionText(source, target, pkg.Types, "is converted to"); text != "" {
			seen[key] = true
			sites = append(sites, foreignUnexportedPromotionSite{position: pkg.Fset.Position(pos), text: text})
		}
	}

	// values is the type of each value expr yields: one per result for a multi-value call, none for nil or a type.
	values := func(expr ast.Expr) []types.Type {
		tv, ok := info.Types[expr]

		if !ok || tv.Type == nil || tv.IsNil() || tv.IsType() {
			return nil
		}

		if tuple, ok := tv.Type.(*types.Tuple); ok {
			result := make([]types.Type, tuple.Len())

			for i := range result {
				result[i] = tuple.At(i).Type()
			}

			return result
		}

		return []types.Type{tv.Type}
	}

	check := func(expr ast.Expr, target types.Type) {
		if expr == nil {
			return
		}

		if sources := values(expr); len(sources) == 1 {
			checkType(expr.Pos(), 0, sources[0], target)
		}
	}

	// checkList pairs the values of exprs with targets, either one expression per target or one multi-value call
	// for all of them. A nil target is not a conversion.
	checkList := func(exprs []ast.Expr, targets []types.Type) {
		if len(exprs) == 1 && len(targets) > 1 {
			if sources := values(exprs[0]); len(sources) == len(targets) {
				for i, source := range sources {
					checkType(exprs[0].Pos(), i, source, targets[i])
				}
			}

			return
		}

		if len(exprs) == len(targets) {
			for i, expr := range exprs {
				check(expr, targets[i])
			}
		}
	}

	for _, file := range pkg.Syntax {
		var funcResults []*types.Tuple

		var visit func(node ast.Node) bool

		visit = func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.FuncDecl:
				if n.Body == nil {
					return false
				}

				if obj, ok := info.Defs[n.Name].(*types.Func); ok {
					funcResults = append(funcResults, obj.Signature().Results())
					ast.Inspect(n.Body, visit)
					funcResults = funcResults[:len(funcResults)-1]
				}

				return false
			case *ast.FuncLit:
				if signature, ok := info.TypeOf(n).(*types.Signature); ok {
					funcResults = append(funcResults, signature.Results())
					ast.Inspect(n.Body, visit)
					funcResults = funcResults[:len(funcResults)-1]
				}

				return false
			case *ast.ReturnStmt:
				if len(funcResults) == 0 {
					return true
				}

				if results := funcResults[len(funcResults)-1]; results != nil {
					checkList(n.Results, tupleTypes(results))
				}
			case *ast.AssignStmt:
				if n.Tok == token.ASSIGN || n.Tok == token.DEFINE {
					targets := make([]types.Type, len(n.Lhs))

					for i, lhs := range n.Lhs {
						// A variable := declares takes the value's own type; one it redeclares is assigned to.
						if ident, ok := lhs.(*ast.Ident); ok && (ident.Name == "_" || info.Defs[ident] != nil) {
							continue
						}

						targets[i] = info.TypeOf(lhs)
					}

					checkList(n.Rhs, targets)
				}
			case *ast.ValueSpec:
				if n.Type != nil && len(n.Values) > 0 {
					target := info.TypeOf(n.Type)
					targets := make([]types.Type, len(n.Names))

					for i := range targets {
						targets[i] = target
					}

					checkList(n.Values, targets)
				}
			case *ast.CallExpr:
				checkCallArguments(info, n, check, checkList)
			case *ast.CompositeLit:
				checkCompositeElements(info, n, check)
			case *ast.SendStmt:
				if channel, ok := underlyingOf(info.TypeOf(n.Chan)).(*types.Chan); ok {
					check(n.Value, channel.Elem())
				}
			case *ast.BinaryExpr:
				if n.Op == token.EQL || n.Op == token.NEQ {
					check(n.X, info.TypeOf(n.Y))
					check(n.Y, info.TypeOf(n.X))
				}
			case *ast.SwitchStmt:
				if n.Tag != nil && n.Body != nil {
					tagType := info.TypeOf(n.Tag)

					for _, clause := range n.Body.List {
						if caseClause, ok := clause.(*ast.CaseClause); ok {
							for _, expr := range caseClause.List {
								check(expr, tagType)
								check(n.Tag, info.TypeOf(expr))
							}
						}
					}
				}
			case *ast.IndexExpr:
				if mapType, ok := underlyingOf(info.TypeOf(n.X)).(*types.Map); ok {
					check(n.Index, mapType.Key())
				}
			case *ast.RangeStmt:
				if n.Tok == token.ASSIGN {
					key, value := rangeValueTypes(info.TypeOf(n.X))

					for _, pair := range []struct {
						expr   ast.Expr
						source types.Type
					}{{n.Key, key}, {n.Value, value}} {
						if pair.expr != nil {
							checkType(pair.expr.Pos(), 0, pair.source, info.TypeOf(pair.expr))
						}
					}
				}
			}

			return true
		}

		ast.Inspect(file, visit)
	}

	probe := newGenericRouteVisitor(pkg)

	// A type argument meets its constraint by the same bare-name binding the adapter uses.
	for ident, instance := range info.Instances {
		var typeParams *types.TypeParamList

		switch obj := info.Uses[ident].(type) {
		case *types.Func:
			typeParams = obj.Signature().TypeParams()
		case *types.TypeName:
			if named, ok := types.Unalias(obj.Type()).(*types.Named); ok {
				typeParams = named.TypeParams()
			}
		}

		if typeParams == nil || instance.TypeArgs == nil {
			continue
		}

		for i := 0; i < typeParams.Len() && i < instance.TypeArgs.Len(); i++ {
			key := foreignUnexportedPromotionKey{ident.Pos(), i}

			if seen[key] {
				continue
			}

			typeArg, constraint := instance.TypeArgs.At(i), typeParams.At(i).Constraint()
			how := "is a type argument for a type parameter constrained by"
			text := foreignUnexportedPromotionText(typeArg, constraint, pkg.Types, how)

			// A constraint proxy calls every method, where the adapter answers a void one with a no-op. So does the shape
			// witness of another package's declaration (shapeWitnessForeignArg).
			if text == "" {
				elemNamed, _, ok := probe.nonSelfConstraintProxyPair(ident, typeParams, instance.TypeArgs, i)

				if object := info.Uses[ident]; !ok && object != nil && object.Pkg() != nil && object.Pkg() != pkg.Types && !types.IsInterface(typeArg) {
					if decl := shapeWitnessDeclFor(object); decl != nil && decl.tps[i] != nil {
						elemNamed = namedOrPointerNamed(typeArg)
						ok = elemNamed != nil
						text = shapeWitnessOpenConversion(object, i, typeArg, constraint, pkg.Types)
					}
				}

				if ok && text == "" {
					text = foreignUnexportedMethodText(proxyUnexportedMethods(elemNamed, constraint, pkg.Types), typeArg, constraint, pkg.Types, how)
				}
			}

			if text != "" {
				seen[key] = true
				sites = append(sites, foreignUnexportedPromotionSite{position: pkg.Fset.Position(ident.Pos()), text: text})
			}
		}
	}

	if len(sites) == 0 {
		return nil
	}

	sort.SliceStable(sites, func(i, j int) bool {
		if sites[i].position.Filename != sites[j].position.Filename {
			return sites[i].position.Filename < sites[j].position.Filename
		}

		if sites[i].position.Offset != sites[j].position.Offset {
			return sites[i].position.Offset < sites[j].position.Offset
		}

		return sites[i].text < sites[j].text
	})

	return &foreignUnexportedPromotionRefusal{pkgPath: pkg.PkgPath, sites: sites}
}

// tupleTypes is the type of each member of tuple.
func tupleTypes(tuple *types.Tuple) []types.Type {
	result := make([]types.Type, tuple.Len())

	for i := range result {
		result[i] = tuple.At(i).Type()
	}

	return result
}

// rangeValueTypes is the type of the key and of the value a range over a value of type t yields, nil where it yields
// none.
func rangeValueTypes(t types.Type) (key, value types.Type) {
	switch u := underlyingOf(t).(type) {
	case *types.Basic:
		if u.Info()&types.IsString != 0 {
			return types.Typ[types.Int], types.Typ[types.Rune]
		}

		return u, nil
	case *types.Slice:
		return types.Typ[types.Int], u.Elem()
	case *types.Array:
		return types.Typ[types.Int], u.Elem()
	case *types.Pointer:
		if array, ok := underlyingOf(u.Elem()).(*types.Array); ok {
			return types.Typ[types.Int], array.Elem()
		}
	case *types.Map:
		return u.Key(), u.Elem()
	case *types.Chan:
		return u.Elem(), nil
	case *types.Signature:
		if u.Params().Len() == 1 {
			if yield, ok := underlyingOf(u.Params().At(0).Type()).(*types.Signature); ok {
				params := yield.Params()

				if params.Len() > 0 {
					key = params.At(0).Type()
				}

				if params.Len() > 1 {
					value = params.At(1).Type()
				}
			}
		}
	}

	return key, value
}

// checkCallArguments checks each argument of a call against its parameter (a multi-value call's results included),
// and an explicit conversion's operand against the converted-to type.
func checkCallArguments(info *types.Info, call *ast.CallExpr, check func(ast.Expr, types.Type), checkList func([]ast.Expr, []types.Type)) {
	funType, ok := info.Types[call.Fun]

	if !ok {
		return
	}

	if funType.IsType() {
		if len(call.Args) == 1 {
			check(call.Args[0], funType.Type)
		}

		return
	}

	// A builtin's recorded signature is the call site's own, so delete(m, k) and append(s, v) read like any call.
	signature, ok := underlyingOf(funType.Type).(*types.Signature)

	if !ok {
		return
	}

	params := signature.Params()
	count := len(call.Args)

	if count == 1 {
		if tuple, ok := info.TypeOf(call.Args[0]).(*types.Tuple); ok {
			count = tuple.Len()
		}
	}

	targets := make([]types.Type, count)

	for i := range targets {
		switch {
		case signature.Variadic() && i >= params.Len()-1:
			if call.Ellipsis.IsValid() {
				continue
			}

			if slice, ok := underlyingOf(params.At(params.Len() - 1).Type()).(*types.Slice); ok {
				targets[i] = slice.Elem()
			}
		case i < params.Len():
			targets[i] = params.At(i).Type()
		}
	}

	checkList(call.Args, targets)
}

// checkCompositeElements checks each element of a composite literal against its field, element or key type.
func checkCompositeElements(info *types.Info, literal *ast.CompositeLit, check func(ast.Expr, types.Type)) {
	literalType := info.TypeOf(literal)

	if literalType == nil {
		return
	}

	if pointer, ok := underlyingOf(literalType).(*types.Pointer); ok {
		literalType = pointer.Elem()
	}

	switch t := underlyingOf(literalType).(type) {
	case *types.Struct:
		for i, element := range literal.Elts {
			if keyValue, ok := element.(*ast.KeyValueExpr); ok {
				if key, ok := keyValue.Key.(*ast.Ident); ok {
					for f := 0; f < t.NumFields(); f++ {
						if t.Field(f).Name() == key.Name {
							check(keyValue.Value, t.Field(f).Type())
						}
					}
				}
			} else if i < t.NumFields() {
				check(element, t.Field(i).Type())
			}
		}
	case *types.Slice:
		checkElements(literal.Elts, nil, t.Elem(), check)
	case *types.Array:
		checkElements(literal.Elts, nil, t.Elem(), check)
	case *types.Map:
		checkElements(literal.Elts, t.Key(), t.Elem(), check)
	}
}

func checkElements(elements []ast.Expr, key, elem types.Type, check func(ast.Expr, types.Type)) {
	for _, element := range elements {
		if keyValue, ok := element.(*ast.KeyValueExpr); ok {
			if key != nil {
				check(keyValue.Key, key)
			}

			check(keyValue.Value, elem)
		} else {
			check(element, elem)
		}
	}
}

// foreignUnexportedPromotionText is the diagnostic text when using a value of type source as target is refused, or ""
// when it is not. target is an interface with an unexported method that source satisfies only through a method promoted
// from another package, which the adapter cannot call. how says what the use is: "is converted to", or a type argument's.
func foreignUnexportedPromotionText(source, target types.Type, current *types.Package, how string) string {
	methods, answers := unexportedMethodsOfOthers(source, target, current)

	if !answers {
		return ""
	}

	if named := namedOrPointerNamed(source); named != nil {
		// The other package's own type, whose pair that package can implement itself; only the conversion knows
		// (recordForeignPromotions).
		methods = slices.DeleteFunc(methods, func(method foreignUnexportedPromotion) bool {
			return named.Obj().Pkg() == method.promoted.Pkg() && !types.IsInterface(method.promoted.Signature().Recv().Type())
		})
	}

	return foreignUnexportedMethodText(methods, source, target, current, how)
}

// foreignUnexportedMethodText is foreignUnexportedPromotionText for the methods of a pair that each need a record.
func foreignUnexportedMethodText(methods []foreignUnexportedPromotion, source, target types.Type, current *types.Package, how string) string {
	for _, promotion := range methods {
		reason := promotion.reason(current)

		if reason == "" {
			continue
		}

		if len(promotion.path) == 0 {
			return fmt.Sprintf("%s %s %s, whose unexported method %s is package %s's own. %s. go2cs refuses this conversion", types.TypeString(source, types.RelativeTo(current)), how,
				types.TypeString(target, types.RelativeTo(current)), promotion.promoted.Name(), promotion.promoted.Pkg().Path(), reason)
		}

		receiverName := types.TypeString(promotion.promoted.Signature().Recv().Type(), types.RelativeTo(current))
		name := promotion.promoted.Name()

		return fmt.Sprintf("%s %s %s, whose unexported method %s it satisfies only through %s's %s, promoted from package %s. %s. go2cs refuses this conversion",
			types.TypeString(source, types.RelativeTo(current)), how, types.TypeString(target, types.RelativeTo(current)), name, receiverName, name,
			promotion.promoted.Pkg().Path(), reason)
	}

	return ""
}

// foreignUnexportedPromotion is one unexported method of an interface that a type satisfies only through a method of
// another package.
type foreignUnexportedPromotion struct {
	promoted    *types.Func
	path        []int            // the embeds from the source type to the type whose method the adapter calls
	forwarded   bool             // whether that type has the method by promotion itself, through its package's forwarder
	unreachable *types.Var       // the first field on the way the converting package cannot name, or nil
	open        *types.Signature // the called method's signature where it names a type parameter of its generic type, over the parameters that type declares
	signature   string           // open as C# text (spellOpenSignatures)
}

// reason is why no adapter in current can call the method, or "" when one can.
func (promotion foreignUnexportedPromotion) reason(current *types.Package) string {
	if promotion.unreachable != nil {
		return fmt.Sprintf("The adapter reaches that method through the embedded field %s, which is unexported in package %s and so cannot be reached from %s",
			promotion.unreachable.Name(), promotion.unreachable.Pkg().Path(), current.Path())
	}

	return ""
}

// foreignUnexportedPromotions is each unexported method of target that source meets with a method of another package,
// where the adapter go2cs-gen writes from the names alone would be wrong: it would bind a method of that name source has
// of its own, return a zero value for a method that returns one, or do nothing for a method that does something. It is
// nil when no method of the pair is of that kind: an empty method with no rival keeps the adapter's no-op, the
// sealed-marker idiom, and a pair that holds one method of that kind carries its empty methods too. Nor is it nil where
// go2cs-gen could not tell that the no-op stands for the method (adapterFindsOneEmbed).
//
// Source can be a type of the converting package that embeds the other package's, or the other package's own
// (`lib.Use(lib.Named{})`), for a pair that package does not implement itself.
func foreignUnexportedPromotions(source, target types.Type, current *types.Package) []foreignUnexportedPromotion {
	promotions, answers := unexportedMethodsOfOthers(source, target, current)

	if answers || !adapterFindsOneEmbed(source, current) || slices.ContainsFunc(promotions, func(promotion foreignUnexportedPromotion) bool { return methodActs(promotion.promoted) }) {
		return promotions
	}

	return nil
}

// adapterFindsOneEmbed reports whether go2cs-gen, from the C# declaration of source alone, finds the one embed another
// package's marker can come from: source is declared as a struct literal with a single embed, of another package's type
// that is not generic. Between several embeds, or in a type defined over a struct (`type renamed own`), it does not know
// that the method is out of its reach, and writes a call of the marker that does not compile (CS1929, CS1061).
func adapterFindsOneEmbed(source types.Type, current *types.Package) bool {
	named := namedOrPointerNamed(source)

	if named == nil || named.Obj().Pkg() != current {
		return true
	}

	structType, ok := named.Underlying().(*types.Struct)

	if !ok {
		return true
	}

	var embedded *types.Var

	for i := range structType.NumFields() {
		if field := structType.Field(i); field.Embedded() {
			if embedded != nil {
				return false
			}

			embedded = field
		}
	}

	if embedded == nil {
		return true
	}

	embed := namedOrPointerNamed(embedded.Type())

	return embed != nil && embed.Obj().Pkg() != current && embed.TypeArgs().Len() == 0 && !definedOverStruct(named)
}

// definedOverStruct reports whether named is defined over another type's struct (`type renamed own`). Go gives such a
// type that struct's own fields, so the two share them, and the fields stand in the declaration of the type that is
// written with them: the last of the sharing types declared before the first field.
func definedOverStruct(named *types.Named) bool {
	structType, ok := named.Underlying().(*types.Struct)

	if !ok || structType.NumFields() == 0 {
		return false
	}

	field := structType.Field(0)

	if named.Obj().Pkg() != field.Pkg() || named.Obj().Pos() > field.Pos() {
		return true
	}

	for scope := named.Obj().Parent(); scope != nil && scope != types.Universe; scope = scope.Parent() {
		for _, name := range scope.Names() {
			other, ok := scope.Lookup(name).(*types.TypeName)

			if !ok || other.IsAlias() || other.Pos() <= named.Obj().Pos() || other.Pos() > field.Pos() {
				continue
			}

			if otherStruct, ok := other.Type().Underlying().(*types.Struct); ok && otherStruct.NumFields() > 0 && otherStruct.Field(0) == field {
				return true
			}
		}
	}

	return false
}

// methodActs reports whether the body of a loaded package's method holds a statement. One whose source is not loaded is
// taken for the empty marker it was before.
func methodActs(method *types.Func) bool {
	decl := loadedMethodDecl(method.Origin())

	return decl != nil && (decl.Body == nil || len(decl.Body.List) > 0)
}

// loadedMethodDecls holds the method declarations of each package loadedMethodDecl was asked about. Guarded by
// packageLock.
var loadedMethodDecls = map[*types.Package]map[*types.Func]*ast.FuncDecl{}

// loadedMethodDecl is the declaration of method in the packages the current one imports, directly or not, or nil.
func loadedMethodDecl(method *types.Func) *ast.FuncDecl {
	if currentLoadedPackage == nil {
		return nil
	}

	packageLock.Lock()
	defer packageLock.Unlock()

	decls, cached := loadedMethodDecls[method.Pkg()]

	if !cached {
		decls = map[*types.Func]*ast.FuncDecl{}

		packages.Visit([]*packages.Package{currentLoadedPackage}, nil, func(loaded *packages.Package) {
			if loaded.Types != method.Pkg() || loaded.TypesInfo == nil {
				return
			}

			for _, file := range loaded.Syntax {
				for _, decl := range file.Decls {
					if funcDecl, ok := decl.(*ast.FuncDecl); ok && funcDecl.Recv != nil {
						if object, ok := loaded.TypesInfo.Defs[funcDecl.Name].(*types.Func); ok {
							decls[object] = funcDecl
						}
					}
				}
			}
		})

		loadedMethodDecls[method.Pkg()] = decls
	}

	return decls[method]
}

// unexportedMethodsOfOthers is each unexported method of target that source meets with a method of another package, and
// whether one of them returns a value or has a rival: a method of its bare name that source has of its own.
func unexportedMethodsOfOthers(source, target types.Type, current *types.Package) ([]foreignUnexportedPromotion, bool) {
	targetInterface, ok := underlyingOf(target).(*types.Interface)

	if !ok || source == nil || types.IsInterface(source) {
		return nil, false
	}

	if _, isTypeParam := types.Unalias(source).(*types.TypeParam); isTypeParam {
		return nil, false
	}

	ownPackage := current

	if named := namedOrPointerNamed(source); named != nil && named.Obj().Pkg() != nil {
		ownPackage = named.Obj().Pkg()
	}

	var promotions, throughInterface []foreignUnexportedPromotion
	answers := false

	for i := 0; i < targetInterface.NumMethods(); i++ {
		method := targetInterface.Method(i)

		if method.Exported() || method.Pkg() == nil {
			continue
		}

		object, index, _ := types.LookupFieldOrMethod(source, false, method.Pkg(), method.Name())
		promoted, ok := object.(*types.Func)

		if !ok || promoted.Pkg() == nil {
			continue
		}

		receiver := promoted.Signature().Recv()

		if receiver == nil {
			continue
		}

		path := index[:len(index)-1]
		unreachable := unreachableEmbeddedField(source, path, current)

		if types.IsInterface(receiver.Type()) {
			// Promoted through an embedded interface field: the adapter forwards through the field path, which is
			// right only where it can reach every field on it.
			promotion := foreignUnexportedPromotion{promoted: promoted, path: path, unreachable: unreachable}

			if holder, reached := unreachableFieldHolder(source, path, current); holder != nil {
				// One of this package's, declared over such a type (`type D lib.Outer`), converts to it.
				if sameAssembly(holder.Obj().Pkg(), current) {
					if holder = definedTypeDeclaringStruct(holder.Origin(), nil); holder != nil && !holder.Obj().Exported() {
						holder = nil
					}
				}

				// The type that holds the field has the method in its own package's assembly, as below.
				if holder != nil && !sameAssembly(holder.Obj().Pkg(), current) {
					if member := holderImplements(holder, promoted); member || holderPromotes(holder, promoted) {
						promotion.path = path[:reached]
						promotion.forwarded = true
						promotion.unreachable = nil

						if forwarded, ok := lookupMethod(types.NewPointer(selfInstantiatedType(holder.Origin())), promoted); ok && !member {
							promotion.open = openMethodSignature(forwarded)
						}
					}
				}
			}

			if unreachable != nil || embeddedInterfaceMethodNeedsRecord(source, promoted, current) {
				promotions = append(promotions, promotion)
				answers = true
			} else {
				throughInterface = append(throughInterface, promotion)
			}

			continue
		}

		if promoted.Pkg() == ownPackage && sameAssembly(ownPackage, current) {
			// A concrete method from the source's own package: one assembly, where the bare name agrees with Go's, unless
			// another embed has another package's method of that name.
			if len(path) > 0 && unreachable == nil && hasUnexportedRival(source, promoted) {
				promotions = append(promotions, foreignUnexportedPromotion{promoted: promoted, path: path})
				answers = true
			}

			continue
		}

		promotion := foreignUnexportedPromotion{promoted: promoted, path: path, unreachable: unreachable}
		called := promoted.Origin()

		if unreachable != nil {
			// The type that holds the field is of the method's own package, whose assembly has a forwarder on it.
			if holder, reached := unreachableFieldHolder(source, path, current); holder != nil && holder.Obj().Pkg() == promoted.Pkg() {
				if forwarded, ok := lookupMethod(types.NewPointer(holder.Origin()), promoted); ok {
					promotion.path = path[:reached]
					promotion.forwarded = true
					promotion.unreachable = nil
					called = forwarded
				}
			}
		}

		promotion.open = openMethodSignature(called)
		promotions = append(promotions, promotion)

		// A rival: a method of the same bare name in source's own package, which the adapter would bind instead.
		hasRival := false

		if promoted.Pkg() != ownPackage {
			rival, _, _ := types.LookupFieldOrMethod(source, true, ownPackage, method.Name())
			rivalFunc, isFunc := rival.(*types.Func)
			hasRival = isFunc && rivalFunc.Pkg() == ownPackage
		}

		if hasRival || promoted.Signature().Results().Len() > 0 {
			answers = true
		}
	}

	// Beside a method that needs a record, one from an embedded interface is recorded too, so that the pair is written whole.
	if len(promotions) > 0 {
		promotions = append(promotions, throughInterface...)
	}

	return promotions, answers
}

// embeddedInterfaceMethodNeedsRecord reports whether go2cs-gen would not call met, a method source has from an interface it
// embeds, from the names alone: another package's method has the same bare name, source is defined over the struct that
// embeds the interface, or source is another package's own type, whose adapter would answer a zero value.
func embeddedInterfaceMethodNeedsRecord(source types.Type, met *types.Func, current *types.Package) bool {
	named := namedOrPointerNamed(source)

	if named == nil || named.Obj().Pkg() == nil {
		return false
	}

	return hasUnexportedRival(source, met) || definedOverStruct(named) || !sameAssembly(named.Obj().Pkg(), current)
}

// hasUnexportedRival reports whether a pointer to source has another package's unexported method of met's bare name, its
// own or promoted. Go tells the two apart by their packages, and C# does not.
func hasUnexportedRival(source types.Type, met *types.Func) bool {
	named := namedOrPointerNamed(source)

	if named == nil {
		return false
	}

	methods := types.NewMethodSet(types.NewPointer(named))

	for i := range methods.Len() {
		if method := methods.At(i).Obj(); method.Name() == met.Name() && method.Pkg() != met.Pkg() {
			return true
		}
	}

	return false
}

// sameAssembly reports whether the types of pkg are compiled into the assembly of current, or into one that opens its
// internals to it: the package itself, or the package an external test package tests.
func sameAssembly(pkg, current *types.Package) bool {
	return pkg == current || testedPackagePath(pkg) == testedPackagePath(current)
}

// testedPackagePath is the path of the package that pkg tests when pkg is an external test package, and pkg's own path
// when it is any other. Nothing imports an external test package, so only the package being converted can be one.
func testedPackagePath(pkg *types.Package) string {
	if currentPackageIsExternalTest && pkg.Path() == currentPackagePath {
		return strings.TrimSuffix(pkg.Path(), "_test")
	}

	return pkg.Path()
}

// holderPromotes reports whether the assembly of holder's package has method, which holder promotes from an interface below an
// unexported embed, on holder: as a member of the interface holder implements, or as a forwarder.
func holderPromotes(holder *types.Named, method *types.Func) bool {
	return slices.ContainsFunc(deepPromotedInterfaces(selfInstantiatedType(holder.Origin()), holder.Obj().Pkg()), func(deep deepPromoted) bool {
		return deep.member || slices.ContainsFunc(deep.methods, func(promoted *types.Func) bool { return promoted.Id() == method.Id() })
	})
}

// openMethodSignature is the signature of method where it names a type parameter, over the parameters that the declaring type gives its
// own names (`func (b Box[X]) g() X` of `type Box[E any]`: g() E); nil for any other.
func openMethodSignature(method *types.Func) *types.Signature {
	signature := method.Signature()

	if !mentionsTypeParam(signature, map[types.Type]bool{}) {
		return nil
	}

	names := map[*types.TypeParam]types.Type{}

	if named := namedOrPointerNamed(signature.Recv().Type()); named != nil && signature.RecvTypeParams().Len() == named.Origin().TypeParams().Len() {
		for i := range signature.RecvTypeParams().Len() {
			names[signature.RecvTypeParams().At(i)] = named.Origin().TypeParams().At(i)
		}
	}

	substituted := func(tuple *types.Tuple) *types.Tuple {
		variables := make([]*types.Var, 0, tuple.Len())

		for variable := range tuple.Variables() {
			variables = append(variables, types.NewVar(variable.Pos(), variable.Pkg(), variable.Name(), substituteTypeParams(variable.Type(), names)))
		}

		return types.NewTuple(variables...)
	}

	return types.NewSignatureType(nil, nil, nil, substituted(signature.Params()), substituted(signature.Results()), signature.Variadic())
}

// holderImplements reports whether holder has method, one of an interface that it embeds itself, as a public C# member: go2cs-gen writes
// one for each method of an embedded interface that a value of holder implements.
func holderImplements(holder *types.Named, method *types.Func) bool {
	source := selfInstantiatedType(holder.Origin())
	structType, ok := source.Underlying().(*types.Struct)

	if !ok {
		return false
	}

	for field := range structType.Fields() {
		iface, isInterface := field.Type().Underlying().(*types.Interface)

		if !field.Embedded() || !isInterface || !types.Implements(source, iface) {
			continue
		}

		for declared := range iface.Methods() {
			if declared.Id() == method.Id() {
				return true
			}
		}
	}

	return false
}

// lookupMethod is the method t has for promoted's name in promoted's package.
func lookupMethod(t types.Type, promoted *types.Func) (*types.Func, bool) {
	object, _, _ := types.LookupFieldOrMethod(t, false, promoted.Pkg(), promoted.Name())
	method, ok := object.(*types.Func)

	return method, ok
}

// unreachableFieldHolder is the type that declares the first field on the embedding path index from source the converting
// package cannot name, and how many fields lead to it; nil when that type has no name.
func unreachableFieldHolder(source types.Type, index []int, current *types.Package) (*types.Named, int) {
	t := source

	for reached, i := range index {
		if pointer, ok := underlyingOf(t).(*types.Pointer); ok {
			t = pointer.Elem()
		}

		structType, ok := underlyingOf(t).(*types.Struct)

		if !ok || i >= structType.NumFields() {
			return nil, 0
		}

		field := structType.Field(i)

		if !field.Exported() && field.Pkg() != current {
			holder, _ := types.Unalias(t).(*types.Named)

			return holder, reached
		}

		t = field.Type()
	}

	return nil, 0
}

// unreachableEmbeddedField is the first field on the embedding path index from source that is unexported and declared in
// a package other than current, or nil when the converting package can reach every field on it.
func unreachableEmbeddedField(source types.Type, index []int, current *types.Package) *types.Var {
	t := source

	for _, i := range index {
		if pointer, ok := underlyingOf(t).(*types.Pointer); ok {
			t = pointer.Elem()
		}

		structType, ok := underlyingOf(t).(*types.Struct)

		if !ok || i >= structType.NumFields() {
			return nil
		}

		field := structType.Field(i)

		if !field.Exported() && field.Pkg() != current {
			return field
		}

		t = field.Type()
	}

	return nil
}

// namedOrPointerNamed is t's named type, or the named type t points to, or nil.
func namedOrPointerNamed(t types.Type) *types.Named {
	t = types.Unalias(t)

	if pointer, ok := t.(*types.Pointer); ok {
		t = types.Unalias(pointer.Elem())
	}

	named, _ := t.(*types.Named)

	return named
}

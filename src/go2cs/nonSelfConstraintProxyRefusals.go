// nonSelfConstraintProxyRefusals.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The refusals BY NAME of the non-self constraint proxy (nonSelfConstraintProxy.go), checked before any file is
// written, as the self-referential route's are (constraintProxyForwarding.go). Each names a pointer type argument
// against a non-self-referential method-set constraint that the proxy cannot carry with Go's semantics, so go2cs
// stops with a diagnostic instead of emitting a CS0311 or, worse, C# that compiles and behaves differently
// (docs/phase4/DESIGN-constraint-proxy-nonself.md, sections 5 and 9):
//
//   - a generic NAMED type (ruling 1): the proxy would be part of the type's identity, and a field such as []O aliases;
//   - a union-plus-methods constraint (`interface{ ~*T; M() }`, ruling 3a): neither erased nor proxiable;
//   - a callee whose signature carries the type parameter in an ALIASING position (map, chan, *O, a []O result or a
//     slice nested deeper) beside its direct position (section 5): converting the caller's value would be a copy. A
//     []O PARAMETER is not refused here (class B): the element-wise widening projects it, a copy too, and the GO2CS2006
//     gate refuses it by name wherever the callee may write it, exactly as for go/ast's walkList;
//   - a SIBLING type parameter whose constraint mentions the proxied one (`S ~[]O`, ruling 3b);
//   - inside the callee, the zero value of the type parameter used as a method receiver or converted to an interface
//     (ruling 2): Go's zero O is a typed nil pointer, the proxy's is a null reference;
//   - inside the callee, the type parameter passed on to another generic under a DIFFERENT constraint (ruling 3c).

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"sort"

	"golang.org/x/tools/go/packages"
)

// nonSelfProxyRefusal is the error refuseNonSelfConstraintProxies returns: one canonical diagnostic per refused site.
type nonSelfProxyRefusal struct {
	pkgPath string
	sites   []constraintProxyRefusalSite
}

// What a refused site can be written as instead. The declaration written for the pointer type is always right.
const refusalAdviceOwnType = "Write the declaration for the pointer type itself"

// refusalAdvice is refusalAdviceOwnType with the constraint's own interface offered ahead of it, where Go lets this package
// use it as the type argument: the pointer satisfies it, and its C# interface is the clause itself, so no proxy is needed.
// Another interface with the same methods is no help, since its C# interface is another type. A constraint that holds
// comparable cannot be a type argument; a struct type that holds the pointer keeps Go's comparison.
func refusalAdvice(pkg *types.Package, constraint types.Type) string {
	const orOwnType = ", or write the declaration for the pointer type itself"

	iface, ok := constraint.Underlying().(*types.Interface)

	if !ok {
		return refusalAdviceOwnType
	}

	if isMethodSetBeyondComparable(iface) && !iface.IsMethodSet() {
		return "Use a struct type that holds the pointer and has the constraint's methods as the type argument" + orOwnType
	}

	named, ok := types.Unalias(constraint).(*types.Named)

	if !ok || !iface.IsMethodSet() || named.TypeArgs().Len() > 0 || !named.Obj().Exported() && named.Obj().Pkg() != nil && named.Obj().Pkg() != pkg {
		return refusalAdviceOwnType
	}

	return fmt.Sprintf("Use %s itself as the type argument%s", types.TypeString(constraint, nil), orOwnType)
}

func (refusal *nonSelfProxyRefusal) Error() string {
	return fmt.Sprintf("package %s instantiates a non-self-referential method-set constraint over a pointer element where the constraint proxy cannot carry Go's semantics (%d site(s)); see the %s diagnostics",
		refusal.pkgPath, len(refusal.sites), diagnosticNonSelfProxyRefused)
}

// report prints each refused site as a canonical diagnostic.
func (refusal *nonSelfProxyRefusal) report() {
	for _, site := range refusal.sites {
		reportDiagnostic(site.position.String(), diagnosticNonSelfProxyRefused, site.text)
	}
}

// refuseNonSelfConstraintProxies finds every refused non-self proxy site in the package (see the file comment). It
// returns nil when there is none.
func refuseNonSelfConstraintProxies(pkg *packages.Package) *nonSelfProxyRefusal {
	if pkg.TypesInfo == nil {
		return nil
	}

	v := newGenericRouteVisitor(pkg)
	refusal := &nonSelfProxyRefusal{pkgPath: pkg.PkgPath}
	seen := map[string]bool{}

	refuse := func(position token.Position, format string, args ...any) {
		text := fmt.Sprintf(format, args...)

		if key := position.String() + "|" + text; !seen[key] {
			seen[key] = true
			refusal.sites = append(refusal.sites, constraintProxyRefusalSite{position: position, text: text})
		}
	}

	for ident, instance := range pkg.TypesInfo.Instances {
		object := pkg.TypesInfo.Uses[ident]

		// A generic alias renders as its target, so a generic type it names is judged at the target's own positions,
		// where the target may take the shape witness: `BoxAlias[*pod]` is `Box[*pod]`.
		if typeName, ok := object.(*types.TypeName); ok && typeName.IsAlias() {
			if target, ok := types.Unalias(instance.Type).(*types.Named); ok && target.TypeArgs() != nil {
				object, instance.Type, instance.TypeArgs = target.Origin().Obj(), target, target.TypeArgs()
			}
		}

		typeParams := genericTypeParams(object, instance.Type)

		if typeParams == nil || instance.TypeArgs == nil {
			continue
		}

		position := pkg.Fset.Position(ident.Pos())

		for i := range min(typeParams.Len(), instance.TypeArgs.Len()) {
			typeParam, typeArg := typeParams.At(i), instance.TypeArgs.At(i)
			subject := fmt.Sprintf("%s[%s %s] instantiated with %s", ident.Name, typeParam.Obj().Name(), typeParam.Constraint(), typeArg)

			advice := refusalAdvice(pkg.Types, typeParam.Constraint())

			// A shape-witness position takes no proxy, so nothing here applies (shapeWitness.go; GO2CS2013 names stage 1's limits).
			if shapeWitnessed(object, i) {
				continue
			}

			if refusesPointerCorePlusMethods(typeParam, typeArg) {
				refuse(position, "%s: a constraint that holds a pointer to a type parameter beside methods (`interface{ *T; M() }`) is neither erased as a pointer core nor carried by a constraint proxy, so its conversion P(&t) and method calls have no C# form. "+refusalAdviceOwnType, subject)
				continue
			}

			if refusesPointerUnderComparableMethods(typeParam, typeArg) && v.constraintClauseKept(object, i) {
				refuse(position, "%s: a constraint that holds comparable beside methods is carried by neither a GoImplement record nor a constraint proxy, so a pointer type argument cannot satisfy it. %s", subject, advice)
				continue
			}

			if refusesUnionPlusMethods(typeParam, typeArg) {
				refuse(position, "%s: a constraint that mixes a type-term union with methods is neither erased nor carried by a constraint proxy, so a pointer type argument cannot satisfy it. "+refusalAdviceOwnType, subject)
				continue
			}

			_, constraint, ok := v.nonSelfConstraintShape(typeParams, instance.TypeArgs, i)

			if !ok {
				continue
			}

			fn, isFunc := object.(*types.Func)

			if !isFunc {
				refuse(position, "%s: a pointer type argument to a generic NAMED type under a non-self-referential method-set constraint would put a constraint proxy in the type's identity, and its fields share the element's storage. %s", subject, advice)
				continue
			}

			signature, ok := fn.Origin().Type().(*types.Signature)

			if !ok || signature.Recv() != nil || !typeParamTakesProxyRoute(signature, typeParam) {
				continue
			}

			if _, _, projected := v.funcResultProjection(ident, instance.TypeArgs, i); projected {
				continue
			}

			if !v.methodSetConstraintNeeded(fn.Origin(), i) {
				continue
			}

			// The route applies here: refuse what it cannot carry.
			if constraint.open == nil {
				refuse(position, "%s: %s", subject, constraint.unforwardable)
				continue
			}

			if where := aliasingTypeParamPosition(signature, typeParam); where != "" {
				refuse(position, "%s: %s shares the element's storage in Go, and the constraint proxy is a separate object per pointer, so the call cannot convert it without a copy. %s", subject, where, advice)
			}

			for j := range signature.TypeParams().Len() {
				if sibling := signature.TypeParams().At(j); j != i && constraintMentionsTypeParam(sibling.Constraint(), typeParam) {
					refuse(position, "%s: the sibling type parameter %s %s mentions %s, and its type argument would carry the pointer where the proxy stands. %s", subject, sibling.Obj().Name(), sibling.Constraint(), typeParam.Obj().Name(), advice)
				}
			}

			if decl, info := v.genericFuncSource(fn.Origin()); decl != nil && decl.Body != nil && info != nil {
				for _, misuse := range zeroValueMisuses(decl, info, typeParam) {
					refuse(position, "%s: inside %s, %s, and Go's zero value of the type parameter is a typed nil pointer where the constraint proxy's is a null reference. "+refusalAdviceOwnType, subject, fn.Name(), misuse)
				}

				for _, onward := range onwardGenericCalls(decl, info, typeParam) {
					refuse(position, "%s: inside %s, %s, which the constraint proxy does not carry. %s", subject, fn.Name(), onward.phrase, onward.advice(typeParam, advice))
				}
			}
		}
	}

	if len(refusal.sites) == 0 {
		return nil
	}

	sort.Slice(refusal.sites, func(a, b int) bool {
		if refusal.sites[a].position.Line != refusal.sites[b].position.Line {
			return refusal.sites[a].position.Line < refusal.sites[b].position.Line
		}

		return refusal.sites[a].text < refusal.sites[b].text
	})

	return refusal
}

// routeProbeOptions is the options of the conversion the pre-passes run for. A probe that names another package's in-place
// constraint reads that package's published lift (importedInlineConstraintLift), whose location the options decide.
var routeProbeOptions Options

// newGenericRouteVisitor is a visitor that answers the generic-call routes (the non-self proxy, sliceWideningRoute)
// before any emission, as the conversion will. Those routes need methodSetConstraintNeeded, which asks the callee's
// body: this visitor holds the package's declarations. A foreign callee's body is read from the loaded graph, which is
// THIS package's (collectCaptureModeMethods records the same root moments later), never a previous package's in a
// multi-package run.
func newGenericRouteVisitor(pkg *packages.Package) *Visitor {
	currentLoadedPackage = pkg

	v := &Visitor{pkg: pkg.Types, options: routeProbeOptions, info: pkg.TypesInfo, fileFuncDecls: map[*types.Func]*ast.FuncDecl{}, routeProbe: true}

	for _, file := range pkg.Syntax {
		for _, decl := range file.Decls {
			if funcDecl, ok := decl.(*ast.FuncDecl); ok {
				if fn, ok := pkg.TypesInfo.Defs[funcDecl.Name].(*types.Func); ok {
					v.fileFuncDecls[fn] = funcDecl
				}
			}
		}
	}

	return v
}

// refusesUnionPlusMethods reports a pointer-to-named type argument against a NON-generic constraint that has methods
// beside a type-term union the declaration arm does not emit as a pure method set (`interface{ ~*T; M() }`).
func refusesUnionPlusMethods(typeParam *types.TypeParam, typeArg types.Type) bool {
	ptr, ok := types.Unalias(typeArg).(*types.Pointer)

	if !ok {
		return false
	}

	if _, ok := types.Unalias(ptr.Elem()).(*types.Named); !ok {
		return false
	}

	if named, ok := types.Unalias(typeParam.Constraint()).(*types.Named); ok && named.TypeArgs().Len() > 0 {
		return false
	}

	// The pointer-method idiom (`PT interface{ *T; Set(string) }`) is erased to its box and carried by a shape witness
	// (pointerMethodCore, shapeWitness.go), so its pointer argument converts.
	if _, ok := pointerMethodCore(typeParam); ok {
		return false
	}

	iface, ok := typeParam.Constraint().Underlying().(*types.Interface)

	return ok && iface.NumMethods() > 0 && !iface.IsMethodSet() && !isMethodSetWithPointerNamedUnion(iface) && !isMethodSetBeyondComparable(iface)
}

// refusesPointerCorePlusMethods reports a pointer type argument against a constraint whose type set is a pointer to a
// type parameter beside methods, the `PT interface{ *T; M() }` idiom, spelled through a GENERIC named constraint
// (`PT Setter[T]`). refusesUnionPlusMethods leaves a generic named constraint alone, and the inline spelling reaches it
// there; through the named spelling the pointer core is not erased (pointerCoreConstraint requires no methods) and no
// proxy is minted, so the emission converted the box to the bare type parameter (CS0030) and called the method on it
// (CS1929). Refused by name until the idiom has a C# form.
func refusesPointerCorePlusMethods(typeParam *types.TypeParam, typeArg types.Type) bool {
	if _, ok := types.Unalias(typeArg).(*types.Pointer); !ok {
		return false
	}

	return namedPointerCorePlusMethods(typeParam)
}

// namedPointerCorePlusMethods reports whether typeParam's constraint is a NAMED generic interface holding a pointer to
// a type parameter beside methods (zap's `ObjectMarshalerPtr[T]`): the shape no route but a shape witness carries for a
// pointer type argument (refusesPointerCorePlusMethods). Spelled inline, the same constraint is erased to the box.
func namedPointerCorePlusMethods(typeParam *types.TypeParam) bool {
	named, ok := types.Unalias(typeParam.Constraint()).(*types.Named)

	if !ok || named.TypeArgs().Len() == 0 {
		return false
	}

	iface, ok := named.Underlying().(*types.Interface)

	return ok && iface.NumMethods() > 0 && embedsPointerToTypeParam(iface, 0)
}

// embedsPointerToTypeParam reports whether iface's type set holds a pointer to a type parameter: an embedded `*T`, a
// union term `*T`, or either reached through an embedded constraint (`interface{ core[T]; M() }` with
// `core[T] = interface{ *T }`).
func embedsPointerToTypeParam(iface *types.Interface, depth int) bool {
	if depth > 8 {
		return false
	}

	for i := range iface.NumEmbeddeds() {
		embedded := iface.EmbeddedType(i)

		if isPointerToTypeParam(embedded) {
			return true
		}

		if union, ok := embedded.(*types.Union); ok {
			for j := range union.Len() {
				if isPointerToTypeParam(union.Term(j).Type()) {
					return true
				}
			}

			continue
		}

		if nested, ok := embedded.Underlying().(*types.Interface); ok && embedsPointerToTypeParam(nested, depth+1) {
			return true
		}
	}

	return false
}

// refusesPointerUnderComparableMethods reports a pointer type argument against a constraint that holds comparable
// beside methods (`interface{ comparable; Key() string }`). A value type argument converts (the constraint is
// written as its method set); a pointer one would have to satisfy that interface through a GoImplement record or a
// constraint proxy, and neither is minted for this constraint, so the box fails the C# clause. Refused by name.
func refusesPointerUnderComparableMethods(typeParam *types.TypeParam, typeArg types.Type) bool {
	if _, ok := types.Unalias(typeArg).(*types.Pointer); !ok {
		return false
	}

	iface, ok := typeParam.Constraint().Underlying().(*types.Interface)

	return ok && iface.NumMethods() > 0 && !iface.IsMethodSet() && isMethodSetBeyondComparable(iface)
}

// constraintClauseKept reports whether the C# declaration of object's index'th type parameter keeps its method-set
// clause: always for a generic type, and for a generic function only where its body needs it, the predicate the
// declaration arm asks (methodSetConstraintNeeded). A dropped clause asks nothing of a pointer type argument, so
// `nameOf[E interface{ comparable; error }](e E)` that only formats e converts at *myErr.
func (v *Visitor) constraintClauseKept(object types.Object, index int) bool {
	fn, isFunc := object.(*types.Func)

	if !isFunc {
		return true
	}

	if signature, ok := fn.Origin().Type().(*types.Signature); !ok || signature.Recv() != nil {
		return true
	}

	return v.methodSetConstraintNeeded(fn.Origin(), index)
}

// isPointerToTypeParam reports whether t is *T for a type parameter T.
func isPointerToTypeParam(t types.Type) bool {
	ptr, ok := types.Unalias(t).(*types.Pointer)

	if !ok {
		return false
	}

	_, ok = types.Unalias(ptr.Elem()).(*types.TypeParam)

	return ok
}

// aliasingTypeParamPosition names the first parameter or result of the signature that carries the type parameter
// inside a slice, map, channel or pointer ("takes []O"), or "" when there is none. A []O PARAMETER is the element-wise
// widening's position, governed by the GO2CS2006 gate, and is not named here.
func aliasingTypeParamPosition(signature *types.Signature, typeParam *types.TypeParam) string {
	check := func(verb string, t types.Type) string {
		switch x := types.Unalias(t).(type) {
		case *types.Slice:
			if mentionsTypeParamOutsideInterface(x.Elem(), typeParam) {
				return verb + " " + types.TypeString(t, nil)
			}
		case *types.Map:
			if mentionsTypeParamOutsideInterface(x.Key(), typeParam) || mentionsTypeParamOutsideInterface(x.Elem(), typeParam) {
				return verb + " " + types.TypeString(t, nil)
			}
		case *types.Chan:
			if mentionsTypeParamOutsideInterface(x.Elem(), typeParam) {
				return verb + " " + types.TypeString(t, nil)
			}
		case *types.Pointer:
			if mentionsTypeParamOutsideInterface(x.Elem(), typeParam) {
				return verb + " " + types.TypeString(t, nil)
			}
		}

		return ""
	}

	for i := range signature.Params().Len() {
		if typeParamIsSliceParameter(signature.Params().At(i).Type(), typeParam) {
			continue
		}

		if where := check("the parameter of type", signature.Params().At(i).Type()); where != "" {
			return where
		}
	}

	for i := range signature.Results().Len() {
		if where := check("the result of type", signature.Results().At(i).Type()); where != "" {
			return where
		}
	}

	return ""
}

// zeroValueMisuses lists, as phrases, each use inside decl of a ZERO value of the type parameter (a `var x O` with no
// value, or a named result of type O) as a method receiver or converted to an interface.
func zeroValueMisuses(decl *ast.FuncDecl, info *types.Info, typeParam *types.TypeParam) []string {
	zeros := map[types.Object]bool{}

	if decl.Type.Results != nil {
		for _, field := range decl.Type.Results.List {
			for _, name := range field.Names {
				if object := info.Defs[name]; object != nil && object.Type() == types.Type(typeParam) {
					zeros[object] = true
				}
			}
		}
	}

	ast.Inspect(decl.Body, func(n ast.Node) bool {
		if spec, ok := n.(*ast.ValueSpec); ok && len(spec.Values) == 0 {
			for _, name := range spec.Names {
				if object := info.Defs[name]; object != nil && object.Type() == types.Type(typeParam) {
					zeros[object] = true
				}
			}
		}

		return true
	})

	if len(zeros) == 0 {
		return nil
	}

	return typeParamObservations(decl, info, func(e ast.Expr) (string, bool) {
		if ident, ok := ast.Unparen(e).(*ast.Ident); ok && zeros[info.Uses[ident]] {
			return ident.Name, true
		}

		return "", false
	})
}

// typeParamObservations lists, as phrases, each use inside decl of a value isZero names as a method receiver or converted
// to an interface: the two uses that tell a nil pointer apart from a nil interface.
func typeParamObservations(decl *ast.FuncDecl, info *types.Info, isZero func(e ast.Expr) (string, bool)) []string {
	interfaceTarget := func(t types.Type) bool {
		if t == nil {
			return false
		}

		if _, isTypeParam := types.Unalias(t).(*types.TypeParam); isTypeParam {
			return false
		}

		return types.IsInterface(t)
	}

	var misuses []string

	ast.Inspect(decl.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if name, ok := isZero(x.X); ok {
				if selection, ok := info.Selections[x]; ok && selection.Kind() == types.MethodVal {
					misuses = append(misuses, fmt.Sprintf("the zero value %s has the method %s called on it", name, x.Sel.Name))
				}
			}
		case *ast.CallExpr:
			if tv, ok := info.Types[x.Fun]; ok && tv.IsType() {
				if len(x.Args) == 1 && interfaceTarget(tv.Type) {
					if name, ok := isZero(x.Args[0]); ok {
						misuses = append(misuses, fmt.Sprintf("the zero value %s is converted to the interface %s", name, tv.Type))
					}
				}

				return true
			}

			if signature, ok := types.Unalias(info.TypeOf(x.Fun)).(*types.Signature); ok {
				for i, arg := range x.Args {
					if name, ok := isZero(arg); ok && interfaceTarget(argumentParameterType(signature, i, x.Ellipsis.IsValid())) {
						misuses = append(misuses, fmt.Sprintf("the zero value %s is passed as an interface argument", name))
					}
				}
			}
		case *ast.AssignStmt:
			for i, rhs := range x.Rhs {
				if name, ok := isZero(rhs); ok && i < len(x.Lhs) && interfaceTarget(info.TypeOf(x.Lhs[i])) {
					misuses = append(misuses, fmt.Sprintf("the zero value %s is assigned to an interface", name))
				}
			}
		case *ast.ValueSpec:
			for _, value := range x.Values {
				if name, ok := isZero(value); ok && x.Type != nil && interfaceTarget(info.TypeOf(x.Type)) {
					misuses = append(misuses, fmt.Sprintf("the zero value %s is assigned to an interface", name))
				}
			}
		case *ast.SendStmt:
			if channel, ok := types.Unalias(info.TypeOf(x.Chan)).Underlying().(*types.Chan); ok {
				if name, ok := isZero(x.Value); ok && interfaceTarget(channel.Elem()) {
					misuses = append(misuses, fmt.Sprintf("the zero value %s is sent on a channel of the interface %s", name, channel.Elem()))
				}
			}
		case *ast.CompositeLit:
			// Each element is converted to its slot's type: a struct field, a slice or array element, a map value.
			for i, element := range x.Elts {
				value, slot := element, types.Type(nil)

				if pair, isPair := element.(*ast.KeyValueExpr); isPair {
					value = pair.Value

					if mapType, isMap := types.Unalias(info.TypeOf(x)).Underlying().(*types.Map); isMap {
						if name, ok := isZero(pair.Key); ok && interfaceTarget(mapType.Key()) {
							misuses = append(misuses, fmt.Sprintf("the zero value %s is stored as the interface %s", name, mapType.Key()))
						}
					}
				}

				switch literal := types.Unalias(info.TypeOf(x)).Underlying().(type) {
				case *types.Struct:
					if pair, isPair := element.(*ast.KeyValueExpr); isPair {
						if key, isIdent := pair.Key.(*ast.Ident); isIdent {
							if field, isField := info.Uses[key].(*types.Var); isField {
								slot = field.Type()
							}
						}
					} else if i < literal.NumFields() {
						slot = literal.Field(i).Type()
					}
				case *types.Slice:
					slot = literal.Elem()
				case *types.Array:
					slot = literal.Elem()
				case *types.Map:
					slot = literal.Elem()
				}

				if name, ok := isZero(value); ok && interfaceTarget(slot) {
					misuses = append(misuses, fmt.Sprintf("the zero value %s is stored as the interface %s", name, slot))
				}
			}
		}

		return true
	})

	// A return converts each result to its function's result type: the declaration's own, or, inside a func literal, the
	// literal's. `return zero` into an interface result is the same conversion as the assignment above.
	var returns func(body *ast.BlockStmt, results *types.Tuple)

	returns = func(body *ast.BlockStmt, results *types.Tuple) {
		ast.Inspect(body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.FuncLit:
				if signature, ok := info.TypeOf(x).(*types.Signature); ok {
					returns(x.Body, signature.Results())
				}

				return false
			case *ast.ReturnStmt:
				if len(x.Results) != results.Len() {
					return true
				}

				for i, result := range x.Results {
					if name, ok := isZero(result); ok && interfaceTarget(results.At(i).Type()) {
						misuses = append(misuses, fmt.Sprintf("the zero value %s is returned as the interface %s", name, results.At(i).Type()))
					}
				}
			}

			return true
		})
	}

	if fn, ok := info.Defs[decl.Name].(*types.Func); ok {
		if signature, ok := fn.Type().(*types.Signature); ok {
			returns(decl.Body, signature.Results())
		}
	}

	return misuses
}

// onwardGenericCall is one call onwardGenericCalls lists: its phrase, the function called and that function's constraint.
type onwardGenericCall struct {
	phrase     string
	callee     *types.Func
	constraint types.Type
}

// advice is what to write instead of the call. An interface type argument passes through a constraint with no methods; one
// with methods is a C# clause of its own, which only the same constraint on both sides meets.
func (call onwardGenericCall) advice(typeParam *types.TypeParam, interfaceAdvice string) string {
	if iface, ok := call.constraint.Underlying().(*types.Interface); ok && iface.Empty() {
		return interfaceAdvice
	}

	return fmt.Sprintf("Declare %s and the type parameter of %s with the same constraint, or write the declaration for the pointer type itself", typeParam.Obj().Name(), call.callee.Name())
}

// onwardGenericCalls lists each call inside decl to ANOTHER generic function that receives the type
// parameter as a type argument under a constraint not identical to the type parameter's own.
func onwardGenericCalls(decl *ast.FuncDecl, info *types.Info, typeParam *types.TypeParam) []onwardGenericCall {
	var onward []onwardGenericCall

	ast.Inspect(decl.Body, func(n ast.Node) bool {
		ident, ok := n.(*ast.Ident)

		if !ok {
			return true
		}

		instance, ok := info.Instances[ident]

		if !ok || instance.TypeArgs == nil {
			return true
		}

		fn, ok := info.Uses[ident].(*types.Func)

		if !ok {
			return true
		}

		signature, ok := fn.Origin().Type().(*types.Signature)

		if !ok || signature.TypeParams() == nil {
			return true
		}

		for i := range min(instance.TypeArgs.Len(), signature.TypeParams().Len()) {
			if instance.TypeArgs.At(i) != types.Type(typeParam) {
				continue
			}

			if inner := signature.TypeParams().At(i).Constraint(); !types.Identical(inner, typeParam.Constraint()) {
				onward = append(onward, onwardGenericCall{fmt.Sprintf("%s is passed on to %s under the different constraint %s", typeParam.Obj().Name(), fn.Name(), inner), fn, inner})
			}
		}

		return true
	})

	return onward
}

// mentionsTypeParamOutsideInterface reports whether t mentions the type parameter outside an interface.
func mentionsTypeParamOutsideInterface(t types.Type, typeParam *types.TypeParam) bool {
	return typeMentionsTypeParam(t, typeParam, map[types.Type]bool{})
}

// constraintMentionsTypeParam reports whether a constraint mentions the type parameter: in a union term
// (`~[]O`), an embedded type, or a method signature.
func constraintMentionsTypeParam(constraint types.Type, typeParam *types.TypeParam) bool {
	iface, ok := constraint.Underlying().(*types.Interface)

	if !ok {
		return mentionsTypeParamOutsideInterface(constraint, typeParam)
	}

	for i := range iface.NumEmbeddeds() {
		switch embedded := iface.EmbeddedType(i).(type) {
		case *types.Union:
			for j := range embedded.Len() {
				if mentionsTypeParamOutsideInterface(embedded.Term(j).Type(), typeParam) {
					return true
				}
			}
		default:
			if mentionsTypeParamOutsideInterface(embedded, typeParam) {
				return true
			}
		}
	}

	return mentionsSelf(iface, typeParam)
}

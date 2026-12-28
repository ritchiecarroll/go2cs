// convTypeAssertExpr.go - Gbtc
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

	"github.com/ritchiecarroll/hashset"
)

func (v *Visitor) convTypeAssertExpr(typeAssertExpr *ast.TypeAssertExpr) string {
	// The asserted operand may be an interface-literal conversion, whose cast must then be wrapped
	// (interfaceLiteralPostfix.go), a type switch's `.(type)` included.
	v.markInterfaceLiteralPostfixOperand(typeAssertExpr.X)

	if typeAssertExpr.Type == nil {
		return fmt.Sprintf("%s.type()", v.convExpr(typeAssertExpr.X, nil))
	}

	// An EMPTY-source assertion (`any`) whose expression still carries a RESOLVABLE concrete type
	// records that declared pairing, so the nominal adapter — the 1.1 ns fast path — is generated
	// for the type this site actually converts. Nothing is inferred here: the record is the concrete
	// getUnderlyingType yields, exactly as for an explicit conversion or witness.
	//
	// A NON-EMPTY source asserting to a named target records NOTHING (the structural recorders were
	// retired with the run-time interface shells — see ConversionStrategies-Reference "Interface type
	// assertions"): getUnderlyingType yields the interface itself there, not the dynamic type, so any
	// record would have to be GUESSED by enumerating the current package's concrete types — a scan
	// that was blind by construction to a dynamic type living in a later-converted assembly. golib's
	// AdapterBinder resolves such an assert at run time from the concrete's OWN assembly instead.
	exprType := v.getExprType(typeAssertExpr.X)

	v.liftComposedAnonTypes(typeAssertExpr.Type)

	if sourceIsInterface, sourceIsEmpty := isInterface(exprType); sourceIsInterface && sourceIsEmpty {
		targetType := v.getExprType(typeAssertExpr.Type)

		if needsInterfaceCast, isEmpty := isInterface(targetType); needsInterfaceCast && !isEmpty {
			concreteType := v.getUnderlyingType(typeAssertExpr.X)

			if concreteType != nil {
				v.convertToInterfaceType(targetType, concreteType, "")
			}
		}
	}

	// Get the type information for this expression
	typesInfo := v.info.TypeOf(typeAssertExpr)
	var safeAssertDescriminator string

	// Check if this is used in a multi-value context, thus making it a safe assertion
	if tuple, isTuple := typesInfo.(*types.Tuple); isTuple && tuple.Len() == 2 {
		safeAssertDescriminator = TrueMarker
	}

	// An assertion to the anonymous EMPTY interface holds for every non-nil dynamic value and fails
	// only on a nil interface -- Go's rule, and `any`'s exactly. Written as a type literal it reached
	// convInterfaceType, which LIFTED it to a dynamic interface (objx's `v.data.(interface{})` became
	// `_<Inter_type>`), and no value implements that: every non-nil assert failed ("interface {} is
	// string, not interface {}"). It is `any`, as the identifier already spells it.
	if iface, ok := v.getExprType(typeAssertExpr.Type).(*types.Interface); ok && iface.Empty() {
		return fmt.Sprintf("%s._<any>(%s)", v.convExpr(typeAssertExpr.X, nil), safeAssertDescriminator)
	}

	context := DefaultIdentContext()
	context.isType = true

	// convExpr on the TYPE expression already yields the C# form — do NOT run it through
	// convertToCSTypeName again: the conversion is not idempotent, re-sanitizing machinery
	// names inside generic args (`d.(chan struct{})` → `channel<EmptyStruct>` whose inner
	// arg re-sanitized to the reserved-Δ `ΔEmptyStruct` — context CS0246 ×4/CS0019).
	//
	// Go allows the asserted type to be PARENTHESIZED — objx writes `v.data.((Map))` — and a
	// ParenExpr renders with its parentheses, which a C# type argument cannot carry
	// (`_<(Map)>()`, CS1525). The parentheses are syntax only, so the type is rendered unwrapped.
	typeExpr := v.convExpr(ast.Unparen(typeAssertExpr.Type), []ExprContext{context})

	// An ANONYMOUS func type target renders through getCSharpTypeName: the AST render above goes through the
	// string-based type-name path, which skips the VARIADIC params-Span delegate lowering —
	// `cw.(func(string, ...any))` emitted `._<Action<@string, .any>>` with a literal `.any`
	// (CS1001, net/http transport.go logf). getCSharpTypeName builds the delegate structurally via
	// iifeDelegateType (`Actionꓸꓸꓸ<@string, any>`); non-variadic signatures render identically
	// on both paths.
	if targetType := v.getExprType(typeAssertExpr.Type); targetType != nil {
		if _, isAnonSig := targetType.(*types.Signature); isAnonSig {
			typeExpr = v.getCSharpTypeName(targetType)
		}

		// An ERASED type parameter (`x.(PT)` under `[T any, PT interface{ *T; M() }]`) is asserted as the pointer it
		// stands for, `ж<T>`: the AST render spelled the Go parameter `PT`, which no C# scope declares.
		if typeParam, ok := types.Unalias(targetType).(*types.TypeParam); ok {
			if pointer, erased := v.typeParamErased(typeParam); erased {
				typeExpr = v.getCSharpTypeName(pointer)
			}
		}
	}

	receiver := v.convExpr(typeAssertExpr.X, nil)
	statement, undecided := v.assertedGoType(v.getExprType(typeAssertExpr.Type), exprType)

	if statement != "" {
		receiver += "." + statement
	}

	if targetType := v.getExprType(typeAssertExpr.Type); isFuncAssertTarget(targetType) {
		sigArg := assertedSigArg(targetType)

		if undecided && sigArg == "" {
			sigArg = `""`
		}

		return v.funcAssertExpr(receiver, typeExpr, exprType, safeAssertDescriminator, sigArg)
	}

	// Before the lengths: an unnamed channel type states its direction, and its element's lengths with it.
	if directions := chanAssertArgs(v.getExprType(typeAssertExpr.Type)); directions != "" {
		return v.chanAssertExpr(receiver, typeExpr, exprType, safeAssertDescriminator, directions)
	}

	// The asserted type's array lengths, which its C# type does not carry (assertedArrayDims.go).
	dimsArgs := v.assertedDimsArgs(v.getExprType(typeAssertExpr.Type))

	if undecided && dimsArgs == "" {
		dimsArgs = "[]"
	}

	if dimsArgs != "" {
		if safeAssertDescriminator != "" {
			return fmt.Sprintf("%s._<%s>(%s, %s)", receiver, typeExpr, safeAssertDescriminator, dimsArgs)
		}

		// No generated overload takes lengths, so a source is named here wherever it can be.
		if v.funcAssertSourceIsNameable(exprType) {
			return fmt.Sprintf("%s._<%s, %s>(%s)", receiver, v.getCSharpTypeName(exprType), typeExpr, dimsArgs)
		}

		return fmt.Sprintf("%s._<%s>(%s)", receiver, typeExpr, dimsArgs)
	}

	if safeAssertDescriminator != "" {
		return fmt.Sprintf("%s._<%s>(%s)", receiver, typeExpr, safeAssertDescriminator)
	}

	// Go prints the static interface the assertion started from ("io.Reader is *os.File, not
	// *bytes.Buffer"), which golib's `_<T>(this object)` cannot see. Three shapes, by what the source
	// interface can name; see assertSourceFormFor.
	switch form := v.assertSourceFormFor(exprType); form {
	case assertSourceExplicit:
		return fmt.Sprintf("%s._<%s, %s>()", receiver, v.getCSharpTypeName(exprType), typeExpr)
	case assertSourceWiden:
		receiver = fmt.Sprintf("((object)%s)", receiver)
	}

	return fmt.Sprintf("%s._<%s>()", receiver, typeExpr)
}

// assertedGoType says how an assertion to t from a value of the interface type source tells golib which Go type it names,
// where the C# type does not: `type Any interface{}` is emitted as `object`, so x.([]Any) and x.([]any) are one C# type, and
// a value that reflect built is of one or the other (golib's NamedTypeValue). A type that names such an interface is stated,
// `x.AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>(ᐧ)`. In generic code the type argument decides, which the C# type does not
// carry: undecided, and golib refuses such a value by name. With neither, the C# type says it all.
//
// A function that reads reflect.TypeFor[T]() has the name of T in a companion parameter (descriptorCompanion.go), so there
// x.(*T) is `x.IfGoType(typeof(ж<Tᴺ>))._<ж<T>>([])`. That says yes and never no: for T = []Any the companion is slice<object>,
// which does not name Any, so a value of another type stays undecided.
//
// Only an empty interface holds a value of an unnamed type, which has no methods.
func (v *Visitor) assertedGoType(t types.Type, source types.Type) (statement string, undecided bool) {
	if isIface, isEmpty := isInterface(source); isIface && !isEmpty {
		return "", false
	}

	if t == nil || !isUnnamedComposite(t) && !admitsUnnamedComposite(t) {
		return "", false
	}

	if admitsUnnamedComposite(t) {
		return "", true
	}

	if holdsInner(t, isTypeParamType) {
		if holdsInner(t, v.hasDescriptorCompanion) {
			statement = fmt.Sprintf("IfGoType(typeof(%s))", v.carrierTypeName(t))
		}

		return statement, true
	}

	// The forms that state lengths or directions are golib's undecided ones, so there an interface of any kind is stated.
	// A channel is the exception, for the text's sake: `x.(chan error)` stays as Go has it, and refuses.
	if !v.needsStatedType(t) {
		sized := assertedSigArg(t) != "" || chanAssertArgs(t) == "" && v.assertedDimsArgs(t) != ""

		if !(sized && (holdsInner(t, isInterfaceType) || holdsChanBelow(t))) && !(chanAssertArgs(t) != "" && (holdsInner(t, isInterfaceType) || holdsChanBelow(t))) {
			return "", false
		}
	}

	return fmt.Sprintf("AsGoType(typeof(%s))", v.carrierTypeName(t)), false
}

// hasDescriptorCompanion reports whether t is a type parameter of the function being written whose Go name it is given.
func (v *Visitor) hasDescriptorCompanion(t types.Type) bool {
	param, ok := types.Unalias(t).(*types.TypeParam)
	return ok && v.currentFuncCompanionNames[param] != ""
}

// carrierTypeName renders t with the descriptor carrier of each defined interface type in it, slice<Anyᴅ> for []Any, with that of each
// channel with a direction, slice<RecvChanᴅ<nint>> for []<-chan int, and the companion of each type parameter that has one, slice<Tᴺ> for
// []T. The carrier is no Go type, so a placeholder of the package under conversion stands for it while t is rendered.
func (v *Visitor) carrierTypeName(t types.Type) string {
	return v.carrierTypeNameBy(t, v.getCSharpTypeName)
}

// recordCarrierTypeName is carrierTypeName for a record in package_info.cs, where a converted file's import aliases do not exist: a type of
// another package is named by its package class, slice<SendChanᴅ<os_package.Signal>> for []chan<- os.Signal (shapeWitnessDeclType).
func (v *Visitor) recordCarrierTypeName(t types.Type) string {
	return v.carrierTypeNameBy(t, v.shapeWitnessDeclType)
}

// carrierTypeNameBy is carrierTypeName with spell for the types that need no carrier.
func (v *Visitor) carrierTypeNameBy(t types.Type, spell func(types.Type) string) string {
	var placeholders []string

	named := substituteInner(t, func(inner types.Type) types.Type {
		carrier := v.innerCarrierBy(inner, spell)

		if v.hasDescriptorCompanion(inner) {
			carrier = v.currentFuncCompanionNames[types.Unalias(inner).(*types.TypeParam)]
		}

		if carrier == "" {
			return nil
		}

		placeholder := fmt.Sprintf("carrier%dᴅ", len(placeholders)/2)
		placeholders = append(placeholders, placeholder, carrier)

		return types.NewNamed(types.NewTypeName(token.NoPos, v.pkg, placeholder, nil), types.NewStruct(nil, nil), nil)
	})

	return strings.NewReplacer(placeholders...).Replace(spell(named))
}

// innerCarrier is the descriptor carrier that stands for t inside another type, or "" where t is named by its own C# type.
func (v *Visitor) innerCarrier(t types.Type) string {
	return v.innerCarrierBy(t, v.getCSharpTypeName)
}

// innerCarrierBy is innerCarrier with spell for the types that need no carrier.
func (v *Visitor) innerCarrierBy(t types.Type, spell func(types.Type) string) string {
	if carrier := v.descriptorCarrierFor(types.Unalias(t)); carrier != "" {
		return carrier
	}

	channel, isChan := types.Unalias(t).(*types.Chan)

	if !isChan || channel.Dir() == types.SendRecv {
		return ""
	}

	elem := v.innerCarrierBy(channel.Elem(), spell)

	if elem == "" {
		elem = v.carrierTypeNameBy(channel.Elem(), spell)
	}

	name := "RecvChanᴅ"

	if channel.Dir() == types.SendOnly {
		name = "SendChanᴅ"
	}

	return fmt.Sprintf("global::go.golib.%s<%s>", name, elem)
}

// substituteInner rebuilds the unnamed type t with replace's answer for each type inside that it has one for.
func substituteInner(t types.Type, replace func(types.Type) types.Type) types.Type {
	inner := func(elem types.Type) types.Type {
		if replaced := replace(elem); replaced != nil {
			return replaced
		}

		return substituteInner(elem, replace)
	}

	tuple := func(vars *types.Tuple) *types.Tuple {
		var replaced []*types.Var

		for i := range vars.Len() {
			replaced = append(replaced, types.NewVar(vars.At(i).Pos(), vars.At(i).Pkg(), vars.At(i).Name(), inner(vars.At(i).Type())))
		}

		return types.NewTuple(replaced...)
	}

	switch shape := types.Unalias(t).(type) {
	case *types.Slice:
		return types.NewSlice(inner(shape.Elem()))
	case *types.Array:
		return types.NewArray(inner(shape.Elem()), shape.Len())
	case *types.Pointer:
		return types.NewPointer(inner(shape.Elem()))
	case *types.Chan:
		return types.NewChan(shape.Dir(), inner(shape.Elem()))
	case *types.Map:
		return types.NewMap(inner(shape.Key()), inner(shape.Elem()))
	case *types.Signature:
		return types.NewSignatureType(nil, nil, nil, tuple(shape.Params()), tuple(shape.Results()), shape.Variadic())
	}

	return t
}

// holdsInner reports whether is holds for a type inside the unnamed type t.
func holdsInner(t types.Type, is func(types.Type) bool) bool {
	found := false

	substituteInner(t, func(inner types.Type) types.Type {
		found = found || is(inner)
		return nil
	})

	return found
}

// isUnnamedComposite reports whether t is an unnamed type built from others, the kinds namesInterfaceCarrier reads.
func isUnnamedComposite(t types.Type) bool {
	switch types.Unalias(t).(type) {
	case *types.Slice, *types.Array, *types.Pointer, *types.Chan, *types.Map, *types.Signature:
		return true
	}

	return false
}

func isTypeParamType(t types.Type) bool {
	_, ok := types.Unalias(t).(*types.TypeParam)
	return ok
}

// admitsUnnamedComposite reports whether t is a type parameter whose constraint an unnamed composite type satisfies: one
// without methods, and whose terms, if it lists any, are not all basic types.
func admitsUnnamedComposite(t types.Type) bool {
	param, ok := types.Unalias(t).(*types.TypeParam)

	if !ok {
		return false
	}

	constraint, ok := param.Constraint().Underlying().(*types.Interface)

	if !ok || constraint.NumMethods() > 0 {
		return false
	}

	for i := range constraint.NumEmbeddeds() {
		union, isUnion := constraint.EmbeddedType(i).(*types.Union)

		if !isUnion {
			continue
		}

		basic := true

		for j := range union.Len() {
			_, isBasic := union.Term(j).Type().Underlying().(*types.Basic)
			basic = basic && isBasic
		}

		if basic {
			return false
		}
	}

	return true
}

// isFuncAssertTarget reports whether an asserted type is a Go func type, named or not: one whose C# form is a
// delegate.
func isFuncAssertTarget(targetType types.Type) bool {
	if targetType == nil {
		return false
	}

	_, isFunc := types.Unalias(targetType).Underlying().(*types.Signature)
	return isFunc
}

// funcAssertExpr renders an assertion to a func type through golib's `_ᶠ` forms, whose type argument is constrained
// to Delegate and carries no DynamicallyAccessedMembers annotation. The general `_<T>` annotates T with
// PublicMethods, which on a delegate reaches Delegate.CreateDelegate's RequiresUnreferencedCode overloads, so the
// trim analyzer reported every func-type assertion in a converted program (IL2026 and IL2111).
//
// The source interface is named, `x._ᶠ<I, F>()`, wherever the converter can name it, so a failure's text is Go's
// ("io.Reader is *os.File, not func()"): no generated overload exists for `_ᶠ`, so the bare form that names an
// exported interface through one would name "interface {}" here. `error` is named as well. A source that cannot
// be named takes the object form and the text "interface {}", as `_<T>` does for it; there is no other `_ᶠ`
// overload a bare call could bind, so the widened form is not needed.
//
// sigArg is the array lengths of the signature (assertedSigArg), or "".
func (v *Visitor) funcAssertExpr(receiver string, typeExpr string, sourceType types.Type, safeAssertDescriminator string, sigArg string) string {
	if safeAssertDescriminator != "" {
		if sigArg != "" {
			sigArg = ", " + sigArg
		}

		return fmt.Sprintf("%s._%s<%s>(%s%s)", receiver, FuncValueMarker, typeExpr, safeAssertDescriminator, sigArg)
	}

	if v.funcAssertSourceIsNameable(sourceType) {
		return fmt.Sprintf("%s._%s<%s, %s>(%s)", receiver, FuncValueMarker, v.getCSharpTypeName(sourceType), typeExpr, sigArg)
	}

	return fmt.Sprintf("%s._%s<%s>(%s)", receiver, FuncValueMarker, typeExpr, sigArg)
}

// chanAssertExpr renders an assertion to an UNNAMED channel type through golib's `_ᶜʰ` forms, which match the
// managed channel<T> and then the direction the value carries (chanAssertArgs): `ri._ᶜʰ</*<-*/channel<nint>>(
// GoChanDir.Recv)`, and `ri._ᶜʰ<channel<nint>>(ᐧ, GoChanDir.Both)` for the comma-ok form. The general `_<T>` matched the
// managed type alone, so an assertion to any of chan T, <-chan T and chan<- T held for all three. The source
// interface is named where funcAssertExpr names it, for Go's panic text.
func (v *Visitor) chanAssertExpr(receiver string, typeExpr string, sourceType types.Type, safeAssertDescriminator string, directions string) string {
	if safeAssertDescriminator != "" {
		return fmt.Sprintf("%s._%s<%s>(%s, %s)", receiver, ChanValueMarker, typeExpr, safeAssertDescriminator, directions)
	}

	if v.funcAssertSourceIsNameable(sourceType) {
		return fmt.Sprintf("%s._%s<%s, %s>(%s)", receiver, ChanValueMarker, v.getCSharpTypeName(sourceType), typeExpr, directions)
	}

	return fmt.Sprintf("%s._%s<%s>(%s)", receiver, ChanValueMarker, typeExpr, directions)
}

// funcAssertSourceIsNameable reports whether a func-type assertion, or one that states array lengths, can name its source interface: the universe
// `error`, or a named interface declared at package level that is of this package or exported. These are exactly
// the sources assertSourceFormFor names, either explicitly or through a generated overload.
func (v *Visitor) funcAssertSourceIsNameable(sourceType types.Type) bool {
	if sourceType == nil {
		return false
	}

	named, isNamed := types.Unalias(sourceType).(*types.Named)

	if !isNamed {
		return false
	}

	if _, isInterface := named.Underlying().(*types.Interface); !isInterface {
		return false
	}

	obj := named.Obj()
	pkg := obj.Pkg()

	if pkg == nil {
		return true
	}

	return obj.Parent() == pkg.Scope() && (pkg == v.pkg || obj.Exported())
}

// assertSourceForm is how a single-value assertion spells its source interface.
type assertSourceForm int

const (
	// assertSourceBare is `x._<T>()`. For an exported interface go2cs-gen emits an extension overload
	// `_<T>(this I source)` in the package's top-level `<pkg>_package_asserts` class, which C# picks over
	// golib's object form by identity conversion; for any other source the object form binds and the
	// text names "interface {}".
	assertSourceBare assertSourceForm = iota

	// assertSourceExplicit is `x._<I, T>()`, binding golib's `_<TSource, T>(this TSource)`. It is used
	// wherever the interface can be named but no generated overload is reachable: an unexported
	// interface is a private nested type that a top-level class cannot name in a signature; a generic
	// one takes no overload; and an exported one's overload may sit where C# lookup cannot reach it.
	assertSourceExplicit

	// assertSourceWiden is `((object)x)._<T>()`, for a source the file cannot name that embeds named
	// interfaces: left bare, the call would bind an embedded interface's overload and name THAT
	// interface (or be ambiguous, CS0121, between two), so it is cast to object and named "interface {}".
	assertSourceWiden
)

// assertSourceFormFor chooses the spelling for a single-value assertion on a value of static type
// sourceType.
//
// The converter can name the source in `x._<I, T>()` whenever the interface is declared at package level
// and is either of this package or exported (the alias or using that spells it is added as for any other
// reference), and then the text is exactly Go's. The bare form is kept where an overload is reachable,
// because it reads as Go does. Only an unexported interface of ANOTHER package, and one declared inside
// a function, cannot be named; those keep golib's object form and the text "interface {}", and are
// the residuals the BOARD row records.
func (v *Visitor) assertSourceFormFor(sourceType types.Type) assertSourceForm {
	if sourceType == nil {
		return assertSourceBare
	}

	named, isNamed := types.Unalias(sourceType).(*types.Named)

	if !isNamed {
		return assertSourceBare
	}

	iface, isInterface := named.Underlying().(*types.Interface)

	if !isInterface {
		return assertSourceBare
	}

	obj := named.Obj()
	pkg := obj.Pkg()

	// The universe `error` has golib's own `errorExtensions._<T>`.
	if pkg == nil {
		return assertSourceBare
	}

	generic := named.TypeParams().Len() > 0 || named.TypeArgs().Len() > 0
	declaredInPackageScope := obj.Parent() == pkg.Scope()
	nameable := declaredInPackageScope && (pkg == v.pkg || obj.Exported())

	if nameable {
		if generic || !obj.Exported() || !v.assertOverloadIsReachable(pkg) {
			return assertSourceExplicit
		}

		// Lookup stops at the FIRST level with ANY applicable candidate, and an embedded interface's
		// overload is applicable to the source. An embedded interface whose overload is found at an
		// earlier level than the source's own would be bound instead, compile, and name the wrong
		// interface. Every transitively embedded interface must therefore sit in the source's own
		// namespace or the root one, whose overloads share a level with it or follow it.
		if pkg != v.pkg && !embeddedInterfacesShareNamespace(named, make(map[*types.Named]bool)) {
			return assertSourceExplicit
		}

		return assertSourceBare
	}

	for i := 0; i < iface.NumEmbeddeds(); i++ {
		if embedded, ok := types.Unalias(iface.EmbeddedType(i)).(*types.Named); ok {
			if _, ok := embedded.Underlying().(*types.Interface); ok {
				return assertSourceWiden
			}
		}
	}

	return assertSourceBare
}

// assertOverloadIsReachable reports whether the `<pkg>_package_asserts` class of pkg is found by C#
// extension-method lookup from the file being converted, AHEAD of golib's `_<T>(this object)`.
//
// Lookup walks the enclosing namespaces from the innermost out. At each it tries the namespace's own
// types, then the namespace's using directives, and stops at the first level that has an applicable
// candidate. golib's object form is in the root namespace and applies to everything, so it ends the
// walk there: a class is found only if it is in the root namespace itself, or in the file's own
// namespace or one that encloses it, or is imported by a using directive of a file that is not itself
// in the root namespace (a using directive is tried after the types of ITS OWN namespace, and the root
// namespace's types include golib's). A file in the root namespace, as every `main` package and every
// root-level stdlib package is, can therefore not see an overload in any nested namespace.
func (v *Visitor) assertOverloadIsReachable(pkg *types.Package) bool {
	if pkg == v.pkg {
		return true
	}

	// The class path reads "io_package" for a root package and "io.fs_package" for a nested one; the
	// namespace is everything before the class segment, under the root namespace.
	namespace := packageClassNamespace(pkg)

	if namespace == RootNamespace {
		return true
	}

	if packageNamespace == RootNamespace {
		return false
	}

	if packageNamespace == namespace || strings.HasPrefix(packageNamespace, namespace+".") {
		return true
	}

	for _, usings := range []hashset.HashSet[string]{v.requiredUsings, v.methodNamespaceUsings} {
		for using := range usings {
			if resolved, ok := resolveUsingNamespace(using); ok && resolved == namespace {
				return true
			}
		}
	}

	return false
}

// packageClassNamespace is the C# namespace of the class a package's declarations live in, which is where
// its `<pkg>_package_asserts` class sits. A main package's is the root one, wherever its directory is.
func packageClassNamespace(pkg *types.Package) string {
	if pkg.Name() == "main" {
		return RootNamespace
	}

	classPath := convertImportPathToNamespace(pkg.Path(), PackageSuffix)
	lastDot := strings.LastIndex(classPath, ".")

	if lastDot == -1 {
		return RootNamespace
	}

	return RootNamespace + "." + classPath[:lastDot]
}

// embeddedInterfacesShareNamespace reports whether every named interface that source embeds, directly or
// through another, is declared in source's own namespace or in the root namespace.
func embeddedInterfacesShareNamespace(source *types.Named, visited map[*types.Named]bool) bool {
	iface, ok := source.Underlying().(*types.Interface)

	if !ok || source.Obj().Pkg() == nil {
		return true
	}

	own := packageClassNamespace(source.Obj().Pkg())

	for i := 0; i < iface.NumEmbeddeds(); i++ {
		embedded, ok := types.Unalias(iface.EmbeddedType(i)).(*types.Named)

		if !ok || visited[embedded] {
			continue
		}

		if _, isInterface := embedded.Underlying().(*types.Interface); !isInterface {
			continue
		}

		visited[embedded] = true

		if pkg := embedded.Obj().Pkg(); pkg != nil {
			if namespace := packageClassNamespace(pkg); namespace != own && namespace != RootNamespace {
				return false
			}
		}

		if !embeddedInterfacesShareNamespace(embedded, visited) {
			return false
		}
	}

	return true
}

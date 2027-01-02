// shapeWitness.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The NARROW SHAPE WITNESS. Design record: DESIGN-shape-witness-scout.md, sections 2 and 7-9, at commit 05e789558d
// (reviewed there; the record is not on master). The user-facing rule is GO2CS2013's row in docs/DiagnosticCodes.md.
//
// A generic declaration whose type parameter is under a NON-self method-set constraint, and whose own signature puts
// that parameter where the constraint proxies refuse it -- a generic NAMED type (ruling 1), or T inside a result, a
// map, a chan, a pointer, a nested slice or a generic named type (section 5) -- takes a WITNESS instead of a proxy:
//
//   - T stays the box (or the value) itself, so a result, a slice and a named type keep Go's own element type, Go's
//     aliasing, and Go's dynamic type through `any`;
//   - the declaration gains one type parameter per selected T, `where TI : struct, IΔshape<T>`, and every method call
//     through T becomes a static call through the witness, `TI.M(x)`;
//   - a generic named type whose OWN methods call T's methods carries the witness parameter too, so every mention of
//     it names the canonical witness for its pair.
//
// STAGE 1 (this file's scope): every piece in one package. A pair that needs another package's witness, an
// instantiation of another package's selected declaration, a method value through T, or a conversion of T to an
// interface is REFUSED BY NAME (GO2CS2013), so nothing silently miscompiles. Stage 2 adds the cross-package rules.

package main

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/build"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/packages"
)

// ShapeWitnessSuffix names a witness interface and its implementations: IΔshape<T>, IΔshapeOf<T>, EжIΔshape.
const ShapeWitnessSuffix = "Δshape"

// ShapeWitnessGenericSuffix names the generic witness IΔshapeOf<T> that serves a nominal T. ShapeWitnessDynSuffix names
// the dynamic witness IΔshapeDyn<T> that stage 2 places where no assembly can name a pair (DESIGN-shape-witness-scout,
// section 11); the converter does not emit it yet. GO2CS2015 reserves both beside IΔshape (markerGlyphReason).
const (
	ShapeWitnessGenericSuffix = ShapeWitnessSuffix + "Of"
	ShapeWitnessDynSuffix     = ShapeWitnessSuffix + "Dyn"
)

// shapeWitnessDecl is one selected declaration of the package being converted.
type shapeWitnessDecl struct {
	obj     types.Object             // the origin *types.Func or *types.TypeName
	tps     map[int]*types.TypeParam // the selected positions, by the declaration's own type-parameter index
	carrier bool                     // a function always carries witness parameters; a named type only when its own methods call T's

	// extras is, per selected position, the witness FAMILIES besides the position's own that it forwards T into
	// (shapeWitnessFamilies): one more witness parameter each, after every position's own (COORD's ruling on SF1).
	extras map[int][]*shapeWitnessExtra

	// named is the selected positions whose witness becomes part of a generic TYPE's C# name: every position of a type,
	// and a function's that hands its T to one (shapeWitnessComputeNamed).
	named map[int]bool
}

// shapeWitnessExtra is one witness family a selected position forwards its T into, other than the one its own
// declaration's package names for it: the package that declares that family's witnesses for the constraint (its HOME),
// a carrier of the home under it (shapeWitnessForeignArg reads the home's A2 choice through it), and the constraint
// itself, in the declaration's own type parameters.
type shapeWitnessExtra struct {
	home       *types.Package
	carrier    types.Object
	constraint *types.Named
	key        string // shapeWitnessFamilyKey(home, constraint)
	named      bool   // the family's witness becomes part of a type's name (shapeWitnessDecl.named)
}

// Package state: the selection, and the witness declarations the package emits into package_info.cs's <ShapeWitnesses>
// section (witness interfaces, generic witnesses, pair witnesses), one rendered line per declaration, keyed by its name.
var (
	shapeWitnessDecls = map[types.Object]*shapeWitnessDecl{}
	shapeWitnessPairs = map[string]string{}

	// shapeWitnessPairOwners is the element each pointer pair name serves, by the name's two Go-level parts, so two
	// packages' same-named types (two `v1.ObjectMeta`) are refused rather than sharing one witness.
	shapeWitnessPairOwners = map[shapeWitnessPairKey]types.Object{}

	// shapeWitnessReceiverOwners is the generic type each method's receiver type parameter belongs to: a receiver list
	// declares copies of its type's parameters, so shapeWitnessDeclOwning reads their owner here rather than matching
	// a name, which another declaration's parameter can share.
	shapeWitnessReceiverOwners = map[*types.TypeParam]types.Object{}
)

// shapeWitnessPairKey is a pointer pair witness's name before rendering: its element's leading name and its constraint.
type shapeWitnessPairKey struct {
	elem  string
	iface types.Object
}

// shapeWitnessProductionDeclared is, while a -tests conversion converts the variants of a test project that references
// production's, each witness struct production's own package_info.cs declares. A variant that declared one again would
// bind its test files to the copy, another C# type than the one in production's signatures (CS1661, CS1678: the MCP
// Go SDK). convertTestVariants sets and clears it, so resetShapeWitnessState leaves it alone.
var shapeWitnessProductionDeclared = map[string]bool{}

var shapeWitnessStructName = regexp.MustCompile(`\breadonly (?:partial )?struct ([^\s<:]+)`)

// readShapeWitnessDeclarations is the witness structs the ShapeWitnesses section of packageInfoFile declares.
func readShapeWitnessDeclarations(packageInfoFile string) map[string]bool {
	declared := map[string]bool{}
	content, err := os.ReadFile(packageInfoFile)

	if err != nil {
		return declared
	}

	inSection := false

	for _, line := range strings.Split(string(content), "\n") {
		switch {
		case strings.Contains(line, "<"+ShapeWitnessSection+">"):
			inSection = true
		case strings.Contains(line, "</"+ShapeWitnessSection+">"):
			inSection = false
		case inSection:
			if match := shapeWitnessStructName.FindStringSubmatch(line); match != nil {
				declared[match[1]] = true
			}
		}
	}

	return declared
}

// shapeWitnessProductionDeclares reports whether production already declares the witness name, which serves objects. A
// witness over anything a _test.go file declares is the tests' own, whatever its name.
func (v *Visitor) shapeWitnessProductionDeclares(name string, objects ...types.Object) bool {
	return shapeWitnessProductionDeclared[name] && !slices.ContainsFunc(objects, func(object types.Object) bool {
		return isTestFileObject(v.fset, object)
	})
}

// ShapeWitnessSection is package_info.cs's section of per-pair witnesses, inside the package class.
const ShapeWitnessSection = "ShapeWitnesses"

// shapeWitnessPair is one per-pair witness the package emits: `EжIΔshape` (pointer) or `EᴠIΔshape` (value).
type shapeWitnessPair struct {
	name    string     // the witness struct's C# name
	elem    types.Type // the type argument the witness serves (the box's element for a pointer)
	pointer bool
	iface   *types.Named       // the constraint interface, instantiated
	home    *types.Package     // the package that declares iface's witnesses, where it is neither this one nor iface's own
	open    []*types.TypeParam // the type parameters of iface that no method names, which a value pair takes as its own
}

func resetShapeWitnessState() {
	shapeWitnessDecls = map[types.Object]*shapeWitnessDecl{}
	shapeWitnessReceiverOwners = map[*types.TypeParam]types.Object{}
	shapeWitnessPairs = map[string]string{}
	shapeWitnessConversions = nil
	shapeWitnessPairOwners = map[shapeWitnessPairKey]types.Object{}
	shapeWitnessInlineConstraints = map[*types.TypeParam]*types.Named{}
	shapeWitnessPredictedLifts = map[*types.Interface]string{}
	shapeWitnessHomeUsings = map[string]string{}
	shapeWitnessMethodNamespaces = map[string]bool{}
	shapeWitnessAliased = nil
	shapeWitnessProductionInterfaces = map[*types.TypeName]bool{}
	shapeWitnessVariantRecorded = map[*types.TypeName]bool{}

	// Another package's selection registers the lifts of its in-place constraints in shapeWitnessInlineConstraints, so it is
	// read again once those are gone. A -tests variant resets this state between its refusals and its emission.
	shapeWitnessForeign = map[string]*shapeWitnessForeignPackage{}
}

// shapeWitnessProductionInterfaces is, in a -tests variant, each witness interface of the package that production's
// own package_info.cs declares: the constraint of a declaration production selects, and every interface of the package
// that constraint embeds. The variant's assembly references production's, so the variant declares none of them again;
// it adds only the pairs and records its own test files' types need. Empty outside a -tests variant.
var shapeWitnessProductionInterfaces = map[*types.TypeName]bool{}

// shapeWitnessAliased is the unexported types of this package that its exported aliases name (shapeWitnessAliasedTypes).
var shapeWitnessAliased map[string]bool

// shapeWitnessVariantRecorded is each production-declared interface a -tests variant has taken its own records for.
var shapeWitnessVariantRecorded = map[*types.TypeName]bool{}

// shapeWitnessHomeUsings is the qualifier of each package the package does not import whose witnesses its C# names, by
// the namespace it resolves to (wrap's Holder naming check's witnesses through lib's Client): package_info.cs's
// forwarders, and the generators' copies of them, read only the usings package_info.cs declares. Recorded as files
// convert, sequentially, so it takes no lock (packageLock may be held).
var shapeWitnessHomeUsings = map[string]string{}

// shapeWitnessMethodNamespaces is each namespace package_info.cs imports so a pair witness's forwarders bind their
// element's methods: a forwarder calls `self.GetName()`, a C# extension method of the class that hosts the method, and
// C# finds that class only in an enclosing namespace or one a using directive imports. A source file calling the method
// imports the host's namespace (addMethodPackageNamespaceUsing); package_info.cs declared only alias directives, which
// import no extension methods, so a witness over another package's pointer in a namespace that does not enclose this
// package's (client-go tools/cache's v1ꓸObjectMetaжObjectΔshape over metav1) found none (CS1929). The usings go inside
// the file-scoped namespace (applyShapeWitnessMethodUsings), never with the compilation-unit directives, where the
// [assembly:] records name package classes bare. Recorded as pairs render, sequentially, so it takes no lock
// (shapeWitnessPairs).
var shapeWitnessMethodNamespaces = map[string]bool{}

// recordShapeWitnessMethodNamespace records the namespace of pkg, whose class hosts a method a pair witness forwards to,
// unless it is the root namespace or encloses this package's (C# finds a class of an enclosing namespace unimported).
func recordShapeWitnessMethodNamespace(pkg *types.Package) {
	if pkg == nil {
		return
	}

	namespace := packageClassNamespace(pkg)

	if namespace == RootNamespace || packageNamespace == namespace || strings.HasPrefix(packageNamespace, namespace+".") {
		return
	}

	shapeWitnessMethodNamespaces[namespace] = true
}

// shapeWitnessInlineConstraints names a method constraint written IN PLACE, `[T interface{ Len() int }]` or the inline
// spelling of the pointer-method idiom, `[T any, PT interface{ *T; Set(string) }]`, by its lift's view (`Sized_T`,
// `FromStrings_PT[T]`, namedMethodConstraint), so the witness reads it exactly as it reads the named spellings `T Sizer`
// and `PT Setter[T]`. Filled by the selection, which has a visitor to ask.
var shapeWitnessInlineConstraints = map[*types.TypeParam]*types.Named{}

// shapeWitnessAliasViews holds shapeWitnessAliasView's answer for each alias, so that every type parameter under one alias has
// one named constraint.
var (
	shapeWitnessAliasViews     = map[*types.TypeName]*types.Named{}
	shapeWitnessAliasViewsLock sync.Mutex
)

// shapeWitnessAliasView is the named view of a constraint that is an alias of an interface without a name, `type Messager =
// interface{ Message() string }`: an interface with the alias's own declaration for its name, so its witness is
// `MessagerΔshape`. The C# interface behind the alias gets a name of its own while its file is written (`Messagerᴛ1`), and
// nothing of a witness spells it. An alias with type parameters, `type Holder[T any] = interface{ Get() T }`, has a generic view,
// and Holder[int] is an instance of it. Nil for any other constraint, and for an alias declared in a function.
func shapeWitnessAliasView(constraint types.Type) *types.Named {
	alias, ok := constraint.(*types.Alias)

	for ok {
		next, again := alias.Rhs().(*types.Alias)

		if !again {
			break
		}

		alias = next
	}

	if !ok {
		return nil
	}

	obj := alias.Obj()
	iface, isInterface := alias.Rhs().(*types.Interface)

	if !isInterface || iface.NumMethods() == 0 || obj.Pkg() == nil || obj.Parent() != obj.Pkg().Scope() {
		return nil
	}

	shapeWitnessAliasViewsLock.Lock()
	defer shapeWitnessAliasViewsLock.Unlock()

	view := shapeWitnessAliasViews[obj]

	if view == nil {
		view = types.NewNamed(obj, nil, nil)

		origin := alias.Origin()
		fresh := make([]*types.TypeParam, origin.TypeParams().Len())
		mapping := make(map[*types.TypeParam]types.Type, len(fresh))

		for i := range fresh {
			declared := origin.TypeParams().At(i)
			fresh[i] = types.NewTypeParam(types.NewTypeName(declared.Obj().Pos(), obj.Pkg(), declared.Obj().Name(), nil), nil)
			mapping[declared] = fresh[i]
		}

		for i := range fresh {
			fresh[i].SetConstraint(substituteTypeParams(origin.TypeParams().At(i).Constraint(), mapping))
		}

		view.SetTypeParams(fresh)
		view.SetUnderlying(substituteTypeParams(types.Unalias(origin.Rhs()), mapping).Underlying())
		shapeWitnessAliasViews[obj] = view
	}

	if alias.TypeArgs().Len() == 0 {
		return view
	}

	args := make([]types.Type, alias.TypeArgs().Len())

	for i := range args {
		args[i] = alias.TypeArgs().At(i)
	}

	instance, err := types.Instantiate(nil, view, args, false)

	if err != nil {
		return nil
	}

	named, _ := instance.(*types.Named)

	return named
}

// shapeWitnessNominal reports whether the interface of a witness is one that a C# type can implement and a clause can name. An
// alias with type parameters is none: C# has no such alias, and go2cs declares no interface for it. What would take the
// generic witness (IΔshapeOf) takes a pair or the dynamic one there. So does a constraint written in place that mentions its own
// pointer, `[T any, PT interface{ *T; Next() PT }]`: its lift says ж<T> for PT, and only a box can be the argument.
func shapeWitnessNominal(iface *types.Named) bool {
	if inlineLiftNamesPointer(iface.Obj()) {
		return false
	}

	return !iface.Obj().IsAlias() || iface.Origin().TypeParams().Len() == 0
}

// shapeWitnessNamedConstraint is the named interface a witness is built from: the constraint itself when it is named,
// the view of an alias of one that is not, else the registered lift view of one written in place, else nil.
func shapeWitnessNamedConstraint(tp *types.TypeParam) *types.Named {
	if named, ok := types.Unalias(tp.Constraint()).(*types.Named); ok {
		return named
	}

	if view := shapeWitnessAliasView(tp.Constraint()); view != nil {
		return view
	}

	return shapeWitnessInlineConstraints[tp]
}

// registerShapeWitnessInlineConstraint records an in-place method constraint's lift view. The selection runs before
// any file is visited, so the lift is usually not named yet; its name is then the one liftTypeParamConstraints will give
// it, `<owner>_<parameter>` (predicted), which the lift confirms (confirmShapeWitnessInlineLift).
func (v *Visitor) registerShapeWitnessInlineConstraint(tp *types.TypeParam, predicted string) {
	iface, isInterface := tp.Constraint().(*types.Interface)

	if !isInterface {
		return
	}

	if _, ok := pointerMethodCore(tp); !ok && (iface.NumMethods() == 0 || !isMethodSetBeyondComparable(iface) && constraintWithoutMethods(iface) == nil) {
		return
	}

	if named, resolved, ok := v.namedMethodConstraint(tp); ok && resolved {
		shapeWitnessInlineConstraints[tp] = named
		return
	}

	if predicted == "" {
		return
	}

	// An owner named like a C# keyword is escaped (`@double`), and its lift is not (`double_T`).
	predicted = strings.TrimPrefix(predicted, "@")

	// An equal constraint above this one gave the lift its name (equalInlineConstraints.go).
	lifted := inlineConstraintLifted(iface)

	if lifted != iface {
		predicted = cmp.Or(shapeWitnessPredictedLifts[lifted], predicted)
	}

	captured := inlineConstraintLiftArgs(iface, lifted)
	origin, _ := v.inlineConstraintOrigin(tp.Obj().Pkg(), iface, captured, predicted)

	if len(captured) == 0 {
		shapeWitnessInlineConstraints[tp] = origin
		shapeWitnessPredictedLifts[iface] = predicted
		return
	}

	args := make([]types.Type, len(captured))

	for i, param := range captured {
		args[i] = param
	}

	if instance, err := types.Instantiate(nil, origin, args, false); err == nil {
		if named, ok := instance.(*types.Named); ok {
			shapeWitnessInlineConstraints[tp] = named
			shapeWitnessPredictedLifts[iface] = predicted
		}
	}
}

// registerShapeWitnessReceiverConstraints gives a method's receiver type parameters the lift views of its type's: the
// receiver list declares copies, which carry the type's inline constraints over themselves (`func (b *box[T, P])`).
func registerShapeWitnessReceiverConstraints(pkg *packages.Package, files []*ast.File) {
	for _, file := range files {
		for _, decl := range file.Decls {
			funcDecl, ok := decl.(*ast.FuncDecl)

			if !ok || funcDecl.Recv == nil {
				continue
			}

			fn, ok := pkg.TypesInfo.Defs[funcDecl.Name].(*types.Func)

			if !ok || fn.Signature().RecvTypeParams() == nil {
				continue
			}

			owner := shapeWitnessReceiverNamed(fn.Signature().Recv().Type())

			if owner == nil {
				continue
			}

			declared, copies := owner.Type().(*types.Named).TypeParams(), fn.Signature().RecvTypeParams()
			mapping := make(map[*types.TypeParam]types.Type, copies.Len())

			for i := range min(declared.Len(), copies.Len()) {
				mapping[declared.At(i)] = copies.At(i)
			}

			for i := range min(declared.Len(), copies.Len()) {
				if lift := shapeWitnessInlineConstraints[declared.At(i)]; lift != nil {
					if view, ok := substituteTypeParams(lift, mapping).(*types.Named); ok {
						shapeWitnessInlineConstraints[copies.At(i)] = view
					}
				}
			}
		}
	}
}

// shapeWitnessPredictedLifts is the lift name the selection predicted for each inline pointer-method constraint.
var shapeWitnessPredictedLifts = map[*types.Interface]string{}

// confirmShapeWitnessInlineLift checks a lift against the name the selection predicted for it, and says so loudly when
// they differ: the witness would then name an interface the lift does not declare.
func (v *Visitor) confirmShapeWitnessInlineLift(iface *types.Interface, liftName string) {
	predicted, ok := shapeWitnessPredictedLifts[iface]

	if !ok {
		return
	}

	if idx := strings.IndexByte(liftName, '<'); idx >= 0 {
		liftName = liftName[:idx]
	}

	if liftName != predicted {
		v.showWarning("@confirmShapeWitnessInlineLift - the pointer-method constraint lifted as `%s` where its shape witness names `%s`; emission will not compile", liftName, predicted)
	}
}

// shapeWitnessTypeParamFieldNames maps each type parameter of a list to the first name of its field, the name an inline
// constraint's lift takes after its owner (`[A, B interface{…}]` lifts once, under A).
func shapeWitnessTypeParamFieldNames(list *ast.FieldList) []string {
	var names []string

	if list == nil {
		return names
	}

	for _, field := range list.List {
		for range field.Names {
			names = append(names, field.Names[0].Name)
		}
	}

	return names
}

// shapeWitnessSelfReferential is the SELECTION-ONLY predicate (decision (b), 2026-11-18): the constraint mentions
// the type parameter anywhere, interface METHOD SIGNATURES included, so `interface{ Less(T) bool }` is self-referential
// and stays on the self route. typeMentionsTypeParam itself is not changed: it has nine other callers.
func shapeWitnessSelfReferential(tp *types.TypeParam) bool {
	if typeMentionsTypeParam(tp.Constraint(), tp, map[types.Type]bool{}) {
		return true
	}

	iface, ok := tp.Constraint().Underlying().(*types.Interface)

	if !ok {
		return false
	}

	for i := range iface.NumMethods() {
		if typeMentionsTypeParam(iface.Method(i).Type(), tp, map[types.Type]bool{}) {
			return true
		}
	}

	return false
}

// shapeWitnessSelfHeld reports whether a value of type t HOLDS a value of the self-referential type parameter tp, or
// shares storage that does: tp itself, a pointer, slice, array, map or channel of it, a struct field of either, or
// another generic type over it. The self-referential proxy is a C# object of its own around the caller's box, so a
// value read out of such a position is the proxy where Go's is the pointer, and a slice of boxes is not a slice of
// proxies; the witness keeps T as the box itself. A func type holds none: its parameters and results convert at the
// call (crypto/internal/fips140/ecdsa's `newPoint func() (P, error)`), and a type argument whose own parameter is
// self-constrained (`*Graph[N]`) is that type's to answer.
func shapeWitnessSelfHeld(t types.Type, tp *types.TypeParam) bool {
	switch x := types.Unalias(t).(type) {
	case *types.TypeParam:
		return x == tp
	case *types.Pointer:
		return shapeWitnessSelfHeld(x.Elem(), tp)
	case *types.Slice:
		return shapeWitnessSelfHeld(x.Elem(), tp)
	case *types.Array:
		return shapeWitnessSelfHeld(x.Elem(), tp)
	case *types.Chan:
		return shapeWitnessSelfHeld(x.Elem(), tp)
	case *types.Map:
		return shapeWitnessSelfHeld(x.Key(), tp) || shapeWitnessSelfHeld(x.Elem(), tp)
	case *types.Struct:
		for i := range x.NumFields() {
			if shapeWitnessSelfHeld(x.Field(i).Type(), tp) {
				return true
			}
		}
	case *types.Named:
		if _, isFunc := x.Underlying().(*types.Signature); isFunc {
			return false
		}

		for i := range x.TypeArgs().Len() {
			if !shapeWitnessSelfReferential(x.Origin().TypeParams().At(i)) && shapeWitnessSelfHeld(x.TypeArgs().At(i), tp) {
				return true
			}
		}
	}

	return false
}

// shapeWitnessKeepsProxy reports whether parameter i of the generic type named, self-constrained, stays on the constraint
// proxy: its values are reached only behind a func (fips140/ecdsa's `Curve[P Point[P]]` with `newPoint func() (P, error)`),
// where every use converts at a call, and no method of the constraint shares the element's storage. A type that holds a
// T takes a shape witness, and so does a struct whose fields do not name T at all, only its methods (`type Equal[T Item[T]]
// struct{}` with `Equal(a, b T) bool`): it is made to be handed on, `Store[T, *Equal[T]]`, where its methods must take the
// T the other parameter is, not the proxy.
func shapeWitnessKeepsProxy(named *types.Named, i int) bool {
	named = named.Origin()
	tp := named.TypeParams().At(i)

	if shapeWitnessNamesOwnCarrier(tp) {
		return true
	}

	if st, isStruct := named.Underlying().(*types.Struct); isStruct && !shapeWitnessFieldsName(st, tp) {
		for method := range named.Methods() {
			if typeMentionsTypeParam(method.Type(), method.Signature().RecvTypeParams().At(i), map[types.Type]bool{}) {
				return false
			}
		}
	}

	return !shapeWitnessSelfHeld(named.Underlying(), tp) && !shapeWitnessSelfUnforwardable(tp)
}

// shapeWitnessFieldsName reports whether a field of st names tp at any depth, a func's parameter or result included.
func shapeWitnessFieldsName(st *types.Struct, tp *types.TypeParam) bool {
	for field := range st.Fields() {
		if inner, ok := types.Unalias(field.Type()).(*types.Struct); ok && shapeWitnessFieldsName(inner, tp) || typeMentionsTypeParam(field.Type(), tp, map[types.Type]bool{}) {
			return true
		}
	}

	return false
}

// shapeWitnessSelfPlain reports whether the function's parameters and results name the self-constrained tp only by itself
// (`smaller[T Lesser[T]](a, b T) T`), and no method of the constraint shares its storage. The call converts such a T to and
// from the constraint proxy, so a pointer instantiation in the function's own package needs no witness. A func over tp is
// not plain: the call hands the caller's func on as it is, and a `func() *item` is no func that returns the proxy (CS8934).
func shapeWitnessSelfPlain(sig *types.Signature, tp *types.TypeParam) bool {
	held := func(vars *types.Tuple) bool {
		for i := range vars.Len() {
			if t := vars.At(i).Type(); types.Unalias(t) != types.Type(tp) && (shapeWitnessSelfHeld(t, tp) || shapeWitnessSelfInFunc(t, tp)) {
				return true
			}
		}

		return false
	}

	return !held(sig.Params()) && !held(sig.Results()) && !shapeWitnessSelfUnforwardable(tp)
}

// shapeWitnessSelfInFunc reports whether t is, points to or is a sequence of a func type over tp, written in place or
// named (`type Less[T any] func(a, b T) bool`).
func shapeWitnessSelfInFunc(t types.Type, tp *types.TypeParam) bool {
	switch x := types.Unalias(t).(type) {
	case *types.Pointer:
		return shapeWitnessSelfInFunc(x.Elem(), tp)
	case *types.Slice:
		return shapeWitnessSelfInFunc(x.Elem(), tp)
	case *types.Array:
		return shapeWitnessSelfInFunc(x.Elem(), tp)
	case *types.Chan:
		return shapeWitnessSelfInFunc(x.Elem(), tp)
	case *types.Map:
		return shapeWitnessSelfInFunc(x.Elem(), tp)
	}

	_, isFunc := t.Underlying().(*types.Signature)

	return isFunc && typeMentionsTypeParam(t, tp, map[types.Type]bool{})
}

// shapeWitnessNamesProxiedType reports whether the function decl names, in its signature or its body, a generic type over
// its self-constrained tp that stays on the constraint proxy (shapeWitnessKeepsProxy): the type's clause then needs tp to
// be the proxy, so the function stays on it too (fips140/ecdsa's `sign[P Point[P]](c *Curve[P], …)`).
func shapeWitnessNamesProxiedType(info *types.Info, decl *ast.FuncDecl, tp *types.TypeParam) bool {
	names := false

	ast.Inspect(decl, func(n ast.Node) bool {
		ident, ok := n.(*ast.Ident)

		if !ok || names {
			return !names
		}

		typeName, ok := info.Uses[ident].(*types.TypeName)

		if !ok {
			return true
		}

		named, ok := types.Unalias(typeName.Type()).(*types.Named)
		instance := info.Instances[ident]

		if !ok || instance.TypeArgs == nil {
			return true
		}

		for i := range min(named.TypeParams().Len(), instance.TypeArgs.Len()) {
			if typeMentionsTypeParam(instance.TypeArgs.At(i), tp, map[types.Type]bool{}) && shapeWitnessSelfReferential(named.TypeParams().At(i)) && shapeWitnessKeepsProxy(named, i) {
				names = true
			}
		}

		return !names
	})

	return names
}

// shapeWitnessNamesOwnCarrier reports whether a method of tp's constraint names a generic type over tp whose own
// parameter is self-constrained (Go 1.26's `GraphNode[N GraphNode[N]]` with `Owner() *Graph[N]`). That type would carry
// the witness being declared, so the witness interface would need itself as a type argument, and a value's witness would
// be a type with no finite name. Such a constraint keeps the proxy, which passes the type as written on both sides.
func shapeWitnessNamesOwnCarrier(tp *types.TypeParam) bool {
	named := shapeWitnessNamedConstraint(tp)

	if named == nil || !shapeWitnessSelfReferential(tp) {
		return false
	}

	iface, ok := named.Underlying().(*types.Interface)

	if !ok {
		return false
	}

	names := func(t types.Type) bool {
		instance, ok := t.(*types.Named)

		if !ok {
			return false
		}

		for i := range instance.TypeArgs().Len() {
			if instance.TypeArgs().At(i) == types.Type(tp) && shapeWitnessSelfReferential(instance.Origin().TypeParams().At(i)) {
				return true
			}
		}

		return false
	}

	for i := range iface.NumMethods() {
		if typeMentions(iface.Method(i).Type(), map[types.Type]bool{}, names) {
			return true
		}
	}

	return false
}

// shapeWitnessSelfUnforwardable reports whether a method of tp's self-referential constraint passes a value that shares
// the element's own storage (`Children() []N`), which the proxy cannot forward (GO2CS2002) and a witness hands on as it is, or
// whether the constraint has no proxy at all (constraintBeyondProxy).
func shapeWitnessSelfUnforwardable(tp *types.TypeParam) bool {
	if constraintBeyondProxy(tp) {
		return true
	}

	interfaceName, iface, self, ok := selfReferentialConstraint(tp)

	return ok && len(unforwardableConstraintMethods(interfaceName, iface, self)) > 0
}

// shapeWitnessConstraint reports whether the type parameter's constraint is one a witness can carry: a NON-self method
// set, NAMED, and declared in the type parameter's own package. An inline constraint (lifted by the converter) keeps
// today's routes -- the proxy where it applies, GO2CS2005/2006 where it does not; another package's interface is
// shapeWitnessForeignConstraint's.
func shapeWitnessConstraint(tp *types.TypeParam) bool {
	named := shapeWitnessNamedConstraint(tp)
	ok := named != nil

	if !ok || named.Obj().Pkg() == nil || tp.Obj().Pkg() == nil || named.Obj().Pkg().Path() != tp.Obj().Pkg().Path() {
		return false
	}

	iface, ok := named.Underlying().(*types.Interface)

	if _, pointerMethod := pointerMethodCore(tp); pointerMethod {
		return true
	}

	// comparable beside methods (`interface{ comparable; GetName() string }`, client-go's cache.Object) is admitted
	// with the predicate the declaration's own clause uses: the witness keeps T as the box or the value itself, so ==
	// stays Go's (pointer identity for a box), which is what keeps comparable off the constraint proxy.
	return ok && iface.NumMethods() > 0 && (isMethodSetBeyondComparable(iface) || isMethodSetWithPointerNamedUnion(iface) || constraintWithoutMethods(iface) != nil) && !shapeWitnessNamesOwnCarrier(tp)
}

// shapeWitnessForeignConstraint is shapeWitnessConstraint for a NAMED constraint of another package: the same shapes. An
// exported declaration of a library is kept from its own source (DECLARATION-INTRINSIC); an unexported one, or any of a
// program's, where a pointer instantiates it (THE PREDICATE), as under a local constraint. Without that, an unexported
// generic that appends to a []T it is handed and returns it was refused (GO2CS2006): the widening copy the proxy route
// takes would lose the write the caller sees through its own backing array.
func shapeWitnessForeignConstraint(tp *types.TypeParam) bool {
	named := shapeWitnessNamedConstraint(tp)

	if named == nil || tp.Obj().Pkg() == nil {
		return false
	}

	// The predeclared error belongs to no package, so it is foreign to every one, and none publishes its witnesses: a
	// package declares them for its own declarations, as it does for another package's interface.
	if pkg := named.Obj().Pkg(); pkg == nil && !isPredeclaredError(named) || pkg != nil && pkg.Path() == tp.Obj().Pkg().Path() {
		return false
	}

	iface, ok := named.Underlying().(*types.Interface)

	// The pointer-method idiom under another package's constraint, `func extract[T low.Buildable[N], N any]`.
	if _, pointerMethod := pointerMethodCore(tp); pointerMethod {
		return true
	}

	return ok && iface.NumMethods() > 0 && (isMethodSetBeyondComparable(iface) || isMethodSetWithPointerNamedUnion(iface) || constraintWithoutMethods(iface) != nil) && !shapeWitnessNamesOwnCarrier(tp)
}

// shapeWitnessRefusedAcross reports whether a declaration's selected positions include one today's routes refuse for
// a pointer from another package: any but the pointer-method idiom's, whose box erasure converts every pointer (its
// declarations stay on stage 1's predicate, so zap's and protobuf's keep today's arity).
func shapeWitnessRefusedAcross(tps map[int]*types.TypeParam) bool {
	for _, tp := range tps {
		if _, pointerMethod := pointerMethodCore(tp); !pointerMethod || namedPointerCorePlusMethods(tp) {
			return true
		}
	}

	return false
}

// shapeWitnessAliasingReach reports whether t, a parameter or result of the signature, carries the type parameter where
// the proxy or the interface form would be of another type than the caller's. A []T parameter is one (issue 80): the caller's
// slice was widened, an element-wise copy that saw no write made to the slice during the call, and it was refused where the
// body could show the difference (GO2CS2006). With a witness T is the pointer, and the slice goes in as it is.
func shapeWitnessAliasingReach(t types.Type, tp *types.TypeParam) bool {
	switch x := types.Unalias(t).(type) {
	case *types.Slice:
		return typeMentionsTypeParam(x.Elem(), tp, map[types.Type]bool{})
	case *types.Map, *types.Chan, *types.Pointer, *types.Array, *types.Struct:
		return typeMentionsTypeParam(x, tp, map[types.Type]bool{})
	case *types.Named:
		return x.TypeArgs() != nil && typeMentionsTypeParam(x, tp, map[types.Type]bool{})
	}

	return false
}

// siblingHolding returns another type parameter of the function that is constrained to a type that holds tp, `[S ~[]E, E Named]`:
// the type argument for S holds the pointer itself, so the one for E must be the pointer too. A constraint whose METHODS
// name tp holds none (`[E key, D keyHolder[E]]`): D's argument is widened over key's interface form, which a witnessed E would
// leave behind (crypto/mlkem's testRoundTrip, CS0311). placed is false where a witness for tp would not compile: S has methods
// of its own beside the term (its C# interface is closed over the constraint, CS0315), or the term is a struct with a field of
// tp (S and the struct it converts to are two C# types, CS0030).
func siblingHolding(sig *types.Signature, tp *types.TypeParam) (sibling *types.TypeParam, placed bool) {
	var holds func(t types.Type) (held, isStruct bool)

	holds = func(t types.Type) (held, isStruct bool) {
		if union, ok := types.Unalias(t).(*types.Union); ok {
			for i := range union.Len() {
				if held, isStruct = holds(union.Term(i).Type()); held {
					return
				}
			}

			return false, false
		}

		_, isTypeParam := types.Unalias(t).(*types.TypeParam)

		if iface, ok := t.Underlying().(*types.Interface); ok && !isTypeParam {
			for i := range iface.NumEmbeddeds() {
				if held, isStruct = holds(iface.EmbeddedType(i)); held {
					return
				}
			}

			return false, false
		}

		if fields, ok := types.Unalias(t).(*types.Struct); ok {
			for i := range fields.NumFields() {
				if typeMentionsTypeParam(fields.Field(i).Type(), tp, map[types.Type]bool{}) {
					return true, true
				}
			}

			return false, true
		}

		return typeMentionsTypeParam(t, tp, map[types.Type]bool{}), false
	}

	for i := range sig.TypeParams().Len() {
		other := sig.TypeParams().At(i)

		if other == tp {
			continue
		}

		// The pointer-method idiom, `[T Named, PT interface{ *T; Next() }]`: PT is erased to the box of T, so it closes over no
		// interface, and a T whose pointer has methods is no pointer.
		if _, pointerMethod := pointerMethodCore(other); pointerMethod {
			continue
		}

		if held, isStruct := holds(other.Constraint()); held {
			iface, ok := other.Constraint().Underlying().(*types.Interface)
			placed = !isStruct && !(ok && iface.NumMethods() > 0)

			if sibling = other; !placed {
				return sibling, false
			}
		}
	}

	return sibling, placed
}

// shapeWitnessSiblingHolds reports whether another type parameter holds tp in a form that asks for a witness and takes one.
func shapeWitnessSiblingHolds(sig *types.Signature, tp *types.TypeParam) bool {
	sibling, placed := siblingHolding(sig, tp)

	return sibling != nil && placed
}

// shapeWitnessUnplaced reports whether another type parameter holds tp in a form no witness is placed for. The function keeps
// the constraint proxy, which refuses a pointer there by name (refuseNonSelfConstraintProxies).
func shapeWitnessUnplaced(sig *types.Signature, tp *types.TypeParam) bool {
	sibling, placed := siblingHolding(sig, tp)

	return sibling != nil && !placed
}

// shapeWitnessZeroObserved reports whether decl's body makes a zero value of tp and uses a value of tp as a method
// receiver or as an interface. Go's zero value of `T` = `*P` is a nil `*P`, whose methods run and which an interface holds
// as a typed nil; the interface form and the constraint proxy both have a null there instead, which is a nil interface.
// The witness leaves T the box, so the zero value stays the nil pointer. Which value reaches the use is not traced.
func shapeWitnessZeroObserved(decl *ast.FuncDecl, info *types.Info, tp *types.TypeParam) bool {
	// holds reports whether a zero value of t gives a zero value of tp: tp itself, an array element or a struct field, or
	// what a missing map key or a closed channel answers. A nil slice, pointer or func holds none.
	var holds func(t types.Type) bool

	holds = func(t types.Type) bool {
		if t == nil {
			return false
		}

		if t = types.Unalias(t); t == types.Type(tp) {
			return true
		}

		switch x := t.Underlying().(type) {
		case *types.Array:
			return holds(x.Elem())
		case *types.Map:
			return holds(x.Elem())
		case *types.Chan:
			return holds(x.Elem())
		case *types.Struct:
			if named, ok := t.(*types.Named); ok {
				return typeMentionsTypeParam(named, tp, map[types.Type]bool{})
			}

			for i := range x.NumFields() {
				if holds(x.Field(i).Type()) {
					return true
				}
			}
		}

		return false
	}

	makesZero := false

	// A slice made or grown with spare capacity holds zero values past its length, which a reslice past the length shows
	// (`s := make([]T, 0, 2); s = s[:1]`). reslices is a reslice whose end is not known to be within the length.
	spare, reslices := false, false

	if decl.Type.Results != nil {
		for _, field := range decl.Type.Results.List {
			makesZero = makesZero || len(field.Names) > 0 && holds(info.TypeOf(field.Type))
		}
	}

	ast.Inspect(decl.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ValueSpec:
			makesZero = makesZero || len(x.Values) == 0 && x.Type != nil && holds(info.TypeOf(x.Type))
		case *ast.CompositeLit:
			makesZero = makesZero || holds(info.TypeOf(x))
		case *ast.SliceExpr:
			if slice, ok := info.TypeOf(x.X).Underlying().(*types.Slice); ok && x.High != nil && holds(slice.Elem()) {
				reslices = reslices || !shapeWitnessWithinLength(info, x.X, x.High)
			}
		case *ast.TypeAssertExpr:
			makesZero = makesZero || x.Type != nil && holds(info.TypeOf(x.Type))
		case *ast.FuncLit:
			if signature, ok := info.TypeOf(x).(*types.Signature); ok {
				for i := range signature.Results().Len() {
					result := signature.Results().At(i)
					makesZero = makesZero || result.Name() != "" && holds(result.Type())
				}
			}
		case *ast.CallExpr:
			ident, ok := ast.Unparen(x.Fun).(*ast.Ident)

			if !ok || len(x.Args) == 0 {
				return true
			}

			if builtin, ok := info.Uses[ident].(*types.Builtin); ok {
				switch builtin.Name() {
				case "append":
					slice, ok := info.TypeOf(x).Underlying().(*types.Slice)
					spare = spare || ok && holds(slice.Elem())
				case "new":
					makesZero = makesZero || holds(info.TypeOf(x.Args[0]))
				case "make":
					made := info.TypeOf(x.Args[0])

					// `make([]T, 0, n)` holds its zero values past its length, where only a reslice shows them.
					if slice, ok := made.Underlying().(*types.Slice); ok && len(x.Args) > 1 {
						if length := info.Types[x.Args[1]].Value; length != nil && constant.Sign(length) == 0 {
							spare = spare || holds(slice.Elem())
							return true
						}

						made = slice.Elem()
					}

					makesZero = makesZero || holds(made)
				}
			}
		}

		return true
	})

	return (makesZero || spare && reslices) && len(typeParamObservations(decl, info, func(e ast.Expr) (string, bool) {
		if t := info.TypeOf(e); t != nil && types.Unalias(t) == types.Type(tp) {
			return types.ExprString(e), true
		}

		return "", false
	})) > 0
}

// shapeWitnessTestsType reports whether decl's body tests a value against its type parameter tp in a way that sees what C#
// passes for a pointer instead of the pointer. The address of a T handed to an interface parameter (`errors.As(err, &e)`)
// shows the constraint proxy, which has no `error` of its own and is no pointer the callee can store. Where decl takes a
// func that returns tp, a call projects that func to the constraint's interface (funcResultProjectionLocal), and a type
// switch case or an assertion whose type names tp then accepts every value that has the methods.
func shapeWitnessTestsType(decl *ast.FuncDecl, info *types.Info, sig *types.Signature, tp *types.TypeParam) bool {
	returned, tests := false, false

	for i := range sig.Params().Len() {
		if fn, ok := sig.Params().At(i).Type().Underlying().(*types.Signature); ok {
			for j := range fn.Results().Len() {
				returned = returned || types.Unalias(fn.Results().At(j).Type()) == types.Type(tp)
			}
		}
	}

	names := func(expr ast.Expr) bool {
		tv, ok := info.Types[expr]
		return ok && tv.IsType() && typeMentionsTypeParam(tv.Type, tp, map[types.Type]bool{})
	}

	ast.Inspect(decl.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.TypeAssertExpr:
			tests = tests || returned && x.Type != nil && names(x.Type)
		case *ast.TypeSwitchStmt:
			for _, clause := range x.Body.List {
				tests = tests || returned && slices.ContainsFunc(clause.(*ast.CaseClause).List, names)
			}
		case *ast.CallExpr:
			callee, ok := types.Unalias(info.TypeOf(x.Fun)).Underlying().(*types.Signature)

			if !ok || info.Types[x.Fun].IsType() {
				break
			}

			for i, arg := range x.Args {
				addr, ok := ast.Unparen(arg).(*ast.UnaryExpr)

				if !ok || addr.Op != token.AND || types.Unalias(info.TypeOf(addr.X)) != types.Type(tp) {
					continue
				}

				last := callee.Params().Len() - 1
				param := callee.Params().At(min(i, last)).Type()

				if callee.Variadic() && i >= last && !x.Ellipsis.IsValid() {
					param = param.(*types.Slice).Elem()
				}

				tests = tests || types.IsInterface(param)
			}
		}

		return !tests
	})

	return tests
}

// shapeWitnessMakesContainer reports whether decl's body writes a slice, map or channel type of its type parameter tp
// (`[]T{x}`, `make([]T, n)`, `map[T]bool{}`), declares a type that names tp, or shows a type that holds tp as an interface
// (`fmt.Printf("%T", &x)`), or asks for one in an assertion or a type switch (`a.(*T)`, `case Outer[T]:`), or reads the
// memory of a T through package unsafe (`unsafe.Sizeof(x)`). A pointer passes such a function the constraint proxy, and a
// caller in another package whose T cannot implement the constraint in C# passes the constraint's interface
// (foreignGenericValueCall.go): the []T would be a slice of that type, which no assertion to Go's own type finds; with a
// witness T stays the caller's own type. A generic function the body hands T to is read the same
// way (`wrap(x)`, where wrap returns `[]E{x}`), in pkg, the package that declares decl, or in a package that one imports:
// a conversion of decl's package and one of its importer's must agree.
func shapeWitnessMakesContainer(pkg *packages.Package, decl *ast.FuncDecl, tp *types.TypeParam, seen map[*types.TypeParam]bool) bool {
	if seen[tp] {
		return false
	}

	seen[tp] = true
	makes, info := false, pkg.TypesInfo
	var parents []ast.Node

	names := func(expr ast.Expr) bool {
		return types.Unalias(info.TypeOf(expr)) == types.Type(tp)
	}

	ast.Inspect(decl.Body, func(n ast.Node) bool {
		if n == nil {
			parents = parents[:len(parents)-1]
			return false
		}

		if makes {
			return false
		}

		switch t := n.(type) {
		case *ast.ArrayType:
			makes = t.Len == nil && names(t.Elt)
		case *ast.MapType:
			makes = names(t.Key) || names(t.Value)
		case *ast.ChanType:
			makes = names(t.Value)
		case *ast.TypeSpec:
			makes = typeNamesTypeParam(info, t.Type, tp.Obj())
		case *ast.TypeAssertExpr:
			makes = t.Type != nil && !names(t.Type) && typeNamesTypeParam(info, t.Type, tp.Obj())
		case *ast.TypeSwitchStmt:
			for _, clause := range t.Body.List {
				for _, listed := range clause.(*ast.CaseClause).List {
					makes = makes || !names(listed) && typeNamesTypeParam(info, listed, tp.Obj())
				}
			}
		case *ast.CallExpr:
			makes = foreignValueReadUnsafely(info, t, tp)
		case *ast.Ident:
			makes = shapeWitnessHandsToMaker(pkg, t, tp, seen)
		}

		if expr, ok := n.(ast.Expr); ok && !makes {
			makes = !foreignValueContainerAgrees(info, expr, tp, parents)
		}

		parents = append(parents, n)
		return true
	})

	return makes
}

// shapeWitnessHandsToMaker reports whether ident names a generic function at tp whose own body makes a container of it.
func shapeWitnessHandsToMaker(pkg *packages.Package, ident *ast.Ident, tp *types.TypeParam, seen map[*types.TypeParam]bool) bool {
	fn, ok := pkg.TypesInfo.Uses[ident].(*types.Func)
	instance := pkg.TypesInfo.Instances[ident]

	if !ok || instance.TypeArgs == nil {
		return false
	}

	owner, source := declaredGenericFunc(pkg, fn.Origin())

	if source == nil || source.Body == nil {
		return false
	}

	for i := range instance.TypeArgs.Len() {
		if types.Unalias(instance.TypeArgs.At(i)) == types.Type(tp) &&
			shapeWitnessMakesContainer(owner, source, fn.Origin().Type().(*types.Signature).TypeParams().At(i), seen) {
			return true
		}
	}

	return false
}

// declaredGenericFunc is the declaration of fn, a function pkg declares or imports, with the package that holds it; nil
// where the load carries no syntax for it.
func declaredGenericFunc(pkg *packages.Package, fn *types.Func) (*packages.Package, *ast.FuncDecl) {
	owner := loadedPackageSource(pkg, fn.Pkg())

	if owner == nil || owner.TypesInfo == nil {
		return nil, nil
	}

	for _, file := range owner.Syntax {
		if fn.Pos() < file.FileStart || fn.Pos() > file.FileEnd {
			continue
		}

		for _, decl := range file.Decls {
			if funcDecl, ok := decl.(*ast.FuncDecl); ok && owner.TypesInfo.Defs[funcDecl.Name] == types.Object(fn) {
				return owner, funcDecl
			}
		}
	}

	return nil, nil
}

// shapeWitnessWithinLength reports whether the end of a reslice of slice is the slice's own length, less than one, or
// zero (`s[:len(s)-1]`), so that the reslice shows no value past the length.
func shapeWitnessWithinLength(info *types.Info, slice, high ast.Expr) bool {
	switch x := ast.Unparen(high).(type) {
	case *ast.BinaryExpr:
		return x.Op == token.SUB && shapeWitnessWithinLength(info, slice, x.X)
	case *ast.CallExpr:
		if ident, ok := ast.Unparen(x.Fun).(*ast.Ident); ok && len(x.Args) == 1 {
			builtin, ok := info.Uses[ident].(*types.Builtin)
			return ok && builtin.Name() == "len" && types.ExprString(ast.Unparen(x.Args[0])) == types.ExprString(ast.Unparen(slice))
		}
	}

	value := info.Types[high].Value

	return value != nil && constant.Sign(value) == 0
}

// shapeWitnessMethodsUseTypeParam reports whether a generic named type's OWN methods call a method through one of its
// type parameters: then the type carries the witness parameter.
func shapeWitnessMethodsUseTypeParam(pkg *packages.Package, named *types.Named) bool {
	for _, file := range pkg.Syntax {
		for _, decl := range file.Decls {
			funcDecl, ok := decl.(*ast.FuncDecl)

			if !ok || funcDecl.Recv == nil || funcDecl.Body == nil {
				continue
			}

			fn, ok := pkg.TypesInfo.Defs[funcDecl.Name].(*types.Func)

			if !ok {
				continue
			}

			recv := fn.Type().(*types.Signature).Recv()

			if recv == nil || shapeWitnessReceiverNamed(recv.Type()) != named.Obj() {
				continue
			}

			uses := false

			ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
				if sel, ok := n.(*ast.SelectorExpr); ok {
					if tv, ok := pkg.TypesInfo.Types[sel.X]; ok {
						if _, isTypeParam := types.Unalias(tv.Type).(*types.TypeParam); isTypeParam {
							if selection, isSelection := pkg.TypesInfo.Selections[sel]; isSelection && selection.Kind() != types.FieldVal {
								uses = true
							}
						}
					}
				}

				return !uses
			})

			if uses {
				return true
			}
		}
	}

	return false
}

// shapeWitnessReceiverNamed is the origin type name of a method receiver's (possibly pointer) named type.
func shapeWitnessReceiverNamed(t types.Type) *types.TypeName {
	t = types.Unalias(t)

	if ptr, ok := t.(*types.Pointer); ok {
		t = types.Unalias(ptr.Elem())
	}

	if named, ok := t.(*types.Named); ok {
		return named.Origin().Obj()
	}

	return nil
}

// shapeWitnessOrigin is the declaration an instantiating identifier names: a generic function's origin or a type name.
func shapeWitnessOrigin(info *types.Info, ident *ast.Ident) types.Object {
	switch object := info.Uses[ident].(type) {
	case *types.Func:
		return object.Origin()
	case *types.TypeName:
		return object
	}

	return nil
}

// computeShapeWitnessSelection selects the package's narrow declarations: declaration-level selection, the closure over
// bodies and types to a fixed point, upward and downward (review MUST 1, widened by the re-read's finding 3 and stage 1's
// downward discovery), and the predicate: a declaration is kept only if an instantiation in the package binds a
// selected position to a pointer, or a kept declaration forwards into it; an exported declaration of a library is also
// kept from the declaration alone when a selected position is not the pointer-method idiom (ruling (b)).
func computeShapeWitnessSelection(pkg *packages.Package) map[types.Object]*shapeWitnessDecl {
	return computeShapeWitnessSelectionFiles(pkg, nil)
}

// computeShapeWitnessSelectionFiles is the selection over the files include admits (all, for nil): the -tests variant
// asks it once with every file and once with production's files alone, so the two can be compared (finding 6).
func computeShapeWitnessSelectionFiles(pkg *packages.Package, include func(*ast.File) bool) map[types.Object]*shapeWitnessDecl {
	selected := map[types.Object]*shapeWitnessDecl{}

	if pkg == nil || pkg.TypesInfo == nil {
		return selected
	}

	var files []*ast.File

	for _, file := range pkg.Syntax {
		if include == nil || include(file) {
			files = append(files, file)
		}
	}

	collectEqualInlineConstraints(pkg)

	v := newGenericRouteVisitor(pkg)

	// DECLARATION-INTRINSIC (COORD's ruling (b) on stage 2): an exported declaration of a package another can import is
	// selected from its own source wherever a pointer instantiation from another package would be refused today, so its
	// C# arity never depends on which importers share the run. Its constraint may then be another package's interface
	// too, whose witness interface this package declares when that package does not (shapeWitnessMintsInterface).
	intrinsic := map[types.Object]bool{}

	// A function that only passes a self-constrained T along (shapeWitnessSelfPlain) keeps the constraint proxy for its
	// own package's pointers. It takes the witness where another package may instantiate it (intrinsic), where a value of
	// another package's type does here, and where a witnessed declaration forwards into it or takes its T.
	plain := map[types.Object]bool{}
	library := pkg.Name != "main"
	standard := isGoRootSourceDir(pkg.Dir, build.Default.GOROOT)

	// makesContainer is each function whose body makes a container of T (shapeWitnessMakesContainer).
	makesContainer := map[types.Object]bool{}

	// A value type argument no C# clause admits selects the generic it instantiates (shapeWitnessValuePair.go).
	valueDemand := shapeWitnessValueDemand(pkg, files)
	handoverDemand := shapeWitnessHandoverDemand(pkg, files, valueDemand)

	// Declaration-level selection.
	for _, file := range files {
		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				if decl.Recv != nil || decl.Type.TypeParams == nil {
					continue
				}

				fn, ok := pkg.TypesInfo.Defs[decl.Name].(*types.Func)

				if !ok {
					continue
				}

				sig := fn.Type().(*types.Signature)
				tps := map[int]*types.TypeParam{}
				fieldNames := shapeWitnessTypeParamFieldNames(decl.Type.TypeParams)

				for i := range sig.TypeParams().Len() {
					tp := sig.TypeParams().At(i)

					if i < len(fieldNames) {
						v.registerShapeWitnessInlineConstraint(tp, getSanitizedFunctionName(decl.Name.Name)+"_"+fieldNames[i])
					}

					if !shapeWitnessConstraint(tp) && !shapeWitnessForeignConstraint(tp) {
						continue
					}

					// The pointer-method idiom is always witnessed: its parameter is erased to the box, so the witness
					// is the only way its methods are reached.
					if _, pointerMethod := pointerMethodCore(tp); pointerMethod {
						tps[i] = tp
						continue
					}

					if !v.methodSetConstraintNeeded(fn, i) {
						continue
					}

					// Every type argument is a delegate, which implements no interface.
					if typeParamIsFuncOnly(tp) {
						tps[i] = tp
						continue
					}

					// A value no C# clause admits selects the function wherever T stands, a direct parameter included. Another
					// package can call an exported function with one: a type of a third package has the methods and no C#
					// interface over the constraint's type term.
					if iface, ok := tp.Constraint().Underlying().(*types.Interface); valueDemand[fn][i] || library && fn.Exported() && ok && constraintWithoutMethods(iface) != nil {
						tps[i] = tp
						continue
					}

					if shapeWitnessSelfReferential(tp) {
						if !shapeWitnessNamesProxiedType(pkg.TypesInfo, decl, tp) {
							tps[i] = tp
						}

						continue
					}

					if decl.Body != nil && (shapeWitnessZeroObserved(decl, pkg.TypesInfo, tp) || shapeWitnessTestsType(decl, pkg.TypesInfo, sig, tp)) {
						tps[i] = tp
					}

					// Another package's pointer, or its generic struct at a second choice, meets such a constraint through a
					// witness only (shapeWitnessNoClauseAdmits), and this package does not see it do so.
					if library && fn.Exported() && shapeWitnessUnnamedParameter(tp.Constraint()) {
						tps[i] = tp
					}

					if decl.Body != nil && shapeWitnessMakesContainer(pkg, decl, tp, map[*types.TypeParam]bool{}) {
						tps[i] = tp
						makesContainer[fn] = true
					}

					// A call from another package with a type that has no C# interface over the constraint takes the interface
					// form (foreignGenericValueCall.go). Where the function would tell the two apart, it takes the witness, unless
					// that would refuse the function here. The standard library's functions keep the C# signature they are
					// published with.
					if library && !standard && fn.Exported() && decl.Body != nil && (!foreignValuePositionConverts(sig, tp) || !v.foreignValueBodyAgrees(fn, i, tp.Constraint(), map[methodSetNeedKey]bool{})) && !v.shapeWitnessHandsToKeptClause(pkg, decl, tp) {
						tps[i] = tp
					}

					if shapeWitnessSiblingHolds(sig, tp) {
						tps[i] = tp
					}

					for j := range sig.Results().Len() {
						if shapeWitnessAliasingReach(sig.Results().At(j).Type(), tp) {
							tps[i] = tp
						}
					}

					for j := range sig.Params().Len() {
						if shapeWitnessAliasingReach(sig.Params().At(j).Type(), tp) {
							tps[i] = tp
						}
					}
				}

				for i, tp := range tps {
					if _, pointerMethod := pointerMethodCore(tp); !pointerMethod && shapeWitnessUnplaced(sig, tp) {
						delete(tps, i)
					}
				}

				if len(tps) > 0 {
					selected[fn] = &shapeWitnessDecl{obj: fn, tps: tps, carrier: true}
					plain[fn] = true

					for _, tp := range tps {
						if !shapeWitnessSelfReferential(tp) || !shapeWitnessSelfPlain(sig, tp) || shapeWitnessSiblingHolds(sig, tp) || decl.Body != nil &&
							(shapeWitnessZeroObserved(decl, pkg.TypesInfo, tp) || shapeWitnessMakesContainer(pkg, decl, tp, map[*types.TypeParam]bool{})) {
							delete(plain, fn)
						}
					}

					if library && fn.Exported() && shapeWitnessRefusedAcross(tps) {
						intrinsic[fn] = true
					}

					// CLASS B: a body that selects a method through a pointer-method position reaches it only through a
					// witness, since erasure leaves the box with no methods (shapeWitnessBodyRefusals refuses it
					// otherwise). It is witnessed from its own source, so an importer's pointer finds the witness its
					// own package's conversion names; a body that selects none keeps erasure and its arity.
					if decl.Body != nil && shapeWitnessSelectsPointerMethod(pkg.TypesInfo, decl.Body, shapeWitnessPointerMethodScope(fn, tps)) {
						intrinsic[fn] = true
					}
				}
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					typeSpec, ok := spec.(*ast.TypeSpec)

					if !ok || typeSpec.TypeParams == nil {
						continue
					}

					typeName, ok := pkg.TypesInfo.Defs[typeSpec.Name].(*types.TypeName)

					if !ok {
						continue
					}

					named, ok := typeName.Type().(*types.Named)

					if !ok || named.TypeParams() == nil {
						continue
					}

					// A generic INTERFACE over a method constraint is selected as a generic struct is, and is no carrier of
					// its own (it has no bodies): only its C# clause drops, so it keeps its arity. A selected holder or
					// function hands it the witnessed T, which no nominal clause admits (`Informer[T Object]` holding a
					// `Handler[T]`, the shape 1.26.11.1 converted). One whose methods name a carrier becomes a carrier
					// through the closure.

					tps := map[int]*types.TypeParam{}

					fieldNames := shapeWitnessTypeParamFieldNames(typeSpec.TypeParams)

					for i := range named.TypeParams().Len() {
						if i < len(fieldNames) {
							v.registerShapeWitnessInlineConstraint(named.TypeParams().At(i), getSanitizedIdentifier(typeSpec.Name.Name)+"_"+fieldNames[i])
						}

						if tp := named.TypeParams().At(i); shapeWitnessConstraint(tp) || shapeWitnessForeignConstraint(tp) {
							if !shapeWitnessSelfReferential(tp) || !shapeWitnessKeepsProxy(named, i) || valueDemand[typeName][i] {
								tps[i] = tp
							}
						}
					}

					if len(tps) > 0 {
						selected[typeName] = &shapeWitnessDecl{obj: typeName, tps: tps, carrier: shapeWitnessMethodsUseTypeParam(pkg, named)}

						if library && typeName.Exported() && shapeWitnessRefusedAcross(tps) {
							intrinsic[typeName] = true
						}

						// CLASS B for a type: one of its methods reaches a method through the type's own pointer-method
						// parameter, `func (b Box[S, P]) Do() string { return P(&b.s).Name() }`.
						if shapeWitnessMethodsSelectPointerMethod(pkg.TypesInfo, files, named, tps) {
							intrinsic[typeName] = true
						}
					}
				}
			}
		}
	}

	registerShapeWitnessReceiverConstraints(pkg, files)

	// The closure, recording forwarders for the predicate. Every generic spec of a `type ( ... )` group is a scope of its
	// own (finding 2).
	forwarders := map[types.Object][]types.Object{}
	foreignCarrier := map[types.Object]bool{}

	for changed := true; changed; {
		changed = false

		for _, file := range files {
			for _, decl := range file.Decls {
				for _, sc := range shapeWitnessClosureScopes(pkg, decl) {
					owner, own, node, isType := sc.owner, sc.own, sc.node, sc.isType
					found := map[int]*types.TypeParam{}
					foundCarrier := false

					consider := func(ident *ast.Ident, origin types.Object, typeArgs *types.TypeList) {
						target := selected[origin]

						// A FUNCTION whose own type parameter list names a selected interface, `[E Key, D Holder[E]]`, is bound by it at
						// both: with E kept at the pointer, D's argument is no interface form over E's interface, so D takes a
						// witness as well (crypto/mlkem's testRoundTrip, whose funcs return a D). Where D can take none it keeps
						// its clause and is widened with E to the interface forms, and the function is not bound; nor is a standard
						// library's, which keeps the C# signature it is published with. An interface that carries a witness binds the
						// function in any case, which must name it.
						if target != nil && !target.carrier && !isType && shapeWitnessInTypeParams(decl, ident) {
							if typeName, ok := origin.(*types.TypeName); ok && types.IsInterface(typeName.Type()) {
								if standard {
									return
								}

								holders := map[int]*types.TypeParam{}

								for j, tp := range own {
									if named := shapeWitnessNamedConstraint(tp); named != nil && named.Origin().Obj() == typeName {
										if !shapeWitnessConstraint(tp) && !shapeWitnessForeignConstraint(tp) {
											return
										}

										holders[j] = tp
									}
								}

								if len(holders) == 0 {
									return
								}

								maps.Copy(found, holders)
								foundCarrier = true
							}
						}

						// DOWNWARD: a selected body that hands its selected T (the box itself, with no C# clause) to a
						// same-package generic whose clause would be kept (`nameOf[U Named](x U)` calling x.Name(), or
						// gentype's Client handing its L to the unexported alsoLister[T, L runtime.Object] it embeds)
						// selects that generic at the position, or the box would meet a nominal C# constraint it cannot
						// satisfy. Another package's interface counts here too: the selected T already names this
						// package's witness for it. Its forwarder edge keeps the generic exactly as long as the caller
						// is kept (the predicate below), and the caller, now forwarding into a carrier, becomes a
						// carrier itself (UPWARD, below).
						if ownerDecl := selected[owner]; ownerDecl != nil && origin != owner && origin != nil && origin.Pkg() != nil && origin.Pkg().Path() == pkg.Types.Path() {
							var typeParams *types.TypeParamList
							fn, isFunc := origin.(*types.Func)
							var named *types.Named

							if isFunc {
								if sig := fn.Type().(*types.Signature); sig.Recv() == nil {
									typeParams = sig.TypeParams()
								}
							} else if typeName, ok := origin.(*types.TypeName); ok && !typeName.IsAlias() {
								if named, ok = typeName.Type().(*types.Named); ok {
									typeParams = named.TypeParams()
								}
							}

							for i := range min(typeParams.Len(), typeArgs.Len()) {
								if target != nil && target.tps[i] != nil {
									continue
								}

								argTypeParam, isTypeParam := types.Unalias(typeArgs.At(i)).(*types.TypeParam)

								if !isTypeParam || !shapeWitnessOwnsTypeParam(ownerDecl, own, argTypeParam) {
									continue
								}

								if tp := typeParams.At(i); !shapeWitnessConstraint(tp) && !shapeWitnessForeignConstraint(tp) {
									continue
								}

								if isFunc && (!v.methodSetConstraintNeeded(fn, i) || shapeWitnessUnplaced(fn.Type().(*types.Signature), typeParams.At(i))) {
									continue
								}

								if target == nil {
									carrier := isFunc || shapeWitnessMethodsUseTypeParam(pkg, named)
									target = &shapeWitnessDecl{obj: origin, tps: map[int]*types.TypeParam{}, carrier: carrier}
									selected[origin] = target
								}

								target.tps[i] = typeParams.At(i)
								forwarders[origin] = appendUniqueObject(forwarders[origin], owner)
								changed = true
							}
						}

						// ACROSS PACKAGES: another package's kept declaration, as its own conversion selects it, binds this
						// owner exactly as a same-package one does (holder's Cache[T] over decl.Store[T]); a kept CARRIER
						// there keeps this owner too (the carrier propagation below, foreignCarrier).
						foreign := false

						if target == nil && origin != nil && origin.Pkg() != nil && origin.Pkg().Path() != pkg.Types.Path() {
							target = shapeWitnessForeignSelected(origin)
							foreign = target != nil
						}

						if target == nil || origin == owner {
							return
						}

						for i := range target.tps {
							// A named type, or a pointer to one, takes the witness of that type whatever its own arguments
							// are: `row[*box[T]]` names `boxжrow_TΔshape<T>`, which asks nothing of T.
							if i >= typeArgs.Len() || shapeWitnessNamesOwnType(typeArgs.At(i)) {
								continue
							}

							for j, tp := range own {
								if typeMentionsTypeParam(typeArgs.At(i), tp, map[types.Type]bool{}) {
									if isType {
										found[j] = owner.Type().(*types.Named).TypeParams().At(j)
									} else {
										found[j] = tp
									}

									forwarders[origin] = appendUniqueObject(forwarders[origin], owner)

									if target.carrier {
										foundCarrier = true

										if foreign {
											foreignCarrier[owner] = true
										}
									}
								}
							}
						}
					}

					ast.Inspect(node, func(n ast.Node) bool {
						ident, ok := n.(*ast.Ident)

						if !ok {
							return true
						}

						instance, ok := pkg.TypesInfo.Instances[ident]

						if !ok || instance.TypeArgs == nil {
							return true
						}

						origin := shapeWitnessOrigin(pkg.TypesInfo, ident)

						// A generic alias names what its declaration does (shapeWitnessForwards): `own[S]{…}` for
						// `type own[S lib.Labeler] = lib.Holder[S]` builds a lib.Holder[S], so its owner needs a witness.
						if name, ok := origin.(*types.TypeName); ok && name.IsAlias() {
							shapeWitnessNamedInstances(instance.Type, func(named *types.Named) { consider(ident, named.Origin().Obj(), named.TypeArgs()) })
							return true
						}

						consider(ident, origin, instance.TypeArgs)

						return true
					})

					// UPWARD: the owner forwards its own type parameter into a selected declaration, so it is selected at
					// that position. A function always carries its witness parameters; a TYPE carries them when its own
					// methods call T's, or when it forwards T into a carrier (it must name that carrier's witness).
					if len(found) > 0 {
						ownerDecl := selected[owner]

						if ownerDecl == nil {
							carrier := !isType || foundCarrier || shapeWitnessMethodsUseTypeParam(pkg, owner.Type().(*types.Named))
							selected[owner] = &shapeWitnessDecl{obj: owner, tps: found, carrier: carrier}
							changed = true
						} else {
							for j, tp := range found {
								if ownerDecl.tps[j] == nil {
									ownerDecl.tps[j] = tp
									changed = true
								}
							}

							if foundCarrier && !ownerDecl.carrier {
								ownerDecl.carrier = true
								changed = true
							}
						}
					}
				}
			}
		}
	}

	// A plain function that hands its T to a declaration that is not one (`mk[T Lesser[T]](a, b T) pair[T]`) is not plain:
	// that declaration needs the box.
	for changed := true; changed; {
		changed = false

		for object, owners := range forwarders {
			for _, owner := range owners {
				if plain[owner] && !plain[object] {
					delete(plain, owner)
					changed = true
				}
			}
		}
	}

	// THE PREDICATE (from review, under the stage-1 decision of 2026-11-19 on finding 3): a declaration is kept where
	// an instantiation in the files read binds a selected position to a POINTER, or a kept declaration forwards into
	// it. An exported declaration of a library is kept from the declaration alone when the routes would refuse a
	// pointer instantiation from another package (intrinsic, above); a pointer-method idiom declaration is not, since
	// its pointer instantiations convert today. A pointer is also exactly what GO2CS2005 refuses for these shapes
	// (ruling 1, section 5), so a GO2CS2013 refusal only ever stands where master already refuses by name.
	kept := map[types.Object]bool{}

	// An exported function that hands its T to one whose body makes a container of it is such a function itself (`Outer[S](s S)`
	// calling the unexported `pair[S](s S)`): no caller in another package can name the one it calls.
	for changed := true; changed; {
		changed = false

		for object := range makesContainer {
			for _, forwarder := range forwarders[object] {
				if _, isFunc := forwarder.(*types.Func); !isFunc || makesContainer[forwarder] || selected[forwarder] == nil {
					continue
				}

				makesContainer[forwarder] = true
				changed = true

				if forwarder.Exported() && shapeWitnessRefusedAcross(selected[forwarder].tps) {
					intrinsic[forwarder] = true
				}
			}
		}
	}

	for object := range intrinsic {
		kept[object] = true
	}

	// A hand-over that no C# clause admits needs both its ends witnessed, whatever they are instantiated with.
	for object := range handoverDemand {
		if selected[object] != nil {
			kept[object] = true
		}
	}

	// A declaration forwarding its own type parameter into ANOTHER package's kept carrier names that carrier's witness,
	// so it is kept with one of its own, as the same-package CARRIER PROPAGATION below keeps it.
	for owner := range foreignCarrier {
		if selected[owner] != nil {
			kept[owner] = true
		}
	}

	// A _test.go file's pointer instantiation does not keep a PRODUCTION declaration whose every position is the
	// pointer-method idiom spelled inline: production converts it by erasure, the way every importer calls it, and a
	// -tests variant compiles its tests against that one production declaration, so the tests call it the same way.
	// (Under a NAMED constraint the declaration is witnessed from its own source instead: shapeWitnessRefusedAcross.)
	isTestFile := func(pos token.Pos) bool {
		return pkg.Fset != nil && strings.HasSuffix(pkg.Fset.Position(pos).Filename, "_test.go")
	}

	for _, file := range files {
		testFile := isTestFile(file.Pos())

		ast.Inspect(file, func(n ast.Node) bool {
			ident, ok := n.(*ast.Ident)

			if !ok {
				return true
			}

			instance, ok := pkg.TypesInfo.Instances[ident]

			if !ok || instance.TypeArgs == nil {
				return true
			}

			origin := shapeWitnessOrigin(pkg.TypesInfo, ident)
			decl := selected[origin]

			if decl == nil {
				return true
			}

			if testFile && !isTestFile(origin.Pos()) && !shapeWitnessRefusedAcross(decl.tps) {
				return true
			}

			for i := range decl.tps {
				if i >= instance.TypeArgs.Len() {
					continue
				}

				if arg := instance.TypeArgs.At(i); shapeWitnessNonNominal(arg) && !plain[origin] || shapeWitnessNoClauseAdmits(pkg.Types, origin, decl.tps[i], arg, shapeWitnessInstantiatedConstraint(decl.tps[i], instance.TypeArgs)) {
					kept[origin] = true
				}
			}

			return true
		})
	}

	for changed := true; changed; {
		changed = false

		for object := range selected {
			if kept[object] {
				continue
			}

			for _, forwarder := range forwarders[object] {
				if kept[forwarder] {
					kept[object] = true
					changed = true
				}
			}
		}

		// CARRIER PROPAGATION: a declaration that forwards its own type parameter into a KEPT carrier names that
		// carrier's witness, so it needs one of its own in scope, and is kept with it. Without this, a generic type that
		// holds a carrier over its own T but is never instantiated with a pointer in its package (client-go's
		// TypedFilteringResourceEventHandler around TypedResourceEventHandler) had no witness to pass, and its whole
		// package was refused (GO2CS2013, "the type parameter T has no witness in scope").
		for object, decl := range selected {
			if !kept[object] || !decl.carrier {
				continue
			}

			for _, forwarder := range forwarders[object] {
				if !kept[forwarder] && selected[forwarder] != nil {
					kept[forwarder] = true
					changed = true
				}
			}
		}
	}

	for object := range selected {
		if !kept[object] {
			delete(selected, object)
		}
	}

	shapeWitnessComputeFamilies(pkg, files, selected)

	return selected
}

// shapeWitnessComputeFamilies gives each kept carrier the witness families its own T is forwarded into besides its own
// (shapeWitnessDecl.extras): where a carrier hands T to another carrier whose witnesses another package declares for
// the constraint (lib's Client[T] holding check.Store[T], each package declaring its own witnesses for api.Object), the
// forward names check's family, so the carrier takes a witness parameter of check's family too, and an instantiation
// fills it with what check's own source names for the type argument (shapeWitnessForeignArg): the same C# type as
// check.Store named directly. A family a forwarded-into carrier takes as an extra is the forwarder's to take as well,
// so the closure runs to a fixpoint; another package's carriers carry theirs, read from their own source.
func shapeWitnessComputeFamilies(pkg *packages.Package, files []*ast.File, selected map[types.Object]*shapeWitnessDecl) {
	shapeWitnessComputeNamed(pkg, files, selected)

	// In a -tests variant, what production alone declares (production's own selection, over its files, asks nothing).
	var production map[*types.TypeName]bool

	if len(files) == len(pkg.Syntax) {
		production = shapeWitnessProductionDeclaredInterfaces(pkg)
	}

	for changed := true; changed; {
		changed = false

		shapeWitnessForwards(pkg, files, selected, func(owner *shapeWitnessDecl, j int, target *shapeWitnessDecl, i int, typeArgs *types.TypeList, declared map[*types.TypeParam]types.Type) {
			for _, family := range shapeWitnessFamilies(target, i, typeArgs) {
				// `func (a *Acc[W]) Put(x W)` of `type Acc[V Adder[V]]` forwards into Adder[W], which is Acc's own Adder[V].
				if constraint, ok := substituteTypeParams(family.constraint, declared).(*types.Named); ok && constraint != family.constraint {
					family.constraint, family.key = constraint, shapeWitnessFamilyKey(family.home, constraint)
				}

				if shapeWitnessSatisfies(pkg.Types, owner.tps[j], family) && !shapeWitnessBaseIsTestsOwn(production, owner.tps[j], family.constraint) {
					continue
				}

				if at := slices.IndexFunc(owner.extras[j], func(extra *shapeWitnessExtra) bool { return extra.key == family.key }); at >= 0 {
					if family.named && !owner.extras[j][at].named {
						owner.extras[j][at] = family
						changed = true
					}

					continue
				}

				if owner.extras == nil {
					owner.extras = map[int][]*shapeWitnessExtra{}
				}

				owner.extras[j] = append(owner.extras[j], family)
				changed = true
			}
		})
	}

	for _, decl := range selected {
		for j := range decl.extras {
			sort.SliceStable(decl.extras[j], func(a, b int) bool { return decl.extras[j][a].key < decl.extras[j][b].key })
		}
	}
}

// shapeWitnessBaseIsTestsOwn reports whether tp's constraint has its witness interface in production's assembly, and the
// interface it embeds has one only in the tests' own: production's cannot inherit it (shapeWitnessBases), so a forward to
// it takes a witness parameter of its own.
func shapeWitnessBaseIsTestsOwn(production map[*types.TypeName]bool, tp *types.TypeParam, embedded *types.Named) bool {
	iface := shapeWitnessNamedConstraint(tp)

	return iface != nil && production[iface.Origin().Obj()] && !production[embedded.Origin().Obj()]
}

// shapeWitnessComputeNamed marks each selected position whose witness becomes part of a generic type's C# name
// (shapeWitnessDecl.named). Go names such a type by its type arguments alone, so its witness must be the one every other
// place names for them, which is the one of the TYPE's constraint: `func Hold[S Both](s ...S) *Holder[S]` over
// `type Holder[S Labeler]` answers `Holder<tag, LabelerΔshapeDyn<tag>>`, never one with a witness for Both. A function
// that only calls T's methods names no type, and may forward its own witness or a bridge (shapeWitnessSatisfies).
func shapeWitnessComputeNamed(pkg *packages.Package, files []*ast.File, selected map[types.Object]*shapeWitnessDecl) {
	for object, decl := range selected {
		if _, isType := object.(*types.TypeName); !isType {
			continue
		}

		decl.named = map[int]bool{}

		for i := range decl.tps {
			decl.named[i] = true
		}
	}

	for changed := true; changed; {
		changed = false

		shapeWitnessForwards(pkg, files, selected, func(owner *shapeWitnessDecl, j int, target *shapeWitnessDecl, i int, _ *types.TypeList, _ map[*types.TypeParam]types.Type) {
			if !target.named[i] || owner.named[j] {
				return
			}

			if owner.named == nil {
				owner.named = map[int]bool{}
			}

			owner.named[j] = true
			changed = true
		})
	}
}

// shapeWitnessForwards calls visit for each place a selected carrier's own syntax hands one of its selected type
// parameters, position j, to a selected position i of another carrier, this package's or another's, with the type
// arguments of that instantiation. They name the type parameters of the syntax they stand in: a method's own copies of
// its type's, which it may rename, so visit gets the declared one of each copy too.
func shapeWitnessForwards(pkg *packages.Package, files []*ast.File, selected map[types.Object]*shapeWitnessDecl, visit func(owner *shapeWitnessDecl, j int, target *shapeWitnessDecl, i int, typeArgs *types.TypeList, declared map[*types.TypeParam]types.Type)) {
	forward := func(owner *shapeWitnessDecl, sc shapeWitnessScopeSpec, origin types.Object, typeArgs *types.TypeList) {
		if origin == nil || origin == sc.owner {
			return
		}

		target := selected[origin]

		if origin.Pkg() != nil && origin.Pkg().Path() != pkg.Types.Path() {
			target = shapeWitnessForeignSelected(origin)
		}

		if target == nil || !target.carrier {
			return
		}

		declared := map[*types.TypeParam]types.Type{}

		if named, ok := sc.owner.Type().(*types.Named); ok {
			for i := range min(named.TypeParams().Len(), len(sc.own)) {
				declared[sc.own[i]] = named.TypeParams().At(i)
			}
		}

		for _, i := range target.indices() {
			if i >= typeArgs.Len() {
				continue
			}

			arg, isTypeParam := types.Unalias(typeArgs.At(i)).(*types.TypeParam)

			if !isTypeParam {
				continue
			}

			for j, tp := range sc.own {
				if tp == arg && owner.tps[j] != nil {
					visit(owner, j, target, i, typeArgs, declared)
				}
			}
		}
	}

	for _, file := range files {
		for _, decl := range file.Decls {
			for _, sc := range shapeWitnessClosureScopes(pkg, decl) {
				owner := selected[sc.owner]

				if owner == nil || !owner.carrier {
					continue
				}

				ast.Inspect(sc.node, func(n ast.Node) bool {
					ident, ok := n.(*ast.Ident)

					if !ok {
						return true
					}

					instance, ok := pkg.TypesInfo.Instances[ident]

					if !ok || instance.TypeArgs == nil {
						return true
					}

					origin := shapeWitnessOrigin(pkg.TypesInfo, ident)

					// A generic alias names what its declaration does, at these type arguments: `Alias[S]{…}` for
					// `type Alias[S Labeler] = Holder[S]` builds a Holder[S].
					if name, ok := origin.(*types.TypeName); ok && name.IsAlias() {
						shapeWitnessNamedInstances(instance.Type, func(named *types.Named) { forward(owner, sc, named.Origin().Obj(), named.TypeArgs()) })
						return true
					}

					forward(owner, sc, origin, instance.TypeArgs)

					return true
				})
			}
		}
	}
}

// shapeWitnessNamedInstances calls visit for each generic named type instantiated in t as it is written: t itself, an
// element, a parameter, a field or a type argument, and nothing inside a named type's own declaration.
func shapeWitnessNamedInstances(t types.Type, visit func(*types.Named)) {
	seen := map[types.Type]bool{}

	var walk func(t types.Type)

	walk = func(t types.Type) {
		if t == nil || seen[t] {
			return
		}

		seen[t] = true

		switch x := types.Unalias(t).(type) {
		case *types.Named:
			if x.TypeArgs().Len() > 0 {
				visit(x)
			}

			for i := range x.TypeArgs().Len() {
				walk(x.TypeArgs().At(i))
			}
		case *types.Pointer:
			walk(x.Elem())
		case *types.Slice:
			walk(x.Elem())
		case *types.Array:
			walk(x.Elem())
		case *types.Map:
			walk(x.Key())
			walk(x.Elem())
		case *types.Chan:
			walk(x.Elem())
		case *types.Signature:
			for i := range x.Params().Len() {
				walk(x.Params().At(i).Type())
			}

			for i := range x.Results().Len() {
				walk(x.Results().At(i).Type())
			}
		case *types.Struct:
			for i := range x.NumFields() {
				walk(x.Field(i).Type())
			}
		case *types.Interface:
			for i := range x.NumExplicitMethods() {
				walk(x.ExplicitMethod(i).Type())
			}
		}
	}

	walk(t)
}

// shapeWitnessFamilies is every witness family position i of a carrier takes at an instantiation: its own (the home
// shapeWitnessHome names for its constraint), then its extras, each constraint in the instantiation's type arguments.
func shapeWitnessFamilies(target *shapeWitnessDecl, i int, typeArgs *types.TypeList) []*shapeWitnessExtra {
	var families []*shapeWitnessExtra

	if constraint, ok := types.Unalias(shapeWitnessInstantiatedConstraint(target.tps[i], typeArgs)).(*types.Named); ok && types.IsInterface(constraint) && target.obj.Pkg() != nil {
		home := shapeWitnessHome(target.obj.Pkg(), constraint)
		families = append(families, &shapeWitnessExtra{home: home, carrier: target.obj, constraint: constraint, key: shapeWitnessFamilyKey(home, constraint), named: target.named[i]})
	}

	for _, extra := range target.extras[i] {
		constraint := shapeWitnessSubstituted(extra.constraint, typeArgs)
		families = append(families, &shapeWitnessExtra{home: extra.home, carrier: extra.carrier, constraint: constraint, key: shapeWitnessFamilyKey(extra.home, constraint), named: extra.named})
	}

	return families
}

// shapeWitnessHome is the package that declares the witnesses a carrier of package declPkg takes for constraint iface:
// the interface's own package where it publishes them (or is declPkg), else declPkg, which declares them for it
// (shapeWitnessMintsInterface).
func shapeWitnessHome(declPkg *types.Package, iface *types.Named) *types.Package {
	obj := iface.Origin().Obj()

	if obj.Pkg() != nil && (obj.Pkg().Path() == declPkg.Path() || shapeWitnessPublishedAtHome(obj)) {
		return obj.Pkg()
	}

	return declPkg
}

// shapeWitnessFamilyKey names one witness family: its home and its constraint, by import path.
func shapeWitnessFamilyKey(home *types.Package, iface *types.Named) string {
	return home.Path() + " " + types.TypeString(iface, func(p *types.Package) string { return p.Path() })
}

// shapeWitnessSatisfies reports whether a carrier's own witness for tp serves family: the same home, and the same
// constraint or one that embeds it (shapeWitnessArg's same-family forward), or two of declPkg's own interfaces a bridge
// joins (shapeWitnessViaArg), so the forward passes a bridge rather than an extra witness parameter. A family whose witness
// becomes part of a type's name takes the exact constraint alone (shapeWitnessComputeNamed).
func shapeWitnessSatisfies(declPkg *types.Package, tp *types.TypeParam, family *shapeWitnessExtra) bool {
	iface := shapeWitnessNamedConstraint(tp)

	if iface == nil || shapeWitnessHome(declPkg, iface).Path() != family.home.Path() {
		return false
	}

	if shapeWitnessFamilyKey(family.home, iface) == family.key {
		return true
	}

	if family.named {
		return false
	}

	if shapeWitnessEmbeds(iface, family.constraint) {
		return true
	}

	_, bridged := shapeWitnessBridge(iface, family.constraint, declPkg)

	return bridged
}

// shapeWitnessExtraNames is the witness parameter of each extra family of a carrier's type parameter tp, in order:
// its own witness parameter's name with the family's home before the constraint (`TΔcheckꓸObject`, check's witness
// for T), numbered where two would read alike. A family of the declaration's own package takes no prefix (`SΔLabeler`).
func (v *Visitor) shapeWitnessExtraNames(tp *types.TypeParam, extras []*shapeWitnessExtra) []string {
	names := make([]string, len(extras))
	taken := map[string]bool{v.shapeWitnessParamName(tp): true}
	base := getSanitizedIdentifier(tp.Obj().Name())

	for k, extra := range extras {
		first := base + "Δ"

		if tp.Obj().Pkg() == nil || extra.home.Path() != tp.Obj().Pkg().Path() {
			first += extra.home.Name() + TypeAliasDot
		}

		first += strings.TrimPrefix(extra.constraint.Origin().Obj().Name(), "Δ")
		name := first

		for n := 2; taken[name]; n++ {
			name = fmt.Sprintf("%s%d", first, n)
		}

		taken[name] = true
		names[k] = name
	}

	return names
}

// shapeWitnessExtraCount is the number of extra witness parameters a declaration carries.
func shapeWitnessExtraCount(decl *shapeWitnessDecl) int {
	count := 0

	for _, extras := range decl.extras {
		count += len(extras)
	}

	return count
}

// shapeWitnessScopeSpec is one closure scope: an owner, the type parameters its syntax declares, and that syntax.
type shapeWitnessScopeSpec struct {
	owner  types.Object
	own    []*types.TypeParam
	node   ast.Node
	isType bool
}

// shapeWitnessInTypeParams reports whether node is inside the type parameter list a function declares.
func shapeWitnessInTypeParams(decl ast.Decl, node ast.Node) bool {
	fn, ok := decl.(*ast.FuncDecl)

	return ok && fn.Type.TypeParams != nil && fn.Type.TypeParams.Pos() <= node.Pos() && node.End() <= fn.Type.TypeParams.End()
}

// shapeWitnessClosureScopes are a declaration's closure scopes: a generic function (signature and body), a method of a
// generic type (counted as its type), or EVERY generic named type of a `type ( ... )` group, each its own scope.
func shapeWitnessClosureScopes(pkg *packages.Package, decl ast.Decl) []shapeWitnessScopeSpec {
	switch decl := decl.(type) {
	case *ast.FuncDecl:
		fn, ok := pkg.TypesInfo.Defs[decl.Name].(*types.Func)

		if !ok {
			return nil
		}

		sig := fn.Type().(*types.Signature)

		if decl.Recv != nil {
			if sig.RecvTypeParams() == nil {
				return nil
			}

			owner := shapeWitnessReceiverNamed(sig.Recv().Type())

			if owner == nil {
				return nil
			}

			own := make([]*types.TypeParam, sig.RecvTypeParams().Len())

			for i := range own {
				own[i] = sig.RecvTypeParams().At(i)
			}

			return []shapeWitnessScopeSpec{{owner: owner, own: own, node: decl, isType: true}}
		}

		if sig.TypeParams() == nil {
			return nil
		}

		own := make([]*types.TypeParam, sig.TypeParams().Len())

		for i := range own {
			own[i] = sig.TypeParams().At(i)
		}

		return []shapeWitnessScopeSpec{{owner: fn, own: own, node: decl, isType: false}}
	case *ast.GenDecl:
		var scopes []shapeWitnessScopeSpec

		for _, spec := range decl.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)

			if !ok || typeSpec.TypeParams == nil {
				continue
			}

			typeName, ok := pkg.TypesInfo.Defs[typeSpec.Name].(*types.TypeName)

			if !ok {
				continue
			}

			named, ok := typeName.Type().(*types.Named)

			if !ok || named.TypeParams() == nil {
				continue
			}

			own := make([]*types.TypeParam, named.TypeParams().Len())

			for i := range own {
				own[i] = named.TypeParams().At(i)
			}

			scopes = append(scopes, shapeWitnessScopeSpec{owner: typeName, own: own, node: typeSpec, isType: true})
		}

		return scopes
	}

	return nil
}

func appendUniqueObject(list []types.Object, object types.Object) []types.Object {
	for _, existing := range list {
		if existing == object {
			return list
		}
	}

	return append(list, object)
}

// shapeWitnessNonNominal reports whether an instantiation binds a type argument stage 1 witnesses: a POINTER, the box
// golib cannot make implement the constraint, and the one argument today's routes refuse for these shapes. A value of
// any package, or an interface, keeps today's route (stage-1 decision, 2026-11-19).
func shapeWitnessNonNominal(arg types.Type) bool {
	_, isPointer := types.Unalias(arg).(*types.Pointer)

	return isPointer
}

// shapeWitnessForeignSelected reports whether an object of ANOTHER package is a selected declaration there, computed
// from that package's loaded syntax (cached per package path), as that package's own conversion computes it.
func shapeWitnessForeignSelected(object types.Object) *shapeWitnessDecl {
	if object == nil || object.Pkg() == nil {
		return nil
	}

	for selectedObject, decl := range shapeWitnessForeignLoad(object.Pkg()).selection {
		if selectedObject.Name() == object.Name() && selectedObject.Pos() == object.Pos() {
			return decl
		}
	}

	return nil
}

// shapeWitnessForeignPackage is what another package's own conversion declares for its witnesses, derived from its
// source alone (COORD's ruling (b): a declaration's C# shape is a function of its own package's source, never of which
// importers share the run), so every importer reads the same answer whatever the convert set.
type shapeWitnessForeignPackage struct {
	selection  map[types.Object]*shapeWitnessDecl
	interfaces map[types.Object]bool            // witness interfaces it declares public, each with a dynamic witness
	pairs      map[shapeWitnessForeignPair]bool // the pointer pairs its own instantiations emit
	aliased    map[string]bool                  // its unexported types that an exported alias names (shapeWitnessAliasedTypes)
}

// shapeWitnessForeignPair is one pointer pair witness another package emits: its element and its interface's origin.
type shapeWitnessForeignPair struct {
	elem  types.Object
	iface types.Object
}

// shapeWitnessForeign caches each package's witness declarations by import path for the whole run (a package's
// declarations do not change while its importers convert).
var shapeWitnessForeign = map[string]*shapeWitnessForeignPackage{}

// shapeWitnessForeignLoad is pkg's witness declarations, computed from its loaded syntax on first use. A package with no
// loaded syntax declares none.
func shapeWitnessForeignLoad(pkg *types.Package) *shapeWitnessForeignPackage {
	path := pkg.Path()

	if foreign, cached := shapeWitnessForeign[path]; cached {
		return foreign
	}

	foreign := &shapeWitnessForeignPackage{selection: map[types.Object]*shapeWitnessDecl{}, interfaces: map[types.Object]bool{},
		pairs: map[shapeWitnessForeignPair]bool{}}

	if currentLoadedPackage == nil {
		return foreign
	}

	// Cached before the computation: reading a package's selection can ask about its own declarations again.
	shapeWitnessForeign[path] = foreign

	if loaded := loadedPackageThrough(currentLoadedPackage, pkg); loaded != nil && loaded.TypesInfo != nil && len(loaded.Syntax) > 0 {
		// The selection's route visitor re-points currentLoadedPackage at the package it reads; this package's graph is
		// restored after, as every later read of it expects.
		saved := currentLoadedPackage
		foreign.aliased = shapeWitnessAliasedTypes(loaded)
		foreign.selection = computeShapeWitnessSelection(loaded)
		currentLoadedPackage = saved

		if loaded.Name != "main" {
			foreign.interfaces = shapeWitnessPublishedInterfaces(loaded.Types, foreign.selection, foreign.aliased)
		}

		foreign.pairs = shapeWitnessEmittedPairs(loaded, foreign.selection)
	}

	return foreign
}

// shapeWitnessAliasedTypes is the unexported types of a package that its exported aliases name, as the target or as a type
// argument at any depth. The package's own conversion declares each public (collectPublicizedTypes, the alias arm), since
// every importer states the alias by its target. The walk is that function's, so it never claims a type that stays internal:
// it stops at an alias inside the target, and an alias of a _test.go file makes nothing public there, nor here.
func shapeWitnessAliasedTypes(loaded *packages.Package) map[string]bool {
	aliased := map[string]bool{}
	scope := loaded.Types.Scope()

	var walk func(t types.Type)

	walk = func(t types.Type) {
		switch t := t.(type) {
		case *types.Named:
			if obj := t.Obj(); obj.Pkg() == loaded.Types && !obj.Exported() {
				aliased[obj.Name()] = true
			}

			for i := range t.TypeArgs().Len() {
				walk(t.TypeArgs().At(i))
			}
		case *types.Pointer:
			walk(t.Elem())
		case *types.Slice:
			walk(t.Elem())
		case *types.Array:
			walk(t.Elem())
		case *types.Map:
			walk(t.Key())
			walk(t.Elem())
		case *types.Chan:
			walk(t.Elem())
		}
	}

	for _, name := range scope.Names() {
		if obj, ok := scope.Lookup(name).(*types.TypeName); ok && obj.Exported() && obj.IsAlias() && !isTestFileObject(loaded.Fset, obj) {
			walk(types.Unalias(obj.Type()))
		}
	}

	return aliased
}

// shapeWitnessPublishedInterfaces is the witness interfaces a package declares for its importers: each named constraint
// of its own that a selected position of an EXPORTED carrier takes, or of one an exported alias names (`type Date64 =
// dateArray[kinds.Date64]`, aliased). Another package names such a carrier only through its exported name, so these are
// the interfaces whose witness an importer may need, and each gets its dynamic witness (IΔshapeDyn) beside it. A package
// main has no importer and publishes none.
func shapeWitnessPublishedInterfaces(pkg *types.Package, selection map[types.Object]*shapeWitnessDecl, aliased map[string]bool) map[types.Object]bool {
	published := map[types.Object]bool{}

	for object, decl := range selection {
		if !decl.carrier || !object.Exported() && !(object.Parent() == pkg.Scope() && aliased[object.Name()]) {
			continue
		}

		// An inline pointer-method constraint is published by its lift (shapeWitnessNamedConstraint), which is how an
		// importer's witness names it: `shape.IdentInline_PΔshapeDyn<ж<elem.Item>, elem.Item>`.
		for i, tp := range decl.tps {
			if iface := shapeWitnessNamedConstraint(tp); iface != nil && types.IsInterface(iface) && shapeWitnessDeclaresInterface(pkg, iface) {
				published[iface.Origin().Obj()] = true
			}

			// An extra family of the package's own (shapeWitnessComputeNamed) is an argument its importers name too.
			for _, extra := range decl.extras[i] {
				if extra.home.Path() == pkg.Path() {
					published[extra.constraint.Origin().Obj()] = true
				}
			}
		}
	}

	return published
}

// shapeWitnessDeclaresInterface reports whether package pkg declares interface I's witnesses: I is its own, or another
// package's that does not publish them (shapeWitnessMintsInterface, read from pkg's side).
func shapeWitnessDeclaresInterface(pkg *types.Package, iface *types.Named) bool {
	obj := iface.Origin().Obj()

	if obj.Pkg() == nil {
		return isPredeclaredError(iface)
	}

	if obj.Pkg() == pkg || obj.Pkg().Path() == pkg.Path() {
		return true
	}

	return !shapeWitnessForeignLoad(obj.Pkg()).interfaces[obj]
}

// shapeWitnessPublishedAtHome reports whether an interface's own package publishes its witnesses. The predeclared error has
// no package, so nothing publishes its.
func shapeWitnessPublishedAtHome(obj types.Object) bool {
	return obj.Pkg() != nil && shapeWitnessForeignLoad(obj.Pkg()).interfaces[obj]
}

// shapeWitnessEmittedPairs is the pointer pair witnesses a package's own conversion emits: every instantiation of one of
// its carriers, in any type its syntax gives a value, that binds a selected position to a pointer to a non-generic named
// type the package can name, under a constraint of its own (shapeWitnessArg's pointer arm, which mints the pair there).
func shapeWitnessEmittedPairs(pkg *packages.Package, selection map[types.Object]*shapeWitnessDecl) map[shapeWitnessForeignPair]bool {
	pairs := map[shapeWitnessForeignPair]bool{}

	record := func(origin types.Object, typeArgs *types.TypeList) {
		decl := selection[origin]

		if decl == nil || !decl.carrier || typeArgs == nil {
			return
		}

		for i, tp := range decl.tps {
			if i >= typeArgs.Len() {
				continue
			}

			pointer, ok := types.Unalias(typeArgs.At(i)).(*types.Pointer)

			if !ok {
				continue
			}

			elem, ok := types.Unalias(pointer.Elem()).(*types.Named)

			if !ok || !shapeWitnessNameable(elem.Obj(), pkg.Types) {
				continue
			}

			// A pointer that leaves a generic constraint unsettled takes the dynamic witness there, and no pair.
			if iface, ok := types.Unalias(shapeWitnessInstantiatedConstraint(tp, typeArgs)).(*types.Named); ok && shapeWitnessDeclaresInterface(pkg.Types, iface) && !shapeWitnessUnsettledPointer(pointer, iface) {
				pairs[shapeWitnessForeignPair{elem: elem.Obj(), iface: iface.Origin().Obj()}] = true
			}

			for _, extra := range decl.extras[i] {
				if extra.home.Path() == pkg.Types.Path() && !shapeWitnessUnsettledPointer(pointer, extra.constraint) {
					pairs[shapeWitnessForeignPair{elem: elem.Obj(), iface: extra.constraint.Origin().Obj()}] = true
				}
			}
		}
	}

	seen := map[types.Type]bool{}

	var visit func(t types.Type)

	visit = func(t types.Type) {
		if t == nil || seen[t] {
			return
		}

		seen[t] = true

		switch x := types.Unalias(t).(type) {
		case *types.Named:
			if x.TypeArgs() != nil {
				record(x.Origin().Obj(), x.TypeArgs())

				for i := range x.TypeArgs().Len() {
					visit(x.TypeArgs().At(i))
				}
			}
		case *types.Pointer:
			visit(x.Elem())
		case *types.Slice:
			visit(x.Elem())
		case *types.Array:
			visit(x.Elem())
		case *types.Map:
			visit(x.Key())
			visit(x.Elem())
		case *types.Chan:
			visit(x.Elem())
		case *types.Signature:
			for i := range x.Params().Len() {
				visit(x.Params().At(i).Type())
			}

			for i := range x.Results().Len() {
				visit(x.Results().At(i).Type())
			}
		case *types.Struct:
			for i := range x.NumFields() {
				visit(x.Field(i).Type())
			}
		}
	}

	for ident, instance := range pkg.TypesInfo.Instances {
		if origin := shapeWitnessOrigin(pkg.TypesInfo, ident); origin != nil {
			record(origin, instance.TypeArgs)
		}

		visit(instance.Type)
	}

	for _, obj := range pkg.TypesInfo.Defs {
		if obj != nil {
			visit(obj.Type())
		}
	}

	for _, tv := range pkg.TypesInfo.Types {
		visit(tv.Type)
	}

	return pairs
}

// ---- naming ----

// shapeWitnessMintsInterface reports whether this package declares the witness interface of ANOTHER package's
// interface: that package publishes none (shapeWitnessPublishedInterfaces), and a carrier of this package is constrained by
// it, so it is declared beside that carrier, where every importer of the carrier names it.
func (v *Visitor) shapeWitnessMintsInterface(iface *types.Named) bool {
	if iface == nil || v.pkg == nil {
		return false
	}

	obj := iface.Origin().Obj()

	if obj.Pkg() == nil && !isPredeclaredError(iface) || obj.Pkg() != nil && obj.Pkg().Path() == v.pkg.Path() || shapeWitnessPublishedAtHome(obj) {
		return false
	}

	for _, decl := range shapeWitnessDecls {
		if !decl.carrier {
			continue
		}

		for _, tp := range decl.tps {
			if named := shapeWitnessNamedConstraint(tp); named != nil && named.Origin().Obj() == obj {
				return true
			}
		}
	}

	return false
}

// shapeWitnessBaseName is the C# name of an interface's origin, without type arguments (`Script`, `Δwrap`).
func (v *Visitor) shapeWitnessBaseName(iface *types.Named) string {
	// A witness interface this package declares for another package's interface is named by both (`apiꓸObject`), as a
	// pair names a foreign element (shapeWitnessElemName).
	if v.shapeWitnessMintsInterface(iface) {
		return shapeWitnessElemName(iface.Origin().Obj(), v.pkg)
	}

	// The view of an alias is no C# type. Its witnesses take the alias's name in the class of its package.
	if obj := iface.Obj(); obj.IsAlias() {
		if v.pkg != nil && obj.Pkg().Path() == v.pkg.Path() {
			return shapeWitnessElemName(obj, v.pkg)
		}

		return v.shapeWitnessPackageQualifier(obj.Pkg(), shapeWitnessCSharp) + shapeWitnessElemName(obj, obj.Pkg())
	}

	name := v.getCSharpTypeName(overOwnTypeParams(iface.Origin()))

	if i := strings.Index(name, "<"); i >= 0 {
		name = name[:i]
	}

	// An interface of this package is named bare, which every file of its assembly and of a -tests variant's resolves
	// (the variant's `global using static` of the production class): it also NAMES declarations (`PΔMarkerPtr`, the
	// pair `itemжMarkerPtrΔshape`), where the variant's qualified spelling of a production type is no identifier.
	if obj := iface.Origin().Obj(); obj.Pkg() != nil && v.pkg != nil && obj.Pkg().Path() == v.pkg.Path() {
		if i := strings.LastIndex(name, "."); i >= 0 {
			name = name[i+1:]
		}
	}

	return name
}

// shapeWitnessInterfaceRef is the witness interface for a constraint, instantiated at self: `ScriptΔshape<ж<Source>>`,
// and for a generic constraint `ΔwrapΔshape<W, T>` (its own type arguments follow self).
func (v *Visitor) shapeWitnessInterfaceRef(iface *types.Named, self string) string {
	args := []string{self}

	if iface.TypeArgs() != nil {
		for i := range iface.TypeArgs().Len() {
			args = append(args, v.getCSharpTypeName(iface.TypeArgs().At(i)))
		}
	}

	return fmt.Sprintf("%s%s<%s>", v.shapeWitnessBaseName(iface), ShapeWitnessSuffix, strings.Join(args, ", "))
}

// shapeWitnessParamName is the witness type parameter for a declaration's type parameter: its name, the converter's
// reserved Δ marker, and the constraint's name (`TΔScript`, `WΔwrap`), so the body's `TΔScript.Text(s)` reads back to
// `s.Text()`. The marker keeps it apart from any name the Go source declares (review NIT): a plain `TScript` could be a
// user's own type parameter or package-level type.
func (v *Visitor) shapeWitnessParamName(tp *types.TypeParam) string {
	iface := shapeWitnessNamedConstraint(tp)
	name := getSanitizedIdentifier(tp.Obj().Name())

	if iface == nil {
		return name + "Δᴛ"
	}

	// Another package's constraint renders qualified (`decl.Object`, or `apiꓸObject` where this package declares its
	// witnesses); the parameter takes its own name alone (`TΔObject`).
	base := v.shapeWitnessBaseName(iface)

	if i := strings.LastIndex(base, "."); i >= 0 {
		base = base[i+1:]
	}

	if i := strings.LastIndex(base, TypeAliasDot); i >= 0 {
		base = base[i+len(TypeAliasDot):]
	}

	return name + "Δ" + shapeWitnessNamePart(base)
}

// shapeWitnessNamePart is an interface's C# name as it stands inside a longer one: without the `@` of a C# keyword, which is
// legal in front of a name only, and without a renamed type's Δ.
func shapeWitnessNamePart(name string) string {
	return strings.TrimPrefix(removeLeadingSanitizationMarker(name), "Δ")
}

// ---- scope ----

// shapeWitnessScope is the witness parameters in scope while a declaration's body or type emits, by type parameter.
type shapeWitnessScope map[*types.TypeParam]string

// indices is the declaration's selected type-parameter positions, ascending: the order its witness parameters take.
func (decl *shapeWitnessDecl) indices() []int {
	result := make([]int, 0, len(decl.tps))

	for i := range decl.tps {
		result = append(result, i)
	}

	sort.Ints(result)

	return result
}

// shapeWitnessDeclOfList is the selected declaration a type-parameter list belongs to, for getGenericDefinition: a
// generic named type, a method of one (its receiver type parameters), or the function being visited.
func (v *Visitor) shapeWitnessDeclOfList(named *types.Named, signature *types.Signature, typeParams *types.TypeParamList) *shapeWitnessDecl {
	if len(shapeWitnessDecls) == 0 || typeParams == nil {
		return nil
	}

	if owner := genericOwner(named, signature, typeParams); owner != nil {
		return shapeWitnessDecls[owner.Obj()]
	}

	if signature != nil && typeParams == signature.TypeParams() {
		if fn := v.currentGenericFunc(signature); fn != nil {
			return shapeWitnessDecls[fn]
		}
	}

	return nil
}

// currentShapeWitnessScope is the witness parameters of the declaration being emitted: the function, the method's
// receiver type, or the generic type whose fields are being written.
func (v *Visitor) currentShapeWitnessScope() shapeWitnessScope {
	return v.currentShapeWitnessPositions(true)
}

// currentShapeWitnessClauseDropped reports whether tp is a selected position of the declaration being emitted: its
// C# clause is dropped (getGenericDefinition), carrier or not, so it implements nothing in C# statically.
func (v *Visitor) currentShapeWitnessClauseDropped(tp *types.TypeParam) bool {
	_, dropped := v.currentShapeWitnessPositions(false)[tp]
	return dropped
}

// currentShapeWitnessPositions is the selected positions of the declaration being emitted, by its own type-parameter
// list: a carrier's alone (with their witness parameter names) when carrierOnly.
func (v *Visitor) currentShapeWitnessPositions(carrierOnly bool) shapeWitnessScope {
	if len(shapeWitnessDecls) == 0 {
		return nil
	}

	scope := shapeWitnessScope{}

	v.currentShapeWitnessOwners(func(owner types.Object, list *types.TypeParamList) {
		decl := shapeWitnessDecls[owner]

		if decl == nil || (carrierOnly && !decl.carrier) || list == nil {
			return
		}

		for i := range decl.tps {
			if i < list.Len() {
				scope[list.At(i)] = v.shapeWitnessParamName(list.At(i))
			}
		}
	})

	return scope
}

// shapeWitnessExtraKey is one extra witness parameter in scope: the type parameter it witnesses, and its family
// (shapeWitnessFamilyKey, the constraint spelled in that type parameter's list).
type shapeWitnessExtraKey struct {
	tp     *types.TypeParam
	family string
}

// keyIn is the extra's family key with its constraint spelled in list, the declaration's type parameters as the syntax at
// hand names them: a method's receiver may name its type's T another way (`func (q *queue[U]) …`), and a
// self-referential constraint names T itself.
func (extra *shapeWitnessExtra) keyIn(list *types.TypeParamList) string {
	args := make([]types.Type, list.Len())

	for i := range args {
		args[i] = list.At(i)
	}

	return shapeWitnessFamilyKey(extra.home, shapeWitnessSubstitutedArgs(extra.constraint, args))
}

// currentShapeWitnessExtras is the extra witness parameters of the carrier being emitted (shapeWitnessDecl.extras), by
// type parameter and family: what a forward of its T into another family's carrier passes.
func (v *Visitor) currentShapeWitnessExtras() map[shapeWitnessExtraKey]string {
	if len(shapeWitnessDecls) == 0 {
		return nil
	}

	extras := map[shapeWitnessExtraKey]string{}

	v.currentShapeWitnessOwners(func(owner types.Object, list *types.TypeParamList) {
		decl := shapeWitnessDecls[owner]

		if decl == nil || !decl.carrier || list == nil {
			return
		}

		for i, families := range decl.extras {
			if i >= list.Len() {
				continue
			}

			names := v.shapeWitnessExtraNames(list.At(i), families)

			for k, family := range families {
				extras[shapeWitnessExtraKey{tp: list.At(i), family: family.keyIn(list)}] = names[k]
			}
		}
	})

	return extras
}

// currentShapeWitnessOwners calls add with each selected declaration being emitted and the type-parameter list its
// syntax spells here: the function, the method's receiver type, or the generic type whose fields are being written.
func (v *Visitor) currentShapeWitnessOwners(add func(owner types.Object, list *types.TypeParamList)) {
	if v.currentFuncDecl != nil && v.info != nil {
		if fn, ok := v.info.Defs[v.currentFuncDecl.Name].(*types.Func); ok {
			sig := fn.Type().(*types.Signature)

			if sig.RecvTypeParams() != nil {
				if owner := shapeWitnessReceiverNamed(sig.Recv().Type()); owner != nil {
					add(owner, sig.RecvTypeParams())
				}
			} else {
				add(fn, sig.TypeParams())
			}
		}
	}

	if v.shapeWitnessTypeOwner != nil {
		add(v.shapeWitnessTypeOwner.Obj(), v.shapeWitnessTypeOwner.TypeParams())
	}
}

// shapeWitnessReceiverCall is the witness a method call through x routes to (`TΔScript` for `s.Text()` with s a T), or
// "" when x is not a witnessed type parameter of the declaration being emitted.
func (v *Visitor) shapeWitnessReceiverCall(x ast.Expr) string {
	if len(shapeWitnessDecls) == 0 {
		return ""
	}

	tv, ok := v.info.Types[x]

	if !ok {
		return ""
	}

	tp, ok := types.Unalias(tv.Type).(*types.TypeParam)

	if !ok {
		return ""
	}

	return v.currentShapeWitnessScope()[tp]
}

// ---- resolution ----

// shapeWitnessForm is the spelling a witness argument renders in: C# (`ValueΔshapeOf<u8>`), or the Go-shaped spelling
// convertToCSTypeName then converts (`ValueΔshapeOf[u8]`), qualified as getAliasQualifiedTypeName or as
// getFullyQualifiedTypeName qualifies another package's type.
type shapeWitnessForm int

const (
	shapeWitnessCSharp shapeWitnessForm = iota
	shapeWitnessGoAlias
	shapeWitnessGoQualified
)

// shapeWitnessArg is the canonical witness for (arg, constraint) at one instantiation, or "" with the reason the cut
// cannot place it. scope holds the enclosing declaration's witness parameters. render is false for the refusal pass,
// which only asks WHETHER a witness exists: nothing is rendered or recorded. form is the spelling (shapeWitnessForm).
func (v *Visitor) shapeWitnessArg(arg types.Type, constraint types.Type, scope shapeWitnessScope, render bool, form shapeWitnessForm, carrier types.Object) (string, string) {
	iface, ok := types.Unalias(constraint).(*types.Named)

	if !ok || !types.IsInterface(iface) {
		return "", fmt.Sprintf("its constraint %s is not a named interface", constraint)
	}

	ifacePkg := iface.Obj().Pkg()

	if ifacePkg == nil && !isPredeclaredError(iface) || v.pkg == nil {
		return "", fmt.Sprintf("the constraint %s has no package", iface.Obj().Name())
	}

	ifaceType, _ := iface.Underlying().(*types.Interface)

	if ifaceType == nil {
		return "", "the constraint has no method set"
	}

	goForm := form != shapeWitnessCSharp
	open, close := "<", ">"

	if goForm {
		open, close = "[", "]"
	}

	typeName := func(t types.Type) string { return v.shapeWitnessFormType(t, form) }

	// An OPEN type parameter forwards the enclosing declaration's own witness parameter, whichever package declares the
	// constraint (holder's Cache[T decl.Object] naming decl.Store[T]).
	if x, isTypeParam := types.Unalias(arg).(*types.TypeParam); isTypeParam {
		if name, ok := scope[x]; ok {
			// A T whose constraint is not a named interface (nor a registered inline lift) has no witness interface,
			// so there is no witness parameter to forward on any route below, the minting one included: Narrow[T
			// interface{ api.Object; comparable }] holding a check.Store[T] is refused whether or not its package
			// declares witnesses for api.Object for another carrier.
			enclosing := shapeWitnessNamedConstraint(x)

			if enclosing == nil {
				return "", fmt.Sprintf("the type parameter %s forwards a witness for %s where %s is required", x.Obj().Name(), x.Constraint(), iface.Obj().Name())
			}

			// Another family's carrier takes the enclosing carrier's EXTRA witness parameter for that family
			// (shapeWitnessComputeFamilies): lib's Client[T] passes its TΔcheckꓸObject to check.Store[T].
			if carrier != nil && carrier.Pkg() != nil {
				var extras map[shapeWitnessExtraKey]string

				if render {
					extras = v.currentShapeWitnessExtras()
				} else {
					extras = v.shapeWitnessRefusalExtras
				}

				if extra, ok := extras[shapeWitnessExtraKey{tp: x, family: shapeWitnessFamilyKey(shapeWitnessHome(carrier.Pkg(), iface), iface)}]; ok {
					return extra, ""
				}
			}

			// A witness interface this package declares for another package's interface is its own: another package's
			// carrier under that interface requires the one ITS package declares.
			// It takes that package's DYNAMIC witness at T instead (shapeWitnessForeignArg): tools/cache's
			// checkWatchListDataConsistencyIfRequested handing its T to consistencydetector.CheckDataConsistency, each
			// package declaring its own witnesses for runtime.Object.
			if v.shapeWitnessMintsInterface(iface) && carrier != nil && carrier.Pkg() != nil && carrier.Pkg().Path() != v.pkg.Path() {
				return v.shapeWitnessForeignArg(arg, iface, ifaceType, render, form, carrier)
			}

			if types.Identical(enclosing, iface) || shapeWitnessEmbeds(enclosing, iface) {
				return name, ""
			}

			// A constraint whose methods are the required one's, without being it or embedding it, forwards through a
			// static bridge: two inline constraints spelled the same (one type in Go, two lifts in C#), or SetGetter[T]
			// handed to Setter[T].
			if via, ok := v.shapeWitnessViaArg(x, enclosing, iface, name, render, form); ok {
				return via, ""
			}

			return "", fmt.Sprintf("the type parameter %s forwards a witness for %s where %s is required", x.Obj().Name(), x.Constraint(), iface.Obj().Name())
		}

		return "", fmt.Sprintf("the type parameter %s has no witness in scope", x.Obj().Name())
	}

	// Another package's carrier takes the witnesses its home declares, even under an interface this package declares
	// witnesses for itself.
	foreignCarrier := carrier != nil && carrier.Pkg() != nil && carrier.Pkg().Path() != v.pkg.Path()

	if (ifacePkg == nil || ifacePkg.Path() != v.pkg.Path()) && (foreignCarrier || !v.shapeWitnessMintsInterface(iface)) {
		return v.shapeWitnessForeignArg(arg, iface, ifaceType, render, form, carrier)
	}

	if shapeWitnessOfNoName(arg) {
		if shapeWitnessSealedEmbed(arg, iface, ifaceType) {
			if !render {
				return "Of", ""
			}

			v.recordShapeWitnessInterface(iface)

			name := v.shapeWitnessBaseName(iface) + ShapeWitnessGenericSuffix

			return v.shapeWitnessOwnQualifier(name, form) + v.shapeWitnessOver(name, arg, iface, form), ""
		}

		if !shapeWitnessUnboundMethod(ifaceType) {
			return v.shapeWitnessStructuralInterface(arg, iface, ifaceType, render, form)
		}

		// The dynamic witness converts the value to the constraint for its unexported method.
		if !render {
			return ShapeWitnessDynSuffix, ""
		}

		v.recordShapeWitnessInterface(iface)
		v.recordShapeWitnessDynamic(iface)
		v.queueShapeWitnessConversion(arg, nil, iface, ifaceType)

		name := v.shapeWitnessBaseName(iface) + ShapeWitnessDynSuffix

		return v.shapeWitnessOwnQualifier(name, form) + v.shapeWitnessOver(name, arg, iface, form), ""
	}

	switch x := types.Unalias(arg).(type) {
	case *types.Pointer:
		return v.shapeWitnessPointerPair(x, iface, ifaceType, render, form)
	case *types.Interface:
		// One without a name, as in shapeWitnessForeignArg.
		return v.shapeWitnessStructuralInterface(arg, iface, ifaceType, render, form)
	case *types.Named:
		// An INTERFACE that is the constraint, or embeds it, implements it in C# wherever it is declared, so its generic
		// witness serves it (tools/cache instantiating its own checkWatchListDataConsistencyIfRequested with
		// runtime.Object): each call dispatches through the interface.
		if types.IsInterface(x) {
			if !types.Identical(x, iface) && !shapeWitnessEmbeds(x, iface) || !shapeWitnessNominal(iface) {
				return v.shapeWitnessStructuralInterface(x, iface, ifaceType, render, form)
			}
		} else if shapeWitnessTakesValuePair(v.pkg, x, nil) || !shapeWitnessNominal(iface) {
			// A nil constraint: a generic already selected takes this witness for every foreign value, also for one whose
			// own package implements the constraint, which alone selects nothing (shapeWitnessValueDemand).
			//
			// A program names a pair of its own: no other package names its generics. A library's importers name the
			// dynamic witness for such a value (shapeWitnessForeignArg), so its own instantiations do too, or one Go type
			// would be two in C#.
			dynamic := v.shapeWitnessDynamicValue(x, iface, ifaceType)

			if v.pkg.Name() == "main" || dynamic != "" {
				if witness, reason := v.shapeWitnessValuePairArg(x, iface, ifaceType, nil, render, form); witness != "" || dynamic != "" {
					return witness, reason
				}
			}

			if !render {
				return ShapeWitnessDynSuffix, ""
			}

			v.recordShapeWitnessInterface(iface)
			v.recordShapeWitnessDynamic(iface)

			name := v.shapeWitnessBaseName(iface) + ShapeWitnessDynSuffix

			return v.shapeWitnessOwnQualifier(name, form) + v.shapeWitnessOver(name, x, iface, form), ""
		}

		if !types.IsInterface(x) && !shapeWitnessImplements(x, ifaceType) {
			return "", fmt.Sprintf("only *%s implements %s, so its value has no witness", x.Obj().Name(), iface.Obj().Name())
		}

		if v.shapeWitnessTakesHomeDynamic(x, iface, ifaceType) || shapeWitnessBeyondFirstChoice(x, iface) {
			if !render {
				return ShapeWitnessDynSuffix, ""
			}

			v.recordShapeWitnessInterface(iface)
			v.recordShapeWitnessDynamic(iface)
			v.queueShapeWitnessConversion(x, x, iface, ifaceType)

			name := v.shapeWitnessBaseName(iface) + ShapeWitnessDynSuffix

			return v.shapeWitnessOwnQualifier(name, form) + v.shapeWitnessOver(name, x, iface, form), ""
		}

		if !render {
			return "Of", ""
		}

		v.recordShapeWitnessInterface(iface)

		// A GENERIC constraint's nominal record is closed over this instantiation (`GoImplement<Ptr<u8, …>, Δwrap<…>>`),
		// so the use site makes it; a non-generic one is recorded declaration-driven with its interface.
		if iface.TypeArgs() != nil && iface.TypeArgs().Len() > 0 && !types.IsInterface(x) {
			converting := v.convertingToConstraint
			v.convertingToConstraint = true
			v.convertToInterfaceType(iface, x, "")
			v.convertingToConstraint = converting
		}

		// The cut makes the nominal record DECLARATION-driven for a selected interface (recordShapeWitnessImplementations):
		// E implements I in C# because its own assembly carries GoImplement<E, I>, cast or no cast (DESIGN 8.1).
		args := []string{typeName(x)}

		if iface.TypeArgs() != nil {
			for i := range iface.TypeArgs().Len() {
				args = append(args, typeName(iface.TypeArgs().At(i)))
			}
		}

		generic := v.shapeWitnessBaseName(iface) + ShapeWitnessGenericSuffix

		return fmt.Sprintf("%s%s%s%s%s", v.shapeWitnessOwnQualifier(generic, form), generic, open, strings.Join(args, ", "), close), ""
	}

	return "", fmt.Sprintf("the type argument %s has no witness form", arg)
}

// shapeWitnessStructuralInterface is the witness for an INTERFACE type argument x that has the methods of the package's
// constraint iface without being it or embedding it, so its C# interface does not derive from iface's. An inline
// constraint is the common one: `Rotating[H interface{ lx.Handler; lx.Outputter }]` at lx.HandlerOutputter, which embeds
// the same two (olekukonko/ll's rotating handler, refused before). It takes the constraint's DYNAMIC witness, whose
// methods call x's own through the interface (GoShapeWitness.Bind), in a program as in a library, so that every package
// names one C# type for it.
func (v *Visitor) shapeWitnessStructuralInterface(x types.Type, iface *types.Named, ifaceType *types.Interface, render bool, form shapeWitnessForm) (string, string) {
	if reason := v.shapeWitnessUnheldInterface(x, iface, ifaceType); reason != "" {
		return "", reason
	}

	if !render {
		return ShapeWitnessDynSuffix, ""
	}

	v.recordShapeWitnessInterface(iface)
	v.recordShapeWitnessDynamic(iface)

	name := v.shapeWitnessBaseName(iface) + ShapeWitnessDynSuffix

	return v.shapeWitnessOwnQualifier(name, form) + v.shapeWitnessOver(name, x, iface, form), ""
}

// shapeWitnessUnheldInterface says why the dynamic witness of iface cannot serve the interface x that satisfies it by
// its methods alone, or "". A constraint with an unexported method is called through a conversion to it, which needs a
// record of the value's own type, and an interface does not name that type. The constraint's own interface without a name is
// the exception, `[]lib.Sealed` under an alias `lib.Sealed`: each value in it has been converted already. Written in place in
// another package, it has no name here.
func (v *Visitor) shapeWitnessUnheldInterface(x types.Type, iface *types.Named, ifaceType *types.Interface) string {
	if !shapeWitnessUnboundMethod(ifaceType) {
		return ""
	}

	_, alias := x.(*types.Alias)

	if !types.Identical(types.Unalias(x), ifaceType) || !alias && iface.Obj().Pkg().Path() != v.pkg.Path() {
		return fmt.Sprintf("the interface %s satisfies %s only structurally, and %s has an unexported method", types.TypeString(x, (*types.Package).Name), iface.Obj().Name(), iface.Obj().Name())
	}

	return ""
}

// shapeWitnessOpenConstraint is openProxyConstraint for the pointer to elem, and for the pointer as the constraint's one
// type argument, `I[*S]` as `f[T I[T]]` instantiates it. The methods of `I[T any] interface{ foo() }` do not name the
// parameter, so they settle nothing, but the constraint at the pointer itself is one constraint for each element.
func shapeWitnessOpenConstraint(elem, iface *types.Named) (open *types.Named, unforwardable string) {
	open, unforwardable = openProxyConstraint(elem, iface)

	if open != nil || iface.TypeArgs().Len() != 1 || !types.Identical(iface.TypeArgs().At(0), types.NewPointer(elem)) {
		return open, unforwardable
	}

	if instance, err := types.Instantiate(nil, iface.Origin(), []types.Type{types.NewPointer(overOwnTypeParams(elem))}, false); err == nil {
		return instance.(*types.Named), ""
	}

	return nil, unforwardable
}

// shapeWitnessPointerPair is the witness this package declares for the pointer x under the constraint iface.
func (v *Visitor) shapeWitnessPointerPair(x *types.Pointer, iface *types.Named, ifaceType *types.Interface, render bool, form shapeWitnessForm) (string, string) {
	elem, ok := types.Unalias(x.Elem()).(*types.Named)

	// The pair's canonical home is I's assembly when it can NAME E (DESIGN-shape-witness-scout, MUST-FIX 3 and its
	// third revision, item 1): E of this package, or an EXPORTED type of a package this one imports (client-go's
	// tools/cache instantiating its own handlers with *metav1.ObjectMeta). E's assembly cannot see I then (no import
	// cycle), so no second assembly mints the pair.
	if !ok || elem.Obj().Pkg() == nil || !shapeWitnessNameable(elem.Obj(), v.pkg) {
		return "", fmt.Sprintf("the pointer %s is not to a named type this package can name, so no pair witness names it", x)
	}

	// One witness serves every instantiation of a GENERIC element, generic over the element's own parameters
	// (`boxжrow_TΔshape<T>`), so its declaration carries the element's clauses. An element with shape witnesses of
	// its own would hand them on, and the pair has none to give: it takes the constraint's dynamic witness, which is
	// closed over the whole instantiation (`ComparatorΔshapeDyn<ж<Equal<T, TΔItem>>, T>`) and binds its exported methods.
	dynamic := func(unbound string) (string, string) {
		if unbound != "" && shapeWitnessUnboundMethod(ifaceType) {
			return "", unbound
		}

		if !render {
			return ShapeWitnessDynSuffix, ""
		}

		v.recordShapeWitnessInterface(iface)
		v.recordShapeWitnessDynamic(iface)
		v.queueShapeWitnessConversion(x, elem, iface, ifaceType)

		name := v.shapeWitnessBaseName(iface) + ShapeWitnessDynSuffix

		return v.shapeWitnessOwnQualifier(name, form) + v.shapeWitnessOver(name, x, iface, form), ""
	}

	// An unexported method takes a conversion at the closed type (queueShapeWitnessConversion): this package's own type,
	// at no type parameter of the declaration around it.
	unsettled := func(reason string) (string, string) {
		if open := shapeWitnessOpenInstantiation(x, iface, ifaceType); open != "" {
			return "", open
		}

		if shapeWitnessUnsettledPointer(x, iface) && elem.Obj().Pkg() == v.pkg && iface.Obj().Pkg() == v.pkg && !typeContainsTypeParams(x) && !typeContainsTypeParams(iface) {
			reason = ""
		}

		return dynamic(reason)
	}

	if elem.TypeArgs().Len() > 0 && shapeWitnessDeclFor(elem.Origin().Obj()) != nil {
		return dynamic(shapeWitnessWitnessedPointer(x))
	}

	// A generic constraint's pointer witness is canonical when the constraint's own pointer term IS the argument
	// (the pointer-method idiom, `Setter[Ref]` over `*Ref`): its type arguments follow from the pointer, so one
	// witness per pointer serves every such instantiation. A constraint with a type parameter that no method settles
	// (`type Marker[U any] interface{ Name() string }`) has no one pair, and takes the dynamic witness, closed over the
	// instantiation.
	pairIface := iface

	if iface.TypeArgs() != nil && iface.TypeArgs().Len() > 0 && elem.TypeArgs().Len() > 0 {
		open, unforwardable := shapeWitnessOpenConstraint(elem, iface)

		if open == nil {
			return unsettled(fmt.Sprintf("the pointer %s has no one pair witness for the generic constraint %s: %s", x, iface.Obj().Name(), unforwardable))
		}

		pairIface = open
	} else if iface.TypeArgs() != nil && iface.TypeArgs().Len() > 0 {
		term, ok := interfacePointerTermBesideMethods(ifaceType, 0)

		// Without that term the pointer's own methods settle them (`[T any, M interface{ Move(T) T }]` over `*up`, whose
		// `Move(int) int` makes T int and nothing else): one witness per pointer again.
		if !ok {
			if open, _ := shapeWitnessOpenConstraint(elem, iface); open != nil && types.Identical(open, iface) {
				term = x
			}
		}

		if term == nil || !types.Identical(term, x) {
			return unsettled(fmt.Sprintf("the pointer %s is not the pointer term of the generic constraint %s, nor do its methods settle the constraint's type arguments, so no one pair witness serves it", x, iface.Obj().Name()))
		}
	}

	key := shapeWitnessPairKey{elem: shapeWitnessElemName(elem.Obj(), v.pkg), iface: iface.Origin().Obj()}

	// Two packages of one name can each declare the element: `a/dep`.Meta has the pair, and `b/dep`.Meta takes the dynamic
	// witness, unless that cannot bind a method of the constraint.
	if owner, claimed := shapeWitnessPairOwners[key]; claimed && owner != elem.Obj() {
		if !shapeWitnessUnboundMethod(ifaceType) {
			return dynamic("")
		}

		return "", fmt.Sprintf("the pointer %s would share its pair witness with *%s.%s", x, owner.Pkg().Path(), owner.Name())
	}

	// A pair under another package's interface names both packages, and two packages of one name can each declare it.
	ifaceName := shapeWitnessElemName(key.iface, v.pkg)

	for other := range shapeWitnessPairOwners {
		if other.elem == key.elem && other.iface != key.iface && shapeWitnessElemName(other.iface, v.pkg) == ifaceName {
			return "", fmt.Sprintf("the pointer %s would share its pair witness under %s.%s with the one under %s.%s", x, shapeWitnessPackagePath(key.iface), key.iface.Name(), shapeWitnessPackagePath(other.iface), other.iface.Name())
		}
	}

	shapeWitnessPairOwners[key] = elem.Obj()

	if !render {
		return PointerPrefix, ""
	}

	if key.iface.Pkg() != nil && key.iface.Pkg().Path() == v.pkg.Path() {
		ifaceName = v.shapeWitnessBaseName(iface)
	}

	name := fmt.Sprintf("%s%s%s%s", key.elem, PointerPrefix, shapeWitnessNamePart(ifaceName), ShapeWitnessSuffix)
	v.recordShapeWitnessInterface(iface)

	if _, recorded := shapeWitnessPairs[name]; !recorded && !v.shapeWitnessProductionDeclares(name, elem.Obj(), key.iface) {
		// Files convert sequentially (processConversion), and this may run inside a type rendering a caller does
		// under packageLock, so the record takes no lock of its own. The name is taken before its declaration renders: a
		// constraint whose method names a carrier over itself (`Owner() *Graph[N]`) names this pair in its own signature.
		shapeWitnessPairs[name] = ""
		shapeWitnessPairs[name] = v.shapeWitnessPairDecl(shapeWitnessPair{name: name, elem: overOwnTypeParams(elem), pointer: true, iface: pairIface})
	}

	return v.shapeWitnessOwnQualifier(name, form) + name + v.shapeWitnessPairArgs(elem, form), ""
}

// shapeWitnessWitnessedPointer says why a pointer to a generic type that takes shape witnesses itself has no witness under a
// constraint with an unexported method.
func shapeWitnessWitnessedPointer(pointer *types.Pointer) string {
	return fmt.Sprintf("the pointer %s is to a generic type that takes shape witnesses itself, which a pair witness cannot supply, and the constraint has an unexported method, which the dynamic witness does not bind", pointer)
}

// shapeWitnessOpenInstantiation says why the dynamic witness of iface cannot serve the pointer x where iface's own type
// arguments mention the type parameters around the instantiation, or "". A constraint with an unexported method is called
// through a conversion to it, which is registered for one closed instantiation at a time.
func shapeWitnessOpenInstantiation(x *types.Pointer, iface *types.Named, ifaceType *types.Interface) string {
	if !shapeWitnessUnboundMethod(ifaceType) || !mentionsTypeParam(iface, map[types.Type]bool{}) {
		return ""
	}

	return fmt.Sprintf("the methods of the pointer %s do not settle the type arguments of the constraint %s, which has an unexported method, and here they mention a type parameter of the declaration around the instantiation, so no witness can be registered for it", x, iface.Obj().Name())
}

// shapeWitnessForeignArg is the canonical witness for a pointer or a value argument under an interface ANOTHER package
// declares, decided from that package's source alone (COORD's ruling (b)), so every importer names the same C# type
// for one Go type: the pair witness that package's own instantiations emit (`decl.LжObjectΔshape`), else its dynamic
// witness (`decl.ObjectΔshapeDyn<ж<elem.Cfg>>`, `decl.ObjectΔshapeDyn<elem.Val>`), which binds E's methods at first
// call from E's generated method set.
func (v *Visitor) shapeWitnessForeignArg(arg types.Type, iface *types.Named, ifaceType *types.Interface, render bool, form shapeWitnessForm, carrier types.Object) (string, string) {
	obj := iface.Origin().Obj()

	// The witnesses' HOME: the interface's own package where it publishes them, else the carrier's package, which then
	// declares them for it (shapeWitnessMintsInterface); `lib.apiꓸObjectΔshapeDyn<ж<api.Node>>`.
	// The predeclared error has no package, so its home is always the carrier's.
	home := obj.Pkg()
	foreign := &shapeWitnessForeignPackage{}

	if home != nil {
		foreign = shapeWitnessForeignLoad(home)
	}

	minted := false

	if !foreign.interfaces[obj] && carrier != nil && carrier.Pkg() != nil && carrier.Pkg().Path() != v.pkg.Path() && (home == nil || carrier.Pkg().Path() != home.Path()) {
		if record := shapeWitnessForeignLoad(carrier.Pkg()); record.interfaces[obj] {
			home, foreign, minted = carrier.Pkg(), record, true
		}
	}

	if !foreign.interfaces[obj] {
		return "", fmt.Sprintf("no package declares the witnesses of %s.%s: neither its own package nor the declaration's keeps an exported carrier under it", shapeWitnessPackagePath(obj), iface.Obj().Name())
	}

	// witness spells one of the home's witnesses: its dynamic one (ShapeWitnessDynSuffix) or its generic one
	// (ShapeWitnessGenericSuffix), over the argument and the constraint's own type arguments.
	witness := func(suffix string) string {
		return v.shapeWitnessOver(v.shapeWitnessHomeName(iface, home, form)+suffix, arg, iface, form)
	}

	if shapeWitnessOfNoName(arg) {
		if shapeWitnessSealedEmbed(arg, iface, ifaceType) {
			if !render {
				return "Of", ""
			}

			return witness(ShapeWitnessGenericSuffix), ""
		}

		if !render {
			return ShapeWitnessDynSuffix, ""
		}

		v.queueShapeWitnessConversion(arg, nil, iface, ifaceType)

		return witness(ShapeWitnessDynSuffix), ""
	}

	switch x := types.Unalias(arg).(type) {
	case *types.TypeParam:
		// An OPEN type parameter forwarded into a carrier whose home is not this package's witness home (shapeWitnessArg)
		// takes the home's dynamic witness at T, which binds whatever T closes over at run time, an interface included.
		if !render {
			return ShapeWitnessDynSuffix, ""
		}

		return witness(ShapeWitnessDynSuffix), ""
	case *types.Named:
		// An interface that is the constraint, or embeds it, takes the home's generic witness (shapeWitnessArg).
		if types.IsInterface(x) && (types.Identical(x, iface) || shapeWitnessEmbeds(x, iface)) && shapeWitnessNominal(iface) {
			if !render {
				return ShapeWitnessGenericSuffix, ""
			}

			return witness(ShapeWitnessGenericSuffix), ""
		}

		// One that has the constraint's methods without embedding it takes the home's dynamic witness, the one the home's
		// own instantiations name (shapeWitnessStructuralInterface).
		if types.IsInterface(x) {
			if reason := v.shapeWitnessUnheldInterface(x, iface, ifaceType); reason != "" {
				return "", reason
			}

			if !render {
				return ShapeWitnessDynSuffix, ""
			}

			return witness(ShapeWitnessDynSuffix), ""
		}
	case *types.Interface:
		// An interface without a name, `[]Messager` with `type Messager = interface{ Message() string }`, takes the dynamic
		// witness everywhere, also under the alias itself: which C# interface it is depends on the package that spells it.
		if reason := v.shapeWitnessUnheldInterface(arg, iface, ifaceType); reason != "" {
			return "", reason
		}

		if !render {
			return ShapeWitnessDynSuffix, ""
		}

		return witness(ShapeWitnessDynSuffix), ""
	}

	// A VALUE type argument (zap's ExampleObjects handing a []addr to Objects) takes the home's dynamic witness: it binds
	// E's value-receiver methods from E's generated method set exactly as it binds a box's (GoShapeWitness.Bind), and no
	// assembly has to name a pair for it. A named func type, a C# delegate with no generated method set, binds from the
	// method table that reflect reads.
	if named, ok := types.Unalias(arg).(*types.Named); ok && !types.IsInterface(named) {
		if reason := v.shapeWitnessDynamicValue(named, iface, ifaceType); reason != "" {
			return "", reason
		}

		// A value declared IN the witness home takes the home's generic witness, the one the home's own conversion names
		// for it (shapeWitnessArg's local arm), so both assemblies name one C# type: `shape.NamedΔshapeOf<shape.OwnVal>`.
		// Under a generic constraint the home records the one instantiation the value's own methods settle
		// (recordShapeWitnessImplementations). Where they settle none that a record can state (`Merge(a, b map[K]V) map[K]V`,
		// or a generic type's `Clone() CloneableMap[K, V]` under `V Cloneable[V]`), the value takes the dynamic witness, as
		// another package's does, and the home's own types and calls name it for that value too
		// (shapeWitnessTakesHomeDynamic).
		// So does a func type, which implements no interface in C#.
		_, isFunc := named.Underlying().(*types.Signature)

		if named.Obj().Pkg().Path() == home.Path() && !isFunc && !shapeWitnessUnsettledValue(named, iface) && shapeWitnessNominal(iface) {
			if !render {
				return ShapeWitnessGenericSuffix, ""
			}

			return witness(ShapeWitnessGenericSuffix), ""
		}

		if !render {
			return ShapeWitnessDynSuffix, ""
		}

		v.queueShapeWitnessConversion(named, named, iface, ifaceType)

		return witness(ShapeWitnessDynSuffix), ""
	}

	pointer, ok := types.Unalias(arg).(*types.Pointer)

	if !ok {
		return "", fmt.Sprintf("the type argument %s is not a pointer or a named value type, and has no witness of another package", arg)
	}

	elem, ok := types.Unalias(pointer.Elem()).(*types.Named)

	if !ok || elem.Obj().Pkg() == nil || !shapeWitnessNameable(elem.Obj(), v.pkg) {
		return "", fmt.Sprintf("the pointer %s is not to a named type this package can name", pointer)
	}

	// A generic element with shape witnesses of its own has no pair in any package (shapeWitnessPointerPair): the home's
	// dynamic witness serves it, below.
	witnessed := elem.TypeArgs().Len() > 0 && shapeWitnessDeclFor(elem.Origin().Obj()) != nil

	if witnessed && shapeWitnessUnboundMethod(ifaceType) {
		return "", shapeWitnessWitnessedPointer(pointer)
	}

	paired := !witnessed && foreign.pairs[shapeWitnessForeignPair{elem: elem.Obj(), iface: obj}]

	if !paired {
		if reason := shapeWitnessOpenInstantiation(pointer, iface, ifaceType); reason != "" {
			return "", reason
		}
	}

	if !render {
		return PointerPrefix, ""
	}

	if paired {
		qualifier, base := v.shapeWitnessForeignQualifier(iface, form)

		if minted {
			qualifier, base = v.shapeWitnessPackageQualifier(home, form), shapeWitnessElemName(obj, home)
		}

		return qualifier + shapeWitnessElemName(elem.Obj(), home) + PointerPrefix + shapeWitnessNamePart(base) + ShapeWitnessSuffix + v.shapeWitnessPairArgs(elem, form), ""
	}

	v.queueShapeWitnessConversion(pointer, elem, iface, ifaceType)

	return witness(ShapeWitnessDynSuffix), ""
}

// embedPathFields are the embedded fields path crosses from owner, as go/types numbers them.
func embedPathFields(owner types.Type, path []int) []*types.Var {
	fields := make([]*types.Var, 0, len(path))

	for _, hop := range path {
		structType, ok := derefStructUnderlying(owner)

		if !ok {
			break
		}

		fields = append(fields, structType.Field(hop))
		owner = structType.Field(hop).Type()
	}

	return fields
}

// shapeWitnessConversion is a type argument's conversion to a constraint interface, which the constraint's dynamic
// witness makes at run time where the constraint has an unexported method (golib's GoShapeWitness.As).
type shapeWitnessConversion struct {
	arg   types.Type
	elem  *types.Named // arg, or what it points to; nil for a struct without a name
	iface *types.Named
}

// shapeWitnessConversions holds the conversions the current file's dynamic witnesses need, in the order it names them. A
// type may render under packageLock, which recording a conversion takes, so the file's end records them.
var shapeWitnessConversions []shapeWitnessConversion

// queueShapeWitnessConversion queues arg's conversion to iface where the dynamic witness needs it.
func (v *Visitor) queueShapeWitnessConversion(arg types.Type, elem, iface *types.Named, ifaceType *types.Interface) {
	if !shapeWitnessUnboundMethod(ifaceType) {
		return
	}

	for _, queued := range shapeWitnessConversions {
		if types.Identical(queued.arg, arg) && types.Identical(queued.iface, iface) {
			return
		}
	}

	shapeWitnessConversions = append(shapeWitnessConversions, shapeWitnessConversion{arg, elem, iface})
}

// recordShapeWitnessConversions records the queued conversions, whose adapters package_info.cs then declares.
func (v *Visitor) recordShapeWitnessConversions() {
	for len(shapeWitnessConversions) > 0 {
		conversion := shapeWitnessConversions[0]
		shapeWitnessConversions = shapeWitnessConversions[1:]

		var home *types.Package

		if conversion.elem != nil {
			home = conversion.elem.Obj().Pkg()
			v.recordShapeWitnessPromotions(conversion.elem, conversion.iface)
		}

		// Beyond the first choice the conversion is golib's own run-time one: registered here, it would call itself. golib
		// does not find another package's unexported method, so the pair takes a class of its own then.
		beyond := home == v.pkg && !takesFirstInterfaceChoice(conversion.arg, conversion.iface)

		if beyond && conversion.iface.Obj().Pkg() == v.pkg {
			continue
		}

		arg := v.shapeWitnessDeclType(conversion.arg)
		value := fmt.Sprintf("((%s)value)", arg)
		recording := v.recordingConstraint
		v.recordingConstraint = recording || beyond
		adapted := v.convertToInterfaceType(conversion.iface, conversion.arg, value)
		v.recordingConstraint = recording

		// A pointer adapter of a type that is not generic registers itself for golib's run-time conversion. The others,
		// a generic type's and another package's value type's, are registered here, at the type argument the source names.
		_, pointer := types.Unalias(conversion.arg).(*types.Pointer)

		if adapted == value || pointer && (conversion.elem == nil || conversion.elem.TypeArgs().Len() == 0) {
			continue
		}

		iface := v.shapeWitnessDeclType(conversion.iface)
		name := "initᴛᴛ" + nonIdentifierRunes.ReplaceAllString(arg+"_"+iface, "_")
		shapeWitnessPairs[name] = fmt.Sprintf("[GoInit] internal static void %s() => global::go.AdapterRegistry.Register(typeof(%s), typeof(%s), static value => %s);",
			name, arg, iface, rootAdapterMarkers(adapted, home))
	}
}

var nonIdentifierRunes = regexp.MustCompile(`[^\pL\pN]+`)

// shapeWitnessOpenConversion says why arg's conversion to constraint cannot be registered where a dynamic witness needs it,
// or "": object, another package's declaration, is instantiated at a generic type over the type parameters around the
// instantiation, whose adapter is registered under one closed type at a time.
func shapeWitnessOpenConversion(object types.Object, i int, arg, constraint types.Type, current *types.Package) string {
	elem := namedOrPointerNamed(arg)
	iface, named := types.Unalias(constraint).(*types.Named)
	decl := shapeWitnessDeclFor(object)

	if elem == nil || !named || iface.Obj().Pkg() == nil || decl == nil || decl.tps[i] == nil || !mentionsTypeParam(arg, map[types.Type]bool{}) {
		return ""
	}

	_, pointer := types.Unalias(arg).(*types.Pointer)
	ifaceType, ok := iface.Underlying().(*types.Interface)

	if !ok || !shapeWitnessUnboundMethod(ifaceType) || !pointer && elem.Obj().Pkg() == current {
		return ""
	}

	if shapeWitnessForeignLoad(iface.Obj().Pkg()).pairs[shapeWitnessForeignPair{elem: elem.Obj(), iface: iface.Origin().Obj()}] {
		return ""
	}

	return fmt.Sprintf("%s is a type argument for a type parameter constrained by %s, which has an unexported method, and it is a generic type over a type parameter of the declaration around it. The converted program finds that method for one closed type at a time, and this one is not known until the declaration is instantiated. Name the type without the type parameter, or take the value as a %s. go2cs refuses this conversion",
		types.TypeString(arg, types.RelativeTo(current)), types.TypeString(constraint, types.RelativeTo(current)), types.TypeString(iface, types.RelativeTo(current)))
}

// shapeWitnessUnboundMethod reports whether a constraint has an unexported method: a generated method set holds the
// exported ones, so a dynamic witness has nothing to bind for it (shapeWitnessDynDecl).
func shapeWitnessUnboundMethod(ifaceType *types.Interface) bool {
	for method := range ifaceType.Methods() {
		if !method.Exported() {
			return true
		}
	}

	return false
}

// recordShapeWitnessPromotions records every unexported method of another package that a type meets a constraint with, the
// void ones too: a witness is called where an interface's adapter could hold a sealed marker that never is.
func (v *Visitor) recordShapeWitnessPromotions(elem, constraint *types.Named) {
	v.recordProxyPromotions(convertToCSTypeName(v.getFullyQualifiedTypeName(elem, false)), elem, constraint)
}

// shapeWitnessDynamicValue says why the dynamic witness cannot serve a value of the named type under iface, or "" where
// it can: it binds the type's value-receiver methods from its generated method set at the first call, and a func
// type's, which has none, from the method table that reflect reads.
func (v *Visitor) shapeWitnessDynamicValue(named, iface *types.Named, ifaceType *types.Interface) string {
	if named.Obj().Pkg() == nil || !shapeWitnessTypeNameable(named, v.pkg) {
		return fmt.Sprintf("the value type %s is not a named type this package can name", types.Type(named))
	}

	if !shapeWitnessImplements(named, ifaceType) {
		return fmt.Sprintf("only *%s implements %s, so its value has no witness", named.Obj().Name(), iface.Obj().Name())
	}

	return ""
}

// shapeWitnessImplements is types.Implements for a type argument and the interface of its constraint. The lift of a
// constraint written in place takes the type parameters its methods name, so a term can name one that is left open (E in
// `[S interface{ ~[]E; Name() string }, E any]`): a type of that term's kind meets it, as Go's checker has decided.
func shapeWitnessImplements(arg types.Type, iface *types.Interface) bool {
	if types.Satisfies(arg, iface) {
		return true
	}

	methods := make([]*types.Func, iface.NumMethods())

	for i := range methods {
		methods[i] = iface.Method(i)
	}

	if !types.Implements(arg, types.NewInterfaceType(methods, nil).Complete()) {
		return false
	}

	kind := reflect.TypeOf(arg.Underlying())
	var open func(t types.Type) bool

	open = func(t types.Type) bool {
		if union, ok := t.(*types.Union); ok {
			return slices.ContainsFunc(slices.Collect(union.Terms()), func(term *types.Term) bool { return open(term.Type()) })
		}

		if inner, ok := t.Underlying().(*types.Interface); ok {
			return slices.ContainsFunc(slices.Collect(inner.EmbeddedTypes()), open)
		}

		return reflect.TypeOf(t.Underlying()) == kind && mentionsTypeParam(t, map[types.Type]bool{})
	}

	return open(iface)
}

// shapeWitnessSettledConstraint is the one instantiation of the generic constraint iface that the value type named
// implements, read from the type's own methods (openProxyConstraint), or nil where they settle none. A generic type's is
// over its own type parameters (`Merger[E]` for `Last[string]`), and only where each argument is one of them alone, the
// form one record states for every instantiation (`GoImplement(typeof(Last<>), typeof(Merger<>))`).
func shapeWitnessSettledConstraint(named, iface *types.Named) *types.Named {
	own := overOwnTypeParams(named)
	settled, _ := openProxyConstraint(own, overOwnTypeParams(iface))

	if settled == nil {
		return nil
	}

	if own.TypeArgs().Len() > 0 {
		for i := range settled.TypeArgs().Len() {
			if _, isParam := settled.TypeArgs().At(i).(*types.TypeParam); !isParam {
				return nil
			}
		}
	}

	if ifaceType, ok := settled.Underlying().(*types.Interface); !ok || !shapeWitnessImplements(own, ifaceType) {
		return nil
	}

	return settled
}

// shapeWitnessUnsettledValue reports whether the value type named takes a generic constraint at an instantiation that its
// own methods do not settle in a form its package's record can state, so that no package but the one writing the
// instantiation knows it.
func shapeWitnessUnsettledValue(named, iface *types.Named) bool {
	return iface.TypeArgs().Len() > 0 && shapeWitnessSettledConstraint(named, iface) == nil
}

// shapeWitnessTakesHomeDynamic reports whether this package names the dynamic witness for the value type named, under a
// constraint of its own: the witness every importer names for it (shapeWitnessForeignArg), or one Go type would be two in
// C#. The value is the package's own; another package's takes the dynamic witness here in any case. That is a value the
// constraint leaves unsettled, where importers see the constraint's witnesses and the dynamic one can bind. A function's
// call names it as a type does, because its result can hold the type (`NewMap(base)` answering a `*Map[K, V]`).
func (v *Visitor) shapeWitnessTakesHomeDynamic(named, iface *types.Named, ifaceType *types.Interface) bool {
	return !types.IsInterface(named) && shapeWitnessUnsettledValue(named, iface) && v.shapeWitnessPublishes(iface.Origin()) &&
		v.shapeWitnessDynamicValue(named, iface, ifaceType) == ""
}

// leaveUsingAliasTarget renders what follows as code of the package class, until the function it answers restores the
// mode: a witness that a type alias's `global using` target is the first to name is still declared inside the class.
func (v *Visitor) leaveUsingAliasTarget() func() {
	saved := v.inUsingAliasTarget
	v.inUsingAliasTarget = false

	return func() { v.inUsingAliasTarget = saved }
}

// shapeWitnessOwnQualifier is the qualifier a witness this package declares takes in a type alias's `global using`
// target (`cli_package/`), which resolves outside the package class that holds the witnesses, as a type of this package
// takes there (usingAliasTypeQualifier), and "" everywhere else. A witness an internal test file adds is in the test
// variant's class, and one it reads from production is in the package's own.
func (v *Visitor) shapeWitnessOwnQualifier(name string, form shapeWitnessForm) string {
	if !v.inUsingAliasTarget {
		return ""
	}

	qualifier := samePackageTypeQualifier()

	if _, recorded := shapeWitnessPairs[name]; recorded && v.options.testClassNameOverride != "" {
		qualifier = samePackageTypeQualifierIn(v.options.testClassNameOverride)
	}

	if form == shapeWitnessCSharp {
		return RootNamespace + "." + strings.TrimSuffix(qualifier, "/") + "."
	}

	return qualifier
}

// shapeWitnessOver spells the witness name over a type argument and its constraint's own type arguments.
func (v *Visitor) shapeWitnessOver(name string, arg types.Type, iface *types.Named, form shapeWitnessForm) string {
	open, close := "<", ">"

	if form != shapeWitnessCSharp {
		open, close = "[", "]"
	}

	args := []string{v.shapeWitnessFormType(arg, form)}

	if iface.TypeArgs() != nil {
		for i := range iface.TypeArgs().Len() {
			args = append(args, v.shapeWitnessFormType(iface.TypeArgs().At(i), form))
		}
	}

	return name + open + strings.Join(args, ", ") + close
}

// shapeWitnessHomeName is the qualified name a home gives its witnesses for iface, before any suffix: `check.apiꓸObject`
// where check declares them for api's interface (shapeWitnessMintsInterface), `decl.Object` where the interface's own
// package does.
func (v *Visitor) shapeWitnessHomeName(iface *types.Named, home *types.Package, form shapeWitnessForm) string {
	if obj := iface.Origin().Obj(); obj.Pkg() == nil || obj.Pkg().Path() != home.Path() {
		return v.shapeWitnessPackageQualifier(home, form) + shapeWitnessElemName(obj, home)
	}

	qualifier, base := v.shapeWitnessForeignQualifier(iface, form)

	return qualifier + base
}

// shapeWitnessFamilyRef is an extra family's witness interface, instantiated at self (`check.apiꓸObjectΔshape<T>`): the
// constraint of an extra witness parameter.
func (v *Visitor) shapeWitnessFamilyRef(extra *shapeWitnessExtra, self string) string {
	args := []string{self}

	if extra.constraint.TypeArgs() != nil {
		for i := range extra.constraint.TypeArgs().Len() {
			args = append(args, v.getCSharpTypeName(extra.constraint.TypeArgs().At(i)))
		}
	}

	return fmt.Sprintf("%s%s<%s>", v.shapeWitnessHomeName(extra.constraint, extra.home, shapeWitnessCSharp), ShapeWitnessSuffix, strings.Join(args, ", "))
}

// shapeWitnessPackageQualifier is the qualifier a witness form gives a declaration of package pkg (`lib.`), read from
// how it spells a type of that package, so a witness is qualified exactly as the package's own types are in this file.
func (v *Visitor) shapeWitnessPackageQualifier(pkg *types.Package, form shapeWitnessForm) string {
	const probeName = "ᴛqualifier"

	probe := types.NewNamed(types.NewTypeName(token.NoPos, pkg, probeName, nil), types.NewStruct(nil, nil), nil)

	if form == shapeWitnessCSharp && v.pkg != nil && pkg.Path() != v.pkg.Path() && !slices.ContainsFunc(v.pkg.Imports(), func(imported *types.Package) bool { return imported.Path() == pkg.Path() }) {
		if qualifier := v.packageInfoQualifier(pkg); qualifier != "" && !ambiguousPackageQualifiers[qualifier] {
			shapeWitnessHomeUsings[qualifier] = convertImportPathToNamespace(pkg.Path(), PackageSuffix)
		}
	}

	return strings.TrimSuffix(v.shapeWitnessFormType(probe, form), probeName)
}

// shapeWitnessFormType is a type in a witness form's spelling (shapeWitnessForm).
func (v *Visitor) shapeWitnessFormType(t types.Type, form shapeWitnessForm) string {
	switch form {
	case shapeWitnessGoQualified:
		return v.getFullyQualifiedTypeName(t, false)
	case shapeWitnessGoAlias:
		return v.getAliasQualifiedTypeName(t, false)
	}

	return v.getCSharpTypeName(t)
}

// shapeWitnessForeignQualifier splits another package's interface, as a witness form spells it, into the qualifier its
// witnesses take and its own C# name: (`decl.`, `Object`).
func (v *Visitor) shapeWitnessForeignQualifier(iface *types.Named, form shapeWitnessForm) (string, string) {
	// The view of an alias (shapeWitnessAliasView): its package declares the witnesses under the alias's name, which is no type
	// of that package in C#. As a type it renders by the using directive this package writes for it (`libꓸMessager`).
	if obj := iface.Obj(); obj.IsAlias() {
		return v.shapeWitnessPackageQualifier(obj.Pkg(), form), shapeWitnessElemName(obj, obj.Pkg())
	}

	// The instantiation, not the origin: an origin renders its parameter list, whose constraint is spelled with an import
	// path (`Node[T example.com/lib.Object]`), and the cut below would answer the constraint's name.
	rendered := v.shapeWitnessFormType(iface, form)

	if i := strings.IndexAny(rendered, "<["); i >= 0 {
		rendered = rendered[:i]
	}

	if i := strings.LastIndex(rendered, "."); i >= 0 {
		return rendered[:i+1], rendered[i+1:]
	}

	return "", rendered
}

// shapeWitnessInstanceArgs is the witness arguments an instantiation of a selected carrier appends after its declared
// type arguments, or nil when origin is not one.
func (v *Visitor) shapeWitnessInstanceArgs(origin types.Object, typeArgs *types.TypeList, form shapeWitnessForm) []string {
	decl := shapeWitnessDeclFor(origin)

	if decl == nil || !decl.carrier || typeArgs == nil {
		return nil
	}

	scope := v.currentShapeWitnessScope()
	result := []string{}

	for _, i := range decl.indices() {
		if i >= typeArgs.Len() {
			continue
		}

		tp := decl.tps[i]
		name, reason := v.shapeWitnessArg(typeArgs.At(i), shapeWitnessInstantiatedConstraint(tp, typeArgs), scope, true, form, origin)

		if reason != "" {
			// The refusal pass refuses every such site before any file is written; reaching here is a converter defect,
			// so the emission names it rather than compiling a guess.
			v.showWarning("@shapeWitnessInstanceArgs - %s[%s] at %s: %s", origin.Name(), tp.Obj().Name(), typeArgs.At(i), reason)
			name = "ΔshapeWitnessUnresolved"
		}

		result = append(result, name)
	}

	// The EXTRA families' witnesses follow, in the declaration's order (shapeWitnessComputeFamilies), each the one its
	// home names for the argument, as its carrier there is named directly: `check.apiꓸNodeжapiꓸObjectΔshape`.
	for _, i := range decl.indices() {
		if i >= typeArgs.Len() {
			continue
		}

		for _, extra := range decl.extras[i] {
			name, reason := v.shapeWitnessArg(typeArgs.At(i), shapeWitnessSubstituted(extra.constraint, typeArgs), scope, true, form, extra.carrier)

			if reason != "" {
				v.showWarning("@shapeWitnessInstanceArgs - %s[%s] at %s, the witness of %s: %s", origin.Name(), decl.tps[i].Obj().Name(), typeArgs.At(i), extra.key, reason)
				name = "ΔshapeWitnessUnresolved"
			}

			result = append(result, name)
		}
	}

	return result
}

// shapeWitnessSealedEmbed reports whether arg is a struct without a name that embeds the constraint iface, or an interface that
// embeds it, where iface has an unexported method: `struct{ lib.Sealed }`. The dynamic witness does not bind that method. The
// struct's lift implements the interface that it embeds, so the witness that calls through the interface serves it.
func shapeWitnessSealedEmbed(arg types.Type, iface *types.Named, ifaceType *types.Interface) bool {
	st, ok := types.Unalias(arg).(*types.Struct)

	if !ok || !shapeWitnessUnboundMethod(ifaceType) {
		return false
	}

	for field := range st.Fields() {
		if embed, ok := types.Unalias(field.Type()).(*types.Named); ok && field.Embedded() && (types.Identical(embed, iface) || shapeWitnessEmbeds(embed, iface)) {
			return true
		}
	}

	return false
}

// shapeWitnessEmbeds reports whether interface outer embeds inner, directly or transitively.
func shapeWitnessEmbeds(outer, inner *types.Named) bool {
	it, ok := outer.Underlying().(*types.Interface)

	if !ok {
		return false
	}

	for i := range it.NumEmbeddeds() {
		embedded, ok := types.Unalias(it.EmbeddedType(i)).(*types.Named)

		if !ok {
			continue
		}

		if types.Identical(embedded, inner) || shapeWitnessEmbeds(embedded, inner) {
			return true
		}
	}

	return false
}

// shapeWitnessDeclFor is the selected declaration an object names: this package's, or another package's as that
// package's own conversion selects it (its C# arity and its erased positions are the same wherever it is named), or nil.
func shapeWitnessDeclFor(object types.Object) *shapeWitnessDecl {
	if object == nil {
		return nil
	}

	if fn, ok := object.(*types.Func); ok {
		object = fn.Origin()
	}

	if decl := shapeWitnessDecls[object]; decl != nil {
		return decl
	}

	if object.Pkg() != nil && currentLoadedPackage != nil && currentLoadedPackage.Types != nil && object.Pkg().Path() != currentLoadedPackage.Types.Path() {
		return shapeWitnessForeignSelected(object)
	}

	return nil
}

// ---- emission ----

// shapeWitnessMethods is an interface's method set split for its witness interface: the methods it declares itself
// (inherited from no same-package embedded witness), and the bases it inherits. A method that two of the bases have from
// interfaces of their own is declared again, since C# prefers neither (CS0121); redeclared names those.
func (v *Visitor) shapeWitnessMethods(named *types.Named) (own []*types.Func, bases []*types.Named, redeclared map[string]bool) {
	inherited := map[string]*types.Named{}
	redeclared = map[string]bool{}
	bases = v.shapeWitnessBases(named)

	for _, base := range bases {
		it := base.Underlying().(*types.Interface)

		for i := range it.NumMethods() {
			name := it.Method(i).Name()
			declaring := v.shapeWitnessDeclaring(base, name)

			if other := inherited[name]; other == nil {
				inherited[name] = declaring
			} else if !types.Identical(other, declaring) {
				redeclared[name] = true
			}
		}
	}

	for _, method := range v.shapeWitnessMethodSet(named) {
		if name := method.Name(); inherited[name] == nil || redeclared[name] {
			own = append(own, method)
		}
	}

	return own, bases, redeclared
}

// shapeWitnessBases is the interfaces that the witness interface of an interface inherits: the ones it embeds whose
// witness interfaces this package declares, its own and another package's (shapeWitnessMintsInterface), and that have
// methods. A forward to a narrower constraint counts on them (shapeWitnessSatisfies reads shapeWitnessEmbeds, which sees
// through every embedded interface), so one that this package declares no witness for gives the ones it embeds itself:
// net.Error gives error.
//
// In a -tests variant, production's witness interfaces inherit production's alone. One of the tests' own that embeds a
// production interface takes beside it the bases which that interface could not.
func (v *Visitor) shapeWitnessBases(named *types.Named) []*types.Named {
	bases := []*types.Named{}
	inProduction := shapeWitnessProductionInterfaces[named.Origin().Obj()]

	var collect func(iface *types.Named, testsOnly bool)

	collect = func(iface *types.Named, testsOnly bool) {
		it, ok := iface.Underlying().(*types.Interface)

		if !ok {
			return
		}

		for i := range it.NumEmbeddeds() {
			embedded, ok := types.Unalias(it.EmbeddedType(i)).(*types.Named)

			if !ok || !types.IsInterface(embedded) || slices.ContainsFunc(bases, func(base *types.Named) bool { return types.Identical(base, embedded) }) {
				continue
			}

			// One that has type terms alone (`type num interface{ ~int | ~float64 }`) gives a witness nothing.
			if embedded.Underlying().(*types.Interface).NumMethods() == 0 {
				continue
			}

			production := shapeWitnessProductionInterfaces[embedded.Origin().Obj()]
			pkg := embedded.Obj().Pkg()
			declared := pkg != nil && pkg.Path() == v.pkg.Path() || v.shapeWitnessMintsInterface(embedded)

			if !declared || inProduction && !production {
				collect(embedded, testsOnly)
				continue
			}

			if !testsOnly || !production {
				bases = append(bases, embedded)
			}

			if production && !inProduction {
				collect(embedded, true)
			}
		}
	}

	collect(named, false)

	return bases
}

// shapeWitnessDeclaring is the interface whose witness interface declares the named method for the witness interface of an
// interface that has it: the interface itself, or the one interface below it that all its bases have the method from.
func (v *Visitor) shapeWitnessDeclaring(named *types.Named, method string) *types.Named {
	var declaring *types.Named

	for _, base := range v.shapeWitnessBases(named) {
		it := base.Underlying().(*types.Interface)

		for i := range it.NumMethods() {
			if it.Method(i).Name() != method {
				continue
			}

			if below := v.shapeWitnessDeclaring(base, method); declaring == nil {
				declaring = below
			} else if !types.Identical(declaring, below) {
				return named
			}
		}
	}

	if declaring == nil {
		return named
	}

	return declaring
}

// shapeWitnessMethodSet is the methods the witnesses of interface I declare: its method set, less an unexported method of
// a package other than the one that declares the witnesses. An embedded foreign interface brings one (`TBRun[T]` embeds
// testing.TB, whose `private` closes it): no carrier of that package can call it, and a forwarder could not name it.
func (v *Visitor) shapeWitnessMethodSet(named *types.Named) []*types.Func {
	it, ok := named.Underlying().(*types.Interface)

	if !ok {
		return nil
	}

	home := named.Origin().Obj().Pkg()

	if v.shapeWitnessMintsInterface(named) {
		home = v.pkg
	}

	methods := []*types.Func{}

	for i := range it.NumMethods() {
		if method := it.Method(i); method.Exported() || method.Pkg() == nil || home == nil || method.Pkg().Path() == home.Path() {
			methods = append(methods, method)
		}
	}

	return methods
}

// shapeWitnessSignature renders a method's witness form: its result type, and the parameter list and forwarded
// argument list after `self`.
func (v *Visitor) shapeWitnessSignature(method *types.Func) (string, string, string) {
	sig := method.Signature()
	params := []string{}
	args := []string{}

	// An unnamed struct or interface in the signature of another package's method is that package's lift.
	if pkg := method.Pkg(); pkg != nil && pkg != v.pkg {
		saved := v.shapeWitnessAliasPackages
		v.shapeWitnessAliasPackages = append(slices.Clone(saved), pkg)

		defer func() { v.shapeWitnessAliasPackages = saved }()
	}

	for i := range sig.Params().Len() {
		param := sig.Params().At(i)
		name := param.Name()

		if name == "" || name == "_" || name == "self" {
			name = fmt.Sprintf("p%d", i)
		}

		name = getSanitizedIdentifier(name)

		// A variadic tail is go.variadic<T>, as on the method it forwards to, so a spread passes the caller's slice
		// through whole (Go's f(s...)): a Span tail re-packed it into a fresh array, and the callee's writes were lost.
		// The name is spelled in full: the witness declarations sit inside the package class, where a package type
		// could be named variadic, as one named Span hides System.Span.
		if i == sig.Params().Len()-1 && sig.Variadic() {
			if slice, ok := param.Type().(*types.Slice); ok {
				params = append(params, fmt.Sprintf("params global::go.variadic<%s> %s", v.shapeWitnessDeclType(slice.Elem()), name))
				args = append(args, name)
				continue
			}
		}

		params = append(params, fmt.Sprintf("%s %s", v.shapeWitnessDeclType(param.Type()), name))
		args = append(args, name)
	}

	return v.shapeWitnessResultType(sig), strings.Join(params, ", "), strings.Join(args, ", ")
}

// shapeWitnessDeclType is a type as package_info.cs spells it (finding 4): the witness declarations live there, where
// only `using go;` and the package's own `using static` are in scope, so a foreign type is named by its package class
// (`io_package.Reader`), never by a converted file's import alias. The same renderer the file's records already use.
//
// The declarations sit INSIDE the package's namespace, so a foreign package class is qualified by the rule the
// converted files' own import aliases take (rootQualifyIfAmbiguous): a relative `<segment>.<pkg>_package` whose first
// segment a nearer namespace also declares is rooted, as `using meta = go.WitnessForeignPointerHome.meta_package;` is
// in the same package. Unrooted, the namespace go.WitnessForeignPointerHome.nest.WitnessForeignPointerHome bound
// `WitnessForeignPointerHome.meta_package` inside itself (CS0234, P3's read of the foreign-pointer pair).
//
// A func or map type is rendered element by element here, at any depth (inShapeWitnessDecl): its Go text spells another
// package by its import name or path, and restic's `Load(fn func(rd io.Reader) error) error` was declared over
// `Func<io.Reader, error>` (CS0246).
func (v *Visitor) shapeWitnessDeclType(t types.Type) string {
	saved := v.inShapeWitnessDecl
	v.inShapeWitnessDecl = true
	v.shapeWitnessLiftOwners = nil
	rendered := convertToCSTypeName(v.getFullyQualifiedTypeName(t, false))
	v.inShapeWitnessDecl = saved

	// unsafe.Pointer is a basic type, so no path below names its package, and package_info.cs has no alias for it.
	rendered = replaceQualifierAtTokenStart(rendered, "@unsafe.", "unsafe_package.")

	for _, path := range append(shapeWitnessForeignPaths(t, v.pkg), v.shapeWitnessLiftOwners...) {
		namespace := convertImportPathToNamespace(path, PackageSuffix)

		if qualified := rootQualifyIfAmbiguous(namespace); qualified != namespace {
			rendered = replaceQualifierAtTokenStart(rendered, namespace+".", qualified+".")
		}
	}

	return rendered
}

// shapeWitnessAliasTarget spells the type that another package's alias stands for, where no `global using` here names the
// alias (isUnpublishedForeignAlias). An unnamed struct or interface in it is named by the lift the alias's package uses
// (shapeWitnessLift): this package does not import that one, so it has no lift of the type, and written out the type left
// its marker in package_info.cs (CS1056).
func (v *Visitor) shapeWitnessAliasTarget(t types.Type, isUnderlying bool) string {
	saved := v.shapeWitnessAliasPackages

	for next := t; ; {
		alias, ok := next.(*types.Alias)

		if !ok {
			break
		}

		if pkg := alias.Obj().Pkg(); pkg != nil {
			v.shapeWitnessAliasPackages = append(slices.Clone(v.shapeWitnessAliasPackages), pkg)
		}

		next = alias.Rhs()
	}

	defer func() { v.shapeWitnessAliasPackages = saved }()

	return v.getFullyQualifiedTypeName(types.Unalias(t), isUnderlying)
}

// shapeWitnessLift is the public lift that the innermost package of shapeWitnessAliasPackages, whose alias or method spells t, uses for the unnamed struct
// or interface t: one it declares, or one an exported alias of it names in a package it imports. "" for any other type,
// and where no package publishes a lift.
func (v *Visitor) shapeWitnessLift(t types.Type) string {
	switch x := t.(type) {
	case *types.Struct:
		if x.NumFields() == 0 {
			return ""
		}
	case *types.Interface:
		if x.Empty() {
			return ""
		}
	default:
		return ""
	}

	for _, pkg := range slices.Backward(v.shapeWitnessAliasPackages) {
		meta, ok := importPackageDirs[pkg.Path()]

		if !ok {
			continue
		}

		owner, name := pkg, ""

		if v.loadImportLiftRecords(pkg, meta) {
			name = declaredPublicCompositeLift(pkg, filepath.Clean(meta.Dir), t)
		}

		if name == "" {
			owner, name = v.liftNamedByAlias(pkg, t)
		}

		if name != "" {
			v.shapeWitnessLiftOwners = append(v.shapeWitnessLiftOwners, owner.Path())
			return importedLiftCodeName(owner, name)
		}
	}

	return ""
}

// declaredPublicCompositeLift is the public lift pkg declares for a struct or interface identical to t, or "".
func declaredPublicCompositeLift(pkg *types.Package, key string, t types.Type) string {
	switch x := t.(type) {
	case *types.Struct:
		name, _ := declaredPublicLift(pkg, key, x)
		return name
	case *types.Interface:
		for _, identical := range packageIdenticalInterfaces(pkg, x) {
			packageLock.Lock()
			name := importedDynamicTypeNames[key][identical.String()]
			public := name != "" && importedPublicLiftNames[key][name]
			packageLock.Unlock()

			if public {
				return name
			}
		}
	}

	return ""
}

// liftNamedByAlias returns the lift that the record of an exported alias of pkg, identical to t, names in a package pkg
// imports, and that package: the lift pkg's own code reuses. pkg is no direct import of this package, so its alias
// records are read here and not kept.
func (v *Visitor) liftNamedByAlias(pkg *types.Package, t types.Type) (*types.Package, string) {
	info, ok := getImportPackageInfo([]string{pkg.Path()}, v.options)[pkg.Path()]

	if !ok || info.Err != nil {
		return nil, ""
	}

	lines, ok := importPackageInfoLines(info, v.options)

	if !ok {
		return nil, ""
	}

	records, err := parseExportedTypeAliasLines(lines)

	if err != nil {
		return nil, ""
	}

	for _, record := range records {
		obj, ok := pkg.Scope().Lookup(record[0]).(*types.TypeName)

		if !ok || !obj.IsAlias() || !types.Identical(types.Unalias(obj.Type()), t) {
			continue
		}

		if owner, name := liftDeclaringPackage(pkg, record[1]); owner != nil {
			return owner, name
		}
	}

	return nil, ""
}

// shapeWitnessForeignPaths are the import paths, in first-met order, of the packages other than pkg that declare a
// named type t spells.
func shapeWitnessForeignPaths(t types.Type, pkg *types.Package) []string {
	var paths []string
	seen := map[types.Type]bool{}

	var walk func(t types.Type)

	walk = func(t types.Type) {
		if t == nil || seen[t] {
			return
		}

		seen[t] = true

		switch x := types.Unalias(t).(type) {
		case *types.Named:
			if obj := x.Obj(); obj.Pkg() != nil && obj.Pkg().Path() != pkg.Path() && !slices.Contains(paths, obj.Pkg().Path()) {
				paths = append(paths, obj.Pkg().Path())
			}

			if args := x.TypeArgs(); args != nil {
				for i := range args.Len() {
					walk(args.At(i))
				}
			}
		case *types.Pointer:
			walk(x.Elem())
		case *types.Slice:
			walk(x.Elem())
		case *types.Array:
			walk(x.Elem())
		case *types.Chan:
			walk(x.Elem())
		case *types.Map:
			walk(x.Key())
			walk(x.Elem())
		case *types.Signature:
			for i := range x.Params().Len() {
				walk(x.Params().At(i).Type())
			}

			for i := range x.Results().Len() {
				walk(x.Results().At(i).Type())
			}
		}
	}

	walk(t)

	return paths
}

// replaceQualifierAtTokenStart replaces each occurrence of qualifier in text that begins a name: at the start, or after
// a character no C# name or qualifier continues with.
func replaceQualifierAtTokenStart(text, qualifier, replacement string) string {
	var out strings.Builder

	for {
		index := strings.Index(text, qualifier)

		if index == -1 {
			out.WriteString(text)
			return out.String()
		}

		before, _ := utf8.DecodeLastRuneInString(text[:index])

		if index > 0 && (before == '.' || before == ':' || before == '_' || before == '@' || unicode.IsLetter(before) || unicode.IsDigit(before)) {
			out.WriteString(text[:index+len(qualifier)])
		} else {
			out.WriteString(text[:index])
			out.WriteString(replacement)
		}

		text = text[index+len(qualifier):]
	}
}

// shapeWitnessResultType is a method's C# result type in package_info.cs's spelling: void, one type, or a tuple.
func (v *Visitor) shapeWitnessResultType(sig *types.Signature) string {
	results := sig.Results()

	switch results.Len() {
	case 0:
		return "void"
	case 1:
		return v.shapeWitnessDeclType(results.At(0).Type())
	}

	parts := make([]string, results.Len())

	for i := range parts {
		parts[i] = v.shapeWitnessDeclType(results.At(i).Type())
	}

	return "(" + strings.Join(parts, ", ") + ")"
}

// shapeWitnessInterfaceRefDecl is shapeWitnessInterfaceRef in package_info.cs's spelling, for the declarations there.
func (v *Visitor) shapeWitnessInterfaceRefDecl(iface *types.Named, self string) string {
	args := []string{self}

	if iface.TypeArgs() != nil {
		for i := range iface.TypeArgs().Len() {
			args = append(args, v.shapeWitnessDeclType(iface.TypeArgs().At(i)))
		}
	}

	base := v.shapeWitnessBaseName(iface)

	// Another package's witness interface is named as its interface is, by its package class.
	if obj := iface.Origin().Obj(); obj.Pkg() != nil && obj.Pkg().Path() != v.pkg.Path() && !v.shapeWitnessMintsInterface(iface) {
		if obj.IsAlias() {
			// The view of an alias is no C# type of that package, but its witnesses have the alias's name there.
			base = globalQualifyForcingTarget(convertImportPathToNamespace(obj.Pkg().Path(), PackageSuffix)) + "." + shapeWitnessElemName(obj, obj.Pkg())
		} else {
			base, _, _ = strings.Cut(v.shapeWitnessDeclType(iface), "<")
		}
	}

	return fmt.Sprintf("%s%s<%s>", base, ShapeWitnessSuffix, strings.Join(args, ", "))
}

// shapeWitnessInterfaceDecl is the witness interface and the generic witness of interface I, one line each:
//
//	public interface ScriptΔshape<T> { static abstract @string Text(T self); }
//	public readonly partial struct ScriptΔshapeOf<T> : ScriptΔshape<T> where T : Script { public static @string Text(T self) => self.Text(); }
//
// Both witnesses are `partial`, as every type converted code declares (DiagnosticCodes.md, GO2CS0021): in a build with
// twins, go2cs-gen writes a member's twin into its type reopened as `partial`, and a witness member that forwards to a
// method that parks was refused a twin and stopped the build (PointerMethodConstraint's LabelжFromStrings_PTΔshape.Set,
// whose Label.Set calls strings.ToUpper; H's --mn run at master 826f66143c). The twin is unreached today: callers reach a
// witness only through a constrained call to a static interface member, which gets no twin slot, from a generic method,
// which gets no twin (E1). The lift of E1 is what would await it.
func (v *Visitor) shapeWitnessInterfaceDecl(named *types.Named) (string, string) {
	access := shapeWitnessAccess(named.Obj())
	base := v.shapeWitnessBaseName(named)
	selfName := "T"
	typeParams := []string{}

	if named.TypeParams() != nil {
		for i := range named.TypeParams().Len() {
			typeParams = append(typeParams, getSanitizedIdentifier(named.TypeParams().At(i).Obj().Name()))
		}
	}

	for _, name := range typeParams {
		if name == selfName {
			selfName = "TΔself"
		}
	}

	allParams := append([]string{selfName}, typeParams...)
	paramList := strings.Join(allParams, ", ")
	constraintRef := base

	if len(typeParams) > 0 {
		constraintRef = fmt.Sprintf("%s<%s>", base, strings.Join(typeParams, ", "))
	}

	// A witness interface declared for another package's interface constrains its generic witness by that interface, over
	// the witness's own type parameters when the interface is generic. The base name is this package's, and names no type.
	if v.shapeWitnessMintsInterface(named) {
		constraintRef = v.shapeWitnessDeclType(overOwnTypeParams(named))
	}

	if constraintInterfaceTakesImplementer(named) {
		constraintRef += "<" + selfName + ">"
	}

	own, bases, redeclared := v.shapeWitnessMethods(named)
	inherits := ""

	if len(bases) > 0 {
		refs := make([]string, len(bases))

		for i, embedded := range bases {
			refs[i] = v.shapeWitnessInterfaceRefDecl(embedded, selfName)
			v.recordShapeWitnessInterface(embedded)
		}

		inherits = " : " + strings.Join(refs, ", ")
	}

	abstracts := []string{}

	for _, method := range own {
		resultType, params, _ := v.shapeWitnessSignature(method)
		hides := ""

		if redeclared[method.Name()] {
			hides = "new "
		}

		abstracts = append(abstracts, fmt.Sprintf("%sstatic abstract %s %s(%s);", hides, resultType, getSanitizedFunctionName(method.Name()), shapeWitnessParams(selfName, params)))
	}

	forwarders := []string{}

	for _, method := range v.shapeWitnessMethodSet(named) {
		resultType, params, args := v.shapeWitnessSignature(method)
		forwarders = append(forwarders, fmt.Sprintf("public static %s %s(%s) => self.%s(%s);", resultType, getSanitizedFunctionName(method.Name()), shapeWitnessParams(selfName, params),
			getSanitizedFunctionName(method.Name()), args))
	}

	// The generic witness names I itself in its clause, so it carries I's own type-parameter clauses too (`wrap[T Value]`
	// needs `where T : Value` beside `where TΔself : wrap<T>`). The witness interface names nothing that needs them, so it
	// stays unconstrained and a selected declaration can name it with whatever clauses its own parameters keep.
	interfaceClauses := ""

	if len(typeParams) > 0 {
		interfaceClauses = v.shapeWitnessInterfaceClauses(named)
	}

	witnessInterface := fmt.Sprintf("%s interface %s%s<%s>%s { %s }", access, base, ShapeWitnessSuffix, paramList, inherits, strings.Join(abstracts, " "))
	genericWitness := fmt.Sprintf("%s readonly partial struct %s%s<%s> : %s%s<%s> where %s : %s%s { %s }", access, base, ShapeWitnessGenericSuffix, paramList,
		base, ShapeWitnessSuffix, paramList, selfName, constraintRef, interfaceClauses, strings.Join(forwarders, " "))

	shadowed := typeParamsNamedLikeMethods("<"+paramList+">", named)

	return renameTypeParams(witnessInterface, shadowed), renameTypeParams(genericWitness, shadowed)
}

// shapeWitnessDynDecl is the DYNAMIC witness of interface I, one line in package_info.cs, declared where I's witness
// interface is (COORD's ruling on the A/B design): it serves any T whose methods only its generated method set can
// reach, for an importer whose pair no assembly can name (`decl.ObjectΔshapeDyn<ж<elem.Cfg>>`).
//
//	public readonly partial struct ObjectΔshapeDyn<T> : ObjectΔshape<T> { static global::System.Func<T, ж<@string>> ᴛGetName; public static ж<@string> GetName(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛGetName, typeof(T), "GetName")(self); }
//
// Each member binds T's method once, at its first call, from T's generated method set (go2cs-gen's IGoMethodSet, read
// through T's zero value as reflect reads it), into a static slot per T, so only a program that calls one compiles its
// arm. A T with no such method panics there as a Go runtime error. The delegate is the type go2cs-gen's arm has
// (MethodSet.DelegateType): the receiver first, then the parameters, a variadic tail on golib's ꓸꓸꓸ family.
func (v *Visitor) shapeWitnessDynDecl(named *types.Named) string {
	access := shapeWitnessAccess(named.Obj())
	base := v.shapeWitnessBaseName(named)
	selfName := "T"
	typeParams := []string{}

	if named.TypeParams() != nil {
		for i := range named.TypeParams().Len() {
			typeParams = append(typeParams, getSanitizedIdentifier(named.TypeParams().At(i).Obj().Name()))
		}
	}

	for _, name := range typeParams {
		if name == selfName {
			selfName = "TΔself"
		}
	}

	paramList := strings.Join(append([]string{selfName}, typeParams...), ", ")
	members := []string{}
	clauses := ""

	// A generated method set holds no unexported method, so the witness of a constraint that has one calls every method
	// through the constraint itself.
	unbound := shapeWitnessUnboundMethod(named.Underlying().(*types.Interface))

	if unbound {
		clauses = v.shapeWitnessInterfaceClauses(named)
	}

	for _, method := range v.shapeWitnessMethodSet(named) {
		name := getSanitizedFunctionName(method.Name())

		if unbound {
			resultType, params, args := v.shapeWitnessSignature(method)
			constraint := v.shapeWitnessDeclType(overOwnTypeParams(named))

			if constraintInterfaceTakesImplementer(named) {
				constraint += "<" + selfName + ">"
			}

			members = append(members, fmt.Sprintf("public static %s %s(%s) => global::go.golib.GoShapeWitness.As<%s, %s>(self).%s(%s);",
				resultType, name, shapeWitnessParams(selfName, params), selfName, constraint, name, args))

			continue
		}

		slot := "ᴛ" + strings.TrimPrefix(name, "@")
		resultType, params, args := v.shapeWitnessSignature(method)
		callArgs := "self"

		if args != "" {
			callArgs += ", " + args
		}

		members = append(members, fmt.Sprintf("static %s %s; public static %s %s(%s) => global::go.golib.GoShapeWitness.Bind(ref %s, typeof(%s), \"%s\")(%s);",
			v.shapeWitnessDelegateType(selfName, method.Signature(), resultType), slot, resultType, name, shapeWitnessParams(selfName, params), slot, selfName, name, callArgs))
	}

	dynamicWitness := fmt.Sprintf("%s readonly partial struct %s%s<%s> : %s%s<%s>%s { %s }", access, base, ShapeWitnessDynSuffix, paramList, base, ShapeWitnessSuffix, paramList, clauses,
		strings.Join(members, " "))

	return renameTypeParams(dynamicWitness, typeParamsNamedLikeMethods("<"+paramList+">", named))
}

// shapeWitnessDelegateType is the delegate type of a method's unbound arm in go2cs-gen's generated method set
// (MethodSet.DelegateType): the BCL Func/Action through 16 parameters, golib's ladder past them, and golib's ꓸꓸꓸ family
// for a variadic tail. self is the receiver's type.
func (v *Visitor) shapeWitnessDelegateType(self string, sig *types.Signature, resultType string) string {
	parameters := []string{self}
	variadic := ""

	for i := range sig.Params().Len() {
		t := sig.Params().At(i).Type()

		if i == sig.Params().Len()-1 && sig.Variadic() {
			if slice, ok := t.(*types.Slice); ok {
				variadic = v.shapeWitnessDeclType(slice.Elem())
				continue
			}
		}

		parameters = append(parameters, v.shapeWitnessDeclType(t))
	}

	action := resultType == "void"
	arguments := append([]string{}, parameters...)

	if variadic != "" {
		arguments = append(arguments, variadic)
	}

	if !action {
		arguments = append(arguments, resultType)
	}

	family := "Func"

	if action {
		family = "Action"
	}

	switch {
	case variadic != "":
		return fmt.Sprintf("global::go.%sꓸꓸꓸ<%s>", family, strings.Join(arguments, ", "))
	case len(parameters) <= 16:
		return fmt.Sprintf("global::System.%s<%s>", family, strings.Join(arguments, ", "))
	}

	return fmt.Sprintf("global::go.%s<%s>", family, strings.Join(arguments, ", "))
}

// shapeWitnessPublishes reports whether this package publishes interface I's witnesses to its importers, with a dynamic
// witness beside them: the rule shapeWitnessPublishedInterfaces states, read from this package's own selection.
func (v *Visitor) shapeWitnessPublishes(origin *types.Named) bool {
	if v.pkg == nil || v.pkg.Name() == "main" {
		return false
	}

	return shapeWitnessPublishedInterfaces(v.pkg, shapeWitnessDecls, shapeWitnessAliased)[origin.Obj()]
}

// recordShapeWitnessInterface records a selected constraint's witness interface and generic witness for package_info.cs
// (outside any converted source, so go2cs-gen never reads them as Go types), and, the first time, makes the nominal
// record declaration-driven for it: every named type of the package whose value method set implements the interface
// gets GoImplement<E, I>, cast or no cast, so IΔshapeOf<E> binds (DESIGN 8.1).
func (v *Visitor) recordShapeWitnessInterface(named *types.Named) {
	defer v.leaveUsingAliasTarget()()

	origin := named.Origin()

	// Another package's interface has its witnesses declared there (shapeWitnessPublishedInterfaces), unless this
	// package declares them for it (shapeWitnessMintsInterface).
	if v.pkg == nil || (origin.Obj().Pkg() == nil || origin.Obj().Pkg().Path() != v.pkg.Path()) && !v.shapeWitnessMintsInterface(origin) {
		return
	}

	base := v.shapeWitnessBaseName(origin)
	key := base + ShapeWitnessSuffix

	if _, recorded := shapeWitnessPairs[key]; recorded {
		return
	}

	// A -tests variant references production's declarations of the interface and its witnesses; its own files' types
	// still take their records (recordShapeWitnessImplementations, which skips production's types there).
	if shapeWitnessProductionInterfaces[origin.Obj()] {
		if !shapeWitnessVariantRecorded[origin.Obj()] {
			shapeWitnessVariantRecorded[origin.Obj()] = true
			v.recordShapeWitnessImplementations(origin)
		}

		return
	}

	witnessInterface, genericWitness := v.shapeWitnessInterfaceDecl(origin)
	shapeWitnessPairs[key] = witnessInterface

	if v.shapeWitnessPublishes(origin) {
		shapeWitnessPairs[base+ShapeWitnessDynSuffix] = v.shapeWitnessDynDecl(origin)
	}

	if shapeWitnessNominal(origin) {
		shapeWitnessPairs[base+ShapeWitnessGenericSuffix] = genericWitness
		v.recordShapeWitnessImplementations(origin)
	}
}

// recordShapeWitnessDynamic records the dynamic witness of an interface whose witnesses this package keeps to itself,
// where one of its own instantiations names it.
func (v *Visitor) recordShapeWitnessDynamic(named *types.Named) {
	defer v.leaveUsingAliasTarget()()

	origin := named.Origin()

	if shapeWitnessProductionInterfaces[origin.Obj()] && v.shapeWitnessPublishes(origin) {
		return
	}

	if name := v.shapeWitnessBaseName(origin) + ShapeWitnessDynSuffix; shapeWitnessPairs[name] == "" {
		shapeWitnessPairs[name] = v.shapeWitnessDynDecl(origin)
	}
}

func shapeWitnessParams(selfType string, params string) string {
	if params == "" {
		return selfType + " self"
	}

	return selfType + " self, " + params
}

// shapeWitnessPairDecl is one per-pair witness, one line in package_info.cs's <ShapeWitnesses> section (the line is its
// identity, so a merging write unions the sections exactly as it does every other):
//
//	public readonly partial struct SourceFileжScriptΔshape : ScriptΔshape<ж<SourceFile>> { public static @string Text(ж<SourceFile> self) => self.Text(); }
//
// `partial` for the reason shapeWitnessInterfaceDecl gives.
//
// A pair whose element is generic is generic over the element's C# parameters, with the element's own clauses:
//
//	internal readonly partial struct boxжrow_TΔshape<T> : row_TΔshape<ж<box<T>>> { public static nint Len(ж<box<T>> self) => self.Len(); }
func (v *Visitor) shapeWitnessPairDecl(pair shapeWitnessPair) string {
	defer v.leaveUsingAliasTarget()()

	access := "internal"

	if shapeWitnessAccess(pair.elem.(*types.Named).Obj()) == "public" && shapeWitnessAccess(pair.iface.Origin().Obj()) == "public" {
		access = "public"
	}

	self := v.shapeWitnessDeclType(pair.elem)

	if pair.pointer {
		self = fmt.Sprintf("%s<%s>", PointerPrefix, self)
	}

	members := []string{}

	// The forwarders' hosts: the element's own package, which declares its methods and the promotions go2cs-gen writes,
	// and the package declaring each method a promotion reaches.
	elemObj := pair.elem.(*types.Named).Obj()
	recordShapeWitnessMethodNamespace(elemObj.Pkg())

	var receiver types.Type = pair.elem

	if pair.pointer {
		receiver = types.NewPointer(pair.elem)
	}

	adapted := ""

	for _, method := range v.shapeWitnessMethodSet(pair.iface) {
		resultType, params, args := v.shapeWitnessSignature(method)
		// The implementing method's own spelling, which a func type's method may not share with the interface's.
		forwardName := getSanitizedFunctionName(method.Name())

		// Another package's unexported method is internal to its assembly: the call goes through the conversion to the
		// constraint, whose adapter reaches it.
		if !method.Exported() && method.Pkg() != v.pkg {
			if adapted == "" {
				v.recordShapeWitnessPromotions(pair.elem.(*types.Named), pair.iface)
				adapted = rootAdapterMarkers(v.convertToInterfaceType(pair.iface, receiver, "self"), elemObj.Pkg())
			}

			members = append(members, fmt.Sprintf("public static %s %s(%s) => ((%s)%s).%s(%s);", resultType, forwardName, shapeWitnessParams(self, params), v.shapeWitnessDeclType(pair.iface), adapted, forwardName, args))

			continue
		}

		target := "self"

		if found, index, _ := types.LookupFieldOrMethod(receiver, true, elemObj.Pkg(), method.Name()); found != nil {
			recordShapeWitnessMethodNamespace(found.Pkg())

			if implementation, isMethod := found.(*types.Func); isMethod {
				forwardName = getMethodName(implementation, method.Name())
				target = shapeWitnessNilCheckedTarget(v.shapeWitnessPromotionTarget(pair, implementation, index), pair, implementation, index)

				// `self.Value()` on a pointer to a func type calls the func (getMethodName), so a method Value declared
				// on the func type itself, which keeps its name, is called on the func.
				if pair.pointer && forwardName == "Value" && isFuncTypeMethod(implementation) {
					target = "(~" + target + ")"
				}
			}
		}

		members = append(members, fmt.Sprintf("public static %s %s(%s) => %s.%s(%s);", resultType, getSanitizedFunctionName(method.Name()), shapeWitnessParams(self, params), target, forwardName, args))
	}

	params, clauses := v.shapeWitnessPairParams(pair.elem.(*types.Named), pair.open...)
	witness := v.shapeWitnessInterfaceRefDecl(pair.iface, self)

	if pair.home != nil {
		_, args, _ := strings.Cut(witness, ShapeWitnessSuffix)
		namespace := globalQualifyForcingTarget(convertImportPathToNamespace(pair.home.Path(), PackageSuffix))
		witness = namespace + "." + shapeWitnessElemName(pair.iface.Origin().Obj(), pair.home) + ShapeWitnessSuffix + args
	}

	decl := fmt.Sprintf("%s readonly partial struct %s%s : %s%s { %s }", access, pair.name, params, witness, clauses, strings.Join(members, " "))
	decl = renameTypeParams(decl, typeParamsNamedLikeMethods(params, pair.iface))

	// Another package's E is named from the global root wherever the pair spells it (COORD's ruling on P3's read):
	// shapeWitnessDeclType already roots an ambiguous qualifier, and the pair's own element takes global:: always.
	if obj := pair.elem.(*types.Named).Obj(); obj.Pkg() != nil && obj.Pkg().Path() != v.pkg.Path() {
		namespace := convertImportPathToNamespace(obj.Pkg().Path(), PackageSuffix)
		rooted := globalQualifyForcingTarget(namespace) + "."
		decl = replaceQualifierAtTokenStart(decl, RootNamespace+"."+namespace+".", rooted)
		decl = replaceQualifierAtTokenStart(decl, namespace+".", rooted)
	}

	return decl
}

// shapeWitnessPromotionTarget is what a pair witness calls an element's method on: the element, `self`, or for a method
// Go promotes from an INTERFACE that the element embeds, at any depth, the field that holds the interface, since neither the
// element nor its pointer has such a method in C# (`self.Value.Namer` for `type item struct{ Namer }`). index is go/types'
// path to the method. The walk stops above a field this package cannot name: the struct there has the method as a member.
func (v *Visitor) shapeWitnessPromotionTarget(pair shapeWitnessPair, method *types.Func, index []int) string {
	if len(index) < 2 || !types.IsInterface(method.Signature().Recv().Type()) {
		return "self"
	}

	path := embedPathFields(pair.elem, index[:len(index)-1])

	target := "self"

	if pair.pointer {
		target += ".Value"
	}

	if access := embedPathAccess(v.pathBeforeHiddenEmbed(path), pair.elem, v.shapeWitnessDeclType(pair.elem)); access != "" {
		target += "." + access
	}

	return target
}

// shapeWitnessPairArgs are the type arguments a use of a generic element's pair witness takes, the element's own at that
// use, and "" for any other element. A function-local type takes the enclosing function's parameters it lifts over. open are
// the constraint's own arguments for the pair's open parameters.
func (v *Visitor) shapeWitnessPairArgs(elem *types.Named, form shapeWitnessForm, open ...types.Type) string {
	args := []string{}

	for _, arg := range typeListTypes(elem.TypeArgs()) {
		args = append(args, v.shapeWitnessFormType(arg, form))
	}

	if len(args) == 0 {
		for _, param := range v.localTypeArgs(elem) {
			args = append(args, v.shapeWitnessFormType(param, form))
		}
	}

	for _, arg := range open {
		args = append(args, v.shapeWitnessFormType(arg, form))
	}

	if len(args) == 0 {
		return ""
	}

	if form != shapeWitnessCSharp {
		return "[" + strings.Join(args, ", ") + "]"
	}

	return "<" + strings.Join(args, ", ") + ">"
}

// shapeWitnessClauseComment matches the Go constraint a `where` clause keeps as a comment.
var shapeWitnessClauseComment = regexp.MustCompile(`/\*.*?\*/ ?`)

// shapeWitnessPairParams are a generic element's C# type parameters and their clauses as its pair witness declares them,
// on the one line a declaration takes in package_info.cs. A clause naming another package's constraint is spelled there
// by its package class, no import alias being in scope. open are the pair's own parameters behind them.
func (v *Visitor) shapeWitnessPairParams(elem *types.Named, open ...*types.TypeParam) (string, string) {
	elem = elem.Origin()

	if len(open) > 0 {
		params, clauses := v.shapeWitnessPairParams(elem)
		names := []string{}

		if params != "" {
			names = append(names, strings.TrimSuffix(strings.TrimPrefix(params, "<"), ">"))
		}

		for _, tp := range open {
			names = append(names, getSanitizedIdentifier(tp.Obj().Name()))
		}

		return "<" + strings.Join(names, ", ") + ">", clauses
	}

	if elem.TypeParams().Len() == 0 {
		return liftedTypeParamList(capturedTypeParamNames(v.localTypeArgs(elem))), ""
	}

	params, clauses := v.getGenericDefinition(elem)
	clauses = shapeWitnessClauseComment.ReplaceAllString(strings.Join(strings.Fields(clauses), " "), "")

	for i := range elem.TypeParams().Len() {
		constraint, ok := types.Unalias(elem.TypeParams().At(i).Constraint()).(*types.Named)

		if !ok || constraint.Obj().Pkg() == nil || constraint.Obj().Pkg() == v.pkg {
			continue
		}

		if aliased := convertToCSTypeName(v.getAliasQualifiedTypeName(constraint, false)); aliased != "" {
			clauses = replaceQualifierAtTokenStart(clauses, aliased, v.shapeWitnessDeclType(constraint))
		}
	}

	if clauses != "" {
		clauses = " " + clauses
	}

	return params, clauses
}

// ShapeWitnessViaInfix joins a bridge witness's two interfaces: `SetterΔshapeViaSetGetter` serves Setter's witness
// interface by forwarding to a SetGetter witness (shapeWitnessViaArg).
const ShapeWitnessViaInfix = "Via"

// shapeWitnessViaArg forwards the enclosing declaration's witness `name`, for its constraint `enclosing`, where a callee
// requires a witness for `iface`: a different interface that `enclosing` neither is nor embeds, but whose every method
// `enclosing` has with an identical signature. Go accepts the forward because PT's own constraint satisfies the
// callee's; C# checks the witness interface nominally, so the site passes a BRIDGE, a static witness of the callee's
// interface that forwards each method to the enclosing witness:
//
//	internal readonly partial struct SetterΔshapeViaSetGetter<TΔself, T, W> : SetterΔshape<TΔself, T> where W : struct, SetGetterΔshape<TΔself, T> { public static void Set(TΔself self, @string s) => W.Set(self, s); }
//
// and the call reads `setOne<T, SetterΔshapeViaSetGetter<ж<T>, T, PTΔSetGetter>>(…)`. Two inline constraints spelled the
// same are one Go type and two C# lifts, so they take a bridge too. The bridge is generic over the callee interface's
// own type parameters, so one declaration serves every site forwarding between the two interfaces with the same
// arrangement of type arguments; each of the enclosing interface's type arguments must be one of the callee's, and the
// method signatures are compared at the bridge's own parameters, so the bridge compiles for every instantiation. Both
// interfaces must be this package's own. ok is false where any of that fails, and the site is refused as before.
func (v *Visitor) shapeWitnessViaArg(x *types.TypeParam, enclosing, iface *types.Named, name string, render bool, form shapeWitnessForm) (string, bool) {
	if v.pkg == nil {
		return "", false
	}

	plan, ok := shapeWitnessBridge(enclosing, iface, v.pkg)

	if !ok {
		return "", false
	}

	if !render {
		return ShapeWitnessViaInfix, true
	}

	bridge := v.shapeWitnessBaseName(plan.callee) + ShapeWitnessSuffix + ShapeWitnessViaInfix + removeLeadingSanitizationMarker(v.shapeWitnessBaseName(plan.caller))

	// Another arrangement of the same two interfaces' type arguments is another bridge.
	if !plan.identity {
		for _, position := range plan.positions {
			bridge += fmt.Sprintf("Δ%d", position)
		}
	}

	v.recordShapeWitnessInterface(plan.callee)
	v.recordShapeWitnessInterface(plan.caller)

	if _, recorded := shapeWitnessPairs[bridge]; !recorded && !v.shapeWitnessProductionDeclares(bridge, plan.callee.Obj(), plan.caller.Obj()) {
		shapeWitnessPairs[bridge] = v.shapeWitnessViaDecl(bridge, plan.callee, plan.caller)
	}

	open, close := "<", ">"

	if form != shapeWitnessCSharp {
		open, close = "[", "]"
	}

	args := []string{v.shapeWitnessFormType(x, form)}

	for _, arg := range typeListTypes(iface.TypeArgs()) {
		args = append(args, v.shapeWitnessFormType(arg, form))
	}

	args = append(args, name)

	return bridge + open + strings.Join(args, ", ") + close, true
}

// shapeWitnessBridgePlan is a bridge witness's shape (shapeWitnessViaArg): the callee's and the enclosing interface at the
// bridge's own type parameters (the callee interface's), and where each enclosing type argument sits among them.
type shapeWitnessBridgePlan struct {
	callee, caller *types.Named
	positions      []int
	identity       bool
}

// shapeWitnessBridge reports whether a witness for enclosing, an interface of pkg, can serve as one for iface, another
// interface of pkg, through a bridge: both name the same pointer, each of enclosing's type arguments is one of iface's,
// and enclosing has each of iface's methods with an identical signature at the bridge's own parameters.
func shapeWitnessBridge(enclosing, iface *types.Named, pkg *types.Package) (shapeWitnessBridgePlan, bool) {
	callee, caller := iface.Origin(), enclosing.Origin()

	for _, origin := range []*types.Named{callee, caller} {
		if obj := origin.Obj(); obj.Pkg() == nil || obj.Pkg().Path() != pkg.Path() {
			return shapeWitnessBridgePlan{}, false
		}
	}

	calleeType, _ := iface.Underlying().(*types.Interface)
	callerType, _ := enclosing.Underlying().(*types.Interface)

	if calleeType == nil || callerType == nil {
		return shapeWitnessBridgePlan{}, false
	}

	// The witness's self is the erased PT, the pointer both constraints name. This comparison is defensive: no Go
	// reaches it, since a forward to a constraint without the pointer term is refused before a bridge is sought.
	calleeTerm, calleeHasTerm := interfacePointerTermBesideMethods(calleeType, 0)
	callerTerm, callerHasTerm := interfacePointerTermBesideMethods(callerType, 0)

	if calleeHasTerm != callerHasTerm || (calleeHasTerm && !types.Identical(calleeTerm, callerTerm)) {
		return shapeWitnessBridgePlan{}, false
	}

	calleeArgs := typeListTypes(iface.TypeArgs())
	callerArgs := typeListTypes(enclosing.TypeArgs())
	params := callee.TypeParams()

	if params.Len() != len(calleeArgs) || caller.TypeParams().Len() != len(callerArgs) {
		return shapeWitnessBridgePlan{}, false
	}

	// Each of the enclosing interface's type arguments, as one of the callee interface's own parameters.
	own := make([]types.Type, params.Len())

	for i := range params.Len() {
		own[i] = params.At(i)
	}

	mapped := make([]types.Type, len(callerArgs))
	positions := make([]int, len(callerArgs))
	identity := len(callerArgs) == len(calleeArgs)

	for j, arg := range callerArgs {
		positions[j] = -1

		for i, calleeArg := range calleeArgs {
			if types.Identical(calleeArg, arg) {
				positions[j] = i
				break
			}
		}

		if positions[j] < 0 {
			return shapeWitnessBridgePlan{}, false
		}

		mapped[j] = own[positions[j]]
		identity = identity && positions[j] == j
	}

	calleeAt, callerAt := callee, caller

	if len(own) > 0 {
		instance, err := types.Instantiate(nil, callee, own, false)

		if calleeAt, _ = instance.(*types.Named); err != nil || calleeAt == nil {
			return shapeWitnessBridgePlan{}, false
		}
	}

	if len(mapped) > 0 {
		instance, err := types.Instantiate(nil, caller, mapped, false)

		if callerAt, _ = instance.(*types.Named); err != nil || callerAt == nil {
			return shapeWitnessBridgePlan{}, false
		}
	}

	calleeMethods, _ := calleeAt.Underlying().(*types.Interface)
	callerMethods, _ := callerAt.Underlying().(*types.Interface)

	if calleeMethods == nil || callerMethods == nil {
		return shapeWitnessBridgePlan{}, false
	}

	for i := range calleeMethods.NumMethods() {
		method := calleeMethods.Method(i)
		found := false

		for k := range callerMethods.NumMethods() {
			if other := callerMethods.Method(k); other.Name() == method.Name() {
				found = types.Identical(method.Type(), other.Type())
				break
			}
		}

		if !found {
			return shapeWitnessBridgePlan{}, false
		}
	}
	return shapeWitnessBridgePlan{callee: calleeAt, caller: callerAt, positions: positions, identity: identity}, true
}

// shapeWitnessViaDecl is a bridge witness (shapeWitnessViaArg), one line in package_info.cs: callee's witness interface
// at the bridge's own parameters, each method forwarded to W, a witness of caller's.
func (v *Visitor) shapeWitnessViaDecl(name string, callee, caller *types.Named) string {
	access := "internal"

	if shapeWitnessAccess(callee.Origin().Obj()) == "public" && shapeWitnessAccess(caller.Origin().Obj()) == "public" {
		access = "public"
	}

	params := []string{}

	for _, arg := range typeListTypes(callee.TypeArgs()) {
		params = append(params, v.shapeWitnessDeclType(arg))
	}

	// The names the bridge adds are free to choose, so they avoid its members as well as its parameters.
	unused := func(candidate, alternate string) string {
		if slices.Contains(params, candidate) || len(typeParamsNamedLikeMethods(candidate, callee)) > 0 {
			return alternate
		}

		return candidate
	}

	self := unused("T", "TΔself")
	witness := unused("W", "WΔvia")
	members := []string{}

	for _, method := range v.shapeWitnessMethodSet(callee) {
		resultType, methodParams, methodArgs := v.shapeWitnessSignature(method)
		forwarded := "self"

		if methodArgs != "" {
			forwarded += ", " + methodArgs
		}

		methodName := getSanitizedFunctionName(method.Name())
		members = append(members, fmt.Sprintf("public static %s %s(%s) => %s.%s(%s);", resultType, methodName, shapeWitnessParams(self, methodParams), witness, methodName, forwarded))
	}

	typeParams := strings.Join(append(append([]string{self}, params...), witness), ", ")

	bridge := fmt.Sprintf("%s readonly partial struct %s<%s> : %s where %s : struct, %s { %s }", access, name, typeParams,
		v.shapeWitnessInterfaceRefDecl(callee, self), witness, v.shapeWitnessInterfaceRefDecl(caller, self), strings.Join(members, " "))

	return renameTypeParams(bridge, typeParamsNamedLikeMethods(typeParams, callee))
}

// typeListTypes is a type list's types, none for a nil list.
func typeListTypes(list *types.TypeList) []types.Type {
	if list == nil {
		return nil
	}

	result := make([]types.Type, list.Len())

	for i := range list.Len() {
		result[i] = list.At(i)
	}

	return result
}

// applyShapeWitnessMethodUsings writes a `using` for each namespace whose class hosts a method a pair witness forwards
// to (shapeWitnessMethodNamespaces) directly below package_info.cs's file-scoped namespace declaration, so it applies
// inside that namespace only. With the compilation-unit directives it also reached the [assembly:] records, which name
// package classes bare (`GoImplement<named, fmt_package.Stringer>`): a host namespace that also holds a package of a
// standard library package's name (`go.app.fmt_package` beside `go.fmt_package`) made the name ambiguous (CS0104).
// Inside the namespace the usings are searched after its own members and BEFORE the enclosing namespaces, so in a
// package outside the root namespace a bare root-level class name of the body (`typeof(flag_package)`) would bind to an
// imported host namespace's class of the same name; rootCapturedPackageClasses roots those names. The usings themselves
// are rooted when a go/* package shadows the root (globalQualifyRooted): inside the namespace `go` is `go.go` then.
//
// The lines it owns are the plain namespace usings below the declaration (`using go.app;`, never `using static` or an
// alias, which the forwarder pass writes there). It writes this run's with prior, the ones a merging write read before
// the forwarder pass (shapeWitnessMethodUsingLines); a whole-package write passes none, so a using no pair needs any
// more goes. A file with none and none to write is returned unchanged.
func applyShapeWitnessMethodUsings(packageInfoLines []string, prior []string) []string {
	namespaceIndex := packageInfoNamespaceLine(packageInfoLines)

	if namespaceIndex < 0 {
		return packageInfoLines
	}

	usings := map[string]bool{}
	kept := append([]string(nil), packageInfoLines[:namespaceIndex+1]...)
	removed := false

	for _, line := range packageInfoLines[namespaceIndex+1:] {
		if isPlainNamespaceUsing(strings.TrimSpace(line)) {
			removed = true
			continue
		}

		kept = append(kept, line)
	}

	for _, line := range prior {
		usings[line] = true
	}

	for namespace := range shapeWitnessMethodNamespaces {
		usings[fmt.Sprintf("using %s;", globalQualifyRooted(namespace))] = true
	}

	if !removed && len(usings) == 0 {
		return packageInfoLines
	}

	sorted := make([]string, 0, len(usings))

	for line := range usings {
		sorted = append(sorted, line)
	}

	sort.Strings(sorted)

	// Below the declaration and its blank line; a blank line closes the block unless the file's own usings follow.
	insertIndex := namespaceIndex + 1

	if insertIndex < len(kept) && strings.TrimSpace(kept[insertIndex]) == "" {
		insertIndex++
	}

	// A removed block left its closing blank line behind the declaration's.
	for removed && insertIndex < len(kept) && strings.TrimSpace(kept[insertIndex]) == "" {
		kept = append(kept[:insertIndex], kept[insertIndex+1:]...)
	}

	if len(sorted) == 0 {
		return kept
	}

	rootCapturedPackageClasses(kept[insertIndex:], sorted)

	block := sorted

	if insertIndex >= len(kept) || !strings.HasPrefix(strings.TrimSpace(kept[insertIndex]), "using ") {
		block = append(block, "")
	}

	return append(kept[:insertIndex:insertIndex], append(block, kept[insertIndex:]...)...)
}

// packageInfoBareClass matches a package class named without a qualifier: no `.`, `::` or letter comes before it.
var packageInfoBareClass = regexp.MustCompile(`(^|[^\p{L}\p{N}_.:@])(@?[\p{L}_][\p{L}\p{N}_]*` + PackageSuffix + `)([^\p{L}\p{N}_]|$)`)

// rootCapturedPackageClasses writes each bare package class name in the body of a package_info.cs that one of the method
// usings would capture as its rooted name, `flag_package` as `global::go.flag_package`. A name is captured when an
// imported host namespace holds a class of that name beside the root's own and the file's namespace does not: a member of
// the file's namespace is found before any using. Every other name keeps its bare spelling. Comment and using lines are
// left alone.
func rootCapturedPackageClasses(body []string, usingLines []string) {
	if packageNamespace == RootNamespace {
		return
	}

	captured := func(class string) bool {
		if packageQualifiedNamespaces[packageNamespace+"."+class] || !packageQualifiedNamespaces[RootNamespace+"."+class] {
			return false
		}

		for _, line := range usingLines {
			host := strings.TrimPrefix(strings.TrimSuffix(strings.TrimPrefix(line, "using "), ";"), "global::")

			if packageQualifiedNamespaces[host+"."+class] {
				return true
			}
		}

		return false
	}

	for i, line := range body {
		if trimmed := strings.TrimSpace(line); strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "using ") {
			continue
		}

		// Two adjacent names share the separator the pattern consumes, so it runs until nothing changes.
		for {
			rooted := packageInfoBareClass.ReplaceAllStringFunc(line, func(match string) string {
				parts := packageInfoBareClass.FindStringSubmatch(match)

				if !captured(parts[2]) {
					return match
				}

				return parts[1] + "global::" + RootNamespace + "." + parts[2] + parts[3]
			})

			if rooted == line {
				break
			}

			line = rooted
		}

		body[i] = line
	}
}

// shapeWitnessMethodUsingLines answers the method-host usings below package_info.cs's namespace declaration
// (applyShapeWitnessMethodUsings).
func shapeWitnessMethodUsingLines(packageInfoLines []string) []string {
	namespaceIndex := packageInfoNamespaceLine(packageInfoLines)
	var lines []string

	if namespaceIndex < 0 {
		return nil
	}

	for _, line := range packageInfoLines[namespaceIndex+1:] {
		if trimmed := strings.TrimSpace(line); isPlainNamespaceUsing(trimmed) {
			lines = append(lines, trimmed)
		}
	}

	return lines
}

// isPlainNamespaceUsing reports whether a package_info.cs line is a using of a namespace, `using go.app;`, rather than a
// `using static` of a class or an alias.
func isPlainNamespaceUsing(trimmed string) bool {
	if !strings.HasPrefix(trimmed, "using ") || !strings.HasSuffix(trimmed, ";") {
		return false
	}

	name := strings.TrimSuffix(strings.TrimPrefix(trimmed, "using "), ";")

	return name != "" && !strings.HasPrefix(name, "static ") && !strings.ContainsAny(name, " =")
}

// applyShapeWitnessSection writes the package's per-pair witnesses into package_info.cs, inside the package class after
// the <ImportInitializers> section. A package with none gets no section at all, so no other package's file moves.
func applyShapeWitnessSection(packageInfoLines []string, mergeExisting bool) []string {
	startLineIndex, endLineIndex := -1, -1

	for i, line := range packageInfoLines {
		if strings.Contains(line, "<"+ShapeWitnessSection+">") {
			startLineIndex = i
			continue
		}

		if strings.Contains(line, "</"+ShapeWitnessSection+">") {
			endLineIndex = i
			break
		}
	}

	// A whole-package conversion rebuilds the section from this run alone, so a package with no witness left loses the
	// section and the prose above it, as the init chain's does (applyPackageInitChainSection). Kept, it declares the
	// witnesses of a generic the package no longer has, naming types that are gone, and the package does not build
	// (CS0246). A merging write keeps it: it sees part of the package, and a witness another file needs must stay.
	if !mergeExisting && len(shapeWitnessPairs) == 0 && startLineIndex >= 0 && endLineIndex > startLineIndex {
		first := startLineIndex

		if first > 0 && strings.TrimSpace(packageInfoLines[first-1]) == "" {
			first--
		}

		for first > 0 && isPackageInitChainProse(packageInfoLines[first-1]) {
			first--
		}

		if first > 0 && strings.TrimSpace(packageInfoLines[first-1]) == "" {
			first--
		}

		return append(packageInfoLines[:first:first], packageInfoLines[endLineIndex+1:]...)
	}

	lines := map[string]bool{}

	if mergeExisting && startLineIndex >= 0 && endLineIndex > startLineIndex {
		for i := startLineIndex + 1; i < endLineIndex; i++ {
			if line := strings.TrimSpace(packageInfoLines[i]); line != "" {
				// A witness an earlier converter wrote without `partial` is the same type as this one's: kept as written
				// beside the new line, the union would declare it twice (CS0101). Its line takes the current spelling.
				lines[strings.Replace(line, " readonly struct ", " readonly partial struct ", 1)] = true
			}
		}
	}

	// A witness of this run replaces the one an earlier run wrote under its name: the adapter a line names is still a
	// marker here and a name there (resolveAdapterNameMarkers), so the union would declare the witness twice (CS0101).
	for _, line := range shapeWitnessPairs {
		separator := " : "

		if strings.HasPrefix(line, "[GoInit]") {
			separator = " => "
		}

		if declared, _, found := strings.Cut(line, separator); found && strings.Contains(line, adapterNameMarkerPrefix) {
			for existing := range lines {
				if strings.HasPrefix(existing, declared+separator) {
					delete(lines, existing)
				}
			}
		}

		lines[line] = true
	}

	if len(lines) == 0 {
		return packageInfoLines
	}

	sorted := make([]string, 0, len(lines))

	for line := range lines {
		sorted = append(sorted, typeAccessibilityIndent+line)
	}

	sort.Strings(sorted)

	if startLineIndex >= 0 && endLineIndex > startLineIndex {
		return append(packageInfoLines[:startLineIndex+1], append(sorted, packageInfoLines[endLineIndex:]...)...)
	}

	insertIndex := -1

	for i, line := range packageInfoLines {
		if strings.Contains(line, "</"+ImportInitSection+">") {
			insertIndex = i + 1
			break
		}
	}

	if insertIndex < 0 {
		return packageInfoLines
	}

	block := []string{
		"",
		typeAccessibilityIndent + "// A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type",
		typeAccessibilityIndent + "// parameter stays the Go type itself, and a method call through it goes through a witness struct.",
		typeAccessibilityIndent + "// Each constraint's witness interface, its generic witness for a type that implements it in C#, and",
		typeAccessibilityIndent + "// one witness per (pointer, constraint) pair are declared once here, so every use names the same type.",
		"",
		typeAccessibilityIndent + "// <" + ShapeWitnessSection + ">",
	}

	block = append(block, sorted...)
	block = append(block, typeAccessibilityIndent+"// </"+ShapeWitnessSection+">")

	return append(packageInfoLines[:insertIndex], append(block, packageInfoLines[insertIndex:]...)...)
}

// recordShapeWitnessImplementations makes the nominal record DECLARATION-driven for a selected interface: every named
// type of the package whose VALUE method set implements it gets GoImplement<E, I> (an open record for a generic E), cast
// or no cast, so the generic witness IΔshapeOf<E> binds (DESIGN 8.1). A generic constraint this package publishes is
// recorded at the instantiation a type's own methods settle; its other records are made at the use sites.
func (v *Visitor) recordShapeWitnessImplementations(iface *types.Named) {
	if v.pkg == nil {
		return
	}

	ifaceType := iface.Underlying().(*types.Interface)
	scope := v.pkg.Scope()
	generic := iface.TypeParams().Len() > 0

	for _, name := range scope.Names() {
		typeName, ok := scope.Lookup(name).(*types.TypeName)

		if !ok || typeName.IsAlias() {
			continue
		}

		named, ok := typeName.Type().(*types.Named)

		if !ok || types.IsInterface(named) {
			continue
		}

		// Production's own types are recorded by production's package_info.cs.
		if shapeWitnessProductionInterfaces[iface.Origin().Obj()] && !isTestFileObject(v.fset, typeName) {
			continue
		}

		// A GENERIC constraint is recorded at the instantiation the type's own methods settle (`Comparer[Money]` for a
		// Money with `Compare(Money) int`), which is what an importer names, a generic type's by its definition.
		if generic {
			if v.shapeWitnessPublishes(iface.Origin()) {
				if settled := shapeWitnessSettledConstraint(named, iface); settled != nil {
					savedOwner := v.shapeWitnessTypeOwner

					if named.TypeParams().Len() > 0 {
						v.shapeWitnessTypeOwner = named
					}

					v.convertToInterfaceType(settled, overOwnTypeParams(named), "")
					v.shapeWitnessTypeOwner = savedOwner
				}
			}

			continue
		}

		if !shapeWitnessImplements(named, ifaceType) {
			continue
		}

		if named.TypeParams() == nil {
			v.convertToInterfaceType(iface, named, "")
			continue
		}

		// An OPEN generic is recorded by its definition, `GoImplement(typeof(Array<,>), typeof(Value))`: the record path
		// takes it as the type instantiated at its own type parameters, rendered with its own witness parameters.
		args := make([]types.Type, named.TypeParams().Len())

		for i := range args {
			args[i] = named.TypeParams().At(i)
		}

		instance, err := types.Instantiate(nil, named, args, false)

		if err != nil {
			continue
		}

		savedOwner := v.shapeWitnessTypeOwner
		v.shapeWitnessTypeOwner = named
		v.convertToInterfaceType(iface, instance, "")
		v.shapeWitnessTypeOwner = savedOwner
	}
}

// ---- the stage-1 refusal ----

// shapeWitnessRefusal is the error refuseShapeWitnessSites returns: one canonical diagnostic per refused site.
type shapeWitnessRefusal struct {
	pkgPath string
	sites   []constraintProxyRefusalSite
}

func (refusal *shapeWitnessRefusal) Error() string {
	return fmt.Sprintf("package %s uses a shape witness go2cs cannot place (%d site(s)); see the %s diagnostics",
		refusal.pkgPath, len(refusal.sites), diagnosticShapeWitnessRefused)
}

func (refusal *shapeWitnessRefusal) report() {
	for _, site := range refusal.sites {
		reportDiagnostic(site.position.String(), diagnosticShapeWitnessRefused, site.text)
	}
}

// refuseShapeWitnessSites refuses, before any file is written, every site the witness cannot place: an instantiation
// whose type argument has no witness (shapeWitnessArg names why), a witnessed type parameter handed to a clause the
// closure cannot select, or a method value through a witnessed type parameter.
func refuseShapeWitnessSites(pkg *packages.Package, selection map[types.Object]*shapeWitnessDecl) *shapeWitnessRefusal {
	if pkg.TypesInfo == nil {
		return nil
	}

	v := newGenericRouteVisitor(pkg)
	v.pkg = pkg.Types
	refusal := &shapeWitnessRefusal{pkgPath: pkg.PkgPath}
	seen := map[string]bool{}

	refuse := func(pos token.Pos, format string, args ...any) {
		position := pkg.Fset.Position(pos)
		text := fmt.Sprintf(format, args...)

		if key := position.String() + "|" + text; !seen[key] {
			seen[key] = true
			refusal.sites = append(refusal.sites, constraintProxyRefusalSite{position: position, text: text})
		}
	}

	// inspect walks one node with the witness scope its syntax sees: the instantiation checks, then (for a function or
	// method body) the body pass.
	inspect := func(node ast.Node, scope shapeWitnessScope) {
		ast.Inspect(node, func(n ast.Node) bool {
			ident, ok := n.(*ast.Ident)

			if !ok {
				return true
			}

			instance, ok := pkg.TypesInfo.Instances[ident]

			if !ok || instance.TypeArgs == nil {
				return true
			}

			origin := shapeWitnessOrigin(pkg.TypesInfo, ident)

			if origin == nil {
				return true
			}

			// ONWARD: a selected T (the box, with no C# clause) handed to a generic that keeps a nominal clause at
			// that position -- one the closure cannot select (another package's, or an inline or foreign
			// constraint) -- would meet a constraint the box cannot satisfy. A function of another package whose body
			// answers the same for the interface is called with that (foreignValuePositionsIn).
			if len(scope) > 0 {
				var interfaceForm map[int]types.Type

				if fn, isFunc := pkg.TypesInfo.Uses[ident].(*types.Func); isFunc {
					interfaceForm = v.foreignValuePositionsIn(fn, instance, func(tp *types.TypeParam) bool { _, inScope := scope[tp]; return inScope })
				}

				for i := range instance.TypeArgs.Len() {
					argTypeParam, isTypeParam := types.Unalias(instance.TypeArgs.At(i)).(*types.TypeParam)

					if !isTypeParam {
						continue
					}

					if _, inScope := scope[argTypeParam]; !inScope {
						continue
					}

					if constraint, kept := v.shapeWitnessKeptClause(origin, i, selection); kept && interfaceForm[i] == nil {
						refuse(ident.Pos(), "%s hands the witnessed type parameter %s to %s's %s, which keeps its C# constraint: the witnessed value is the box or the value itself and does not implement it in C#", types.ExprString(ident), argTypeParam.Obj().Name(), ident.Name, constraint)
					}
				}
			}

			target := selection[origin]

			// Another package's kept declaration is instantiated here with the witness its own conversion names for the
			// pair: its pair witness, or its dynamic one (shapeWitnessForeignArg).
			if origin.Pkg() != nil && origin.Pkg().Path() != pkg.Types.Path() {
				target = shapeWitnessForeignSelected(origin)
			}

			if target == nil || !target.carrier {
				return true
			}

			for _, i := range target.indices() {
				if i >= instance.TypeArgs.Len() {
					continue
				}

				tp := target.tps[i]

				if _, reason := v.shapeWitnessArg(instance.TypeArgs.At(i), shapeWitnessInstantiatedConstraint(tp, instance.TypeArgs), scope, false, shapeWitnessCSharp, origin); reason != "" {
					refuse(ident.Pos(), "%s[%s %s] instantiated with %s: %s", ident.Name, tp.Obj().Name(), tp.Constraint(), instance.TypeArgs.At(i), reason)
					continue
				}

				for _, extra := range target.extras[i] {
					if _, reason := v.shapeWitnessArg(instance.TypeArgs.At(i), shapeWitnessSubstituted(extra.constraint, instance.TypeArgs), scope, false, shapeWitnessCSharp, extra.carrier); reason != "" {
						refuse(ident.Pos(), "%s[%s %s] instantiated with %s, for the witnesses %s declares: %s", ident.Name, tp.Obj().Name(), tp.Constraint(), instance.TypeArgs.At(i), extra.home.Path(), reason)
						break
					}
				}
			}

			return true
		})

		if funcDecl, ok := node.(*ast.FuncDecl); ok && funcDecl.Body != nil {
			var unwitnessed shapeWitnessScope

			if fn, ok := pkg.TypesInfo.Defs[funcDecl.Name].(*types.Func); ok {
				unwitnessed = shapeWitnessUnwitnessedPointerMethods(fn, scope)
			}

			if len(unwitnessed) > 0 {
				shapeWitnessBodyRefusals(pkg, funcDecl.Body, unwitnessed, funcDecl.Recv != nil, refuse)
			}
		}
	}

	for _, file := range pkg.Syntax {
		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				scopes := shapeWitnessClosureScopes(pkg, decl)
				v.shapeWitnessRefusalExtras = shapeWitnessExtrasOf(scopes, selection)
				inspect(decl, shapeWitnessScopeOf(scopes, selection))
			case *ast.GenDecl:
				// One scope per spec (finding 2): a generic type spec sees its own type parameters; any other spec none.
				for _, spec := range decl.Specs {
					scope := shapeWitnessScope{}
					v.shapeWitnessRefusalExtras = nil

					if typeSpec, ok := spec.(*ast.TypeSpec); ok && typeSpec.TypeParams != nil {
						// A generic alias has no C# declaration, only its uses do, each rendered as the target at its own
						// type arguments and judged there: `type BoxAlias[T Object] = Box[T]` names no witness for T.
						if typeSpec.Assign.IsValid() {
							continue
						}

						single := &ast.GenDecl{Tok: decl.Tok, Specs: []ast.Spec{typeSpec}}
						scopes := shapeWitnessClosureScopes(pkg, single)
						v.shapeWitnessRefusalExtras = shapeWitnessExtrasOf(scopes, selection)
						scope = shapeWitnessScopeOf(scopes, selection)
					}

					inspect(spec, scope)
				}
			}
		}
	}

	refuseForeignCarrierFlows(pkg, v, refuse)

	if len(refusal.sites) == 0 {
		return nil
	}

	sort.Slice(refusal.sites, func(a, b int) bool {
		if refusal.sites[a].position.Filename != refusal.sites[b].position.Filename {
			return refusal.sites[a].position.Filename < refusal.sites[b].position.Filename
		}

		if refusal.sites[a].position.Line != refusal.sites[b].position.Line {
			return refusal.sites[a].position.Line < refusal.sites[b].position.Line
		}

		return refusal.sites[a].text < refusal.sites[b].text
	})

	return refusal
}

// shapeWitnessUnwitnessedPointerMethods is the pointer-method idiom's parameters (`[N interface{ *S; M() }, S any]`)
// that a plain generic function declares and its witness scope lacks: THE PREDICATE did not keep the function, because
// nothing in its package instantiates it with a pointer. Each is still erased to its box (pointerCoreConstraint, which
// does not consult the selection), so with no witness its methods reach nothing (golang.org/x/tools' inspector.All).
// A method of a generic type answers the same for its receiver's type parameters (`func (b Box[S, P]) Do()`): the
// type's own witness does not reach them, so a method selected through one reaches nothing either. Each entry names
// the declaring function, or for a method its receiver's type.
func shapeWitnessUnwitnessedPointerMethods(fn *types.Func, scope shapeWitnessScope) shapeWitnessScope {
	sig := fn.Signature()
	tps, owner := sig.TypeParams(), fn.Name()

	if sig.Recv() != nil {
		tps = sig.RecvTypeParams()

		if named := shapeWitnessReceiverNamed(sig.Recv().Type()); named != nil {
			owner = named.Name()
		}
	}

	if tps == nil {
		return nil
	}

	var unwitnessed shapeWitnessScope

	for i := range tps.Len() {
		tp := tps.At(i)

		if _, in := scope[tp]; in {
			continue
		}

		if _, pointerMethod := pointerMethodCore(tp); pointerMethod {
			if unwitnessed == nil {
				unwitnessed = shapeWitnessScope{}
			}

			unwitnessed[tp] = owner // the declaring function or receiver type, which the refusals name
		}
	}

	return unwitnessed
}

// shapeWitnessMethodThrough reports the type parameter of scope a selector selects a method through, called or not: the
// one predicate both the selection (shapeWitnessSelectsPointerMethod) and the refusal (shapeWitnessBodyRefusals) read.
func shapeWitnessMethodThrough(info *types.Info, x *ast.SelectorExpr, scope shapeWitnessScope) (*types.TypeParam, bool) {
	tv, ok := info.Types[x.X]

	if !ok {
		return nil, false
	}

	tp, ok := types.Unalias(tv.Type).(*types.TypeParam)

	if !ok {
		return nil, false
	}

	if _, in := scope[tp]; !in {
		return nil, false
	}

	selection, ok := info.Selections[x]

	return tp, ok && selection.Kind() == types.MethodVal
}

// shapeWitnessPointerMethodScope is the positions of tps under the pointer-method idiom, keyed to fn.
func shapeWitnessPointerMethodScope(fn *types.Func, tps map[int]*types.TypeParam) shapeWitnessScope {
	scope := shapeWitnessScope{}

	for _, tp := range tps {
		if _, pointerMethod := pointerMethodCore(tp); pointerMethod {
			scope[tp] = fn.Name()
		}
	}

	return scope
}

// shapeWitnessSelectsPointerMethod reports whether body, function literals included, selects a method through a type
// parameter of scope.
func shapeWitnessSelectsPointerMethod(info *types.Info, body *ast.BlockStmt, scope shapeWitnessScope) bool {
	found := false

	if len(scope) == 0 {
		return false
	}

	ast.Inspect(body, func(n ast.Node) bool {
		if x, ok := n.(*ast.SelectorExpr); ok && !found {
			_, found = shapeWitnessMethodThrough(info, x, scope)
		}

		return !found
	})

	return found
}

// shapeWitnessMethodsSelectPointerMethod is shapeWitnessSelectsPointerMethod over the methods of a generic type, whose receivers name
// the type's parameters each for itself.
func shapeWitnessMethodsSelectPointerMethod(info *types.Info, files []*ast.File, named *types.Named, tps map[int]*types.TypeParam) bool {
	for _, file := range files {
		for _, decl := range file.Decls {
			funcDecl, ok := decl.(*ast.FuncDecl)

			if !ok || funcDecl.Recv == nil || funcDecl.Body == nil {
				continue
			}

			fn, ok := info.Defs[funcDecl.Name].(*types.Func)

			if !ok {
				continue
			}

			receiver := shapeWitnessReceiverNamed(fn.Signature().Recv().Type())
			own := fn.Signature().RecvTypeParams()

			if receiver != named.Obj() || own == nil {
				continue
			}

			scope := shapeWitnessScope{}

			for i := range tps {
				if tp := own.At(i); tp != nil {
					if _, pointerMethod := pointerMethodCore(tp); pointerMethod {
						scope[tp] = fn.Name()
					}
				}
			}

			if shapeWitnessSelectsPointerMethod(info, funcDecl.Body, scope) {
				return true
			}
		}
	}

	return false
}

// shapeWitnessScopeOf is the witness scope a declaration's syntax sees, for the refusal pass: EVERY selected position of
// its scope's owner, carrier or not (finding 1), since a selected non-carrier drops T's clause as a carrier does. Only
// membership matters here, not the witness names.
func shapeWitnessScopeOf(scopes []shapeWitnessScopeSpec, selection map[types.Object]*shapeWitnessDecl) shapeWitnessScope {
	scope := shapeWitnessScope{}

	for _, sc := range scopes {
		target := selection[sc.owner]

		if target == nil {
			continue
		}

		for i := range target.tps {
			if i < len(sc.own) {
				scope[sc.own[i]] = sc.own[i].Obj().Name()
			}
		}
	}

	return scope
}

// shapeWitnessExtrasOf is the extra witness parameters the scopes' declarations carry, as currentShapeWitnessExtras reads
// them at emission: what the refusal pass asks whether a forward into another family's carrier has.
func shapeWitnessExtrasOf(scopes []shapeWitnessScopeSpec, selection map[types.Object]*shapeWitnessDecl) map[shapeWitnessExtraKey]string {
	extras := map[shapeWitnessExtraKey]string{}

	for _, sc := range scopes {
		target := selection[sc.owner]

		if target == nil || !target.carrier {
			continue
		}

		args := make([]types.Type, len(sc.own))

		for i, tp := range sc.own {
			args[i] = tp
		}

		for i, families := range target.extras {
			if i >= len(sc.own) {
				continue
			}

			for _, family := range families {
				key := shapeWitnessFamilyKey(family.home, shapeWitnessSubstitutedArgs(family.constraint, args))
				extras[shapeWitnessExtraKey{tp: sc.own[i], family: key}] = sc.own[i].Obj().Name()
			}
		}
	}

	return extras
}

// refuseForeignCarrierFlows refuses a value of another package's shape-witness CARRIER that reaches this package with no
// instantiating identifier (`v := a.Default()`, then `pair(v, v)`; finding 7) where its C# name cannot name the
// witness that package's conversion names for it (shapeWitnessForeignArg). One site per carrier type, at its first
// position in the package. A witness position bound to a type parameter is the enclosing declaration's to forward, and
// the instantiation and body checks judge it where its scope is known.
func refuseForeignCarrierFlows(pkg *packages.Package, v *Visitor, refuse func(token.Pos, string, ...any)) {
	first := map[string]token.Pos{}
	names := map[string]string{}
	reasons := map[string]string{}

	var visit func(t types.Type, pos token.Pos, seen map[types.Type]bool)

	visit = func(t types.Type, pos token.Pos, seen map[types.Type]bool) {
		if t == nil || seen[t] {
			return
		}

		seen[t] = true

		switch x := types.Unalias(t).(type) {
		case *types.Named:
			// Another package by PATH: an external test package (p_test) builds in another assembly than p, so p's
			// declarations are foreign to it as they are to any importer.
			if obj := x.Origin().Obj(); obj.Pkg() != nil && x.TypeArgs() != nil && obj.Pkg().Path() != pkg.Types.Path() {
				if decl := shapeWitnessForeignSelected(obj); decl != nil && decl.carrier {
					key := x.String()

					if _, judged := reasons[key]; !judged {
						reasons[key] = ""

						for _, i := range decl.indices() {
							if i >= x.TypeArgs().Len() {
								continue
							}

							if _, isTypeParam := types.Unalias(x.TypeArgs().At(i)).(*types.TypeParam); isTypeParam {
								continue
							}

							constraint := shapeWitnessInstantiatedConstraint(decl.tps[i], x.TypeArgs())

							if _, reason := v.shapeWitnessArg(x.TypeArgs().At(i), constraint, nil, false, shapeWitnessCSharp, obj); reason != "" {
								reasons[key] = reason
								break
							}

							for _, extra := range decl.extras[i] {
								if _, reason := v.shapeWitnessArg(x.TypeArgs().At(i), shapeWitnessSubstituted(extra.constraint, x.TypeArgs()), nil, false, shapeWitnessCSharp, extra.carrier); reason != "" {
									reasons[key] = reason
									break
								}
							}

							if reasons[key] != "" {
								break
							}
						}
					}

					if reasons[key] != "" {
						if old, ok := first[key]; !ok || pos < old {
							first[key] = pos
							names[key] = x.String()
						}
					}
				}
			}

			if x.TypeArgs() != nil {
				for i := range x.TypeArgs().Len() {
					visit(x.TypeArgs().At(i), pos, seen)
				}
			}
		case *types.Pointer:
			visit(x.Elem(), pos, seen)
		case *types.Slice:
			visit(x.Elem(), pos, seen)
		case *types.Array:
			visit(x.Elem(), pos, seen)
		case *types.Map:
			visit(x.Key(), pos, seen)
			visit(x.Elem(), pos, seen)
		case *types.Chan:
			visit(x.Elem(), pos, seen)
		case *types.Signature:
			for i := range x.Params().Len() {
				visit(x.Params().At(i).Type(), pos, seen)
			}

			for i := range x.Results().Len() {
				visit(x.Results().At(i).Type(), pos, seen)
			}
		case *types.Struct:
			for i := range x.NumFields() {
				visit(x.Field(i).Type(), pos, seen)
			}
		}
	}

	const text = "a value of %s, a shape-witness carrier of another package, reaches this package; its C# name cannot name the witness that package's conversion names for it: %s"

	// Every variable, field, parameter or result this package DEFINES with a carrier type is a site of its own; an
	// expression (`pair(a.Default(), x)`) is the fallback for a carrier no definition carries, at its first position.
	defined := map[string]bool{}

	for ident, obj := range pkg.TypesInfo.Defs {
		if obj == nil {
			continue
		}

		first = map[string]token.Pos{}
		visit(obj.Type(), ident.Pos(), map[types.Type]bool{})

		for key := range first {
			defined[key] = true
			refuse(ident.Pos(), text, names[key], reasons[key])
		}
	}

	first = map[string]token.Pos{}

	for expr, tv := range pkg.TypesInfo.Types {
		visit(tv.Type, expr.Pos(), map[types.Type]bool{})
	}

	for key, pos := range first {
		if !defined[key] {
			refuse(pos, text, names[key], reasons[key])
		}
	}
}

// shapeWitnessInstantiatedConstraint is a type parameter's constraint with the instance's type arguments substituted, so
// `wrap[T]` at Deref[Ptr[u8], Ptr[u8]] is wrap[Ptr[u8]].
func shapeWitnessInstantiatedConstraint(tp *types.TypeParam, typeArgs *types.TypeList) types.Type {
	constraint := tp.Constraint()
	named := shapeWitnessNamedConstraint(tp)
	ok := named != nil

	if ok {
		constraint = named
	}

	if !ok {
		return constraint
	}

	return shapeWitnessSubstituted(named, typeArgs)
}

// shapeWitnessSubstituted is a constraint of a declaration's type parameters with an instance's type arguments put in
// their places, by index: itself where it takes no type arguments.
func shapeWitnessSubstituted(named *types.Named, typeArgs *types.TypeList) *types.Named {
	return shapeWitnessSubstitutedArgs(named, typeListTypes(typeArgs))
}

// shapeWitnessSubstitutedArgs is shapeWitnessSubstituted over a plain list of type arguments.
func shapeWitnessSubstitutedArgs(named *types.Named, typeArgs []types.Type) *types.Named {
	if named.TypeArgs() == nil || named.TypeArgs().Len() == 0 || len(typeArgs) == 0 {
		return named
	}

	args := make([]types.Type, named.TypeArgs().Len())

	for i := range args {
		mapping := map[*types.TypeParam]types.Type{}

		// The argument is a parameter or a type naming some (`into[K]`, `listed[[]E]`).
		for _, inner := range liftCapturedTypeParams(named.TypeArgs().At(i)) {
			if inner.Index() >= 0 && inner.Index() < len(typeArgs) {
				mapping[inner] = typeArgs[inner.Index()]
			}
		}

		args[i] = substituteTypeParams(named.TypeArgs().At(i), mapping)
	}

	if instantiated, err := types.Instantiate(nil, named.Origin(), args, false); err == nil {
		if result, ok := instantiated.(*types.Named); ok {
			return result
		}
	}

	return named
}

// shapeWitnessBodyRefusals refuses, inside a body, each method selected through an UNWITNESSED pointer-method parameter
// (shapeWitnessUnwitnessedPointerMethods), called or not: the emission reads it off the dereferenced T, which has no
// methods in C# (CS1929). Function literals are read too. A value of one converted to a non-empty interface is NOT
// refused, and neither is a witnessed parameter's: its C# clause is dropped, so it implements nothing statically, and
// it takes the dynamic conversion at run time (convertToInterfaceTypeSlot), where its dynamic type binds the methods
// from its own assembly (client-go's gentype returns its T as runtime.Object). A method value through a witnessed
// parameter calls its witness (shapeWitnessMethodValue).
func shapeWitnessBodyRefusals(pkg *packages.Package, body *ast.BlockStmt, unwitnessed shapeWitnessScope, method bool, refuse func(token.Pos, string, ...any)) {
	info := pkg.TypesInfo

	ast.Inspect(body, func(n ast.Node) bool {
		x, ok := n.(*ast.SelectorExpr)

		if !ok {
			return true
		}

		if tp, ok := shapeWitnessMethodThrough(info, x, unwitnessed); ok {
			fn := unwitnessed[tp]

			if method {
				refuse(x.Pos(), "the method %s through the type parameter %s of %s reaches nothing: %s is erased to its pointer and no shape witness carries its methods into a method of the generic type %s. A generic function under the same constraint is witnessed where its own package instantiates it with a pointer; a method of a generic type under the pointer-method idiom is not", types.ExprString(x), tp.Obj().Name(), fn, tp.Obj().Name(), fn)

				return true
			}

			refuse(x.Pos(), "the method %s through the type parameter %s of %s reaches nothing: %s is erased to its pointer and no shape witness carries its methods, since nothing in this package instantiates %s with a pointer. Instantiating %s in this package with a pointer to one of its own named types witnesses it for calls from this package; a declaration under the pointer-method idiom is witnessed only where its own package instantiates it with a pointer", types.ExprString(x), tp.Obj().Name(), fn, tp.Obj().Name(), fn, fn)
		}

		return true
	})
}

// shapeWitnessed reports whether type-parameter position i of the declaration object names takes the witness route,
// so the proxy routes (constraintProxyArg, constraintProxySigArg, funcResultProjection, sliceWideningRoute and the
// GO2CS2005 pass) decline it.
func shapeWitnessed(object types.Object, i int) bool {
	decl := shapeWitnessDeclFor(object)

	return decl != nil && decl.tps[i] != nil
}

// prepareShapeWitness computes the package's selection into package state and refuses what the witness cannot place. It
// runs before the proxy refusals, which then decline every witnessed position.
func prepareShapeWitness(pkg *packages.Package) *shapeWitnessRefusal {
	// Checked even when nothing here is selected: an instantiation of ANOTHER package's witness declaration must name
	// that package's witness.
	installShapeWitnessSelection(pkg)
	prepareConstraintDemands(pkg)

	refusal := refuseShapeWitnessSites(pkg, shapeWitnessDecls)

	if divergence := refuseShapeWitnessTestDivergence(pkg, shapeWitnessDecls); divergence != nil {
		if refusal == nil {
			return divergence
		}

		refusal.sites = append(refusal.sites, divergence.sites...)
	}

	return refusal
}

// installShapeWitnessSelection resets the package's shape-witness state and computes its selection into it. It reports
// whether there is anything selected.
func installShapeWitnessSelection(pkg *packages.Package) bool {
	resetShapeWitnessState()

	if pkg.TypesInfo == nil || pkg.Types == nil {
		return false
	}

	shapeWitnessDecls = computeShapeWitnessSelection(pkg)
	shapeWitnessReceiverOwners = shapeWitnessReceiverTypeParamOwners(pkg)
	shapeWitnessAliased = shapeWitnessAliasedTypes(pkg)
	shapeWitnessProductionInterfaces = shapeWitnessProductionDeclaredInterfaces(pkg)

	return len(shapeWitnessDecls) > 0
}

// shapeWitnessProductionDeclaredInterfaces is shapeWitnessProductionInterfaces for pkg: nil for a package with no
// _test.go file, which is production itself.
func shapeWitnessProductionDeclaredInterfaces(pkg *packages.Package) map[*types.TypeName]bool {
	declared := map[*types.TypeName]bool{}

	if pkg.Fset == nil {
		return declared
	}

	isTestFile := func(pos token.Pos) bool {
		return strings.HasSuffix(pkg.Fset.Position(pos).Filename, "_test.go")
	}

	hasTests := false

	for _, file := range pkg.Syntax {
		if isTestFile(file.Pos()) {
			hasTests = true
			break
		}
	}

	if !hasTests {
		return declared
	}

	var add func(named *types.Named)

	add = func(named *types.Named) {
		obj := named.Origin().Obj()

		if obj.Pkg() == nil || obj.Pkg().Path() != pkg.Types.Path() || isTestFile(obj.Pos()) || declared[obj] {
			return
		}

		declared[obj] = true

		if iface, ok := named.Underlying().(*types.Interface); ok {
			for i := range iface.NumEmbeddeds() {
				if embedded, ok := types.Unalias(iface.EmbeddedType(i)).(*types.Named); ok && types.IsInterface(embedded) {
					add(embedded)
				}
			}
		}
	}

	for _, decl := range computeShapeWitnessSelectionFiles(pkg, func(file *ast.File) bool { return !isTestFile(file.Pos()) }) {
		for _, tp := range decl.tps {
			if named := shapeWitnessNamedConstraint(tp); named != nil {
				add(named)
			}

			// Production also MINTS the family of another package's interface that publishes none, when it is a
			// production CARRIER's own constraint (shapeWitnessMintsInterface's rule, read over production's files):
			// client-go's consistencydetector declaring apiꓸObjectΔshape for CheckDataConsistency[T runtime.Object].
			// The variant reaches that family through the same global using static, so it declares none of it again;
			// a second, nested copy shadows production's and fails its carrier's constraint (CS0315, client-go R5).
			if !decl.carrier {
				continue
			}

			// The published test is DEFENSIVE: it states the mint rule (shapeWitnessMintsInterface) and selects no
			// shape on its own. Both readers of this set sit past recordShapeWitnessInterface's early return, which a
			// foreign interface passes only when this package mints it, and a published family is never minted; so
			// with the test dropped the set grows by families nothing reads (every TestShapeWitness* holds).
			if named := shapeWitnessNamedConstraint(tp); named != nil && types.IsInterface(named) {
				obj := named.Origin().Obj()

				if obj.Pkg() == nil && isPredeclaredError(named) || obj.Pkg() != nil && obj.Pkg().Path() != pkg.Types.Path() && !shapeWitnessPublishedAtHome(obj) {
					declared[obj] = true
				}
			}
		}
	}

	return declared
}

// shapeWitnessCallParts is the witness form of a method call through a witnessed type parameter: the static member to
// call (`TΔScript.Text`) and the converted receiver to pass first.
func (v *Visitor) shapeWitnessCallParts(callExpr *ast.CallExpr) (string, string, bool) {
	if len(shapeWitnessDecls) == 0 {
		return "", "", false
	}

	sel, ok := ast.Unparen(callExpr.Fun).(*ast.SelectorExpr)

	if !ok {
		return "", "", false
	}

	if selection, ok := v.info.Selections[sel]; !ok || selection.Kind() != types.MethodVal {
		return "", "", false
	}

	witness := v.shapeWitnessReceiverCall(sel.X)

	if witness == "" {
		return "", "", false
	}

	// A pointer-convention parameter (`p PT`, erased to its box) renders as its dereferenced local; the witness takes the
	// box itself, so pass the parameter's box, as a pass-as-pointer use does.
	if ident, ok := ast.Unparen(sel.X).(*ast.Ident); ok && v.isDerefdPointerParamIdent(ident) {
		return witness + "." + getSanitizedFunctionName(sel.Sel.Name), v.identBoxExpr(ident), true
	}

	return witness + "." + getSanitizedFunctionName(sel.Sel.Name), v.convExpr(sel.X, nil), true
}

// shapeWitnessMethodValue renders a method value taken through a witnessed type parameter: `m.l.Equals` with l an L is
// `(E p1, E p2) => LΔSemilattice.Equals(recvʗ1, p1, p2)`. A method group over the static member would still want the
// receiver as its first argument. Go evaluates and copies the receiver when the method value is taken, not when it is
// called, so the receiver goes into a temporary declared ahead of the statement.
func (v *Visitor) shapeWitnessMethodValue(selectorExpr *ast.SelectorExpr) (string, bool) {
	if len(shapeWitnessDecls) == 0 {
		return "", false
	}

	selection, ok := v.info.Selections[selectorExpr]

	if !ok || selection.Kind() != types.MethodVal {
		return "", false
	}

	signature, ok := selection.Type().(*types.Signature)
	witness := v.shapeWitnessReceiverCall(selectorExpr.X)

	if !ok || witness == "" {
		return "", false
	}

	// A defer or go argument has no statement prelude of its own: the statement's takes the temporary (convSelectorExpr).
	if v.hoistedDecls == nil && v.deferGoArgSink != nil {
		v.hoistedDecls = v.deferGoArgSink
		defer func() { v.hoistedDecls = nil }()
	}

	receiver := v.shapeWitnessBoundReceiver(selectorExpr)
	paramDecls, paramUses := v.methodValueLambdaParams(signature)

	if paramUses != "" {
		receiver += ", "
	}

	return fmt.Sprintf("%s(%s) => %s.%s(%s%s)", v.methodSelectionWrapperMark(selection), paramDecls, witness, getSanitizedFunctionName(selectorExpr.Sel.Name), receiver, paramUses), true
}

// shapeWitnessBoundReceiver is the receiver a method value through a witnessed type parameter saves: the box of a
// pointer-convention parameter (`p PT`, erased), a copy of any other variable under its own name, or a temporary
// holding what the expression evaluated to (methodValueReceiverCopy).
func (v *Visitor) shapeWitnessBoundReceiver(selectorExpr *ast.SelectorExpr) string {
	ident, isIdent := ast.Unparen(selectorExpr.X).(*ast.Ident)

	if !v.receiverCopySinkExists() || v.lambdaCapture == nil {
		if isIdent && v.isDerefdPointerParamIdent(ident) {
			return v.identBoxExpr(ident)
		}

		return v.convExprInLambdaContext(selectorExpr.X)
	}

	if !isIdent {
		return v.hoistReceiverTemp(selectorExpr.X, false, selectorExpr)
	}

	v.lambdaCapture.detectingCaptures = false
	name := v.getCapturedVarName(ident.Name)

	if v.isDerefdPointerParamIdent(ident) {
		v.declareReceiverCopy(name, v.pointerIdentBox(ident), nil)
	} else {
		v.declareReceiverCopy(name, v.convExprAtHoistSite(ident), selectorExpr)
	}

	return name
}

// shapeWitnessArity is the number of witness parameters a declaration adds to its C# arity: one per selected position
// of a carrier and one per extra family (shapeWitnessDecl.extras), none otherwise.
func shapeWitnessArity(object types.Object) int {
	if decl := shapeWitnessDeclFor(object); decl != nil && decl.carrier {
		return len(decl.tps) + shapeWitnessExtraCount(decl)
	}

	return 0
}

// shapeWitnessArityDelta is how many C# type parameters a declaration has beyond its Go ones: its witness parameters,
// less one per erased pointer-method position (shapeWitnessErasedPosition). A carrier's witness takes the erased
// parameter's place rather than standing beside it; a selected declaration that is not a carrier drops the erased
// parameter with nothing in its place. It is what an open generic name over the declaration counts: `values<,>` for a
// carrier `values[T any, P MarkerPtr[T]]`, `values<>` for the same declaration selected but not a carrier.
func shapeWitnessArityDelta(object types.Object) int {
	decl := shapeWitnessDeclFor(object)

	if decl == nil {
		return 0
	}

	delta := shapeWitnessArity(object)

	for i := range decl.tps {
		if shapeWitnessErasedPosition(object, i) {
			delta--
		}
	}

	return delta
}

// shapeWitnessKeptPosition is the position a declaration's Go type parameter i takes among its C# ones: the witnesses
// follow the Go parameters, and each erased pointer-method parameter before i leaves no place.
func shapeWitnessKeptPosition(object types.Object, i int) int {
	position := i

	for j := range i {
		if shapeWitnessErasedPosition(object, j) {
			position--
		}
	}

	return position
}

// shapeWitnessSameLayout reports whether two generic declarations place their shape-witness parameters alike: neither
// carries one, or both carry witnesses at the same Go positions, for the same constraint, forwarding into the same
// families, so the C# type-parameter list of one corresponds to the other's position by position.
func shapeWitnessSameLayout(a, b types.Object) bool {
	declA, declB := shapeWitnessDeclFor(a), shapeWitnessDeclFor(b)
	carriesA, carriesB := declA != nil && declA.carrier, declB != nil && declB.carrier

	if !carriesA || !carriesB {
		return carriesA == carriesB
	}

	if !slices.Equal(declA.indices(), declB.indices()) {
		return false
	}

	for _, i := range declA.indices() {
		constraintA, constraintB := shapeWitnessNamedConstraint(declA.tps[i]), shapeWitnessNamedConstraint(declB.tps[i])

		if constraintA == nil || constraintB == nil || constraintA.Origin().Obj() != constraintB.Origin().Obj() {
			return false
		}

		extrasA, extrasB := declA.extras[i], declB.extras[i]

		if len(extrasA) != len(extrasB) {
			return false
		}

		for j := range extrasA {
			if extrasA[j].key != extrasB[j].key {
				return false
			}
		}
	}

	return true
}

// shapeWitnessOwnsTypeParam reports whether tp is one of a selected declaration's WITNESSED type parameters, as its
// syntax spells it (own is the list that syntax declares: a method's receiver type parameters, for one).
func shapeWitnessOwnsTypeParam(decl *shapeWitnessDecl, own []*types.TypeParam, tp *types.TypeParam) bool {
	for j := range decl.tps {
		if j < len(own) && own[j] == tp {
			return true
		}
	}

	return false
}

// shapeWitnessKeptClause reports whether position i of the generic origin names keeps a NOMINAL C# clause -- a method-set
// constraint the emission writes as `where U : I` -- and is not witnessed, with the constraint for the diagnostic. A
// function's clause is kept only where its body needs it (methodSetConstraintNeeded); a type's always is.
func (v *Visitor) shapeWitnessKeptClause(origin types.Object, i int, selection map[types.Object]*shapeWitnessDecl) (types.Type, bool) {
	decl := selection[origin]

	if decl == nil {
		decl = shapeWitnessDeclFor(origin) // another package's, as its own conversion selects it
	}

	if decl != nil && decl.tps[i] != nil {
		return nil, false
	}

	var typeParams *types.TypeParamList
	fn, isFunc := origin.(*types.Func)

	if isFunc {
		typeParams = fn.Type().(*types.Signature).TypeParams()
	} else if typeName, ok := origin.(*types.TypeName); ok {
		if named, ok := typeName.Type().(*types.Named); ok {
			typeParams = named.TypeParams()
		}
	}

	if typeParams == nil || i >= typeParams.Len() {
		return nil, false
	}

	constraint := typeParams.At(i).Constraint()
	iface, ok := constraint.Underlying().(*types.Interface)

	if !ok || iface.NumMethods() == 0 {
		return nil, false
	}

	if isFunc && !v.methodSetConstraintNeeded(fn, i) {
		return nil, false
	}

	return constraint, true
}

// shapeWitnessHandsToKeptClause reports whether decl hands its type parameter tp to a generic whose C# clause stays there
// whatever this package selects: one of another package that is not called with the interface form, or an unexported
// interface's here (`func Arg[W wrap[T], T Word]` over `type wrap[T Value] interface{ … }`). An exported interface drops its
// clause where another package's pointer would be refused, as the selection does (shapeWitnessRefusedAcross).
func (v *Visitor) shapeWitnessHandsToKeptClause(pkg *packages.Package, decl *ast.FuncDecl, tp *types.TypeParam) bool {
	found, saved := false, v.pkg
	v.pkg = pkg.Types
	defer func() { v.pkg = saved }()

	ast.Inspect(decl, func(n ast.Node) bool {
		ident, ok := n.(*ast.Ident)

		if !ok || found {
			return !found
		}

		instance, ok := pkg.TypesInfo.Instances[ident]
		origin := shapeWitnessOrigin(pkg.TypesInfo, ident)

		if !ok || instance.TypeArgs == nil || origin == nil || origin.Pkg() == pkg.Types && !types.IsInterface(origin.Type()) {
			return true
		}

		var interfaceForm map[int]types.Type

		if fn, isFunc := origin.(*types.Func); isFunc {
			interfaceForm = v.foreignValuePositionsIn(fn, instance, func(other *types.TypeParam) bool { return other == tp })
		}

		for i := range instance.TypeArgs.Len() {
			if types.Unalias(instance.TypeArgs.At(i)) == types.Type(tp) && interfaceForm[i] == nil {
				_, kept := v.shapeWitnessKeptClause(origin, i, nil)
				found = found || kept && !shapeWitnessInterfaceDropsClause(pkg, origin, i)
			}
		}

		return !found
	})

	return found
}

// shapeWitnessInterfaceDropsClause reports whether origin is an exported interface of pkg whose parameter i the selection
// takes from the declaration alone.
func shapeWitnessInterfaceDropsClause(pkg *packages.Package, origin types.Object, i int) bool {
	named, ok := types.Unalias(origin.Type()).(*types.Named)

	if !ok || origin.Pkg() != pkg.Types || !origin.Exported() || named.TypeParams().Len() <= i {
		return false
	}

	tp := named.TypeParams().At(i)
	return (shapeWitnessConstraint(tp) || shapeWitnessForeignConstraint(tp)) && shapeWitnessRefusedAcross(map[int]*types.TypeParam{i: tp})
}

// shapeWitnessNameable reports whether package pkg's assembly can NAME the type obj declares, so a pair witness for it can
// be emitted there: obj is pkg's own, or a package-level type of another package, whose assembly pkg's closure references,
// since the type reached pkg's syntax. An unexported one reached it through an exported declaration, `func Plains() []*plain` or an
// alias (urfave/cli v3's `type StringFlag = FlagBase[string, StringConfig, stringValue]`), and its package's own conversion
// declares each type of such a declaration public (collectPublicizedTypes). A type declared in a function of another package has
// no name that this one knows.
func shapeWitnessNameable(obj types.Object, pkg *types.Package) bool {
	if obj.Pkg() == nil || pkg == nil {
		return false
	}

	return obj.Pkg().Path() == pkg.Path() || obj.Exported() || obj.Parent() == obj.Pkg().Scope()
}

// shapeWitnessOfNoName reports whether a type argument is a struct without a name, or a pointer to one: `struct{ lib.Namer }`. Its
// lift is a C# type that the call can name, and no pair names it, so it takes the constraint's dynamic witness, which binds
// the methods it promotes.
func shapeWitnessOfNoName(arg types.Type) bool {
	if pointer, ok := types.Unalias(arg).(*types.Pointer); ok {
		arg = pointer.Elem()
	}

	_, ok := types.Unalias(arg).(*types.Struct)

	return ok
}

// shapeWitnessTypeNameable reports whether pkg can name every defined type t is written with, its type arguments at any
// depth included (`lib.Last[string]`, but not `lib.Last[lib.hidden]`, which only inference reaches).
func shapeWitnessTypeNameable(t types.Type, pkg *types.Package) bool {
	switch x := types.Unalias(t).(type) {
	case *types.Named:
		if x.Obj().Pkg() != nil && !shapeWitnessNameable(x.Obj(), pkg) {
			return false
		}

		for i := range x.TypeArgs().Len() {
			if !shapeWitnessTypeNameable(x.TypeArgs().At(i), pkg) {
				return false
			}
		}
	case *types.Pointer:
		return shapeWitnessTypeNameable(x.Elem(), pkg)
	case *types.Slice:
		return shapeWitnessTypeNameable(x.Elem(), pkg)
	case *types.Array:
		return shapeWitnessTypeNameable(x.Elem(), pkg)
	case *types.Chan:
		return shapeWitnessTypeNameable(x.Elem(), pkg)
	case *types.Map:
		return shapeWitnessTypeNameable(x.Key(), pkg) && shapeWitnessTypeNameable(x.Elem(), pkg)
	}

	return true
}

// shapeWitnessNamesOwnType reports whether a type argument is a defined type or a pointer to one, whose witness is that
// type's own whatever type arguments it takes itself.
func shapeWitnessNamesOwnType(arg types.Type) bool {
	arg = types.Unalias(arg)

	if pointer, ok := arg.(*types.Pointer); ok {
		arg = types.Unalias(pointer.Elem())
	}

	_, ok := arg.(*types.Named)

	return ok
}

// shapeWitnessPackagePath is the import path a refusal names an interface with, `builtin` for the predeclared error.
func shapeWitnessPackagePath(obj types.Object) string {
	if obj.Pkg() == nil {
		return "builtin"
	}

	return obj.Pkg().Path()
}

// shapeWitnessElemName is a pair witness's leading name for its element: the type's own name in its own package, and
// `<package>ꓸ<type>` (TypeAliasDot, the converter's imported-type alias spelling, `ecdhꓸCurve`) for another package's.
// Go accepts a type of this package spelled that way; go2cs refuses it (GO2CS2015, ꓸ being a marker letter), and
// shapeWitnessPairOwners refuses first any pair two elements would share, such as a local type beside the foreign one. Where
// pkg imports two packages of one name that both declare the type, the import path stands for the package
// (`example_com_b_apiꓸObject`). An importer that names pkg's witness reads the same from pkg's imports.
func shapeWitnessElemName(obj types.Object, pkg *types.Package) string {
	name := getSanitizedIdentifier(obj.Name())

	if obj.Pkg() == nil || pkg == nil || obj.Pkg().Path() == pkg.Path() {
		return name
	}

	for _, imported := range pkg.Imports() {
		if imported.Name() != obj.Pkg().Name() || imported.Path() == obj.Pkg().Path() {
			continue
		}

		if _, isType := imported.Scope().Lookup(obj.Name()).(*types.TypeName); isType {
			return pathIdentifier(obj.Pkg().Path()) + TypeAliasDot + name
		}
	}

	return getSanitizedIdentifier(obj.Pkg().Name()) + TypeAliasDot + name
}

// pathIdentifier spells an import path as an identifier: each character that is no letter or digit becomes `_`.
func pathIdentifier(path string) string {
	name := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}

		return '_'
	}, path)

	if startsWithDigit(name) {
		name = "_" + name
	}

	return name
}

// shapeWitnessAccess is the C# accessibility a witness declaration over a type takes: the type's own as EMITTED, so an
// unexported constraint an exported declaration names (gen's `wrap`, publicized beside `Deref`) gives a public witness
// that declaration can name, and a witness never names a type less accessible than itself.
func shapeWitnessAccess(obj types.Object) string {
	if obj.Exported() || obj.Pkg() == nil || packagePublicizedTypes[obj] {
		return "public"
	}

	return "internal"
}

// collectShapeWitnessConstraintTypes publicizes the constraints a public carrier's witness parameters name: its own, and
// those of its extra families that this package declares (`Total[S Both]` building a `pile[S]` in its body, over an
// unexported `narrow`, reads `where SΔnarrow : struct, narrowΔshape<S>`). C# requires each to be at least as accessible
// as the carrier (CS0703). A constraint written in place publicizes its lift, which its witness IΔshapeOf names.
func collectShapeWitnessConstraintTypes() {
	publicize := func(constraint *types.Named, home *types.Package) {
		if constraint == nil || home == nil {
			return
		}

		obj := constraint.Origin().Obj()

		if obj.Pkg() == nil || obj.Pkg().Path() != home.Path() {
			return
		}

		if !obj.Exported() {
			packagePublicizedTypes[obj] = true
		}

		for tp, view := range shapeWitnessInlineConstraints {
			if iface, ok := tp.Constraint().(*types.Interface); ok && view.Origin().Obj() == obj {
				packagePublicizedLiftedTypes[iface] = true
			}
		}
	}

	for object, decl := range shapeWitnessDecls {
		if !decl.carrier || shapeWitnessAccess(object) != "public" {
			continue
		}

		for i, tp := range decl.tps {
			publicize(shapeWitnessNamedConstraint(tp), object.Pkg())

			for _, extra := range decl.extras[i] {
				if extra.home.Path() == object.Pkg().Path() {
					publicize(extra.constraint, object.Pkg())
				}
			}
		}
	}
}

// namedRendersResolved reports whether a written instantiation of named must render from the RESOLVED type rather than
// the AST: a constraint-proxy argument (namedHasConstraintProxy), a shape-witness carrier, whose witness arguments
// appear nowhere in the Go syntax (`Ptr[void]{}` is `new Ptr<@void, ValueΔshapeOf<@void>>()`), or a selected type whose
// pointer-method parameter is erased, so the syntax names an argument the C# type does not have
// (`Box[T, *T]{…}` is `new Box<T>(…)`).
func (v *Visitor) namedRendersResolved(named *types.Named) bool {
	if v.namedHasConstraintProxy(named) {
		return true
	}

	if named == nil || named.TypeArgs() == nil {
		return false
	}

	origin := named.Origin().Obj()

	if shapeWitnessArity(origin) > 0 {
		return true
	}

	for i := range named.TypeArgs().Len() {
		if shapeWitnessErasedPosition(origin, i) {
			return true
		}
	}

	return false
}

// shapeWitnessExplicitTypeArgs is the full rendered type-argument list of an explicit instantiation of a shape-witness
// FUNCTION (`FromLSPRange[*SourceFile]`, written arguments then witnesses), or nil when x names anything else.
func (v *Visitor) shapeWitnessExplicitTypeArgs(x ast.Expr) []string {
	funIdent := getCallFunIdent(x)

	if funIdent == nil {
		return nil
	}

	fn, ok := v.info.ObjectOf(funIdent).(*types.Func)

	if !ok || shapeWitnessArity(fn.Origin()) == 0 {
		return nil
	}

	instance, ok := v.info.Instances[funIdent]

	if !ok || instance.TypeArgs == nil {
		return nil
	}

	return v.renderedTypeArgs(funIdent, instance.TypeArgs)
}

// shapeWitnessInterfaceClauses are the clauses a generic interface's own type parameters need in its generic witness,
// which names the interface itself (`wrap[T Value]` needs ` where T : Value`), in package_info.cs's spelling. A type set
// (`Keyer[K cmp.Ordered]`) takes the clause the interface's declaration renders for it, its operators and `new()`; a
// constraint that declaration renders no clause for, `any` or `comparable`, has none here.
func (v *Visitor) shapeWitnessInterfaceClauses(named *types.Named) string {
	if named.TypeParams() == nil {
		return ""
	}

	var clauses []string
	declaredClauses := map[string]string{}
	_, declared := v.getGenericDefinition(named.Origin())

	for _, line := range strings.Split(declared, v.newline) {
		if name, _, ok := strings.Cut(strings.TrimPrefix(strings.TrimSpace(line), "where "), " : "); ok && strings.HasPrefix(strings.TrimSpace(line), "where ") {
			declaredClauses[name] = strings.TrimSpace(line)
		}
	}

	for i := range named.TypeParams().Len() {
		tp := named.TypeParams().At(i)

		if iface, ok := tp.Constraint().Underlying().(*types.Interface); !ok || !iface.IsMethodSet() || iface.NumMethods() == 0 {
			if clause := declaredClauses[getSanitizedIdentifier(tp.Obj().Name())]; clause != "" {
				clauses = append(clauses, " "+clause)
			}

			continue
		}

		constraint, ok := types.Unalias(tp.Constraint()).(*types.Named)

		if !ok {
			continue
		}

		// A selected interface dropped the clause, and its own users hand it a T that meets none.
		if shapeWitnessed(named.Origin().Obj(), i) {
			continue
		}

		clauses = append(clauses, fmt.Sprintf(" where %s : %s", getSanitizedIdentifier(tp.Obj().Name()), v.shapeWitnessDeclType(constraint)))
	}

	return strings.Join(clauses, "")
}

// refuseShapeWitnessTestDivergence refuses, in a -tests variant, a production declaration whose selection the package's
// _test.go files change (finding 6): an unexported declaration a test alone instantiates with a pointer is witnessed in
// the variant and not in production, so the test files would name a witness arity the compiled production declaration
// does not have. Master refuses such a row by name (GO2CS2005), so this one does too. A production conversion has no
// test files, and returns nil.
func refuseShapeWitnessTestDivergence(pkg *packages.Package, variant map[types.Object]*shapeWitnessDecl) *shapeWitnessRefusal {
	if pkg.TypesInfo == nil || pkg.Fset == nil {
		return nil
	}

	isTestFile := func(pos token.Pos) bool {
		return strings.HasSuffix(pkg.Fset.Position(pos).Filename, "_test.go")
	}

	hasTests := false

	for _, file := range pkg.Syntax {
		if isTestFile(file.Pos()) {
			hasTests = true
			break
		}
	}

	if !hasTests {
		return nil
	}

	production := computeShapeWitnessSelectionFiles(pkg, func(file *ast.File) bool { return !isTestFile(file.Pos()) })

	describe := func(decl *shapeWitnessDecl) string {
		if decl == nil {
			return "not witnessed"
		}

		names := make([]string, 0, len(decl.tps))

		for _, i := range decl.indices() {
			names = append(names, decl.tps[i].Obj().Name())
		}

		for _, i := range decl.indices() {
			for _, extra := range decl.extras[i] {
				names = append(names, decl.tps[i].Obj().Name()+" for "+extra.key)
			}
		}

		return fmt.Sprintf("witnessed at %s, carrier=%v", strings.Join(names, ", "), decl.carrier)
	}

	objects := map[types.Object]bool{}

	for object := range variant {
		objects[object] = true
	}

	for object := range production {
		objects[object] = true
	}

	refusal := &shapeWitnessRefusal{pkgPath: pkg.PkgPath}

	for object := range objects {
		if isTestFile(object.Pos()) {
			continue
		}

		if p, t := describe(production[object]), describe(variant[object]); p != t {
			refusal.sites = append(refusal.sites, constraintProxyRefusalSite{
				position: pkg.Fset.Position(object.Pos()),
				text: fmt.Sprintf("the package's _test.go files change %s's shape-witness selection (production: %s; with the tests: %s); the tests compile against the production declaration, which is emitted once",
					object.Name(), p, t),
			})
		}
	}

	if len(refusal.sites) == 0 {
		return nil
	}

	sort.Slice(refusal.sites, func(a, b int) bool {
		if refusal.sites[a].position.Filename != refusal.sites[b].position.Filename {
			return refusal.sites[a].position.Filename < refusal.sites[b].position.Filename
		}

		return refusal.sites[a].position.Line < refusal.sites[b].position.Line
	})

	return refusal
}

// shapeWitnessReceiverTypeParamOwners maps each receiver type parameter of a method of a generic type to that type.
func shapeWitnessReceiverTypeParamOwners(pkg *packages.Package) map[*types.TypeParam]types.Object {
	owners := map[*types.TypeParam]types.Object{}

	for _, file := range pkg.Syntax {
		for _, decl := range file.Decls {
			funcDecl, ok := decl.(*ast.FuncDecl)

			if !ok || funcDecl.Recv == nil {
				continue
			}

			fn, ok := pkg.TypesInfo.Defs[funcDecl.Name].(*types.Func)

			if !ok {
				continue
			}

			sig := fn.Signature()
			owner := shapeWitnessReceiverNamed(sig.Recv().Type())

			if owner == nil || sig.RecvTypeParams() == nil {
				continue
			}

			for i := range sig.RecvTypeParams().Len() {
				owners[sig.RecvTypeParams().At(i)] = owner
			}
		}
	}

	return owners
}

// shapeWitnessDeclOwning is the selected declaration whose witnessed position tp is: by identity for a function's or a
// type's own list, and for a generic type's method, whose receiver list declares copies of the type's parameters, the
// receiver's own type at the same position. A receiver of a type that is not selected owns nothing, so its pointer-method
// parameter stays itself, as the type declares it, whatever another declaration's same-named parameter is (P3, SF2 on
// the class-B fold). Only a pointer-method parameter is asked about (typeParamErased), so a miss costs nothing elsewhere.
func shapeWitnessDeclOwning(tp *types.TypeParam) *shapeWitnessDecl {
	if _, ok := pointerMethodCore(tp); !ok {
		return nil
	}

	for _, decl := range shapeWitnessDecls {
		for _, selected := range decl.tps {
			if selected == tp {
				return decl
			}
		}
	}

	if owner, ok := shapeWitnessReceiverOwners[tp]; ok {
		if decl := shapeWitnessDecls[owner]; decl != nil {
			if selected := decl.tps[tp.Index()]; selected != nil {
				if _, ok := pointerMethodCore(selected); ok {
					return decl
				}
			}
		}

		return nil
	}

	// A receiver parameter from syntax the map did not read: the selected generic TYPE whose list holds the same name at
	// the same position, never a function's.
	for _, decl := range shapeWitnessDecls {
		if _, isType := decl.obj.(*types.TypeName); !isType {
			continue
		}

		for _, selected := range decl.tps {
			if selected.Obj().Name() == tp.Obj().Name() && selected.Index() == tp.Index() && selected.Obj().Pkg() == tp.Obj().Pkg() {
				if _, ok := pointerMethodCore(selected); ok {
					return decl
				}
			}
		}
	}

	return nil
}

// shapeWitnessErasedPosition reports whether position i of origin's type-argument list is an erased pointer-method
// parameter, which its witness replaces: an instantiation then omits the argument (`Box[Label, *Label]` is
// `Box<Label, LabelжSetterΔshape>`).
func shapeWitnessErasedPosition(origin types.Object, i int) bool {
	decl := shapeWitnessDeclFor(origin)

	if decl == nil || decl.tps[i] == nil {
		return false
	}

	_, ok := pointerMethodCore(decl.tps[i])
	return ok
}

// goTypeArgsAttr is the [GoTypeArgs] stamp of a generic named type declared through the pointer-method idiom, or "".
// Its C# type does not spell Go's type arguments: an erased parameter is dropped (`Tagged<T>`) or held by a shape
// witness (`Box<T, PTΔSetter>`), so golib would print `Box[main.Label,main.LabelжSetterΔshape]` where Go prints
// `Box[main.Label,*main.Label]`, and a carrier's witness parameter is not one of Go's arguments either. The stamp
// lists Go's parameters in order, each a C# type parameter by its emitted name or, for an erased one, a pointer to
// its element's (`[GoTypeArgs("T", "*T")]`), and golib builds the name from it.
func (v *Visitor) goTypeArgsAttr(identType types.Type) string {
	named, ok := types.Unalias(identType).(*types.Named)

	if !ok || named.TypeParams().Len() == 0 {
		return ""
	}

	typeParams := named.TypeParams()
	witness := v.shapeWitnessDeclOfList(named, nil, typeParams)

	if witness == nil {
		return ""
	}

	csName := func(typeParam *types.TypeParam) string {
		name := typeParam.Obj().Name()

		if csReservedTypeNames.Contains(name) {
			name = getSanitizedIdentifier(name)
		}

		return name
	}

	args := make([]string, typeParams.Len())
	erased := false

	for i := range typeParams.Len() {
		typeParam := typeParams.At(i)
		args[i] = strconv.Quote(csName(typeParam))

		if witness.tps[i] == nil {
			continue
		}

		pointer, ok := pointerMethodCore(typeParam)

		if !ok {
			continue
		}

		elem, ok := types.Unalias(pointer.Elem()).(*types.TypeParam)

		if !ok || elem.Index() >= typeParams.Len() || typeParams.At(elem.Index()) != elem || witness.tps[elem.Index()] != nil {
			return ""
		}

		args[i] = strconv.Quote("*" + csName(elem))
		erased = true
	}

	// A CARRIER (a type whose own methods call T's) gains a witness type parameter after Go's own, which golib would
	// otherwise print as an argument: `Funcs[*pod]` is `Funcs<ж<pod>, podжAgentΔshape>`.
	if !erased && !witness.carrier {
		return ""
	}

	return fmt.Sprintf("[GoTypeArgs(%s)] ", strings.Join(args, ", "))
}

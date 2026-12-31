// structLoadCycleRefusal.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The refusal BY NAME of a struct .NET cannot load: one that reaches itself by value through another struct and a
// generic struct. Go allows it -- a slice or map holds its elements by reference -- and the shape is ordinary
// (`type Node struct{ kids Nodes }` with `type Nodes []Node`; protobuf's filedesc Message, MessageL1 and Messages).
// go2cs emits a struct as a C# struct, a named slice, map, array, channel or basic type as a struct wrapper, and an
// unnamed slice, array, map or channel as golib's generic STRUCT slice<T>, array<T>, map<K,V> or channel<T>. .NET's
// type loader refuses such a cycle with a TypeLoadException that names no reason, when the type first loads, which for
// a converted package is its first use: protobuf died in package initialization, before main.
//
// The loader's rule, measured one shape per process on .NET 10.0.11 and .NET 11.0 RC3 alike (dotnet/runtime#130068,
// open, milestone Future, collects the reports): while a value type X loads, each instance field's DECLARED type is
// checked against the types being loaded, a generic one by its instantiation (Expected[C] loading does not make
// Expected[bool] one of them; namedKey). A field whose type names one of them other than X itself --
// directly, or as a type argument of a generic value type, descending through generic value-type arguments but not
// into a class's or an array's -- throws. Instantiation is the trigger, not layout: a generic struct that stores no T
// at all throws the same. The field's value-type components are then loaded in turn. So a struct reaching ONLY ITSELF
// through generics loads (`type S struct{ kids []S }`, `kids Wrap[S]` with `type Wrap[T any] struct{ items []T }`),
// and a pointer, interface or func anywhere on the path makes the link a reference. simulateLoad is that rule over the
// Go types, one fresh load per type the package declares.
//
// go2cs-gen already holds two shapes by reference: a named map whose value reaches the map itself by value keeps its
// map in a holder class (TypeGenerator.MapValueContainsSelf, behavioral SelfContainingMapHolder), and a named array
// always keeps its value in a StrongBox (InheritedTypeTemplate.UsesHolder), so neither has a by-value field here. The
// cure for the rest is a non-generic layout twin of the slice, array, map or channel that closes the cycle
// (structTwinFieldsOf, structTwinEmission.go): a field of any struct, or a named slice or channel type's own value.
// A field whose type is a generic type is stored as that type over a stand-in (structStandIn.go). What neither cures is refused
// rather than written to fail at load.

package main

import (
	"fmt"
	"go/token"
	"go/types"
	"reflect"
	"sort"
	"strings"
	"sync"

	"golang.org/x/tools/go/packages"
)

// structLoadCycleSite is one refused cycle.
type structLoadCycleSite struct {
	position token.Position
	text     string
}

// structLoadCycleRefusal is the error refuseStructLoadCycles returns: one canonical diagnostic per cycle.
type structLoadCycleRefusal struct {
	pkgPath string
	sites   []structLoadCycleSite
}

func (refusal *structLoadCycleRefusal) Error() string {
	return fmt.Sprintf("package %s declares a struct .NET cannot load, one that reaches itself through another struct and a generic struct (%d cycle(s)); see the %s diagnostics",
		refusal.pkgPath, len(refusal.sites), diagnosticStructLoadCycleRefused)
}

// report prints each refused cycle as a canonical diagnostic.
func (refusal *structLoadCycleRefusal) report() {
	for _, site := range refusal.sites {
		reportDiagnostic(site.position.String(), diagnosticStructLoadCycleRefused, site.text)
	}
}

// loadField is one by-value field of a type being loaded: its declared (open) type, which the loader checks, and its
// type in the instantiation being loaded, whose value-type components load next. A named non-struct type is a struct
// wrapper whose one field is its underlying type; name is then empty.
type loadField struct {
	owner       types.Type
	name        string
	open, subst types.Type
	pos         token.Pos
	embedded    bool
}

// loadFrame is one type on the simulated loader's stack.
type loadFrame struct {
	key any
	t   types.Type
}

// loadCycle is a refused load: the stack from the type a field names back to the type declaring that field.
type loadCycle struct {
	members []loadFrame
}

type loadSimulation struct {
	stack  []loadFrame
	on     map[any]int
	loaded map[any]bool
	found  *loadCycle
	twins  map[twinFieldKey]fieldTwin
}

// fields is loadFields less the fields stored as golib's cells: a cell is a non-generic struct, so the loader neither
// checks nor loads anything through it. A field stored as its generic type over a stand-in loads as that type.
func (sim *loadSimulation) fields(t types.Type) []loadField {
	fields := loadFields(t)

	if len(sim.twins) == 0 {
		return fields
	}

	kept := fields[:0:0]

	for _, field := range fields {
		twin, stored := sim.twins[twinKeyOf(field)]

		if stored && twin.standIn == nil {
			continue
		}

		if stored {
			field.open, field.subst = twin.standIn, twin.standIn
		}

		kept = append(kept, field)
	}

	return kept
}

// valueKey names the C# value type a Go type emits as, as the loader keys a pending load: a named type by its
// instantiation (namedKey), or an anonymous struct by its lift. ok is false for a reference (pointer, interface, func,
// unsafe.Pointer) and for golib's own generic structs, which declare no field that names a type argument by value and
// so never close a cycle themselves.
func valueKey(t types.Type) (any, bool) {
	switch u := types.Unalias(t).(type) {
	case *types.Named:
		if !namedIsValue(u) {
			return nil, false
		}

		return namedKey(u), true
	case *types.Struct:
		return "struct " + types.TypeString(u, nil), true
	}

	return nil, false
}

// instanceKey names one instantiation of a generic type, by its origin and its type arguments.
type instanceKey struct {
	origin *types.TypeName
	args   string
}

// namedKey names a named type as the loader keys its pending load. A type declared without type parameters, and a
// generic type instantiated with its own (a root's declared form, or GA[T] inside GB[T] when GA's T is the T on the
// stack), is its declaration. Any other instantiation is its own type: Expected[C] loading does not make
// Expected[bool] one of the types being loaded (measured: each loads, while a true cycle through either still throws).
// Type parameters are named by their names, which can only conflate two instantiations, never part one.
func namedKey(n *types.Named) any {
	origin := n.Origin()
	args := n.TypeArgs()

	if args.Len() == 0 || isIdentityInstance(n) {
		return origin.Obj()
	}

	parts := make([]string, args.Len())

	for i := range args.Len() {
		parts[i] = types.TypeString(args.At(i), nil)
	}

	return instanceKey{origin: origin.Obj(), args: strings.Join(parts, ", ")}
}

// isIdentityInstance reports whether n is its generic origin instantiated with the origin's own type parameters.
func isIdentityInstance(n *types.Named) bool {
	params, args := n.Origin().TypeParams(), n.TypeArgs()

	if params.Len() != args.Len() {
		return false
	}

	for i := range args.Len() {
		if p, ok := args.At(i).(*types.TypeParam); !ok || p != params.At(i) {
			return false
		}
	}

	return true
}

// keyTypeName is the declaration a load key names: a named type's, or a generic instantiation's origin; nil for an
// anonymous struct.
func keyTypeName(key any) *types.TypeName {
	switch k := key.(type) {
	case *types.TypeName:
		return k
	case instanceKey:
		return k.origin
	}

	return nil
}

// namedIsValue reports whether a named type emits as a C# value type: a struct, or a struct wrapper.
func namedIsValue(n *types.Named) bool {
	switch u := n.Underlying().(type) {
	case *types.Interface, *types.Pointer, *types.Signature:
		return false
	case *types.Basic:
		return u.Kind() != types.UnsafePointer
	}

	return true
}

// mapHeldByReference mirrors go2cs-gen's MapValueContainsSelf: a named map whose VALUE reaches the map itself by value,
// through struct fields, slice/array/map type arguments and named types' definitions, holds its map in a reference
// holder, so its wrapper has no by-value field. A channel, pointer, interface or func ends the walk.
func mapHeldByReference(n *types.Named) bool {
	m, ok := n.Origin().Underlying().(*types.Map)

	if !ok {
		return false
	}

	self := n.Origin().Obj()
	seen := map[types.Type]bool{}

	var reaches func(t types.Type) bool

	reaches = func(t types.Type) bool {
		switch u := types.Unalias(t).(type) {
		case *types.Named:
			if u.Origin().Obj() == self {
				return true
			}

			if seen[u] {
				return false
			}

			seen[u] = true

			for arg := range u.TypeArgs().Types() {
				if reaches(arg) {
					return true
				}
			}

			return reaches(u.Underlying())
		case *types.Struct:
			for field := range u.Fields() {
				if reaches(field.Type()) {
					return true
				}
			}
		case *types.Slice:
			return reaches(u.Elem())
		case *types.Array:
			return reaches(u.Elem())
		case *types.Map:
			return reaches(u.Key()) || reaches(u.Elem())
		}

		return false
	}

	return reaches(m.Elem())
}

// loadFields lists the by-value fields of a value type, in its declared and its instantiated form.
func loadFields(t types.Type) []loadField {
	switch u := types.Unalias(t).(type) {
	case *types.Named:
		origin := u.Origin()

		// go2cs-gen holds a named array's value in a StrongBox class (InheritedTypeTemplate.UsesHolder) and a named map
		// whose value reaches the map itself in a holder class too: either wrapper's one field is a reference.
		if _, isArray := origin.Underlying().(*types.Array); isArray || mapHeldByReference(origin) {
			return nil
		}

		open, subst := origin.Underlying(), u.Underlying()

		if openStruct, ok := open.(*types.Struct); ok {
			substStruct := subst.(*types.Struct)
			fields := make([]loadField, 0, openStruct.NumFields())

			for i := range openStruct.NumFields() {
				fields = append(fields, loadField{owner: origin, name: loadFieldName(openStruct.Field(i).Name(), i),
					open: openStruct.Field(i).Type(), subst: substStruct.Field(i).Type(), pos: openStruct.Field(i).Pos(), embedded: openStruct.Field(i).Embedded()})
			}

			return fields
		}

		return []loadField{{owner: origin, open: open, subst: subst, pos: origin.Obj().Pos()}}
	case *types.Struct:
		fields := make([]loadField, 0, u.NumFields())

		for i := range u.NumFields() {
			field := u.Field(i)
			fields = append(fields, loadField{owner: u, name: loadFieldName(field.Name(), i), open: field.Type(), subst: field.Type(), pos: field.Pos(), embedded: field.Embedded()})
		}

		return fields
	}

	return nil
}

// loadFieldName names a struct's i-th field: its Go name, or `_#2` for a blank one, since a struct can have several.
func loadFieldName(name string, i int) string {
	if name == "_" {
		return fmt.Sprintf("_#%d", i)
	}

	return name
}

// mentionedValueTypes appends the value types a declared field type names, as the loader reads its signature: the
// type itself, and the type arguments of a generic value type, descending through value types only. Which parts are
// read is the DECLARED (open) type's shape -- a type parameter names nothing -- and each part is keyed as its
// counterpart in the instantiation being loaded (subst), so Expected[T] read while Expected[C] loads names Expected[C].
func mentionedValueTypes(open, subst types.Type, out *[]any) {
	switch u := types.Unalias(open).(type) {
	case *types.Named:
		if !namedIsValue(u) {
			return
		}

		s, ok := types.Unalias(subst).(*types.Named)

		if !ok || s.TypeArgs().Len() != u.TypeArgs().Len() {
			s = u
		}

		*out = append(*out, namedKey(s))

		for i := range u.TypeArgs().Len() {
			mentionedValueTypes(u.TypeArgs().At(i), s.TypeArgs().At(i), out)
		}
	case *types.Struct:
		key, _ := valueKey(sameKind(u, subst))
		*out = append(*out, key)
	case *types.Slice:
		mentionedValueTypes(u.Elem(), sameKind(u, subst).(*types.Slice).Elem(), out)
	case *types.Array:
		mentionedValueTypes(u.Elem(), sameKind(u, subst).(*types.Array).Elem(), out)
	case *types.Chan:
		mentionedValueTypes(u.Elem(), sameKind(u, subst).(*types.Chan).Elem(), out)
	case *types.Map:
		s := sameKind(u, subst).(*types.Map)
		mentionedValueTypes(u.Key(), s.Key(), out)
		mentionedValueTypes(u.Elem(), s.Elem(), out)
	}
}

// sameKind is subst when it is the same kind of type as open, its declared counterpart, else open itself: substitution
// replaces type parameters only, so the two agree wherever open is not one.
func sameKind(open, subst types.Type) types.Type {
	s := types.Unalias(subst)

	if s != nil && reflect.TypeOf(s) == reflect.TypeOf(open) {
		return s
	}

	return open
}

// valueComponents appends the value types loading a field of type t loads in turn: t itself when it is a value
// definition, and the value-type arguments of any generic value type it is or holds.
func valueComponents(t types.Type, out *[]types.Type) {
	switch u := types.Unalias(t).(type) {
	case *types.Named:
		if !namedIsValue(u) {
			return
		}

		*out = append(*out, u)

		for arg := range u.TypeArgs().Types() {
			valueComponents(arg, out)
		}
	case *types.Struct:
		*out = append(*out, u)
	case *types.Slice:
		valueComponents(u.Elem(), out)
	case *types.Array:
		valueComponents(u.Elem(), out)
	case *types.Chan:
		valueComponents(u.Elem(), out)
	case *types.Map:
		valueComponents(u.Key(), out)
		valueComponents(u.Elem(), out)
	}
}

// load simulates the loader loading t, stopping at the first refused field.
func (sim *loadSimulation) load(t types.Type) {
	key, ok := valueKey(t)

	if !ok {
		return
	}

	sim.on[key] = len(sim.stack)
	sim.stack = append(sim.stack, loadFrame{key: key, t: t})
	fields := sim.fields(t)

	for _, field := range fields {
		var mentioned []any
		mentionedValueTypes(field.open, field.subst, &mentioned)

		for _, m := range mentioned {
			if index, onStack := sim.on[m]; onStack && m != key {
				sim.found = &loadCycle{members: append([]loadFrame(nil), sim.stack[index:]...)}
				return
			}
		}
	}

	for _, field := range fields {
		var components []types.Type
		valueComponents(field.subst, &components)

		for _, component := range components {
			componentKey, ok := valueKey(component)

			if !ok {
				continue
			}

			if _, onStack := sim.on[componentKey]; onStack || sim.loaded[componentKey] {
				continue
			}

			sim.load(component)

			if sim.found != nil {
				return
			}
		}
	}

	sim.stack = sim.stack[:len(sim.stack)-1]
	delete(sim.on, key)
	sim.loaded[key] = true
}

// argumentValueTypes appends the value types a declared field type names THROUGH A TYPE ARGUMENT of a
// generic value type (golib's slice, array, map or channel, or an instantiated generic struct): the link the loader
// refuses, as opposed to the generic type's own definition.
func argumentValueTypes(open, subst types.Type, out *[]any) {
	switch u := types.Unalias(open).(type) {
	case *types.Named:
		s, ok := types.Unalias(subst).(*types.Named)

		if !ok || s.TypeArgs().Len() != u.TypeArgs().Len() {
			s = u
		}

		if namedIsValue(u) {
			for i := range u.TypeArgs().Len() {
				mentionedValueTypes(u.TypeArgs().At(i), s.TypeArgs().At(i), out)
			}
		}
	case *types.Slice:
		mentionedValueTypes(u.Elem(), sameKind(u, subst).(*types.Slice).Elem(), out)
	case *types.Array:
		mentionedValueTypes(u.Elem(), sameKind(u, subst).(*types.Array).Elem(), out)
	case *types.Chan:
		mentionedValueTypes(u.Elem(), sameKind(u, subst).(*types.Chan).Elem(), out)
	case *types.Map:
		s := sameKind(u, subst).(*types.Map)
		mentionedValueTypes(u.Key(), s.Key(), out)
		mentionedValueTypes(u.Elem(), s.Elem(), out)
	}
}

// isGenericInstance reports whether a frame's type is an instantiated generic type (Wrap[A]) rather than a type
// declared without type parameters, or a generic type loaded with its own (a declaration's root).
func isGenericInstance(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Origin().TypeParams().Len() > 0
}

// twinFieldKey names one value stored as a layout twin: a struct field, by its declaring type and its Go name, or a
// named slice or channel type's own value (its wrapper's m_value), by the named type and the empty name. The owner is
// a named type's *types.TypeName, or an anonymous struct's lift key (valueKey's "struct ..." string), so a field of a
// lifted anonymous struct is keyed by the one C# struct every occurrence lifts to.
type twinFieldKey struct {
	owner any
	name  string
}

func twinKeyOf(field loadField) twinFieldKey {
	switch owner := field.owner.(type) {
	case *types.Named:
		return twinFieldKey{owner: owner.Origin().Obj(), name: field.name}
	case *types.Struct:
		if key, ok := valueKey(owner); ok && field.name != "" {
			return twinFieldKey{owner: key, name: field.name}
		}
	}

	return twinFieldKey{}
}

// ownerName is a twin key's owner as the tests and diagnostics spell it.
func (key twinFieldKey) ownerName() string {
	if typeName, ok := key.owner.(*types.TypeName); ok {
		return typeName.Name()
	}

	return fmt.Sprint(key.owner)
}

// foundLoadCycle is one distinct refused cycle: its members, named by the non-generic ones.
type foundLoadCycle struct {
	root       *types.TypeName
	members    []loadFrame
	memberKeys map[any]bool
	names      []string
}

// structLoadRoots lists the value types a package declares, in source order: from the package's type-check info when
// it is the package being converted (function-local types included), else from its package scope.
func structLoadRoots(pkg *types.Package, info *types.Info) []*types.TypeName {
	var roots []*types.TypeName

	add := func(obj types.Object) {
		if typeName, ok := obj.(*types.TypeName); ok && !typeName.IsAlias() && typeName.Pkg() == pkg {
			if _, ok := valueKey(typeName.Type()); ok {
				roots = append(roots, typeName)
			}
		}
	}

	if info != nil {
		for _, obj := range info.Defs {
			add(obj)
		}
	} else {
		for _, name := range pkg.Scope().Names() {
			add(pkg.Scope().Lookup(name))
		}
	}

	sort.Slice(roots, func(i, j int) bool { return roots[i].Pos() < roots[j].Pos() })

	return roots
}

// findStructLoadCycles simulates one fresh load per root, with the given fields stored as twins, and returns each
// distinct cycle a type of the package declares.
func findStructLoadCycles(pkg *types.Package, roots []*types.TypeName, twins map[twinFieldKey]fieldTwin) []foundLoadCycle {
	qualifier := types.RelativeTo(pkg)
	seen := map[string]bool{}
	var cycles []foundLoadCycle

	for _, root := range roots {
		sim := &loadSimulation{on: map[any]int{}, loaded: map[any]bool{}, twins: twins}
		sim.load(root.Type())

		if sim.found == nil {
			continue
		}

		// The cycle is named by its non-generic members: loading from another root can pass through a generic struct's
		// instantiation (B's Wrap[A] on the way to A), which is the same cycle. A cycle of generic types only (GA[T]
		// and GB[T]) is named by all of them.
		var names, genericNames []string
		memberKeys := map[any]bool{}
		declaredHere := false

		for _, member := range sim.found.members {
			memberKeys[member.key] = true
			name := types.TypeString(member.t, qualifier)

			if typeName := keyTypeName(member.key); typeName != nil {
				name = typeName.Name()
				declaredHere = declaredHere || typeName.Pkg() == pkg
			}

			if isGenericInstance(member.t) {
				genericNames = append(genericNames, name)
			} else {
				names = append(names, name)
			}
		}

		if len(names) == 0 {
			names = genericNames
		}

		sort.Strings(names)
		cycleID := strings.Join(names, "|")

		if !declaredHere || seen[cycleID] {
			continue
		}

		seen[cycleID] = true
		cycles = append(cycles, foundLoadCycle{root: root, members: sim.found.members, memberKeys: memberKeys, names: names})
	}

	return cycles
}

// twinEligible reports whether a value closing a cycle is stored as a layout twin, when its declared type is golib's
// slice, array, map or channel naming a cycle member through its type argument:
//   - a field of a struct the package declares, generic or not (O2a, O2b), or of an anonymous struct, whose lift is a
//     declared C# struct;
//   - a named slice or channel type's own value, its wrapper's m_value (O2b). A named map in a cycle already holds its
//     map by reference (mapHeldByReference), and a named array always does (loadFields).
//
// A field whose declared type is a generic type (`kids Wrap[A]`) is stored as that type over a stand-in (structStandIn.go). An
// EMBEDDED one stays refused: go2cs-gen promotes through a field of the embed's own type.
func twinEligible(pkg *types.Package, field loadField, memberKeys map[any]bool) bool {
	switch owner := field.owner.(type) {
	case *types.Named:
		if owner.Obj().Pkg() != pkg {
			return false
		}

		switch owner.Underlying().(type) {
		case *types.Struct:
			if field.name == "" {
				return false
			}
		case *types.Slice, *types.Chan:
			if field.name != "" {
				return false
			}
		default:
			return false
		}
	case *types.Struct:
		if field.name == "" {
			return false
		}
	default:
		return false
	}

	switch open := types.Unalias(field.open).(type) {
	case *types.Slice, *types.Array, *types.Map, *types.Chan:
	case *types.Named:
		if open.TypeArgs().Len() == 0 || field.embedded {
			return false
		}
	default:
		return false
	}

	var mentioned []any
	argumentValueTypes(field.open, field.subst, &mentioned)

	for _, m := range mentioned {
		if memberKeys[m] {
			return true
		}
	}

	return false
}

// structTwinFieldsCache holds each package's twin fields, computed once (structTwinFieldsOf).
var structTwinFieldsCache sync.Map

// resetStructTwinFields empties structTwinFieldsCache when a load begins. The cache is keyed by a load's own
// *types.Package, so no other load can hit an entry, and emptying it frees each package's twin set with the load
// it came from. It is not emptied per root (resetLoadScopedCaches): the roots of one load share its packages, and
// emptying it between them would change which answer, with or without a root's type-check info, a later root reads.
func resetStructTwinFields() {
	structTwinFieldsCache.Clear()
}

// structTwinFieldsOf returns the fields of a package that are stored as layout twins: every eligible field closing a
// refused cycle, chosen to a fixpoint (twinning a field can expose no new cycle, but a cycle can close through more
// than one field). The package being converted passes its type-check info, so its function-local types count; a
// package read as an import passes nil.
func structTwinFieldsOf(pkg *types.Package, info *types.Info) map[twinFieldKey]fieldTwin {
	if pkg == nil {
		return nil
	}

	if cached, ok := structTwinFieldsCache.Load(pkg); ok {
		return cached.(map[twinFieldKey]fieldTwin)
	}

	roots := structLoadRoots(pkg, info)
	twins := map[twinFieldKey]fieldTwin{}

	for {
		added := 0

		for _, cycle := range findStructLoadCycles(pkg, roots, twins) {
			for _, member := range cycle.members {
				for _, field := range loadFields(member.t) {
					key := twinKeyOf(field)
					twin, stored := twins[key]

					if stored && twin.standIn == nil || !twinEligible(pkg, field, cycle.memberKeys) {
						continue
					}

					if _, isGeneric := types.Unalias(field.open).(*types.Named); !isGeneric {
						twins[key] = fieldTwin{}
						added++
						continue
					}

					// A second cycle through the field names more of its type arguments.
					if standIn := structStandIn(field, twin.standIn, cycle.memberKeys); standIn != nil {
						twins[key] = fieldTwin{standIn: standIn}
						added++
					}
				}
			}
		}

		if added == 0 {
			break
		}
	}

	actual, _ := structTwinFieldsCache.LoadOrStore(pkg, twins)

	return actual.(map[twinFieldKey]fieldTwin)
}

// isStructTwinField reports whether owner's field name is stored as a layout twin.
func isStructTwinField(current *types.Package, owner types.Type, name string) bool {
	_, ok := structTwinField(current, owner, name)
	return ok
}

// structTwinField is how owner's field name is stored, or false where it is stored as it is declared.
//
// owner is the declaring struct type (a named struct, or the anonymous struct a lift declares, whose twins the current
// package chose) or a named slice or channel type with the empty name, which asks about its own value.
func structTwinField(current *types.Package, owner types.Type, name string) (twin fieldTwin, ok bool) {
	switch o := types.Unalias(owner).(type) {
	case *types.Named:
		if o.Obj().Pkg() != nil {
			twin, ok = structTwinFieldsOf(o.Obj().Pkg(), nil)[twinFieldKey{owner: o.Origin().Obj(), name: name}]
		}
	case *types.Struct:
		if key, isValue := valueKey(o); isValue && current != nil && name != "" {
			twin, ok = structTwinFieldsOf(current, nil)[twinFieldKey{owner: key, name: name}]
		}
	}

	return twin, ok
}

// refuseStructLoadCycles finds every struct cycle the package declares that .NET cannot load, after the fields
// stored as layout twins are taken out. It returns nil when there is none.
func refuseStructLoadCycles(pkg *packages.Package) *structLoadCycleRefusal {
	if pkg == nil || pkg.Types == nil || pkg.TypesInfo == nil {
		return nil
	}

	twins := structTwinFieldsOf(pkg.Types, pkg.TypesInfo)
	qualifier := types.RelativeTo(pkg.Types)
	var sites []structLoadCycleSite

	for _, cycle := range findStructLoadCycles(pkg.Types, structLoadRoots(pkg.Types, pkg.TypesInfo), twins) {
		root, memberKeys, names := cycle.root, cycle.memberKeys, cycle.names
		sim := &loadSimulation{twins: twins}

		// The link to name is a field whose C# type is a generic struct naming a member through a type argument: the one
		// to change.
		var edge *loadField

		for _, member := range cycle.members {
			for _, field := range sim.fields(member.t) {
				var mentioned []any
				argumentValueTypes(field.open, field.subst, &mentioned)

				for _, m := range mentioned {
					if memberKeys[m] && (edge == nil || positionLess(pkg.Fset.Position(field.pos), pkg.Fset.Position(edge.pos))) {
						f := field
						edge = &f
						break
					}
				}
			}
		}

		position := pkg.Fset.Position(root.Pos())
		edgeText := "a field whose C# type is a generic struct"

		if edge != nil {
			position = pkg.Fset.Position(edge.pos)
			owner := types.TypeString(edge.owner, qualifier)

			if named, ok := edge.owner.(*types.Named); ok {
				owner = named.Obj().Name()
			}

			if edge.name != "" {
				name, _, _ := strings.Cut(edge.name, "#")
				edgeText = fmt.Sprintf("the field %s.%s (%s)", owner, name, types.TypeString(edge.open, qualifier))
			} else {
				edgeText = fmt.Sprintf("%s, a %s", owner, types.TypeString(edge.open, qualifier))
			}
		}

		if hop := genericStructHop(pkg.Types, edge); hop != "" {
			// The hop is named as the hop, not as a member: a cycle of generic types only (A[T] and B[T] through
			// E[A[T]]) is found from A's root as A and B and from B's root as A, B and E, and names it once.
			names = withoutName(names, types.Unalias(edge.open).(*types.Named).Obj().Name())
			reason, advice := "go2cs stores such a field as the generic type over another type argument, and the constraints of this one admit none", "Make one link a pointer"

			if edge.embedded {
				reason, advice = "go2cs stores such a field apart where it has a name, and this one is embedded", "Give the field a name, or make one link a pointer"
			}

			sites = appendLoadCycleSite(sites, structLoadCycleSite{
				position: position,
				text: fmt.Sprintf("the types %s reach one another by value, and %s closes the cycle through %s, a generic type. .NET's "+
					"type loader refuses the instantiation itself, whatever the generic type stores (TypeLoadException, "+
					"dotnet/runtime#130068), and %s. %s; see docs/KnownIssues.md#struct-load-cycle-refused",
					joinNames(names), edgeText, hop, reason, advice),
			})

			continue
		}

		sites = appendLoadCycleSite(sites, structLoadCycleSite{
			position: position,
			text: fmt.Sprintf("the types %s reach one another by value, and %s closes the cycle through a generic struct. "+
				".NET's type loader refuses a value type that reaches itself through another value type and a generic struct "+
				"(TypeLoadException, dotnet/runtime#130068), so the converted package would fail the first time it loads. "+
				"Make one link a pointer, or hold the slice in the struct directly; see docs/KnownIssues.md#struct-load-cycle-refused",
				joinNames(names), edgeText),
		})
	}

	if len(sites) == 0 {
		return nil
	}

	return &structLoadCycleRefusal{pkgPath: pkg.PkgPath, sites: sites}
}

// appendLoadCycleSite appends a refused cycle's diagnostic unless the same one, at the same field, is already listed: two roots
// can find one cycle through different members.
func appendLoadCycleSite(sites []structLoadCycleSite, site structLoadCycleSite) []structLoadCycleSite {
	for _, s := range sites {
		if s.position == site.position && s.text == site.text {
			return sites
		}
	}

	return append(sites, site)
}

// withoutName is names less name, unless that would leave none.
func withoutName(names []string, name string) []string {
	kept := make([]string, 0, len(names))

	for _, n := range names {
		if n != name {
			kept = append(kept, n)
		}
	}

	if len(kept) == 0 {
		return names
	}

	return kept
}

// genericStructHop names the generic type through which a cycle's closing field passes (`kids Wrap[A]`), or "" when the field's
// type is anything else.
func genericStructHop(pkg *types.Package, edge *loadField) string {
	if edge == nil {
		return ""
	}

	named, ok := types.Unalias(edge.open).(*types.Named)

	if !ok || named.TypeArgs().Len() == 0 || !namedIsValue(named) {
		return ""
	}

	return types.TypeString(named, types.RelativeTo(pkg))
}

// joinNames lists names as "A, B and C".
func joinNames(names []string) string {
	if len(names) <= 1 {
		return strings.Join(names, "")
	}

	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

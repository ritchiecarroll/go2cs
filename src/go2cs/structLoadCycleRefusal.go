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
// checked against the type definitions being loaded. A field whose type names one of them other than X itself --
// directly, or as a type argument of a generic value type, descending through generic value-type arguments but not
// into a class's or an array's -- throws. Instantiation is the trigger, not layout: a generic struct that stores no T
// at all throws the same. The field's value-type components are then loaded in turn. So a struct reaching ONLY ITSELF
// through generics loads (`type S struct{ kids []S }`, `kids Wrap[S]` with `type Wrap[T any] struct{ items []T }`),
// and a pointer, interface or func anywhere on the path makes the link a reference. simulateLoad is that rule over the
// Go types, one fresh load per type the package declares.
//
// go2cs-gen already holds one shape by reference: a named map whose value reaches the map itself by value keeps its
// map in a holder class (TypeGenerator.MapValueContainsSelf, behavioral SelfContainingMapHolder), so such a map has no
// by-value field here. The cure for the rest is a non-generic field layout (docs/KnownIssues.md); until it lands, the
// conversion is refused rather than written to fail at load.

package main

import (
	"fmt"
	"go/token"
	"go/types"
	"sort"
	"strings"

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
}

// valueKey names the C# value-type definition a Go type emits as: a named type's origin, or an anonymous struct's
// lift. ok is false for a reference (pointer, interface, func, unsafe.Pointer) and for golib's own generic structs,
// which declare no field that names a type argument by value and so never close a cycle themselves.
func valueKey(t types.Type) (any, bool) {
	switch u := types.Unalias(t).(type) {
	case *types.Named:
		if !namedIsValue(u) {
			return nil, false
		}

		return u.Origin().Obj(), true
	case *types.Struct:
		return "struct " + types.TypeString(u, nil), true
	}

	return nil, false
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

		if mapHeldByReference(origin) {
			return nil
		}

		open, subst := origin.Underlying(), u.Underlying()

		if openStruct, ok := open.(*types.Struct); ok {
			substStruct := subst.(*types.Struct)
			fields := make([]loadField, 0, openStruct.NumFields())

			for i := range openStruct.NumFields() {
				fields = append(fields, loadField{owner: origin, name: openStruct.Field(i).Name(),
					open: openStruct.Field(i).Type(), subst: substStruct.Field(i).Type(), pos: openStruct.Field(i).Pos()})
			}

			return fields
		}

		return []loadField{{owner: origin, open: open, subst: subst, pos: origin.Obj().Pos()}}
	case *types.Struct:
		fields := make([]loadField, 0, u.NumFields())

		for field := range u.Fields() {
			fields = append(fields, loadField{owner: u, name: field.Name(), open: field.Type(), subst: field.Type(), pos: field.Pos()})
		}

		return fields
	}

	return nil
}

// mentionedValueTypes appends the value-type definitions a declared field type names, as the loader reads its
// signature: the type itself, and the type arguments of a generic value type, descending through value types only.
func mentionedValueTypes(t types.Type, out *[]any) {
	switch u := types.Unalias(t).(type) {
	case *types.Named:
		if !namedIsValue(u) {
			return
		}

		*out = append(*out, u.Origin().Obj())

		for arg := range u.TypeArgs().Types() {
			mentionedValueTypes(arg, out)
		}
	case *types.Struct:
		key, _ := valueKey(u)
		*out = append(*out, key)
	case *types.Slice:
		mentionedValueTypes(u.Elem(), out)
	case *types.Array:
		mentionedValueTypes(u.Elem(), out)
	case *types.Chan:
		mentionedValueTypes(u.Elem(), out)
	case *types.Map:
		mentionedValueTypes(u.Key(), out)
		mentionedValueTypes(u.Elem(), out)
	}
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
	fields := loadFields(t)

	for _, field := range fields {
		var mentioned []any
		mentionedValueTypes(field.open, &mentioned)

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

// argumentValueTypes appends the value-type definitions a declared field type names THROUGH A TYPE ARGUMENT of a
// generic value type (golib's slice, array, map or channel, or an instantiated generic struct): the link the loader
// refuses, as opposed to the generic type's own definition.
func argumentValueTypes(t types.Type, out *[]any) {
	switch u := types.Unalias(t).(type) {
	case *types.Named:
		if namedIsValue(u) {
			for arg := range u.TypeArgs().Types() {
				mentionedValueTypes(arg, out)
			}
		}
	case *types.Slice:
		mentionedValueTypes(u.Elem(), out)
	case *types.Array:
		mentionedValueTypes(u.Elem(), out)
	case *types.Chan:
		mentionedValueTypes(u.Elem(), out)
	case *types.Map:
		mentionedValueTypes(u.Key(), out)
		mentionedValueTypes(u.Elem(), out)
	}
}

// isGenericInstance reports whether a frame's type is an instantiated generic type (Wrap[A]) rather than a type
// declared without type parameters, or a generic type loaded with its own (a declaration's root).
func isGenericInstance(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Origin().TypeParams().Len() > 0
}

// refuseStructLoadCycles finds every struct cycle the package declares that .NET cannot load. It returns nil when
// there is none.
func refuseStructLoadCycles(pkg *packages.Package) *structLoadCycleRefusal {
	if pkg == nil || pkg.Types == nil || pkg.TypesInfo == nil {
		return nil
	}

	var roots []*types.TypeName

	for _, obj := range pkg.TypesInfo.Defs {
		if typeName, ok := obj.(*types.TypeName); ok && !typeName.IsAlias() && typeName.Pkg() == pkg.Types {
			if _, ok := valueKey(typeName.Type()); ok {
				roots = append(roots, typeName)
			}
		}
	}

	sort.Slice(roots, func(i, j int) bool { return roots[i].Pos() < roots[j].Pos() })

	qualifier := types.RelativeTo(pkg.Types)
	seen := map[string]bool{}
	var sites []structLoadCycleSite

	for _, root := range roots {
		sim := &loadSimulation{on: map[any]int{}, loaded: map[any]bool{}}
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

			if typeName, ok := member.key.(*types.TypeName); ok {
				name = typeName.Name()
				declaredHere = declaredHere || typeName.Pkg() == pkg.Types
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

		// The link to name is a field whose C# type is a generic struct naming a member through a type argument: the one
		// to change.
		var edge *loadField

		for _, member := range sim.found.members {
			for _, field := range loadFields(member.t) {
				var mentioned []any
				argumentValueTypes(field.open, &mentioned)

				for _, m := range mentioned {
					if memberKeys[m] && (edge == nil || pkg.Fset.Position(field.pos).String() < pkg.Fset.Position(edge.pos).String()) {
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
				edgeText = fmt.Sprintf("the field %s.%s (%s)", owner, edge.name, types.TypeString(edge.open, qualifier))
			} else {
				edgeText = fmt.Sprintf("%s, a %s", owner, types.TypeString(edge.open, qualifier))
			}
		}

		sites = append(sites, structLoadCycleSite{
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

// joinNames lists names as "A, B and C".
func joinNames(names []string) string {
	if len(names) <= 1 {
		return strings.Join(names, "")
	}

	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

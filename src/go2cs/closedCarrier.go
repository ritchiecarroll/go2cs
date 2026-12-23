// closedCarrier.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"encoding/hex"
	"fmt"
	"go/types"
	"sort"
	"strconv"
	"strings"

	"github.com/ritchiecarroll/hashset"
	"golang.org/x/tools/go/packages"
)

// A generic type of the converting package can satisfy a NON-generic interface for ONE instantiation only, when a
// method the interface requires names the type's own type parameter:
//
//	type box[T any] struct{ v T }
//	func (b box[T]) val() T { return b.v }
//	type valuer interface{ val() point }
//	var v valuer = box[point]{}          // box[int] is not a valuer
//
// go2cs-gen writes a same-package generic's interface implementation over the type's OPEN definition
// (`partial struct box<T> : valuer`, or the generic adapter `boxжvaluer<T>`), where `val()` returns T and the
// interface wants `point` (CS0029). Such a pair takes a CLOSED CARRIER instead: an adapter class written for the one
// instantiation, `boxᴠvaluer` holding a `box<point>` for the value form and `boxжvaluer` holding its box for the
// pointer form. The record carries `Closed = true`, which is what go2cs-gen reads, and the conversion site wraps.
//
// A GENERIC interface takes the same carrier when it cannot be written over the type's own parameters. Most can:
// go2cs-gen re-opens `source[point]` to `source[T]`, and one `box<T> : source<T>` serves every instantiation. A method
// that writes a parameter of its own where the interface writes something else cannot (urfave/cli):
//
//	type SliceFlag[T target[E], S ~[]E, E any] struct{ ... }
//	func (x *SliceFlag[T, S, E]) SetValue(slice S)
//	type SliceFlagTarget[E any] interface{ SetValue(slice []E) }
//
// `SetValue(S)` implements `SetValue([]E)` only where S is []E, which one instantiation at a time says.
//
// The closed carrier is named from the type's BARE name. When a package closes several instantiations of one
// (type, interface) pair, the first keeps that name and each later one takes a number after it, `SliceFlagжSliceFlagTarget`
// and `SliceFlagжSliceFlagTargetᴛ2`, which its record carries as `Ordinal = 2` (see assignClosedAdapterOrdinals).
//
// Two shapes are refused by warning, and keep the emission they had:
//
//   - the instantiation as a TYPE ARGUMENT whose constraint is the interface (`use[V valuer]` called with
//     `box[point]`): C# checks the constraint nominally, and `box<point>` does not implement `valuer`;
//   - a method the interface requires that the type PROMOTES from an embedded field while it names the type
//     parameter (`outer[T]{box[T]}`): the carrier forwards to members the type declares itself.

// closedCarrierRoute is closedCarrierRouteOf's answer for one (type, interface) pair.
type closedCarrierRoute int

const (
	// closedCarrierNone: the pair keeps the route it has; nothing here applies to it.
	closedCarrierNone closedCarrierRoute = iota

	// closedCarrierClosed: the pair is carried by a closed adapter class.
	closedCarrierClosed

	// closedCarrierRefused: the pair needs a closed carrier, and one of its required methods is promoted.
	closedCarrierRefused
)

// closedCarrierRouteOf decides whether converting `targetType` (a value or a pointer) to `interfaceType` takes a
// closed carrier. It answers closedCarrierNone, which leaves the emission exactly as it was, unless ALL of these hold:
// the target is an instantiation of a generic type `pkg` declares, with concrete type arguments; the interface is a
// named one, with concrete type arguments when it is generic, or an anonymous one; the generic definition has every
// method the interface requires; at least one of those methods names a type parameter of the definition in its
// parameters or results; and a generic interface does not re-open over those parameters (closedCarrierReopens). The
// signature read is the SELECTION's, so a method promoted from an embedded `box[T]` is seen with the outer type's
// parameter in it.
func closedCarrierRouteOf(targetType, interfaceType types.Type, pkg *types.Package) closedCarrierRoute {
	if targetType == nil || interfaceType == nil || pkg == nil {
		return closedCarrierNone
	}

	if ptr, ok := types.Unalias(targetType).(*types.Pointer); ok {
		targetType = ptr.Elem()
	}

	named, ok := types.Unalias(targetType).(*types.Named)

	if !ok || named.TypeArgs().Len() == 0 || named.Obj().Pkg() != pkg {
		return closedCarrierNone
	}

	// An instantiation over a type parameter in scope (`box[T]` inside a generic function) is an open target.
	for i := range named.TypeArgs().Len() {
		if mentionsTypeParam(named.TypeArgs().At(i), map[types.Type]bool{}) {
			return closedCarrierNone
		}
	}

	// A named interface, or an ANONYMOUS one (`var p interface{ Push(int) } = &Stack[int]{}`), which the converter lifts
	// to a named C# interface of the package and which is never generic. A generic one is closed here, or it is a
	// definition or an open instantiation, which no closed adapter can implement.
	var iface *types.Interface
	var genericInterface *types.Named

	switch t := types.Unalias(interfaceType).(type) {
	case *types.Named:
		if t.TypeArgs().Len() == 0 && t.TypeParams().Len() > 0 {
			return closedCarrierNone
		}

		for i := range t.TypeArgs().Len() {
			if mentionsTypeParam(t.TypeArgs().At(i), map[types.Type]bool{}) {
				return closedCarrierNone
			}
		}

		if t.TypeArgs().Len() > 0 {
			genericInterface = t
		}

		iface, ok = t.Underlying().(*types.Interface)
	case *types.Interface:
		iface, ok = t, true
	default:
		ok = false
	}

	if !ok || iface.NumMethods() == 0 {
		return closedCarrierNone
	}

	methods := types.NewMethodSet(types.NewPointer(named.Origin()))
	namesTypeParam, promoted := false, false

	for i := range iface.NumMethods() {
		required := iface.Method(i)
		selection := methods.Lookup(required.Pkg(), required.Name())

		if selection == nil {
			return closedCarrierNone
		}

		signature, ok := selection.Obj().Type().(*types.Signature)

		if !ok {
			return closedCarrierNone
		}

		if len(selection.Index()) != 1 {
			promoted = true
		}

		if mentionsTypeParam(signature, map[types.Type]bool{}) {
			namesTypeParam = true
		}
	}

	switch {
	case !namesTypeParam:
		return closedCarrierNone
	case genericInterface != nil && closedCarrierReopens(named, genericInterface):
		return closedCarrierNone
	case promoted:
		return closedCarrierRefused
	default:
		return closedCarrierClosed
	}
}

// closedCarrierReopens reports whether a closed generic interface can be written over the target's own type parameters,
// so that one adapter or partial over the target's definition serves every instantiation: `source[point]` for
// `box[point]` is `source[T]` for `box[T]`. It is the converter's side of go2cs-gen's ReopenInterfaceOverTarget, with the
// same two steps. An interface argument that is one of the target's arguments becomes that parameter, at any depth
// (`[]point` is `[]T`), and an argument the target takes at several parameters is tried at each. The result holds only
// if the target's methods, over its own parameters, have exactly the signatures the re-opened interface requires. Keep
// the two in step: where this answers true the generator re-opens, and where it answers false the record says Closed.
func closedCarrierReopens(target, iface *types.Named) bool {
	params := target.Origin().TypeParams()
	arguments := target.TypeArgs()
	open := make([]types.Type, params.Len())

	for i := range params.Len() {
		open[i] = params.At(i)
	}

	openTarget, err := types.Instantiate(nil, target.Origin(), open, false)

	if err != nil {
		return false
	}

	// chosen[i] is the parameter that argument i stands for: itself, or another one that takes an identical argument.
	chosen := make([]int, arguments.Len())
	choices := make([][]int, arguments.Len())

	for i := range arguments.Len() {
		for j := range arguments.Len() {
			if types.Identical(arguments.At(i), arguments.At(j)) {
				choices[i] = append(choices[i], j)
			}
		}

		// Identical arguments are one choice, made at the first of them.
		if choices[i][0] != i {
			choices[i] = choices[i][:1]
		}

		chosen[i] = choices[i][0]
	}

	var reopen func(t types.Type) types.Type

	reopenTuple := func(tuple *types.Tuple) *types.Tuple {
		vars := make([]*types.Var, tuple.Len())

		for i := range tuple.Len() {
			vars[i] = types.NewVar(tuple.At(i).Pos(), tuple.At(i).Pkg(), tuple.At(i).Name(), reopen(tuple.At(i).Type()))
		}

		return types.NewTuple(vars...)
	}

	reopen = func(t types.Type) types.Type {
		if types.Identical(t, target) {
			return openTarget
		}

		for i := range arguments.Len() {
			if types.Identical(t, arguments.At(i)) {
				return open[chosen[i]]
			}
		}

		switch t := types.Unalias(t).(type) {
		case *types.Pointer:
			return types.NewPointer(reopen(t.Elem()))
		case *types.Slice:
			return types.NewSlice(reopen(t.Elem()))
		case *types.Array:
			return types.NewArray(reopen(t.Elem()), t.Len())
		case *types.Map:
			return types.NewMap(reopen(t.Key()), reopen(t.Elem()))
		case *types.Chan:
			return types.NewChan(t.Dir(), reopen(t.Elem()))
		case *types.Signature:
			return types.NewSignatureType(nil, nil, nil, reopenTuple(t.Params()), reopenTuple(t.Results()), t.Variadic())
		case *types.Named:
			if t.TypeArgs().Len() > 0 {
				nested := make([]types.Type, t.TypeArgs().Len())

				for i := range nested {
					nested[i] = reopen(t.TypeArgs().At(i))
				}

				if instance, err := types.Instantiate(nil, t.Origin(), nested, false); err == nil {
					return instance
				}
			}
		}

		return t
	}

	methods := types.NewMethodSet(types.NewPointer(openTarget))

	satisfied := func() bool {
		candidateArguments := make([]types.Type, iface.TypeArgs().Len())
		reopened := false

		for i := range candidateArguments {
			candidateArguments[i] = reopen(iface.TypeArgs().At(i))
			reopened = reopened || !types.Identical(candidateArguments[i], iface.TypeArgs().At(i))
		}

		if !reopened {
			return false
		}

		candidate, err := types.Instantiate(nil, iface.Origin(), candidateArguments, false)

		if err != nil {
			return false
		}

		required, ok := candidate.Underlying().(*types.Interface)

		if !ok {
			return false
		}

		for i := range required.NumMethods() {
			method := required.Method(i)
			selection := methods.Lookup(method.Pkg(), method.Name())

			if selection == nil || !types.Identical(selection.Type(), method.Type()) {
				return false
			}
		}

		return true
	}

	// Every combination of the choices, as an odometer over the arguments that have more than one.
	for {
		if satisfied() {
			return true
		}

		position := 0

		for ; position < len(chosen); position++ {
			next := 0

			for k, choice := range choices[position] {
				if choice == chosen[position] {
					next = k + 1
				}
			}

			if next < len(choices[position]) {
				chosen[position] = choices[position][next]
				break
			}

			chosen[position] = choices[position][0]
		}

		if position == len(chosen) {
			return false
		}
	}
}

// closedCarrierBareName drops a C# type reference's type-argument list: `box<main_package.point>` is `box`. An
// adapter class is named from the bare name, and a type argument's own qualifier must not be read as the type's.
func closedCarrierBareName(typeName string) string {
	if idx := strings.Index(typeName, "<"); idx >= 0 {
		return typeName[:idx]
	}

	return typeName
}

// closedCarrierRecordArgument is the named argument a closed pair's GoImplement record carries, after `Pointer = true`
// for the pointer form. importOperations.go's record patterns do NOT match a record that carries it, and that is the
// rule rather than an accident: an importing package must not read the record as "the type implements the interface"
// (it does not, in C#), so it records and generates a carrier of its own.
const closedCarrierRecordArgument = "Closed = true"

// closedCarrierPairKey is closedCarrierImplementations' key for a recorded pair.
func closedCarrierPairKey(interfaceTypeName, recordName string) string {
	return interfaceTypeName + "|" + recordName
}

// warnClosedCarrierPromoted reports, once per file and pair, a conversion whose closed carrier would have to forward
// a promoted method. The slot conversion has no node position, so the diagnostic names the file.
func (v *Visitor) warnClosedCarrierPromoted(targetType, interfaceType types.Type) {
	qualifier := types.RelativeTo(v.pkg)
	fileName := ""

	if v.file != nil {
		fileName = v.file.Name()
	}

	text := fmt.Sprintf("%s to %s needs a closed carrier, and %s promotes a method %s requires that names its type parameter; "+
		"the carrier forwards only methods the type declares itself, so this conversion is not carried and the C# build fails on it",
		types.TypeString(targetType, qualifier), types.TypeString(interfaceType, qualifier),
		closedCarrierDefinitionName(targetType, qualifier), types.TypeString(interfaceType, qualifier))

	packageLock.Lock()
	seen := closedCarrierWarnings.Contains(fileName + "|" + text)
	closedCarrierWarnings.Add(fileName + "|" + text)
	packageLock.Unlock()

	if !seen {
		reportWarningDiagnostic(fileName, diagnosticClosedCarrierRefused, text)
	}
}

// closedCarrierDefinitionName names the generic definition behind a value or pointer target.
func closedCarrierDefinitionName(targetType types.Type, qualifier types.Qualifier) string {
	if ptr, ok := types.Unalias(targetType).(*types.Pointer); ok {
		targetType = ptr.Elem()
	}

	if named, ok := types.Unalias(targetType).(*types.Named); ok {
		return named.Obj().Name()
	}

	return types.TypeString(targetType, qualifier)
}

// warnClosedCarrierTypeArguments reports every instantiation in the package whose type argument meets its constraint
// only as a closed pair. An adapter serves an interface conversion and never a nominal C# constraint, so no carrier
// can stand in that slot; the conversion goes on and the C# build fails on the site this names.
func warnClosedCarrierTypeArguments(pkg *packages.Package) {
	if pkg == nil || pkg.TypesInfo == nil || pkg.Types == nil {
		return
	}

	type site struct {
		position string
		offset   int
		text     string
	}

	var sites []site
	qualifier := types.RelativeTo(pkg.Types)

	for ident, instance := range pkg.TypesInfo.Instances {
		typeParams := genericTypeParams(pkg.TypesInfo.Uses[ident], instance.Type)

		if typeParams == nil || instance.TypeArgs == nil {
			continue
		}

		for i := range min(typeParams.Len(), instance.TypeArgs.Len()) {
			typeArg, constraint := instance.TypeArgs.At(i), typeParams.At(i).Constraint()

			if closedCarrierRouteOf(typeArg, constraint, pkg.Types) == closedCarrierNone {
				continue
			}

			position := pkg.Fset.Position(ident.Pos())

			sites = append(sites, site{
				position: position.String(),
				offset:   position.Offset,
				text: fmt.Sprintf("%s takes %s as a type argument constrained by %s, which it satisfies for this instantiation only, through a closed carrier; "+
					"a closed carrier cannot stand in a type-argument slot, so the C# constraint is not met and the C# build fails on it",
					ident.Name, types.TypeString(typeArg, qualifier), types.TypeString(constraint, qualifier)),
			})
		}
	}

	sort.Slice(sites, func(i, j int) bool {
		if sites[i].position != sites[j].position {
			return sites[i].position < sites[j].position
		}

		return sites[i].text < sites[j].text
	})

	for i, s := range sites {
		if i > 0 && sites[i-1] == s {
			continue
		}

		reportWarningDiagnostic(s.position, diagnosticClosedCarrierRefused, s.text)
	}
}

// THE NUMBER OF A CLOSED ADAPTER. An adapter class written for one instantiation is named from the generic type and the
// interface without their type arguments, so two instantiations of one pair compose one name: `pair[point, int]` and
// `pair[point, string]` as a `valuer` are both `pairᴠvaluer`, and `lib.Box[int]` and `lib.Box[string]` of another
// package both `lib_BoxжGetter`. The first record of a name keeps it, and each later one carries `Ordinal = N` and is
// named with the number after it, `pairᴠvaluerᴛ2`. go2cs-gen reads the number from the record, so neither side derives
// it from the arguments, which the two spell differently (`any` here, `object` there).
//
// The number is known when the package's records are final, long after the conversion site was written, so the site
// carries a marker (closedAdapterOrdinalMarker) that resolveAdapterNameMarkers replaces, as it does the name's own.
const (
	closedAdapterMarkerPrefix = "«CLOSEDADAPTER:"
	closedAdapterMarkerSuffix = ":CLOSEDADAPTER»"
)

// closedAdapterRecordOrdinal is the text before the number in a record's argument list: `, Ordinal = 2)]`, or
// `(Ordinal = 2)]` when the record has no other argument.
const closedAdapterRecordOrdinal = "Ordinal = "

// closedAdapterOrdinalMarker registers a recorded pair whose adapter class is written per instantiation, and returns the
// marker the conversion site writes after the adapter's name. `interfaceTypeName` and `recordName` are the pair as
// interfaceImplementations holds it. A pair with no type arguments is the only one of its name, and takes no marker.
func (v *Visitor) closedAdapterOrdinalMarker(interfaceTypeName, recordName string) string {
	if !strings.Contains(strings.TrimPrefix(recordName, PointerPrefix+"<"), "<") && !strings.Contains(interfaceTypeName, "<") {
		return ""
	}

	key := closedCarrierPairKey(interfaceTypeName, recordName)
	site := key

	// The package path tells the pairs of a `-tests` run's two variants apart: the file is written once for each, and
	// the sites of both are resolved after the last.
	if v.pkg != nil {
		site = v.pkg.Path() + "|" + key
	}

	packageLock.Lock()
	closedAdapterSites[key] = site
	packageLock.Unlock()

	return closedAdapterMarkerPrefix + hex.EncodeToString([]byte(site)) + closedAdapterMarkerSuffix
}

// splitClosedAdapterOrdinal separates a GoImplement record from the number it carries. A record with none is its
// adapter's first, 1.
func splitClosedAdapterOrdinal(record string) (string, int) {
	at := strings.LastIndex(record, closedAdapterRecordOrdinal)

	if at < 0 || !strings.HasSuffix(record, ")]") {
		return record, 1
	}

	ordinal, err := strconv.Atoi(record[at+len(closedAdapterRecordOrdinal) : len(record)-len(")]")])

	if err != nil {
		return record, 1
	}

	if arguments, more := strings.CutSuffix(record[:at], ", "); more {
		return arguments + ")]", ordinal
	}

	return strings.TrimSuffix(record[:at], "(") + "]", ordinal
}

// withClosedAdapterOrdinal writes a number into a GoImplement record, which has none; 1 leaves the record as it is.
func withClosedAdapterOrdinal(record string, ordinal int) string {
	if ordinal < 2 {
		return record
	}

	if arguments, ok := strings.CutSuffix(record, ")]"); ok {
		return fmt.Sprintf("%s, %s%d)]", arguments, closedAdapterRecordOrdinal, ordinal)
	}

	return fmt.Sprintf("%s(%s%d)]", strings.TrimSuffix(record, "]"), closedAdapterRecordOrdinal, ordinal)
}

// closedAdapterNameGroup is the name a record's adapter class composes, as a key: its form and its two types without
// their type arguments. ok is false for a line that is not a record with an adapter of its own.
func closedAdapterNameGroup(record string) (string, bool) {
	inner, isRecord := strings.CutPrefix(record, "[assembly: GoImplement<")

	if !isRecord {
		return "", false
	}

	types, arguments, _ := strings.Cut(strings.TrimSuffix(inner, "]"), ">(")
	structRef, interfaceRef, ok := splitImplementRecordTypes(types)

	if !ok || strings.Contains(arguments, "Promoted = true") || strings.Contains(arguments, "ConstraintProxy = true") {
		return "", false
	}

	form := "value"

	if strings.Contains(arguments, "Pointer = true") {
		form = "pointer"
	}

	return form + "|" + closedCarrierBareName(structRef) + "|" + closedCarrierBareName(interfaceRef), true
}

// constraintProxyNameGroup is the group, as closedAdapterNameGroup gives it, of the pointer adapter that would have the name of a
// record's constraint proxy. ok is false for any other line, and for a proxy over an interface that is not its own type argument,
// whose name has a suffix.
func constraintProxyNameGroup(record string) (string, bool) {
	inner, isRecord := strings.CutPrefix(record, "[assembly: GoImplement<")
	inner, isProxy := strings.CutSuffix(inner, ">(ConstraintProxy = true)]")

	if !isRecord || !isProxy {
		return "", false
	}

	structRef, interfaceRef, ok := splitImplementRecordTypes(inner)

	bare, _, generic := strings.Cut(interfaceRef, "<")

	// Another package's interface has its proxy there (`lib.жLesser<S>`), under another name.
	if !ok || !generic || strings.Contains(bare, ".") {
		return "", false
	}

	return "pointer|" + closedCarrierBareName(structRef) + "|" + closedCarrierBareName(interfaceRef), true
}

// closedAdapterPerInstantiation reports whether a record already in a package-info file has an adapter class written for
// its one instantiation: a closed carrier's, another package's type's, or the pointer adapter of a type that is not
// generic. The pointer adapter of the package's own generic type is one class for all of them.
func closedAdapterPerInstantiation(record string) bool {
	if strings.Contains(record, closedCarrierRecordArgument) {
		return true
	}

	types, arguments, _ := strings.Cut(strings.TrimSuffix(strings.TrimPrefix(record, "[assembly: GoImplement<"), "]"), ">(")
	structRef, _, ok := splitImplementRecordTypes(types)
	bare, _, generic := strings.Cut(structRef, "<")

	return ok && (strings.Contains(bare, ".") || !generic && strings.Contains(arguments, "Pointer = true"))
}

// assignClosedAdapterOrdinals numbers the closed adapters among a package-info file's final records, which arrive sorted,
// and returns the lines with the numbers written. `sites` holds the records this run knows to have an adapter class of
// their own, by record text, with the conversion-site keys that wait for their number. `merged` holds the records the
// file already had: each keeps the number it has, because the C# written from it already spells it. A new record takes
// the lowest number its name has free, in the order of the records.
func assignClosedAdapterOrdinals(lines []string, sites map[string][]string, merged hashset.HashSet[string]) []string {
	ordinals := map[string]int{}
	taken := map[string]map[int]bool{}

	// Two records that differ by a root escape alone were made one before this pass (dedupeRootEscapedRecords), so a
	// site finds its record by the spelling without the escape.
	unescaped := func(record string) string { return strings.ReplaceAll(record, rootEscapePrefix, "") }
	waiting := map[string][]string{}

	for record, keys := range sites {
		waiting[unescaped(record)] = append(waiting[unescaped(record)], keys...)
	}

	number := func(record, group string, ordinal int) {
		if taken[group] == nil {
			taken[group] = map[int]bool{}
		}

		ordinals[record] = ordinal
		taken[group][ordinal] = true
	}

	for _, line := range lines {
		if !merged.Contains(line) {
			continue
		}

		record, ordinal := splitClosedAdapterOrdinal(line)

		if group, ok := closedAdapterNameGroup(record); ok && closedAdapterPerInstantiation(record) {
			number(record, group, ordinal)
		}
	}

	// A pointer's constraint proxy under a generic interface (`smaller[*S]` with `[T Lesser[T]]`, SжLesser) has the first
	// adapter name of the pair, so a `Lesser[*S]` value's adapter takes the next.
	for _, line := range lines {
		if group, ok := constraintProxyNameGroup(line); ok && !taken[group][1] {
			number(line, group, 1)
		}
	}

	for _, line := range lines {
		record, _ := splitClosedAdapterOrdinal(line)
		_, numbered := ordinals[record]
		group, ok := closedAdapterNameGroup(record)

		if _, own := waiting[unescaped(record)]; !own || numbered || !ok {
			continue
		}

		ordinal := 1

		for taken[group][ordinal] {
			ordinal++
		}

		number(record, group, ordinal)
	}

	result := make([]string, 0, len(lines))
	written := map[string]bool{}

	for _, line := range lines {
		record, _ := splitClosedAdapterOrdinal(line)

		if ordinal, ok := ordinals[record]; ok {
			line = withClosedAdapterOrdinal(record, ordinal)
		}

		if !written[line] {
			written[line] = true
			result = append(result, line)
		}
	}

	packageLock.Lock()

	for record, ordinal := range ordinals {
		for _, site := range waiting[unescaped(record)] {
			closedAdapterOrdinals[site] = ordinal
		}
	}

	packageLock.Unlock()

	return result
}

// resolveClosedAdapterMarkers writes each closed adapter's number after its name: nothing for the first.
func resolveClosedAdapterMarkers(outputFileNames []string) {
	rewriteDeferredMarkers(outputFileNames, "closed-adapter", closedAdapterMarkerPrefix, closedAdapterMarkerSuffix,
		func(fileName string, line int, payload string) (string, bool) {
			site, err := hex.DecodeString(payload)

			if err != nil {
				refuseMarkerPass(fmt.Sprintf("%s:%d", fileName, line), "a closed-adapter marker's payload does not decode, so the conversion it stands for names no adapter")
				return "", false
			}

			packageLock.Lock()
			ordinal := closedAdapterOrdinals[string(site)]
			packageLock.Unlock()

			if ordinal < 2 {
				return "", true
			}

			return TempVarMarker + strconv.Itoa(ordinal), true
		})
}

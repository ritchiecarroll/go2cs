// adapterStructSideCollisions.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"sort"
	"strings"
)

// THE TWO AXES PAST THE PACKAGE NAME. An adapter class name qualifies a FOREIGN side by its package
// NAME (`pb_Identity_Uid`, `pb_isIdentity_IdentityOneof`), and two packages can share one. When they
// do, two records compose one class name and the build reports CS0102 — on the STRUCT side when two
// same-named foreign types adapt to one interface (KnownIssues' `util_KindᴠShower`), on the INTERFACE
// side when a colliding group's foreign interfaces share a package name, and on BOTH when each of two
// same-named packages converts to its own interface: github.com/google/s2a-go's root converts the v1
// and the v2 common_go_proto's Identity_Uid, each to its own isIdentity_IdentityOneof, and reaches
// google.golang.org/grpc through grpc/credentials/google (COORD ruling 2026-12-13).
//
// THE RULE, identical in go2cs-gen (ImplementGenerator's AdapterAxisDepth):
//
//  1. Groups are the existing collision groups, keyed on the package-prefixed name.
//  2. On each axis, a group with more than one distinct FOREIGN member takes ONE depth for the whole
//     group: the shortest namespace suffix at which every member's qualifier differs (`proto_pb_`
//     against `v2_pb_`). The members are visited in ordinal order, so the result never depends on
//     record order.
//  3. Depth 1 is the package prefix itself, so a group the package name already separates is left out
//     and keeps its name byte-identical. The struct side is extended whenever its group has two foreign
//     structs; the interface side only where the existing rule already qualifies it (a colliding group).
//  4. A cast site's marker carries the struct's RECORD spelling (its identity), because the struct part
//     the site composed (`pb_Identity_Uid`) has already lost the namespace the suffix is read from.

// adapterAxisDepths holds, per collision-group key, the depth each axis needs past the package name.
type adapterAxisDepths struct {
	structs    map[string]int
	interfaces map[string]int
}

// adapterQualifierSegments returns a record spelling's package qualifier chain, innermost first: the
// package class without its suffix, then each enclosing namespace out to the root.
//
//	"go.AdapterStructSideCollision.proto.v2.pb_package.Identity_Uid" -> [pb v2 proto AdapterStructSideCollision go]
//
// nil for a spelling no package class qualifies (a local, bare name). A keyword namespace segment's
// "@" is dropped, as the generator's namespace symbol names it (`@internal` is `internal`).
func adapterQualifierSegments(spelling string) []string {
	if idx := strings.Index(spelling, "<"); idx >= 0 {
		spelling = spelling[:idx]
	}

	spelling = strings.TrimPrefix(spelling, "global::")
	dot := strings.LastIndex(spelling, ".")

	if dot < 0 {
		return nil
	}

	parts := strings.Split(spelling[:dot], ".")
	class := parts[len(parts)-1]

	if !strings.HasSuffix(class, PackageSuffix) {
		return nil
	}

	segments := []string{strings.TrimSuffix(class, PackageSuffix)}

	for i := len(parts) - 2; i >= 0; i-- {
		segments = append(segments, strings.TrimPrefix(parts[i], "@"))
	}

	// The generator reads the chain from the namespace symbol, which always ends at the root. A cast site can
	// spell a standard library type without it (`compress.gzip_package.Reader`), and then the site's
	// `compress_gzip_` named no class beside the generator's `go_compress_gzip_` (CS0246).
	if segments[len(segments)-1] != RootNamespace {
		segments = append(segments, RootNamespace)
	}

	return segments
}

// adapterRecordSpelling returns a cast site's spelling of one side of a pair (0 the struct, 1 the interface) as
// the records spell it. A site can leave the root off, and for go/ast that leaves `go.ast_package.Ident`, which
// reads as a package `ast` at the root: only the record, `go.go.ast_package.Ident`, tells the two apart.
func adapterRecordSpelling(pairs [][2]string, side int, spelling string) string {
	rooted := RootNamespace + "." + spelling

	for _, pair := range pairs {
		if stripAdapterInterfaceTypeArgs(pair[side]) == stripAdapterInterfaceTypeArgs(rooted) {
			return rooted
		}
	}

	return spelling
}

// adapterQualifierSuffix returns the qualifier depth segments deep, outermost first, each followed by
// an underscore: depth 1 is the package prefix ("pb_"), depth 2 adds the enclosing segment ("v2_pb_").
func adapterQualifierSuffix(segments []string, depth int) string {
	depth = min(depth, len(segments))

	var suffix strings.Builder

	for i := depth - 1; i >= 0; i-- {
		suffix.WriteString(segments[i])
		suffix.WriteString("_")
	}

	return suffix.String()
}

// adapterAxisDepthOf returns the shortest depth at which the given distinct qualifier chains spell
// distinct suffixes.
func adapterAxisDepthOf(chains [][]string) int {
	longest := 0

	for _, chain := range chains {
		longest = max(longest, len(chain))
	}

	for depth := 1; depth <= longest; depth++ {
		seen := map[string]bool{}
		distinct := true

		for _, chain := range chains {
			suffix := adapterQualifierSuffix(chain, depth)

			if seen[suffix] {
				distinct = false
				break
			}

			seen[suffix] = true
		}

		if distinct {
			return depth
		}
	}

	return longest
}

// adapterAxisDepthMap computes one axis's depths: for each group with more than one distinct foreign
// member spelling, the depth that separates them, kept only when it is deeper than the package name.
func adapterAxisDepthMap(pairs [][2]string, groupKey func(string, string) string, member func([2]string) string) map[string]int {
	groups := map[string]map[string][]string{}

	for _, pair := range pairs {
		spelling := member(pair)

		if idx := strings.Index(spelling, "<"); idx >= 0 {
			spelling = spelling[:idx]
		}

		segments := adapterQualifierSegments(spelling)

		if len(segments) == 0 {
			continue
		}

		key := groupKey(pair[0], pair[1])

		if groups[key] == nil {
			groups[key] = map[string][]string{}
		}

		groups[key][strings.Join(segments, ".")+"|"+stripSanitizationMarkers(spelling[strings.LastIndex(spelling, ".")+1:])] = segments
	}

	depths := map[string]int{}

	for key, members := range groups {
		if len(members) < 2 {
			continue
		}

		identities := make([]string, 0, len(members))

		for identity := range members {
			identities = append(identities, identity)
		}

		sort.Strings(identities)

		chains := make([][]string, 0, len(identities))

		for _, identity := range identities {
			chains = append(chains, members[identity])
		}

		if depth := adapterAxisDepthOf(chains); depth > 1 {
			depths[key] = depth
		}
	}

	return depths
}

// computeAdapterAxisDepths computes both axes' depths over one form's records. A spelling whose qualifier
// names the LOCAL package class under a test model is not foreign (adapterStructQualifierIsLocal), and is
// left out on EITHER axis, as the generator leaves its own package's structs and interfaces out (its
// interface axis admits a member only when AdapterInterfacePrefix is non-empty, `container ==
// packageClassName` answering empty). One locality predicate for both axes, so the two sides cannot
// count a different member set. An unqualified spelling has no segments and is left out regardless.
func computeAdapterAxisDepths(pairs [][2]string, groupKey func(string, string) string) adapterAxisDepths {
	foreign := func(spelling string) string {
		if qualifier, _ := splitAdapterStructReference(spelling); adapterStructQualifierIsLocal(qualifier) {
			return ""
		}

		return spelling
	}

	return adapterAxisDepths{
		structs:    adapterAxisDepthMap(pairs, groupKey, func(pair [2]string) string { return foreign(pair[0]) }),
		interfaces: adapterAxisDepthMap(pairs, groupKey, func(pair [2]string) string { return foreign(stripAdapterInterfaceTypeArgs(pair[1])) }),
	}
}

// adapterAxisStructPart extends a composed struct part's package prefix to depth, reading the
// namespace from the struct's record spelling (identity). Unchanged when there is no identity, or when
// the composed part does not start with the package prefix the identity implies.
func adapterAxisStructPart(structPart string, identity string, depth int) string {
	segments := adapterQualifierSegments(identity)

	if len(segments) == 0 || depth <= 1 {
		return structPart
	}

	packagePrefix := segments[0] + "_"

	if !strings.HasPrefix(structPart, packagePrefix) {
		return structPart
	}

	return adapterQualifierSuffix(segments, depth) + structPart[len(packagePrefix):]
}

// adapterAxisInterfacePrefix returns a colliding group's interface prefix: adapterInterfacePackagePrefix,
// extended to depth when the group's foreign interfaces share a package name. Empty for a local one.
func adapterAxisInterfacePrefix(interfaceRef string, depth int) string {
	prefix := adapterInterfacePackagePrefix(interfaceRef)

	if prefix == "" || depth <= 1 {
		return prefix
	}

	return adapterQualifierSuffix(adapterQualifierSegments(interfaceRef), depth)
}

// adapterAxisResolvedName renders a pointer-adapter reference for a group that needs a depth on either
// axis; adapterResolvedName renders every other one. The struct side is the cast's own spelling with
// its prefix extended, and the interface side follows adapterResolvedName's rule at the group's depth.
func adapterAxisResolvedName(structBase string, interfaceTypeName string, identity string, colliding map[string]bool, keepsProductionName bool, depths adapterAxisDepths) string {
	key := adapterGroupKey(structBase, interfaceTypeName)
	interfaceRef := stripAdapterInterfaceTypeArgs(interfaceTypeName)
	ifaceSimple := adapterInterfaceSimpleName(interfaceRef)
	structPart := structBase

	if depth, ok := depths.structs[key]; ok {
		structPart = adapterAxisStructPart(structBase, identity, depth)
	}

	if keepsProductionName || !colliding[key] {
		return structPart + PointerPrefix + ifaceSimple
	}

	return structPart + PointerPrefix + adapterAxisInterfacePrefix(interfaceRef, depths.interfaces[key]) + ifaceSimple
}

// needed reports whether a group takes a depth on either axis.
func (depths adapterAxisDepths) needed(key string) bool {
	_, structs := depths.structs[key]
	_, interfaces := depths.interfaces[key]

	return structs || interfaces
}

// valueAdapterAxisResolvedName is valueAdapterResolvedName for a group that needs a depth on either axis.
func valueAdapterAxisResolvedName(composed string, structSimple string, interfaceTypeName string, identity string, colliding map[string]bool, depths adapterAxisDepths) string {
	key := valueAdapterGroupKey(structSimple, interfaceTypeName)
	head := structSimple + ValueAdapterInfix
	interfacePart := adapterInterfaceSimpleName(stripAdapterInterfaceTypeArgs(interfaceTypeName))

	if strings.HasPrefix(composed, head) {
		interfacePart = composed[len(head):]
	}

	structPart := structSimple

	if depth, ok := depths.structs[key]; ok {
		structPart = adapterAxisStructPart(structSimple, identity, depth)
	}

	if !colliding[key] {
		return structPart + ValueAdapterInfix + interfacePart
	}

	return structPart + ValueAdapterInfix + adapterAxisInterfacePrefix(stripAdapterInterfaceTypeArgs(interfaceTypeName), depths.interfaces[key]) + interfacePart
}

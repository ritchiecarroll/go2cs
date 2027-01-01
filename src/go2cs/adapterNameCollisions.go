// adapterNameCollisions.go - Gbtc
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
	"os"
	"strings"
)

// A pointer-interface adapter class is named `[<pkg>_]<structSimple>ж<ifaceSimple>` — the STRUCT
// side is package-qualified when foreign (two same-named foreign structs adapting to one interface
// would otherwise compose one class), but the INTERFACE side composes from its bare last-dot
// segment. That is only unambiguous while a given struct adapts to at most one interface of each
// simple name. compress/flate breaks it: its own `Reader` interface and `io.Reader` share a simple
// name, and its tests hand a *bufio.Reader and a *bytes.Reader to NewReader, which casts to both —
// so `bufio_ReaderжReader` and `bytes_ReaderжReader` were each composed TWICE (CS0102 + CS0111 ×6
// + CS8646 per pair). The whole 302-package production corpus has ZERO such collisions; it takes a
// test closure's extra casts to produce one, which is why this survived the Phase-3 milestone.
//
// The rule is COLLISION-CONDITIONAL: within a group of records that compose the same adapter name,
// every FOREIGN interface takes a package qualifier (`bufio_Readerжio_Reader`) and a LOCAL one stays
// bare. Unconditional qualification was measured and rejected — 3,688 construction sites across 644
// adapter names would churn. Because collisions do not occur in production, this is byte-neutral
// there by construction.
//
// The converter and go2cs-gen must agree on every name, and neither may guess: the authority is the
// FINAL set of `[assembly: GoImplement<…>(Pointer = true)]` lines, which is exactly what the
// generator reads and what writePackageInfoFile emits after its alias-covered skip and its
// interface-inheritance prune. Those lines are not known until the whole package has been visited,
// long after the cast sites were rendered — so a cast emits a deferred marker (mirroring
// dynamicTypeOperations' DYNTYPE marker) that resolveAdapterNameMarkers rewrites once the records
// are final.
const (
	adapterNameMarkerPrefix = "«ADAPTER:"
	adapterNameMarkerSuffix = ":ADAPTER»"
	adapterNameMarkerSep    = "|"
)

// THE PASS SEPARATION. A production adapter name is ALREADY COMPILED TEXT. Under the recompile
// model the production `.cs` files become COMPILE ITEMS of the test assembly, where go2cs-gen reads
// the UNION of both halves' records — but that production text was rendered in the production pass,
// against the PRODUCTION record set alone, and nothing can go back and re-render it. So a test-half
// record that lands in a production record's collision group must not be allowed to rename the
// production member: the generator would mint `SHA3жhash_Hash` where sha3.cs spells `SHA3жHash`
// (CS0246/CS0426 ×4, crypto/sha3 — the row's second blocker, the first being the split key
// adapterStructQualifierIsLocal fixes).
//
// The two halves are told apart by a FACET on the record itself. writePackageInfoFile renders every
// record the same way, and the recompile seed is a VERBATIM byte copy of the production
// package_info.cs (convertTestVariants), so the one place the halves are distinguishable is that
// copy: facetProductionPointerRecords stamps `Production = true` onto the seeded records as they
// cross into the test metadata file. Records the test pass then merges in carry no facet, and the
// union still tells the halves apart.
//
// THE RULE (COORD 2026-09-21 23:33), applied here and by the generator's ImplementGenerator:
//
//  1. Collisions are still computed over the UNION — the facet decides naming, never grouping.
//  2. In a colliding group with EXACTLY ONE faceted member, that member keeps the unprefixed name
//     the production text already spells; only the unfaceted members take the interface prefix.
//  3. TWO OR MORE faceted members are a PRODUCTION-pass collision: the production pass already
//     resolved it and the production text already spells the prefixed names, so the ordinary rule
//     applies to the whole group and reproduces exactly those names. Both stand.
//  4. A group with NO faceted member is the ordinary rule — which is every production conversion
//     and every reference model, so this is byte-neutral outside a recompile-model test project.
//
// Only the recompile model populates any of this: both reference models compile the production half
// as a separate ASSEMBLY and seed a test-class-only anchor, so no faceted record exists there, every
// group falls to case 4, and the corpus cannot move.
const (
	pointerRecordSuffix           = ">(Pointer = true)]"
	pointerProductionRecordSuffix = ">(Pointer = true, Production = true)]"

	// pointerClosedRecordSuffix ends a pointer record of a CLOSED CARRIER pair (closedCarrier.go). Its adapter takes
	// the same `<struct>ж<iface>` name an ordinary pointer adapter does, so it joins the same collision groups.
	pointerClosedRecordSuffix = ">(Pointer = true, " + closedCarrierRecordArgument + ")]"
)

// emittedPointerAdapterPairs holds the (structRef, interfaceRef) pairs of the pointer-form
// GoImplement records writePackageInfoFile actually emitted, in the spelling it wrote them. Reset
// per package-info write; consumed by resolveAdapterNameMarkers. Guarded by packageLock like the
// registries it is derived from.
var emittedPointerAdapterPairs [][2]string

// emittedGenericPointerAdapterPairs holds the pairs of the DEFINITION records of generic structs,
// `GoImplement(typeof(Box<>), typeof(Getter<,>), Pointer = true)`, from the same parse. They join the
// collision groups, where go2cs-gen counts them too, and stay out of the pairs a converted test's cast is
// matched to: such an adapter is named without the class it is generated into.
var emittedGenericPointerAdapterPairs [][2]string

// productionFacetedAdapterPairs holds, for the same capture, which of those pairs carried the
// PRODUCTION facet — keyed by the pair's spelling exactly as recorded, so it cannot drift from
// emittedPointerAdapterPairs: one parse populates both. A parallel set rather than a third element
// on the pair because [2]string is the shape seven functions and their arms already take, and
// widening it would touch every one of them for a fact only two naming sites read.
//
// A given pair SPELLING has one facet state by construction: the writer's HashSet dedupes identical
// record text, and the one way to hold both spellings of one pair — the seeded faceted record plus
// a freshly-rendered unfaceted twin — is collapsed at the merge (see packageInfoWriter.go), because
// two records for one pair make the generator compose the adapter twice whatever the facet says.
var productionFacetedAdapterPairs map[string]bool

// adapterPairFacetKey keys productionFacetedAdapterPairs. The RECORD spelling, not a normalized
// key: two members of one collision group share every normalized key there is (that is what makes
// them a group), so the facet has to be remembered against the text the record was written in.
func adapterPairFacetKey(structRef, interfaceRef string) string {
	return structRef + adapterNameMarkerSep + interfaceRef
}

// adapterPairIsProductionFaceted reports whether a recorded pair came from the production half.
func adapterPairIsProductionFaceted(pair [2]string) bool {
	packageLock.Lock()
	defer packageLock.Unlock()

	return productionFacetedAdapterPairs[adapterPairFacetKey(pair[0], pair[1])]
}

// facetProductionPointerRecords stamps the production facet onto every pointer-form GoImplement
// record as a production package_info.cs is seeded into a recompile-model package_test_info.cs.
//
// A whole-content replacement of an exact token, deliberately: the token contains no newline, so
// every line ending in the file is carried through untouched — the seed is the one file in the
// `-tests` flow that is copied byte-for-byte rather than rewritten, and a line-ending normalization
// slipped in here would be invisible until a CRLF golden moved. It is also idempotent by
// construction: an already-faceted record does not match the unfaceted token.
//
// Scoped to the RECORD text and nothing else — `(Pointer = true)]` appears in no comment any
// package_info writer emits (verified over the corpus's emitted files; the template carries no
// `Pointer` token at all), and the value-form and `Promoted`/`ConstraintProxy` records do not
// contain it.
func facetProductionPointerRecords(content []byte) []byte {
	return []byte(strings.ReplaceAll(string(content), pointerRecordSuffix, pointerProductionRecordSuffix))
}

// pointerRecordFacetedForm returns the FACETED spelling of a freshly-rendered pointer record — the
// text a recompile seed would already hold for the same pair. The merge in writePackageInfoFile
// asks for it by this one function rather than composing the suffix swap inline, so the two
// spellings of one pair are related in exactly one place and an arm can hold that relation.
// A record that is not a pointer record, or is already faceted, comes back unchanged.
func pointerRecordFacetedForm(record string) string {
	if !strings.HasSuffix(record, pointerRecordSuffix) {
		return record
	}

	return strings.TrimSuffix(record, pointerRecordSuffix) + pointerProductionRecordSuffix
}

// testAdapterResolveNames accumulates every -tests emission PATH across both variants, so the
// deferred adapter names can be resolved in one pass once the merged metadata file is final.
var testAdapterResolveNames []string

// recordEmittedPointerAdapterPairs captures the pointer-form GoImplement pairs from the FINAL
// package-info lines — the exact text go2cs-gen will read. Replaces (not appends to) the previous
// set: writePackageInfoFile is called once per emitted info file (production, then each -tests
// variant), and each variant's cast sites resolve against its OWN records.
func recordEmittedPointerAdapterPairs(lines []string) {
	pairs := [][2]string{}
	genericPairs := [][2]string{}
	faceted := map[string]bool{}
	valuePairs := [][2]string{}

	for _, line := range lines {
		// A closed adapter's number is no part of the pair, nor of its collision group: every member of a numbered set
		// is one interface of one struct.
		line, _ = splitClosedAdapterOrdinal(definitionRecordAsClosed(line))

		if structRef, interfaceRef, ok := valueRecordTypes(line); ok {
			valuePairs = append(valuePairs, [2]string{structRef, interfaceRef})
			continue
		}

		inner, ok := strings.CutPrefix(strings.TrimSpace(line), "[assembly: GoImplement<")

		if !ok {
			continue
		}

		// The faceted suffix is tested FIRST and the two are mutually exclusive, so the ordinary
		// suffix cannot claim a faceted record. Getting this wrong is silent in the worst way: the
		// seeded production records simply fall out of the pair set, no collision is seen at all,
		// and every test-half cast takes the bare name the production half owns.
		isProduction := strings.HasSuffix(inner, pointerProductionRecordSuffix)

		switch {
		case isProduction:
			inner = strings.TrimSuffix(inner, pointerProductionRecordSuffix)
		case strings.HasSuffix(inner, pointerRecordSuffix):
			inner = strings.TrimSuffix(inner, pointerRecordSuffix)
		case strings.HasSuffix(inner, pointerClosedRecordSuffix):
			inner = strings.TrimSuffix(inner, pointerClosedRecordSuffix)
		default:
			continue
		}

		structRef, interfaceRef, ok := splitImplementRecordTypes(inner)

		if !ok {
			continue
		}

		if isOpenGenericSpelling(structRef) {
			genericPairs = append(genericPairs, [2]string{structRef, interfaceRef})
			continue
		}

		pairs = append(pairs, [2]string{structRef, interfaceRef})

		if isProduction {
			faceted[adapterPairFacetKey(structRef, interfaceRef)] = true
		}
	}

	packageLock.Lock()
	emittedPointerAdapterPairs = pairs
	emittedGenericPointerAdapterPairs = genericPairs
	productionFacetedAdapterPairs = faceted
	emittedValueAdapterPairs = valuePairs
	packageLock.Unlock()
}

// definitionRecordAsClosed spells a DEFINITION record, `GoImplement(typeof(None), typeof(Option<>), Pointer = true)`, the
// way a closed one is written, `GoImplement<None, Option<>>(Pointer = true)`, so one parse reads both: its adapter is
// named by the same rule and falls into the same collision groups, where go2cs-gen counts it. The arguments that say
// how the definitions map onto each other are no part of a name. Any other line comes back trimmed.
func definitionRecordAsClosed(line string) string {
	line = strings.TrimSpace(line)
	inner, isDefinition := strings.CutPrefix(line, "[assembly: GoImplement("+openGenericImplementRecordPrefix)
	inner, isRecord := strings.CutSuffix(inner, ")]")

	if !isDefinition || !isRecord {
		return line
	}

	structRef, rest, isPair := strings.Cut(inner, "), "+openGenericImplementRecordPrefix)
	interfaceRef, arguments, hasArguments := strings.Cut(rest, ")")

	if !isPair || !hasArguments {
		return line
	}

	for _, mapping := range []string{", InterfaceArguments = ", ", TargetArguments = ", ", InterfaceTypeArguments = ", ", StructTypeArguments = "} {
		if before, after, found := strings.Cut(arguments, mapping); found {
			_, after, _ = strings.Cut(after, "}")
			arguments = before + after
		}
	}

	closed := "[assembly: GoImplement<" + structRef + ", " + interfaceRef + ">"

	if arguments = strings.TrimPrefix(arguments, ", "); arguments != "" {
		closed += "(" + arguments + ")"
	}

	return closed + "]"
}

// isOpenGenericSpelling reports whether a type reference spells a generic type's DEFINITION (`Box<>`, `Pair<,>`).
func isOpenGenericSpelling(typeRef string) bool {
	open, isGeneric := strings.CutSuffix(typeRef, ">")

	return isGeneric && strings.HasSuffix(strings.TrimRight(open, ","), "<")
}

// splitImplementRecordTypes splits a GoImplement record's type-argument text ("S, I") on its
// separating comma. A GENERIC struct reference carries its own commas inside `<…>`
// (`nistCurve<ж<P224Point>>`), so angle-bracket depth is tracked rather than taking the first comma.
func splitImplementRecordTypes(inner string) (structRef string, interfaceRef string, ok bool) {
	depth := 0
	split := -1

	for i, r := range inner {
		switch r {
		case '<':
			if !opensChannelArrow(inner, i) {
				depth++
			}
		case '>':
			depth--
		case ',':
			if depth == 0 && split < 0 {
				split = i
			}
		}
	}

	if split < 0 {
		return "", "", false
	}

	return strings.TrimSpace(inner[:split]), strings.TrimSpace(inner[split+1:]), true
}

// emittedAdapterPairAnchors maps a pair's collision-group key to the metadata anchor CLASS the
// pair's record file is anchored to — the class go2cs-gen generates that pair's adapter into.
// Populated per capture under the reference test models, where a test compilation can carry TWO
// anchor files (the test class and the white-box bridge); empty everywhere else.
var emittedAdapterPairAnchors map[string]string

// captureAdapterPairsFromInfoFile re-reads a written package-info file and captures its pointer
// records as the authoritative pair set. Used by the -tests flow, whose variants reach the metadata
// file through more than one writer. A non-empty anchorClass additionally records, per pair, the
// class the file anchors generated adapters to; successive captures ACCUMULATE pairs so a
// two-anchor test layout captures both files.
func captureAdapterPairsFromInfoFile(packageInfoFileName string, anchorClass ...string) {
	contentBytes, err := os.ReadFile(packageInfoFileName)

	if err != nil {
		showWarning("Failed to read \"%s\" for adapter-name resolution: %s", packageInfoFileName, err)
		return
	}

	previous := emittedPointerAdapterPairs
	previousGeneric := emittedGenericPointerAdapterPairs
	previousFaceted := productionFacetedAdapterPairs
	previousValue := emittedValueAdapterPairs
	recordEmittedPointerAdapterPairs(strings.Split(string(contentBytes), "\n"))

	// The value pairs, and those of generic definitions, accumulate across a two-anchor capture as the pointer pairs
	// do below.
	if len(previousValue)+len(previousGeneric) > 0 {
		packageLock.Lock()
		emittedValueAdapterPairs = mergeAdapterPairs(emittedValueAdapterPairs, previousValue)
		emittedGenericPointerAdapterPairs = mergeAdapterPairs(emittedGenericPointerAdapterPairs, previousGeneric)
		packageLock.Unlock()
	}

	if len(anchorClass) > 0 && anchorClass[0] != "" {
		if emittedAdapterPairAnchors == nil {
			emittedAdapterPairAnchors = map[string]string{}
		}
		packageLock.Lock()
		for _, pair := range emittedPointerAdapterPairs {
			emittedAdapterPairAnchors[adapterGroupKey(pair[0], pair[1])] = anchorClass[0]
		}
		packageLock.Unlock()
	}

	// recordEmittedPointerAdapterPairs REPLACES the pair set with this file's records; a
	// two-anchor capture needs the union, so fold the earlier capture back in.
	if len(previous) > 0 {
		packageLock.Lock()
		emittedPointerAdapterPairs = mergeAdapterPairs(emittedPointerAdapterPairs, previous)

		// The facet set is folded back with the pairs it describes, or the earlier capture's
		// records would be in the union naming-blind — present as pairs, unfaceted as facts.
		for key, isProduction := range previousFaceted {
			if isProduction {
				productionFacetedAdapterPairs[key] = true
			}
		}
		packageLock.Unlock()
	}
}

// mergeAdapterPairs returns current followed by the pairs of previous it does not already hold.
func mergeAdapterPairs(current [][2]string, previous [][2]string) [][2]string {
	merged := make([][2]string, 0, len(previous)+len(current))
	seen := map[string]bool{}

	for _, pair := range append(append([][2]string{}, current...), previous...) {
		key := pair[0] + "|" + pair[1]

		if !seen[key] {
			seen[key] = true
			merged = append(merged, pair)
		}
	}

	return merged
}

// adapterNameMarker returns the deferred marker for a pointer-adapter reference. The payload is
// HEX-ENCODED for the same reason the DYNTYPE payload is: a rendered type name flows through string
// transformation passes (convertToCSTypeName, getAliasedTypeName, …) before reaching the output
// file, and raw type text would be corrupted in transit. Equal pairs yield an identical marker, so
// string comparisons on rendered references behave exactly as pair comparisons.
//
// identity, when given, is the struct's RECORD spelling, carried so a group whose foreign structs share
// a package name can extend this site's prefix (adapterStructSideCollisions.go); a site that names a
// local struct, or another assembly's adapter, passes none.
func adapterNameMarker(structBase string, interfaceTypeName string, identity ...string) string {
	text := structBase + adapterNameMarkerSep + interfaceTypeName

	if len(identity) > 0 && identity[0] != "" {
		text += adapterNameMarkerSep + identity[0]
	}

	payload := hex.EncodeToString([]byte(text))
	return adapterNameMarkerPrefix + payload + adapterNameMarkerSuffix
}

// rootAdapterMarkers names the adapters text calls through declaring's package class instead of a converted file's import
// alias (`lib.BaseжNode`), which a package info file does not have.
func rootAdapterMarkers(text string, declaring *types.Package) string {
	before, rest, found := strings.Cut(text, adapterNameMarkerPrefix)

	if !found {
		return text
	}

	payload, after, _ := strings.Cut(rest, adapterNameMarkerSuffix)

	if structBase, interfaceTypeName, ok := adapterNameMarkerPair(payload); ok {
		if i := strings.LastIndex(structBase, "."); i >= 0 && declaring != nil {
			class := globalQualifyForcingTarget(convertImportPathToNamespace(declaring.Path(), PackageSuffix))
			payload = strings.TrimSuffix(strings.TrimPrefix(adapterNameMarker(class+structBase[i:], interfaceTypeName, adapterNameMarkerIdentity(payload)), adapterNameMarkerPrefix), adapterNameMarkerSuffix)
		}
	}

	return before + adapterNameMarkerPrefix + payload + adapterNameMarkerSuffix + rootAdapterMarkers(after, declaring)
}

// adapterNameMarkerPair decodes a marker payload back to its (structBase, interfaceTypeName) pair.
func adapterNameMarkerPair(payload string) (string, string, bool) {
	decoded, err := hex.DecodeString(payload)

	if err != nil {
		return "", "", false
	}

	structBase, interfaceTypeName, ok := strings.Cut(string(decoded), adapterNameMarkerSep)

	if !ok {
		return "", "", false
	}

	interfaceTypeName, _, _ = strings.Cut(interfaceTypeName, adapterNameMarkerSep)

	return structBase, interfaceTypeName, true
}

// adapterNameMarkerIdentity returns the struct identity a marker payload carries, or "" for none.
func adapterNameMarkerIdentity(payload string) string {
	decoded, err := hex.DecodeString(payload)

	if err != nil {
		return ""
	}

	parts := strings.SplitN(string(decoded), adapterNameMarkerSep, 3)

	if len(parts) < 3 {
		return ""
	}

	return parts[2]
}

// adapterInterfaceSimpleName reduces an interface reference to the bare last-dot segment the
// adapter name composes from — the same reduction adapterTypeRef applied inline before markers,
// and the same one the generator's GetSimpleName performs.
func adapterInterfaceSimpleName(interfaceTypeName string) string {
	simple := interfaceTypeName

	if idx := strings.LastIndex(simple, "."); idx >= 0 {
		simple = simple[idx+1:]
	}

	return stripSanitizationMarkers(simple)
}

// stripAdapterInterfaceTypeArgs drops a CLOSED generic argument list from an interface REFERENCE,
// BEFORE any last-dot scan runs over it. It is the interface-side twin of splitAdapterStructReference's
// first step and exists for the same reason: the last-dot scan otherwise runs INSIDE the argument
// list and yields the ARGUMENT's tail segment — `keyedLike<go.p.named>` reducing to `named>`, and a
// nested `outer<inner<x>>` to `x>>` — which is not a name any class can carry.
//
// Every name and every collision key applies it, on both halves: the generator reads the interface's
// name from its symbol. adapterInterfaceSimpleName itself does not strip, so each caller does.
//
// ⚠ THE INPUT CONTRACT IS AN INTERFACE REFERENCE, NEVER A BOX FORM, and that is caller discipline
// rather than construction (C2, mailbox 767c73dd1 §4). Handed `ж<T>` this returns the bare marker
// glyph: the guard excludes only a name STARTING with '<', so a box form satisfies it. Every call
// site today passes an interface reference — a GoImplement's interface side is never a box — but
// the next caller is the one that finds out, and "correct through today's callers" is exactly the
// coupling adapterResolvedName strips its own input to avoid.
func stripAdapterInterfaceTypeArgs(interfaceTypeName string) string {
	if idx := strings.Index(interfaceTypeName, "<"); idx > 0 && strings.HasSuffix(interfaceTypeName, ">") {
		return interfaceTypeName[:idx]
	}

	return interfaceTypeName
}

// adapterInterfacePackagePrefix returns the disambiguating prefix ("io_") for a FOREIGN interface
// reference, derived from the package class segment that precedes the type ("io_package.Reader").
// Returns "" for a LOCAL interface (a bare, undotted name), which never takes a qualifier: at most
// one member of a colliding group can be local, so leaving it bare is always unambiguous and keeps
// the Go-like short form for the package's own interface. Mirrors the generator's
// ForeignPackagePrefix on the struct side, and the converter's own `getSanitizedIdentifier(pkg) +
// "_"` composition at foreign-struct cast sites.
func adapterInterfacePackagePrefix(interfaceTypeName string) string {
	idx := strings.LastIndex(interfaceTypeName, ".")

	if idx < 0 {
		return ""
	}

	return packageClassPrefix(interfaceTypeName[:idx])
}

// packageClassPrefix reduces a type reference's qualifier to the generator's flattened package
// prefix: "go.compress.flate_package" → "flate_". A qualifier that is not a package class (an
// enclosing type, say) yields "" — no qualification is possible or wanted there.
func packageClassPrefix(qualifier string) string {
	if dot := strings.LastIndex(qualifier, "."); dot >= 0 {
		qualifier = qualifier[dot+1:]
	}

	if !strings.HasSuffix(qualifier, PackageSuffix) {
		return ""
	}

	return strings.TrimSuffix(qualifier, PackageSuffix) + "_"
}

// adapterNameCollisionSet returns the composed adapter names that MORE THAN ONE distinct interface
// maps to, computed over the final emitted pointer records. Grouping keys on the composed name —
// struct side included — because two records sharing an interface simple name do NOT collide when
// their struct sides differ: compress/gzip records both `<Reader, io.Reader>` and
// `<bufio.Reader, flate.Reader>`, which compose `ReaderжReader` and `bufio_ReaderжReader`. Keying on
// the interface simple name alone would call that a collision and rename a validated package's
// adapters for nothing.
func adapterNameCollisionSet(pairs [][2]string) map[string]bool {
	groups := map[string]map[string]bool{}

	for _, pair := range pairs {
		key := adapterGroupKey(pair[0], pair[1])

		if groups[key] == nil {
			groups[key] = map[string]bool{}
		}

		groups[key][stripAdapterInterfaceTypeArgs(pair[1])] = true
	}

	colliding := map[string]bool{}

	for name, interfaces := range groups {
		if len(interfaces) > 1 {
			colliding[name] = true
		}
	}

	return colliding
}

// adapterProductionNameKeepers returns the collision-group keys in which a PRODUCTION-faceted
// record KEEPS the unprefixed name — rule 2 of the pass separation above: the group collides and
// exactly ONE of its members carries the facet, so that member's already-compiled production text
// is what the union must reproduce.
//
// Two or more faceted members (rule 3) deliberately yield NO keeper: that group collided in the
// production pass too, the production text therefore already spells the PREFIXED names, and the
// ordinary rule is what reproduces them. Exempting one of them would rename a production site in
// the opposite direction — the same defect, mirrored.
//
// ⚠ THE DEGENERATE CASE IS WARNED, NOT SILENTLY MIS-NAMED. Rule 2 tells the unfaceted members to
// "take the interface prefix", and a LOCAL interface's prefix is the empty string — so a group
// whose faceted member keeps the bare name and whose unfaceted member is local would compose ONE
// name twice, which the generator reports as CS0102 at a site that reads like a converter bug.
// No corpus package reaches it: every member of every recompile-model collision group today has a
// foreign interface (crypto/sha3's hash.Hash and fips140.Hash; crypto/ecdh, the in-set negative
// control, has no collision at all). The shape is stated and named rather than machinery built for
// it, so the package that reaches it first arrives with its own name in the warning instead of an
// unexplained duplicate class.
func adapterProductionNameKeepers(pairs [][2]string, colliding map[string]bool) map[string]bool {
	facetedCounts := map[string]int{}
	groupMembers := map[string][][2]string{}

	for _, pair := range pairs {
		key := adapterGroupKey(pair[0], pair[1])

		if !colliding[key] {
			continue
		}

		groupMembers[key] = append(groupMembers[key], pair)

		if adapterPairIsProductionFaceted(pair) {
			facetedCounts[key]++
		}
	}

	keepers := map[string]bool{}

	for key, count := range facetedCounts {
		if count != 1 {
			continue
		}

		keepers[key] = true

		for _, pair := range groupMembers[key] {
			if adapterPairIsProductionFaceted(pair) {
				continue
			}

			if adapterInterfacePackagePrefix(stripAdapterInterfaceTypeArgs(pair[1])) == "" {
				showWarning("Adapter name \"%s\" cannot be separated by pass: the production record keeps the unprefixed name and the test-half record for interface \"%s\" is LOCAL, so it has no prefix to take", key, pair[1])
			}
		}
	}

	return keepers
}

// adapterGroupKey is the collision-grouping key for a pair. ONLY a key — never emitted. The same
// struct reaches this code in three spellings that must all group together: a GoImplement record's
// package-class form ("bufio_package.Reader"), a cast site's flattened foreign form
// ("bufio_Reader"), and a cast site's NAMESPACE-qualified form ("os.File", naming an adapter class
// that lives in another assembly). All normalize to the generator's "<pkg>_<Simple>", which is what
// AdapterStructKey computes from the symbol on the other side. The interface side drops a closed
// instantiation's argument list, which never reaches the class name: the generator's
// PointerAdapterGroupKey reads the interface symbol's own name.
func adapterGroupKey(structBase string, interfaceTypeName string) string {
	return adapterStructKey(structBase) + PointerPrefix + adapterInterfaceSimpleName(stripAdapterInterfaceTypeArgs(interfaceTypeName))
}

// splitAdapterStructReference breaks a struct spelling into its immediate qualifier and its simple
// name — the one piece of parsing every adapter-naming decision starts from.
//
//	"go.io_test_package.Buffer"  -> ("io_test_package", "Buffer")
//	"bytes_package.Reader<int>"  -> ("bytes_package",   "Reader")
//	"Buffer"                     -> ("",                "Buffer")
//
// Two details are load-bearing. A generic suffix is dropped first, because `Reader<T>` names the
// same adapter struct as `Reader` and the '<' would otherwise swallow the rest of the scan. And
// only the LAST qualifier segment is kept: a fully-qualified spelling like "go.io_test_package.X"
// carries the namespace too, but the generator compares against a package CLASS name, so
// "io_test_package" is the part that can match.
//
// The qualifier is returned as spelled — callers decide what it means. adapterStructKey strips the
// "_package" suffix to build the generator's "<pkg>_<Simple>" key; adapterStructQualifierClass
// instead REQUIRES that suffix and returns the class name whole.
func splitAdapterStructReference(structBase string) (qualifier, simpleName string) {
	base := structBase

	if idx := strings.Index(base, "<"); idx >= 0 {
		base = base[:idx]
	}

	idx := strings.LastIndex(base, ".")

	if idx < 0 {
		return "", base
	}

	qualifier = base[:idx]

	if dot := strings.LastIndex(qualifier, "."); dot >= 0 {
		qualifier = qualifier[dot+1:]
	}

	return qualifier, base[idx+1:]
}

// adapterStructKey normalizes any of those struct spellings to "<pkg>_<Simple>".
func adapterStructKey(structBase string) string {
	qualifier, simpleName := splitAdapterStructReference(structBase)

	// A bare spelling has no package to prefix with — it is already the key.
	if qualifier == "" {
		return stripSanitizationMarkers(simpleName)
	}

	// A qualifier naming the LOCAL package class is not foreign, however it is spelled.
	if adapterStructQualifierIsLocal(qualifier) {
		return stripSanitizationMarkers(simpleName)
	}

	return strings.TrimSuffix(qualifier, PackageSuffix) + "_" + stripSanitizationMarkers(simpleName)
}

// adapterStructQualifierIsLocal reports whether a struct spelling's QUALIFIER names the package
// class whose members compile into THIS assembly. It is the converter's half of the generator's
// own locality test — AdapterStructKey's `container == packageClassName`, which decides bare
// versus `<pkg>_<Simple>` on the other side of the SAME key — and the generator's doc states the
// contract the two share: "the two must agree or the collision groups diverge".
//
// They diverged for one spelling. A RECORD names the local class outright (`sha3_package.SHA3`,
// or bare after stripLocalTypeQualifier), but a CAST SITE in an external `<pkg>_test` variant
// reaches the package under test through the USING ALIAS the converter itself minted for it
// (`using sha3 = go.crypto.sha3_package;` — visitImportSpec's isPackageUnderTest arm), so its
// qualifier is the Go package NAME, carrying no PackageSuffix for the trim below to find. The key
// therefore composed the FOREIGN form `sha3_SHA3` while the generator, resolving the symbol,
// composed bare `SHA3`: the group SPLIT, `colliding` was keyed on a name no cast site asked about,
// and every reference took the unprefixed name for a class the generator never emits. crypto/sha3
// is the corpus instance — SHA3 reaches hash.Hash and fips140.Hash, so the generator prefixes
// BOTH members and no `SHA3жHash` exists at all (CS0246/CS0426).
//
// Both spellings are tested, against the SAME testLocalTypePrefixes the record side strips with
// (stripLocalTypeQualifier), so the two halves cannot drift apart again. That set is populated
// ONLY under the recompile model — both reference models clear testPackageName precisely so the
// production package binds as an ordinary import (see the model branch in convertTestPackage) —
// which is exactly the locality this test is asking about: under a reference model the package
// under test is a separate assembly and its structs ARE foreign, so the set is empty, this
// returns false, and compress/flate's `flate_WriterжWriter` and every other foreign key stand
// unchanged.
func adapterStructQualifierIsLocal(qualifier string) bool {
	if qualifier == "" || len(testLocalTypePrefixes) == 0 {
		return false
	}

	for _, prefix := range testLocalTypePrefixes {
		localClass := prefix

		if dot := strings.LastIndex(localClass, "."); dot >= 0 {
			localClass = localClass[dot+1:]
		}

		// The record's spelling names the class whole; the alias spelling is the class name minus
		// its PackageSuffix, which is what the alias is minted from.
		if qualifier == localClass || qualifier+PackageSuffix == localClass {
			return true
		}
	}

	return false
}

// emittedAdapterPair finds the RECORD pair a cast's (structBase, interfaceTypeName) spelling
// belongs to, or ok=false when the pair was never recorded in a test metadata anchor — imported
// adapters have markers too, but must keep pointing at their defining production assembly rather
// than being redirected into a test anchor. The record's spelling — not the cast's — is what the
// generator derives the emitted adapter class name from, so the caller composes the anchored
// reference from the returned pair. A dot-less cast spelling additionally matches on the bare
// simple name, because a cast in the record's own declaring scope legitimately spells the struct
// unqualified while the record carries the qualified form.
//
// The simple-name fallback is TWO-tiered, because a bare cast spelling is ambiguous the same way
// a bare C# name is: io's tests declare their own `Buffer` while `using static io_package` (and
// the record set also carries `bytes_package.Buffer`), and C# binds the bare name to the
// VARIANT'S OWN nested type before any import. So among simple-name candidates, a record the
// generator will treat as LOCAL to its anchor (struct's package class == the anchor class it
// generates into — the exact AdapterStructKey locality test) wins over a foreign record; taking
// the first candidate in record order instead handed every `*Buffer` cast to bytes_BufferжReader
// (CS1503 ×20, the io wall's reappearance). Exact-key matches run as a full pass FIRST so a
// fallback match on an early pair can never shadow an exact match on a later one.
func emittedAdapterPair(pairs [][2]string, structBase, interfaceTypeName string) ([2]string, bool) {
	rawStructKey := adapterStructKey(structBase)
	structKey := strings.TrimPrefix(rawStructKey, ShadowVarMarker)

	// ⚠⚠ BOTH SIDES OF THIS COMPARISON STRIP, and they must, because the two sides arrive in
	// DIFFERENT SPELLINGS: `interfaceTypeName` comes from the deferred marker — already stripped by
	// adapterTypeRef — while `pair[1]` comes from the emitted `[assembly: GoImplement<…>]` lines,
	// which carry the CLOSED instantiation. Strip one and not the other and the keys differ for every
	// generic interface, the lookup misses, and the anchored branch above it is SKIPPED — so the cast
	// site takes the bare resolved name and loses the anchor class it needed: the right identifier,
	// unqualified, CS0246 under the white-box model.
	lookupRef := stripAdapterInterfaceTypeArgs(interfaceTypeName)
	interfaceKey := strings.TrimPrefix(adapterInterfacePackagePrefix(lookupRef), ShadowVarMarker) + adapterInterfaceSimpleName(lookupRef)

	matchesInterface := func(pair [2]string) bool {
		pairRef := stripAdapterInterfaceTypeArgs(pair[1])

		return strings.TrimPrefix(adapterInterfacePackagePrefix(pairRef), ShadowVarMarker)+adapterInterfaceSimpleName(pairRef) == interfaceKey
	}

	// The struct spelled exactly as the cast spells it wins first: Go names one Δ apart (`Matrix` beside
	// `ΔMatrix`, both Go's own) strip to one key, and record order would hand ΔMatrix's cast to Matrix's pair.
	// A collision-renamed struct whose cast and record spell it alike matches here too; one spelled apart
	// still meets its record in the stripped pass below.
	for _, pair := range pairs {
		if matchesInterface(pair) && adapterStructKey(pair[0]) == rawStructKey {
			return pair, true
		}
	}

	for _, pair := range pairs {
		if matchesInterface(pair) && strings.TrimPrefix(adapterStructKey(pair[0]), ShadowVarMarker) == structKey {
			return pair, true
		}
	}

	if strings.Contains(structBase, ".") {
		return [2]string{}, false
	}

	fallback := [2]string{}
	haveFallback := false

	for _, pair := range pairs {
		if !matchesInterface(pair) {
			continue
		}

		pairSimple := pair[0]

		if dot := strings.LastIndex(pairSimple, "."); dot >= 0 {
			pairSimple = pairSimple[dot+1:]
		}

		if stripSanitizationMarkers(pairSimple) != stripSanitizationMarkers(structBase) {
			continue
		}

		if qualifier := adapterStructQualifierClass(pair[0]); qualifier != "" && qualifier == emittedAdapterPairAnchors[adapterGroupKey(pair[0], pair[1])] {
			return pair, true
		}

		if !haveFallback {
			fallback, haveFallback = pair, true
		}
	}

	return fallback, haveFallback
}

// adapterStructQualifierClass returns the package CLASS that qualifies a record's struct spelling
// ("go.io_test_package.Buffer" → "io_test_package", "bytes_package.Buffer" → "bytes_package"),
// or "" for a bare spelling or a non-package qualifier. This is the converter-side spelling of
// the generator's `structType.ContainingType.Name`, which AdapterStructKey compares against its
// anchor class to decide local (bare) vs foreign (`<pkg>_`-prefixed) naming.
func adapterStructQualifierClass(structBase string) string {
	qualifier, _ := splitAdapterStructReference(structBase)

	// A bare spelling has no qualifier, and a qualifier that is not a package class (some other
	// enclosing type) is not what the generator compares against — report neither.
	if qualifier == "" || !strings.HasSuffix(qualifier, PackageSuffix) {
		return ""
	}

	return qualifier
}

// anchoredAdapterMemberName composes the adapter class name go2cs-gen will emit for a
// test-anchored pair, from the RECORD's spellings: adapterStructKey normalizes a qualified
// production struct to the generator's foreign `<pkg>_<Simple>` form and leaves a variant-local
// bare name bare — exactly the generator's local-vs-foreign naming split. A record whose struct
// is QUALIFIED by the very anchor class it generates into (`go.io_test_package.Buffer` anchored
// at `io_test_package` — the record writer qualifies past bridge/using-static hiding) is LOCAL
// to the generator (`container == packageClassName` in its AdapterStructKey), so it composes the
// bare simple name, never `io_test_Buffer`. The interface side mirrors adapterResolvedName's
// collision handling on the same record spellings.
//
// ⚠ The shadow marker STAYS on the struct part. The generator names a local adapter from
// `adapterBaseName`, which is the C# type name verbatim (`Δhandler`), and a foreign one from
// `GetSimpleName(structName)` — neither strips the marker — so stripping it here composed a
// reference to a class that is never emitted. net/http's internal test variant declares
// `type handler struct{ i int }` (server_test.go), shadow-renamed to `Δhandler`: the generator
// minted `ΔhandlerжΔHandler` while every cast site referenced `handlerжΔHandler`, CS0426 ×9. The
// marker belongs to the C# IDENTITY of the type, not to a rendering convention — adapterStructKey
// strips it for GROUPING, which is right, and that key must not double as the emitted name.
// Reached only through the `-tests` metadata-anchored path (resolveAdapterNameMarkers takes an
// anchor only from testConversion; a production conversion resolves through adapterResolvedName,
// which never stripped), so the corpus cannot move.
func anchoredAdapterMemberName(pair [2]string, colliding map[string]bool, keepsProductionName bool) string {
	structPart := adapterStructKey(pair[0])

	// ⚠ THE ONE SITE THE MARKER'S OWN STRIP DOES NOT REACH. adapterTypeRef strips before writing the
	// deferred marker, so adapterResolvedName inherits a stripped name for free — but this function
	// takes pair[1] from the EMITTED `[assembly: GoImplement<…>]` lines, which carry the CLOSED
	// instantiation. Without the strip its last-dot lands inside the argument list and the member is
	// named for the ARGUMENT (`probe_digestжnamed>`), where the generator emits `digestжkeyedLike`.
	// Reached only under the white-box `-tests` model (testConversion.go:1331 is the sole caller that
	// passes an anchor), which is why no corpus row has shown it.
	interfaceRef := stripAdapterInterfaceTypeArgs(pair[1])
	ifaceSimple := adapterInterfaceSimpleName(interfaceRef)

	if qualifier := adapterStructQualifierClass(pair[0]); qualifier != "" && qualifier == emittedAdapterPairAnchors[adapterGroupKey(pair[0], pair[1])] {
		// The struct is qualified by the very anchor class the generator emits into, so it is
		// LOCAL there and takes the bare simple name — never the foreign "<pkg>_<Simple>" form.
		_, simpleName := splitAdapterStructReference(pair[0])
		structPart = stripSanitizationMarkers(simpleName)
	}

	// keepsProductionName is the pass separation (rule 2): a colliding group's sole
	// production-faceted member renders exactly as a non-colliding one would, because that is what
	// the production pass already wrote into the production .cs this assembly recompiles.
	if keepsProductionName || !colliding[adapterGroupKey(pair[0], pair[1])] {
		return structPart + PointerPrefix + ifaceSimple
	}

	// ⚠ The QUALIFIER takes the stripped reference too, and that is a second defect rather than a
	// tidiness: unstripped, adapterInterfacePackagePrefix reads its prefix out of the ARGUMENT's
	// package (`keyedLike<other_package.named>` yielding `other_`), where the generator derives it
	// from the INTERFACE symbol. The stopped sub-agent's arms found this one (COORD 938bb886f) and
	// it is adopted here rather than re-derived.
	return structPart + PointerPrefix + adapterInterfacePackagePrefix(interfaceRef) + ifaceSimple
}

// adapterResolvedName renders the final adapter class REFERENCE for a pair. The struct side is
// emitted VERBATIM — it is not merely a name fragment but the reference's path, and rewriting it
// broke `new os.FileжWriter(f)` (namespace `os`, adapter class `FileжWriter`, generated in os's own
// assembly) into a bare `FileжWriter` that resolves nowhere, CS0246. Only the interface side is
// ever rewritten, and only for a colliding group.
func adapterResolvedName(structBase string, interfaceTypeName string, colliding map[string]bool, keepsProductionName bool) string {
	// ⚠ STRIPPED HERE TOO, although in production this name arrives from the deferred marker and
	// adapterTypeRef has already stripped it. Relying on that would make this function correct only
	// through its one caller — and the sibling that DID rely on an upstream spelling
	// (emittedAdapterPair, whose two sides arrive stripped and unstripped) is precisely what broke.
	// A name-composing site strips its own input; the coupling is not worth the line it saves.
	//
	// The colliding lookup meets the set in one spelling, because adapterGroupKey strips the closed
	// instantiation the records carry as well as this name.
	interfaceRef := stripAdapterInterfaceTypeArgs(interfaceTypeName)
	ifaceSimple := adapterInterfaceSimpleName(interfaceRef)

	// The pass separation (rule 2), as at anchoredAdapterMemberName. This is the arm the RECOMPILE
	// model takes — it resolves through the plain, unanchored path by design — so it is the one
	// that decides whether a test-half cast onto a production record's pair spells the production
	// name. It does when that pair is the group's sole faceted member, and the generator, reading
	// the same facet, mints exactly that class.
	if keepsProductionName || !colliding[adapterGroupKey(structBase, interfaceTypeName)] {
		return structBase + PointerPrefix + ifaceSimple
	}

	// The LOCAL member of a colliding group keeps the bare name (prefix is empty for it).
	return structBase + PointerPrefix + adapterInterfacePackagePrefix(interfaceRef) + ifaceSimple
}

// resolveAdapterNameMarkers rewrites deferred pointer-adapter markers in the given output files
// once the package's GoImplement records are final. Called after writePackageInfoFile (whose
// alias-covered skip and interface-inheritance prune decide the authoritative set), mirroring
// resolveDynamicTypeMarkers' post-barrier text pass. A marker whose pair never reached a record —
// possible when a cast is emitted for a pair the prune later drops — still resolves, to the
// unqualified name it would have had, so no marker can survive into the output.
func resolveAdapterNameMarkers(outputFileNames []string, metadataAnchor ...string) {
	packageLock.Lock()
	pairs := make([][2]string, len(emittedPointerAdapterPairs))
	copy(pairs, emittedPointerAdapterPairs)
	namedPairs := mergeAdapterPairs(pairs, emittedGenericPointerAdapterPairs)
	packageLock.Unlock()

	colliding := adapterNameCollisionSet(namedPairs)
	keepers := adapterProductionNameKeepers(namedPairs, colliding)
	axisDepths := computeAdapterAxisDepths(namedPairs, adapterGroupKey)
	defaultAnchor := ""
	if len(metadataAnchor) > 0 {
		defaultAnchor = metadataAnchor[0]
	}

	// The file walking is shared with the dynamic-type pass — see rewriteDeferredMarkers
	// (deferredMarkerOperations.go); only the pair resolution below is specific to adapters.
	rewriteDeferredMarkers(outputFileNames, "adapter-name", adapterNameMarkerPrefix, adapterNameMarkerSuffix,
		func(fileName string, line int, payload string) (string, bool) {
			structBase, interfaceTypeName, ok := adapterNameMarkerPair(payload)

			if !ok {
				// A payload that will not decode names no pair, so there is nothing to resolve to. Dropping the
				// marker leaves `new (x)`, which cannot compile, so the pass refuses (GO2CS2014; review of the
				// godebug change, 2026-11-19) instead of warning under an exit code of 0. The marker is still replaced,
				// THIS occurrence only, so the rewrite loop ends and a test observing the refusal sees each bad one.
				refuseMarkerPass(fmt.Sprintf("%s:%d", fileName, line), "an adapter-name marker's payload does not decode, so the cast it stands for names no adapter")
				return "", false
			}

			// The struct is an unnamed one that a declaration after the cast lifts: its name is known now.
			structBase, _ = resolvedDynamicTypeText(structBase)

			// The RECORD the cast belongs to, looked up for EVERY marker rather than only for the
			// anchored path: the facet is a property of the record, and the marker carries the
			// cast's own spelling (which is the whole reason adapterStructQualifierIsLocal exists).
			// A marker whose pair was never recorded keeps its old, unfaceted answer.
			pair, pairFound := emittedAdapterPair(pairs, structBase, interfaceTypeName)
			keepsProductionName := pairFound &&
				keepers[adapterGroupKey(pair[0], pair[1])] &&
				adapterPairIsProductionFaceted(pair)

			resolvedName := adapterResolvedName(structBase, interfaceTypeName, colliding, keepsProductionName)

			// A group whose members the package name does not separate takes a namespace depth
			// (adapterStructSideCollisions.go); every other group keeps the name above.
			deeper := axisDepths.needed(adapterGroupKey(structBase, interfaceTypeName))

			if deeper {
				resolvedName = adapterAxisResolvedName(structBase, adapterRecordSpelling(namedPairs, 1, interfaceTypeName), adapterRecordSpelling(namedPairs, 0, adapterNameMarkerIdentity(payload)), colliding, keepsProductionName, axisDepths)
			}
			if defaultAnchor != "" && pairFound {
				anchorClass := emittedAdapterPairAnchors[adapterGroupKey(pair[0], pair[1])]
				if anchorClass == "" {
					anchorClass = defaultAnchor
				}

				// The generator names the class by the same depth in a test's metadata: a suite of klauspost/compress's lzw that
				// reads the standard library's lzw beside it has klauspost_compress_lzw_ReaderжReader and go_compress_lzw_ReaderжReader.
				// An internal test's cast of the package's own type spells the class whole and carries no identity: that is its record's.
				if !deeper {
					resolvedName = anchoredAdapterMemberName(pair, colliding, keepsProductionName)
				} else if adapterNameMarkerIdentity(payload) == "" {
					resolvedName = adapterAxisResolvedName(adapterStructKey(structBase), adapterRecordSpelling(namedPairs, 1, interfaceTypeName), adapterRecordSpelling(namedPairs, 0, structBase), colliding, keepsProductionName, axisDepths)
				}

				resolvedName = anchorClass + "." + resolvedName
			}

			// The pair resolves identically wherever it appears, so substitute every occurrence.
			return resolvedName, true
		})

	packageLock.Lock()
	valuePairs := make([][2]string, len(emittedValueAdapterPairs))
	copy(valuePairs, emittedValueAdapterPairs)
	packageLock.Unlock()

	valueColliding := valueAdapterNameCollisionSet(valuePairs)
	valueAxisDepths := computeAdapterAxisDepths(valuePairs, valueAdapterGroupKey)

	rewriteDeferredMarkers(outputFileNames, "value-adapter-name", valueAdapterNameMarkerPrefix, valueAdapterNameMarkerSuffix,
		func(fileName string, line int, payload string) (string, bool) {
			composed, structSimple, interfaceTypeName, ok := valueAdapterNameMarkerParts(payload)
			identity := valueAdapterNameMarkerIdentity(payload)

			if !ok {
				refuseMarkerPass(fmt.Sprintf("%s:%d", fileName, line), "a value-adapter-name marker's payload does not decode, so the conversion it stands for names no adapter")
				return "", false
			}

			if valueAxisDepths.needed(valueAdapterGroupKey(structSimple, interfaceTypeName)) {
				return valueAdapterAxisResolvedName(composed, structSimple, adapterRecordSpelling(valuePairs, 1, interfaceTypeName), adapterRecordSpelling(valuePairs, 0, identity), valueColliding, valueAxisDepths), true
			}

			return valueAdapterResolvedName(composed, structSimple, interfaceTypeName, valueColliding), true
		})

	// The number a closed adapter takes after its name (closedCarrier.go).
	resolveClosedAdapterMarkers(outputFileNames)
}

// THE VALUE FORM. A value adapter class (go2cs-gen's value route: a struct from another assembly,
// a named func type, a closed carrier, or an interface source) is named
// `[<pkg>_]<structSimple>ᴠ<ifaceSimple>`, and has the pointer form's blind spot: one source type
// converted by value to two interfaces sharing a simple name composes one class name twice
// (CS0102 + CS0111 + CS8646). k8s.io/client-go's flowcontrol is the case that reached it: its own
// `Clock` embeds clock.PassiveClock, and `clock.RealClock{}` is converted to both its Clock and the
// foreign clock.Clock, so both records composed `clock_RealClockᴠClock`. The same
// collision-conditional rule applies: in a colliding group a FOREIGN interface takes its package
// prefix and the LOCAL one stays bare, so a package with no collision is byte-identical. The
// generator's collidingValueAdapterNames (ImplementGenerator.cs) groups the same records.
//
// Two differences from the pointer pass, both deliberate. The marker carries the name the cast site
// composed before markers existed, and a pair that does not collide resolves to exactly that text,
// so no other emission can move. And an interface is counted by its spelling WITHOUT a closed
// argument list, as the generator counts it by its open definition: the closed records a generic
// delegate folds into one class (zap's `anyFieldC[T]`) are one interface, not a collision.
//
// Named residual: value records carry no PRODUCTION facet. Under the recompile model a test-half
// record can join a production pair's group; where the production pair is the LOCAL interface the
// production text already spells the bare name and nothing moves, but where it is the FOREIGN one
// the union renames a class the production text names bare. No corpus package reaches either shape
// today (the shape itself was CS0102 until this pass), and the pointer form's facet is the remedy
// if one does.
const (
	valueAdapterNameMarkerPrefix = "«VADAPTER:"
	valueAdapterNameMarkerSuffix = ":VADAPTER»"
)

// emittedValueAdapterPairs holds the (structRef, interfaceRef) pairs of the value-form GoImplement
// records the package-info writer emitted, captured by the same parse as the pointer pairs.
var emittedValueAdapterPairs [][2]string

// valueRecordTypes returns the two type arguments of a VALUE-form GoImplement record line: no
// argument list, or one naming neither `Pointer = true` nor `ConstraintProxy = true` (a constraint
// proxy is not an adapter class). ok is false for any other line.
func valueRecordTypes(line string) (structRef string, interfaceRef string, ok bool) {
	inner, isRecord := strings.CutPrefix(strings.TrimSpace(line), "[assembly: GoImplement<")

	if !isRecord {
		return "", "", false
	}

	switch {
	case strings.HasSuffix(inner, ">]"):
		inner = strings.TrimSuffix(inner, ">]")
	case strings.HasSuffix(inner, ")]"):
		open := strings.LastIndex(inner, ">(")

		if open < 0 {
			return "", "", false
		}

		arguments := inner[open+2 : len(inner)-2]

		if strings.Contains(arguments, "Pointer = true") || strings.Contains(arguments, "ConstraintProxy = true") {
			return "", "", false
		}

		inner = inner[:open]
	default:
		return "", "", false
	}

	return splitImplementRecordTypes(inner)
}

// valueAdapterNameMarker returns the deferred marker for a value-adapter reference: the name the
// cast site composed, the struct part it was composed from, and the interface reference as given.
// Hex-encoded for the reason adapterNameMarker gives.
// identity, when given, is the struct's record spelling (see adapterNameMarker).
func valueAdapterNameMarker(composed string, structSimple string, interfaceTypeName string, identity ...string) string {
	text := composed + adapterNameMarkerSep + structSimple + adapterNameMarkerSep + interfaceTypeName

	if len(identity) > 0 && identity[0] != "" {
		text += adapterNameMarkerSep + identity[0]
	}

	payload := hex.EncodeToString([]byte(text))
	return valueAdapterNameMarkerPrefix + payload + valueAdapterNameMarkerSuffix
}

// valueAdapterNameMarkerParts decodes a value-adapter marker payload.
func valueAdapterNameMarkerParts(payload string) (composed string, structSimple string, interfaceTypeName string, ok bool) {
	decoded, err := hex.DecodeString(payload)

	if err != nil {
		return "", "", "", false
	}

	parts := strings.SplitN(string(decoded), adapterNameMarkerSep, 4)

	if len(parts) < 3 {
		return "", "", "", false
	}

	return parts[0], parts[1], parts[2], true
}

// valueAdapterNameMarkerIdentity returns the struct identity a value marker payload carries, or "".
func valueAdapterNameMarkerIdentity(payload string) string {
	decoded, err := hex.DecodeString(payload)

	if err != nil {
		return ""
	}

	parts := strings.SplitN(string(decoded), adapterNameMarkerSep, 4)

	if len(parts) < 4 {
		return ""
	}

	return parts[3]
}

// valueAdapterGroupKey is the collision-grouping key of a value pair: the normalized struct part,
// the infix and the interface's simple name with any closed argument list dropped. ONLY a key, never
// emitted.
//
// ⚠ THE KEY CARRIES NO ARITY. A closed generic interface's argument list never reaches the adapter's
// name (valueAdapterTypeRef), so `I<nint>` and a plain `I` of another package both compose
// `lib_RealᴠI`, ONE class name: they group, and the foreign one is qualified. An arity in the key
// would split them into two groups and leave both bare (CS0102). One struct converted to two
// instantiations of ONE generic interface counts as one interface in its group, so it is not
// qualified, and the second record's number separates the names (closedCarrier.go). go2cs-gen's
// ValueAdapterGroupKey (ImplementGenerator.cs) keys the same way.
func valueAdapterGroupKey(structBase string, interfaceTypeName string) string {
	return adapterStructKey(structBase) + ValueAdapterInfix + adapterInterfaceSimpleName(stripAdapterInterfaceTypeArgs(interfaceTypeName))
}

// valueAdapterNameCollisionSet returns the group keys that more than one distinct interface maps to
// over the emitted value records.
func valueAdapterNameCollisionSet(pairs [][2]string) map[string]bool {
	groups := map[string]map[string]bool{}

	for _, pair := range pairs {
		key := valueAdapterGroupKey(pair[0], pair[1])

		if groups[key] == nil {
			groups[key] = map[string]bool{}
		}

		groups[key][stripAdapterInterfaceTypeArgs(pair[1])] = true
	}

	colliding := map[string]bool{}

	for key, interfaces := range groups {
		if len(interfaces) > 1 {
			colliding[key] = true
		}
	}

	return colliding
}

// valueAdapterResolvedName renders a value-adapter reference: the cast site's own composition
// unless its pair collides, and then the interface side qualified by its package prefix (empty for
// the LOCAL interface, which keeps the bare name). The prefix is INSERTED after the infix of the
// composed text (`lib_RealᴠI` -> `lib_Realᴠlib_I`), so the composition's own spelling of the
// interface part is kept.
func valueAdapterResolvedName(composed string, structSimple string, interfaceTypeName string, colliding map[string]bool) string {
	if !colliding[valueAdapterGroupKey(structSimple, interfaceTypeName)] {
		return composed
	}

	interfaceRef := stripAdapterInterfaceTypeArgs(interfaceTypeName)
	prefix := adapterInterfacePackagePrefix(interfaceRef)

	if head := structSimple + ValueAdapterInfix; strings.HasPrefix(composed, head) {
		return head + prefix + composed[len(head):]
	}

	return structSimple + ValueAdapterInfix + prefix + adapterInterfaceSimpleName(interfaceRef)
}

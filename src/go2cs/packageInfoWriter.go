// packageInfoWriter.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// This file owns the emission of package_info.cs — the per-package metadata file that carries
// everything the go2cs-gen source generators and OTHER converted packages need to know about this
// one, but which has no place in the converted code itself.
//
// What lands there: the assembly-level GoImplement / GoImplicitConv records (which struct
// implements which interface, which conversions exist), the exported type aliases, the package
// doc comment. A package that imports this one reads its package_info.cs back — see
// importOperations.go — which is how a cross-package interface conversion knows an adapter class
// already exists rather than generating a second one.
//
// The writer merges with any existing file rather than overwriting, so records contributed by a
// hand-owned or test-variant conversion of the same package survive a reconvert.

package main

import (
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/ritchiecarroll/hashset"
	"golang.org/x/tools/go/packages"
)

// legacyInterfaceImplementationsFirstLine identifies the first line of the <InterfaceImplementations>
// explanatory block, which is the same in every wording the converter has emitted — so it locates the
// block for migrateProseBlock whatever the rest of it says.
const legacyInterfaceImplementationsFirstLine = "// As types are cast to interfaces in Go source code, the go2cs code converter"

// rootEscapePrefix is the C# root-namespace escape. The `-tests` alias-shadow machinery mints it
// (testAliasShadowOperations / convSelectorExpr) whenever a test package's own class shadows the
// leading segment of a qualified reference; a site that needs no escape renders the same type bare.
const rootEscapePrefix = "global::"

// dedupeRootEscapedRecords collapses assembly-record lines that differ ONLY by `global::` root
// escapes, returning the surviving lines still sorted.
//
// The record sections are HashSets of RENDERED TEXT, so two spellings of one type are two entries.
// That is invisible in a production conversion — the escape is a `-tests` phenomenon — but a test
// package registers the same (impl, interface) pair from several cast sites, and one escaped site
// is enough to double the record. go2cs-gen resolves both spellings to the SAME symbol, so it mints
// the adapter twice: net/http's `http_HandlerFuncᴠΔHandler` was emitted as both `-val.g.cs` and
// `-val.1.g.cs`, giving CS0102 + CS0111 ×5 + CS8646 ×2. Same family as the alias-spelling duplicate
// the covered-set skip above resolves for `os`'s dirEntry — a different way to spell one type, with
// the same consequence — which is why this is a shared pass over both record sections rather than a
// second special case inside either.
//
// The ESCAPED spelling wins a collapse. It is shadow-proof by construction, which is the whole
// reason the machinery minted it; keeping the bare form could reintroduce the very shadow the escape
// was emitted to defeat. Ties (each side escaped in a different record) fall to the lexicographically
// smaller line so the output stays deterministic. Merging is safe even where the bare form WOULD
// resolve elsewhere: that case means the bare record was already naming the wrong type.
func dedupeRootEscapedRecords(sortedLines []string) []string {
	best := map[string]string{}
	order := []string{}

	for _, line := range sortedLines {
		key := strings.ReplaceAll(line, rootEscapePrefix, "")
		existing, seen := best[key]

		if !seen {
			best[key] = line
			order = append(order, key)
			continue
		}

		if escapes, priorEscapes := strings.Count(line, rootEscapePrefix), strings.Count(existing, rootEscapePrefix); escapes > priorEscapes || (escapes == priorEscapes && line < existing) {
			best[key] = line
		}
	}

	result := make([]string, 0, len(order))

	for _, key := range order {
		result = append(result, best[key])
	}

	sort.Strings(result)

	return result
}

// interfaceImplementationsProseLines returns the <InterfaceImplementations> section's explanatory
// comment. Like every emitted-artifact comment it states what the section holds and the constraint
// that shape serves, and nothing about how it came to be that way — this text ships in every
// converted package, where a reader has no way to check a claim about the converter's past.
// package_info-template.txt carries the same lines for a file created from scratch; the two must
// agree, which the seam guard in lineEndingSeams_test.go asserts.
func interfaceImplementationsProseLines() []string {
	return []string{
		"// As types are cast to interfaces in Go source code, the go2cs code converter",
		"// will generate an assembly level `GoImplement` attribute for each unique cast.",
		"// This allows the interface to be implemented in the C# source code using source",
		"// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time",
		"// this way is what keeps startup free of reflection.",
	}
}

// migrateProseBlock rewrites a converter-owned explanatory block in a persisted package info file to
// its CURRENT wording. The block runs from legacyFirstLine to the line carrying marker (its section's
// opening tag), and is replaced by prose plus the blank line that separates the two. A file whose
// block already matches is rewritten to the identical text, so the pass is idempotent; a file that
// does not carry legacyFirstLine at all — one rendered fresh from the template — is returned
// untouched.
//
// Identifying a block by its FIRST LINE is what makes this safe: the blocks are converter-owned and
// were only ever emitted verbatim, so an exact match cannot land on user text, and a rewrite that
// keeps the first line (every one so far) needs no new anchor.
func migrateProseBlock(packageInfoLines []string, legacyFirstLine string, marker string, prose []string) []string {
	markerIndex := -1

	for i, line := range packageInfoLines {
		if strings.Contains(line, marker) {
			markerIndex = i
			break
		}
	}

	if markerIndex < 0 {
		return packageInfoLines
	}

	legacyStart := -1

	for i := range markerIndex {
		if strings.Contains(packageInfoLines[i], legacyFirstLine) {
			legacyStart = i
			break
		}
	}

	if legacyStart < 0 {
		return packageInfoLines
	}

	updated := make([]string, 0, len(packageInfoLines))
	updated = append(updated, packageInfoLines[:legacyStart]...)
	updated = append(updated, prose...)
	updated = append(updated, "")
	updated = append(updated, packageInfoLines[markerIndex:]...)

	return updated
}

// refuseDuplicateGlobalUsings fails the conversion when the <ImportedTypeAliases> section it is
// about to write would declare one `global using` NAME twice — which C# refuses outright (CS1537,
// "The using alias … appeared previously in this namespace"), so emitting it produces a file that
// cannot compile and says nothing about why.
//
// The section is a HashSet of rendered TEXT, so two declarations that agree on their target are
// already one line; a surviving duplicate name therefore always carries DISAGREEING targets, and
// both are named in the refusal. The shape is only reachable where lines from two sources meet —
// the seeded production metadata merged under mergeExisting against a test variant's own aliases —
// because a single conversion's aliases come from a map keyed by that same name.
//
// qualifiedImportedTypeAliases resolves the one shape the corpus has (crypto/ecdh), so this is the
// guard rather than the fix: a future third source of alias declarations gets a refusal naming the
// alias instead of a CS1537 in a build log several stages downstream. Only `global using` lines are
// examined — a FILE-LOCAL `using X = …;` binds nothing at compilation scope and legitimately
// shadows a global one of the same name.
func refuseDuplicateGlobalUsings(sortedLines []string, packageInfoFileName string) {
	declared := map[string]string{}

	for _, line := range sortedLines {
		declaration, isGlobal := strings.CutPrefix(strings.TrimSpace(line), "global using ")

		if !isGlobal {
			continue
		}

		name, target, found := strings.Cut(strings.TrimSuffix(declaration, ";"), " = ")

		if !found {
			continue
		}

		name, target = strings.TrimSpace(name), strings.TrimSpace(target)

		if previous, seen := declared[name]; seen {
			log.Fatalf("Refusing to write package info file \"%s\": the imported type alias \"%s\" is declared twice with different targets, \"%s\" and \"%s\". One `global using` name has exactly one meaning per compilation (CS1537); a second target must render fully qualified instead (see qualifiedImportedTypeAliases).\n",
				packageInfoFileName, name, previous, target)
		}

		declared[name] = target
	}
}

// exportedTypeAliasRecord renders one exported alias's GoTypeAlias record. A forward alias chain recorded a deferred
// marker the .cs files have since resolved (sqlite-cs W7), so each marker is resolved here too. One no registry answers
// is reported exactly as the .cs resolver reports its own (a warning, and a site for unresolvedDynamicTypeError): this
// package may never use the alias and build green, while every importer's `global using` copy of the record fails to
// parse (CS1730).
func exportedTypeAliasRecord(alias, typeName, packageInfoFileName string) string {
	resolvedTypeName, unresolved := resolvedDynamicTypeText(typeName)

	for _, signature := range unresolved {
		showWarning("Unresolved dynamic type %s in exported alias \"%s\"'s GoTypeAlias record in \"%s\"", signature, alias, packageInfoFileName)
		recordUnresolvedDynamicType(signature, packageInfoFileName, 0)
	}

	return fmt.Sprintf("[assembly: GoTypeAlias(\"%s\", \"%s\")]", alias, resolvedTypeName)
}

// writePackageInfoFile creates or updates a package information file (package_info.cs, or the
// test conversion's package_test_info.cs) by inserting the CURRENT package-scoped metadata
// globals (imported/exported type aliases, interface implementations, implicit conversions)
// into the file's marker sections. When mergeExisting is true each section's existing entries
// are preserved and merged with the new ones (single-file conversions, and the -tests path --
// which seeds package_test_info.cs from the production package_info.cs and then merges each
// test variant's additions); when false the sections are rebuilt from the current globals
// alone (whole-package conversions). Shared by processConversion and the test-conversion path
// so the emission semantics (pointer-form GoImplement unwrapping, alias-covered dedup,
// inheritance pruning, constraint proxies, numeric conversions, manual-type skips) can never
// drift between the two.
//
// It returns an error when the file cannot be read back or written (a full disk, an unwritable file), so the caller
// fails the package as it does for a source it could not write; the package's records would otherwise be an earlier
// conversion's, or missing. A missing marker section stays fatal: that is a converter defect, not the disk.
func writePackageInfoFile(packageInfoFileName string, mergeExisting bool) error {
	reportForeignPromotionStubs()

	var packageInfoLines []string

	if _, err := os.Stat(packageInfoFileName); err == nil {
		// Read all lines from existing package info file
		packageInfoBytes, err := os.ReadFile(packageInfoFileName)

		if err != nil {
			return fmt.Errorf("failed to read existing package info file \"%s\": %w", packageInfoFileName, err)
		}

		// EOL-agnostic: this file is READ BACK off disk, so its line endings are the checkout's, not
		// the converter's. Splitting on "\r\n" alone returns ONE element for an LF copy — every
		// marker scan below then fails and log.Fatals, so a clone that materializes LF (any
		// non-Windows checkout, or core.autocrlf=false) cannot convert a single package that already
		// has a committed package_info.cs (F3 in docs/PLAN-linux-operation.md). The WRITE path is
		// unchanged — each line is still emitted with "\r\n" — so output stays byte-identical.
		packageInfoLines = splitLines(string(packageInfoBytes))

		// A directory can change hands between releases: go1.26 split internal/runtime/syscall, and the
		// 1.24 package's per-GOOS folder linux/ became the package internal/runtime/syscall/linux. The
		// file found there is then ANOTHER package's, and adopting it copied that package's
		// `using static <its class>;` into the new one (CS0234). Only a file whose [GoPackage] stamp names
		// this package is adopted; anything else is replaced by the template, as if absent.
		if owner, adopted := packageInfoBelongsHere(packageInfoLines); !adopted {
			showWarning("\"%s\" is package %s's package_info.cs, not %s's; writing a fresh one from the template", packageInfoFileName, owner, packageName)
			packageInfoLines = nil
		}
	}

	if packageInfoLines == nil {
		// Generate new package info file from template. The template is pinned CRLF at CHECKOUT
		// (.gitattributes) and embedded at COMPILE time, so its endings are a property of the tree
		// the converter was built from — an attribute added after a clone was materialized does not
		// rewrite it. Split the same EOL-agnostic way so the emitted bytes are the writer's CRLF
		// either way, rather than a fresh package_info.cs being fatal on a tree that predates the pin.
		packageClassName := getSanitizedImport(fmt.Sprintf("%s%s", packageName, PackageSuffix))
		templateFile := fmt.Sprintf(string(packageInfoTemplate), packageNamespace+"."+packageClassName, packageNamespace, packageName, packageClassName)
		packageInfoLines = splitLines(templateFile)
	}

	// Converge a persisted file's converter-owned PROSE on its current wording. Only the marker
	// sections below are rebuilt from the live globals — every other line of an existing
	// package_info.cs is copied through verbatim — so without this a file keeps whichever wording
	// was current when it was first created, and the corpus carries as many versions of each block
	// as it has had rewrites.
	packageInfoLines = migrateProseBlock(packageInfoLines, legacyInterfaceImplementationsFirstLine,
		"<InterfaceImplementations>", interfaceImplementationsProseLines())

	// Converge every [GoPackage] stamp on the current rule, for the same reason: a persisted file
	// is copied through verbatim outside its marker sections, so without this a package whose
	// verbatim import path changed (or that predates the ImportPath stamp) would keep a stale one.
	packageInfoLines = convergeGoPackageStamps(packageInfoLines, packageNamespace)

	// Converge the declared namespace too: it moves when a package starts keeping its directory segment
	// (packageKeepsDirectorySegment), and a persisted file would otherwise keep the one it was created with.
	packageInfoLines = convergePackageNamespace(packageInfoLines, packageNamespace, getSanitizedImport(packageName+PackageSuffix))

	// Handle imported type aliases
	startLineIndex := -1
	endLineIndex := -1

	for i, line := range packageInfoLines {
		if strings.Contains(line, "<ImportedTypeAliases>") {
			startLineIndex = i
			continue
		}

		if strings.Contains(line, "</ImportedTypeAliases>") {
			endLineIndex = i
			break
		}
	}

	if startLineIndex >= 0 && endLineIndex >= 0 && startLineIndex < endLineIndex {
		// Read existing type aliases from package info file
		lines := hashset.HashSet[string]{}

		// If processing a single file, instead of all package files, merge type aliases. A persisted line that still
		// holds a dynamic-type marker was written before records resolved them (sqlite-cs W7) and never parses; it is
		// dropped, and this conversion writes the line again, resolved, if its alias is still here.
		if mergeExisting {
			for i := startLineIndex + 1; i < endLineIndex; i++ {
				line := packageInfoLines[i]

				if strings.Contains(line, dynamicTypeMarkerPrefix) {
					continue
				}

				lines.Add(strings.TrimSpace(line))
			}
		}

		// Add new type aliases to package info file (hashset ensures uniqueness). An imported alias
		// is emitted only when an emitted reference actually resolved through it — see
		// usedImportedTypeAliases for why an unused one must not be declared.
		for alias, typeName := range importedTypeAliases {
			if constImportedTypeAliases.Contains(alias) {
				continue
			}

			if !usedImportedTypeAliases.Contains(alias) {
				continue
			}

			// A key whose alias NAME the seeded production metadata already binds elsewhere
			// declares nothing here: its references render fully qualified instead
			// (getAliasedTypeName), so a second declaration of that one name would be pure
			// CS1537. See qualifiedImportedTypeAliases.
			if qualifiedImportedTypeAliases.Contains(alias) {
				continue
			}

			lines.Add(fmt.Sprintf("global using %s = %s;", typeAliasName(alias), typeName))
		}

		// Add package-qualifier aliases used by recorded GoImplicitConv attributes (e.g.
		// `abi.Type`). package_info.cs has no file-local `using abi = …`; emit a FILE-LOCAL `using`
		// (not `global` — that would clash with the per-file `using abi = …` other source files
		// already declare, CS1537) resolving each alias to its `go`-rooted namespace.
		for alias, namespace := range conversionPackageUsings {
			lines.Add(fmt.Sprintf("using %s = %s.%s;", alias, RootNamespace, namespace))
		}

		// The homes of the shape witnesses the package names (shapeWitnessHomeUsings), the same file-local form.
		for alias, namespace := range shapeWitnessHomeUsings {
			if _, declared := conversionPackageUsings[alias]; !declared {
				lines.Add(fmt.Sprintf("using %s = %s.%s;", alias, RootNamespace, namespace))
			}
		}

		// Sort lines
		sortedLines := lines.Keys()
		sort.Strings(sortedLines)

		refuseDuplicateGlobalUsings(sortedLines, packageInfoFileName)

		// Insert imported type aliases into package info file
		packageInfoLines = append(packageInfoLines[:startLineIndex+1],
			append(sortedLines, packageInfoLines[endLineIndex:]...)...)
	} else {
		log.Fatalf("Failed to find '<ImportedTypeAliases>...</ImportedTypeAliases>' section for inserting exported type aliases into package info file \"%s\"\n", packageInfoFileName)
	}

	// Handle exported type aliases
	startLineIndex = -1
	endLineIndex = -1

	for i, line := range packageInfoLines {
		if strings.Contains(line, "<ExportedTypeAliases>") {
			startLineIndex = i
			continue
		}

		if strings.Contains(line, "</ExportedTypeAliases>") {
			endLineIndex = i
			break
		}
	}

	if startLineIndex >= 0 && endLineIndex >= 0 && startLineIndex < endLineIndex {
		// Read existing type aliases from package info file
		lines := hashset.HashSet[string]{}

		// If processing a single file, instead of all package files, merge type aliases. A persisted line that still
		// holds a dynamic-type marker was written before records resolved them (sqlite-cs W7) and never parses; it is
		// dropped, and this conversion writes the line again, resolved, if its alias is still here.
		if mergeExisting {
			for i := startLineIndex + 1; i < endLineIndex; i++ {
				line := packageInfoLines[i]

				if strings.Contains(line, dynamicTypeMarkerPrefix) {
					continue
				}

				lines.Add(strings.TrimSpace(line))
			}
		}

		// Add new type aliases to package info file (hashset ensures uniqueness).
		for alias, typeName := range exportedTypeAliases {
			lines.Add(exportedTypeAliasRecord(alias, typeName, packageInfoFileName))
		}

		// Publish every purely-anonymous (no Go-level alias) struct/interface this package's own
		// conversion lifted, so a `-tests` reference-model conversion of an internal `_test.go` file
		// (export_test.go's whole reason to exist) can resolve a cross-assembly reference to the
		// SAME anonymous type by its structural signature rather than falling back to the raw Go
		// type text — see GoDynamicTypeLiftAttribute and seedProductionDynamicTypeLifts. The
		// signature is HEX-ENCODED, the same reasoning as dynamicTypeMarker
		// (dynamicTypeOperations.go): a struct signature can carry a field's backtick-quoted Go
		// struct TAG, which can itself carry double quotes and backslashes (`json:"a\"b"`), and hex
		// digits are the one encoding proof against every text transform between here and parsing.
		for signature, typeName := range publishedDynamicTypeNames() {
			lines.Add(fmt.Sprintf("[assembly: GoDynamicTypeLift(\"%s\", \"%s\")]", hex.EncodeToString([]byte(signature)), typeName))
		}

		// Publish every inline constraint lift that captures its own parameter, by DECLARATION (see
		// GoInlineConstraintLiftAttribute), so another package instantiating the declaration names it too.
		for _, record := range publishedInlineConstraintLiftRecords() {
			lines.Add(record)
		}

		// Publish every exported generic that gained an array-dims overload (see GoArrayDimsCompanionAttribute),
		// so a consumer in another assembly supplies dims to it and no consumer re-derives the overload.
		for _, record := range publishedArrayDimsCompanionRecords() {
			lines.Add(record)
		}

		// Sort lines
		sortedLines := lines.Keys()
		sort.Strings(sortedLines)

		// Insert exported type aliases into package info file
		packageInfoLines = append(packageInfoLines[:startLineIndex+1],
			append(sortedLines, packageInfoLines[endLineIndex:]...)...)
	} else {
		log.Fatalf("Failed to find '<ExportedTypeAliases>...</ExportedTypeAliases>' section for inserting exported type aliases into package info file \"%s\"\n", packageInfoFileName)
	}

	// Fully-qualified prefix (e.g. `go.@internal.profile_package`) for this package's own types.
	// Used to root a BARE local type reference in the GoImplement/GoImplicitConv assembly
	// attributes when that name collides with a `using System;`-imported type (CS0104) — see
	// qualifySystemCollidingLocalTypeRefs.
	localTypePrefix := packageNamespace + "." + getSanitizedImport(fmt.Sprintf("%s%s", packageName, PackageSuffix))

	// The class a BARE local reference in THIS file binds to. Normally the current package's own
	// class; a merged `-tests` metadata file pins it, because the file's anchor and the variant
	// writing it are not always the same class (see metadataAnchorClassPrefix).
	anchorTypePrefix := localTypePrefix

	if metadataAnchorClassPrefix != "" {
		anchorTypePrefix = metadataAnchorClassPrefix
		// A REFERENCE-model metadata file treats its anchoring test class as local: the Go
		// package's production class is referenced, not compiled locally, so stripping its
		// qualifier would turn a valid production type into a phantom test type. The RECOMPILE
		// model's anchored writes keep the historical production-local qualification — there the
		// production class genuinely is local to the assembly.
		if metadataAnchorLocalTypes {
			localTypePrefix = metadataAnchorClassPrefix
		}
	}

	qualifyMergedTypeRef := func(name string) string {
		// The strip runs AFTER rooting: a record's rendered name arrives WITHOUT the root prefix
		// (`math.rand.v2.rand_package.PCG`), and rootQualifySubNamespaceTypeRefs is what supplies the
		// `go.` the local-class prefixes are expressed with. The ambiguity qualification runs LAST,
		// so a name both `-tests` variant classes declare converges on ONE canonical spelling
		// whichever form the record arrived in (bare from its own variant, class-qualified and
		// then stripped from the other) — the merge HashSet dedupes on that spelling.
		return qualifyAmbiguousTestTypeRefs(qualifySystemCollidingLocalTypeRefs(stripLocalTypeQualifier(rootQualifySubNamespaceTypeRefs(name), localTypePrefix), localTypePrefix), anchorTypePrefix)
	}

	// A record this conversion adds to the other test variant's unit names its own types through their class first
	// (metadataOtherTestClass). A record merged in from the file never does: there a bare name is the unit's own.
	qualifyLocalTypeRef := func(name string) string {
		if metadataOtherTestClass != "" {
			name = throughTestClass(name, metadataOtherTestClass)
		}

		return qualifyMergedTypeRef(name)
	}

	// openGenericTypeofRef qualifies the type name inside an open-generic record name (`typeof(sliceIter<>)`) the way
	// every other local record type is qualified. The unbound argument list goes with it: its commas are the arity that
	// tells a declared `Action[T]` from the framework's delegates (qualifySystemCollidingLocalTypeRefs).
	openGenericTypeofRef := func(record string) string {
		inner := strings.TrimSuffix(strings.TrimPrefix(record, openGenericImplementRecordPrefix), ")")

		return openGenericImplementRecordPrefix + qualifyLocalTypeRef(inner) + ")"
	}

	// recordTypeofRef is the typeof argument naming a record's type, whether the record names the type or its definition.
	recordTypeofRef := func(record string) string {
		if strings.HasPrefix(record, openGenericImplementRecordPrefix) {
			return openGenericTypeofRef(record)
		}

		return openGenericImplementRecordPrefix + qualifyLocalTypeRef(record) + ")"
	}

	// Handle interface implementations
	startLineIndex = -1
	endLineIndex = -1

	for i, line := range packageInfoLines {
		if strings.Contains(line, "<InterfaceImplementations>") {
			startLineIndex = i
			continue
		}

		if strings.Contains(line, "</InterfaceImplementations>") {
			endLineIndex = i
			break
		}
	}

	if startLineIndex >= 0 && endLineIndex >= 0 && startLineIndex < endLineIndex {
		// Read existing interface lines from package info file
		lines := hashset.HashSet[string]{}

		// The records merged in from the file, and the conversion sites that wait for each record's closed-adapter
		// number (assignClosedAdapterOrdinals, below).
		mergedLines := hashset.HashSet[string]{}
		closedAdapterRecordSites := map[string][]string{}

		// If processing a single file, instead of all package files, merge interface implementations
		if mergeExisting {
			for i := startLineIndex + 1; i < endLineIndex; i++ {
				line := strings.TrimSpace(packageInfoLines[i])

				// Normalize a merged-in GoImplement record's type references through the SAME
				// canonicalization the fresh render below applies (qualifyMergedTypeRef), so a record
				// persisted by an EARLIER converter run under a now-stale spelling collapses with the
				// fresh record in this HashSet instead of emitting a SECOND [GoImplement] for the same
				// (impl, interface) pair. A NESTED package-under-test's own interface was once emitted
				// FULLY QUALIFIED (`go.container.heap_package.Interface`) but is now canonicalized to the
				// bare local `Interface` by stripLocalTypeQualifier (the math/rand/v2 collapse fix); the
				// -tests external-variant merge read the committed qualified line verbatim, so the two
				// spellings landed as two records → go2cs-gen composed the adapter TWICE
				// (GetUniqueHintName uniquified the second FILE name, so the duplicate TYPE reached the
				// compiler: CS0102 + CS0111 + CS8646 on IntHeapжInterface, container/heap tests). Scoped
				// to GoImplement lines: a GoImplicitConv attribute carries a `ValueType =` keyword that
				// the System-colliding rooter inside qualifyMergedTypeRef would rewrite.
				if strings.HasPrefix(line, "[assembly: GoImplement<") {
					line = qualifyMergedTypeRef(line)
				}

				lines.Add(line)
				mergedLines.Add(line)
			}
		}

		// Drop lower level interface implementations where interface inheritances are already covered.
		// POINTER-form (ж<T>-wrapped) pairs are exempt: each generates a DISTINCT IжAdapter class,
		// and cast sites reference the adapter for the EXACT interface they target — a Source-
		// targeted cast needs runtimeSourceᴵSource even though runtimeSourceᴵSource64 also
		// implements Source through interface inheritance (math/rand CS0246). Only the value-boxing
		// partial-struct form (one type, one interface list) is redundant under inheritance.
		// Coverage is read from the sets as they stand BEFORE any pruning. Removing from the live sets made a two-level
		// chain depend on map order: with WithTicker ⊃ Clock ⊃ PassiveClock, visiting WithTicker→Clock first emptied
		// Clock's set, so Clock→PassiveClock found nothing common and PassiveClock's value record survived in about one
		// conversion in seven. C# interface inheritance is transitive, so the snapshot's coverage is sound.
		originalImplementations := map[string]hashset.HashSet[string]{}

		for interfaceName, implementations := range interfaceImplementations {
			originalImplementations[interfaceName] = hashset.NewHashSet(implementations.Keys())
		}

		for interfaceName, inheritedInterfaces := range interfaceInheritances {
			for _, inheritedInterfaceName := range inheritedInterfaces.Keys() {
				// Check if the same type implements both interfaces
				if inheritedImplementations, ok := interfaceImplementations[inheritedInterfaceName]; ok {
					if baseImplementations, ok := originalImplementations[interfaceName]; ok {
						// Intersect on a COPY — IntersectWithSet mutates its receiver, and the receiver
						// here is the DERIVED interface's LIVE implementation set. The old in-place
						// intersect deleted every derived-only implementation (io: nopCloser →
						// ReadCloser shares nothing with Reader's set, so both ReadCloser pairs
						// vanished and the returns failed CS0029) and made the surviving set depend
						// on map iteration order. Only the COMMON implementations are dropped, and
						// only from the LOWER (inherited) interface — C# interface inheritance
						// already covers them via the derived implementation.
						commonImplementations := hashset.NewHashSet(baseImplementations.Keys())
						commonImplementations.IntersectWithSet(inheritedImplementations)

						for _, implementation := range commonImplementations.Keys() {
							if strings.HasPrefix(implementation, PointerPrefix+"<") {
								continue
							}

							// A VALUE-form pair that generates its own adapter CLASS (an
							// interface-sourced or foreign-struct conversion — see
							// adapterClassImplementations) is exempt for the same reason as
							// the ж<T> form above: the cast site references the adapter for
							// the EXACT interface it targets (net/http's `new
							// net_ConnᴠWriter(…)` needs GoImplement<net.Conn, io.Writer>
							// even though the Conn→ReadWriteCloser record also implements
							// Writer through inheritance; CS0246 ×17).
							if adapterClassImplementations.Contains(inheritedInterfaceName + "|" + implementation) {
								continue
							}

							inheritedImplementations.Remove(implementation)
						}
					}
				}
			}
		}

		// Add new interface implementations to package info file (hashset ensures uniqueness).
		// A ж<T>-wrapped implementation records a POINTER-sourced cast (`var s Iface = &t`) —
		// unwrap it to `GoImplement<T, Iface>(Pointer = true)`, which generates the IжAdapter
		// wrapper (interface aliases the receiver box) instead of the value-boxing partial.
		//
		// De-duplicate implementations recorded under BOTH a package type ALIAS and the
		// aliased type's qualified name (os converts dirEntry to fs.DirEntry through its own
		// `type DirEntry = fs.DirEntry` AND through the io/fs name): two GoImplement
		// attributes for ONE interface make the generator emit the explicit interface
		// implementation twice (CS8646 ×4 + CS0111 ×4, os dirEntry). The ALIASED record wins
		// — its simple name resolves via the package usings and keeps the generator's
		// last-dot-segment naming; the QUALIFIED duplicate is skipped. (Normalizing the
		// RECORDS to the qualified form instead regressed os 8→77: the qualified interface
		// name broke generator resolution and flipped the alias-locality gate.)
		// Computed after the interface-inheritance prune above, which can drop an alias record's
		// implementation — a stale covered set would leave the qualified duplicate wrongly skipped.
		aliasCoveredImplementations := aliasCoveredImplementationKeys()

		for interfaceName, implementations := range interfaceImplementations {
			// A marker-form key (an anonymous-interface record made from a file visited
			// before the declaring file registered its lift) resolves against the
			// now-complete registry; an unresolvable one is dropped — mirroring the
			// implicit-conversion writer's resolveImplicitConvTypeName skip below.
			recordedInterfaceName := interfaceName
			interfaceName, okIface := resolveImplicitConvTypeName(interfaceName)

			if !okIface {
				continue
			}

			for recordedImplementation := range implementations {
				// The implementation side takes the same resolution: a conversion FROM an anonymous interface reached
				// before its own lift (a function declared later in the file returns it) records the marker.
				implementation, okImpl := resolveImplicitConvTypeName(recordedImplementation)

				if !okImpl {
					continue
				}

				// Each unexported method the type meets by promotion from another package is recorded beside the pair
				// (foreignPromotionRecord.go).
				for _, record := range foreignPromotionRecords[foreignPromotionSource(recordedImplementation)] {
					lines.Add(record.line(recordTypeofRef(foreignPromotionSource(implementation))))
				}

				// addPairRecord adds the pair's record. A pair whose adapter class is written for its one instantiation
				// also leaves its conversion sites' key, to be given the number the record takes.
				addPairRecord := func(record string) {
					lines.Add(record)

					if site, ok := closedAdapterSites[closedCarrierPairKey(recordedInterfaceName, recordedImplementation)]; ok {
						closedAdapterRecordSites[record] = append(closedAdapterRecordSites[record], site)
					}
				}

				// A closed-carrier pair (closedCarrier.go) is written with `Closed = true`, after `Pointer = true`
				// for the pointer form. go2cs-gen reads the argument and writes a closed adapter class for the pair.
				if closedCarrierImplementations.Contains(closedCarrierPairKey(recordedInterfaceName, recordedImplementation)) {
					if inner, ok := strings.CutPrefix(implementation, PointerPrefix+"<"); ok {
						addPairRecord(fmt.Sprintf("[assembly: GoImplement<%s, %s>(Pointer = true, %s)]", qualifyLocalTypeRef(strings.TrimSuffix(inner, ">")), qualifyLocalTypeRef(interfaceName), closedCarrierRecordArgument))
					} else {
						addPairRecord(fmt.Sprintf("[assembly: GoImplement<%s, %s>(%s)]", qualifyLocalTypeRef(implementation), qualifyLocalTypeRef(interfaceName), closedCarrierRecordArgument))
					}

					continue
				}

				// Compare on the spelling that will actually be EMITTED, not on the raw registry
				// key. The covered set is built from exportedTypeAliases, whose values visitTypeSpec
				// already canonicalized (it reverts a file-local import rename before recording the
				// alias target), while the registry key keeps whatever rendering the cast site
				// produced — including that rename. os is the reached case: it aliases its `io`
				// import to `Δio` (io is shadowed once io/fs is in the reference closure), so the
				// SAME interface is registered as `DirEntry` through os's own `type DirEntry =
				// fs.DirEntry` and as `Δio.fs_package.DirEntry` through the io/fs name, and neither
				// key compared equal to the canonical `io.fs_package.DirEntry` the covered set
				// holds. Both records were therefore emitted for the ONE pair, ImplementGenerator
				// composed `unixDirentжDirEntry` twice (CS0102 + CS0111 ×9 + CS8646 ×4), and the
				// resulting FALSE collision made adapterNameCollisionSet qualify one cast site to a
				// third spelling, `unixDirentжfs_DirEntry`, that neither record produces (CS0246).
				// qualifyLocalTypeRef is the same canonicalization the emission below applies, so
				// keying on it makes the two sides comparable by construction.
				canonKey := strings.TrimPrefix(qualifyLocalTypeRef(interfaceName), RootNamespace+".") + "|" + implementation

				if aliasCoveredImplementations.Contains(canonKey) {
					continue
				}
				// An open-generic record (convertToInterfaceType) names the type's DEFINITION, which only a typeof
				// argument can carry: an attribute's type argument cannot be an unbound generic.
				//
				// A generic interface over the target's own type parameters is recorded by its definition too
				// (genericInterfaceRecordName): `typeof(Value<>)`, already in record form, with the positions of the
				// parameters it takes when they are not the target's in order.
				interfaceRecord := "typeof(" + qualifyLocalTypeRef(interfaceName) + ")"
				interfaceArguments := ""

				if strings.HasPrefix(interfaceName, openGenericImplementRecordPrefix) {
					interfaceRecord = openGenericTypeofRef(interfaceName)

					if positions := genericInterfaceRecordArguments[closedCarrierPairKey(recordedInterfaceName, implementation)]; len(positions) > 0 {
						spelled := make([]string, len(positions))

						for i, position := range positions {
							spelled[i] = strconv.Itoa(position)
						}

						interfaceArguments = ", InterfaceArguments = new[] { " + strings.Join(spelled, ", ") + " }"
					}

				}

				typeArguments := ""

				if strings.HasPrefix(interfaceName, openGenericImplementRecordPrefix) {
					typeArguments = recordTypeArgumentList("InterfaceTypeArguments", interfaceRecordTypeArguments[closedCarrierPairKey(recordedInterfaceName, implementation)], qualifyLocalTypeRef)
				}

				typeArguments += recordTypeArgumentList("StructTypeArguments", structRecordTypeArguments[closedCarrierPairKey(recordedInterfaceName, implementation)], qualifyLocalTypeRef)

				// A pair may have both: the type implements the interface in one choice of its parameters, which a constraint
				// asks for, and its conversions take the adapter class. Each is a record of its own.
				definitionArguments := []string{interfaceArguments + typeArguments}
				pairKey := closedCarrierPairKey(recordedInterfaceName, implementation)

				if _, implementsItself := genericInterfaceRecordChoices[pairKey]; implementsItself && !genericInterfaceRecordConflicts.Contains(pairKey) && typeArguments != "" {
					definitionArguments = []string{interfaceArguments, typeArguments}
				}

				if inner, ok := strings.CutPrefix(implementation, PointerPrefix+"<"); ok && strings.HasPrefix(inner, openGenericImplementRecordPrefix) {
					for _, arguments := range definitionArguments {
						lines.Add(fmt.Sprintf("[assembly: GoImplement(%s, %s, Pointer = true%s)]", openGenericTypeofRef(strings.TrimSuffix(inner, ">")), interfaceRecord, arguments))
					}

					continue
				}

				if strings.HasPrefix(implementation, openGenericImplementRecordPrefix) {
					for _, arguments := range definitionArguments {
						lines.Add(fmt.Sprintf("[assembly: GoImplement(%s, %s%s)]", openGenericTypeofRef(implementation), interfaceRecord, arguments))
					}

					continue
				}

				if inner, ok := strings.CutPrefix(implementation, PointerPrefix+"<"); ok {
					record := fmt.Sprintf("[assembly: GoImplement<%s, %s>(Pointer = true)]", qualifyLocalTypeRef(strings.TrimSuffix(inner, ">")), qualifyLocalTypeRef(interfaceName))

					// A recompile-model seed carries the production half's records ALREADY FACETED
					// (facetProductionPointerRecords), and a test variant re-derives a pair the
					// production half also recorded whenever both halves cast the same struct to
					// the same interface. The HashSet dedupes identical TEXT, and these two differ
					// by the facet alone — so without this the file would carry two records for one
					// pair, go2cs-gen would compose the adapter twice (CS0102 + CS0111 + CS8646,
					// the os dirEntry shape one cause over), and the duplicate would additionally
					// make adapterProductionNameKeepers count two faceted members and fall to rule
					// 3, un-separating the very pass this facet exists to separate.
					//
					// The FACETED record wins, and that direction is the rule rather than a
					// preference: it names what the production .cs already spells.
					if lines.Contains(pointerRecordFacetedForm(record)) {
						continue
					}

					addPairRecord(record)
					continue
				}

				// A constraint that takes its implementer (`Stringer<Mode>`) inherits static abstract operators, which
				// C# refuses as an attribute's generic type argument (CS8920); the typeof form carries the same pair.
				if implementerConstraintRecords.Contains(recordedInterfaceName) {
					lines.Add(fmt.Sprintf("[assembly: GoImplement(typeof(%s), typeof(%s))]", qualifyLocalTypeRef(implementation), qualifyLocalTypeRef(interfaceName)))
					continue
				}

				addPairRecord(fmt.Sprintf("[assembly: GoImplement<%s, %s>]", qualifyLocalTypeRef(implementation), qualifyLocalTypeRef(interfaceName)))
			}
		}

		// Add new promoted interface implementations to package info file (hashset ensures uniqueness)
		for interfaceName, implementations := range promotedInterfaceImplementations {
			for implementation := range implementations {
				// A generic struct's promotion names its definition, which only the typeof form can carry.
				if strings.HasPrefix(implementation, openGenericImplementRecordPrefix) {
					lines.Add(fmt.Sprintf("[assembly: GoImplement(%s, typeof(%s), Promoted = true)]", openGenericTypeofRef(implementation), qualifyLocalTypeRef(interfaceName)))
					continue
				}

				lines.Add(fmt.Sprintf("[assembly: GoImplement<%s, %s>(Promoted = true)]", qualifyLocalTypeRef(implementation), qualifyLocalTypeRef(interfaceName)))
			}
		}

		// A refused site converted under -warn (warnOption.go): go2cs-gen reports each record as GO2CS0011 in every
		// C# build of the package, so a project nobody reconverts still shows it carries a known-broken path.
		for _, record := range downgradedRefusalRecords() {
			lines.Add(record)
		}

		// Add self-referential constraint proxies (nistCurve[*P224Point]'s Point). Each is a
		// `GoImplement<element, iface<element>>(ConstraintProxy = true)` — the interface's own
		// type argument is a PLACEHOLDER (the generator closes it over the emitted proxy itself),
		// so the element doubles as the dummy — except where the interface constrains itself (see
		// constraintProxyFor). See constraintProxyArg / EmitConstraintProxy.
		for key, proxy := range constraintProxies {
			interfaceRef := escapedLocalTypeRef(qualifyLocalTypeRef(proxy[1]))

			// A generic element's record names definitions, which only typeof arguments can (genericElementProxy.go).
			genericElement := strings.HasPrefix(proxy[0], openGenericImplementRecordPrefix)
			elementRef := ""

			if genericElement {
				elementRef = openGenericTypeofRef(proxy[0])
			} else {
				elementRef = escapedLocalTypeRef(qualifyLocalTypeRef(proxy[0]))
			}

			// The proxy CLASS is emitted per record into the assembly that CARRIES the record, and
			// it is named for the (element, interface) pair alone — so two assemblies holding the
			// same record declare two same-named classes. Under the REFERENCE model the production
			// package is a referenced assembly whose own package_info.cs already carries this
			// record, and the interface reference stays package-QUALIFIED here precisely because
			// the production class is not local (see metadataAnchorLocalTypes above). Re-emitting
			// it mints a second `P224PointжnistPoint` in the test namespace and every use of the
			// name becomes ambiguous — CS0104 ×8 in crypto/ecdsa's test half, the same
			// duplicate-type shadow the reference model exists to eliminate. The production proxy
			// is the single identity; defer to it. A test-DECLARED constraint interface still
			// renders bare (crypto/internal/nistec's own nistPoint) and is emitted here as before. A BIND record
			// (foreignConstraintProxy) declares no class, only this assembly's binding, so it is always written.
			// A NON-self proxy (nonSelfConstraintProxy.go) is always written: its class exists only where it is recorded
			// (a production package that never instantiates the pair has none to defer to), and its interface is often
			// foreign (fmt.Stringer), which this qualification test would read as production-owned.
			nonSelf := strings.HasPrefix(key, nonSelfConstraintProxyKey)

			if metadataAnchorLocalTypes && strings.Contains(interfaceRef, PackageSuffix+".") && !strings.HasPrefix(key, constraintProxyBindKey) && !nonSelf {
				continue
			}

			// Each unexported method the element meets by promotion from another package (foreignPromotionRecord.go).
			for _, record := range foreignPromotionRecords[foreignPromotionSource(proxy[0])] {
				lines.Add(record.line(recordTypeofRef(foreignPromotionSource(proxy[0]))))
			}

			closed := ""

			// A non-self record of a generic interface closes it over the call's own arguments, and says so.
			if strings.HasPrefix(key, nonSelfClosedConstraintProxyKey) {
				closed = "Closed = true, "
			}

			// Its proxy's name, where two pairs would share the plain one (proxyNameCollisions.go).
			proxyName := ""

			if nonSelf && proxy[2] != "" {
				proxyName = fmt.Sprintf(", ProxyName = \"%s\"", proxy[2])
			}

			if genericElement {
				// The self-referential form names the interface's definition, which the generator closes over the proxy.
				if !nonSelf {
					interfaceRef += "<>"
				}

				if strings.HasPrefix(key, nonSelfSpelledConstraintProxyKey) {
					if notation, ok := definitionNotation(proxy[1]); ok {
						interfaceRef = escapedLocalTypeRef(qualifyLocalTypeRef(notation[0]))
						closed = strings.TrimPrefix(recordTypeArgumentList("InterfaceTypeArguments", notation[1:], qualifyLocalTypeRef), ", ") + ", " + closed
					}
				}

				lines.Add(fmt.Sprintf("[assembly: GoImplement(%s, typeof(%s), %sConstraintProxy = true%s)]", elementRef, interfaceRef, closed, proxyName))
				continue
			}

			// A non-self record names the interface as it is: there is no type parameter to close over a placeholder.
			if nonSelf {
				lines.Add(fmt.Sprintf("[assembly: GoImplement<%s, %s>(%sConstraintProxy = true%s)]", elementRef, interfaceRef, closed, proxyName))
				continue
			}

			// The placeholder is the element, or — for an interface that constrains itself — the proxy,
			// which is generated into the class carrying this record and so is named bare.
			placeholderRef := elementRef

			if proxy[2] != proxy[0] {
				placeholderRef = proxy[2]
			}

			lines.Add(fmt.Sprintf("[assembly: GoImplement<%s, %s<%s>>(ConstraintProxy = true)]", elementRef, interfaceRef, placeholderRef))
		}

		// Sort lines
		sortedLines := lines.Keys()
		sort.Strings(sortedLines)

		// Collapse records that differ ONLY by a `global::` root escape — they name the same type
		// and the generator resolves them to the same symbol, so emitting both mints the adapter
		// twice. Applied BEFORE recordEmittedPointerAdapterPairs so the adapter-naming authority
		// below sees the deduplicated set and cannot manufacture a false collision.
		sortedLines = dedupeRootEscapedRecords(sortedLines)

		// Several closed adapters that compose one class name are numbered here, where the records are final.
		sortedLines = assignClosedAdapterOrdinals(sortedLines, closedAdapterRecordSites, mergedLines)

		// These lines ARE the adapter-naming authority: go2cs-gen composes each pointer-adapter
		// class from exactly this pair set, and resolveAdapterNameMarkers resolves the cast sites
		// from the same set, so the two cannot disagree. Captured from the FINAL lines rather than
		// the emission loop above so the MERGED records count too — the -tests variant seeds
		// package_test_info.cs from the production package_info.cs, and those merged pairs own
		// adapter names just as the freshly recorded ones do.
		recordEmittedPointerAdapterPairs(sortedLines)

		// Insert interface implementations into package info file
		packageInfoLines = append(packageInfoLines[:startLineIndex+1],
			append(sortedLines, packageInfoLines[endLineIndex:]...)...)

	} else {
		log.Fatalf("Failed to find '<InterfaceImplementations>...</InterfaceImplementations>' section for inserting interface implementations into package info file \"%s\"\n", packageInfoFileName)
	}

	// Publish the cross-package lowering contract's records (refVerdictPublication.go): the
	// section is inserted only when there is a record to hold and removed when there is none, so
	// a package with nothing to publish is byte-identical to one written before the contract.
	packageInfoLines = applyRefVerdictSection(packageInfoLines, packageRefPrimaryRecords, mergeExisting)

	// The sstring twins' records (sstringTwinOperations.go), under the same omitted-when-empty rule.
	packageInfoLines = applyRecordSection(packageInfoLines, packageSStringTwinRecords, mergeExisting, sstringTwinSection)

	// The inline-array admission's records (inlineArrayStamp.go), under the same omitted-when-empty rule.
	packageInfoLines = applyRecordSection(packageInfoLines, packageInlineArrayRecords, mergeExisting, inlineArraysSection)

	// Handle implicit conversions
	startLineIndex = -1
	endLineIndex = -1

	for i, line := range packageInfoLines {
		if strings.Contains(line, "<ImplicitConversions>") {
			startLineIndex = i
			continue
		}

		if strings.Contains(line, "</ImplicitConversions>") {
			endLineIndex = i
			break
		}
	}

	if startLineIndex >= 0 && endLineIndex >= 0 && startLineIndex < endLineIndex {
		// Read existing interface lines from package info file
		lines := hashset.HashSet[string]{}

		// If processing a single file, instead of all package files, merge implicit conversions
		if mergeExisting {
			for i := startLineIndex + 1; i < endLineIndex; i++ {
				line := packageInfoLines[i]
				lines.Add(strings.TrimSpace(line))
			}
		}

		// A conversion referencing a manually-converted type must not emit — the generated
		// operator would read the skipped auto form's numeric backing; the *_impl.cs declares
		// any conversion operators its call sites need (see manualTypeOperations.go).
		referencesManualType := func(typeNames ...string) bool {
			for _, typeName := range typeNames {
				if packageManualTypeNames[typeName] {
					return true
				}
			}

			return false
		}

		// Add new implicit conversions to package info file (hashset ensures uniqueness)
		for sourceType, targetTypes := range implicitConversions {
			for targetType := range targetTypes {
				if referencesManualType(sourceType, targetType) {
					continue
				}

				source, okSource := resolveImplicitConvTypeName(sourceType)
				target, okTarget := resolveImplicitConvTypeName(targetType)

				if !okSource || !okTarget || source == target {
					continue
				}

				lines.Add(fmt.Sprintf("[assembly: GoImplicitConv<%s, %s>]", qualifyLocalTypeRef(source), qualifyLocalTypeRef(target)))
			}
		}

		// Add new inverted implicit conversions to package info file (hashset ensures uniqueness)
		for sourceType, targetTypes := range invertedImplicitConversions {
			for targetType := range targetTypes {
				if referencesManualType(sourceType, targetType) {
					continue
				}

				source, okSource := resolveImplicitConvTypeName(sourceType)
				target, okTarget := resolveImplicitConvTypeName(targetType)

				if !okSource || !okTarget || source == target {
					continue
				}

				lines.Add(fmt.Sprintf("[assembly: GoImplicitConv<%s, %s>(Inverted = true)]", qualifyLocalTypeRef(target), qualifyLocalTypeRef(source)))
			}
		}

		// Add new indirect implicit conversions to package info file (hashset ensures uniqueness)
		for sourceType, targetTypes := range indirectImplicitConversions {
			for targetType := range targetTypes {
				if referencesManualType(sourceType, targetType) {
					continue
				}

				source, okSource := resolveImplicitConvTypeName(sourceType)
				target, okTarget := resolveImplicitConvTypeName(targetType)

				if !okSource || !okTarget {
					continue
				}

				lines.Add(fmt.Sprintf("[assembly: GoImplicitConv<%s, %s>(Indirect = true)]", qualifyLocalTypeRef(source), qualifyLocalTypeRef(target)))
			}
		}

		// Add new numeric conversions to package info file (maps ensure uniqueness)
		for sourceType, targetTypes := range numericConversions {
			for targetType, valueType := range targetTypes {
				if referencesManualType(sourceType, targetType) {
					continue
				}

				var inverted bool

				if strings.HasPrefix(valueType, "imported:") {
					valueType = strings.TrimPrefix(valueType, "imported:")
					inverted = false
				} else {
					inverted = true
				}

				lines.Add(fmt.Sprintf("[assembly: GoImplicitConv<%s, %s>(Inverted = %t, ValueType = \"%s\")]", qualifyLocalTypeRef(sourceType), qualifyLocalTypeRef(targetType), inverted, valueType))
			}
		}

		// Add new indirect numeric conversions to package info file (maps ensure uniqueness)
		for sourceType, targetTypes := range indirectNumericConversions {
			for targetType, valueType := range targetTypes {
				if referencesManualType(sourceType, targetType) {
					continue
				}

				var inverted bool

				if strings.HasPrefix(valueType, "imported:") {
					valueType = strings.TrimPrefix(valueType, "imported:")
					inverted = false
				} else {
					inverted = true
				}

				lines.Add(fmt.Sprintf("[assembly: GoImplicitConv<%s, %s>(Inverted = %t, Indirect = true, ValueType = \"%s\")]", qualifyLocalTypeRef(sourceType), qualifyLocalTypeRef(targetType), inverted, valueType))
			}
		}

		// Sort lines
		sortedLines := lines.Keys()
		sort.Strings(sortedLines)

		// Same root-escape collapse the GoImplement section applies — these records are built by
		// the same qualifyLocalTypeRef rendering over the same registries, so they carry the same
		// duplicate-spelling exposure (ImplicitConvGenerator emits one conversion operator per
		// record, and a duplicate pair is CS0557).
		sortedLines = dedupeRootEscapedRecords(sortedLines)

		// Insert implicit conversions into package info file
		packageInfoLines = append(packageInfoLines[:startLineIndex+1],
			append(sortedLines, packageInfoLines[endLineIndex:]...)...)

	} else {
		log.Fatalf("Failed to find '<ImplicitConversions>...</ImplicitConversions>' section for inserting implicit conversions into package info file \"%s\"\n", packageInfoFileName)
	}

	// Handle type accessibility declarations. Unlike the sections above — assembly attributes and
	// `global using` directives at file scope — these are TYPE declarations nested in the package
	// class, so the section lives inside the class body and its entries are indented to match. A
	// file that predates the section (or a -tests seed that composes its own contents) has the
	// prose and markers inserted rather than being rejected.
	packageInfoLines = ensureTypeAccessibilitySection(packageInfoLines)

	startLineIndex = -1
	endLineIndex = -1

	for i, line := range packageInfoLines {
		if strings.Contains(line, "<"+TypeAccessibilitySection+">") {
			startLineIndex = i
			continue
		}

		if strings.Contains(line, "</"+TypeAccessibilitySection+">") {
			endLineIndex = i
			break
		}
	}

	if startLineIndex >= 0 && endLineIndex >= 0 && startLineIndex < endLineIndex {
		lines := hashset.HashSet[string]{}

		// Merge the existing declarations for a single-file conversion, and for the -tests files
		// seeded from the production package_info.cs (whose production entries must survive each
		// variant's additions). The stored form is the TRIMMED line — indentation is re-applied at
		// insertion, so a merged entry can never differ from a freshly rendered one by whitespace.
		if mergeExisting {
			for i := startLineIndex + 1; i < endLineIndex; i++ {
				line := strings.TrimSpace(packageInfoLines[i])

				if line != "" {
					lines.Add(line)
				}
			}
		}

		lines.UnionWith(packageEmittedTypeAccess.Keys())
		lines = stampBoxViews(lines)

		// Sort lines on the DECLARATION, ignoring any movable-attribute prefix, so an entry that
		// carries attributes keeps the place it would have had without them (typeAccessibilityKey).
		sortedLines := lines.Keys()
		sort.Slice(sortedLines, func(i, j int) bool {
			return typeAccessibilityKey(sortedLines[i]) < typeAccessibilityKey(sortedLines[j])
		})

		indentedLines := make([]string, 0, len(sortedLines))

		for _, line := range sortedLines {
			indentedLines = append(indentedLines, typeAccessibilityIndent+line)
		}

		// Insert type accessibility declarations into package info file
		packageInfoLines = append(packageInfoLines[:startLineIndex+1],
			append(indentedLines, packageInfoLines[endLineIndex:]...)...)
	} else {
		log.Fatalf("Failed to find '<%s>...</%s>' section for inserting type accessibility declarations into package info file \"%s\"\n", TypeAccessibilitySection, TypeAccessibilitySection, packageInfoFileName)
	}

	// The imported-package force hooks. Same class-body placement and the same merge semantics as the
	// section above, and inserted AFTER it so the two machinery blocks have a deterministic order
	// (see ensureImportInitSection). This is where the hooks live since 2026-09-01; before that each
	// was spliced into the class body of the file whose import spec produced it.
	packageInfoLines = ensureImportInitSection(packageInfoLines)
	packageInfoLines = applyImportInitSection(packageInfoLines, mergeExisting)

	// The module initializer that registers or runs this package's ᴛᴛinit (packageInitChain.go), in a
	// section of its own inserted before ImportInitializers: in package main it must run before the
	// hooks that force the imported packages' modules.
	packageInfoLines = applyPackageInitChainSection(packageInfoLines, mergeExisting)

	// The shape witness's per-pair witnesses, after the import hooks; absent for a package that has none (shapeWitness.go).
	packageInfoLines = applyShapeWitnessSection(packageInfoLines, mergeExisting)

	// The method-host usings an earlier write put below the namespace declaration, which a merging write keeps. Read here:
	// the forwarder pass takes every directive there out before it writes its own (forwarderAliasDirectives).
	var priorMethodUsings []string

	if mergeExisting {
		priorMethodUsings = shapeWitnessMethodUsingLines(packageInfoLines)
	}

	// Go source position maps. Same merge semantics as every other section: a whole-package
	// conversion rebuilds the section from this run's records alone, while a merging write (the
	// -tests flow, single-file conversions) keeps existing records for files this conversion did
	// not re-emit -- which is the only route production records have into a recompile-model test
	// assembly, whose compile set excludes package_info.cs in favor of the seeded test-info file.
	packageInfoLines = applyGoSourcePositionMaps(packageInfoLines, packageInfoFileName, mergeExisting)
	packageInfoLines = applyHoistedLiteralsStamp(packageInfoLines, packageInfoFileName)
	packageInfoLines = applyInternalRootStamp(packageInfoLines, packageInfoFileName)
	packageInfoLines = applyInternalPackageBrowsable(packageInfoLines, packageInfoFileName)
	packageInfoLines = applyFieldAccessRecords(packageInfoLines, packageInfoFileName, mergeExisting, qualifyLocalTypeRef)
	packageInfoLines = applyBoundedGoRecords(packageInfoLines, packageInfoFileName, mergeExisting)
	packageInfoLines = applyCgoDynamicImports(packageInfoLines, packageInfoFileName, mergeExisting)
	packageInfoLines = applyCgoPseudoPackageStamp(packageInfoLines, mergeExisting)
	packageInfoLines = applyMethodHolderSection(packageInfoLines, mergeExisting)
	packageInfoLines = applyMethodForwarderSection(packageInfoLines, mergeExisting)

	// The namespaces whose classes host the methods the pair witnesses forward to (shapeWitnessMethodNamespaces), inside
	// the file-scoped namespace, after the forwarder pass has rewritten the directives there.
	packageInfoLines = applyShapeWitnessMethodUsings(packageInfoLines, priorMethodUsings)
	packageInfoLines = applyPackageInfoSystemUsings(packageInfoLines)
	packageInfoLines = rootAliasedImportInits(packageInfoLines)

	// Remove trailing empty lines
	for i := len(packageInfoLines) - 1; i >= 0; i-- {
		if strings.TrimSpace(packageInfoLines[i]) == "" {
			packageInfoLines = packageInfoLines[:i]
		} else {
			break
		}
	}

	// Write updated package info file, unless it is unchanged (incrementalWrites.go)
	var contents strings.Builder

	for i, line := range packageInfoLines {
		// A section rendered while the files were visited can hold a deferred dynamic-type marker, as a converted file can,
		// and it is resolved and reported as there (resolveDynamicTypeMarkers). Until 2026-12-27 a shape witness of an
		// interface whose method takes another package's unnamed struct left one here, under exit code 0 (J502).
		line, unresolved := resolvedDynamicTypeText(line)

		for _, signature := range unresolved {
			showWarning("Unresolved dynamic type: %s in \"%s\"(%d)", signature, packageInfoFileName, i+1)
			recordUnresolvedDynamicType(signature, packageInfoFileName, i+1)
		}

		contents.WriteString(line + "\r\n")
	}

	if _, err := writeSourceIfChanged(packageInfoFileName, []byte(contents.String())); err != nil {
		return fmt.Errorf("failed to write package info file \"%s\": %w", packageInfoFileName, err)
	}

	return nil
}

// importsRootNamespace reports whether a package info file carries the compilation-unit directive
// `using go;`. Only the directives above the file-scoped namespace declaration count: one below it is
// scoped to that namespace, not to the [assembly:] records.
func importsRootNamespace(packageInfoLines []string) bool {
	directive := "using " + RootNamespace + ";"

	for _, line := range packageInfoLines {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "namespace ") {
			return false
		}

		if trimmed == directive {
			return true
		}
	}

	return false
}

// rootAttributeName spells one of golib's attributes for an [assembly:] record in a package info file. An
// assembly attribute binds at compilation-unit scope, where `using go;` applies -- even when a `go.go`
// namespace shadows the root, since the directive itself resolves at the global namespace -- so a file with
// that directive names it bare, and any other keeps the rooted spelling.
func rootAttributeName(name string, bare bool) string {
	if bare {
		return name
	}

	return globalQualifyRooted(RootNamespace + "." + name)
}

// respellRootAttribute rewrites an [assembly:] record of the named golib attribute, in whichever of its three
// spellings it was written, to the one rootAttributeName gives it, and returns any other line trimmed and
// unchanged. A record a merging write keeps from an earlier one so never keeps an old spelling, nor survives
// beside its respelled twin.
func respellRootAttribute(line string, name string, bare bool) string {
	trimmed := strings.TrimSpace(line)

	for _, spelling := range []string{"global::" + RootNamespace + "." + name, RootNamespace + "." + name, name} {
		if rest, found := strings.CutPrefix(trimmed, "[assembly: "+spelling); found && (strings.HasPrefix(rest, "(") || strings.HasPrefix(rest, "]")) {
			return "[assembly: " + rootAttributeName(name, bare) + rest
		}
	}

	return trimmed
}

// hoistedLiteralsStampProseLines returns the comment above the [GoHoistedLiterals] stamp. Like every
// emitted-artifact comment it states what the stamp says and why the shape is so, and nothing about how
// it came to be.
func hoistedLiteralsStampProseLines() []string {
	return []string{
		"// This package's string literals are hoisted to `static readonly` fields (the standard",
		"// library's form, or -hoist-literals), so no converted file passes a bare literal for",
		"// go2cs-gen's literal interceptor to box. The stamp below tells the generator to skip",
		"// the assembly.",
	}
}

// isHoistedLiteralsStampLine reports whether a line is the [GoHoistedLiterals] stamp, in any of the spellings
// rootAttributeName gives it.
func isHoistedLiteralsStampLine(line string) bool {
	return respellRootAttribute(line, "GoHoistedLiterals", true) == "[assembly: GoHoistedLiterals]"
}

// applyHoistedLiteralsStamp writes the [GoHoistedLiterals] stamp (golib) into the info file of a package
// whose literals are hoisted (literalsHoistedFor), immediately above the <GoSourcePositionMaps> prose, and
// removes it from any other. It is regenerated on every write, so a persisted file never keeps a stale stamp.
//
// Only package_info.cs (the production assembly) and package_test_info.cs (the test assembly) carry it. A
// test assembly also compiles package_info_internal_test.cs, and the attribute is single-use, so a stamp
// there as well would be CS0579.
func applyHoistedLiteralsStamp(packageInfoLines []string, packageInfoFileName string) []string {
	prose := hoistedLiteralsStampProseLines()
	kept := make([]string, 0, len(packageInfoLines))

	for i := 0; i < len(packageInfoLines); i++ {
		if !isHoistedLiteralsStampLine(packageInfoLines[i]) {
			kept = append(kept, packageInfoLines[i])
			continue
		}

		// The stamp's own prose, written just above it, and the blank line after it go with it.
		if len(kept) >= len(prose) && slices.Equal(kept[len(kept)-len(prose):], prose) {
			kept = kept[:len(kept)-len(prose)]
		}

		if i+1 < len(packageInfoLines) && strings.TrimSpace(packageInfoLines[i+1]) == "" {
			i++
		}
	}

	// A hoist-mode package that boxes a bare literal in an any slot (the hybrid's degenerate-slug fallback,
	// hoistedLiteralOperations.go) needs go2cs-gen's interceptor, which the stamp would turn off.
	// The test assembly's info file answers for every variant it compiles (testAssemblyBoxesBareLiterals).
	base := filepath.Base(packageInfoFileName)

	if !packageHoistsLiterals || packageBoxesBareLiterals || base == testPackageInfoFileName && testAssemblyBoxesBareLiterals || base != PackageInfoFileName && base != testPackageInfoFileName {
		return kept
	}

	anchor := slices.Index(kept, goSourcePositionMapsProseLines()[0])

	if anchor < 0 {
		anchor = slices.IndexFunc(kept, func(line string) bool { return strings.Contains(line, "<GoSourcePositionMaps>") })
	}

	if anchor < 0 {
		showWarning("Package info file \"%s\" has no <GoSourcePositionMaps> section; its [GoHoistedLiterals] stamp was not emitted", packageInfoFileName)
		return kept
	}

	block := append(append([]string(nil), prose...), "[assembly: "+rootAttributeName("GoHoistedLiterals", importsRootNamespace(kept))+"]", "")

	return slices.Concat(kept[:anchor], block, kept[anchor:])
}

// fieldAccessRecordsProseLines returns the comment above the package's [GoFieldAccess] records.
func fieldAccessRecordsProseLines() []string {
	return []string{
		"// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:",
		"// go2cs-gen emits a field property on the pointer for each of their fields.",
	}
}

// isFieldAccessRecordLine reports whether a line is an assembly-level [GoFieldAccess] record, in any qualification.
func isFieldAccessRecordLine(line string) bool {
	trimmed := strings.TrimSpace(line)

	for _, prefix := range []string{"[assembly: GoFieldAccess(", "[assembly: go.GoFieldAccess(", "[assembly: global::go.GoFieldAccess("} {
		if strings.HasPrefix(trimmed, prefix) {
			return true
		}
	}

	return false
}

// applyFieldAccessRecords writes the package's field-access records (fieldAccessRecords, parity seat #31), one
// `[assembly: GoFieldAccess(typeof(T))]` per struct type, sorted, immediately above the <GoSourcePositionMaps> prose,
// and removes any it held before. Like every record section, a whole-package conversion rebuilds it from this run's
// records alone, and a merging write (the -tests flow, single-file conversions) keeps the records already there: the
// seeded test-info file of a recompile-model test assembly is how production's records reach it.
func applyFieldAccessRecords(packageInfoLines []string, packageInfoFileName string, mergeExisting bool, qualify func(string) string) []string {
	prose := fieldAccessRecordsProseLines()
	kept := make([]string, 0, len(packageInfoLines))
	records := hashset.HashSet[string]{}
	bare := importsRootNamespace(packageInfoLines)

	for i := 0; i < len(packageInfoLines); i++ {
		if !isFieldAccessRecordLine(packageInfoLines[i]) {
			kept = append(kept, packageInfoLines[i])
			continue
		}

		if mergeExisting {
			records.Add(respellRootAttribute(packageInfoLines[i], "GoFieldAccess", bare))
		}

		// The records' prose, written just above the first, and the blank line after the last go with them.
		if len(kept) >= len(prose) && slices.Equal(kept[len(kept)-len(prose):], prose) {
			kept = kept[:len(kept)-len(prose)]
		}

		if i+1 < len(packageInfoLines) && strings.TrimSpace(packageInfoLines[i+1]) == "" {
			i++
		}
	}

	attribute := rootAttributeName("GoFieldAccess", bare)

	for typeName := range fieldAccessRecords {
		records.Add(fmt.Sprintf("[assembly: %s(typeof(%s))]", attribute, qualify(typeName)))
	}

	if records.IsEmpty() {
		return kept
	}

	anchor := slices.Index(kept, goSourcePositionMapsProseLines()[0])

	if anchor < 0 {
		anchor = slices.IndexFunc(kept, func(line string) bool { return strings.Contains(line, "<GoSourcePositionMaps>") })
	}

	if anchor < 0 {
		showWarning("Package info file \"%s\" has no <GoSourcePositionMaps> section; its [GoFieldAccess] records were not emitted", packageInfoFileName)
		return kept
	}

	lines := records.Keys()
	sort.Strings(lines)

	return slices.Concat(kept[:anchor], prose, lines, []string{""}, kept[anchor:])
}

// applyGoSourcePositionMaps rewrites the <GoSourcePositionMaps> section of a package info file with
// the records this conversion produced for that file's compilation, creating the section when the
// file predates it.
//
// The section is ALWAYS emitted, populated or not, so its absence never has to be told apart from
// its emptiness -- a package that converted nothing still says so. It is created immediately above
// the namespace declaration, the same place package_info-template.txt carries it, so a migrated file
// and a fresh one are byte-identical.
func applyGoSourcePositionMaps(packageInfoLines []string, packageInfoFileName string, mergeExisting bool) []string {
	startLineIndex := -1
	endLineIndex := -1

	for i, line := range packageInfoLines {
		if strings.Contains(line, "<GoSourcePositionMaps>") {
			startLineIndex = i
			continue
		}

		if strings.Contains(line, "</GoSourcePositionMaps>") {
			endLineIndex = i
			break
		}
	}

	if startLineIndex >= 0 && endLineIndex >= 0 && startLineIndex < endLineIndex {
		section := positionMapSectionLines(packageInfoFileName, packageInfoLines[startLineIndex+1:endLineIndex], mergeExisting, importsRootNamespace(packageInfoLines))

		updated := make([]string, 0, len(packageInfoLines)+len(section))
		updated = append(updated, packageInfoLines[:startLineIndex]...)
		updated = append(updated, section...)
		updated = append(updated, packageInfoLines[endLineIndex+1:]...)

		return updated
	}

	section := positionMapSectionLines(packageInfoFileName, nil, mergeExisting, importsRootNamespace(packageInfoLines))

	// Not present: create it above the namespace declaration, prose first.
	namespaceIndex := -1

	for i, line := range packageInfoLines {
		if strings.HasPrefix(strings.TrimSpace(line), "namespace ") {
			namespaceIndex = i
			break
		}
	}

	if namespaceIndex < 0 {
		// No namespace declaration to anchor to. Better to leave the file alone than to guess a
		// position for a section whose records are only meaningful where the compiler can see them.
		showWarning("Package info file \"%s\" has no namespace declaration; its Go source position maps were not emitted", packageInfoFileName)
		return packageInfoLines
	}

	updated := make([]string, 0, len(packageInfoLines)+len(section)+8)
	updated = append(updated, packageInfoLines[:namespaceIndex]...)
	updated = append(updated, goSourcePositionMapsProseLines()...)
	updated = append(updated, "")
	updated = append(updated, section...)
	updated = append(updated, "")
	updated = append(updated, packageInfoLines[namespaceIndex:]...)

	return updated
}

// goPackageStampPrefix opens every [GoPackage] stamp the converter writes: the package NAME, and
// optionally the verbatim import path (`[GoPackage("dotted", ImportPath = "example.com/dotted/v2")]`).
const goPackageStampPrefix = `[GoPackage("`

// goPackageAttributeLine renders the [GoPackage] stamp for one package class. The package NAME is
// always there; the verbatim IMPORT PATH is added exactly where golib's decoders cannot rebuild it
// from the emission (goPackageImportPathStamp), which keeps the stamp -- and the corpus footprint --
// to the packages that need it.
func goPackageAttributeLine(namespace, name, importPath string) string {
	if stamp := goPackageImportPathStamp(namespace, name, importPath); stamp != "" {
		return fmt.Sprintf(`%s%s", ImportPath = "%s")]`, goPackageStampPrefix, name, stamp)
	}

	return fmt.Sprintf(`%s%s")]`, goPackageStampPrefix, name)
}

// goPackageImportPathStamp returns importPath when golib's package-path decoders would NOT reproduce
// it, and "" when they would. The decoders (GoReflect.GoPackageClassPath, GoSyntheticPC.GoNameOf,
// the runtime's goFrameName) rebuild a path as the namespace below the `go` root, '.' read as '/',
// plus '/' and the package name -- so a '.' inside a segment (`example.com/x`,
// `vendor/golang.org/x/...`), a major-version directory (`math/rand/v2` names package rand), a
// package name that differs from its directory, and a sanitized segment all decode wrong. This
// predicate mirrors that decode exactly (the '@' keyword escape is a source spelling the runtime
// namespace string does not carry), so it names every such case without listing any of them.
func goPackageImportPathStamp(namespace, name, importPath string) string {
	if importPath == "" {
		return ""
	}

	derived := name
	tail := strings.ReplaceAll(namespace, "@", "")

	if strings.HasPrefix(tail, RootNamespace+".") {
		derived = strings.ReplaceAll(strings.TrimPrefix(tail, RootNamespace+"."), ".", "/") + "/" + name
	}

	if derived == importPath {
		return ""
	}

	return importPath
}

// currentPackageIsExternalTest reports that the package being converted is an external test package. resetPackageState
// sets it with currentPackagePath.
var currentPackageIsExternalTest bool

// isExternalTestPackage reports whether pkg holds the external tests of the package beside it: `p_test [p.test]`, the ID
// go list gives it. Neither its name nor its path can say so, since an ordinary package may end in _test in either.
func isExternalTestPackage(pkg *packages.Package) bool {
	tested, isTestPath := strings.CutSuffix(pkg.PkgPath, "_test")

	return isTestPath && strings.HasSuffix(pkg.ID, " ["+tested+".test]")
}

// currentProductionPackage is the name and the Go path of the package being converted, and those of the package it tests
// when it is an external test package.
func currentProductionPackage() (name, importPath string) {
	name, importPath = packageName, goReflectPackagePath(currentPackagePath)

	if currentPackageIsExternalTest {
		name, importPath = strings.TrimSuffix(name, "_test"), strings.TrimSuffix(importPath, "_test")
	}

	return name, importPath
}

// packageInfoBelongsHere reports whether a persisted package_info.cs is the CURRENT package's, read from its
// [GoPackage] stamps. One stamp naming this package -- its name, or its external test variant's -- is enough,
// unless that stamp carries an explicit ImportPath naming another path. The NAME, not the namespace, is the
// identity: a namespace can move under the same package (convergePackageNamespace exists for exactly that),
// while a directory that changes hands brings another package's name with it. A file with no stamp at all
// predates stamps and is adopted, as before. When it is not adopted, owner is the name its first stamp gives.
func packageInfoBelongsHere(lines []string) (owner string, adopted bool) {
	// No current package name is no identity to compare against (a metadata writer driven outside a
	// package conversion, as the -tests whitebox unit tests do): adopt, as before.
	if packageName == "" {
		return "", true
	}

	productionName, productionPath := currentProductionPackage()
	stamps := 0

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if !strings.HasPrefix(trimmed, goPackageStampPrefix) {
			continue
		}

		rest := trimmed[len(goPackageStampPrefix):]
		end := strings.Index(rest, `"`)

		if end < 0 {
			continue
		}

		name := rest[:end]
		stamps++

		if stamps == 1 {
			owner = name
		}

		if name != productionName && name != productionName+"_test" {
			continue
		}

		const importPathKey = `ImportPath = "`

		if i := strings.Index(rest, importPathKey); i >= 0 && productionPath != "" {
			stamped := rest[i+len(importPathKey):]

			if j := strings.Index(stamped, `"`); j >= 0 {
				path := stamped[:j]

				// Only an external test class's path carries a "_test" that is not the package's own: a folder may
				// end in it too, as pair_test, which holds a package pair.
				if name != productionName {
					path = strings.TrimSuffix(path, "_test")
				}

				// goPackageImportPathFor stamps a main package's own class "main", whatever its loader path, as
				// Go's reflect names it; its internal-test bridge keeps the loader path.
				if path != productionPath && !(path == "main" && name == "main" && productionName == "main") {
					continue
				}
			}
		}

		return name, true
	}

	return owner, stamps == 0
}

// goPackageImportPathFor returns Go's import path for a package class that the CURRENT conversion
// writes, or "" for a class it does not own (left as it is). One file can carry several classes -- a
// -tests package_test_info.cs holds the production class, the internal-test bridge and the external
// test package -- and each has its own Go path:
//   - the production class `<name>_package`: the package's path, or "main" for package main (Go's
//     reflect names a main package's types `main.T` whatever its module path);
//   - the internal-test bridge `<name>_internal_test_package`: the PRODUCTION path, because an
//     internal _test.go file is compiled into the package under test;
//   - the external test class `<name>_test_package`: the production path + "_test", Go's own path
//     for an external test package.
//
// The production path is recovered from the package (or test VARIANT) being converted: currentProductionPackage.
func goPackageImportPathFor(className, name string) string {
	productionName, productionPath := currentProductionPackage()

	switch {
	case productionPath == "" || productionName == "":
		return ""
	case strings.HasSuffix(className, "_internal_test"+PackageSuffix):
		return productionPath
	case className != getSanitizedImport(name+PackageSuffix):
		return ""
	case name == productionName+"_test":
		return productionPath + "_test"
	case name == productionName && name == "main":
		return "main"
	case name == productionName:
		return productionPath
	}

	return ""
}

// currentPackageGorootVendored reports that the package being converted lives under
// GOROOT/src/vendor. resetPackageState clears it; the two drivers set it beside that call, since
// they hold the GOROOT the conversion was given.
var currentPackageGorootVendored bool

// currentPackageOutsideGoroot reports that the package being converted is not under GOROOT/src, so
// its imports resolve as Go resolves a module's: golang.org/x/text/transform names the module
// package, never std's vendored copy (resolveGorootVendoredPath). resetPackageState sets it from the
// package directory. It is false when no package is being converted, which keeps every
// stdlib-context caller on the vendored resolution.
var currentPackageOutsideGoroot bool

// isGorootVendoredDir reports whether dir is a package directory under GOROOT/src/vendor. The test
// is on the DIRECTORY, never on the import path: a module outside GOROOT may itself be
// golang.org/x/net, and its packages are not vendored.
func isGorootVendoredDir(dir, goRoot string) bool {
	if dir == "" || goRoot == "" {
		return false
	}

	return isPathUnder(dir, filepath.Join(goRoot, "src", "vendor"))
}

// goReflectPackagePath returns the path Go's reflect and runtime report for the package being
// converted, given the loader's path for it. The two differ only for a GOROOT-vendored package.
// go/packages loads $GOROOT/src/vendor/golang.org/x/net/idna as `golang.org/x/net/idna`, because
// that is how std resolves it. The compiled package's own path is `vendor/golang.org/x/net/idna`:
// reflect's PkgPath, runtime.FuncForPC's names, and `go list std` all report that form.
func goReflectPackagePath(loaderPath string) string {
	if currentPackageGorootVendored && loaderPath != "" && !strings.HasPrefix(loaderPath, "vendor/") {
		return "vendor/" + loaderPath
	}

	return loaderPath
}

// convergeGoPackageStamps rewrites each [GoPackage] stamp in a package info file to the current rule
// (goPackageAttributeLine), keyed by the class declared on the next line. It is what makes the stamp
// REGENERATED on every reconvert: the writer copies a persisted file verbatim outside its marker
// sections, so a stale or missing ImportPath would otherwise survive forever. A stamp whose class
// this conversion does not own (goPackageImportPathFor == "") is left exactly as it is.
// convergePackageNamespace rewrites a persisted package_info.cs's own `namespace <ns>;` declaration and
// the template's `using static <ns>.<class>;` line for this package's class, when <ns> is not the
// current namespace. Outside its marker sections the file is copied through verbatim, so a namespace the
// package no longer declares would survive in it, leaving the file's class in a different namespace from
// the package's converted sources. Only the line naming THIS package's class under the OLD namespace is
// touched, so a `using static` of another package is left alone.
func convergePackageNamespace(lines []string, namespace, className string) []string {
	namespaceIndex := -1
	oldNamespace := ""

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "namespace ") && strings.HasSuffix(trimmed, ";") {
			namespaceIndex = i
			oldNamespace = strings.TrimSpace(trimmed[len("namespace ") : len(trimmed)-1])
			break
		}
	}

	if namespaceIndex < 0 || oldNamespace == namespace {
		return lines
	}

	lines[namespaceIndex] = "namespace " + namespace + ";"
	oldUsing := "using static " + oldNamespace + "." + className + ";"

	for i := 0; i < namespaceIndex; i++ {
		if strings.TrimSpace(lines[i]) == oldUsing {
			lines[i] = "using static " + namespace + "." + className + ";"
			break
		}
	}

	return lines
}

func convergeGoPackageStamps(lines []string, namespace string) []string {
	const classPrefix = "public static partial class "

	for i := 0; i+1 < len(lines); i++ {
		line := strings.TrimSpace(lines[i])

		if !strings.HasPrefix(line, goPackageStampPrefix) || !strings.HasSuffix(line, ")]") {
			continue
		}

		name := line[len(goPackageStampPrefix):]

		if end := strings.IndexByte(name, '"'); end >= 0 {
			name = name[:end]
		} else {
			continue
		}

		next := strings.TrimSpace(lines[i+1])

		if !strings.HasPrefix(next, classPrefix) {
			continue
		}

		className := strings.Fields(next[len(classPrefix):])[0]
		importPath := goPackageImportPathFor(className, name)

		if importPath == "" {
			continue
		}

		lines[i] = goPackageAttributeLine(namespace, name, importPath)
	}

	return lines
}

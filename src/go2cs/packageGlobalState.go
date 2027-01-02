// packageGlobalState.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// This file owns the converter's PACKAGE-WIDE state: the registries every file of the package
// being converted reads from and writes to, plus the markers and limits that describe the
// conversion itself.
//
// Why globals at all: the converter visits a package's files CONCURRENTLY, and a decision made
// while emitting one file (a lifted type name, an interface implementation record, a collision
// rename) frequently has to be visible to the others. These maps and sets are that shared
// blackboard. Access is serialized through packageLock, declared below with the state it guards.
//
// Their LIFECYCLE lives next door in packageStateOperations.go: resetPackageState clears every
// one of them between packages, which is what makes converting 300 packages in one process
// behave like converting them one at a time.
//
// Per-FILE state — anything that belongs to a single Visitor — lives in visitorState.go instead.

package main

import (
	"go/ast"
	"go/types"
	"sync"

	"github.com/ritchiecarroll/hashset"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"
)

// Converter-internal template sentinels and limits. The cross-language symbol constants
// (RootNamespace, PackageSuffix, the marker glyphs, ...) live in symbols.go, generated
// from the canonical symbol table src/core/go2cs/symbols.json - edit THAT file and run
// `go generate .` (or src/check-symbol-sync.ps1) to change them.
const OutputTypeMarker = ">>MARKER:OUTPUT_TYPE<<"

const UnsafeMarker = ">>MARKER:UNSAFE<<"

const ProjectReferenceMarker = ">>MARKER:PROJECT_REFERENCE<<"

// HandOwnReferencesLabel marks the one ItemGroup in a csproj that the re-mint PRESERVES rather than
// derives. A reference only HAND-WRITTEN C# needs — a whole-file hand-own or an `_impl.cs` companion
// binding a package the Go source does not import and the converted emission never spells — is
// invisible to every source-side and emission-side derivation, so it is DECLARED here once and
// carried across every future mint. See preserveHandOwnReferences (projectFileWriter.go).
const HandOwnReferencesLabel = `<ItemGroup Label="GoHandOwnReferences">`

const DynamicCastArgMarker = ">>MARKER:DYNAMIC_CAST_ARG<<"

// ValidationPackMarker occupies one whole line of csproj-template.xml and is substituted AFTER the
// template's printf verbs — like the friend-assembly grant, and for the same reason: a user-supplied
// `-csproj` template cannot know about the slot, and a 7th verb would append a `%!s(EXTRA ...)`
// diagnostic into every generated project. A stdlib conversion expands it into the block that packs
// the package's versioned validation proof sheet as VALIDATION.md; every other conversion replaces it
// with nothing, collapsing the line to the blank line the template has always had there.
const ValidationPackMarker = ">>MARKER:VALIDATION_PACK<<"

// PackageIdMarker occupies the PackageId line of csproj-template.xml. A standard-library project, and any Exe project
// (the line sits in a Library-only group), gets `<PackageId>go.$(AssemblyName)</PackageId>`, byte-identical to the
// template's line before the marker. A converted MODULE's library carries no prefixed ID: nugetgo-pack.ps1 mints a
// module's one NuGet ID, the nugetgo. form, for the whole module (owner ruling, 2026-10-02).
const PackageIdMarker = ">>MARKER:PACKAGE_ID<<"

// Define package level variables
var packageName string

var packageNamespace string

var projectImports hashset.HashSet[string]

var exportedTypeAliases map[string]string

var importedTypeAliases map[string]string

// importedTypeAliasSourceDirs records which foreign dependency's SourceDir published each key in
// importedTypeAliases. go2cs's alias keys are short-name-only (`<rootPackageName>.<member>`), which
// cannot distinguish two DIFFERENT import paths that happen to declare the same package name —
// runtime/trace and internal/trace are both literally `package trace`. A reference that resolves
// (via go/types, which IS path-correct) to a package that never published anything under a given
// key must not adopt a DIFFERENT package's entry for it just because the short name matches; see
// aliasResolvedSelector's consultation of this map.
var importedTypeAliasSourceDirs map[string]string

// importedTypeAliasTargetsByDir records each dependency's OWN target for every key it publishes, keyed
// `<SourceDir>\x00<key>`: the per-package half that importedTypeAliases, keyed by short name only, loses
// when two same-named packages publish the same member. Read through ambiguousImportedTypeAliasTarget.
var importedTypeAliasTargetsByDir map[string]string

// importedTypeAliasTargetsByNamespace is importedTypeAliasTargetsByDir keyed by the publishing package's
// rendered NAMESPACE (`<namespace>\x00<key>`, see renderedPackageNamespace) -- the one identity a
// type-name STRING still carries once go/types is gone. renderCSFullTypeName reads it through
// importedTypeAliasForNamespace so a type is never remapped to the alias another same-named package
// published: logrus' hooks/slog declares `Handler`, and log/slog publishes `slog.Handler` -> ΔHandler.
var importedTypeAliasTargetsByNamespace map[string]string

// importedTypeAliasPublisherNamespaces lists, per key, the rendered namespaces of the packages that
// published it (the namespace halves of importedTypeAliasTargetsByNamespace).
var importedTypeAliasPublisherNamespaces map[string][]string

// importedTypeAliasNamespacedKeys marks the importedTypeAliases keys whose publishers are all known by
// namespace. A key written anywhere else (the -tests alias shadows) is not marked, and renders as before.
var importedTypeAliasNamespacedKeys map[string]bool

// ambiguousImportedTypeAliases marks the importedTypeAliases keys that two DIFFERENT dependencies (same
// package name, different source directories) published with DIFFERENT targets: a/foo and b/foo, both
// `package foo`, each exporting `Alias`. One `global using fooꓸAlias` cannot mean both, and the map kept
// whichever loaded last, so both references bound one package's type (CS0029). A marked key is also
// marked qualified, so it declares nothing (packageInfoWriter); a reference that knows its package
// renders that package's own fully-qualified target (ambiguousImportedTypeAliasTarget), and one that
// does not renders the key unresolved (getAliasedTypeName), failing at that site instead of binding the
// other package's type. Reset per package.
var ambiguousImportedTypeAliases hashset.HashSet[string]

// importedPointerImplements records `[assembly: GoImplement<T, Iface>(Pointer = true)]` lines
// parsed from IMPORTED packages' package_info files, keyed "pkgName|T|ifaceSimple" - the
// existence proof that the foreign assembly generated the public TжIface adapter class
// (io/fs's PathErrorжerror), so a cross-package pointer-to-interface conversion can
// reference it (os's `err = &PathError{...}`, CS0029 x38).
var importedPointerImplements hashset.HashSet[string]

// importedOpenPointerImplements records an imported package's OPEN generic pointer pairs,
// `[assembly: GoImplement(typeof(T<,>), typeof(Iface), Pointer = true)]`, keyed like importedPointerImplements over
// the struct's bare name and the interface without its type arguments. Each is the declaring assembly's ONE generic
// adapter `TжIface<…>` over the definition's parameters, which every instantiation of the pair constructs.
//
// Only the white-box -tests check consults it (productionPointerImplemented): the internal test is compiled into its
// own assembly against production's, and InternalsVisibleTo reaches production's adapter whatever its scope. A
// FOREIGN consumer does not read it: go2cs-gen scopes a pointer adapter public only when both sides are public, so a
// foreign reference to another assembly's generic adapter would not compile for every pair, and the foreign arm keeps
// its own route (foreignGenericAdapterIsOpen). Reset per package.
var importedOpenPointerImplements hashset.HashSet[string]

// importedPointerAdapterPrefixes holds, for an imported pointer record whose adapter name collides within its OWN
// package's record set, the interface package prefix that package's generator composed into the class name
// ("kinds_" in Itemжkinds_Object), keyed like importedPointerImplements. A key absent here names an adapter composed
// bare. The collision is a fact about the declaring package's records, which the importer's own records never hold,
// so it is read at load time rather than re-derived from the importer's set (loadPackageImplementLines).
var importedPointerAdapterPrefixes map[string]string

// importedValueImplements records VALUE-form `[assembly: GoImplement<T, Iface>]` lines (plain or
// Promoted) parsed from IMPORTED packages' package_info files, keyed "pkgName|T|ifaceSimple" -
// the existence proof that the foreign assembly itself implements the interface on the value
// type, so a both-foreign value cast here converts implicitly and skips the local adapter.
var importedValueImplements hashset.HashSet[string]

// importedForeignInterfaceImplementKeys holds the keys of imported GoImplement records (either form)
// whose interface the record spells QUALIFIED by a package other than the declaring one, so the key
// names an interface the declaring package does not own. Read only where a key cannot tell two
// same-named packages apart (implementRecordKeyNamesAnotherPackage).
var importedForeignInterfaceImplementKeys hashset.HashSet[string]

// importedImplementRecords holds, per key of an imported GoImplement record (any form), who wrote it: the declaring
// package's import path, the package class of the interface as the record spells it, and the prefix that package's
// generator put into the adapter's name. A key spells packages by NAME, so two packages of one name write one key;
// this is what tells them apart (implementRecordKeyNamesAnotherPackage). Reset per package.
var importedImplementRecords map[string][]importedImplementRecord

// importPackageDirs maps a REACHABLE imported package's import path (the transitive closure, not
// just direct imports) to its on-disk source directory and Go package name, captured from the
// MODULE-AWARE go/packages graph at load time. It is the fallback resolver for cross-package
// references to a LOCAL/USER module (a `replace`d or co-located module), which the legacy
// go/build (GOPATH-only) resolver in getImportPackageInfo cannot find — including a type reached
// only through ANOTHER package's signature (aliasedElementTypeName's on-demand alias load).
// Reset and repopulated per package.
var importPackageDirs map[string]importedPackageMeta

type importedPackageMeta struct {
	Dir  string // package source directory (also the in-place converted-output directory)
	Name string // Go package name (the identifier used to qualify references in code)
}

// importedPackageSources maps a REACHABLE imported package's cleaned source DIRECTORY to its
// loaded go/packages entry (types + syntax), so a dependency's converted-name metadata can be
// derived from the dependency's OWN declarations when it has no package_info.cs in the output root
// — never converted, or converted into a different root (see foreignTypeAliases.go). Keyed by
// directory because that is the one identifier the go/packages graph and go/build's PackageInfo
// resolution always agree on: a GOROOT-vendored import is reached under a rewritten path. Reset and
// repopulated per package alongside importPackageDirs.
var importedPackageSources map[string]*packages.Package

// importedPackages maps a REACHABLE imported package's IMPORT PATH to the same loaded go/packages
// entry importedPackageSources holds by directory. The two exist for opposite lookups:
// importedPackageSources answers "what did the loader see at this directory", while this answers
// "what did the loader see for this import path" — the question visitImportSpec has in hand, and
// the one packageInitializesTransitively is asked.
//
// A GOROOT-vendored package is registered under BOTH spellings — the path the type graph reports
// (`golang.org/x/text/transform`) and the on-disk path the converter rewrites it to
// (`vendor/golang.org/x/text/transform`, see resolveGorootVendoredPath) — because the emission side
// has already rewritten by the time it asks. A single-spelling map would simply miss those 19
// packages, and, the lookup failing open, would force every one of them unconditionally: correct
// output, arrived at by accident. Reset and repopulated per package alongside importPackageDirs.
var importedPackages map[string]*packages.Package

// currentPackageSource is the loaded go/packages entry for the package being converted — the one
// handle importedPackages deliberately does NOT hold, since that map is the package's IMPORTS. The
// descriptor-carrier predicate needs syntax for the DECLARING package of a type it meets, and that
// package is as often the current one as an imported one. Reset alongside importedPackages.
var currentPackageSource *packages.Package

var constImportedTypeAliases hashset.HashSet[string]

// usedImportedTypeAliases marks the importedTypeAliases keys an emitted reference actually resolved
// through. An imported alias's `global using` is emitted into this package's package_info.cs only when
// it was USED, whether it was parsed from the dependency's package_info.cs or derived from the
// dependency's own declarations (foreignTypeAliases.go):
//   - A PARSED set is the dependency's set for the TARGET GOOS, so declaring it whole made the
//     emission vary with the target even where the Go source does not: FieldAccessReinterpret's
//     windows-captured file declared syscallꓸHandle and syscallꓸSockaddr, which the program never
//     names, and the same file built for linux is CS0426 (linux's syscall has no ΔHandle) and CS0305
//     (linux's ΔSockaddr is generic). A reference resolves through an alias only when the Go source
//     names the type, and Go source that compiles on every target names the same types on each.
//   - A DERIVED set describes what go2cs WOULD emit for the dependency's Go source, which a
//     hand-written proxy does not satisfy (the baseline `core/time` stub declares no
//     `ΔLocation`/`ΔMonth`/`ΔWeekday`, so an unused alias to one is CS0426 in every behavioral test
//     that imports time).
//
// Go itself refuses an unused import, and an unused `global using` declares nothing the package
// reads. Reset per package; initialized here too, because every alias-resolving render records into it
// and a caller that has not reset package state yet (a unit test of one rendering helper) must not panic.
var usedImportedTypeAliases = hashset.NewHashSet([]string{})

// seededGlobalTypeAliases maps a `global using` alias NAME — the RENDERED form, with TypeAliasDot
// for every `.` — to the target the PRODUCTION package_info.cs binds it to, for the one model that
// seeds package_test_info.cs from that file: the RECOMPILE model, whose test assembly compiles the
// production `.cs` as its own items. Those files are NOT regenerated by a `-tests` run, so every
// alias they reference must carry over verbatim; production's binding is immovable and anything the
// test emission mints must yield to it.
//
// SESSION-scoped, not package-scoped: convertTestVariants fills it after the seed is written and
// before either variant converts, and convertTestVariant calls resetPackageState per variant — so
// clearing it there would empty it before the conversion that needs it. Cleared at the top of
// convertTestVariants instead, which is also what keeps a REFERENCE-model package (which seeds a
// test-class-only anchor and has no production aliases to honour) from inheriting the previous
// package's map. Same lifetime and the same reason as testAmbiguousLocalTypeNames.
var seededGlobalTypeAliases map[string]string

// qualifiedImportedTypeAliases marks the importedTypeAliases keys whose `global using` NAME is
// already bound by seededGlobalTypeAliases to a DIFFERENT target — two packages that share a base
// name and export the same type name, which go2cs's short-name-only alias key
// (`<rootPackageName>.<member>`, see importedTypeAliasSourceDirs) cannot tell apart.
//
// crypto/ecdh is the corpus's first: it imports crypto/internal/fips140/ecdh, whose package name is
// also `ecdh` and which also exports `PublicKey`, so production binds
// `ecdhꓸPublicKey = go.crypto.@internal.fips140.ecdh_package.ΔPublicKey` — while the EXTERNAL test
// package `ecdh_test` imports crypto/ecdh itself and would bind the same name to
// `go.crypto.ecdh_package.ΔPublicKey`. Under the recompile model both bindings land in ONE
// compilation: nist.cs and ecdh.cs reference the first, ecdh_test.cs the second, and C# has exactly
// one meaning per alias name (CS1537, crypto/ecdh's only build error).
//
// A marked key keeps its map entry — every existence check still sees it — but renders through the
// FULLY-QUALIFIED target instead of the alias name (getAliasedTypeName) and declares no
// `global using` of its own (packageInfoWriter). The qualified spelling needs no declaration to
// resolve, so production's binding survives untouched and the test-side reference still names the
// right type. Reset per package.
var qualifiedImportedTypeAliases hashset.HashSet[string]

var parsedPackageInfoFiles hashset.HashSet[string]

var interfaceImplementations map[string]hashset.HashSet[string]

// fieldAccessRecords collects, under packageLock, the struct types whose fields this package's files reach through a
// generated field property (fieldAccess.go), rendered as record names; packageInfoWriter writes them as the package's
// `[assembly: GoFieldAccess(typeof(T))]` records. Reset per package.
var fieldAccessRecords hashset.HashSet[string]

var promotedInterfaceImplementations map[string]hashset.HashSet[string]

// constraintProxies collects the SELF-REFERENTIAL constraint proxies this package needs — a
// generic type instantiated with a pointer type whose type parameter carries a self-referential
// generic method-set interface constraint (nistCurve's `Point nistPoint[Point]` at `*P224Point`).
// The box ж<P224Point> can't nominally implement nistPoint<…>, so a proxy stands in as the type
// argument. Keyed "elementFullName|interfaceFullName" → {elementFullName, interfaceFullName,
// placeholder}; each becomes a `[assembly: GoImplement<element, iface<placeholder>>(ConstraintProxy =
// true)]` record that drives ImplementGenerator's EmitConstraintProxy. The placeholder is the element,
// or the proxy itself for an interface that constrains itself (see constraintProxyFor). A record keyed with
// constraintProxyBindKey binds a FOREIGN interface's generic proxy instead (see foreignConstraintProxy).
var constraintProxies map[string][3]string

// importedConstraintProxies caches, per imported package path, the CONCRETE constraint proxies that package publishes:
// proxy class name → the element of each record naming it (see publishedConstraintProxyElements).
var importedConstraintProxies map[string]map[string][]string

// nominalProductionConstraints collects the (production type argument, test-declared constraint
// interface) pairs a WHITE-BOX REFERENCE test conversion has emitted a nominal C# `where` clause
// for. C# enforces `where P : I` on the type ARGUMENT itself, and go2cs-gen can only make a type
// satisfy an interface nominally by declaring a partial that adds it to the base list — which a
// production type closed inside a referenced assembly forbids, so the generator emits an ADAPTER
// class instead and the instantiation is CS0315. The relocatable-records claim behind the reference
// model therefore has exactly this exception: an adapter serves interface BOXING, never a nominal
// constraint. Entries are `typeArg|interface` for diagnostics; the model-selection gate reads only
// whether the set is non-empty. See recordNominalProductionConstraint.
var nominalProductionConstraints hashset.HashSet[string]

// suiteRefersToModule is true while the suite of a module's package is converted against the compiled package. No record of the
// suite adds an interface to a type of the package then, so a generic takes a value of it as it takes one in an importer
// (shapeWitnessTakesValuePair, productionValueIsForeign). A standard library suite keeps the clauses that its row was validated
// with. Set by convertTestVariants.
var suiteRefersToModule bool

var interfaceInheritances map[string]hashset.HashSet[string]

// adapterClassImplementations marks recorded "iface|impl" GoImplement pairs whose implementation
// is a DISTINCT value-form adapter CLASS (`<src>ᴠ<iface>` — an interface-sourced conversion or a
// foreign-struct value conversion) rather than an interface entry folded into the implementing
// type's own partial-struct base list. Cast sites reference the adapter for the EXACT interface
// they target, so the interface-inheritance prune must not drop these pairs (mirrors the ж<T>
// pointer-form exemption there): pruning GoImplement<net.Conn, io.Writer> under
// GoImplement<net.Conn, io.ReadWriteCloser> leaves every `new net_ConnᴠWriter(…)` use site
// referencing a class the generator never emits (net/http, CS0246 ×17). Guarded by packageLock.
var adapterClassImplementations hashset.HashSet[string]

// closedCarrierImplementations marks recorded "iface|impl" GoImplement pairs that take a CLOSED CARRIER: an
// instantiation of a generic type of this package, converted to an interface whose method names the type's own type
// parameter and that the type's definition cannot implement (closedCarrier.go). Their records are written with
// `Closed = true`. Guarded by packageLock.
var closedCarrierImplementations hashset.HashSet[string]

// closedAdapterSites holds the site key of each recorded "iface|impl" pair whose adapter class is written for one
// instantiation, a closed carrier's or another package's generic type's (closedAdapterOrdinalMarker). Guarded by
// packageLock.
var closedAdapterSites = map[string]string{}

// closedAdapterOrdinals is the number each site key's adapter took (assignClosedAdapterOrdinals). It outlives the
// package state a `-tests` run resets between its variants, whose sites are resolved together. Guarded by packageLock.
var closedAdapterOrdinals = map[string]int{}

// genericInterfaceRecordArguments holds, for a recorded "iface|impl" definition pair whose generic interface does not
// take the type's parameters in order (genericInterfaceRecordName), the position of the type's parameter each interface
// argument names. Its record is written with `InterfaceArguments = new[] { … }`. Guarded by packageLock.
var genericInterfaceRecordArguments map[string][]int

// interfaceRecordTypeArguments holds, for a recorded "iface|impl" definition pair whose interface has parameters the type's
// methods leave open (parameterizedInterfaceAdapter), the interface's arguments as the record spells them. Its record is
// written with `InterfaceTypeArguments = new[] { … }`. Guarded by packageLock.
var interfaceRecordTypeArguments map[string][]string

// structRecordTypeArguments holds, for a recorded "iface|impl" pair of a generic type whose methods meet the interface at some
// of its arguments only (parameterizedInterfaceAdapter), the type's arguments as the record spells them. Its record is
// written with `StructTypeArguments = new[] { … }`. Guarded by packageLock.
var structRecordTypeArguments map[string][]string

// foreignPromotionRecords holds, for a type an implementation record names (foreignPromotionSource), the unexported methods
// it meets an interface with by promotion from another package (foreignPromotionRecord.go). Reset per package.
var foreignPromotionRecords map[string][]foreignPromotionRecord

// foreignPromotionWarnings holds the methods warnForeignPromotionStub was given, by "type|method", until
// reportForeignPromotionStubs writes them. Guarded by packageLock.
var foreignPromotionWarnings map[string]*foreignPromotionWarning

// genericInterfaceRecordChoices is the positions each "iface|impl" definition pair was last recorded with, spelled
// (`[]` when in order), and genericInterfaceRecordConflicts the pairs recorded with two different ones, which then carry
// no record at all (recordGenericInterfaceImplementation). Guarded by packageLock.
var genericInterfaceRecordChoices map[string]string

var genericInterfaceRecordConflicts hashset.HashSet[string]

// implementerConstraintRecords marks the recorded interface keys of constraints that take their implementer as a
// type argument (`Stringer<Mode>`, constraintInterfaceTakesImplementer). Such an interface inherits static abstract
// operators from its type term, so it cannot be an attribute's generic type argument (CS8920): its records are
// written in the typeof form, which go2cs-gen reads through the same intake. Guarded by packageLock.
var implementerConstraintRecords = hashset.HashSet[string]{}

var implicitConversions map[string]hashset.HashSet[string]

var invertedImplicitConversions map[string]hashset.HashSet[string]

var indirectImplicitConversions map[string]hashset.HashSet[string]

// conversionPackageUsings maps a cross-package import alias (e.g. "abi") to its C# namespace (e.g.
// "@internal.abi_package") for every package referenced by a recorded implicit conversion. The
// `[assembly: GoImplicitConv<abi.Type, ж<abi.Type>>]` lines in package_info.cs use these aliases, but
// that file has no file-local `using abi = …`, so the aliases are emitted there as `global using`
// directives. Keyed by alias; guarded by packageLock. See recordConversionPackageUsing.
var conversionPackageUsings map[string]string

var numericConversions map[string]map[string]string

var indirectNumericConversions map[string]map[string]string

var nameCollisions map[string]bool

// testTypeRenames holds the package-level declarations of a `-tests` conversion that were Δ-renamed
// (nameCollisions: a type named as the emitter spells one of its own, or as C# reads a keyword in a
// type position, and every package-level declaration sharing such a name). The rename is applied
// correctly within the variant that declares it, but nameCollisions is reset per variant
// (resetPackageState) while a white-box EXTERNAL-variant reference to the same declaration
// (whiteboxBridgeNamedType, whiteboxBridgeMember) renders through its OWN, unrelated collision set,
// which has no entry for a name the external variant's files never declare, so the bridge reference
// would spell the bare name against a renamed declaration. Object-keyed and SESSION-scoped for one
// reason: both variants share one go/packages load, so the external variant's reference resolves by
// object identity to the very declaration registered during the internal pass. Nil outside -tests
// conversions.
//
// Each kind registers at ITS OWN rename site, and they are not the same file: a TYPE at
// visitTypeSpec, a CONST at visitValueSpec's CONST arm, and a package-level VAR at
// performGlobalVariableAnalysis, which renames the var declarator BEFORE any visitor runs, so by
// visitValueSpec the name is already renamed and nameCollisions no longer answers for it.
//
// Until 2026-11-11 the common source was a METHOD sharing the declaration's name (export_test.go's
// `type PallocBits pallocBits` beside `func (*PallocData) PallocBits()`, `var Lock = lock` beside
// `RWMutex.Lock`). A method now stands in its receiver's holder and renames nothing. Every name
// left in nameCollisions is unexported, so the external variant reaches a recorded TYPE only where
// the emission writes out a type Go inferred, and reaches no recorded var or const today; their
// records are kept so the bridge stays right for any rename. Guarded by
// TestTestVariantBridgeFollowsRenamedPackageVar.
var testTypeRenames map[types.Object]bool

var hasSiblingInternalTestFiles bool

// siblingTestAddressedGlobalNames holds the identifier names the build-selected IN-PACKAGE
// `_test.go` half takes the address of. A Go pointer to a package-level var must alias the var's
// real storage, which in C# requires the global to be backed by a heap box (see
// packageAddressedGlobals) — and the box is declared by the PRODUCTION emission, which go/packages
// cannot see the need for because it excludes `_test.go`: path/filepath's export_test.go declares
// `var LstatP = &lstat` over path.go's `var lstat = os.Lstat`, and the test variant's `Ꮡlstat`
// named a box the production class never declared (CS0103). Folded into packageAddressedGlobals by
// collectAddressedGlobals, which resolves each name against the real package scope and drops any
// that is not a package-level var. Populated for every production package immediately before its
// analysis, in ordinary and -tests conversion alike, so production storage shape is mode-stable.
var siblingTestAddressedGlobalNames []string

// siblingTestMethodValues holds the METHOD VALUES the build-selected IN-PACKAGE `_test.go` half takes
// on a selector chain rooted at an identifier it does not bind (`f := g.inc`, `gh.t.inc`, `ga[1].inc`).
// A pointer-receiver method value on addressable storage takes the root's address exactly as `&g`
// does, so a production var it reaches must be heap-boxed — and, as for siblingTestAddressedGlobalNames,
// only the production emission can declare the box. The scan is type-free, so whether a candidate IS
// a pointer-receiver method value on value storage is decided at the fold (collectAddressedGlobals,
// siblingMethodValueRoot) against the real package types.
var siblingTestMethodValues []siblingMethodValue

// siblingMethodValue is one candidate of siblingTestMethodValues: the root identifier, the steps from
// it to the method's operand (a field name, or "[]" for an index expression), and the method name.
type siblingMethodValue struct {
	root   string
	path   []string
	method string
}

// siblingTestPublicizedTypeNames holds the UNEXPORTED type names the build-selected IN-PACKAGE
// `_test.go` half reaches through one of its own EXPORTED members. In Go the in-package test file
// IS the package, so a production type consumed by an exported member of that file must be at least
// as accessible as the consumer — but the production package go/packages loads excludes `_test.go`,
// so collectPublicizedTypes never sees both halves of the decision in one scope and the type is
// emitted with no access modifier: encoding/json declares `type isZeroer interface{ IsZero() bool }`
// in encode.go and four EXPORTED fields of that type in encode_test.go's `Optionals`, which is
// CS0052 x4 once the recompile model puts both in one compilation. Folded into
// packagePublicizedTypes by collectPublicizedTypes, which resolves each NAME against the real
// production scope and keeps only an unexported package-level TYPE — so a name declared solely by
// the test half resolves to nothing and is dropped, and the existing fixpoint cascade then carries
// the seed through exported method signatures unchanged. EXTERNAL `<pkg>_test` files are excluded
// at the scan (collectSiblingTestSignals matches the package clause): their declarations emit into a
// different C# class and can only reach this package through its exported surface, so they impose
// no accessibility requirement on it. Populated for every production package immediately before its
// analysis, in ordinary and -tests conversion alike, so production ACCESSIBILITY is mode-stable —
// exactly as siblingTestAddressedGlobalNames pins storage shape.
var siblingTestPublicizedTypeNames []string

// goBuiltinNames is the set of Go universe built-in function names that golib implements as static
// methods on `go.builtin`. Used to detect a package method/function that shadows one of them.
var goBuiltinNames = map[string]bool{
	"append": true, "cap": true, "clear": true, "close": true, "complex": true,
	"copy": true, "delete": true, "imag": true, "len": true, "make": true,
	"max": true, "min": true, "new": true, "panic": true, "print": true,
	"println": true, "real": true, "recover": true,
}

var globalTempVarCount map[string]int

// packageHoistedConstOrdinals counts, per Go const name, the hoisted big-constant fields this
// package's conversion has claimed so far (visitValueSpec's writeUntypedConst — a function-local
// int-kind GoBigConst hoists its BigInteger.Parse to a `static readonly` field named
// `<name>ᶜ[ordinal]`). Package-scoped because every hoisted field lands in the ONE
// `<pkg>_package` partial class: two functions (or two files) each declaring `const mask = <big>`
// must claim distinct field names or the class declares the field twice (CS0102). Deterministic
// because files convert sequentially in sorted order. Reset per package/variant by
// resetPackageState; claimed under packageLock.
var packageHoistedConstOrdinals map[string]int

// productionHoistedConstOrdinals pins the hoisted big-constant ordinals the PRODUCTION conversion
// of this package claimed, for the `-tests` INTERNAL variant only — the same production-pinned
// seeding productionLiftedTypeNames applies to lifted type names, and for the same reason: that
// variant's test files emit into the production `<pkg>_package` class whose on-disk `.cs` are not
// regenerated, so a test-side hoist reusing a production field name is CS0102. Nil for a
// production conversion and for the EXTERNAL variant (its `<pkg>_test_package` class is a separate
// scope). Installed by convertTestVariant from the seed its caller captured before the first
// variant's resetPackageState.
var productionHoistedConstOrdinals map[string]int

var initFuncCounter int

var usesUnsafeCode bool

// packageImportForces holds the import paths this package (this ASSEMBLY, i.e. the current
// conversion pass) has already emitted a blank-import force hook for. Go initializes an imported
// package exactly once per program regardless of how many files import it, and a .NET module
// constructor likewise runs once per assembly — so a package blank-imported from several files
// needs exactly ONE hook, and it belongs to the first file that names it. Reset per package/variant
// by resetPackageState; written under packageLock.
var packageImportForces hashset.HashSet[string]

// packageImportInits holds each force hook's FORCING TARGET — the C# package class the emitted
// `typeof(...)` names, already `global::`-qualified where the leading segment would be occluded —
// keyed by the import path it forces. The visitor decides the target because only it can see the
// scope; the metadata writer composes the block, because only it knows the indentation.
// The hooks used to be spliced into the importing FILE's class body; since the relocation they are
// collected here and written once into the emission unit's metadata file (package_info.cs, or
// package_test_info.cs for a -tests variant), which is what takes a machinery block out of every one
// of the 684 production files that carries one. Keyed rather than ordered because the emission sorts
// by import path: hook order is not correctness-bearing — each hook forces ONE assembly, whose own
// module constructor runs that assembly's hooks first, so Go's transitive ordering is reproduced by
// the forcing itself rather than by the order of the calls — and a map plus a sort is deterministic
// where visit order is merely reproducible.
//
// Drained by writePackageInfoFile, which is called once per emitted metadata file (production, then
// each -tests variant), so a hook lands in the file belonging to the unit that emitted it. Reset per
// package/variant by resetPackageState; written under packageLock.
var packageImportInits map[string]string

// packageDoc holds the current package's Go doc comment as godoc-markup TEXT, for the NuGet README.
// It is rendered to Markdown at emission time by renderPackageDoc, which is where the source
// directory and options a doc link needs to resolve to a fully-qualified URL are in scope.
var packageDoc string

// packageSourceDir holds the directory the current package's Go sources were loaded from — the
// GOROOT package directory under -stdlib. The README's validation badge needs it to answer the one
// question the converted output cannot: does this package's Go source define `Test` functions at
// all? That is what separates an honest "not yet validated" badge from a "none to validate" one.
var packageSourceDir string

var packageLock = sync.Mutex{}

// packageDynamicTypeNames maps a lifted (anonymous struct/interface) type's
// structural signature (`types.Type.String()`) to its generated C# type name,
// shared across all files in a package. Per-file visitors lift these types into
// their own `liftedTypeMap`, but cross-file references (e.g. taking the address
// of a field of a package-global anonymous-struct var declared in another file)
// can't see that per-file map. This package-level registry, resolved after the
// file-visit barrier (files are visited sequentially), bridges that gap. Guarded by packageLock.
var packageDynamicTypeNames map[string]string

// packageLiftSpellings is the []*liftSpelling of each lifted type of a package (liftSignature), by type identity. Guarded by
// packageLock.
var packageLiftSpellings typeutil.Map

// packageInterfaceSpellings is the *unitedInterface of every unnamed interface type a package spells, by type identity, and
// packageUnitedInterfaces those it spells with different embeds (collectUnitedInterfaces). Written before the visits.
var packageInterfaceSpellings, packageUnitedInterfaces typeutil.Map

// packagePendingAnonStructLifts maps the signature (`types.Type.String()`) of an anonymous struct
// nested in a package-level TYPE declaration of this conversion's visited files to the first such
// struct expression in visit order (collectPendingPackageAnonStructLifts). A function-local lift of
// that signature that runs BEFORE the expression's visit, because the function sits above the
// declaration in its file or in an earlier file, takes a deferred marker naming the declaration's
// lift instead of minting a second C# type for one Go type (visitStructType).
// packageDeclaredAnonStructLiftNames holds the name each of those expressions lifted to, keyed by
// declaredAnonStructLiftKey, for the marker to resolve to. Both guarded by packageLock.
var (
	packagePendingAnonStructLifts      map[string]*ast.StructType
	packageDeclaredAnonStructLiftNames map[string]string
)

// packageGenericStructLifts holds the unnamed structs that name a type parameter in this conversion's package-level
// generic struct declarations (collectGenericStructLifts), by the expression that declares each; Shapes, the first of
// each shape, for a struct written elsewhere; and Fields, by the declared fields, for an instantiated copy, whose fields
// keep them as their origins. The three are written before the visit and only read during it, so a reader needs no lock; a
// lift's name, which the visit writes, is guarded by packageLock.
var (
	packageGenericStructLifts      map[*ast.StructType]*genericStructLift
	packageGenericStructLiftShapes map[string]*genericStructLift
	packageGenericStructLiftFields map[*types.Var]*genericStructLift
	packageGenericPointerStructs   []*types.Struct // those of a generic pointer type, at the type arguments the package gives it
)

// packageConversionOnlyInterfaceLiterals holds the signature of every non-empty anonymous interface literal this
// conversion's visited files write only as a conversion's target (collectConversionOnlyInterfaceLiterals), the literals
// the conversion itself lifts. Guarded by packageLock.
var packageConversionOnlyInterfaceLiterals map[string]bool

// packageSharedAnonTypes holds the signature of every non-empty anonymous struct and interface this conversion's visited
// files write inside the type of an assertion, a type-switch case or a type argument (collectSharedAnonTypes). Every
// function-local lift of one is published, so the function that makes such a value and the one that asks for its type
// name one C# type. The value is true when an exported declaration names the type too, so that its one lift has to be
// public. Guarded by packageLock.
var packageSharedAnonTypes map[string]bool

// packageAssertedAnonTypes holds the unnamed types that the package's assertions and type switches are written with,
// `v.([]struct{ V T })` (collectSharedAnonTypes).
var packageAssertedAnonTypes []types.Type

// packagePublicMemberAnonTypes holds every anonymous struct and interface that a public member of this package names
// (collectPublicMemberAnonTypes), under its identity: a []types.Type, since an interface that embeds another and one that writes its
// methods out are one Go type with two lifts (sameEmbeds). Guarded by packageLock.
var packagePublicMemberAnonTypes *typeutil.Map

// packagePublicMemberGenericStructs holds the text (liftText) and the shape (genericStructShape) of every anonymous struct
// over type parameters that a public member names. Guarded by packageLock.
var packagePublicMemberGenericStructs map[string]bool

// packagePublicLiftNames holds the package-level lifts this package has DECLARED public: publicized
// (isPublicizedLiftedType) or public by the name rule, and never a function-local lift, which
// localTypeAccess pins internal whatever its name reads. A reuse that needs a public type may take
// a lift named here (liftDeclaredPublic). Guarded by packageLock.
var packagePublicLiftNames map[string]bool

// importedDynamicTypeNames is packageDynamicTypeNames' cross-PACKAGE sibling: each IMPORTED package's
// published GoDynamicTypeLift records (signature -> lifted C# name), keyed by that package's cleaned
// source directory. An importer passing a value to another package's anonymous-interface parameter
// (`func Fail(n interface{ K() string })`) needs the interface the DECLARING package lifted; its own
// registries never hold it. Loaded beside the package's exported aliases (loadImportedTypeAliases);
// guarded by packageLock; reset per package by resetPackageState.
var importedDynamicTypeNames map[string]map[string]string

// importedPublicLiftNames holds, per imported package's cleaned source directory, the names of the
// lifted types its package_info.cs declares PUBLIC (`public partial struct Xᴛ1 {}`). An importer reuses
// only a public lift (importedStructLift); an internal one is CS0122 from another assembly. Loaded beside
// importedDynamicTypeNames; guarded by packageLock; reset per package by resetPackageState.
var importedPublicLiftNames map[string]map[string]bool

// importedValueCloneLiftNames holds, per imported package's cleaned source directory, the public lifts whose record
// carries [GoValueClone]: an array-holding struct that is NOT admitted to inline arrays, since an admitted one copies
// whole and never takes the stamp. importedStructLift reads it to match a reused lift's admission. Loaded beside
// importedPublicLiftNames; guarded by packageLock; reset per package by resetPackageState.
var importedValueCloneLiftNames map[string]map[string]bool

// importedStructLiftTargets maps the code-body name of each imported lift this package reused
// (importedStructLift) to its package-qualified spelling below the root namespace, for a `global using`
// RHS (importedStructLiftTarget). Guarded by packageLock; reset per package by resetPackageState.
var importedStructLiftTargets map[string]string

// importedLiftAdmissionStamps caches, per import path, the inline-array record importedStructLift reads to match a
// reused lift's admission (foreignLiftAdmitted); nil marks a record that could not be read. Guarded by packageLock;
// reset per package by resetPackageState.
var importedLiftAdmissionStamps map[string]*inlineArrayStamp

// liftRecordsRead records, per cleaned source directory, the transitive imports whose lift records
// loadImportLiftRecords has read (or tried to read) from their package_info.cs, so each is read once per package.
var liftRecordsRead map[string]bool

// packageConstraintLiftNames maps a generic type's inline-constraint DECLARATION (constraintLiftKey)
// to its lift, for the methods whose receiver copy of the constraint no signature key may name.
var packageConstraintLiftNames = map[string]string{}

// packageLiftedTypeNames holds every lifted type name (an anonymous struct/interface, or a
// function-local declaration hoisted out of its body) CLAIMED so far by this package's conversion.
// Every lifted type is emitted as a NESTED type of the single `<pkg>_package` partial class, so the
// uniquing scope must be the PACKAGE, not the file: two files that each lift `struct{…}` under the
// fallback name `type` both emitted `Δtype`, and the class then declares it twice — CS0579 on the
// duplicated `[GoType]` attribute plus CS0111/CS0557 on every member go2cs-gen generates for the
// doubled definition (encoding/gob's type.cs vs encoder_test.cs, 32 errors). Reset per
// package/variant by resetPackageState; written under packageLock.
//
// A `[module: GoManualConversion]` file does NOT claim here — its emission is redirected to a
// non-compiled `.cs.auto` review sibling, so a claim would push a REAL file's type name to a higher
// ordinal for a declaration that is never compiled. Those visitors keep the per-file set alone.
var packageLiftedTypeNames hashset.HashSet[string]

// productionLiftedTypeNames pins the lifted type names the PRODUCTION conversion of this package
// already claimed, for the `-tests` INTERNAL variant only: that variant emits its `_test.go` files
// into the SAME `<pkg>_package` class while the production `.cs` on disk are NOT regenerated, so
// those names are immutable and a test-side lift must step around them. Same production-pinned rule
// the Tier-C hoist seed applies to literal fields. Nil
// for a production conversion and for the EXTERNAL variant, whose `<pkg>_test_package` class is a
// separate scope that may reuse the names freely. Installed by convertTestVariant from the seed its
// caller captured before the first variant's resetPackageState.
var productionLiftedTypeNames hashset.HashSet[string]

// productionAliasLiftedTypes maps an anonymous struct/interface TYPE to the package-scope ALIAS
// name the PRODUCTION conversion lifted it under (`type CorpusEntry = struct{…}` → "CorpusEntry").
// Populated for a `-tests` conversion only, by seedProductionAliasLifts, and only for aliases the
// production package_info.cs actually PUBLISHES — the map and the `global using` that makes the
// name resolvable in the test compilation are seeded together, so a name is never rendered without
// its alias. Keyed by go/types identity, which is exact here: production and test variants are
// type-checked in ONE `go/packages` load, so the alias's right-hand side and every test-side
// reference to it are the same *types.Struct. Nil for a production conversion. Guarded by
// packageLock; reset per package/variant by resetPackageState.
var productionAliasLiftedTypes map[types.Type]string

// productionDynamicTypeNames pins the PRODUCTION conversion's OWN packageDynamicTypeNames (a
// purely-anonymous struct/interface's structural signature -> its converter-synthesized lift name,
// e.g. `interface{F()}` -> "ifaceHash_i") for the `-tests` INTERNAL variant, the sibling of
// productionAliasLiftedTypes for the case that registry does not cover: a type with no Go-level
// `type X = ...` alias at all, lifted only because deferredDynamicTypeName/dynamicStructTypeName
// (dynamicTypeOperations.go) minted it a name during production's own conversion. Without this, the
// SAME anonymous type reached from an internal `_test.go` file (export_test.go's whole reason to
// exist) finds no per-file claim and no package-registry entry — packageDynamicTypeNames was reset
// to a fresh map for the test variant's own pass — and falls to a deferred marker that the
// post-barrier resolution ALSO cannot resolve, since production's registrations live only in the
// map resetPackageState already replaced. The result is the raw Go type signature emitted as C#
// (unbuildable) and, on the `-tests` path, the W2b gate failing the whole conversion.
//
// Keyed by structural SIGNATURE, not go/types identity: unlike productionAliasLiftedTypes' exact
// *types.Type keys (safe because production and the test variant share one type-check pass), the
// signature string is what dynamicTypeMarker/lookupDynamicTypeName already key on everywhere else,
// so this registry composes with them without a second identity question. Nil for a production
// conversion and for the EXTERNAL variant (its own separate `<pkg>_test_package` scope has no
// production entries to inherit — an anonymous type it needs was either already lifted under the
// production import's own qualified name or must lift fresh in its own scope). Installed by
// convertTestVariant from the seed its caller captured before the first variant's
// resetPackageState; guarded by packageLock; reset per package/variant by resetPackageState.
var productionDynamicTypeNames map[string]string

// internalTestDynamicTypeNames carries the INTERNAL test variant's purely-anonymous lifts forward to
// the EXTERNAL variant, which is the one case productionDynamicTypeNames above cannot cover: its
// source is production's published records, and a type DECLARED IN AN INTERNAL `_test.go` never
// reaches production's metadata at all.
//
// ⚠ MEASURED SHAPE (2026-09-20, the H10 CONVERT pre-flight's second failing row). Go 1.24's `time`
// declares, in the internal test file `abs_test.go` and at PACKAGE level:
//
//	var InternalTests = []struct{ Name string; Test func(testingT) }{ … }
//
// and the EXTERNAL suite (`package time_test`, time_test.go) ranges over it. The internal variant
// lifts and publishes the element type correctly — `InternalTestsᴛ1`, declared in the bridge class
// and recorded in package_info_internal_test.cs. Then the external variant's resetPackageState
// replaces packageDynamicTypeNames, seedProductionDynamicTypeLifts fills
// productionDynamicTypeNames from production's own package_info.cs — which carries ZERO
// GoDynamicTypeLift records for `time`, because the type is not production's — and the reference
// falls to a deferred marker that the post-barrier resolution cannot resolve either. The emission is
// the raw Go signature at time_test.cs(33), and the W2b gate fails the whole row: one of exactly two
// CONVERT failures across the 228-row H10 population.
//
// The comment on productionDynamicTypeNames says the external variant's anonymous type "must lift
// fresh in its own scope". That is right where the external file WRITES the type, and it cannot
// apply here: the value comes OUT of an internal-test declaration, so a freshly lifted external type
// would be a second C# type for one Go type and nothing would assign to it.
//
// The name is carried BARE. The external emission already brings the bridge class into scope with
// `using static go.<pkg>_internal_test_package;` (time_test.cs:25), which imports its nested types,
// so no qualifier is needed and none is added — one less spelling to keep in step.
//
// Captured in convertTestVariants at the seam where the internal variant's claims are still
// standing, alongside the whiteboxBridgeTypeNames union; deliberately NOT cleared by
// resetPackageState (which runs per VARIANT, and clearing it there would defeat the carry) — it is
// reset per PACKAGE by convertTestVariants before the variant loop. Guarded by packageLock.
var internalTestDynamicTypeNames map[string]string

// testAmbiguousLocalTypeNames holds the SIMPLE type names declared by BOTH `-tests` variant
// classes — the package under test (`<pkg>_package`, production files plus its internal `_test.go`
// files) and the external suite (`<pkg>_test_package`). The merged test metadata files carry a
// `using static` for BOTH classes, so at the file scope where the `[assembly: GoImplement<…>]`
// attributes sit a bare reference to such a name is CS0104-ambiguous (encoding/gob declares Point
// and Vector in codec_test.go AND in example_encdec_test.go / example_interface_test.go). Those
// references are emitted class-qualified instead — see qualifyAmbiguousTestTypeRefs. Session-scoped
// to one `-tests` conversion (computed in convertTestVariants from the two loaded variants, before
// either is converted) and deliberately NOT cleared by resetPackageState;
// nil for every other conversion, so no other emission changes.
var testAmbiguousLocalTypeNames hashset.HashSet[string]

// testDeltaLedTypeNames holds the package-level TYPE names, of either `-tests` variant, whose Go name starts
// with the Δ rename marker. Such a name is emitted as written, so the -tests name sets keyed on Go names read
// its spelling as the Go name and never remove the marker from it (containsEmittedName). Session-scoped to one
// `-tests` conversion, computed in convertTestVariants beside testAmbiguousLocalTypeNames; nil otherwise.
var testDeltaLedTypeNames hashset.HashSet[string]

// testExternalTypeNames holds the TYPE names the external suite's files declare. A record of the external variant that goes
// to the bridge class's unit names these through the test class (metadataOtherTestClass). Session-scoped to one `-tests`
// conversion, computed in convertTestVariants beside testAmbiguousLocalTypeNames.
var testExternalTypeNames hashset.HashSet[string]

// testInternalDeclaredNames holds the package-level names the package under test's internal `_test.go`
// files declare, which its internal-test class (`<pkg>_internal_test_package`) holds and every external
// test file names in a `using static`. A method holder of the external variant writes an own name in
// this set through its own class (usingStaticAlsoDeclares). Session-scoped to one `-tests` conversion,
// computed in convertTestVariants beside testAmbiguousLocalTypeNames, and read only while the external
// variant converts.
var testInternalDeclaredNames hashset.HashSet[string]

// whiteboxInternalTestObjects is the object-identity set contributed by the internal `_test.go`
// half of the one go/packages load. External-variant selector and type rendering consult it when
// export data carries no usable declaration position.
var whiteboxInternalTestObjects map[types.Object]bool

// whiteboxBridgeTypeNames holds the simple TYPE names the white-box bridge declares — the
// declared-name set splitWhiteboxVariantRecords partitions records by. Session-scoped to one
// `-tests` conversion and consulted during emission too, so a generated adapter's reference names
// the anchor class its record will actually land in (whiteboxBridgeDeclaredType); the LIFTED half
// of the set is only claimed as the bridge converts, so that predicate folds in the live lift
// claims while the bridge is the variant under conversion.
var whiteboxBridgeTypeNames hashset.HashSet[string]

// whiteboxBridgeDeclaredNames holds the GO names the white-box bridge class itself declares — its
// internal `_test.go` package-level funcs/vars/consts/types plus its methods, which emit as static
// extension members of the same class. The bridge binds production through
// `using static <pkg>_package`, and C# member lookup stops at the first enclosing type that has
// the name: a bridge member HIDES every same-named production member, `using static` included.
// container/heap's `[GoRecv] Pop(this ref myHeap)` hid `heap_package.Pop(Interface)` outright, so
// the test's own `Pop(h)` bound the extension and failed CS1620 (ref argument). A production
// reference whose name is in this set is emitted production-class-qualified instead. Raw Go names,
// because both sides pass through the same sanitizers; session-scoped and
// nil for every other conversion.
var whiteboxBridgeDeclaredNames hashset.HashSet[string]

// metadataOtherTestClass is the external test class, set only while the external variant's records are written into the
// BRIDGE unit (moveBridgeTypeImplements). That unit does not import the class, so a record there names the suite's own
// types through it.
var metadataOtherTestClass string

// metadataAnchorLocalTypes reports whether the anchored metadata file being written treats its
// anchor class as the LOCAL type scope — true for the reference test models (the production class
// is a referenced assembly there), false for the recompile model's anchored writes (the production
// class is compiled into the same assembly and keeps the historical local qualification).
var metadataAnchorLocalTypes bool

// metadataAnchorClassPrefix is the fully-qualified class the metadata file currently being WRITTEN
// anchors to — `go.encoding.gob_package` for package_test_info.cs, `go.encoding.gob_test_package`
// for package_info_external_test.cs. It is a property of the FILE, not of the variant doing the
// writing: the external variant merges into package_test_info.cs too, and a bare local reference
// there still means the production class (the same invariant the B4/B5 record split is built on).
// Empty outside those writes, where the current package's own class is the anchor.
var metadataAnchorClassPrefix string

// packageManualTypeNames records the CONVERTED names of this package's manually-converted
// types (see manualTypeOperations.go), collected as visitTypeSpec skips their declarations.
// Consumed by the GoImplicitConv attribute emission, which must not reference the skipped
// auto forms (the *_impl.cs declares any conversion operators the call sites need). Guarded
// by packageLock.
var packageManualTypeNames map[string]bool

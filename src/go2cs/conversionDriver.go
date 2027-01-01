// conversionDriver.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// This file owns the per-conversion DRIVER: given one resolved input (a single .go file or a
// package directory) and the options that describe what to do with it, processConversion runs the
// whole pipeline — load types, run the analysis passes, visit each file, then write the package
// metadata and project scaffolding.
//
// It is the layer between main() (which decides WHAT to convert, possibly hundreds of times) and
// the visit*/conv* files (which decide how one syntax node becomes C#). Read this first to see the
// order the passes run in and why.

package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/ritchiecarroll/hashset"
	"golang.org/x/tools/go/packages"
)

// goModCache memoizes goModCacheDir's resolution; tests pin it directly to point the module-cache
// classification at a fixture root. goModCacheMu guards the resolution: the per-file escape-analysis
// workers reach goModCacheDir at once.
var (
	goModCache   string
	goModCacheMu sync.Mutex
)

// goModCacheDir returns the Go module cache root (GOMODCACHE), resolved once: the environment
// override first, then `go env`, falling back to Go's default (defaultGoModCache)
// (main() has normalized the GOPATH environment variable by the time any conversion runs).
func goModCacheDir() string {
	goModCacheMu.Lock()
	defer goModCacheMu.Unlock()

	if goModCache != "" {
		return goModCache
	}

	if goModCache = os.Getenv("GOMODCACHE"); goModCache != "" {
		return goModCache
	}

	if dir, err := getGoEnv("GOMODCACHE"); err == nil && dir != "" {
		goModCache = dir
		return goModCache
	}

	goModCache = defaultGoModCache(os.Getenv("GOPATH"), userHomeDirOrEmpty())

	return goModCache
}

// loadedPackageIsAt reports whether the load produced exactly the package that lives at dir. Used to
// confirm that an import-path load landed on the directory the convert-set entry names, since the
// output path is derived from that directory. Comparison is case-insensitive on Windows, matching
// isPathUnder's treatment of the same paths.
func loadedPackageIsAt(pkgs []*packages.Package, dir string) bool {
	for _, pkg := range pkgs {
		if pkg.Dir == "" {
			continue
		}

		if pkg.Dir == dir {
			return true
		}

		if runtime.GOOS == "windows" && strings.EqualFold(pkg.Dir, dir) {
			return true
		}
	}

	return false
}

// loadsPackageSubtree reports whether processConversion loads the input directory's whole subtree
// ("./...") rather than the single package it was handed. See the call site for why a GOROOT input
// is excluded even when it is also a GOPATH one.
//
// GOROOT is tested with isPathUnder rather than a string prefix deliberately: filepath.Rel compares
// path ELEMENTS (case-insensitively on Windows, exactly on Unix), so a sibling directory whose name
// merely begins with the GOROOT spelling is not "under" it and keeps the GOPATH behavior it had.
func loadsPackageSubtree(inputFilePath string, options Options) bool {
	if options.recurse || isPathUnder(inputFilePath, options.goRoot) {
		return false
	}

	return strings.HasPrefix(strings.ToLower(inputFilePath), strings.ToLower(options.goPath))
}

// processConversion converts ONE resolved input — a single .go file or a package directory — into
// C# at outputFilePath. It returns an error only for a PACKAGE LOAD failure, which is the one
// failure mode that belongs to the input rather than to the environment: a batch driver
// (ModuleConverter, StdLibConverter) records the package as failed and converts the rest, while a
// single-package caller (main) reports it and exits. Everything after the load still exits on
// failure — those are I/O faults on the output tree, not a property of the package being converted.
func processConversion(inputFilePath string, isDir bool, outputFilePath string, options Options) error {
	var err error

	// The writers that take no Options read the census's write-everything setting from here (incrementalWrites.go).
	alwaysWriteSources.Store(options.alwaysWriteSources)

	cfg := &packages.Config{
		Mode:       packages.LoadAllSyntax,
		Dir:        inputFilePath,
		BuildFlags: options.loaderBuildFlags(),
	}
	cfg.ParseFile = parseFor(cfg)

	targetParts := strings.Split(options.targetPlatform, "/")

	if len(targetParts) != 2 {
		log.Fatalf("Invalid target platform format: %s\n", options.targetPlatform)
	}

	keepViewFilesOf(options.targetPlatform)

	// Two separate KEY=VALUE entries — matching stdLibConverter/moduleConverter. The old
	// single-token form (`"GOOS=%s", "GOARCH=%s"` through ONE Sprintf) set an env var
	// literally named `"GOOS` that the go command ignored, so -platforms never reached
	// the loader here: it loaded host-platform files while the converter's filename
	// filter used the requested platform, silently dropping BOTH platforms' constrained
	// files from a cross-platform conversion.
	//
	// GOTOOLCHAIN=local pins the loader to the toolchain GOROOT names, and it is a REFUSAL mechanism
	// rather than a convenience. Under the default `auto`, the go command re-execs whichever toolchain
	// the module found by walking up from cfg.Dir asks for (getGoEnvFrom documents this) and REWRITES
	// GOROOT in the re-exec'd process: measured 2026-09-13, an exported GOROOT of go1.23.12 with that
	// tree's bin first on PATH came back as go1.24.7, announcing `go: downloading go1.24.7`. For a
	// general tool, agreeing with the switch is right. For a converter of a PINNED standard library it is
	// not: a switch means the emission came from a release nobody chose, and the pin exists to PREVENT
	// one rather than to follow it. With `local` a go.mod asking for a newer toolchain refuses loudly and
	// names both versions, which is the good failure; a stdlib load inside a GOROOT `src` directory
	// carries no such line, so ordinary runs are unaffected. (COORD ruling `bc59c619d`. If a real stdlib
	// load is ever found to need `auto`, that is a finding to post, not a reason to drop the pin quietly.)
	cfg.Env = converterLoaderEnv(fmt.Sprintf("GOOS=%s", targetParts[0]), fmt.Sprintf("GOARCH=%s", targetParts[1]),
		"GOTOOLCHAIN=local")

	// -cgo makes this load, and only this one, cgo-on: the loader pin made explicit (PLAN-cgo-interop §11.1). Last,
	// so it wins; checkCgoFlag has already refused an environment asking for the opposite.
	if options.parseCgoTargets {
		cfg.Env = append(cfg.Env, "CGO_ENABLED=1")

		// A test's checked-in cmd/cgo output loads as plain files, cgo-off (cgoRoute.go, cgoOfflineTrees). The cgo tag
		// is set by hand, so the load still selects a plain file under //go:build cgo, as a cgo-on load does, while
		// an import "C" source stays out.
		if cgoOfflineTrees {
			cfg.Env = append(cfg.Env, "CGO_ENABLED=0")
			cfg.BuildFlags = cgoOfflineBuildFlags(options)
			cfg.Overlay = map[string][]byte{
				filepath.Join(options.goRoot, "src", "runtime", "cgo", "go2cs_incomplete.go"): []byte(cgoIncompleteOverlay),
			}
		}
	}

	// A MODULE-CACHE package is loaded from the MAIN MODULE's directory, by import path — not from
	// its own directory, by path. The distinction is not stylistic: the go command treats the module
	// whose go.mod it finds by walking up from cfg.Dir as the MAIN module, and a cache directory is
	// not one. Promoting a dependency's go.mod to main-module status activates directives that are
	// authoritative only there, and a published module zip routinely carries ones that are vestigial
	// outside the source repo they were written for:
	//
	//   - `replace` (issue #33) — `go.opentelemetry.io/otel`'s go.mod says `replace
	//     go.opentelemetry.io/otel/trace => ./trace`, correct in the monorepo where that is a sibling
	//     directory. The zip EXCLUDES it (trace is its own module), so in the cache the go command
	//     reports "replacement directory ./trace does not exist", `otel/trace` never loads, its
	//     types.Package comes back empty-named, and go/types reports `could not import
	//     go.opentelemetry.io/otel/trace (invalid package name: "")` at every use site — untyping
	//     189 of the 244 packages in that one module. A `replace` is honored ONLY in the main module,
	//     so loading from the app's directory ignores it, which is the correct semantics.
	//   - `go.work` (issue #32) — the cloud.google.com/go monorepo ships one listing ~200 sibling
	//     modules that are not in the cache, and the load failed with "cannot load module ../<sibling>
	//     listed in go.work file".
	//
	// Loading from the main module resolves the package exactly as the app's own build does, which is
	// also how ModuleConverter.loadClosure discovered it in the first place. The go command never
	// enters the dependency's directory, so BOTH families above are structurally out of reach rather
	// than each needing its own gate.
	//
	// The GOWORK=off gate stays for every load that must still run from inside the cache — a
	// single-package conversion has no main module to borrow a context from.
	loadPattern := inputFilePath
	inModuleCache := isPathUnder(inputFilePath, goModCacheDir())
	fromMainModule := (inModuleCache || inSuppliedModule(inputFilePath)) && options.recurse && options.mainModuleDir != "" && options.packageImportPath != ""

	if fromMainModule {
		cfg.Dir = options.mainModuleDir
		loadPattern = options.packageImportPath
	} else if inModuleCache {
		cfg.Env = append(cfg.Env, "GOWORK=off")
	}

	var pkgs []*packages.Package

	// Under -recurse, ModuleConverter drives conversion one package at a time and passes the exact
	// package dir; load only THAT package (never "./...", which would additionally pull in and
	// re-convert sibling sub-packages — each is already its own convert-set entry, including
	// read-only module-cache packages that must route to the recurse-output pkg tree individually). Outside
	// recurse, a GOPATH input keeps the "./..." subtree behavior unchanged.
	//
	// ⚠ "each is already its own convert-set entry" is the clause that has to be READ rather than
	// assumed. It holds for a GOPATH tree and for every package -stdlib queues, and it is FALSE for
	// exactly the sub-packages `go list std` leaves out. At CGO_ENABLED=0 that is runtime/cgo —
	// buildable when named, absent from `std`, not queued then (stdLibPartialPackages), and so never skipped — so a
	// subtree load CONVERTED it, and a package the convert set never had entered the corpus through
	// a door meant only to RE-open one: nine .cs written under runtime's own conversion, out of
	// dependency order, with nothing in the run log naming the package.
	//
	// A GOROOT input is therefore excluded outright (loadsPackageSubtree): the standard library's
	// sub-packages are the convert set's business, never a subtree walk's. The two roots are NOT
	// disjoint, which is why this stayed invisible — a GOTOOLCHAIN-installed toolchain lives at
	// $GOPATH/pkg/mod/golang.org/toolchain@<version>, so on such a box EVERY stdlib package is also
	// a GOPATH input and every one of them loaded its subtree, while on a box with an ordinary GOROOT
	// install the branch never fired at all. The same command emitted a different corpus on the two
	// boxes, and neither run said so. (C2 mailbox 1257a20bad; COORD ruling 3d0c7cd5d.)
	// -cgo converts for the host's own target, or for another when CC names its C compiler (cgoRoute.go, R3): a target
	// without one is refused before the load, naming both sides.
	if options.parseCgoTargets && !cgoOfflineTrees {
		if err := cgoHostTarget(cgoLoad{env: cfg.Env, dir: cfg.Dir}, options.targetPlatform); err != nil {
			reportDiagnostic("-", diagnosticCgoRefused, err.Error())
			log.Fatalf("Refusing to convert: %s\n", err)
		}
	}

	if own := options.closure.packageToConvert(options.packageImportPath, inputFilePath, cfg); own != nil {
		pkgs = []*packages.Package{own}
	} else if loadsPackageSubtree(inputFilePath, options) {
		pkgs, err = loadPackages(cfg, "./...")
	} else {
		pkgs, err = loadPackagesOf(options.packageImportPath, cfg, loadPattern)
	}

	// An import path resolves through the main module's version selection, so it MUST land on the
	// directory the closure was built from — the same selection produced both. If it somehow does
	// not, the output would be written for one package under another's path, silently; fall back to
	// the directory load rather than emit that. Defensive, and it has never been observed to fire.
	if fromMainModule && err == nil && !loadedPackageIsAt(pkgs, inputFilePath) {
		showWarning("Import path %q resolved away from %q; re-loading that directory directly", options.packageImportPath, inputFilePath)

		cfg.Dir = inputFilePath
		cfg.Env = append(cfg.Env, "GOWORK=off")
		pkgs, err = loadPackages(cfg, inputFilePath)
	}

	resetStructTwinFields()

	// A package that loads WITH errors still converts, best-effort — but say so, and name it. Every
	// expression downstream of one of these errors is left untyped by go/types, so the emitted C# for
	// that region cannot compile no matter how the converter behaves; the surrounding declarations
	// convert normally. Under -recurse this line is the only account of WHY a package's output is
	// degraded, and it scrolls past among hundreds of packages, so it has to identify itself rather
	// than print a bare "Errors:" (issue #33).
	for _, pkg := range pkgs {
		if len(pkg.Errors) > 0 {
			log.Print(remapCopiedPaths(fmt.Sprintf("WARNING: %s did not fully type-check; converting best-effort — code depending on the following is emitted untyped: %v. Go does not compile this package either, with the build tags and the cgo setting of this run", pkg.PkgPath, pkg.Errors)))

			for _, loadError := range pkg.Errors {
				reportDiagnostic(loadError.Pos, loadErrorCode(loadError.Kind), loadError.Msg)
			}

			recordUntypedOperands(pkg)

			// Named by the invalid-type gate if a type this package could not resolve reaches the emission (invalidTypeGate.go).
			recordInvalidTypeContext(pkg)
		}
	}

	// A load failure is a property of THIS package (a dependency with a missing go.sum entry, a
	// toolchain the module requires but the host lacks, a broken import), so it is returned rather
	// than fatal: under -recurse a single unloadable third-party package used to abort the entire
	// run, discarding every package still queued behind it.
	if err != nil {
		return fmt.Errorf("failed to parse files in directory %q: %w", inputFilePath, err)
	}

	// `&(*r).c` becomes `&r.c`, range-over-func loops direct calls, `(o.Read)()` is `o.Read()` and `type T (B)` is
	// `type T B`, on the syntax itself, before anything below reads a body or a declaration (normalizeLoadSyntax).
	rangeFuncLoad := normalizeLoadSyntax(pkgs, pkgs)

	for _, pkg := range pkgs {
		reportRangeFuncKept(pkg.PkgPath, rangeFuncLoad[pkg])

		// Keep production reference spelling stable between ordinary and -tests conversion:
		// go/packages omits `_test.go` from this production package, so cheaply scan the
		// build-selected in-package test files for declarator names before collision analysis.
		// This is package-local (important for ./... loads) and reads no test dependencies.
		siblingSignals := collectSiblingTestSignals(pkg.Dir, pkg.Name, options)
		siblingTestAddressedGlobalNames = siblingSignals.addressedGlobalNames
		siblingTestMethodValues = siblingSignals.methodValues
		siblingTestPublicizedTypeNames = siblingSignals.publicizedTypeNames
		hasSiblingInternalTestFiles = siblingSignals.hasInternalTests
		mainTestScopeNames, mainTestDotImport, mainTestMethodTypes = siblingSignals.scopeNames, siblingSignals.dotImport, siblingSignals.methodTypes
		options.testFriendAssembly = hasSiblingInternalTestFiles

		// Reset package level variables and capture the per-package inputs (packageDoc,
		// importPackageDirs) — shared with the test-conversion path, see packageStateOperations.go
		// PER PACKAGE, deliberately NOT inside resetPackageState: that runs per VARIANT, and a
		// registry whose whole job is to span the variants of one package cannot be cleared at
		// that boundary (the same reason whiteboxBridgeTypeNames is reset where it is). Measured:
		// with the reset one level too low, embed/internal/embedtest's tests csproj carried FIVE
		// EmbeddedResource items — the external half's — and every file the internal half's three
		// embed.FS variables name was missing from the assembly.
		resetEmbedTargets()
		resetPackageState(pkg)

		// The load-scoped caches empty once, here, before the route pre-pass (prepareShapeWitness) and every
		// analysis below can fill them, so the whole root shares their first answers (resetLoadScopedCaches).
		resetLoadScopedCaches()

		files := []FileEntry{}
		unmarkedFileCount := 0
		var handOwnedTypeNames map[string]bool // the package's C# type names, read at its first hand-owned file
		fset := pkg.Fset
		packageTypes := pkg.Types
		info := pkg.TypesInfo

		packageInputPath := inputFilePath
		packageOutputPath := outputFilePath

		if len(pkg.Dir) > 0 && pkg.Dir != packageInputPath {
			// Adjust output path if the input is a subdirectory of the package directory
			subPath := strings.Replace(pkg.Dir, packageInputPath, "", 1)
			packageOutputPath = filepath.Join(packageOutputPath, subPath)
			packageInputPath = pkg.Dir
		}

		// Refuse a selected cgo source BEFORE any project file is written: the package cannot be
		// converted faithfully, and a refused conversion should leave the output tree untouched.
		paired, skippedGenerated := syntaxSourceFiles(pkg)

		// Under -cgo, a package holding cmd/cgo's output converts through the cgo route, or is refused there with
		// each C use outside Phase 2's set, before anything is written (cgoRoute.go).
		var route *cgoRoute

		if options.parseCgoTargets {
			var routeErr error

			// A route refusal goes through refusePackage: fatal for a single package, skipped and named under -recurse.
			if route, routeErr = planCgoRoute(pkg, options, cgoLoad{env: cfg.Env, dir: cfg.Dir}); routeErr != nil {
				return refusePackage(options, diagnosticCgoRefused, routeErr)
			}
		}

		var err error

		if route != nil {
			paired, skippedGenerated = route.trees, nil
		} else {
			err = refuseSelectedCgoSources(pkg, paired)

			if err == nil {
				err = refuseCgoOnlyPackage(pkg, options.targetPlatform, options.buildTags, cfg.Dir, options.goRoot)
			}
		}

		if err != nil {
			var refusal *cgoSourceRefusal

			if errors.As(err, &refusal) {
				// Under -cgo the package still converts to nothing, but the refusal first says what Phase 1 read.
				if options.parseCgoTargets && !refusal.excluded {
					refusal.recognized = cgoRecognitionSummary(pkg.Types, pkg.Fset, pkg.Syntax, pkg.GoFiles)
				}

				for _, position := range refusal.imports {
					reportDiagnostic(position.String(), diagnosticCgoRefused, refusal.diagnostic())
				}
			}

			// Fatal for a single package; under -recurse the package is skipped and the run goes on (recurseRefusal.go).
			return refusePackage(options, diagnosticCgoRefused, err)
		}

		// Under -recurse -cgo, a package importing a std package Go builds from different files with cgo on is refused:
		// the go.* packages are the standard library converted cgo-off (R5, cgoRecurseStd.go).
		if options.parseCgoTargets && options.recurse {
			divergent, err := cgoDivergentStdPackages(cgoLoad{env: cfg.Env, dir: cfg.Dir}, options.targetPlatform)

			if err == nil {
				err = refuseCgoDivergentStdImports(pkg, divergent)
			}

			if err != nil {
				return refusePackage(options, diagnosticCgoRefused, err)
			}
		}

		// A package that converts and cannot run, refused by its path with the way out (unsupportedModule.go).
		if refusal := refuseUnsupportedPackage(pkg); refusal != nil {
			refusal.report()
			return refusePackage(options, diagnosticUnsupportedPackageRefused, refusal)
		}

		// The narrow shape witness (shapeWitness.go): select its declarations into package state FIRST, so every proxy
		// route and refusal below declines a witnessed position, and refuse what the current stage cannot place.
		routeProbeOptions = options

		if refusal := prepareShapeWitness(pkg); refusal != nil {
			refusal.report()
			return refusePackage(options, diagnosticShapeWitnessRefused, refusal)
		}

		// Refuse, before any file is written as well, an instantiation whose constraint proxy could not
		// forward its constraint without breaking Go's aliasing (constraintProxyForwarding.go).
		if refusal := refuseUnforwardableConstraintProxies(pkg); refusal != nil {
			// Under -warn GO2CS2002 each site is a WARNING, recorded for package_info.cs, and the conversion goes on:
			// go2cs-gen emits the unforwardable method as a forwarder that panics with the refusal text (warnOption.go).
			if options.warnCodes[diagnosticProxyRefused] {
				recordDowngradedRefusals(diagnosticProxyRefused, refusal.sites)
			} else {
				refusal.report()
				return refusePackage(options, diagnosticProxyRefused, refusal)
			}
		}

		// ...and a pointer type argument the NON-self constraint proxy cannot carry (nonSelfConstraintProxyRefusals.go).
		if refusal := refuseNonSelfConstraintProxies(pkg); refusal != nil {
			refusal.report()
			return refusePackage(options, diagnosticNonSelfProxyRefused, refusal)
		}

		// ...and a manual-type conversion of a pointer receiver, which has no box to pass
		// (manualTypeReceiverRefusal.go).
		if refusal := refuseManualTypeReceiverOperands(pkg, options.targetPlatform); refusal != nil {
			refusal.report()
			return refusePackage(options, diagnosticManualTypeReceiverRefused, refusal)
		}

		// ...and a []*T handed as an element-wise copy to a callee that may write the slice
		// (sliceWideningWriteRefusals.go). Last, so the gates above refuse exactly as before.
		if refusal := refuseSliceWideningWrites(pkg); refusal != nil {
			refusal.report()
			return refusePackage(options, diagnosticSliceWideningRefused, refusal)
		}

		// ...and a conversion to an interface whose unexported method the value meets only through a method promoted from
		// another package that its adapter cannot call (foreignUnexportedPromotionRefusal.go).
		if refusal := refuseForeignUnexportedPromotions(pkg); refusal != nil {
			refusal.report()
			return refusePackage(options, diagnosticForeignUnexportedPromotionRefused, refusal)
		}

		// ...and a struct .NET cannot load, one reaching itself through another struct and a generic struct, which
		// would throw TypeLoadException the first time the package loads (structLoadCycleRefusal.go).
		if refusal := refuseStructLoadCycles(pkg); refusal != nil {
			refusal.report()
			return refusePackage(options, diagnosticStructLoadCycleRefused, refusal)
		}

		// ...and a defined type over another package's alias of a func or struct type whose literal cannot be
		// written here, in the alias's place (aliasTargetLiteral.go, definedOverAliasTargetRefusal.go).
		writeAliasTargetLiterals(pkg)

		if refusal := refuseDefinedOverAliasTargets(pkg); refusal != nil {
			refusal.report()
			return refusePackage(options, diagnosticDefinedOverAliasTargetRefused, refusal)
		}

		// ...and a defined type over a named interface whose `using` alias would need type parameters
		// (genericDefinedInterfaceRefusal.go).
		if refusal := refuseGenericDefinedInterfaces(pkg); refusal != nil {
			refusal.report()
			return refusePackage(options, diagnosticGenericDefinedInterfaceRefused, refusal)
		}

		// ...and an assembly function go2cs forwards to a managed body, declared with another signature than
		// that body answers (asmForwardBodies.go).
		if refusal := refuseAsmForwardSignatures(pkg); refusal != nil {
			refusal.report()
			return refusePackage(options, diagnosticAsmForwardSignatureRefused, refusal)
		}

		// ...and an identifier spelled with a marker letter go2cs writes into generated names, or a Δ name equal to
		// one it generates here (markerGlyphRefusal.go).
		if refusal := refuseMarkerGlyphIdentifiers(pkg); refusal != nil {
			refusal.report()
			return refusePackage(options, diagnosticMarkerGlyphIdentifierRefused, refusal)
		}

		// Not a refusal: the conversions Go makes between a type parameter and its func type are written into the syntax here, ahead
		// of what reads it (funcTypeParams.go).
		makeFuncTypeParamConversionsExplicit(pkg)

		// ...and a write through `(*unsafe.Pointer)(unsafe.Pointer(p))` whose converted conversion is a box over a copy, which
		// would lose the write (unsafeSlotWrite.go).
		if refusal := refuseUnsafeSlotWrites(pkg); refusal != nil {
			refusal.report()
			return refusePackage(options, diagnosticUnsafeSlotWriteRefused, refusal)
		}

		// Which structs hold their arrays inline (inlineArrayAdmission.go): decided once, from the package's non-test
		// files, before any file emits. A reinterpret chain whose sides disagree keeps its admitted side out under the
		// automatic rule (GO2CS2009) and refuses the package when forced (GO2CS2010).
		packageInlineAdmission = computeInlineArrayAdmission(pkg.Syntax, pkg.Fset, pkg.Types, pkg.TypesInfo, pkg.Dir, options)
		packageInlineArrayRecords = inlineArrayStampRecords(packageInlineAdmission, inlineArrayMode(pkg.Types.Path(), pkg.Dir, options))
		packageForeignStructs = collectForeignStructs(pkg.Syntax, pkg.TypesInfo, pkg.Types)
		packageValueDecodeSites = collectValueDecodeSites(pkg.Syntax, pkg.TypesInfo, packageInlineAdmission)
		packageCgoStructIndexSites = collectCgoStructIndexSites(pkg.Syntax, pkg.TypesInfo)

		if err := reportInlineArrayAdmission(packageInlineAdmission); err != nil {
			return refusePackage(options, diagnosticInlineArrayMixedPair, err)
		}

		// A struct found through a slice of an array in it (heldArraySlices.go): after the inline arrays, which need nothing of it.
		sliceHeldArraysThroughTheirPointers(pkg)

		// A WARNING, never a refusal: a type argument that meets its constraint only as a closed pair (closedCarrier.go).
		warnClosedCarrierTypeArguments(pkg)

		var projectName, projectFileName, projectFileContents string
		projectName, packageNamespace = getProjectName(packageInputPath, options)
		packageNamespace = namespaceWithDirectorySegment(packageNamespace, pkg.PkgPath, pkg.Name, pkg.Dir)
		currentPackageGorootVendored = isGorootVendoredDir(packageInputPath, options.goRoot)
		packageHoistsLiterals = literalsHoistedFor(packageInputPath, options)

		if projectFileName, projectFileContents, err = prepareProjectFiles(projectName, packageNamespace, packageOutputPath); err != nil {
			// The package's first write (its directory and icon) fails the package as a later write does; none of its
			// sources is written yet, so nothing is restored. Until 2026-12-11 this was fatal.
			return &outputWriteError{pkg.PkgPath, fmt.Errorf("failed to write project files for directory \"%s\": %w", packageOutputPath, err)}
		} else {
			// A selected cgo source never reaches here (refused above, before any file is written), so
			// what remains is a toolchain-GENERATED file that is not a cgo intermediate. Its content
			// has no C# conversion; say so per file, since this line is the only account of why the
			// emitted package lacks it.
			for _, skippedPath := range skippedGenerated {
				showWarning("Skipping generated file %q: not among package %s's plain Go sources (a toolchain-generated intermediate has no C# conversion); the package converts best-effort without it", skippedPath, pkg.PkgPath)
			}

			for _, pair := range paired {
				file, path := pair.file, pair.path

				// cfg.Dir is the directory the loader ran the go command in, so it is also the
				// directory whose GOTOOLCHAIN resolution decides which Go release tags the
				// constraint re-check must agree with. A tree cmd/cgo wrote (the cgo route's) is not
				// re-checked: go list selected its import "C" source under these constraints already,
				// and on a real host its file is a build-cache name with no .go suffix, which the
				// file-name check refuses, so the re-check would drop every one of them silently. A package's
				// portable files were chosen for another processor than the target (portableFiles.go).
				if pair.output == "" && !pair.bindings && portablePackages[pkg.PkgPath] == nil {
					// A plain file a cgo-on load selected was selected under the cgo tag, so the re-check carries it:
					// without it a file under //go:build cgo is dropped here with exit 0, and what it declares dangles.
					// The key is the LOAD (cgoOnLoad), not the route: a package with no import "C" has such files too.
					tags := options.buildTags

					if cgoOnLoad(options, cfg.Env) {
						tags = append(append([]string{}, options.buildTags...), "cgo")
					}

					if match, err := CheckBuildConstraints(path, options.targetPlatform, tags, cfg.Dir); err != nil {
						showWarning("Failed to evaluate build constraints for file \"%s\": %s", path, err)
					} else if !match {
						// Skipping file due to non-matching build constraints
						continue
					}
				}

				// See if output already exists and has been marked as manually converted. The
				// probe follows layout L3's routing (platformLayout.go): a hand-owned file of an
				// L3 package lives in the per-GOOS folder its emission does, so asking flat would
				// miss the marker and convert over it.
				outputFileName := platformLayoutPath(packageOutputPath, options.targetPlatform,
					goFileOutputStem(path)+".cs")

				if pair.output != "" {
					outputFileName = platformLayoutPath(packageOutputPath, options.targetPlatform, pair.output+".cs")
				} else if pair.bindings {
					outputFileName = route.bindingsPath(packageOutputPath, pkg.Name)
				}

				if !isDir && isSingleFileInput(path, options) {
					outputFileName = options.singleFileOutput
				}

				manualConv, err := containsManualConversionMarker(outputFileName)

				// An output file the check cannot read fails this package before it writes any source, as a write failure
				// does (outputWriteError); until 2026-12-11 it was fatal, ending a -stdlib or -recurse run here.
				if err != nil {
					return &outputWriteError{pkg.PkgPath, fmt.Errorf("failed to check for manual conversion in file \"%s\": %w", outputFileName, err)}
				}

				if !manualConv {
					entry := newFileEntry(file, path, false)
					entry.outputBase, entry.cgoBindings = pair.output, pair.bindings
					files = append(files, entry)
					unmarkedFileCount++
				} else if isDir {
					// Manually-converted destination: the hand-owned `.cs` is never overwritten,
					// but the source .go MUST stay in the convert set, in pkg.Syntax order — its
					// analysis and visit feed package-wide emission state that sibling files depend
					// on (anonymous-struct lifts, package-var registrations, escape/addressed-global
					// analysis, imports, init/temp-var numbering). Only the file's EMISSION is
					// redirected, to the non-compiled `<name>.cs.auto` review sibling (see the
					// file-visit loop below). Dropping the visit entirely corrupted every sibling
					// file of a seeded reconvert: raw Go `struct{...}` text where a lifted type
					// name belongs, and package-var assignments re-declared as shadowing locals.
					if handOwnedTypeNames == nil {
						handOwnedTypeNames = csharpDeclaredTypeNames(packageOutputPath, options.targetPlatform)
					}

					entry := newFileEntry(file, path, true)
					entry.handOwnedTypeNames = handOwnedTypeNames
					files = append(files, entry)
				}
			}
		}

		if unmarkedFileCount == 0 {
			if len(files) > 0 {
				// FULLY hand-owned package: nothing to (re)convert normally — the .csproj,
				// package_info.cs and package_init.cs stay hand-owned too — but still emit the
				// `.cs.auto` review siblings. Run the whole-package analyses the sibling
				// conversion depends on first — safe, since every package-level global they and
				// the sibling visits mutate is reset at the top of the next package iteration.
				performNameCollisionAnalysis(pkg)
				collectCaptureModeMethods(pkg)
				collectTypeSpecRHS(pkg)
				collectHoistedLiterals(files, packageTypes, info, options.targetPlatform, nil, true)
				collectHandOwnedDecls(files, packageTypes, info, options.targetPlatform)
				collectMovedInitVars(fset, packageTypes, info, pkg.Syntax)
				collectPackageLevelLiteralStructFieldTypes(files, packageTypes, info)
				collectPendingPackageAnonStructLifts(files, info)
				collectConversionOnlyInterfaceLiterals(files, info)
				collectUnitedInterfaces(files, info, packageTypes)
				collectPublicizedTypes(packageTypes, fset)
				collectSharedAnonTypes(files, info, packageTypes)
				collectPublicMemberAnonTypes(packageTypes, fset)

				// ж-box A1: the ref-lowering classification runs in the hand-owned-sibling driver
				// too (the three-driver rule, DESIGN-zh-box-reduction §3.5) — analysis only, no
				// emission reads it; -debug surfaces the census.
				performRefLoweringAnalysis(files, packageTypes, info, options)

				autoFileNames := emitAutoConversionSiblings(files, fset, packageTypes, info, map[*ast.Ident]string{}, map[string]*types.Var{}, packageOutputPath, options)

				// UN-FREEZE this package's METADATA. Until now the `continue` below skipped
				// writeProjectFile/writePackageInfoFile entirely, so the four packages whose
				// every production file is marked -- crypto/internal/boring/bcache,
				// internal/concurrent, internal/godebug, internal/weak -- carried a `.csproj`
				// and `package_info.cs` that NO conversion ever re-emitted. Their frozen
				// `<ImportedTypeAliases>` block then aged against its own dependencies: at Go
				// 1.24 `internal/abi.MapType` splits into OldMapType/SwissMapType, so the stale
				// `abi`-MapType alias becomes a CS0426 in a file nothing regenerates
				// (CENSUS-h6-handown-package-aliases.md, 2026-09-08 amendment). Re-minting here
				// makes every future release hop carry these four along with the rest.
				//
				// The hand-owned `.cs` files are still never overwritten -- ONLY the metadata is
				// re-minted, from the analyses the sibling emission above has just run.
				// `projectFileName`/`projectFileContents` come from prepareProjectFiles earlier
				// in this same iteration, and `projectImports` is filled by the union inside
				// emitAutoConversionSiblings (added with this change -- without it the emitted
				// .csproj would carry NO ProjectReferences at all).
				// recordSamePackageImplements is DELIBERATELY not run here. The normal path calls
				// it with the package's globalIdentNames/globalScope; this path has neither --
				// emitAutoConversionSiblings above passes EMPTY maps inline -- so calling it here
				// would record against empty global state rather than record nothing. Whether any
				// of the four packages loses a [GoImplement] record it previously carried is a
				// question for the two-seeded diff to answer, not for this comment to assume.
				options.inputDigest = moduleInputDigest(projectFileName, fset, files, packageOutputPath, route.digestHeader(), options)

				if err = writeProjectFile(projectFileName, projectFileContents, packageOutputPath, packageTypes, options); err != nil {
					restoreUnchangedMarkedSources(autoFileNames)
					return &outputWriteError{pkg.PkgPath, fmt.Errorf("project file \"%s\": %w", projectFileName, err)}
				}

				if err := collectPublishedRefVerdicts(pkg, packageOutputPath); err != nil {
					// The siblings' remembered record is process-wide and first-wins, so clear it on this return too
					// (review, 2026-11-19). Not a defer: this branch runs once per package inside the package loop.
					restoreUnchangedMarkedSources(autoFileNames)
					return err
				}

				if err := writePackageInfoFile(packageInfoPath(packageOutputPath, isDir, options), !isDir); err != nil {
					restoreUnchangedMarkedSources(autoFileNames)
					return &outputWriteError{pkg.PkgPath, err}
				}

				// The siblings' deferred pointer-adapter markers resolve now that the GoImplement records are final, as
				// the normal path does after its own writePackageInfoFile. This path wrote its siblings before the
				// records, and until 2026-11-19 never ran this pass: internal/godebug's sibling kept the marker for
				// `v.bisect.Stack(&stderr)` (runtimeStderr through bisect.Writer, pointer receiver). Then both marker
				// passes have run, so an unchanged sibling gets its previous time back (incrementalWrites.go).
				resolveAdapterNameMarkers(append(slices.Clone(autoFileNames), packageInfoPath(packageOutputPath, isDir, options)))
				restoreUnchangedMarkedSources(autoFileNames)
			} else {
				showMessage("Skipping conversion: no target Go source files found for conversion in input path \"%s\"", packageInputPath)
			}

			continue
		}

		globalIdentNames := make(map[*ast.Ident]string)
		globalScope := map[string]*types.Var{}

		// Perform name collision analysis
		performNameCollisionAnalysis(pkg)

		// Pre-process all global variables in package
		for _, fileEntry := range files {
			performGlobalVariableAnalysis(fileEntry.file.Decls, info, globalIdentNames, globalScope)

			if options.showParseTree {
				ast.Fprint(os.Stdout, fset, fileEntry.file, nil)
			}
		}

		// Package-wide, computed once and shared by every file's Visitor — see
		// callerInliningAnalysis.go. Must run after `files` is fully populated (it walks every
		// file's declarations) but has no other ordering dependency on the analyses above/below it.
		needsNoInlining := computeNoInliningClosure(files, packageTypes, info, fixedSkipClosureApplies(packageInputPath, options.goRoot), pkg)

		// Go's direct-call rule for recover: which recover() calls take the deferred-call mark and which defers
		// set it (recoverForms.go). Package-wide, before any file is visited.
		collectRecoverForms(files, packageTypes, info)

		// Perform escape analysis for each file
		// Identify capture-mode methods (those taking &recv.field) — across the package
		// and its imports — before escape analysis, so a value var on which one is
		// called can be marked as escaping (and the call routed through the ж overload).
		collectCaptureModeMethods(pkg)

		// Record each defined type's WRITTEN right-hand side (lost by Named.Underlying()'s
		// full resolution) — the array-reinterpret emission in convCallExpr consults it.
		collectTypeSpecRHS(pkg)

		// ж-box A2 (DESIGN-zh-box-reduction §3.3/§3.4): classify every package-level function's
		// pointer parameters for ref-lowering BEFORE escape analysis — the reversion refinement
		// ("address-taken only into lowered positions → stack") is consulted by the escape
		// analysis, and the signature/call-site emission reads the verdicts during the visits.
		performRefLoweringAnalysis(files, packageTypes, info, options)
		collectHandOwnedDecls(files, packageTypes, info, options.targetPlatform)

		performEscapeAnalysis(files, fset, packageTypes, info)

		// Go's stack backing store for a non-escaping append: which appends take it is the compiler's own
		// verdict, harvested per target (stackAppendHints.go).
		collectStackAppendHints(files, fset, packageTypes, info, pkg.Dir, options)

		// Find package-level vars whose address is taken (cross-file) so their
		// declarations can be emitted as heap boxes that &global references directly.
		collectAddressedGlobals(files, packageTypes, info)

		// Decide which string literals are hoisted to package-scoped `static readonly` fields
		// (Tier C — see hoistedLiteralOperations.go). A whole-package PRE-pass: pre-boxing needs
		// every use of a literal before any file emits, and collectMovedInitVars below consults
		// the reader set this produces, so it must run first.
		collectHoistedLiterals(files, packageTypes, info, options.targetPlatform, nil, true)

		// Find package-level var initializers whose Go dependency order cannot be reproduced by
		// C#'s static-field-initializer order (cross-file / same-file forward reference /
		// dependency on a relocated var — resolved transitively through package function bodies,
		// mirroring Go's own analysis), so their initialization can be relocated into an ordered
		// static constructor (package_init.cs).
		collectMovedInitVars(fset, packageTypes, info, pkg.Syntax)

		// Outside the standard library, decide whether the package initializes from a generated
		// ᴛᴛinit, run before main outside every module constructor (packageInitChain.go). Before any
		// file converts, since the init functions' declarations depend on it.
		collectPackageInitChain(pkg)

		// Find import aliases whose name collides with a child namespace visible from the
		// transitive import closure (CS0576) so alias emission and every package-qualifier
		// render Δ-renames them consistently.
		computeImportAliasRenames(files, packageTypes, packageNamespace, options.go2csPath, goosOfTarget(options.targetPlatform), false)

		// A -recurse -tests conversion writes a module's production files for the test assembly too, which compiles them
		// under the recompile model. A package only that assembly reaches (go.opentelemetry.io, through the tests' own
		// import of grpc) makes `go.go` a namespace there, so the usings escape the root: `global::go.` binds the same
		// in both assemblies. The renames are not taken from the test half (see includeSiblingClosure), and a standard
		// library package keeps the bytes the corpus holds.
		if options.recurse && options.convertTests && dependencyClosureShadowsRoot(siblingClosureImportPaths) {
			packageChildNamespaces[RootNamespace+"."+RootNamespace] = true
		}

		computeSelfAlias(packageTypes, packageNamespace)

		// Find unexported types used as exported struct fields so they can be emitted as public
		// (an exported field's type must be at least as accessible — CS0051/CS0052).
		collectPackageLevelLiteralStructFieldTypes(files, packageTypes, info)
		collectPendingPackageAnonStructLifts(files, info)
		collectConversionOnlyInterfaceLiterals(files, info)
		collectUnitedInterfaces(files, info, packageTypes)
		collectPublicizedTypes(packageTypes, fset)
		collectSharedAnonTypes(files, info, packageTypes)
		collectPublicMemberAnonTypes(packageTypes, fset)

		// Find this package's definition-side one-arg //go:linkname handles (Go 1.23's opt-in that
		// authorizes cross-package linkname pulls) so the handled vars emit `public` — letting a
		// puller in another assembly reach them through its forwarding property (see linknameOperations).
		// (The ref-lowering pass above reads its OWN production-file linkname scan — never this
		// global — so this ordering is a display concern only; see performRefLoweringAnalysis.)
		collectLinknameHandles(pkg.Syntax)

		// Go's numbers of the function-local types this package uses as type arguments (localTypeNumbers.go).
		collectLocalTypeNumbers(pkg)

		// Bind this package's //go:cgo_import_dynamic pragmas to the trampoline declarations they
		// stand for, so package_info.cs can publish the records golib's GoCgoDynamicImports resolves
		// abi.FuncPCABI0 of a darwin trampoline through (see cgoDynamicImports.go). Package-wide for
		// the same reason the linkname pass is: the pragma and the declaration it names need not
		// share a file.
		collectCgoDynamicImports(pkg.Syntax)

		// Preload the imported type aliases of every package these files import, BEFORE converting any
		// file, so a foreign renamed type reached transitively (through a value whose package this file
		// does not itself import) resolves through its recorded alias regardless of file order (see
		// preloadImportedTypeAliases — go/printer comment.go's `slash` token.Pos heap box, CS0426).
		preloadImportedTypeAliases(files, options)

		// What somebody changed by hand in the C# of an earlier conversion is kept before anything is written (outputsLock.go).
		if recurseOutputs != nil {
			if err := recurseOutputs.begin(packageOutputPath); err != nil {
				return &outputWriteError{pkg.PkgPath, err}
			}
		}

		var outputFileNames []string
		var visitedFiles []*visitedFile
		var warningFacts []fileWarningFacts

		// Convert files SEQUENTIALLY, in the deterministic pkg.Syntax (sorted filename) order. Files
		// were previously converted in concurrent goroutines, but the per-file visitors share package-
		// level state claimed at visit time — initFuncCounter (initΔN indices), getGlobalTempVarName
		// (blank `_` func/var numbering, an unsynchronized map), and the loadImportedTypeAliases
		// check-then-act (a file marked an imported package_info "parsed" BEFORE the parse finished, so
		// a concurrently-converting file saw the marker, skipped the wait, and emitted an imported
		// const collision-rename bare — e.g. `abi.String` instead of `abi.ΔString`, a compile error
		// that came and went with goroutine scheduling). Claim order = schedule order made the emitted
		// bytes nondeterministic across otherwise-identical runs. Per-file emission is a small fraction
		// of conversion cost (dominated by go/packages type-graph loading), so sequential conversion
		// buys byte-reproducible output for free: a full-stdlib conversion (305 packages) measured
		// 3m42s with the concurrent per-file goroutines and 3m39s sequential — within noise.

		// The position-map records of these files belong in THIS package's info file, which is the
		// compilation that compiles them. Resolved before the loop because each visitor needs it;
		// writePackageInfoFile below is handed the same expression. Claiming the key here rather
		// than in resetPackageState is deliberate: the -tests flow resets per VARIANT while its
		// info files accumulate records ACROSS variants, so ownership of a key belongs to the
		// conversion that will write the file, not to the reset.
		options.positionMapTarget = claimPositionMapTarget(packageInfoPath(packageOutputPath, isDir, options))

		if err := setAsideReplacedTests(pkg, packageOutputPath, options); err != nil {
			return &outputWriteError{pkg.PkgPath, err}
		}

		// The converted sources this conversion could not write (writeFailures, below the loop).
		var writeFailures []string

		for _, fileEntry := range files {
			func(fileEntry FileEntry) {
				defer func() {
					if !options.debugMode {
						if r := recover(); r != nil {
							if fileEntry.manualConversion {
								showWarning("visit file error: %v in \"%s\" (auto-conversion sibling skipped)", r, filepath.Base(fileEntry.filePath))
							} else {
								showWarning("visit file error: %v in \"%s\"", r, filepath.Base(fileEntry.filePath))
							}

							recordDroppedFile(fileEntry.filePath, r, fileEntry.manualConversion)
						}
					}
				}()

				if visitFileFaultHook != nil {
					visitFileFaultHook(fileEntry.filePath)
				}

				visitor := newFileVisitor(fset, packageTypes, info, options, globalIdentNames, globalScope, needsNoInlining, fileEntry)

				visitor.visitFile(fileEntry.file)

				var outputFileName string
				baseName := fileEntry.outputStem()

				if !isDir {
					// A single-file conversion writes the ONE file the user named. The package's other files were
					// visited above for the package-wide state the named file's emission reads, and are not written;
					// their imports still reach the project file, as every file's did before.
					if !isSingleFileInput(fileEntry.filePath, options) {
						packageLock.Lock()
						projectImports.UnionWithSet(visitor.importQueue)
						packageLock.Unlock()
						return
					}

					outputFileName = options.singleFileOutput
				} else if fileEntry.manualConversion {
					// The `.cs.auto` review sibling follows its hand-owned `.cs` into whichever
					// folder layout L3 put that file in, so the pair stays together.
					outputFileName = reviewSiblingLayoutPath(packageOutputPath, options.targetPlatform, baseName)
				} else if fileEntry.cgoBindings {
					// The bindings file: its converted C declarations completed with the bindings (cgoRoute.go).
					outputFileName = route.bindingsPath(packageOutputPath, packageName)
					usesUnsafeCode = true

					if err := os.MkdirAll(filepath.Dir(outputFileName), 0o755); err != nil {
						log.Fatalf("Failed to create the bindings file's folder \"%s\": %s\n", filepath.Dir(outputFileName), err)
					}

					// The side build of the C its preambles define, beside the bindings (cgo Phase 4), and nothing an
					// earlier conversion side-built that this one does not.
					sideFolder := cgoSideBuildFolder(packageOutputPath, route.folder)

					if err := cgoSideBuildClean(sideFolder, route.side); err != nil {
						log.Fatalf("Refusing to convert: cgo: package %s's earlier side build could not be removed: %s\n", pkg.PkgPath, err)
					}

					if route.side != nil {
						if err := route.side.write(sideFolder); err != nil {
							log.Fatalf("Refusing to convert: cgo: package %s's side-built library could not be written: %s\n", pkg.PkgPath, err)
						}
					}

					completed := route.bindingsText(visitor.outputBuilder.String())
					visitor.outputBuilder.Reset()
					visitor.outputBuilder.WriteString(completed)
				} else {
					outputFileName = platformLayoutPath(packageOutputPath, options.targetPlatform, baseName+".cs")
				}

				// The own types this compiled file takes field views of get [GoBoxViews] on their stubs
				// (boxViewsStamp.go). A `.cs.auto` sibling never compiles, and a test file's views never
				// reach a production box.
				if !fileEntry.manualConversion && !strings.HasSuffix(fileEntry.filePath, "_test.go") {
					recordBoxViewSites(visitor.outputBuilder.String(), packageNamespace, getSanitizedImport(packageName+PackageSuffix))
				}

				if fileEntry.manualConversion {
					// Hand-owned destination: the visit above already fed this file's package-wide
					// state (the part its sibling files depend on); emit the auto conversion to the
					// non-compiled `<name>.cs.auto` review sibling, leaving the marked `.cs` untouched.
					visitor.finalizePositionMap(outputFileName)
					visitor.alignEmittedTrailingComments()

					// A sibling that cannot be written stays a warning, unlike a converted source: it is a review artifact
					// that nothing compiles, and the hand-owned file beside it is what builds. The package still converts;
					// the tracked sibling is then stale until the next run writes it (COORD, 2026-12-10).
					if err := writeAutoConversionSibling(outputFileName, baseName, visitor.outputBuilder.String(), visitor.alignedRuns); err != nil {
						showWarning("%s", err)
					}
				} else if err := visitor.writeOutputFile(outputFileName); err != nil {
					log.Printf("%s\n", err)
					writeFailures = append(writeFailures, err.Error())
				} else if fileEntry.cgoBindings {
					cgoBindingsWritten = true
				}

				packageLock.Lock()
				projectImports.UnionWithSet(visitor.importQueue)
				outputFileNames = append(outputFileNames, outputFileName)

				// A hand-owned file's warnings are its own (a pragma in the file); the facts are
				// for the files this conversion writes.
				if !fileEntry.manualConversion {
					visitedFiles = append(visitedFiles, &visitedFile{visitor, fileEntry.file, outputFileName})

					if relPath, ok := warningEntryRelPath(warningEntriesDir(packageOutputPath, outputFileName, isDir), outputFileName); ok {
						warningFacts = append(warningFacts, visitor.collectFileWarningFacts(relPath, fileEntry.file))
					}
				}

				packageLock.Unlock()
			}(fileEntry)
		}

		// A cgo package whose bindings file was not written cannot build, so its conversion fails here, loudly, rather
		// than exit 0 with converted files that name C members nothing declares (cgoRoute.go). The verdict is THIS
		// conversion's own write: a file on disk may be an earlier conversion's, which a failed write leaves standing.
		if route != nil && !cgoBindingsWritten {
			return packageFailuref(options, "Refusing to convert: cgo: package %s's bindings file was not written by this conversion (%s); see the errors above\n", pkg.PkgPath, route.bindingsPath(packageOutputPath, packageName))
		}

		// A converted source that could not be written (a full disk, an unwritable file) leaves whatever was on disk
		// before, so the package did not convert. Its failure is returned, not fatal, the way a load failure is: -stdlib
		// lists the package in failed_packages.txt and exits 1, and -recurse goes on to the next package. Until
		// 2026-12-10 the error was only logged, and the package counted converted.
		if len(writeFailures) > 0 {
			restoreUnchangedMarkedSources(outputFileNames)
			return &outputWriteError{pkg.PkgPath, fmt.Errorf("did not write %d converted source file(s): %s", len(writeFailures), strings.Join(writeFailures, "; "))}
		}

		// Record the [assembly: GoImplement] pairs this package SATISFIES but never WITNESSES —
		// a defined type whose VALUE or POINTER method set implements an exported interface the SAME
		// package declares, with no cast anywhere to record it (encoding/binary's `var BigEndian
		// bigEndian` carries no `var _ ByteOrder = …`; syscall's Sockaddr pairs are witnessed only
		// inside one method body). Runs after the visits so it records into the same state they did,
		// and before writePackageInfoFile so the interface-inheritance prune sees the additions.
		// See samePackageImplements.go.
		recordSamePackageImplements(fset, packageTypes, info, options, globalIdentNames, globalScope, files)

		// Say where a type argument is an array whose zero value the converted code cannot build (unsizedZeroUse.go)
		reportUnsizedZeroUses(fset, packageTypes, info)

		// Resolve any deferred cross-file dynamic (anonymous struct) type references
		// now that every file's lifted names are registered in the shared registry.
		liftUnplacedAnonTypes(visitedFiles)
		resolveDynamicTypeMarkers(outputFileNames)
		resolveDynamicInterfaceBases(outputFileNames)

		// Inline-constraint records an instantiation deferred until its lift was named (the
		// names are all registered now), ahead of the metadata file below.
		replayDeferredConstraintRecords()

		// Write project file with correct output type and unsafe code settings
		options.inputDigest = moduleInputDigest(projectFileName, fset, files, packageOutputPath, route.digestHeader(), options)
		err = writeProjectFile(projectFileName, projectFileContents, packageOutputPath, packageTypes, options)

		// A project file that cannot be written fails the package as a source file does; until 2026-12-11 it was fatal.
		if err != nil {
			restoreUnchangedMarkedSources(outputFileNames)
			return &outputWriteError{pkg.PkgPath, fmt.Errorf("project file \"%s\": %w", projectFileName, err)}
		}

		// A MAIN package converted under -recurse is a program of its module, so its assembly carries the
		// module's DefaultGODEBUG (godebugDefault.go), stamped through the project file -- not package_info.cs,
		// whose content a -tests run seeds into the test assembly beside the host's own stamp. Plain
		// single-package conversions are unchanged (the M6 scope ruling); the value depends on the package's
		// files alone, so both -tests -recurse phases write the same stamp.
		if options.recurse && pkg.Name == "main" {
			godebug, godebugErr := packageDefaultGODEBUG(pkg.Dir, pkg.GoFiles, options)

			if godebugErr != nil {
				return godebugErr
			}

			if err := stampDefaultGodebugProject(projectFileName, godebug); err != nil {
				return err
			}
		}

		// EVERY main package, single-package and -recurse alike, carries its module build info -- the `path`,
		// `mod` and (under -recurse) `dep` lines runtime/debug.ReadBuildInfo reads (buildInfoStamp.go), one per module the
		// program links (linkedProgramDependencies), each dep's
		// sum from the main module's go.sum. Same project route as the DefaultGODEBUG above, for the same reason.
		if pkg.Name == "main" {
			moduleDir := moduleRootDir(pkg.Dir)
			modulePath := directoryModulePath(pkg.Dir)
			dependencies := linkedProgramDependencies(pkg, options.programDependencies)
			modInfo := programModInfo(pkg.PkgPath, modulePath, dependencies, goSumHashes(moduleDir))

			if err := stampModInfoProject(projectFileName, modInfo); err != nil {
				return err
			}

			// Under -trimpath=false, the GOROOT an untrimmed `go build` records too (defaultGorootStamp.go).
			if err := stampDefaultGorootProject(projectFileName, recordedDefaultGoroot(options)); err != nil {
				return err
			}
		}

		// The cross-package lowering contract: compute the `ref`-primary records this package
		// publishes (its selected exported primaries plus any registered hand-own declaration,
		// which must be on disk) before the info file is written. A registered hand-own primary
		// the output does not declare is a hard error, never a silent record.
		if err := collectPublishedRefVerdicts(pkg, packageOutputPath); err != nil {
			return err
		}

		packageInfoFileName := packageInfoPath(packageOutputPath, isDir, options)

		// A package_info.cs that cannot be written fails the package like a source that cannot (writeFailures, above).
		// The remembered sources are cleared on the way out, as the hand-owned path's returns do.
		if err := writePackageInfoFile(packageInfoFileName, !isDir); err != nil {
			restoreUnchangedMarkedSources(outputFileNames)
			return &outputWriteError{pkg.PkgPath, err}
		}

		// Resolve the deferred pointer-adapter names now that the GoImplement records are FINAL —
		// after the interface-inheritance prune and the alias-covered skip, both of which decide
		// which pairs survive to own an adapter class. Must follow writePackageInfoFile, unlike
		// the dynamic-type barrier above, which only needs the file-visit registry. The info file
		// itself names an adapter where a pair witness calls through one (shapeWitnessPairDecl).
		resolveAdapterNameMarkers(append(slices.Clone(outputFileNames), packageInfoFileName))

		// The per-file warning entries beside the project file (warningEntries.go). The CS0649
		// fact needs the writes of every file this target selected, so it resolves here.
		if len(outputFileNames) > 0 {
			astFiles := make([]*ast.File, 0, len(files))

			for _, fileEntry := range files {
				astFiles = append(astFiles, fileEntry.file)
			}

			facts := resolveWarningFacts(warningFacts, collectPackageVarWrites(astFiles, info), hasSiblingInternalTestFiles)

			// The entries decide which warnings the package's build reports, so a file that cannot be read or written
			// fails the package too.
			if err := updateWarningEntries(warningEntriesDir(packageOutputPath, outputFileNames[0], isDir), goosOfTarget(options.targetPlatform), false, facts); err != nil {
				restoreUnchangedMarkedSources(outputFileNames)
				return &outputWriteError{pkg.PkgPath, err}
			}
		}

		// Both marker passes have run: a marker-bearing source whose resolved text is what it held before this run
		// gets its previous time back (incrementalWrites.go).
		restoreUnchangedMarkedSources(outputFileNames)

		// What an earlier conversion wrote for a Go file that is gone would still be built (staleOutputs.go).
		// A file the converter failed on has its Go file still, so its C# of the run before stays (droppedFiles.go).
		current := slices.Clone(outputFileNames)

		for _, fileEntry := range files {
			name := fileEntry.outputStem() + ".cs"

			if fileEntry.cgoBindings {
				name = filepath.Base(route.bindingsPath(packageOutputPath, packageName))
			}

			if slices.ContainsFunc(outputFileNames, func(written string) bool { return filepath.Base(written) == name }) {
				continue
			}

			current = append(current, name)

			if recurseOutputs != nil && !fileEntry.manualConversion {
				if err := recurseOutputs.keepAsBefore(packageOutputPath, name); err != nil {
					return &outputWriteError{pkg.PkgPath, err}
				}
			}
		}

		if err := setAsideStaleOutputs(packageOutputPath, pkg.Dir, current, options); err != nil {
			return &outputWriteError{pkg.PkgPath, err}
		}

		if recurseOutputs != nil {
			recurseOutputs.written = slices.Clone(outputFileNames)
		}

		// Emit the ordered package-var initialization file (no-op unless any initializer was
		// relocated for init-order correctness). Package (directory) conversions only. The same
		// file from -stdlib and -tests: an internal test variant that adds relocations to this
		// class runs them from its own module initializer (writeTestVariantInitFile).
		if isDir {
			// Go's InitOrder differs when the file set does, so package_init.cs is per-GOOS in the
			// four packages where it varies (design §4.3) — routed by the same L3 rule, passed as
			// the directory this writer joins its fixed file name onto.
			packageInitDir := platformLayoutDir(packageOutputPath, options.targetPlatform, PackageInitFileName)

			// The marked sources were restored just above, so nothing is left to put back; until 2026-12-11 this was fatal.
			if err := writePackageInitFile(packageInitDir, packageNamespace, packageName); err != nil {
				return &outputWriteError{pkg.PkgPath, fmt.Errorf("failed to write package init file for \"%s\": %w", packageOutputPath, err)}
			}

			// A cgo-on conversion into a root seeded from the corpus: the C# of each cgo-off file this load deselects
			// goes, or both selections compile (cgoDeselectedOutputs.go; DESIGN-cgo-phase3-marshaling 19.6).
			if err := removeCgoDeselectedOutputs(pkg, packageOutputPath, options); err != nil {
				return &outputWriteError{pkg.PkgPath, err}
			}
		}

		// NOTE: `.cs.auto` review siblings for manually-converted files were emitted inline by the
		// file-visit loop above — marked files convert WITH the package (same order, same analyses)
		// so their package-wide state reaches sibling files, and only their write target differs.
	}

	// -tests: with the production conversion complete (its package_info.cs is the seed for the
	// test metadata), convert the package's _test.go variants into the colocated test project.
	if options.convertTests {
		if err := processTestConversion(inputFilePath, outputFilePath, options); err != nil {
			return packageFailuref(options, "Failed to convert package tests in %q: %v\n", inputFilePath, err)
		}

		// The W2b GATE, and the LAST thing a -tests conversion does: any dynamic-type marker that
		// went unresolved above — in the production emission, a `.cs.auto` review sibling, or a
		// test variant — was replaced by raw Go type text, which cannot compile. Return it as an
		// error rather than exiting 0 into a build whose diagnostics point away from the cause.
		// See unresolvedDynamicTypeError (dynamicTypeOperations.go) for why this is scoped here.
		//
		// Riding the existing error return is deliberate: main.go already turns it into a nonzero
		// exit, so no new call site can forget to check the gate.
		// A type go/types could not resolve, written as its `invalid type` placeholder, first: an import that did not
		// load is a cause the gates below would only show the effects of (invalidTypeGate.go).
		if err := invalidTypeError(); err != nil {
			return err
		}

		// An ambiguous imported lift (GO2CS2020) first: its sites are among the unresolved ones, and this names why.
		if err := ambiguousImportedLiftError(); err != nil {
			return err
		}

		if err := unresolvedDynamicTypeError(); err != nil {
			return err
		}

		// The same for a file the converter failed on (droppedFiles.go): its tests or production code is missing
		// from what the build step would compile.
		if err := droppedFileError(); err != nil {
			return err
		}
	}

	return nil
}

// syntaxSourceFile pairs one parsed file with the on-disk source path it was parsed from. On the cgo route
// (cgoRoute.go) a tree cmd/cgo rewrote converts under its import "C" source's name (output), and cmd/cgo's types file
// hosts the package's bindings file (bindings).
type syntaxSourceFile struct {
	file     *ast.File
	path     string
	output   string
	bindings bool
}

// syntaxSourceFiles pairs pkg.Syntax with the source path each syntax tree was parsed from, in
// pkg.Syntax order — the package's plain Go sources as paired entries, every other parsed file's
// path in skipped.
//
// go/packages fills Syntax in parallel with CompiledGoFiles, NOT GoFiles, and for a cgo package
// the two lists differ: each `import "C"` source is replaced in the compiled set by its
// cgo-generated build-cache intermediates (<name>.cgo1.go, _cgo_gotypes.go, …), so Syntax
// outgrows GoFiles. The historical `pkg.GoFiles[i]` walk here therefore panicked with
// index-out-of-range on every cgo package — the whole class on linux/amd64 (internal/testpty,
// net, os/user, plugin, runtime/cgo); Windows selects no cgo files for any of them, so the lists
// coincide there and the panic was unreachable, which is why it survived every Windows gate.
//
// Rather than pair by index against ANY list, each file's path is derived from its OWN token
// position — UNADJUSTED, i.e. the raw path the parser was handed: the //line-ADJUSTED Position of
// a .cgo1.go intermediate reports the original `import "C"` source its directives point back at
// (misnaming what was actually parsed), and a plain source legally opening with a //line
// directive would adjust AWAY from its GoFiles spelling and be wrongly skipped. Self-derivation
// removes the index-pairing class structurally instead of bounds-patching it, and stays honest
// even when Syntax is misaligned with CompiledGoFiles (an unreadable file drops its slot).
//
// The GoFiles MEMBERSHIP test then restores exactly the historical intent — convert the package's
// plain Go sources: for a non-cgo package every syntax file is a GoFiles member under the same
// spelling (both lists come from the same `go list` run), so the pairing is byte-identical to the
// old walk; a non-member is a cgo/toolchain-generated intermediate whose mangled content has no
// C# conversion (its `import "C"` original never reaches Syntax at all), so it is skipped
// EXPLICITLY — reported by the caller — rather than processed accidentally under a build-cache
// path that downstream logic (build-constraint re-check, base-name output routing, hand-own
// marker probe) would misread as a source file.
func syntaxSourceFiles(pkg *packages.Package) (paired []syntaxSourceFile, skipped []string) {
	plainGoFiles := make(map[string]bool, len(pkg.GoFiles))

	for _, path := range pkg.GoFiles {
		plainGoFiles[filepath.Clean(path)] = true
	}

	for _, file := range pkg.Syntax {
		path := pkg.Fset.PositionFor(file.Pos(), false).Filename

		if !plainGoFiles[filepath.Clean(path)] {
			skipped = append(skipped, path)
			continue
		}

		paired = append(paired, syntaxSourceFile{file: file, path: path})
	}

	return paired, skipped
}

// aliasCoveredImplementationKeys returns the "canonicalIface|impl" keys of every GoImplement pair
// that is ALREADY carried by a record under a package type ALIAS of the same interface (os converts
// dirEntry to fs.DirEntry through its own `type DirEntry = fs.DirEntry` AND through the io/fs name).
// The aliased record wins and the qualified duplicate is skipped — this set drives that skip in
// writePackageInfoFile's emission loop, and its adapter-name collision prune consults the same set
// so a duplicate that will be skipped never owns an adapter name. Callers hold packageLock.
func aliasCoveredImplementationKeys() hashset.HashSet[string] {
	covered := hashset.HashSet[string]{}

	for alias, typeName := range exportedTypeAliases {
		if implementations, ok := interfaceImplementations[alias]; ok {
			canonIface := strings.TrimPrefix(typeName, RootNamespace+".")

			for implementation := range implementations {
				covered.Add(canonIface + "|" + implementation)
			}
		}
	}

	return covered
}

// packageInfoPath resolves a converted package's info file. Shared by the conversion driver's two
// consumers -- the position-map target handed to each visitor before the file loop, and the
// writePackageInfoFile call after it -- so the records and the file they land in can never be
// resolved differently.
//
// package_info.cs is closure-derived, so it is one of the artifacts that can vary by platform (27 of
// them corpus-wide, design section 4.3); it follows the same layout L3 routing a converted source
// file does.
func packageInfoPath(packageOutputPath string, isDir bool, options Options) string {
	if isDir {
		return platformLayoutPath(packageOutputPath, options.targetPlatform, PackageInfoFileName)
	}

	// A single-file conversion's output path is the directory holding the one converted file (see main).
	return filepath.Join(packageOutputPath, PackageInfoFileName)
}

// refuseSelectedCgoSources is S3, the loud half of the cgo skip. go/packages lists a cgo package's
// `import "C"` source among GoFiles, but never parses it into Syntax: the compiled files carry cgo's
// generated, content-hashed build-cache objects in its place, which syntaxSourceFiles reports as
// skipped and which have no C# conversion. Skipping them with a warning yielded a package that
// compiles and is missing code, so a selected cgo source is refused by name here instead (owner,
// ruling 578 item 7).
//
// The decision reads what the loader SELECTED (GoFiles), never the package directory, which is why
// the cases that must stay quiet do so structurally: a test-only file is not part of the package
// build, a platform-deselected file (build tags, GOOS/GOARCH suffix) is in IgnoredFiles, and at
// CGO_ENABLED=0 -- how the corpus is converted -- no file imports C into the build at all. A
// selected file counts as cgo if it has no paired syntax tree AND imports "C", or if it is paired with
// its OWN tree and that tree imports "C"; a file that merely failed to parse is a different fault with
// its own reporting.
//
// The second form is the no-compiler route: with CGO_ENABLED=1 and no C compiler, go list never runs
// cgo, so the RAW `import "C"` source is compiled-listed and parsed as itself. Measured at 30ad20e17e
// (PLAN-cgo-interop.md, the 2026-11-08 re-ground, arm P3): S3 stayed quiet there, and visitImportSpec's
// gate refused only mid-visit, after a sibling's .cs had already been written.
func refuseSelectedCgoSources(pkg *packages.Package, paired []syntaxSourceFile) error {
	parsed := make(map[string]*ast.File, len(paired))

	for _, pair := range paired {
		parsed[filepath.Clean(pair.path)] = pair.file
	}

	refusal := &cgoSourceRefusal{pkgPath: pkg.PkgPath}

	for _, path := range pkg.GoFiles {
		file, ok := parsed[filepath.Clean(path)]

		if !ok {
			if position, ok := importCPosition(path); ok {
				refusal.imports = append(refusal.imports, position)
			}

			continue
		}

		for _, spec := range file.Imports {
			if spec.Path != nil && spec.Path.Value == `"C"` {
				refusal.imports = append(refusal.imports, pkg.Fset.PositionFor(spec.Pos(), false))
				break
			}
		}
	}

	if len(refusal.imports) == 0 {
		return nil
	}

	return refusal
}

// refuseCgoOnlyPackage refuses a package that is cgo-only on this target: the build selects none of
// its files, and an excluded file imports "C" and would be selected with cgo on. Converting it emits
// nothing a build can use, and the loader's soft "build constraints exclude all Go files" error is
// reported without changing the exit status -- measured at 30ad20e17e as an `error GO2CS1001` line
// beside exit 0 (PLAN-cgo-interop.md, the 2026-11-08 re-ground, arm P1).
//
// "Would be selected with cgo on" is what keeps a PLATFORM-deselected package quiet: internal/testpty
// on windows excludes every file and one of them imports "C", but it is excluded for its GOOS and is
// no cgo package there. The re-check is the converter's own constraint evaluator with the cgo tag set,
// the evaluator every selected file already passes through (CheckBuildConstraints).
//
// A GOROOT package is never refused: the standard library is converted at CGO_ENABLED=0 by ruling
// (.claude/rules/corpus.md), so a std package that is cgo-only on a target converts to nothing as the
// corpus's ruled state, not as a false green. Censused at go1.26.10 over std, windows/linux/darwin x
// amd64/arm64: the population that selects no file and ignores a non-test `import "C"` file is
// net/internal/cgotest (resstate.go, `!netgo && cgo && darwin`) on every target, and the cgo re-check
// alone would refuse it on darwin -- a corpus package with a converted test project -- and abort a
// darwin -stdlib run.
func refuseCgoOnlyPackage(pkg *packages.Package, targetPlatform string, buildTags []string, loaderDir, goRoot string) error {
	if len(pkg.GoFiles) > 0 || (goRoot != "" && isPathUnder(pkg.Dir, filepath.Join(goRoot, "src"))) {
		return nil
	}

	refusal := &cgoSourceRefusal{pkgPath: pkg.PkgPath, excluded: true}
	cgoTags := append(append([]string{}, buildTags...), "cgo")

	for _, path := range pkg.IgnoredFiles {
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			continue
		}

		position, ok := importCPosition(path)

		if !ok {
			continue
		}

		if match, err := CheckBuildConstraints(path, targetPlatform, cgoTags, loaderDir); err == nil && match {
			refusal.imports = append(refusal.imports, position)
		}
	}

	if len(refusal.imports) == 0 {
		return nil
	}

	return refusal
}

// cgoSourceRefusal is the error of refuseSelectedCgoSources and refuseCgoOnlyPackage: the package,
// and the `import "C"` of each cgo source, which the driver reports as a canonical diagnostic before
// refusing. excluded marks refuseCgoOnlyPackage's case, where the sources are excluded, not selected. recognized is
// what a -cgo load recognized before the refusal (cgoRecognitionSummary), or "" without -cgo.
type cgoSourceRefusal struct {
	pkgPath    string
	imports    []token.Position
	excluded   bool
	recognized string
}

// diagnostic is the text of the canonical diagnostic reported at each source's `import "C"`.
func (refusal *cgoSourceRefusal) diagnostic() string {
	if refusal.excluded {
		return fmt.Sprintf("package %s is cgo-only for this build: every file is excluded, and this cgo source (import \"C\") is excluded only because cgo is off, so the conversion would emit nothing; cgo has no C# conversion yet", refusal.pkgPath)
	}

	return fmt.Sprintf("package %s selects this cgo source (import \"C\") for this build, and cgo has no C# conversion yet; convert with CGO_ENABLED=0 or exclude the file from the build", refusal.pkgPath)
}

func (refusal *cgoSourceRefusal) Error() string {
	sources := make([]string, len(refusal.imports))

	for i, position := range refusal.imports {
		sources[i] = filepath.Base(position.Filename)
	}

	if refusal.excluded {
		return fmt.Sprintf("package %s is cgo-only for this build: every Go file is excluded, and %s (import \"C\") would be selected only with cgo on, so the conversion would emit nothing; cgo has no C# conversion yet",
			refusal.pkgPath, strings.Join(sources, ", "))
	}

	message := fmt.Sprintf("package %s selects cgo source %s (import \"C\") for this build, and cgo has no C# conversion yet, so the converted package would silently lack that code; convert with CGO_ENABLED=0 (the corpus convention) or exclude the file from the build",
		refusal.pkgPath, strings.Join(sources, ", "))

	if refusal.recognized != "" {
		message += "; under -cgo: " + refusal.recognized
	}

	return message
}

// importCPosition reports where the Go source at path imports the pseudo-package "C", if it does.
// Unreadable or unparseable files report false: they are not evidence of cgo.
func importCPosition(path string) (token.Position, bool) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)

	if err != nil || file == nil {
		return token.Position{}, false
	}

	for _, spec := range file.Imports {
		if spec.Path != nil && spec.Path.Value == `"C"` {
			return fset.Position(spec.Pos()), true
		}
	}

	return token.Position{}, false
}

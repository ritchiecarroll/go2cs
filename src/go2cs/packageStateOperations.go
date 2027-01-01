// packageStateOperations.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/build"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"

	"github.com/ritchiecarroll/hashset"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"
)

// This file centralizes the three pieces of per-package conversion setup that every conversion
// driver must perform identically — the package-scoped global reset, FileEntry construction, and
// per-file Visitor construction. processConversion consumes these helpers today; the test-project
// conversion path (Phase 4, -tests) consumes the same helpers so the two can never drift. (The
// abandoned codex/testing-infrastructure branch carried private copies of all three; master then
// grew ~13 globals and 6 Visitor/FileEntry fields the copies never learned about — guaranteed
// nil-map panics. This extraction makes that failure mode structurally impossible.)

// resetPackageState reinitializes every package-scoped global not self-reset by its own analysis
// pass (packageTypeSpecRHS and captureModeCandidates
// reinitialize themselves at the top of their passes — this function alone
// does NOT establish a clean slate), then captures the per-package inputs derived directly from the loaded
// package: the package Go doc (NuGet README) and the module-aware source dir + package name of
// every REACHABLE imported package (the transitive closure, not just direct imports), so
// cross-package references to LOCAL/USER modules (which go/build cannot resolve) can be wired up —
// both their ProjectReference and their exported-type-alias package_info.cs. The closure matters
// for a type reached ONLY through another package's signature (the on-demand alias load in
// aliasedElementTypeName): the consumer never imports the type's package directly, so a
// direct-imports-only map could not resolve it. Entries are deduped by path; the same path
// resolves to the same Dir/Name from any route, so the walk order is immaterial.
func resetPackageState(pkg *packages.Package) {
	resetShapeWitnessState()
	packageName = ""
	packageNamespace = ""
	projectImports = hashset.NewHashSet([]string{})
	linknameHandles = hashset.NewHashSet([]string{})
	linknamePullDirectives = nil
	moduleOpenedFuncs = hashset.NewHashSet([]string{})
	cgoDynamicImports = nil
	cgoDynamicImportPragmas = nil
	cgoRouteActive = false
	cgoRouteSideLibrary = ""
	cgoBindingsWritten = false
	cgoRouteFunctions = nil
	cgoRouteVariables = nil
	cgoRouteFuncValues = nil
	cgoRouteExportFuncs = nil
	cgoRouteLineComments = nil
	cgoCheckClosures = nil
	currentPackagePath = pkg.PkgPath
	currentPackageIsExternalTest = isExternalTestPackage(pkg)
	invalidTypeCurrentPackage = pkg
	packageInfoSystemClashes = systemUsingClashes(pkg.Types)
	packageSystemCollidingTypeNames = declaredSystemCollidingTypeNames(pkg.Types)
	packageHiddenSystemNames = hiddenSystemNames(pkg)
	packageProxyPairs = collectProxyPairs(pkg)
	packageDroppedMethodValues = droppedMethodValues(pkg)
	currentPackageGorootVendored = false
	currentPackageOutsideGoroot = pkg.Dir != "" && !isPathUnder(pkg.Dir, filepath.Join(build.Default.GOROOT, "src"))
	packageHoistsLiterals = false
	packagePlainLits = nil
	packageGoDeferLits = nil
	packageStackAppendSites = nil
	packageStackAppendBuffers = nil
	packageStackAppendMoves = nil
	packageStackAppendMovesWritten = nil
	exportedTypeAliases = make(map[string]string)
	importedTypeAliases = make(map[string]string)
	importedTypeAliasSourceDirs = make(map[string]string)
	importedTypeAliasTargetsByDir = make(map[string]string)
	importedTypeAliasTargetsByNamespace = make(map[string]string)
	importedTypeAliasPublisherNamespaces = make(map[string][]string)
	importedTypeAliasNamespacedKeys = make(map[string]bool)
	ambiguousImportedTypeAliases = hashset.NewHashSet([]string{})
	importedPointerImplements = hashset.HashSet[string]{}
	importedOpenPointerImplements = hashset.HashSet[string]{}
	importedPointerAdapterPrefixes = make(map[string]string)
	importedValueImplements = hashset.HashSet[string]{}
	importedForeignInterfaceImplementKeys = hashset.HashSet[string]{}
	importedImplementRecords = make(map[string][]importedImplementRecord)
	importedRefPrimaries = hashset.HashSet[string]{}
	packageRefPrimaryRecords = nil
	importedSStringTwins = hashset.HashSet[string]{}
	packageSStringTwinRecords = nil
	constImportedTypeAliases = hashset.NewHashSet([]string{})
	usedImportedTypeAliases = hashset.NewHashSet([]string{})
	qualifiedImportedTypeAliases = hashset.NewHashSet([]string{})
	parsedPackageInfoFiles = hashset.NewHashSet([]string{})
	interfaceImplementations = make(map[string]hashset.HashSet[string])
	fieldAccessRecords = hashset.NewHashSet([]string{})
	promotedInterfaceImplementations = make(map[string]hashset.HashSet[string])
	constraintProxies = make(map[string][3]string)
	downgradedRefusals = nil
	importedConstraintProxies = make(map[string]map[string][]string)
	nominalProductionConstraints = hashset.HashSet[string]{}
	interfaceInheritances = make(map[string]hashset.HashSet[string])
	adapterClassImplementations = hashset.HashSet[string]{}
	closedCarrierImplementations = hashset.HashSet[string]{}
	closedAdapterSites = map[string]string{}
	genericInterfaceRecordArguments = map[string][]int{}
	interfaceRecordTypeArguments = map[string][]string{}
	structRecordTypeArguments = map[string][]string{}
	foreignPromotionRecords = map[string][]foreignPromotionRecord{}
	foreignPromotionWarnings = map[string]*foreignPromotionWarning{}
	genericInterfaceRecordChoices = map[string]string{}
	genericInterfaceRecordConflicts = hashset.HashSet[string]{}
	implementerConstraintRecords = hashset.HashSet[string]{}
	implicitConversions = make(map[string]hashset.HashSet[string])
	invertedImplicitConversions = make(map[string]hashset.HashSet[string])
	indirectImplicitConversions = make(map[string]hashset.HashSet[string])
	conversionPackageUsings = make(map[string]string)
	importQualifierPaths = importQualifierPathsOf(pkg)
	closurePackagePaths = closurePackagePathsOf(pkg)
	numericConversions = make(map[string]map[string]string)
	indirectNumericConversions = make(map[string]map[string]string)
	nameCollisions = make(map[string]bool)
	foreignNameCollisions = make(map[string]map[string]bool)
	cgoPseudoPackageNames = make(map[string]string)
	cgoPseudoPackageTypeAccess = hashset.HashSet[string]{}
	globalTempVarCount = make(map[string]int)
	packageDynamicTypeNames = make(map[string]string)
	packageLiftSpellings = typeutil.Map{}
	packageInterfaceSpellings, packageUnitedInterfaces = typeutil.Map{}, typeutil.Map{}
	packagePendingAnonStructLifts = make(map[string]*ast.StructType)
	packageDeclaredAnonStructLiftNames = make(map[string]string)
	packageGenericStructLifts = make(map[*ast.StructType]*genericStructLift)
	packageGenericStructLiftShapes = make(map[string]*genericStructLift)
	packageGenericStructLiftFields = make(map[*types.Var]*genericStructLift)
	packageGenericPointerStructs = nil
	packageConversionOnlyInterfaceLiterals = make(map[string]bool)
	packageSharedAnonTypes = make(map[string]bool)
	packageAssertedAnonTypes = nil
	packagePublicMemberAnonTypes, packagePublicMemberGenericStructs = nil, nil
	packagePublicLiftNames = make(map[string]bool)
	importedDynamicTypeNames = make(map[string]map[string]string)
	importedPublicLiftNames = make(map[string]map[string]bool)
	importedValueCloneLiftNames = make(map[string]map[string]bool)
	importedStructLiftTargets = make(map[string]string)
	importedLiftAdmissionStamps = make(map[string]*inlineArrayStamp)
	liftRecordsRead = make(map[string]bool)
	packageConstraintLiftNames = make(map[string]string)
	resetInlineConstraintState()
	resetEqualInlineConstraints()
	resetArrayDimsRecords()
	packageLiftedTypeNames = hashset.HashSet[string]{}
	productionLiftedTypeNames = nil
	productionAliasLiftedTypes = nil
	productionDynamicTypeNames = nil
	productionPublicLiftSignatures = nil
	packageHoistedConstOrdinals = nil
	packageInlineAdmission = nil
	packageInlineArrayRecords = nil
	packageForeignStructs = nil
	packageValueDecodeSites = nil
	packageCgoStructIndexSites = nil
	packageLocalTypeNumbers = nil
	productionHoistedConstOrdinals = nil
	metadataAnchorClassPrefix = ""
	metadataAnchorLocalTypes = false
	packageManualTypeNames = make(map[string]bool)
	packageAddressedGlobals = make(map[types.Object]bool)
	packageRecoverForms = make(map[*ast.CallExpr]recoverCallSite)
	packageRecovererFlagNames = make(map[*ast.FuncDecl]string)
	packageDeferRecoverMarks = make(map[*ast.DeferStmt]bool)
	packageMarkClearers = make(map[*ast.FuncDecl]bool)
	packageMovedInitVars = make(map[types.Object]int)
	packageMovedInitMethods = make(map[int]string)
	packageHoistedLits = make(map[*ast.BasicLit]*hoistedLiteral)
	packageHoistedDecls = make(map[*ast.FuncDecl][]*hoistedLiteral)
	packageHoistLitReaders = make(map[*types.Func]bool)
	packageHoistNames = make(map[string]hoistSeed)
	packageHoistedLocalConsts = make(map[*types.Const]bool)
	packageImportAliasRenames = make(map[string]string)
	spellAmbiguousPackageQualifiers()
	packageChildNamespaces = make(map[string]bool)
	packageQualifiedNamespaces = make(map[string]bool)
	packageImportLeadingSegments = make(map[string]bool)
	testLocalTypePrefixes = nil
	packagePublicizedTypes = make(map[types.Object]bool)
	packagePublicizedLiftedTypes = make(map[types.Type]bool)
	packageEmittedTypeAccess = hashset.HashSet[string]{}
	packageBoxViewTypes = map[string]bool{}
	packageBridgeTypeAccess = make(map[string]hashset.HashSet[string])
	packageCaptureModeMethods = make(map[*types.Func]bool)
	packageCaptureModeBoxIdents = make(map[types.Object]bool)
	packageDirectBoxReceiverMethods = make(map[*types.Func]bool)
	packageRefReturnPrimaryMethods = make(map[*types.Func]bool)
	initFuncCounter = 0
	packageInitChainTargets = nil
	packageEmitsInitChain = false
	packageInitFunctionNames = nil
	packageInitChainMain = false
	packageFuncLitGoNames = map[*ast.FuncLit]string{}
	packagePanicThunkNames = map[*ast.DeferStmt]string{}
	packageKeptRangeBodies = map[*ast.RangeStmt]keptRangeBody{}
	usesUnsafeCode = false
	packageImportForces = hashset.HashSet[string]{}
	packageImportInits = map[string]string{}
	packageMethodHolders = map[string]string{}
	packageMethodForwarders = nil
	packageRefLoweringResult = nil
	packageHandOwnedTypes = map[*types.TypeName]bool{}
	packageHandOwnedVars = map[*types.Var]bool{}
	packageHandOwnedMethods = map[*types.Func]bool{}
	packageHandOwnedFuncs = map[*types.Func]bool{}

	// Capture the package's own source directory for the README's validation badge, which has to
	// look at the Go sources the conversion never compiles (the `_test.go` files) to tell a package
	// with an unvalidated test suite from one that has no tests at all. Dir comes straight from the
	// loader; the GoFiles fallback covers a driver that reports files without a package directory.
	packageSourceDir = pkg.Dir

	if packageSourceDir == "" && len(pkg.GoFiles) > 0 {
		packageSourceDir = filepath.Dir(pkg.GoFiles[0])
	}

	// Capture the package-level Go doc (rendered to Markdown) for the NuGet README: this target's own, or
	// pkg.go.dev's where this target's files carry none (packageDocFor).
	packageDoc = packageDocFor(pkg.Syntax, packageSourceDir, pkg.Name)

	importPackageDirs = make(map[string]importedPackageMeta)
	importedPackageSources = make(map[string]*packages.Package)
	importedPackages = make(map[string]*packages.Package)
	currentPackageSource = pkg
	packageInitFacts = make(map[string]bool)

	var captureImportDirs func(imports map[string]*packages.Package)

	// The first writer of a key wins, with one exception that keeps the result independent of the walk order (Go
	// randomizes it): the package whose own path IS the key outranks a GOROOT-VENDORED remap of the same spelling.
	// Std's crypto/tls, crypto/x509 and net/http import golang.org/x/crypto/cryptobyte, …/chacha20poly1305 and
	// golang.org/x/net/idna by the spelling a module's own copy of them has, resolved to GOROOT/src/vendor. When the
	// std side was walked first, the module's package took the vendored dir: its reference fell through to a path
	// nothing writes, and its namespace went unreferenced (CS0234), in some runs and not others.
	captureImportDirs = func(imports map[string]*packages.Package) {
		for importPath, importedPkg := range imports {
			if _, exists := importPackageDirs[importPath]; exists && !outranksVendoredRemap(importedPkg, importedPackages[importPath], importPath) {
				continue
			}

			importPackageDirs[importPath] = importedPackageMeta{Dir: importedPkg.Dir, Name: importedPkg.Name}

			// The loaded package itself, keyed by source dir — the handle the alias loader needs to
			// derive a dependency's collision renames when its package_info.cs is absent.
			if importedPkg.Dir != "" {
				importedPackageSources[filepath.Clean(importedPkg.Dir)] = importedPkg
			}

			// …and by import path, under both spellings a GOROOT-vendored path can take, for the
			// callers that hold a path rather than a directory (see importedPackages).
			importedPackages[importPath] = importedPkg

			if vendored := resolveGorootVendoredPath(importPath); vendored != importPath {
				importedPackages[vendored] = importedPkg
			}

			captureImportDirs(importedPkg.Imports)
		}
	}

	captureImportDirs(pkg.Imports)
}

// addMissingImportDirs adds to importPackageDirs every package the given packages reach transitively that it does not
// already hold. A key it holds keeps its entry, so nothing the conversion has already resolved through the map moves;
// between two packages this walk adds under one key, the same vendored-remap rule as resetPackageState's decides.
//
// processTestConversion needs it: resetPackageState rebuilds the map for each test variant it converts, so after the
// LAST variant the map holds that variant's closure alone, and writeTestProject then resolves the test project's
// dependencies (the closure of ALL three packages: production, internal test, external test) through it. Under
// -recurse a main-module package the last variant does not reach missed the map, fell through to go/build in the
// process's working directory, and failed the whole conversion ("resolve test project dependency") whenever that
// directory is outside the module: x/net's internal/http3, whose internal test imports a package its external test does
// not, and the synthetic module in tests_recurse_driver_test.go.
func addMissingImportDirs(pkgs []*packages.Package) {
	held := make(map[string]bool, len(importPackageDirs))

	for importPath := range importPackageDirs {
		held[importPath] = true
	}

	added := make(map[string]*packages.Package)

	var walk func(imports map[string]*packages.Package)

	walk = func(imports map[string]*packages.Package) {
		for importPath, importedPkg := range imports {
			if held[importPath] {
				continue
			}

			if holder, exists := added[importPath]; exists && !outranksVendoredRemap(importedPkg, holder, importPath) {
				continue
			}

			added[importPath] = importedPkg
			importPackageDirs[importPath] = importedPackageMeta{Dir: importedPkg.Dir, Name: importedPkg.Name}

			walk(importedPkg.Imports)
		}
	}

	for _, pkg := range pkgs {
		if pkg != nil {
			walk(pkg.Imports)
		}
	}
}

// outranksVendoredRemap reports whether candidate, reached under importPath, takes the key from holder, which already
// has it: only when candidate's own path is importPath and holder's is not (a GOROOT-vendored remap,
// vendor/<importPath>). Between two packages of the same standing the first writer keeps the key.
func outranksVendoredRemap(candidate, holder *packages.Package, importPath string) bool {
	return candidate != nil && holder != nil && candidate.PkgPath == importPath && holder.PkgPath != importPath
}

// newFileEntry constructs a FileEntry with every per-file analysis map initialized — the escape
// map plus the two sstring maps performEscapeAnalysis and the visitors write into (a zero-valued
// map here is a guaranteed panic on first write).
func newFileEntry(file *ast.File, filePath string, manualConversion bool) FileEntry {
	splitLabeledFallthroughs(file)

	return FileEntry{
		file:             file,
		filePath:         filePath,
		identEscapesHeap: map[types.Object]bool{},
		sstringEligible:  map[types.Object]bool{},
		ssliceEligible:   map[types.Object]bool{},
		packForwardOnly:  map[types.Object]bool{},
		sstringConvExprs: map[*ast.CallExpr]bool{},
		manualConversion: manualConversion,
	}
}

// entrySourcePath is the Go source a file entry's positions belong to, which its position map names (goSourceIdentity). A
// tree cmd/cgo rewrote (outputBase, the cgo route) was parsed from its build-cache intermediate, whose //line directive
// names the import "C" source: the file Go itself reports for that tree's frames, as cgoSourceFiles reads it. Recording
// the intermediate instead put a hashed build-cache path on every packed cgo assembly (cgo against go.* INC 4, 1c).
// Every other entry is its own source.
func entrySourcePath(fset *token.FileSet, entry FileEntry) string {
	if entry.outputBase != "" && entry.file != nil {
		if named := fset.PositionFor(entry.file.Package, true).Filename; named != "" {
			return filepath.Clean(named)
		}
	}

	return entry.filePath
}

// newFileVisitor constructs the per-file Visitor with every eagerly-required field initialized.
// Fields absent here (e.g. tightenedConsts, untypedConstContexts) are deliberately lazy — their
// operations nil-check before first write.
func newFileVisitor(fset *token.FileSet, packageTypes *types.Package, info *types.Info, options Options, globalIdentNames map[*ast.Ident]string, globalScope map[string]*types.Var, needsNoInlining map[types.Object]bool, fileEntry FileEntry) *Visitor {
	return &Visitor{
		fset:                      fset,
		pkg:                       packageTypes,
		info:                      info,
		needsNoInlining:           needsNoInlining,
		outputBuilder:             &strings.Builder{},
		liftedTypeNames:           hashset.HashSet[string]{},
		liftedTypeMap:             map[types.Type]string{},
		liftedAnonStructNames:     map[string]string{},
		subStructTypes:            map[types.Type][]types.Type{},
		packageImports:            &strings.Builder{},
		requiredUsings:            hashset.HashSet[string]{},
		importQueue:               hashset.HashSet[string]{},
		referencedForeignPackages: hashset.HashSet[string]{},
		canonicalAliasImported:    hashset.HashSet[string]{},
		importAliasesEmitted:      hashset.HashSet[string]{},
		importAliasTargets:        map[string]string{},
		importPathAliases:         map[string]string{},
		dotImportTargets:          map[string]string{},
		typeAliasDeclarations:     &strings.Builder{},
		standAloneComments:        map[token.Pos]string{},
		sortedCommentPos:          []token.Pos{},
		processedComments:         hashset.HashSet[token.Pos]{},
		newline:                   "\r\n",
		options:                   options,
		globalIdentNames:          globalIdentNames,
		globalScope:               globalScope,
		blocks:                    Stack[*strings.Builder]{},
		manualConversion:          fileEntry.manualConversion,
		handOwnedTypeNames:        fileEntry.handOwnedTypeNames,
		sourceFilePath:            entrySourcePath(fset, fileEntry),
		cgoBindings:               fileEntry.cgoBindings,
		identEscapesHeap:          fileEntry.identEscapesHeap,
		sstringEligible:           fileEntry.sstringEligible,
		ssliceEligible:            fileEntry.ssliceEligible,
		packForwardOnly:           fileEntry.packForwardOnly,
		sstringConvExprs:          fileEntry.sstringConvExprs,
	}
}

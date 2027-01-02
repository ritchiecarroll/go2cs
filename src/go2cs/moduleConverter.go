// moduleConverter.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// This file drives -recurse: recursive end-user module conversion. ModuleConverter converts a
// downloaded Go application PLUS every third-party dependency package in its transitive closure,
// in dependency order (least dependencies first), while REFERENCING (not converting) the
// pre-converted standard library. It is the module-mode counterpart to StdLibConverter; both
// order conversion through the shared DependencyGraph (dependencyGraph.go).
package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"golang.org/x/tools/go/packages"
)

// packageClass classifies a package in the input module's transitive import closure.
type packageClass int

const (
	// classStdLib — under $GOROOT/src (including GOROOT-vendored golang.org/x/…). Referenced as
	// $(go2csPath)core\… against a pre-converted stdlib; never converted here.
	classStdLib packageClass = iota
	// classApp — a package of the input (main) module. Converted.
	classApp
	// classThirdParty — a package of a non-main dependency module (module cache or a `replace`).
	// Converted.
	classThirdParty
	// classSkip — unsafe/builtin/cgo pseudo-packages, test variants, or anything unclassifiable.
	// Ignored.
	classSkip
)

// ModuleConverter converts an end-user module and its third-party dependency closure in
// dependency order, referencing the pre-converted standard library.
type ModuleConverter struct {
	options              Options
	graph                *DependencyGraph
	appPackages          map[string]bool // the input module's own packages, a nested module's left out
	startTime            time.Time
	convertedProjects    []string                   // csproj paths of successfully converted app + third-party packages
	convertedCsproj      map[string]string          // import path -> its generated .csproj path (successful conversions)
	referencedThirdParty []string                   // -recurse=module: third-party import paths left OUT of the convert-set
	lockedModules        map[string]moduleLockEntry // module-cache dependency modules in the convert-set (modulesLock.go)
	includeTestClosure   bool                       // -tests -recurse: widen the convert-set by the module's test closure (moduleTestsDriver.go)
	importerSeeds        map[string][]string        // import path -> the inline-array seeds its importers demand (inlineArrayImporterSeed.go)
	testClosures         map[string]map[string]bool // -tests -recurse: tested package -> every import path its test variants reach (moduleTestsDriver.go)
	unlisted, cgoLeftOut map[string][]string        // by package: the imports go.mod does not list, the cgo files a run without -cgo left out
	programs             map[string]bool            // the module's packages main (runHint.go)
	refused              []refusedPackage           // packages refused at a pre-emission gate and skipped (recurseRefusal.go)
	failed               []string                   // packages that failed to load or panicked, and were skipped (recurseRefusal.go)
	writeFailed          []string                   // of those, the packages that could not write their output (outputWriteError)
	failureReasons       map[string]string          // each failed package's error, for -tests -recurse's phase B (moduleTestsDriver.go)

	// -nuget-map (nugetMap.go): every third-party module of the closure, converted or only referenced; the
	// resolver's answer per module; and the source and lock warnings printed with its report.
	thirdPartyModules  map[string]thirdPartyModule
	thirdPartyPackages map[string]string // import path -> module path, for every third-party package of the closure
	nugetDecisions     []nugetMapDecision
	nugetWarnings      []string

	portableRefusals []portableRefusal // packages whose portable Go files broke a rule (portableFiles.go)
	portableExamined map[string]bool   // the same packages by import path, so none is examined twice

	portableSeen map[string]bool // the import paths of every module and package whose files the run may choose

	portableOffers map[string]portableOffer // packages with stubs whose portable Go files nobody chose, by import path
}

// NewModuleConverter creates a recursive end-user module converter.
func NewModuleConverter(options Options) *ModuleConverter {
	return &ModuleConverter{
		options:         options,
		graph:           NewDependencyGraph(),
		startTime:       time.Now(),
		convertedCsproj: make(map[string]string),
	}
}

// ConvertModule loads the module rooted at moduleDir, partitions its transitive import closure into
// standard library (referenced), third-party, and app packages, then converts the app + third-party
// packages in dependency order (least dependencies first). The standard library is not converted —
// its imports emit $(go2csPath)core references to a pre-converted stdlib (staged by deploy-core).
func (m *ModuleConverter) ConvertModule(moduleDir string) (result error) {
	// A run that ends with an error names the files it moved as well. finishRun empties both lists, so nothing is said twice.
	defer func() {
		fmt.Print(takeStaleOutputSummary())
		fmt.Print(takeEditedOutputSummary())
	}()

	// Under -tests -recurse the directory is already the copy of a go.mod-less release, and the copy is gone when the
	// user reads this: name the release (remapCopiedPaths is the identity otherwise).
	fmt.Printf("Recursively converting module at %s\n", remapCopiedPaths(moduleDir))

	// Announce the effective build tags, as -stdlib does: a bare -recurse run reports the module default
	// (safe,purego,noasm) and that it is the default; an explicit -tags reports exactly what was passed.
	fmt.Println(m.options.buildTagsAnnouncement("module"))

	// The main module's directory is the CONTEXT every module-cache package is re-loaded from — see
	// the load-shape note in processConversion. Resolve it absolute once: the per-package load sets
	// it as the go command's working directory, and a relative path would resolve against whatever
	// the process' cwd happens to be by then.
	if absModuleDir, err := filepath.Abs(moduleDir); err == nil {
		m.options.mainModuleDir = absModuleDir
	} else {
		m.options.mainModuleDir = moduleDir
	}

	// 0a. EVERY module-cache release converts from a COPY, so no go command runs with a cache directory as its main
	//     module: the dependency preflight's `go mod download` rewrote a go.mod with no go line in the cache, and wrote a
	//     go.sum there (decided 2026-11-22 at a stop line; enterModuleCacheReleaseCopy). A release that ships no
	//     go.mod (github.com/mattn/go-pointer v0.0.1, the cgo against go.* INC 4 proof; a `+incompatible` release with
	//     no requires: the synthesized go.mod names the module and nothing else) carries the go.mod the cache synthesized for it,
	//     the one go itself reads (cache/download/<escaped path>/@v/<version>.mod; read, never written). Not a go.mod
	//     overlay: go list refuses one beneath GOMODCACHE ("Files beneath GOMODCACHE must not be replaced"), where go
	//     mod download accepts it (enterModuleCacheReleaseCopy). Under -tests -recurse the driver has entered the copy
	//     already, so the directory here is the copy, outside the cache with a go.mod, and is not copied again. The copy keeps the <escaped path>@<version> leaf and lives in a
	//     work directory removed at exit, never in the output root nugetgo-pack reads. A directory inside a module (a
	//     package below its go.mod) converts as it always did: go finds the go.mod above it. Only a directory that NO
	//     go.mod covers -- none in it or above it, and no synthesized one in the cache -- is refused, by name here rather
	//     than by the preflight's "no modules specified" (INC 4 review, fold 1). All on the ABSOLUTE directory,
	//     which moduleCacheGoMod relates to GOMODCACHE (review of INC 4, MUST 1).
	if _, ok := goModFile(moduleRootDir(m.options.mainModuleDir)); !ok {
		// By its text alone, with the commands that write one (moduleInputRefusal.go).
		return refuseFolderWithoutGoMod(m.options.mainModuleDir, goModCacheDir())
	}

	if goModSource := moduleCacheReleaseGoMod(m.options.mainModuleDir); goModSource != "" {
		copyDir, leave, err := enterModuleCacheReleaseCopy(m.options.mainModuleDir, goModSource)

		if err != nil {
			return err
		}

		defer leave()

		// An error returned from here on names the release, not the copy, which is gone when the user reads it (the
		// INC 4 review, NIT). It runs before leave clears the roots, and keeps the error's chain (errors.As).
		defer func() { result = remapCopiedError(result) }()

		moduleDir, m.options.mainModuleDir = copyDir, copyDir
	}

	// 0. Every dependency must already be in the module cache and verify against the module's own
	//    go.sum: one refusal naming the missing module, not a load warning per importing package.
	if err := goModDownloadPreflight(moduleDir); err != nil {
		return err
	}

	// 1. Load the module and its full dependency closure. This load is used to DISCOVER and
	//    CLASSIFY the closure (import paths, source dirs, module identity), to build the
	//    dependency graph, and as what every package converts from (closureLoad.go).
	//    NeedModule lets us classify by module identity (main vs. dependency).
	closure, err := m.loadClosure(moduleDir)

	if err != nil {
		return err
	}

	// 2. Partition the closure and populate the convert-set (app + third-party). Stdlib packages
	//    are deliberately left OUT of the graph, so edges to them never constrain the conversion
	//    order — they are pre-converted and only referenced.
	m.partition(closure)

	// 2. (-tests -recurse) The packages only the module's TESTS need -- a test helper, a test-only
	//    dependency -- join the convert-set too, from a separate discovery load (moduleTestsDriver.go).
	if m.includeTestClosure {
		if err := m.addTestOnlyPackages(moduleDir, closure); err != nil {
			return err
		}
	}

	// 2b. -recurse=nuget with a -nuget-map source (nugetMap.go): decide which third-party modules a
	//     mapping answers and lock the answer; then SUBSTITUTE every mapped module whose published package
	//     qualifies (nugetSubstitution.go): its packages leave the convert-set before a single edge is built,
	//     so they are never converted, never in go2cs.modules.lock and never in a .slnx, and every import of
	//     one becomes an exact-pinned PackageReference.
	nugetSubstitutions = nil

	if m.options.nugetRefs {
		decisions, warnings, err := runNuGetMapResolution(m.sortedThirdPartyModules(), m.options.nugetMap, m.recurseRoot())

		if err != nil {
			return err
		}

		// -nuget-map-feed: selection reads that feed instead of nuget.org.
		nugetPackageFeed = m.options.nugetMap.feed
		substitutions, substitutionWarnings, err := substituteNuGetMappings(decisions, m.thirdPartyModules, m.recurseRoot(), m.options.nugetMap.refresh, m.options.debugMode,
			func(substitution *nugetSubstitution) (string, error) {
				return m.buildTagsUnfit(moduleDir, substitution)
			})

		if err == nil && nugetPackageFeed != "" && len(substitutions) > 0 {
			substitutionWarnings = append(substitutionWarnings, fmt.Sprintf("-nuget-map-feed %s: package versions were selected from this feed, not nuget.org; the restore needs it as a package source (nuget.config)", nugetPackageFeed))
		}

		if err != nil {
			return err
		}

		m.nugetDecisions, m.nugetWarnings = decisions, append(warnings, substitutionWarnings...)

		// A published package converted with cgo on under a run without -cgo, or the reverse, binds other files than this
		// run type-checks: a package of it that Go builds from different files is refused (cgoRecurseSubstitution.go).
		if err := m.refuseCgoSplitSubstitutions(moduleDir, substitutions); err != nil {
			return err
		}

		m.divertNuGetSubstitutions(substitutions)
		nugetSubstitutions = substitutions
	}

	// 2a. One version per module per output root (modulesLock.go): a dependency the root already
	//     holds at a DIFFERENT version is refused here, before a single package is overwritten.
	lock, err := readModulesLock(m.recurseRoot())

	if err != nil {
		return err
	}

	if err := checkModulesLock(m.recurseRoot(), lock, m.lockedModules); err != nil {
		return err
	}

	if len(m.graph.packages) == 0 {
		if m.options.moduleOnly {
			return fmt.Errorf("found no packages of the module itself to convert at %s", moduleDir)
		}

		return fmt.Errorf("found no app or third-party packages to convert in module at %s", moduleDir)
	}

	// 3. Build dependency edges among the convert-set and order least-dependencies-first, so each
	//    importer observes its dependency's finished package_info.cs (imported collision-rename
	//    aliases) before it is converted.
	m.buildEdges(closure)
	m.graph.sortAdjacency()
	m.graph.topologicalSort()

	// Expose the convert-set graph so a linkname var-pull whose forwarding project reference would
	// cycle is rejected in an END-USER module too, not only under -stdlib (see linknamePullWouldCycle).
	// A pull to the pre-converted stdlib (not a node here) resolves as acyclic — correct, since the
	// stdlib never depends back on app/third-party code.
	conversionGraph = m.graph

	// 3a. The inline-array seeds each package's importers demand (inlineArrayImporterSeed.go): read from the closure's
	//     syntax and types, so only when the closure was loaded with them (not -recurse=module).
	if !m.options.moduleOnly {
		m.importerSeeds = importerInlineArraySeeds(m.graph.sortedQueue, closure, m.options)
	}

	// 3b. What every package converts from (closureLoad.go).
	m.options.closure = m.sharedClosureLoad(closure)

	m.reportPortablePackages()

	// 4. Convert the convert-set in dependency order.
	if err := m.openRecurseOutputs(); err != nil {
		return err
	}

	m.convertAll()

	// 4b. Record the dependency versions now in the root, with the main module's go.sum hash for each
	//     and the converter that wrote them, merged over what the lock already held.
	if len(m.lockedModules) > 0 {
		hashes := goSumHashes(moduleDir)
		revision := converterRevision()

		for path, entry := range m.lockedModules {
			entry.sum = hashes[path+" "+entry.version]
			entry.converter = revision
			lock[path] = entry
		}

		if err := writeModulesLock(m.recurseRoot(), lock); err != nil {
			return fmt.Errorf("writing %s: %w", modulesLockPath(m.recurseRoot()), err)
		}
	}

	// 4a. Under -recurse=module, report the dependency packages that were referenced but deliberately
	//     left unconverted, so the unresolved references in the emitted projects are expected, listed
	//     and actionable rather than a surprise at build time.
	m.reportUnconvertedDependencies()

	// 4c. -nuget-map: the provenance report -- which layer answered each module, and that S3a has not
	//     applied any of it yet.
	if len(m.nugetDecisions) > 0 || len(m.nugetWarnings) > 0 {
		fmt.Print(formatNuGetMapReport(m.nugetDecisions, m.nugetWarnings, nugetMapSourceList(m.options.nugetMap)))
	}

	// 5. Emit a per-project .slnx next to each converted .csproj, over that project + its transitive
	//    converted dependencies + golib + the analyzer, tied to the pre-converted stdlib (referenced via
	//    $(go2csPath)core) for one dotnet build. The app's own solution thus lists its whole converted
	//    dependency closure — a build-everything solution for the app — so no separate deploy-root
	//    solution is written.
	m.generatePerProjectSolutions()

	// 6. Emit the output root's Directory.Build.props / .targets: the artifact redirection that keeps
	//    every DERIVED path (obj, bin, generator output) inside MAX_PATH regardless of how deep the
	//    converted import paths are, plus the reference-resolution default for whichever reference
	//    scheme was emitted — the go2csPath runtime-root pin under local project references, or the
	//    GoStdLibVersion default for the go.* NuGet PackageReferences under -recurse=nuget.
	m.generateRecurseBuildFiles()

	// Everything else is written; a refused or failed package still makes the run fail (finishRun, recurseRefusal.go).
	return m.finishRun()
}

// closureLoaderEnv is the environment of every load that discovers the module's closure, the production one
// (loadClosure) and the test one (addTestOnlyPackages): the converter's loader environment, for the target platform
// when one is set. Under -recurse -cgo the closure is loaded cgo-ON, as Go builds it: a cgo-only package (every file
// imports "C") has no cgo-off files, so its importers would not type-check against it otherwise. Each package's own
// load is cgo-on too (processConversion), and a package whose selected files import "C" takes the cgo route there.
func (m *ModuleConverter) closureLoaderEnv() []string {
	env := converterLoaderEnv()
	targetParts := strings.Split(m.options.targetPlatform, "/")

	if len(targetParts) == 2 {
		env = converterLoaderEnv("GOOS="+targetParts[0], "GOARCH="+targetParts[1])
	}

	if m.options.parseCgoTargets {
		env = append(env, "CGO_ENABLED=1")
	}

	return env
}

// loadClosure loads the module at moduleDir and returns its transitive import closure keyed by
// import path (roots + every reachable import, including the standard library, which is classified
// out later).
func (m *ModuleConverter) loadClosure(moduleDir string) (map[string]*packages.Package, error) {
	// Discovery mode: names, source dirs, the import graph and module identity — everything
	// partition/buildEdges read, and nothing more.
	mode := packages.NeedName | packages.NeedFiles | packages.NeedImports | packages.NeedDeps | packages.NeedModule

	if !m.options.moduleOnly {
		// Type-check the whole graph once: every package of it converts from this load
		// (closureLoad.go). Under -recurse=module the third-party closure is NOT being converted,
		// and the point of the mode is that its type errors — the ones that make an unconvertible
		// dependency graph block the app — never enter the picture.
		mode |= packages.LoadAllSyntax
	}

	cfg := &packages.Config{
		Mode:       mode,
		Dir:        moduleDir,
		BuildFlags: m.options.loaderBuildFlags(),
		Env:        m.closureLoaderEnv(),
	}
	cfg.ParseFile = parseFor(cfg)

	resetPortablePackages()
	pkgs, err := loadPackages(cfg, "./...")

	if err == nil {
		pkgs, err = m.usePortableModuleFiles(pkgs, cfg, "./...")
	}

	if err != nil {
		return nil, fmt.Errorf("failed to load module at %q: %w", moduleDir, err)
	}

	if len(pkgs) == 0 {
		return nil, refuseModuleWithoutPackages(moduleDir, m.options)
	}

	// Report load errors on the root (app) packages as warnings — non-fatal, since a package with
	// errors may still convert usefully (success criterion is a buildable solution; partial compile
	// is acceptable at this stage).
	for _, pkg := range pkgs {
		for _, e := range pkg.Errors {
			log.Print(remapCopiedPaths(fmt.Sprintf("WARNING: load error in %s: %v", pkg.PkgPath, e)))
		}
	}

	// Collect the transitive closure (roots + all reachable imports), deduped by import path.
	closure := make(map[string]*packages.Package)

	suppliedModules = nil

	var walk func(p *packages.Package)

	walk = func(p *packages.Package) {
		if p == nil {
			return
		}

		if _, seen := closure[p.PkgPath]; seen {
			return
		}

		closure[p.PkgPath] = p
		recordSuppliedModule(p)

		for _, imp := range p.Imports {
			walk(imp)
		}
	}

	for _, p := range pkgs {
		walk(p)
	}

	return closure, nil
}

// classify buckets a package by source location and module identity — more robust than a
// dotted-domain heuristic: stdlib is recognized by its location under $GOROOT/src (covering
// GOROOT-vendored packages too), the app by main-module membership, and third-party by
// dependency-module membership.
func (m *ModuleConverter) classify(pkg *packages.Package) packageClass {
	pkgPath := pkg.PkgPath

	// Pseudo-packages: unsafe and builtin have no real source to convert, and C is cgo.
	if pkgPath == "unsafe" || pkgPath == "builtin" || pkgPath == "C" {
		return classSkip
	}

	// An external test variant, `p_test [p.test]`, is converted with the package it tests. ForTest says that it is one;
	// the path alone does not, because a folder may end in _test too (client-go's kubernetes_test is its own package).
	if pkg.ForTest != "" && pkgPath == pkg.ForTest+"_test" {
		return classSkip
	}

	if pkg.Dir == "" {
		return classSkip
	}

	// Standard library (including GOROOT-vendored golang.org/x/… under $GOROOT/src/vendor).
	if isPathUnder(pkg.Dir, filepath.Join(m.options.goRoot, "src")) {
		return classStdLib
	}

	// The input module's own packages.
	if pkg.Module != nil && pkg.Module.Main {
		return classApp
	}

	// A dependency module (module cache or a `replace`).
	if pkg.Module != nil {
		return classThirdParty
	}

	// No module and not under GOROOT — unexpected in module mode; leave it referenced-only.
	return classSkip
}

// addToConvertSet adds an app or third-party package to the graph -- reporting false for a third-party
// package -recurse=module keeps referenced-only -- and records what the rest of the run keys on: the
// main module's path (outputDirFor and reference emission route the app's packages to src\ and every
// dependency to pkg\), and a module-cache dependency's selected version (modulesLock.go; a local
// replace has no version to lock).
func (m *ModuleConverter) addToConvertSet(pkg *packages.Package) bool {
	if pkg.Module != nil && pkg.Module.Main {
		if m.appPackages == nil {
			m.appPackages = make(map[string]bool)
		}

		m.appPackages[pkg.PkgPath] = true
		m.graph.AddPackage(pkg.PkgPath, pkg.Dir)
		m.options.mainModulePath = pkg.Module.Path
		return true
	}

	// -recurse=module: keep the dependency OUT of the convert-set. Its references are still emitted
	// (getRecurseDependencyInfo routes it to pkg\<import-path> from the import path alone, not from
	// anything converted), so converting it later into the same output root resolves them — but
	// nothing about it can fail this run.
	if m.options.moduleOnly {
		return false
	}

	m.graph.AddPackage(pkg.PkgPath, pkg.Dir)

	if pkg.Module != nil && pkg.Module.Replace == nil && pkg.Module.Version != "" {
		if m.lockedModules == nil {
			m.lockedModules = make(map[string]moduleLockEntry)
		}

		m.lockedModules[pkg.Module.Path] = moduleLockEntry{path: pkg.Module.Path, version: pkg.Module.Version}
	}

	return true
}

// partition classifies every closure package and adds the convert-set to the graph, printing a
// one-line census. The convert-set is the app + third-party packages, or — under -recurse=module —
// the app's packages alone, with the third-party packages recorded as referenced-only.
func (m *ModuleConverter) partition(closure map[string]*packages.Package) {
	var appCount, thirdPartyCount, stdlibCount, skipCount int

	for pkgPath, pkg := range closure {
		switch m.classify(pkg) {
		case classApp:
			m.addToConvertSet(pkg)
			appCount++
		case classThirdParty:
			thirdPartyCount++
			m.recordThirdPartyModule(pkg)

			if !m.addToConvertSet(pkg) {
				m.referencedThirdParty = append(m.referencedThirdParty, pkgPath)
			}
		case classStdLib:
			stdlibCount++
		case classSkip:
			skipCount++
		}
	}

	if m.options.moduleOnly {
		fmt.Printf("Closure: %d packages discovered — converting %d app, referencing %d third-party + %d stdlib (%d skipped)\n",
			len(closure), appCount, thirdPartyCount, stdlibCount, skipCount)
		return
	}

	fmt.Printf("Closure: %d packages discovered — converting %d app + %d third-party, referencing %d stdlib (%d skipped)\n",
		len(closure), appCount, thirdPartyCount, stdlibCount, skipCount)
}

// recordThirdPartyModule notes a third-party package's module -- its path, the selected version, and
// whether a replace directive supplies it -- for the -nuget-map resolver, which decides per MODULE.
func (m *ModuleConverter) recordThirdPartyModule(pkg *packages.Package) {
	if pkg.Module == nil {
		return
	}

	if m.thirdPartyModules == nil {
		m.thirdPartyModules = make(map[string]thirdPartyModule)
	}

	m.thirdPartyModules[pkg.Module.Path] = thirdPartyModule{path: pkg.Module.Path, version: pkg.Module.Version, replaced: pkg.Module.Replace != nil}

	if m.thirdPartyPackages == nil {
		m.thirdPartyPackages = make(map[string]string)
	}

	m.thirdPartyPackages[pkg.PkgPath] = pkg.Module.Path
}

// divertNuGetSubstitutions takes every package of a substituted module out of this run: out of the
// convert-set, out of the dependency versions go2cs.modules.lock records, and out of the -recurse=module
// "referenced but not converted" list, since a PackageReference now resolves it.
func (m *ModuleConverter) divertNuGetSubstitutions(substitutions map[string]*nugetSubstitution) {
	if len(substitutions) == 0 {
		return
	}

	for pkgPath, modulePath := range m.thirdPartyPackages {
		if _, substituted := substitutions[modulePath]; substituted {
			m.graph.RemovePackage(pkgPath)
		}
	}

	for modulePath := range substitutions {
		delete(m.lockedModules, modulePath)
	}

	kept := m.referencedThirdParty[:0]

	for _, pkgPath := range m.referencedThirdParty {
		if _, substituted := substitutions[m.thirdPartyPackages[pkgPath]]; !substituted {
			kept = append(kept, pkgPath)
		}
	}

	m.referencedThirdParty = kept
}

// sortedThirdPartyModules returns the recorded third-party modules in module-path order.
func (m *ModuleConverter) sortedThirdPartyModules() []thirdPartyModule {
	modules := make([]thirdPartyModule, 0, len(m.thirdPartyModules))

	for _, mod := range m.thirdPartyModules {
		modules = append(modules, mod)
	}

	sort.Slice(modules, func(i, j int) bool { return modules[i].path < modules[j].path })
	return modules
}

// reportUnconvertedDependencies lists the third-party packages -recurse=module referenced without
// converting. Their generated project references point into the output root's pkg\ tree, where
// nothing has been written yet, so the emitted solution does not build until those packages are
// converted there — a deliberate trade the mode makes, printed rather than left to be discovered.
func (m *ModuleConverter) reportUnconvertedDependencies() {
	if len(m.referencedThirdParty) == 0 {
		return
	}

	sort.Strings(m.referencedThirdParty)

	const listLimit = 25

	fmt.Printf("\nThird-party packages referenced but NOT converted (-recurse=module): %d\n", len(m.referencedThirdParty))

	for i, pkgPath := range m.referencedThirdParty {
		if i == listLimit {
			fmt.Printf("  ... and %d more\n", len(m.referencedThirdParty)-listLimit)
			break
		}

		fmt.Printf("  %s\n", pkgPath)
	}

	fmt.Printf("Each is referenced as %s, so the converted projects will not build until those packages\n"+
		"are converted into the same output root (or the module is re-converted without =module).\n",
		filepath.Join(m.recurseRoot(), "pkg", "<import-path>", "<name>.csproj"))
}

// buildEdges records intra-convert-set dependency edges for every convert-set package. Imports to
// the standard library (not in the convert-set) are filtered out by the graph, so they never
// constrain the order.
func (m *ModuleConverter) buildEdges(closure map[string]*packages.Package) {
	for pkgPath, pkg := range closure {
		if !m.graph.Contains(pkgPath) {
			continue
		}

		imports := make([]string, 0, len(pkg.Imports))

		for importPath, imported := range pkg.Imports {
			imports = append(imports, m.noteImport(pkgPath, importPath, imported))
		}

		m.notePackage(pkg)
		m.graph.addImportEdges(pkgPath, imports)
	}
}

// recurseRoot returns the writable root for recursively generated app/dependency projects. It falls
// back to go2csPath for callers constructed programmatically and for the established one-positional
// CLI form, preserving the original layout.
func (m *ModuleConverter) recurseRoot() string {
	if m.options.recurseOutputRoot != "" {
		return m.options.recurseOutputRoot
	}

	return m.options.go2csPath
}

// outputDirFor returns where a convert-set package's C# output is written, in a parallel tree under
// the recurse output root that keeps the original Go source pure (nothing is written in place). The
// app's own packages (the main module) go to <output>\src\<import-path>; every dependency —
// module-cache or a co-located `replace` — goes to <output>\pkg\<import-path>. The path is built from
// the version-free import path, so a module-cache dep's @version segment is dropped, and it matches
// the reference getRecurseDependencyInfo emits, so reference and output agree.
func (m *ModuleConverter) outputDirFor(pkgPath string) string {
	root := "pkg"

	if isMainModulePackage(pkgPath, m.options.mainModulePath) {
		root = "src"
	}

	return filepath.Join(m.recurseRoot(), root, filepath.FromSlash(pkgPath))
}

// convertPackageFaultHook, when set, is called before each package's conversion in convertAll; an error from it fails
// that package as a load failure does. Tests set it to fail a chosen package without depending on a converter defect,
// as visitFileFaultHook drops a chosen file (droppedFiles.go): no known source shape fails a whole package there.
var convertPackageFaultHook func(pkgPath string) error

// convertAll converts every convert-set package in the sorted (least-dependencies-first) order,
// surviving a panic OR a load failure in any single package so the rest still convert (partial
// compile acceptable) — one unloadable dependency must not discard the packages queued behind it.
func (m *ModuleConverter) convertAll() {
	total := len(m.graph.sortedQueue)
	fmt.Printf("Converting %d %s in dependency order...\n", total, plural(total, "package", "packages"))

	var failed []string

	// Wall time per package, for the slowest-packages summary at the end of the run. A recurse
	// conversion prints one line per package over hundreds or thousands of them, so a single
	// pathological package is invisible in the scroll: issue #33's bsoncodec was identified only
	// because the run never got PAST it. This makes an outlier legible afterwards even when the run
	// completes — which is how a superlinearity gets caught while it is still merely slow.
	durations := make([]packageDuration, 0, total)

	for i, pkgPath := range m.graph.sortedQueue {
		pkg := m.graph.packages[pkgPath]
		outputDir := m.outputDirFor(pkgPath)

		// Printed BEFORE the conversion and terminated immediately: when a package does not finish,
		// this line is the only record of which one, and it is what the issue-#33 reporter read the
		// failing package off. Do not defer it to append a duration — a dangling line interleaves
		// with the stderr warnings a conversion emits whenever the two streams are merged.
		fmt.Printf("[%d/%d] Converting %s\n", i+1, total, pkgPath)

		start := time.Now()

		err := stallWatch(pkgPath, func() (err error) {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("panic converting %s: %v", pkgPath, r)
				}
			}()

			// Name the package being converted, so a module-cache load can be issued by IMPORT PATH
			// from the main module rather than by directory from inside the cache (processConversion).
			packageOptions := m.options
			packageOptions.packageImportPath = pkgPath
			packageOptions.programDependencies = m.sortedThirdPartyModules()
			packageOptions.inlineArrays = withImporterSeeds(m.options.inlineArrays, pkgPath, nameSet(m.importerSeeds[pkgPath]...))

			// A refused package is skipped and the run goes on (recurseRefusal.go), under -tests -recurse too: its
			// phase B then names each tested package the refusal reaches (moduleTestsDriver.go).
			packageOptions.skipRefusedPackages = true

			if convertPackageFaultHook != nil {
				if err := convertPackageFaultHook(pkgPath); err != nil {
					return err
				}
			}

			return processConversion(pkg.Dir, true, outputDir, packageOptions)
		})

		// Recorded for FAILED packages too: one that burns minutes before failing is exactly the row
		// worth seeing, and the error path below skips the rest of this iteration.
		durations = append(durations, packageDuration{path: pkgPath, elapsed: time.Since(start)})

		var refusal *packageRefusal

		if errors.As(err, &refusal) {
			// Its diagnostics are printed above as errors; it gets no project.
			log.Printf("%v; skipped, no project written", refusal)
			m.refused = append(m.refused, refusedPackage{path: pkgPath, code: refusal.code})
			continue
		}

		if err != nil {
			log.Printf("WARNING: %v", err)
			failed = append(failed, pkgPath)

			if m.failureReasons == nil {
				m.failureReasons = make(map[string]string)
			}

			m.failureReasons[pkgPath] = err.Error()

			if writeErr := (*outputWriteError)(nil); errors.As(err, &writeErr) {
				m.writeFailed = append(m.writeFailed, pkgPath)
			}

			continue
		}

		// Record the generated project so the solution can list it. processConversion names the
		// csproj after getProjectName(pkg.Dir) (the dotted module/import path) in the output dir,
		// through the same projectFileBaseName budget, so solution entry and emitted file agree.
		projectName, _ := getProjectName(pkg.Dir, m.options)
		csproj := filepath.Join(outputDir, projectFileBaseName(projectName)+".csproj")
		m.convertedProjects = append(m.convertedProjects, csproj)
		m.convertedCsproj[pkgPath] = csproj
		recordOutputs(csproj)
	}

	fmt.Printf("\nRecursive conversion complete in %s: %d/%d packages converted",
		formatDuration(time.Since(m.startTime)), total-len(failed)-len(m.refused)-m.incomplete(), total)

	if note := m.refusedNote(); note != "" {
		fmt.Print(note)
	}

	if len(failed) > 0 {
		fmt.Printf(" (%d failed: %s)", len(failed), strings.Join(failed, ", "))
	}

	fmt.Println()

	m.failed = failed
	m.reportRefusedPackages(m.refused)
	reportSlowestPackages(durations)
}

// packageDuration pairs a package's import path with its wall-clock conversion time.
type packageDuration struct {
	path    string
	elapsed time.Duration
}

// slowestPackageCount is how many rows reportSlowestPackages prints. Enough to show a cluster rather
// than a single outlier — a whole SHAPE of package being slow reads differently from one bad one.
const slowestPackageCount = 10

// reportSlowestPackages prints the longest per-package conversions of the run, slowest first.
//
// It answers two standing questions with a number instead of an assertion. First, whether any single
// package is anomalous: conversion averages well under a second per package for the standard library
// and a few seconds under -recurse, so a package an order of magnitude off that is worth a look
// before it becomes an issue report. Second, where a recurse run actually spends its time — every
// third-party package is re-loaded through go/packages individually, which is suspected to dominate;
// this is the measurement that would settle it.
func reportSlowestPackages(durations []packageDuration) {
	if len(durations) < 2 {
		return
	}

	slowest := make([]packageDuration, len(durations))
	copy(slowest, durations)

	sort.SliceStable(slowest, func(i, j int) bool {
		return slowest[i].elapsed > slowest[j].elapsed
	})

	count := min(slowestPackageCount, len(slowest))

	fmt.Printf("\nSlowest %d of %d packages:\n", count, len(slowest))

	for _, entry := range slowest[:count] {
		fmt.Printf("  %8s  %s\n", formatDuration(entry.elapsed), entry.path)
	}
}

// transitiveConvertedDeps returns the import paths of pkgPath's transitive dependencies within the
// convert-set (the app + third-party graph), in deterministic (sorted) order. Standard-library
// imports are not graph nodes, so they are naturally excluded.
func (m *ModuleConverter) transitiveConvertedDeps(pkgPath string) []string {
	seen := make(map[string]bool)

	var visit func(p string)

	visit = func(p string) {
		pkg, ok := m.graph.packages[p]

		if !ok {
			return
		}

		for _, dep := range pkg.Dependencies {
			if !seen[dep] {
				seen[dep] = true
				visit(dep)
			}
		}
	}

	visit(pkgPath)

	deps := make([]string, 0, len(seen))

	for dep := range seen {
		deps = append(deps, dep)
	}

	sort.Strings(deps)

	return deps
}

// relSolutionPath renders target as a forward-slash path relative to baseDir (the solution's own
// directory), falling back to the absolute path if no relative one can be formed (e.g. a different
// drive on Windows).
func relSolutionPath(baseDir, target string) string {
	if rel, err := filepath.Rel(baseDir, target); err == nil {
		return filepath.ToSlash(rel)
	}

	return filepath.ToSlash(target)
}

// generatePerProjectSolutions writes, next to each converted project's .csproj, a sibling .slnx over
// that project plus its transitive converted dependencies and the shared golib runtime and go2cs-gen
// analyzer. The standard library is referenced (via $(go2csPath)core), not listed. Building that one
// solution builds the project and everything it needs from the convert-set — so the app (whose solution
// lists its whole converted dependency closure) or any single package can be opened/built on its own.
// The solution's own (anchor) project is marked the VS default startup project. Projects are grouped into
// solution folders mirroring the %GOPATH% layout — the app's own (main-module) packages under src, their
// dependency packages under pkg, and the go2cs runtime/analyzer under core — emitted in that enforced
// order. Project paths are relative to the .slnx's own directory; the runtime/analyzer live under the
// deploy root ($(go2csPath)core\golib, $(go2csPath)gen\go2cs-gen).
//
// Only under -recurse=nuget. Under local project references no solution is written, because the dotnet
// CLI builds a solution it finds in the folder in place of the project beside it, and a solution assigns
// a configuration only to the projects it lists. Every $(go2csPath)core project it did not list therefore
// built in its default configuration, Debug: a bare `dotnet build -c Release` of a fmt + strings program
// produced 45 Debug assemblies of 46, and a bare `dotnet publish` published golib in its own right and
// failed IL1034. Listing the whole core closure was measured and rejected — the solution publish then
// published all 66 core libraries in their own right, and two builds of one raced on its deps.json. With
// no solution the same commands build the project, and read 0 Debug assemblies. Under -recurse=nuget the
// standard library is PackageReferences, so the solution lists every local project the build has.
//
// A re-conversion into an output root an earlier converter wrote would leave that converter's solution
// behind, and the CLI would keep building it, so a local-reference solution this converter would have
// written byte for byte is removed; any other is left with a warning.
func (m *ModuleConverter) generatePerProjectSolutions() {
	golibCsproj := filepath.Join(m.options.go2csPath, "core", "golib", "golib.csproj")
	genCsproj := filepath.Join(m.options.go2csPath, "gen", "go2cs-gen", "go2cs-gen.csproj")

	written := 0

	for _, pkgPath := range m.graph.sortedQueue {
		csproj, ok := m.convertedCsproj[pkgPath]

		if !ok {
			continue // this package failed to convert — no project to anchor a solution on
		}

		projectDir := filepath.Dir(csproj)

		// Group the anchor project + every transitive converted dependency by %GOPATH% root: the app's
		// own (main-module) packages under src, their dependency packages under pkg. golib + the analyzer
		// are the go2cs runtime under core. The standard library is referenced (via $(go2csPath)core),
		// not listed. Classify by import path (the same rule that routed each package's output), so this
		// agrees with the src\/pkg\ output tree regardless of the .slnx-relative path shape.
		var srcProjects, pkgProjects []string

		for _, importPath := range append([]string{pkgPath}, m.transitiveConvertedDeps(pkgPath)...) {
			memberCsproj, ok := m.convertedCsproj[importPath]

			if !ok {
				continue // this dependency failed to convert — nothing to list
			}

			rel := relSolutionPath(projectDir, memberCsproj)

			if isMainModulePackage(importPath, m.options.mainModulePath) {
				srcProjects = append(srcProjects, rel)
			} else {
				pkgProjects = append(pkgProjects, rel)
			}
		}

		// Under -recurse=nuget golib and the analyzer are NuGet packages (go.lib / go.gen), not local
		// projects, so they are omitted from the solution — the /core/ folder then has no members and is
		// skipped by buildRecurseSolutionXML's empty-folder guard.
		var coreProjects []string

		if !m.options.nugetRefs {
			coreProjects = []string{
				relSolutionPath(projectDir, golibCsproj),
				relSolutionPath(projectDir, genCsproj),
			}
		}

		sort.Strings(srcProjects)
		sort.Strings(pkgProjects)
		sort.Strings(coreProjects)

		// Enforced folder order — src, then pkg, then core — deliberately NOT alphabetic.
		folders := []solutionFolder{
			{name: "/src/", projects: srcProjects},
			{name: "/pkg/", projects: pkgProjects},
			{name: "/core/", projects: coreProjects},
		}

		// The solution's own project is its VS default startup project (for the app, the runnable exe).
		anchorRel := relSolutionPath(projectDir, csproj)

		contents := buildRecurseSolutionXML(folders, anchorRel)
		slnxFile := filepath.Join(projectDir, strings.TrimSuffix(filepath.Base(csproj), ".csproj")+".slnx")

		if !m.options.nugetRefs {
			retireLocalReferenceSolution(slnxFile, contents)
			continue
		}

		if needToWriteFile(slnxFile, []byte(contents)) {
			if err := os.WriteFile(slnxFile, []byte(contents), 0644); err != nil {
				fmt.Printf("WARNING: failed to write per-project solution %q: %v\n", slnxFile, err)
				continue
			}
		}

		written++
	}

	if written > 0 {
		fmt.Printf("Per-project solutions generated: %d (one .slnx next to each converted .csproj)\n", written)
	}
}

// retireLocalReferenceSolution removes the per-project solution an earlier converter wrote beside a
// local-reference project (see generatePerProjectSolutions), but only when its bytes are exactly what
// that converter wrote; a solution with any other content may be the user's, and is left in place with
// a warning, since building it still builds the unlisted core projects Debug.
func retireLocalReferenceSolution(slnxFile string, generated string) {
	existing, err := os.ReadFile(slnxFile)

	if err != nil {
		return
	}

	if string(existing) != generated {
		fmt.Printf("WARNING: %s does not match the solution go2cs wrote here and was left in place. `dotnet build` in this\n", slnxFile)
		fmt.Printf("         folder builds it instead of the project, and the core projects it does not list build\n")
		fmt.Printf("         Debug; build or publish the .csproj instead, or remove the solution.\n")
		return
	}

	if err := os.Remove(slnxFile); err != nil {
		fmt.Printf("WARNING: failed to remove the earlier go2cs solution %q: %v\n", slnxFile, err)
		return
	}

	fmt.Printf("Removed the earlier go2cs solution %s: build or publish the .csproj\n", slnxFile)
}

// generatedBuildFileMarker identifies a Directory.Build.props/.targets this converter wrote, so a
// re-conversion refreshes its own file while a user-authored or deploy-core one is left alone.
const generatedBuildFileMarker = "<!-- Generated by go2cs -recurse. -->"

// recurseGo2CSPathPin is the go2csPath default an output root's Directory.Build.props writes when the output root is
// not itself the runtime root. -recurse output is a source artifact that is built and shipped elsewhere, so the pin
// names a machine path only when the operator TYPED one (COORD's ruling, 2026-11-10):
//   - -go2cspath given: that path, absolute, as before (issue #36's pin);
//   - the GO2CSPATH environment variable chose it: `$(GO2CSPATH)`, which MSBuild reads from the environment at build
//     time, so the value the converter used is the one the build uses, without writing it down;
//   - neither, the resolved default: the user profile's go2cs folder through MSBuild's own GetFolderPath, the same
//     default resolveGo2CSPathDefault answered, written portably.
//
// The pin is kept in every case rather than left to the csproj template: the template's DEBUG default is
// $(SolutionDir), and -recurse emits no solution, so dropping it would re-open issue #36 for a Debug build.
func recurseGo2CSPathPin(options Options) string {
	switch {
	case options.go2csPathExplicit:
		runtimeRoot := options.go2csPath

		if abs, err := filepath.Abs(runtimeRoot); err == nil {
			runtimeRoot = abs
		}

		return filepath.ToSlash(runtimeRoot) + "/"
	case options.go2csPathFromEnv:
		return "$([MSBuild]::EnsureTrailingSlash('$(GO2CSPATH)'))"
	default:
		return "$([MSBuild]::EnsureTrailingSlash('$([System.Environment]::GetFolderPath(SpecialFolder.UserProfile))'))go2cs/"
	}
}

// generateRecurseBuildFiles writes the output root's Directory.Build.props and Directory.Build.targets.
//
// Their job is to bound every DERIVED path. The converted tree mirrors Go import paths, which are
// unbounded, and MSBuild then hangs its own artifacts beneath each project: obj\Debug\net9.0\<AssemblyName>.*,
// bin\Debug\net9.0\, and the generator output EmitCompilerGeneratedFiles writes to Generated\. Those
// multiply the import path rather than merely repeating it — measured on issue #35's reporter's tree,
// 1,570 of 1,725 projects produced a generator path over MAX_PATH and 22 an obj path over it, at an
// output root of only 28 characters. Redirecting the three roots to one short, flat location keeps them
// all inside the limit no matter how deep the import path runs, and costs nothing in identity: what
// moves is regenerated on every build and git-ignored.
//
// The per-project token is a hash rather than the project name deliberately. .NET's built-in
// UseArtifactsOutput/ArtifactsPath was evaluated first and does not fit: it lays artifacts out under
// $(ArtifactsPath)\obj\$(MSBuildProjectName)\<config>\, and the project name IS the long thing here —
// measured at a 13-character output root, the deepest package still landed a 309-character artifact.
// A 12-hex-character hash of the project's output-root-relative directory is short, stable across
// machines (the key is relative, so it does not move with the root), and collision-free in practice
// (48 bits against a few thousand projects). The -tests project of a package lies in the package's own directory, so
// its key says that it is the test project (a "|" is in no import path): the two shared one obj and one bin until then,
// where each writes an obj/<config>/<tfm>/apphost, and the next build of the program copied the tests' one as its own.
//
// Under local project references (the default), the props also defaults go2csPath — the MSBuild
// property every emitted $(go2csPath)core\... / golib / analyzer reference composes from — to the
// runtime root this conversion resolved against. The -go2cspath COMMAND-LINE flag is a
// conversion-time input only, and before issue #36 its value never reached the emitted build
// files: an isolated output root fell back to the csproj template's $(USERPROFILE)/go2cs/ default
// and no stdlib reference resolved. When the output root IS the runtime root the pin stays
// relative ($(MSBuildThisFileDirectory), the deploy-core form, so the tree can move as a unit);
// an isolated output root pins the absolute resolved root, which a re-conversion refreshes. The
// Condition keeps it a default: an env var, a -p:go2csPath global, or a higher props still wins.
//
// Under -recurse=nuget the props instead defaults GoStdLibVersion — the version every emitted go.*
// PackageReference resolves — to the converter's Go minor, floating on the patch and revision (e.g.
// 1.26.*), so a freshly converted project restores the newest release of that minor from nuget.org; a
// tree that references a module's own package takes the converter's release exactly (goStdLibVersionDefault). A
// consumer value (this file, a higher Directory.Build.props, a -p:GoStdLibVersion global) overrides it via the Condition.
//
// Generated-file output has to be redirected from the .TARGETS rather than the .props, because the
// csproj TEMPLATE sets CompilerGeneratedFilesOutputPath in the project body and a props import loses to
// it. Directory.Build.targets is imported after the body, so it wins — and the template is left byte-for
// byte unchanged, which is what keeps the standard library and the behavioral corpus at zero movement.
func (m *ModuleConverter) generateRecurseBuildFiles() {
	root := m.recurseRoot()

	propsLines := []string{
		"<Project>",
		"",
		"  " + generatedBuildFileMarker,
		"",
		"  <!-- Derived build output (obj, bin) is redirected to one short, flat location. The converted",
		"       tree mirrors Go import paths, which are unbounded, and Windows caps a path at 260",
		"       characters; keeping MSBuild's artifacts out of the deep tree is what makes a deeply",
		"       nested package buildable. The per-project token is a hash of the project's location",
		"       relative to this file, so it is short, stable, and independent of where the tree sits. A",
		"       package's test project lies in the package's folder, so its name counts too: with one",
		"       folder for both, the build of the tests made the program's executable start the tests. -->",
		"  <PropertyGroup Condition=\"'$(Go2csArtifactsRoot)' == ''\">",
		"    <Go2csArtifactsRoot>$(MSBuildThisFileDirectory).artifacts\\</Go2csArtifactsRoot>",
		"  </PropertyGroup>",
		"",
		"  <PropertyGroup Condition=\"'$(Go2csArtifactToken)' == ''\">",
		"    <Go2csProjectKey>$([MSBuild]::MakeRelative($(MSBuildThisFileDirectory), $(MSBuildProjectDirectory)))</Go2csProjectKey>",
		"    <Go2csProjectKey Condition=\"$(MSBuildProjectName.EndsWith('.tests'))\">$(Go2csProjectKey)|$(MSBuildProjectName)</Go2csProjectKey>",
		"    <Go2csProjectHash>$([MSBuild]::StableStringHash($(Go2csProjectKey), 'Sha256'))</Go2csProjectHash>",
		"    <Go2csArtifactToken>$(Go2csProjectHash.Substring(0, 12))</Go2csArtifactToken>",
		"  </PropertyGroup>",
		"",
		"  <PropertyGroup>",
		"    <BaseIntermediateOutputPath>$(Go2csArtifactsRoot)obj\\$(Go2csArtifactToken)\\</BaseIntermediateOutputPath>",
		"    <BaseOutputPath>$(Go2csArtifactsRoot)bin\\$(Go2csArtifactToken)\\</BaseOutputPath>",
		"  </PropertyGroup>",
	}

	// Under local project references, default go2csPath to the runtime root this conversion resolved
	// its $(go2csPath)core\... / golib / analyzer references against (issue #36: the -go2cspath flag
	// is a conversion-time input, so without this pin an isolated output root fell back to the csproj
	// template's $(USERPROFILE)/go2cs/ default and nothing resolved). Relative when the output root IS
	// the runtime root; otherwise recurseGo2CSPathPin, which names a machine path only when the operator
	// typed one. The Condition keeps it an overridable default.
	if !m.options.nugetRefs {
		pin := "$(MSBuildThisFileDirectory)"

		if !samePath(root, m.options.go2csPath) {
			pin = recurseGo2CSPathPin(m.options)
		}

		propsLines = append(propsLines,
			"",
			"  <!-- The go2cs runtime root: every stdlib/runtime/analyzer ProjectReference in the converted",
			"       projects composes from $(go2csPath), e.g. $(go2csPath)core/fmt/fmt.csproj. Defaulted to",
			"       the root this conversion resolved against (-go2cspath). Override by setting a go2csPath",
			"       environment variable or a -p:go2csPath build global, or by editing this value. -->",
			"  <PropertyGroup Condition=\"'$(go2csPath)' == ''\">",
			fmt.Sprintf("    <go2csPath>%s</go2csPath>", pin),
			"  </PropertyGroup>",
		)

		propsLines = append(propsLines, recurseTargetPlatformLines(m.options.targetPlatform)...)
	}

	// Default GoStdLibVersion to the converter's Go minor, floating on the patch and revision. Omitted if the
	// Go version can't be resolved (then a consumer must define GoStdLibVersion for restore to succeed).
	if m.options.nugetRefs {
		if version, comment := m.goStdLibVersionDefault(); version != "" {
			propsLines = append(propsLines, "")
			propsLines = append(propsLines, comment...)
			propsLines = append(propsLines,
				"  <PropertyGroup Condition=\"'$(GoStdLibVersion)' == ''\">",
				fmt.Sprintf("    <GoStdLibVersion>%s</GoStdLibVersion>", version),
				"  </PropertyGroup>",
			)
		}

		// Pin the COMPILE surface to the platform this closure was converted FOR. The converter reads
		// each go.* dependency's metadata record for the target GOOS (stdLibExportedMetadata), and go.lib's
		// buildTransitive targets pick the matching runtimes/<rid>/lib twin as the compile asset; left
		// to its own default that choice follows the BUILD host, so a linux conversion built on windows,
		// a windows conversion built under WSL, or a host with no shipped twin compiled one flavor's
		// metadata against another's assembly (CS0426/CS0118). go.lib.targets honors this property
		// first; the Condition keeps a consumer value winning.
		if rid := compileRuntimeIdentifierForTarget(m.options.targetPlatform); rid != "" {
			propsLines = append(propsLines,
				"",
				"  <!-- The compile surface of the go.* packages: the platform this tree was converted for. go.lib's",
				"       RID-selected compile asset reads it; override it here (or with a -p: global) only together",
				"       with a re-conversion for the other platform. -->",
				"  <PropertyGroup Condition=\"'$(GoCompileRuntimeIdentifier)' == ''\">",
				fmt.Sprintf("    <GoCompileRuntimeIdentifier>%s</GoCompileRuntimeIdentifier>", rid),
				"  </PropertyGroup>",
			)
		}
	}

	propsLines = append(propsLines, "", "</Project>", "")

	// Under package references the file is go.lib's. go.lib.targets, which NuGet imports before this root's targets, names
	// it, and does not import it itself: that would reach a consumer's own C# library too.
	outputTargetsImport := "  <Import Project=\"$(go2csPath)core/golib/buildTransitive/go.lib.output.targets\"\r\n" +
		"          Condition=\"'$(GoLibOutputTargetsImported)' != 'true' and '$(go2csPath)' != '' and Exists('$(go2csPath)core/golib/buildTransitive/go.lib.output.targets')\" />"

	if m.options.nugetRefs {
		outputTargetsImport = "  <Import Project=\"$(_GoLibOutputTargets)\"\r\n" +
			"          Condition=\"'$(GoLibOutputTargetsImported)' != 'true' and '$(_GoLibOutputTargets)' != ''\" />"
	}

	targetsLines := []string{
		// TreatAsLocalProperty lets the library group below turn PublishAot off although the command line sets it. go.lib's
		// GO2CS3005 also reads it, to tell a tree converted by 1.26.12.1 from an older one (convertedWith.go).
		"<Project " + unrecordedTargetsTrait + ">",
		"",
		"  " + generatedBuildFileMarker,
		"",
		"  <!-- Source-generator output follows obj and bin out of the deep tree. This has to live in the",
		"       .targets rather than the .props: the generated .csproj sets CompilerGeneratedFilesOutputPath",
		"       in the project body, which beats any .props value, and .targets is imported after the body.",
		"       NOTE the deliberate absence of a trailing separator, unlike the two paths above: this value",
		"       reaches csc as /generatedfilesout:\"<path>\", and a trailing backslash there escapes the",
		"       closing quote, so the compiler is handed the directory as a FILE name and fails CS2021.",
		"       Both properties come from the -recurse Directory.Build.props. Run in place in a deploy-core",
		"       root, that props is deploy-core's and is kept, so neither is defined; without the guard every",
		"       project would share the one directory \"gen\\\" and fail CS2021 the same way. -->",
		"  <PropertyGroup Condition=\"'$(EmitCompilerGeneratedFiles)' == 'true' and '$(Go2csArtifactsRoot)' != '' and '$(Go2csArtifactToken)' != ''\">",
		"    <CompilerGeneratedFilesOutputPath>$(Go2csArtifactsRoot)gen\\$(Go2csArtifactToken)</CompilerGeneratedFilesOutputPath>",
		"  </PropertyGroup>",
		"",
		"  <!-- The dependency symbol files stay beside a single-file host on EVERY publish (golib's",
		"       go.lib.symbols.targets). Under local project references golib's buildTransitive is never",
		"       imported, so the output root imports the one file itself; a package consumer gets it from",
		"       go.lib.targets, and the guard keeps a second import inert. -->",
		"  <Import Project=\"$(go2csPath)core/golib/buildTransitive/go.lib.symbols.targets\"",
		"          Condition=\"'$(GoLibSymbolsTargetsImported)' != 'true' and '$(go2csPath)' != '' and Exists('$(go2csPath)core/golib/buildTransitive/go.lib.symbols.targets')\" />",
		"",
		"  <!-- The twin opt-in (GoTwinsFor, docs/AsyncTwins.md) is golib's go.lib.twins.targets, imported here for",
		"       the same reason as the symbols targets: a package consumer gets it from go.lib.targets, and the guard",
		"       keeps a second import inert. -->",
		"  <Import Project=\"$(go2csPath)core/golib/buildTransitive/go.lib.twins.targets\"",
		"          Condition=\"'$(GoLibTwinsTargetsImported)' != 'true' and '$(go2csPath)' != '' and Exists('$(go2csPath)core/golib/buildTransitive/go.lib.twins.targets')\" />",
		"",
		"  <!-- An executable runs on a newer major .NET when no .NET 10 runtime is installed (golib's",
		"       go.lib.rollforward.targets). A package consumer gets it from go.lib.targets; under local project",
		"       references the output root imports it, and the guard keeps a second import inert. -->",
		"  <Import Project=\"$(go2csPath)core/golib/buildTransitive/go.lib.rollforward.targets\"",
		"          Condition=\"'$(GoLibRollForwardTargetsImported)' != 'true' and '$(go2csPath)' != '' and Exists('$(go2csPath)core/golib/buildTransitive/go.lib.rollforward.targets')\" />",
		"",
		"  <!-- A Native AOT publish skips identical-method folding unless the project chose (golib's",
		"       go.lib.aot.targets). A package consumer gets it from go.lib.targets; under local project",
		"       references the output root imports it, and the guard keeps a second import inert. -->",
		"  <Import Project=\"$(go2csPath)core/golib/buildTransitive/go.lib.aot.targets\"",
		"          Condition=\"'$(GoLibAotTargetsImported)' != 'true' and '$(go2csPath)' != '' and Exists('$(go2csPath)core/golib/buildTransitive/go.lib.aot.targets')\" />",
		"",
		"  <!-- GoTrimPackages=false keeps golib and the go.* assemblies whole in a trimmed publish (golib's",
		"       go.lib.trim.targets). A package consumer gets it from go.lib.targets; under local project references",
		"       the output root imports it, and the guard keeps a second import inert. -->",
		"  <Import Project=\"$(go2csPath)core/golib/buildTransitive/go.lib.trim.targets\"",
		"          Condition=\"'$(GoLibTrimTargetsImported)' != 'true' and '$(go2csPath)' != '' and Exists('$(go2csPath)core/golib/buildTransitive/go.lib.trim.targets')\" />",
		"",
		"  <!-- A library's output holds the library alone, without a copy of everything it references (golib's",
		"       go.lib.output.targets): in a module of many packages the copies outweigh the packages many times over.",
		"       GoCopyReferencesToLibraryOutput=true brings them back. -->",
		outputTargetsImport,
		"",
		"  <!-- A converted library is not an application. Publishing one is publishing the program that references",
		"       it; a 'dotnet publish -r <rid> -p:PublishAot=true' that reaches a library through a solution would",
		"       otherwise publish it as its own native library. The program's publish still carries the library.",
		"       PublishAot is turned off for the library too (TreatAsLocalProperty on this file's Project element lets",
		"       it beat the command line): a solution publish builds an unpublishable project without the runtime",
		"       identifier, so no ILCompiler pack resolves for it, and the ILCompiler's ImportRuntimeIlcPackageTarget,",
		"       which runs before Publish even when Publish is skipped, then stops the publish on an empty",
		"       ResolvedILCompilerPack. -->",
		"  <PropertyGroup Condition=\"'$(OutputType)' == 'Library'\">",
		"    <IsPublishable>false</IsPublishable>",
		"    <PublishAot>false</PublishAot>",
		"  </PropertyGroup>",
	}

	// The restore half of the platform default. The props hand GoTargetOS/GoTargetArch to the referenced runtime
	// projects through ProjectReference metadata, which the BUILD honors and NuGet's restore walk does not: the walk
	// evaluates each referenced project with only the properties named in _GenerateRestoreGraphProjectEntryInputProperties.
	// So a fresh tree restored runtime as windows, never restored the projects it references only for linux, and the
	// build then stopped on NETSDK1004 for each (internal/runtime/cgroup, internal/runtime/syscall/linux,
	// internal/syscall/unix). Appending the two values to that property makes the walk, and the restore graph built
	// from it, evaluate every reference at the flavour the build uses. It is NuGet's own property (NuGet.targets appends
	// solution properties to it the same way); NuGet.targets is imported before this file, and a Directory.Build.rsp
	// would reach the command line alone, never an IDE's restore.
	if !m.options.nugetRefs && len(recurseTargetPlatformLines(m.options.targetPlatform)) > 0 {
		targetsLines = append(targetsLines,
			"",
			"  <!-- NuGet's restore walk evaluates referenced projects without ProjectReference metadata, so the platform the",
			"       props hand down is handed to the restore too: a fresh tree otherwise restores the windows flavour and",
			"       the build stops on NETSDK1004 for each project the runtime references only on the target platform. -->",
			"  <PropertyGroup Condition=\"'$(GoTargetOS)' != '' and '$(GoTargetArch)' != ''\">",
			"    <_GenerateRestoreGraphProjectEntryInputProperties>$(_GenerateRestoreGraphProjectEntryInputProperties);GoTargetOS=$(GoTargetOS);GoTargetArch=$(GoTargetArch)</_GenerateRestoreGraphProjectEntryInputProperties>",
			"  </PropertyGroup>",
		)
	}

	targetsLines = append(targetsLines,
		"",
		"  <!-- Said where it matters, when a package is made of a project: the conversion does not know that one will be. -->",
		"  <Target Name=\"GoWarnUnspecifiedLicense\" BeforeTargets=\"GenerateNuspec\">",
		"    <Warning Condition=\"'$(PackageLicenseExpression)$(PackageLicenseFile)' == ''\"",
		"             Text=\"$(MSBuildProjectName) names no license for its package. Put the module's LICENSE file beside the project, or convert with -license and an SPDX expression.\" />",
		"  </Target>",
		"", "</Project>", "")

	m.writeRecurseBuildFile(filepath.Join(root, "Directory.Build.props"), propsLines)
	m.writeRecurseBuildFile(filepath.Join(root, "Directory.Build.targets"), targetsLines)
	writeOutputGitIgnore(root)
}

// writeOutputGitIgnore keeps the build output out of git: the C# is to be committed, and .artifacts, where every project builds,
// lies in the same folder. A .gitignore that is there is somebody's, and stays. A folder whose build files are not go2cs's own
// builds elsewhere.
func writeOutputGitIgnore(root string) {
	name := filepath.Join(root, ".gitignore")
	props, err := os.ReadFile(filepath.Join(root, "Directory.Build.props"))

	if _, corpus := repositoryCorpusOf(root); corpus || err != nil || !strings.Contains(string(props), generatedBuildFileMarker) || fileExists(name) {
		return
	}

	if err := os.WriteFile(name, []byte("# Written by go2cs once: the build output (Directory.Build.props). Yours to change.\n/.artifacts/\n"), 0o644); err != nil {
		showWarning("%s could not be written, so git takes the build output in .artifacts along: %v", name, err)
	}
}

// recurseTargetPlatformLines renders the output root's default for GoTargetOS and GoTargetArch under local project
// references: the corpus flavour of the platform this tree was converted FOR (corpusFlavourOf, so darwin/arm64 builds
// the darwin/amd64 layout it was converted against). Every L3 package of the standard library compiles exactly one
// per-GOOS (and per-GOARCH) folder and, left unset, takes the target of the machine that builds it (GoHostTarget.props,
// issue 140). It took windows/amd64 everywhere before: a linux conversion built on linux compiled the WINDOWS runtime and
// died at start on kernel32.dll, and a linux/arm64 runner asked the layout for windows/arm64, which it refuses.
//
// The properties are set in the converted projects and handed to every project they reference through
// AdditionalProperties: the standard library's projects live under the runtime root, outside this output root, so
// they never read this file, and a property only reaches them as a global one. MSBuild passes a project's global
// properties on down its own references, so golib and every standard-library package build the same flavour. A
// value given on the command line (-p:GoTargetOS=...) is a global property: it beats the default here, and the
// AdditionalProperties then pass that value on. The arch is pinned with the OS, never left to the build host: an
// unpinned arch was half of the windows/arm64 refusal.
//
// A target that is the building machine's own is not handed on, since it is what the standard library builds with nothing
// named. A C# project of the user's that references a converted one gets the library as transitive references of its own,
// without the properties; MSBuild takes a project with and without them for two, and built each library twice at once into
// one folder. On Windows most first builds of such a project stopped there (CS2012, src/tests/CSharpConsumer, 5 of 6; 0 of 5
// without the hand-down, 2026-12-23), and on Linux and macOS, where the library's default was Windows, every one did
// (NETSDK1004, issue 140). The machine's own is read from the runtime root when the tree is built, not written here: the
// tree may be built on another machine, and a root of an older go2cs, which has no such file, still defaults to windows/amd64.
func recurseTargetPlatformLines(targetPlatform string) []string {
	flavour := corpusFlavourOf(corpusLattice(), targetPlatform)
	goos, goarch := goosOfTarget(flavour), archOfTarget(flavour)

	if goos == "" || goarch == "" {
		return nil
	}

	return []string{
		"",
		"  <!-- The platform this tree was converted for. The standard library compiles one per-GOOS and per-GOARCH",
		"       folder of each platform-varying package, and an unset build takes the building machine's own; these",
		"       defaults pick the flavour the conversion read, and the ProjectReference metadata hands it to the",
		"       referenced runtime projects, which do not read this file. Their own default, GoHostTarget, is not handed",
		"       to them: naming it would make it another build of the same project. A runtime root older than that file",
		"       defaults to windows/amd64. A -p:GoTargetOS / -p:GoTargetArch global still wins; change it only together",
		"       with a re-conversion for that platform. -->",
		"  <PropertyGroup Condition=\"'$(GoTargetOS)' == ''\">",
		fmt.Sprintf("    <GoTargetOS>%s</GoTargetOS>", goos),
		"  </PropertyGroup>",
		"",
		"  <PropertyGroup Condition=\"'$(GoTargetArch)' == ''\">",
		fmt.Sprintf("    <GoTargetArch>%s</GoTargetArch>", goarch),
		"  </PropertyGroup>",
		"",
		"  <Import Project=\"$(go2csPath)core/GoHostTarget.props\" Condition=\"'$(GoHostTarget)' == '' and Exists('$(go2csPath)core/GoHostTarget.props')\" />",
		"",
		"  <PropertyGroup Condition=\"'$(GoHostTarget)' == ''\">",
		"    <GoHostTarget>windows/amd64</GoHostTarget>",
		"  </PropertyGroup>",
		"",
		"  <ItemDefinitionGroup Condition=\"'$(GoTargetOS)/$(GoTargetArch)' != '$(GoHostTarget)'\">",
		"    <ProjectReference>",
		"      <AdditionalProperties>GoTargetOS=$(GoTargetOS);GoTargetArch=$(GoTargetArch)</AdditionalProperties>",
		"    </ProjectReference>",
		"  </ItemDefinitionGroup>",
	}
}

// writeRecurseBuildFile writes one generated build file, refusing to clobber a FOREIGN one. The
// -recurse output root defaults to the deploy root when no second positional argument is given, and
// deploy-core writes its own Directory.Build.props there; a user may equally have authored one. Either
// is left in place — but loudly, because the artifact redirection it carries is what keeps a deep tree
// buildable, and silently skipping it would surface much later as an unexplained MAX_PATH failure.
func (m *ModuleConverter) writeRecurseBuildFile(path string, lines []string) {
	if existing, err := os.ReadFile(path); err == nil && !strings.Contains(string(existing), generatedBuildFileMarker) {
		fmt.Printf("WARNING: %s already exists and was not written by go2cs — left as is.\n", path)
		fmt.Printf("         Converted projects will keep their obj/bin/Generated output in the package tree;\n")
		fmt.Printf("         a deep import path can then exceed Windows' 260-character path limit. Convert to a\n")
		fmt.Printf("         separate output root, or merge the go2cs artifact-redirection block by hand.\n")
		return
	}

	contents := []byte(strings.Join(lines, "\r\n"))

	if !needToWriteFile(path, contents) {
		return
	}

	if err := os.WriteFile(path, contents, 0644); err != nil {
		fmt.Printf("WARNING: failed to write %q: %v\n", path, err)
		return
	}

	fmt.Printf("Build file generated: %s\n", path)
}

// compileRuntimeIdentifierForTarget maps a conversion target (`os/arch`) to the RID whose go.* compile
// asset matches the metadata the conversion read: the RID push-nuget.ps1 ships the corpus flavour serving the
// target under (corpusFlavourOf). Each flavour has its own RID: win-x64, linux-x64, linux-arm64, osx-x64 and
// osx-arm64. Until D6 of the darwin/arm64 flavour packs it, the osx-arm64 asset still carries the darwin/amd64
// build (DESIGN-darwin-arm64-flavour.md section 3), and osx-arm64 is still the RID that names the target. A
// target outside the universe
// takes its GOOS's flavour (linux/riscv64 compiles against linux-x64); a GOOS no flavour serves returns "",
// leaving the property unset.
func compileRuntimeIdentifierForTarget(targetPlatform string) string {
	switch flavour := corpusFlavourOf(corpusLattice(), targetPlatform); flavour {
	case "windows/amd64":
		return "win-x64"
	case "linux/amd64":
		return "linux-x64"
	case "linux/arm64":
		return "linux-arm64"
	case "darwin/amd64":
		return "osx-x64"
	case "darwin/arm64":
		return "osx-arm64"
	default:
		return ""
	}
}

// goStdLibVersionDefault is the $(GoStdLibVersion) default of a -recurse=nuget tree, with the comment written over it.
// It floats on the Go minor (goStdLibVersionFloat) unless the tree references a module's own package (-nuget-map): that
// package was built for exactly this converter's release (qualifyNuGetPackage), and every go.* package pins the ones it
// needs to its own version, so beside a later release's go.* packages the restore stops with NU1107. Such a tree takes this
// release exactly, and keeps building when a later one is published.
func (m *ModuleConverter) goStdLibVersionDefault() (string, []string) {
	for _, decision := range m.nugetDecisions {
		if decision.applied {
			return corpusRelease(), []string{
				"  <!-- The go2cs NuGet packages of exactly the release this tree was converted for: a module here is referenced",
				"       as its own package, which was built for that release and does not restore beside a later one's.",
				"       To take a later release, convert again with it. -->",
			}
		}
	}

	return goStdLibVersionFloat(goVersion()), []string{
		"  <!-- Default the go2cs NuGet package version to the newest release for the converter's Go minor.",
		"       Pin exactly by setting GoStdLibVersion here (or a -p: global) before build. -->",
	}
}

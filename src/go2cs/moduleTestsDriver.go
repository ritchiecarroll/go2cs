// moduleTestsDriver.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"errors"
	"fmt"
	"go/version"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"golang.org/x/mod/modfile"
	"golang.org/x/tools/go/packages"
)

// The -tests -recurse driver (DESIGN-multi-package-modules D1 + D4): one command validates a whole
// end-user module against its own Go tests, into ONE output root.
//
//	Phase A -- today's -recurse conversion (ModuleConverter), with the convert-set widened by the
//	           module's TEST closure: a package imported only from _test.go files (a test helper) and
//	           any test-only dependency are converted like every other package.
//	Phase B -- the -tests pipeline once per main-module package that has test files, into THAT
//	           package's phase-A directory (<outRoot>/src/<importPath>), so the test project sits beside
//	           the production project exactly as a single-package -tests run leaves it, and every
//	           sibling or dependency reference resolves through the recurse resolver.
//
// Refused up front: an output root inside the module's own source tree (D1.5), and a module whose `go`
// directive is newer than the converted standard library it would compile against (D4).

// moduleGoDirective returns the module's `go` directive ("" when go.mod has none).
func moduleGoDirective(moduleDir string) (string, error) {
	path, ok := goModFile(moduleDir)

	if !ok {
		path = filepath.Join(moduleDir, "go.mod")
	}

	data, err := os.ReadFile(path)

	if err != nil {
		return "", err
	}

	parsed, err := modfile.ParseLax(path, data, nil)

	if err != nil {
		return "", err
	}

	if parsed.Go == nil {
		return "", nil
	}

	return parsed.Go.Version, nil
}

// checkModuleGoLine refuses a module whose `go` line is NEWER than the corpus release: its code may use
// language or library features the converted standard library does not have. An older line is fine.
func checkModuleGoLine(moduleDir string, corpusRelease string) error {
	goLine, err := moduleGoDirective(moduleDir)

	if err != nil {
		return fmt.Errorf("reading the module's go directive: %w", err)
	}

	module, corpus := normalizeGoVersion(goLine), normalizeGoVersion(corpusRelease)

	if module != "" && corpus != "" && version.Compare(module, corpus) > 0 {
		return fmt.Errorf("refusing %s: its go.mod declares `go %s`, newer than the converted standard library "+
			"(%s, <GoStdLibVersion>); convert it with a corpus at %s or later", moduleDir, goLine, corpus, module)
	}

	return nil
}

// checkOutputRootOutsideModule refuses an output root at or inside the module's source tree: the
// recurse layout writes src/ and pkg/ trees that a later `./...` load would walk as the module's own.
func checkOutputRootOutsideModule(moduleDir string, outRoot string) error {
	if outRoot == moduleDir || isPathUnder(outRoot, moduleDir) {
		return fmt.Errorf("refusing output root %s: it is inside the module's source tree %s; "+
			"-tests -recurse writes its whole src/ and pkg/ layout there, so give an output root outside the module",
			outRoot, moduleDir)
	}

	return nil
}

// addTestOnlyPackages widens the convert-set with the packages the module's TESTS need that its
// production code does not. It is a separate Tests:true load used ONLY for discovery, and the go
// command's test scaffolding in it never reaches the convert-set:
//   - a test VARIANT (`p [p.test]`, `p_test [p.test]`) has an ID different from its PkgPath (and a
//     ForTest, now that NeedForTest asks for it) and is never deduped into the production walk --
//     `p [p.test]` shares p's PkgPath and would otherwise stand in for production, turning test-only
//     imports into conversion-ORDER edges;
//   - the synthesized test MAIN `p.test` has ID == PkgPath, so it needs its own test: Name main, a
//     `.test` suffix, and the package it tests (`p`) in the same load. The last clause keeps a genuine
//     package whose path happens to end in `.test` convertible.
//
// Only ordinary packages reachable from the variants are added, with their production imports. One of them can come
// as a recompiled copy alone, `h [p.test]`: a helper only p's external test imports, which itself imports p. The copy
// has h's own sources and imports, so it stands for h (grpc's testdata/grpc_testing_not_regenerated, CS0234 in the
// status tests that import it).
func (m *ModuleConverter) addTestOnlyPackages(moduleDir string, closure map[string]*packages.Package) error {
	// The run's build tags and environment, as the production load (loadClosure) and each test conversion read the
	// module: a test file under a -tags tag converts, so the packages only it imports must be discovered too.
	cfg := &packages.Config{
		Mode:       packages.NeedName | packages.NeedFiles | packages.NeedImports | packages.NeedDeps | packages.NeedModule | packages.NeedForTest,
		Dir:        moduleDir,
		Tests:      true,
		BuildFlags: m.options.loaderBuildFlags(),
		Env:        m.closureLoaderEnv(),
	}

	roots, err := loadPackages(cfg, "./...")

	if err == nil {
		roots, err = m.usePortableModuleFiles(roots, cfg, "./...")
	}

	if err != nil {
		return fmt.Errorf("loading the module's test closure: %w", err)
	}

	loaded := make(map[string]bool)

	for _, root := range roots {
		if root.ID == root.PkgPath {
			loaded[root.PkgPath] = true
		}
	}

	isTestMain := func(pkg *packages.Package) bool {
		tested, isTestSuffix := strings.CutSuffix(pkg.PkgPath, ".test")
		return pkg.Name == "main" && pkg.ID == pkg.PkgPath && isTestSuffix && loaded[tested]
	}

	seen := make(map[string]bool)
	var visit func(pkg *packages.Package)

	visit = func(pkg *packages.Package) {
		if seen[pkg.ID] {
			return
		}

		seen[pkg.ID] = true

		isVariant := pkg.ID != pkg.PkgPath || pkg.ForTest != "" || isTestMain(pkg)

		if pkg.ForTest != "" && pkg.PkgPath != pkg.ForTest && pkg.PkgPath != pkg.ForTest+"_test" && pkg.Name != "main" {
			isVariant = false
		}

		if !isVariant && closure[pkg.PkgPath] == nil {
			switch m.classify(pkg) {
			case classApp, classThirdParty:
				closure[pkg.PkgPath] = pkg
				m.addToConvertSet(pkg)
			}
		}

		for _, imported := range pkg.Imports {
			visit(imported)
		}
	}

	for _, root := range roots {
		visit(root)
	}

	// Each tested package's test closure: every import path its test variants (`p [p.test]`, `p_test [p.test]`)
	// reach, production and test-only imports alike. Phase B reads it to name a tested package that a refused package
	// reaches, as `go test ./...` fails that package's build.
	m.testClosures = make(map[string]map[string]bool)

	for _, root := range roots {
		if root.ForTest == "" {
			continue
		}

		reached := m.testClosures[root.ForTest]

		if reached == nil {
			reached = make(map[string]bool)
			m.testClosures[root.ForTest] = reached
		}

		addReachedImportPaths(root, reached, make(map[string]bool))
	}

	for _, path := range m.testedPackagesLeftOut() {
		showWarning("%s has tests, and go2cs left the package out of the conversion: its tests do not run", path)
	}

	return nil
}

// testedPackagesLeftOut lists the packages with tests that are not in the convert-set, sorted. Phase B runs the tests of the
// convert-set's packages, so it would pass over these with no word.
func (m *ModuleConverter) testedPackagesLeftOut() []string {
	var left []string

	for path := range m.testClosures {
		if m.graph.packages[path] == nil {
			left = append(left, path)
		}
	}

	sort.Strings(left)

	return left
}

// addReachedImportPaths adds the import path of every package pkg reaches through its imports to reached.
func addReachedImportPaths(pkg *packages.Package, reached map[string]bool, seen map[string]bool) {
	for _, imported := range pkg.Imports {
		if seen[imported.ID] {
			continue
		}

		seen[imported.ID] = true
		reached[imported.PkgPath] = true
		addReachedImportPaths(imported, reached, seen)
	}
}

// firstTestClosureImport is the first package in among (the refused ones, or the failed ones), in import-path order,
// that pkgPath's test closure reaches, or "" when it reaches none.
func (m *ModuleConverter) firstTestClosureImport(pkgPath string, among map[string]string) string {
	var reached []string

	for path := range m.testClosures[pkgPath] {
		if _, listed := among[path]; listed && path != pkgPath {
			reached = append(reached, path)
		}
	}

	if len(reached) == 0 {
		return ""
	}

	sort.Strings(reached)

	return reached[0]
}

// phaseAFailures is every package phase A did not convert whole, with its reason on one line: one that failed (did
// not load, or panicked: moduleConverter.convertAll) and one that dropped a file (GO2CS2008, droppedFiles.go). The
// dropped-file record is taken here, at the end of phase A, so a file is charged to the package that dropped it: left
// for phase B, it failed whichever package phase B converted first (conversionDriver.go reads it at the end of each
// -tests conversion), a clean one included. A dropped `.cs.auto` review sibling is returned apart, in siblings: its
// package's compiled sources were all written, so the package converted and its tests run, while the run still fails
// on GO2CS2008.
func (m *ModuleConverter) phaseAFailures() (failures map[string]string, siblings []droppedFile) {
	failures = make(map[string]string, len(m.failed))

	for _, path := range m.failed {
		failures[path] = m.failureReasons[path]
	}

	// The owner is looked for in import-path order, so a directory two import paths share (two replace targets on one
	// directory) is charged the same way on every run.
	paths := make([]string, 0, len(m.graph.packages))

	for path := range m.graph.packages {
		paths = append(paths, path)
	}

	sort.Strings(paths)

	dropped := make(map[string][]droppedFile)

	for _, file := range takeDroppedFiles() {
		if file.sibling {
			siblings = append(siblings, file)
			continue
		}

		owner := filepath.ToSlash(filepath.Dir(file.path)) // named by its directory should no package hold it

		for _, path := range paths {
			if sameDirectory(m.graph.packages[path].Dir, filepath.Dir(file.path)) {
				owner = path
				break
			}
		}

		dropped[owner] = append(dropped[owner], file)
	}

	for path, files := range dropped {
		reason := droppedFilesReason(files)

		if earlier := failures[path]; earlier != "" {
			reason = earlier + "; " + reason
		}

		failures[path] = reason
	}

	// Each reason is one line: of the run's indented list, of phase B's line for a tested package, and of MODULE.md.
	for path, reason := range failures {
		failures[path] = oneLineReason(reason)
	}

	return failures, siblings
}

// oneLineReason joins a reason's lines with "; ", so a multi-line error stays inside the line that names its package.
func oneLineReason(reason string) string {
	var lines []string

	for _, line := range strings.Split(strings.ReplaceAll(reason, "\r", ""), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}

	return strings.Join(lines, "; ")
}

// mainModulePackagesWithTests lists the convert-set's main-module packages that have Go test files,
// sorted, with their source directories.
func (m *ModuleConverter) mainModulePackagesWithTests() []*Package {
	var result []*Package

	for path, pkg := range m.graph.packages {
		// Not by import path: a module nested in this one (go.opentelemetry.io/otel/metric under
		// go.opentelemetry.io/otel) is another module, whose tests `go test ./...` does not run.
		if !m.appPackages[path] {
			continue
		}

		if tests, _ := filepath.Glob(filepath.Join(pkg.Dir, "*_test.go")); len(tests) > 0 {
			result = append(result, pkg)
		}
	}

	sort.Slice(result, func(i, j int) bool { return result[i].Path < result[j].Path })

	return result
}

// runModuleTests is the -tests -recurse driver. moduleDir and outRoot are absolute; options carries
// the -tests settings (action, config, timeout) and a resolved go2csPath.
func runModuleTests(moduleDir string, outRoot string, options Options, corpusRelease string) (result error) {
	if err := checkOutputRootOutsideModule(moduleDir, outRoot); err != nil {
		return err
	}

	// Before any conversion: a -module-disclosures root this run cannot apply is refused now, not after an hour of
	// conversion, and never silently (moduleDisclosurePreflight).
	if err := moduleDisclosurePreflight(options.testModuleDisclosures, moduleDir, options.testModuleVersion); err != nil {
		return err
	}

	// A module-cache release converts AND tests from the copy plain -recurse converts it from: both phases run in it, so
	// phase B's go test runs read the go.mod phase A's load read, and no go command runs in the cache (one with a go.mod
	// and no go line had it rewritten there: gopkg.in/yaml.v3 v3.0.1). A release with no go.mod
	// (github.com/pmezard/go-difflib v1.0.0, github.com/davecgh/go-spew v1.1.1) carries the cache's synthesized one; the
	// go.mod overlay this used to install failed every such run, since go list refuses an overlay beneath GOMODCACHE.
	if goModSource := moduleCacheReleaseGoMod(moduleDir); goModSource != "" {
		copyDir, leave, err := enterModuleCacheReleaseCopy(moduleDir, goModSource)

		if err != nil {
			return err
		}

		defer leave()
		defer func() { result = remapCopiedError(result) }()

		moduleDir = copyDir

		if err := fillModuleCopySums(moduleDir); err != nil {
			return err
		}
	}

	if err := checkModuleGoLine(moduleDir, corpusRelease); err != nil {
		return err
	}

	// Phase A: the module and its dependency closure, widened by the test closure. No test
	// conversion happens here: convertTests would otherwise run the -tests pipeline inside
	// convertAll for EVERY package, third-party included.
	phaseA := options
	phaseA.convertTests = false
	phaseA.recurse = true
	phaseA.recurseOutputRoot = outRoot

	converter := NewModuleConverter(phaseA)
	converter.includeTestClosure = true

	// A refused package does not stop the run (recurseRefusal.go): phase B still tests every package it does not
	// reach. Any other phase-A error does.
	var refusal *refusalError

	if err := converter.ConvertModule(moduleDir); err != nil && !errors.As(err, &refusal) {
		return fmt.Errorf("phase A (module conversion): %w", err)
	}

	// Phase B loads each package with its tests: the closure of phase A is not held beside those.
	converter.options.closure = nil

	refusedCode := make(map[string]string, len(converter.refused))

	for _, r := range converter.refused {
		refusedCode[r.path] = r.code
	}

	// A package phase A did not convert whole is named the way a refused one is, and so is each tested package whose
	// test closure imports one: `go test ./...` fails the build of a package it cannot compile and of every package
	// that imports it. Untested and third-party packages included; phase B used to name only a failed package with
	// tests, after converting it again (P6, R-RECURSE-TESTCLOSURE-FAILED-EXIT).
	failedReason, droppedSiblings := converter.phaseAFailures()

	// Phase B: the -tests pipeline per MAIN-MODULE package with tests, into its phase-A directory,
	// with the recurse resolver in force so siblings and dependencies resolve to the same tree.
	targets := converter.mainModulePackagesWithTests()

	if len(targets) == 0 {
		return fmt.Errorf("the module at %s has no package with Go test files", moduleDir)
	}

	var failed []string

	// The tested packages that did not validate, for MODULE.md (import path -> the run's reason).
	unvalidated := map[string]string{}

	for _, pkg := range targets {
		// As `go test ./...` fails the build of a package it cannot compile, a tested package that is refused or that
		// phase A did not convert, or whose test closure imports such a package, is named with that reason and gets no
		// test project.
		reason := ""

		// The package's own refusal or failure is named first, then what its test closure imports.
		if code, isRefused := refusedCode[pkg.Path]; isRefused {
			reason = fmt.Sprintf("the package was refused (%s)", code)
		} else if why, failedHere := failedReason[pkg.Path]; failedHere {
			reason = "phase A did not convert it: " + why
		} else if refused := converter.firstTestClosureImport(pkg.Path, refusedCode); refused != "" {
			reason = "its test closure imports the refused package " + refused
		} else if failedImport := converter.firstTestClosureImport(pkg.Path, failedReason); failedImport != "" {
			reason = fmt.Sprintf("its test closure imports %s, which phase A did not convert", failedImport)
		}

		if reason != "" {
			fmt.Printf("\n-tests %s: not converted: %s\n", pkg.Path, reason)
			failed = append(failed, fmt.Sprintf("  %s: not converted: %s", pkg.Path, reason))
			unvalidated[pkg.Path] = "not converted: " + reason
			continue
		}

		pkgOptions := options
		pkgOptions.convertTests = true
		pkgOptions.includeComments = true
		pkgOptions.recurse = true
		pkgOptions.recurseOutputRoot = outRoot
		pkgOptions.mainModulePath = converter.options.mainModulePath
		pkgOptions.mainModuleDir = converter.options.mainModuleDir
		pkgOptions.programDependencies = converter.sortedThirdPartyModules()

		// A failure that belongs to this package alone is returned, recorded and passed, as `go test ./...` goes on past
		// a package it cannot build; one that would fail every package after it stays fatal (packageFailuref). Phase B
		// is the only caller that asks for it. (A refused package never gets here: phase A refused it, and the reason
		// check above names it and skips it.)
		pkgOptions.returnPackageFailures = true

		outputDir := converter.outputDirFor(pkg.Path)
		fmt.Printf("\n-tests %s -> %s\n", pkg.Path, outputDir)

		err := convertAndActOnPackageTests(pkg.Dir, outputDir, pkgOptions, pkg.Path)
		outcome := phaseBOutcome(err, pkgOptions.testAction)

		// Said when the package finishes, so a run that stops later still records every package before it.
		fmt.Printf("\n-tests %s: %s\n", pkg.Path, outcome)

		if err != nil {
			failed = append(failed, fmt.Sprintf("  %s: %s\n    %v", pkg.Path, outcome, err))
			unvalidated[pkg.Path] = outcome
		}
	}

	fmt.Print(takeStaleOutputSummary())

	if len(unvalidated) > 0 && recordsUnvalidatedPackages(options) {
		if err := recordUnvalidatedModulePackages(outRoot, converter.options.mainModulePath, unvalidated); err != nil {
			failed = append(failed, fmt.Sprintf("  MODULE.md: naming the %d package(s) that did not validate: %v", len(unvalidated), err))
		} else {
			fmt.Printf("\nMODULE.md names %d tested package(s) that did not validate.\n", len(unvalidated))
		}
	}

	var phaseB error

	if len(failed) > 0 {
		phaseB = fmt.Errorf("phase B: %d of %d package(s) failed:\n%s", len(failed), len(targets), strings.Join(failed, "\n"))
	}

	// A package phase A did not convert that phase B does not test (an untested or third-party one) is named here, and
	// fails the run even when nothing tested imports it, as `go test ./...` fails on a package it cannot build.
	var untested []string

	for path, why := range failedReason {
		if !slices.ContainsFunc(targets, func(pkg *Package) bool { return pkg.Path == path }) {
			untested = append(untested, fmt.Sprintf("  %s: %s", path, why))
		}
	}

	var phaseAFailed error

	if len(untested) > 0 {
		sort.Strings(untested)
		phaseAFailed = fmt.Errorf("phase A (module conversion): %d %s with no tests in this run did not convert:\n%s",
			len(untested), plural(len(untested), "package", "packages"), strings.Join(untested, "\n"))
	}

	// A review sibling phase A could not write fails the run, as every dropped file does, without failing its package.
	var siblingsDropped error

	if len(droppedSiblings) > 0 {
		siblingsDropped = fmt.Errorf("phase A (module conversion): %s", droppedSiblingsText(droppedSiblings))
	}

	// A refusal still ends the run nonzero, as `go test ./...` exits 1 when a package fails to build.
	var refused error

	if refusal != nil {
		refused = fmt.Errorf("phase A (module conversion): %w", refusal)
	}

	return errors.Join(refused, phaseAFailed, siblingsDropped, phaseB)
}

// csBuildErrorPattern reads one MSBuild compiler error line: the code and the project the error belongs to (with or
// without a ::TargetFramework=… suffix).
var csBuildErrorPattern = regexp.MustCompile(`: error (CS\d{4}): .*\[([^\]]+?\.csproj)(?:::[^\]]*)?\]\s*$`)

// phaseBOutcomeLimit is how many projects, and how many codes per project, a not-built outcome names.
const phaseBOutcomeLimit = 3

// phaseBOutcome is the one-line verdict phase B prints for a tested package when it finishes, and what MODULE.md and
// the phase-B summary name it by: validated (or converted/built/ran, for the narrower actions), not converted (refused),
// conversion failed, not built (naming the project, production or test, and its first error codes with counts),
// failing (Go and C# disagree), or failed. Before it a package's result was printed only in the summary at the very end
// of the run, as the whole error text, so a run that stopped early said nothing about the packages it had finished and
// a build failure said which package but not which project or what error (x/net: icmp, html, http2).
func phaseBOutcome(err error, action string) string {
	if err == nil {
		switch action {
		case "convert":
			return "converted"
		case "build":
			return "built"
		case "run":
			return "ran"
		default:
			return "validated"
		}
	}

	var refusal *packageRefusal

	if errors.As(err, &refusal) {
		return fmt.Sprintf("not converted: refused (%s)", refusal.code)
	}

	text := err.Error()

	if built := notBuiltOutcome(text); built != "" {
		return built
	}

	if rest, ok := strings.CutPrefix(text, "conversion: "); ok {
		return "conversion failed: " + unvalidatedReasonLine(rest)
	}

	if _, rest, ok := strings.Cut(text, "Go/C# test comparison failed: "); ok {
		return "failing: " + unvalidatedReasonLine(rest)
	}

	return "failed: " + unvalidatedReasonLine(text)
}

// notBuiltOutcome names the projects whose C# build failed in text and each one's first error codes with counts, in
// the order the build reported them; "" when text holds no compiler error. MSBuild repeats every error in its closing
// summary, so a line is counted once.
func notBuiltOutcome(text string) string {
	type project struct {
		name   string
		codes  []string
		counts map[string]int
	}

	var projects []*project

	byPath := map[string]*project{}
	seen := map[string]bool{}

	for _, line := range strings.Split(strings.ReplaceAll(text, "\r", ""), "\n") {
		line = strings.TrimSpace(line)
		match := csBuildErrorPattern.FindStringSubmatch(line)

		if match == nil || seen[line] {
			continue
		}

		seen[line] = true
		code, path := match[1], match[2]
		p := byPath[path]

		if p == nil {
			p = &project{name: filepath.Base(strings.ReplaceAll(path, `\`, "/")), counts: map[string]int{}}
			byPath[path] = p
			projects = append(projects, p)
		}

		if p.counts[code] == 0 {
			p.codes = append(p.codes, code)
		}

		p.counts[code]++
	}

	if len(projects) == 0 {
		return ""
	}

	var parts []string

	for i, p := range projects {
		if i == phaseBOutcomeLimit {
			parts = append(parts, fmt.Sprintf("+%d more project(s)", len(projects)-i))
			break
		}

		kind := "production project"

		if strings.HasSuffix(p.name, ".tests.csproj") {
			kind = "test project"
		}

		var codes []string

		for j, code := range p.codes {
			if j == phaseBOutcomeLimit {
				codes = append(codes, fmt.Sprintf("+%d more code(s)", len(p.codes)-j))
				break
			}

			codes = append(codes, fmt.Sprintf("%s:%d", code, p.counts[code]))
		}

		parts = append(parts, fmt.Sprintf("%s %s: %s", kind, p.name, strings.Join(codes, ", ")))
	}

	return "not built: " + strings.Join(parts, "; ")
}

// recordsUnvalidatedPackages reports whether a -tests -recurse run names its failed packages in MODULE.md: a run that
// compares, unfiltered, which is the run that writes proof pages (publishesRosterArtifacts).
func recordsUnvalidatedPackages(options Options) bool {
	return (options.testAction == "all" || options.testAction == "compare") && strings.TrimSpace(options.testFilter) == ""
}

// convertAndActOnPackageTests is the single-package -tests flow for one package pkgPath (named for the stall watch):
// convert (production recompiled with the test closure's usings, then the tests), then the requested action.
func convertAndActOnPackageTests(inputDir string, outputDir string, options Options, pkgPath string) error {
	kind, err := requireConvertibleTestTarget(inputDir, outputDir, options)

	if err != nil {
		return err
	}

	options.testHandOwnHost = kind == testTargetHandOwnHost

	if options.testAction == "convert" || options.testAction == "all" {
		collectSiblingTestClosure(inputDir, options)

		if err := stallWatch(pkgPath, func() error { return processConversion(inputDir, true, outputDir, options) }); err != nil {
			return fmt.Errorf("conversion: %w", err)
		}
	}

	if options.testAction != "convert" {
		if err := executeTestAction(inputDir, outputDir, options); err != nil {
			return fmt.Errorf("test action %q: %w", options.testAction, err)
		}
	}

	return nil
}

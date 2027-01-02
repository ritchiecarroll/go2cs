// portableFiles.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	buildconstraint "go/build/constraint"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"

	"golang.org/x/tools/go/packages"
)

// A module's own portable Go files, for a package whose assembly does not convert.
//
// A Go function without a body is written in assembly, which go2cs does not convert: it becomes a stub that throws
// (GO2CS2012). Many modules also hold a plain Go form of the same functions for the processors they have no assembly
// for, and the `purego` and `noasm` tags do not always choose it: fzf's `algo` package names the processor alone. For
// such a package, where it is on go2cs's list or -module-portable names it (portableList.go), -recurse chooses the files
// again as Go would for portableArch, a processor few modules write assembly for. A package of the list converts from those
// when every rule below holds, for another version of its module can differ from the one that ran; otherwise it converts as
// before, stubs included. For a package the option names, rules 3 and 4 only warn: whoever wrote the option has decided.
//
//  1. No function without a body is left that go2cs cannot answer.
//  2. The package, and everything that imports it, type-checks as well as before. A package of the module being
//     converted, which others can import, also keeps every exported name.
//  3. No file that comes in only because it names that processor touches system calls or the page size: those numbers
//     belong to another machine.
//  4. No program can tell by a value (portableDifferences). A constant, a type, a function's signature or a variable's
//     type that is exported, or that a file of both choices reads, is the same in both; an unexported bool constant may
//     differ, for it says which form runs. And no function or variable of the portable files answers with a constant
//     number, string or nil where the target's files compute one: a cycle counter that always answers 0 would replace a
//     loud stop with a silent wrong number. `false`, or an error, says "not supported" and is fine, and so is a name
//     only read in a branch that never runs with the portable files.
//
// A file of both choices can ask runtime.GOARCH, which stays the target's, and so call what the portable files hold for
// other processors only to compile. Rule 4 leaves it nothing silent to call: such a function has a real body, or
// panics, or says false.
//
// A module can also decide in a package of its own whether that assembly runs: wazero 1.8.0 takes its interpreter for
// every processor its compiler has no code for, in a file of its first package. So a package of the same module that
// reaches such a stub is chosen again too, under stricter rules that -module-portable does not loosen, since its own
// files do convert: every file that comes in is for a processor nobody names and has no function that only panics, and
// no exported constant, size or name changes. A package that reaches no stub keeps the target's files, whatever it
// holds for other processors: wazero reads a file's inode on amd64 and arm64 alone, and its programs would lose it.
//
// wazero 1.12.0 decides while it runs instead, by the features one of its packages reads. That package holds no assembly and
// imports none, so the list names it. Its portable file says that the processor has none, which is the point: rule 4 does
// not hold for it.
//
// Under -tests a package's Go tests are chosen with its files, and `go test` runs with the same choice, so both sides
// of the comparison are one program (portableTestOverlay, portableOracleOverlay).
//
// Only the choice of FILES changes, and only for those packages: sizes, runtime.GOARCH and every other package stay the
// target's. go/packages asks its driver protocol which files a package has (packages.DriverRequest), so every load goes
// through this program run again as that driver: go list's own answer, with those packages' files changed. Nothing is
// copied, so paths, positions and licence headers stay the module's.

// portableArch is the processor whose files are chosen: 64-bit and little-endian as the targets are, and one that few
// modules have assembly for. Of 118 affected packages in a census of 600 modules (2026-12-28), mips64le chose complete
// Go files for 81, loong64 for 78 and riscv64 for 76; the last two gain assembly of their own.
const portableArch = "mips64le"

// portableBuildTags are applied to the choice beside the run's own tags: math/big's tag for its Go loops, which copies
// of math/big keep (go-ethereum's go-bigmodexpfix) and no processor's name stands in for.
var portableBuildTags = []string{"math_big_pure_go"}

// packagesDriverVariable names the directory of one load's request and answer; set, it makes this program the
// go/packages driver of that load (runPackagesDriver).
const packagesDriverVariable = "GO2CS_PACKAGES_DRIVER"

const (
	portableRequestFile = "request.json"
	portableAnswerFile  = "answer.json"
)

// portablePackage is one package that converts from its module's portable files.
type portablePackage struct {
	Files []string // every non-test Go file, absolute

	dir     string
	app     bool     // a package of the module being converted, whose tests can convert too
	follows bool     // its own files convert; it picks by processor what reaches assembly
	added   []string // the names of those the target's own choice does not have
	removed []string // the names of the target's own that are not among them
	// The same for the test files, both kinds.
	addedTests   []string
	removedTests []string
	changes      []string // what differs in the package's exported constants, sizes and names
	byName       bool     // -module-portable names it, so a rule that would refuse it only warns
	warnings     []string // what those rules found
	saysFeatures bool     // the list has it as the package that says which features the processor has (portableFeatures)
	ranVersions  []string // the versions of its module that ran beside Go, where the list chose it and this is another
}

// portablePackages are the packages of this run that convert from portable files, by import path; empty for every run
// but -recurse, and for every module without such a package. Written while the closure is loaded, read afterwards.
var portablePackages map[string]*portablePackage

// portableUnaffected are the closure's import paths that reach no portable package, so their loads need no driver.
var portableUnaffected map[string]bool

// portableRequest is what the driver is told.
type portableRequest struct {
	Packages map[string]*portablePackage
}

// portableAnswer is what go/packages' JSON form of a package leaves out, by package ID.
type portableAnswer struct {
	Dir     string
	ForTest string
	Module  *packages.Module
}

// loadPackages is packages.Load with the run's portable packages in it. Every load whose closure can hold a module's
// package goes through it, so no two loads of one run disagree about a package's files.
func loadPackages(cfg *packages.Config, patterns ...string) ([]*packages.Package, error) {
	if len(portablePackages) == 0 {
		return packages.Load(cfg, patterns...)
	}

	return loadWithPortablePackages(cfg, portablePackages, patterns...)
}

// loadPackagesOf is loadPackages for a load of the one package importPath names, which needs no driver when its
// closure is known to hold no portable package.
func loadPackagesOf(importPath string, cfg *packages.Config, patterns ...string) ([]*packages.Package, error) {
	if portableUnaffected[importPath] {
		return packages.Load(cfg, patterns...)
	}

	return loadPackages(cfg, patterns...)
}

func loadWithPortablePackages(cfg *packages.Config, portable map[string]*portablePackage, patterns ...string) ([]*packages.Package, error) {
	executable, err := os.Executable()

	if err != nil {
		return nil, fmt.Errorf("finding this program, to run it as the go/packages driver: %w", err)
	}

	exchange, err := os.MkdirTemp("", "go2cs-packages-")

	if err != nil {
		return nil, err
	}

	defer os.RemoveAll(exchange)

	request, err := json.Marshal(portableRequest{Packages: portable})

	if err != nil {
		return nil, err
	}

	if err := os.WriteFile(filepath.Join(exchange, portableRequestFile), request, 0o600); err != nil {
		return nil, err
	}

	answers := sync.OnceValue(func() map[string]portableAnswer {
		read := map[string]portableAnswer{}

		if contents, err := os.ReadFile(filepath.Join(exchange, portableAnswerFile)); err == nil {
			_ = json.Unmarshal(contents, &read)
		}

		return read
	})

	// The module's `go` line decides each file's language version (a loop variable is one per loop below 1.22), and
	// go/packages reads it from the Module its driver cannot send. The syntax carries it instead: go/types takes a
	// file's own version in place of the package's.
	moduleVersions := sync.OnceValue(func() map[string]string {
		versions := map[string]string{}

		for _, answer := range answers() {
			if answer.Dir != "" && answer.Module != nil && answer.Module.GoVersion != "" {
				versions[filepath.Clean(answer.Dir)] = "go" + answer.Module.GoVersion
			}
		}

		return versions
	})

	parseFile := cfg.ParseFile

	if parseFile == nil {
		parseFile = func(fset *token.FileSet, filename string, src []byte) (*ast.File, error) {
			return parser.ParseFile(fset, filename, src, parser.AllErrors|parser.ParseComments)
		}
	}

	driven := *cfg

	if driven.Overlay, err = portableTestOverlay(cfg, portable); err != nil {
		return nil, err
	}

	driven.Env = append(slices.Clone(environmentOf(cfg)), "GOPACKAGESDRIVER="+executable, packagesDriverVariable+"="+exchange)
	driven.ParseFile = func(fset *token.FileSet, filename string, src []byte) (*ast.File, error) {
		file, err := parseFile(fset, filename, src)

		if file != nil && file.GoVersion == "" {
			file.GoVersion = moduleVersions()[filepath.Dir(filename)]
		}

		return file, err
	}

	loaded, err := packages.Load(&driven, patterns...)

	packages.Visit(loaded, nil, func(pkg *packages.Package) {
		if answer, ok := answers()[pkg.ID]; ok {
			pkg.Dir, pkg.ForTest, pkg.Module = answer.Dir, answer.ForTest, answer.Module
		}
	})

	return loaded, err
}

func environmentOf(cfg *packages.Config) []string {
	if cfg.Env == nil {
		return os.Environ()
	}

	return cfg.Env
}

// runPackagesDriver is this program as the go/packages driver of one load: go list's packages, with the files of the
// request's packages changed. It answers the process's exit code; an error goes to stderr, which go/packages quotes.
func runPackagesDriver(exchange string, patterns []string, stdin io.Reader, stdout io.Writer) int {
	if err := answerPackagesDriver(exchange, patterns, stdin, stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	return 0
}

func answerPackagesDriver(exchange string, patterns []string, stdin io.Reader, stdout io.Writer) error {
	var driverRequest packages.DriverRequest

	if err := json.NewDecoder(stdin).Decode(&driverRequest); err != nil {
		return fmt.Errorf("reading the go/packages request: %w", err)
	}

	contents, err := os.ReadFile(filepath.Join(exchange, portableRequestFile))

	if err != nil {
		return err
	}

	var request portableRequest

	if err := json.Unmarshal(contents, &request); err != nil {
		return fmt.Errorf("reading the portable packages: %w", err)
	}

	dir, err := os.Getwd()

	if err != nil {
		return err
	}

	cfg := &packages.Config{
		Mode: driverRequest.Mode | packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedImports |
			packages.NeedDeps | packages.NeedModule | packages.NeedForTest,
		Dir:        dir,
		BuildFlags: driverRequest.BuildFlags,
		Tests:      driverRequest.Tests,
		Overlay:    driverRequest.Overlay,
		Env:        append(os.Environ(), "GOPACKAGESDRIVER=off", packagesDriverVariable+"="),
	}

	// Files only: this process reads no syntax and no types, whatever its caller will do with the answer.
	cfg.Mode &^= packages.NeedTypes | packages.NeedSyntax | packages.NeedTypesInfo | packages.NeedTypesSizes | packages.NeedExportFile

	loaded, err := packages.Load(cfg, patterns...)

	if err != nil {
		return err
	}

	// No GoVersion: go/packages would give it to the standard library, whose files have no version in go list's own load.
	response := packages.DriverResponse{Compiler: "gc", Arch: os.Getenv("GOARCH")}

	if response.Arch == "" {
		response.Arch = runtime.GOARCH
	}

	for _, root := range loaded {
		response.Roots = append(response.Roots, root.ID)
	}

	byID := map[string]*packages.Package{}

	collect := func(roots []*packages.Package) {
		packages.Visit(roots, nil, func(pkg *packages.Package) {
			if byID[pkg.ID] == nil {
				byID[pkg.ID] = pkg
			}
		})
	}

	collect(loaded)

	// A portable file can import what the target's files do not; those packages come from a load of their own.
	var missing []string

	for _, pkg := range byID {
		if portable := request.Packages[pkg.PkgPath]; portable != nil {
			for _, path := range usePortableFiles(pkg, portable.Files, byID) {
				if !slices.Contains(missing, path) {
					missing = append(missing, path)
				}
			}
		}
	}

	if len(missing) > 0 {
		slices.Sort(missing)
		cfg.Tests = false
		extra, err := packages.Load(cfg, missing...)

		if err != nil {
			return err
		}

		collect(extra)

		for _, pkg := range byID {
			if portable := request.Packages[pkg.PkgPath]; portable != nil {
				usePortableFiles(pkg, portable.Files, byID)
			}
		}
	}

	answers := map[string]portableAnswer{}

	for _, id := range slices.Sorted(maps.Keys(byID)) {
		pkg := byID[id]
		answers[id] = portableAnswer{Dir: pkg.Dir, ForTest: pkg.ForTest, Module: pkg.Module}
		response.Packages = append(response.Packages, pkg)
	}

	if contents, err = json.Marshal(answers); err != nil {
		return err
	}

	if err := os.WriteFile(filepath.Join(exchange, portableAnswerFile), contents, 0o600); err != nil {
		return err
	}

	return json.NewEncoder(stdout).Encode(&response)
}

// usePortableFiles gives pkg the portable files, keeping the test files of a test variant, and their imports. It
// answers the import paths byID holds no package for.
func usePortableFiles(pkg *packages.Package, files []string, byID map[string]*packages.Package) (missing []string) {
	selected := slices.Clone(files)

	for _, file := range pkg.GoFiles {
		if strings.HasSuffix(file, "_test.go") {
			selected = append(selected, file)
		}
	}

	pkg.GoFiles, pkg.CompiledGoFiles, pkg.OtherFiles = selected, selected, nil

	// A package recompiled for a test is `q [p.test]`, and so are the packages it imports that import p.
	_, variant, isVariant := strings.Cut(pkg.ID, " ")
	imports := map[string]*packages.Package{}

	for _, name := range selected {
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)

		if file == nil || err != nil {
			continue // the caller's own load parses it again and names the error
		}

		for _, spec := range file.Imports {
			path := strings.Trim(spec.Path.Value, "`\"")

			if imported := pkg.Imports[path]; imported != nil {
				imports[path] = imported
				continue
			}

			imported := byID[path]

			if isVariant && byID[path+" "+variant] != nil {
				imported = byID[path+" "+variant]
			}

			if imported == nil {
				missing = append(missing, path)
				continue
			}

			imports[path] = imported
		}
	}

	pkg.Imports = imports

	return missing
}

// portableTestOverlay is cfg.Overlay for a load of test packages, with the test files the portable choice leaves out
// ignored and those it brings in selected, so go list makes the test variants of that choice. The go command refuses an
// overlay in the module cache, where no package whose tests convert is.
func portableTestOverlay(cfg *packages.Config, portable map[string]*portablePackage) (map[string][]byte, error) {
	if !cfg.Tests {
		return cfg.Overlay, nil
	}

	overlay := maps.Clone(cfg.Overlay)

	if overlay == nil {
		overlay = map[string][]byte{}
	}

	for _, pkg := range portable {
		if !pkg.app {
			continue
		}

		for _, name := range pkg.removedTests {
			overlay[filepath.Join(pkg.dir, name)] = []byte("//go:build ignore\n\npackage ignored\n")
		}

		for _, name := range pkg.addedTests {
			source, err := os.ReadFile(filepath.Join(pkg.dir, name))

			if err != nil {
				return nil, err
			}

			overlay[filepath.Join(pkg.dir, name)] = selectedEverywhere(source)
		}
	}

	return overlay, nil
}

// selectedEverywhere is source with its //go:build line met by every target, keeping the language version the line
// gives the file, and its older +build lines emptied. Every line stays where it is.
func selectedEverywhere(source []byte) []byte {
	lines := strings.SplitAfter(string(source), "\n")

	for i, line := range lines {
		text := strings.TrimSpace(line)
		ending := line[len(strings.TrimRight(line, "\r\n")):]

		if strings.HasPrefix(text, "package ") {
			break
		}

		if !buildconstraint.IsGoBuild(text) && !buildconstraint.IsPlusBuild(text) {
			continue
		}

		lines[i] = "//" + ending

		if expression, err := buildconstraint.Parse(text); err == nil && buildconstraint.IsGoBuild(text) {
			lines[i] = "//go:build gc" + ending

			if version := buildconstraint.GoVersion(expression); version != "" {
				lines[i] = "//go:build " + version + ending
			}
		}
	}

	return []byte(strings.Join(lines, ""))
}

// portableOracleOverlay writes the run's choice for the module's own packages as a `go test -overlay` file, so Go's side
// of a comparison runs the files the converted side was made from. It answers the file's name, "" when nothing is
// replaced, and what removes it. A dependency is in the module cache, where the go command takes no overlay: there Go
// runs the assembly, and the converted side must give the same results without it.
func portableOracleOverlay() (string, func(), error) {
	work := ""
	remove := func() {
		if work != "" {
			os.RemoveAll(work)
		}
	}

	replace := map[string]string{}

	for _, path := range slices.Sorted(maps.Keys(portablePackages)) {
		pkg := portablePackages[path]

		if !pkg.app {
			continue
		}

		if work == "" {
			var err error

			if work, err = os.MkdirTemp("", "go2cs-portable-"); err != nil {
				return "", remove, err
			}
		}

		removed := slices.Concat(pkg.removed, pkg.removedTests)
		assembly := assemblyFileNames(pkg.dir)

		// Nothing stands in for what this choice leaves out. Go's side keeps it: wazero's engine reaches such a package's
		// assembly through a linkname, and Go does not link the program without it.
		if len(pkg.added) == 0 {
			removed, assembly = pkg.removedTests, nil
		}

		for _, name := range removed {
			replace[filepath.Join(pkg.dir, name)] = ""
		}

		// The portable files define what the assembly does. Empty files stay in its place, for with none Go refuses a
		// function that a linkname gives its body.
		for _, name := range assembly {
			content := filepath.Join(work, fmt.Sprintf("%d_%s", len(replace), name))

			if err := os.WriteFile(content, nil, 0o644); err != nil {
				return "", remove, err
			}

			replace[filepath.Join(pkg.dir, name)] = content
		}

		for _, name := range slices.Concat(pkg.added, pkg.addedTests) {
			source, err := os.ReadFile(filepath.Join(pkg.dir, name))

			if err != nil {
				return "", remove, err
			}

			content := filepath.Join(work, fmt.Sprintf("%d_%s", len(replace), name))

			if err := os.WriteFile(content, selectedEverywhere(source), 0o644); err != nil {
				return "", remove, err
			}

			// The go command reads a processor in a file's name too, so such a file is given another one.
			if stem := strings.TrimSuffix(name, ".go"); strings.HasSuffix(stem, "_"+portableArch) {
				replace[filepath.Join(pkg.dir, name)] = ""
				name = stem + "_portable.go"
			}

			replace[filepath.Join(pkg.dir, name)] = content
		}
	}

	if len(replace) == 0 {
		return "", remove, nil
	}

	text, err := json.Marshal(map[string]map[string]string{"Replace": replace})

	if err != nil {
		return "", remove, err
	}

	overlay := filepath.Join(work, "overlay.json")

	return overlay, remove, os.WriteFile(overlay, text, 0o644)
}

func assemblyFileNames(dir string) (names []string) {
	entries, _ := os.ReadDir(dir)

	for _, entry := range entries {
		if !entry.IsDir() && strings.EqualFold(filepath.Ext(entry.Name()), ".s") {
			names = append(names, entry.Name())
		}
	}

	return names
}

// portableTestFile is what the run's choice says of the test file name in dir: selected, and whether the choice differs
// there from the target's own.
func portableTestFile(dir string, name string) (selected bool, differs bool) {
	for _, portable := range portablePackages {
		if samePath(portable.dir, dir) {
			selected = slices.Contains(portable.addedTests, name)
			return selected, selected || slices.Contains(portable.removedTests, name)
		}
	}

	return false, false
}

// usePortableModuleFiles finds, among the packages of a module's closure that this run converts, those whose assembly
// go2cs cannot answer and whose module has portable files that keep the rules, and those that pick by processor what
// reaches such a package. It records them in portablePackages and answers the closure as those files make it. loaded is
// cfg's load of pattern; it comes back when nothing changes.
func (m *ModuleConverter) usePortableModuleFiles(loaded []*packages.Package, cfg *packages.Config, pattern string) ([]*packages.Package, error) {
	selection := maps.Clone(portablePackages)
	found := map[string]*portablePackage{}

	refuse := func(path string, reason string, follows bool) {
		m.portableRefusals = append(m.portableRefusals, portableRefusal{path, reason, follows})

		if m.portableExamined == nil {
			m.portableExamined = map[string]bool{}
		}

		m.portableExamined[path] = true
	}

	// The packages that hold a stub, or import one that does through packages of their own module alone.
	reaches := map[string]bool{}

	// Visit calls post after a package's imports, so each import's answer is known.
	packages.Visit(loaded, nil, func(pkg *packages.Package) {
		if pkg.ID != pkg.PkgPath || pkg.Module == nil || !m.mayUsePortableFiles(pkg) {
			return
		}

		follows := false

		for _, imported := range pkg.Imports {
			follows = follows || imported.Module != nil && imported.Module.Path == pkg.Module.Path && reaches[imported.PkgPath]
		}

		chooser := portableChooserOf(pkg, m.options)
		saysFeatures := chooser != portableNobody && slices.Contains(portableFeatures, pkg.PkgPath)
		portable, refusal, stubs := choosePortableFiles(pkg, follows || saysFeatures, chooser == portableByName, m.options)
		reaches[pkg.PkgPath] = follows || stubs || selection[pkg.PkgPath] != nil && !selection[pkg.PkgPath].saysFeatures

		if m.portableSeen == nil {
			m.portableSeen = map[string]bool{}
		}

		m.portableSeen[pkg.PkgPath], m.portableSeen[pkg.Module.Path] = true, true

		if selection[pkg.PkgPath] != nil || m.portableExamined[pkg.PkgPath] {
			return
		}

		if chooser == portableNobody {
			if portable != nil && stubs {
				if m.portableOffers == nil {
					m.portableOffers = map[string]portableOffer{}
				}

				m.portableOffers[pkg.PkgPath] = portableOffer{pkg.Module.Path, portable.fileNames(), portableIsListed(pkg)}
			}

			return
		}

		if refusal != "" {
			refuse(pkg.PkgPath, refusal, !stubs)
		}

		if portable != nil {
			portable.app, portable.saysFeatures = m.classify(pkg) == classApp, saysFeatures

			if versions := portableModules[pkg.Module.Path].versions; chooser == portableByList && !slices.Contains(versions, moduleVersionInUse(pkg.Module)) {
				portable.ranVersions = versions
			}

			found[pkg.PkgPath] = portable
		}
	})

	if len(found) == 0 {
		return loaded, nil
	}

	// Rule 2 compares the type errors of the closure with and without the portable files, whatever loaded was read with.
	// The tests of a package that converts with them must type-check too.
	typed := *cfg
	typed.Mode |= packages.LoadAllSyntax | packages.NeedModule
	typed.Tests = cfg.Tests || m.includeTestClosure
	before := loaded

	if typed.Mode != cfg.Mode || typed.Tests != cfg.Tests {
		var err error

		if before, err = loadPackages(&typed, pattern); err != nil {
			return nil, err
		}
	}

	for {
		trial := maps.Clone(selection)

		if trial == nil {
			trial = map[string]*portablePackage{}
		}

		maps.Copy(trial, found)
		after, err := loadWithPortablePackages(&typed, trial, pattern)

		if err != nil {
			return nil, err
		}

		dropped := portablePackagesWithNewErrors(before, after, found)
		m.dropPortableWithoutTheirNames(before, after, found, dropped)

		if len(dropped) == 0 {
			m.dropPortableThatDiffer(before, after, found, dropped)
		}

		if len(dropped) > 0 {
			for _, path := range slices.Sorted(maps.Keys(dropped)) {
				refuse(path, dropped[path], found[path].follows)
				delete(found, path)
			}

			if len(found) == 0 {
				return loaded, nil
			}

			continue
		}

		recordPortableChanges(before, after, found)
		portablePackages = trial
		portableUnaffected = packagesReachingNone(after, trial)

		if typed.Mode != cfg.Mode || typed.Tests != cfg.Tests {
			if after, err = loadPackages(cfg, pattern); err != nil {
				return nil, err
			}
		}

		// The portable files can import packages the closure did not have, with assembly of their own.
		return m.usePortableModuleFiles(after, cfg, pattern)
	}
}

// processorFeaturesPackage reads the target processor's own features, which its files for another processor would answer
// wrongly; golib answers its amd64 assembly (asmForwardBodies), and its Go files read the features on arm64.
const processorFeaturesPackage = "golang.org/x/sys/cpu"

// mayUsePortableFiles reports whether this run converts pkg and may choose its files: not the standard library's, and
// not a dependency -recurse=module leaves alone.
func (m *ModuleConverter) mayUsePortableFiles(pkg *packages.Package) bool {
	if pkg.PkgPath == processorFeaturesPackage {
		return false
	}

	switch m.classify(pkg) {
	case classThirdParty:
		return !m.options.moduleOnly
	case classApp:
		return true
	default:
		return false
	}
}

// portableRefusal is a package whose module has portable files that broke a rule, and why.
type portableRefusal struct {
	path    string
	reason  string
	follows bool
}

// reportPortablePackages prints one line per converted package that uses portable files, and one per
// reason that portable files broke a rule.
func (m *ModuleConverter) reportPortablePackages() {
	for _, path := range slices.Sorted(maps.Keys(portablePackages)) {
		if _, converts := m.graph.packages[path]; !converts {
			continue // a published package answers it (nugetSubstitution.go)
		}

		fmt.Printf("%s: %s\n", path, portablePackageSentence(portablePackages[path]))

		for _, difference := range portablePackages[path].warnings {
			showWarning("%s: a program can tell its portable Go files from its assembly: %s", path, difference)
		}
	}

	slices.SortFunc(m.portableRefusals, func(a, b portableRefusal) int { return strings.Compare(a.path, b.path) })

	// One reason can keep a whole module: bytedance/sonic's packages all reach one that has no file for portableArch.
	type cause struct {
		reason  string
		follows bool
	}

	kept := make(map[cause][]string)
	var causes []cause

	for _, refusal := range m.portableRefusals {
		if _, converts := m.graph.packages[refusal.path]; !converts {
			continue
		}

		why := cause{refusal.reason, refusal.follows}

		if kept[why] == nil {
			causes = append(causes, why)
		}

		kept[why] = append(kept[why], refusal.path)
	}

	for _, why := range causes {
		subject, what := kept[why][0], "its assembly does not convert"

		if more := len(kept[why]) - 1; more > 0 {
			subject += fmt.Sprintf(" and %d more", more)
		}

		if why.follows {
			what = "it picks by processor what reaches assembly"
		}

		fmt.Printf("%s: %s, and the module's portable Go files are not used: %s\n", subject, what, why.reason)
	}
}

// portablePackageSentence is what the log and MODULE.md say of one package.
func portablePackageSentence(portable *portablePackage) string {
	reason, ran := "its assembly does not convert", ""

	if portable.follows {
		reason = "it picks by processor what reaches assembly"
	}

	if portable.saysFeatures {
		reason = "it says which features the processor has, and with them whether assembly runs"
	}

	if len(portable.ranVersions) > 0 {
		ran = fmt.Sprintf("; they were compared with Go at %s, not at this version", strings.Join(portable.ranVersions, " and "))
	}

	return fmt.Sprintf("%s; go2cs uses the module's portable Go files (%s)%s", reason, portable.fileNames(), ran)
}

// moduleVersionInUse is the version of the module whose files the run reads: a replacement's own, "" for a directory.
func moduleVersionInUse(module *packages.Module) string {
	if module.Replace != nil {
		return module.Replace.Version
	}

	return module.Version
}

// fileNames names the files that differ from the target's own choice.
func (portable *portablePackage) fileNames() string {
	if len(portable.added) == 0 {
		return "all but " + strings.Join(portable.removed, ", ")
	}

	return strings.Join(portable.added, ", ")
}

// setAsideReplacedTests sets aside, from the output folder of a package whose tests convert, what an earlier conversion made of
// test files that this one does not choose. The test project compiles every _test.cs in the folder, so both choices would declare
// the same functions where an output root is converted into again: after an update of go2cs, or with another -module-portable. As
// when a file is converted again, one that carries the manual conversion marker stays. The package's other files are
// setAsideStaleOutputs' (staleOutputs.go).
func setAsideReplacedTests(pkg *packages.Package, packageOutputPath string, options Options) error {
	if !options.recurse || !options.convertTests {
		return nil
	}

	// IgnoredFiles are the target's own choice, whatever the portable one takes from them.
	var replaced, chosen []string

	for _, file := range pkg.IgnoredFiles {
		if strings.HasSuffix(file, "_test.go") {
			replaced = append(replaced, filepath.Base(file))
		}
	}

	if portable := portablePackages[pkg.PkgPath]; portable != nil {
		replaced = slices.Concat(replaced, portable.removedTests)
		chosen = portable.addedTests
	}

	for _, name := range replaced {
		output := filepath.Join(packageOutputPath, goFileOutputStem(name)+".cs")

		if slices.Contains(chosen, name) || !fileExists(output) {
			continue
		}

		if handOwned, err := containsManualConversionMarker(output); err != nil {
			return err
		} else if handOwned {
			showWarning("%s is written by hand and stays, though this package does not convert from %s", output, name)
			continue
		}

		if err := setAsideOutput(output, name, pkg.Dir, options); err != nil {
			return err
		}
	}

	return nil
}

// replacedByPortableFile reports whether name, a Go file in dir, gives way to the module's portable files in this run.
func replacedByPortableFile(dir string, name string) bool {
	for _, portable := range portablePackages {
		if samePath(portable.dir, dir) {
			return slices.Contains(portable.removed, name) || slices.Contains(portable.removedTests, name)
		}
	}

	return false
}

// portableModuleSection is MODULE.md's section naming the packages that converted from portable files, or "".
func portableModuleSection() string {
	if len(portablePackages) == 0 {
		return ""
	}

	var section strings.Builder

	section.WriteString("\n## Portable Go files\n\n")
	section.WriteString("Go builds these packages with assembly for this target, which go2cs does not convert. They were converted\n")
	fmt.Fprintf(&section, "from the module's own portable Go files, those Go chooses for %s, and so was a package that picks by\n", portableArch)
	section.WriteString("processor what reaches such assembly. For this module's own packages `go test` ran with the same files.\n\n")

	for _, path := range slices.Sorted(maps.Keys(portablePackages)) {
		portable := portablePackages[path]
		fmt.Fprintf(&section, "- `%s`: %s\n", path, portable.fileNames())

		for _, change := range portable.changes {
			fmt.Fprintf(&section, "  - %s\n", change)
		}
	}

	return section.String()
}

// choosePortableFiles chooses pkg's files as for portableArch, and says whether the package has stubs. It answers nil and
// no reason when the package needs none (go2cs answers every function without a body, and pkg does not follow a package
// with stubs) or the module has none, and a reason when they break rule 3.
func choosePortableFiles(pkg *packages.Package, follows bool, byName bool, options Options) (portable *portablePackage, refusal string, stubs bool) {
	hasAssembly := slices.ContainsFunc(pkg.OtherFiles, func(file string) bool { return strings.EqualFold(filepath.Ext(file), ".s") })

	if !hasAssembly && !follows {
		return nil, "", false
	}

	target := parsePortableSources(pkg.GoFiles)
	unanswered := map[string]bool{}

	if hasAssembly {
		unanswered = unansweredFunctions(target, pkg.PkgPath, pkg.Dir, options)
	}

	if len(unanswered) == 0 && !follows {
		return nil, "", false
	}

	portable, refusal = portableChoice(pkg, target, unanswered, byName, options)

	return portable, refusal, len(unanswered) > 0
}

// portableChoice is choosePortableFiles for a package that has the unanswered functions, or none and follows one.
func portableChoice(pkg *packages.Package, target []portableSource, unanswered map[string]bool, byName bool, options Options) (*portablePackage, string) {
	follows := len(unanswered) == 0

	entries, err := os.ReadDir(pkg.Dir)

	if err != nil {
		return nil, ""
	}

	context := asmBuildContext(pkg.Dir, options.targetPlatform, append(slices.Clone(options.buildTags), portableBuildTags...))
	context.ToolTags = slices.DeleteFunc(slices.Clone(context.ToolTags), func(tag string) bool { return strings.HasPrefix(tag, context.GOARCH+".") })
	context.CgoEnabled = options.parseCgoTargets
	context.GOARCH = portableArch

	// A processor no file names: what it still matches comes in for its Go, not for its processor.
	unnamed := context
	unnamed.GOARCH = "portable"

	own := asmBuildContext(pkg.Dir, options.targetPlatform, options.buildTags)
	own.CgoEnabled = options.parseCgoTargets

	portable := &portablePackage{dir: pkg.Dir, follows: follows, byName: byName && !follows}
	var sources []portableSource

	for _, entry := range entries {
		name := entry.Name()

		if entry.IsDir() || !strings.HasSuffix(name, ".go") {
			continue
		}

		if strings.HasSuffix(name, "_test.go") {
			before, _ := own.MatchFile(pkg.Dir, name)
			after, _ := context.MatchFile(pkg.Dir, name)
			plain, _ := unnamed.MatchFile(pkg.Dir, name)

			if before && !after {
				portable.removedTests = append(portable.removedTests, name)
			} else if !before && after && plain { // a test of that processor's own code has nothing to test
				portable.addedTests = append(portable.addedTests, name)
			}

			continue
		}

		if included, err := context.MatchFile(pkg.Dir, name); err != nil || !included {
			continue
		}

		path := filepath.Join(pkg.Dir, name)
		parsed := parsePortableSources([]string{path})

		if len(parsed) == 0 || parsed[0].file.Name.Name != pkg.Name {
			return nil, "" // Go would refuse the choice, so the module has none for this processor
		}

		if parsed[0].imports("C") {
			if context.CgoEnabled {
				return nil, ""
			}

			continue
		}

		if !slices.ContainsFunc(pkg.GoFiles, func(file string) bool { return filepath.Base(file) == name }) {
			portable.added = append(portable.added, name)

			if named, err := unnamed.MatchFile(pkg.Dir, name); err == nil && !named {
				if follows {
					return nil, ""
				}

				if fact := parsed[0].machineFact(); fact != "" {
					broken := fmt.Sprintf("%s is for another processor (%s) and %s", name, portableArch, fact)

					if !portable.byName {
						return nil, broken
					}

					portable.warnings = append(portable.warnings, broken)
				}
			}
		}

		portable.Files = append(portable.Files, path)
		sources = append(sources, parsed[0])
	}

	if len(sources) == 0 {
		return nil, ""
	}

	for _, file := range pkg.GoFiles {
		if !slices.Contains(portable.Files, filepath.Join(pkg.Dir, filepath.Base(file))) {
			portable.removed = append(portable.removed, filepath.Base(file))
		}
	}

	if len(portable.added)+len(portable.removed) == 0 {
		return nil, ""
	}

	// Rule 1. The assembly beside the portable files is not the target's, so no trampoline answers a function here.
	for _, source := range sources {
		for _, function := range source.functions() {
			if function.Body == nil && !source.linknames[function.Name.Name] {
				return nil, ""
			}
		}
	}

	if follows {
		if name := onlyPanics(sources, portable.added); name != "" {
			return nil, name + " only panics there"
		}
	}

	return portable, ""
}

// portableSource is one parsed file of a candidate package.
type portableSource struct {
	name      string // the file's
	file      *ast.File
	linknames map[string]bool // the functions a two-name //go:linkname gives a body elsewhere
}

func parsePortableSources(paths []string) (sources []portableSource) {
	for _, path := range paths {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments|parser.SkipObjectResolution)

		if file == nil || err != nil {
			continue
		}

		source := portableSource{name: filepath.Base(path), file: file, linknames: map[string]bool{}}

		for _, group := range file.Comments {
			for _, comment := range group.List {
				if words := strings.Fields(comment.Text); len(words) == 3 && words[0] == "//go:linkname" {
					source.linknames[words[1]] = true
				}
			}
		}

		sources = append(sources, source)
	}

	return sources
}

func (source portableSource) functions() (functions []*ast.FuncDecl) {
	for _, declaration := range source.file.Decls {
		if function, ok := declaration.(*ast.FuncDecl); ok {
			functions = append(functions, function)
		}
	}

	return functions
}

func (source portableSource) imports(path string) bool {
	return slices.ContainsFunc(source.file.Imports, func(spec *ast.ImportSpec) bool { return strings.Trim(spec.Path.Value, "`\"") == path })
}

// machineFact says what a file that comes in for its processor's name knows of that machine's system (rule 3), or "".
func (source portableSource) machineFact() string {
	for _, spec := range source.file.Imports {
		path := strings.Trim(spec.Path.Value, "`\"")

		if path == "syscall" || strings.HasPrefix(path, "golang.org/x/sys/") && path != processorFeaturesPackage {
			return "imports " + path
		}
	}

	for _, declaration := range source.file.Decls {
		general, ok := declaration.(*ast.GenDecl)

		if !ok || general.Tok != token.CONST && general.Tok != token.VAR {
			continue
		}

		for _, spec := range general.Specs {
			for _, name := range spec.(*ast.ValueSpec).Names {
				plain := strings.ToLower(strings.ReplaceAll(name.Name, "_", ""))

				if strings.HasPrefix(strings.ToUpper(name.Name), "SYS_") || strings.Contains(plain, "pagesize") || strings.Contains(plain, "pageshift") {
					return "declares " + name.Name
				}
			}
		}
	}

	return ""
}

// unansweredFunctions are the functions without a body that convert to a stub: no linkname, no row of
// asmForwardBodies, no assembly block that go2cs reads as a call.
func unansweredFunctions(sources []portableSource, pkgPath string, dir string, options Options) map[string]bool {
	unanswered := map[string]bool{}

	for _, source := range sources {
		for _, function := range source.functions() {
			name := function.Name.Name

			if function.Body != nil || source.linknames[name] {
				continue
			}

			if function.Recv == nil {
				if _, listed := asmForwardBodies[pkgPath+"."+name]; listed {
					continue
				}

				if _, forwards := asmTrampolineIndex(dir, options.targetPlatform, options.buildTags)[name]; forwards {
					continue
				}

				if _, forwards := asmCpuInstructionRow(dir, name, options); forwards {
					continue
				}
			}

			unanswered[portableFunctionName(function)] = true
		}
	}

	return unanswered
}

// portableFunctionName is a function's name, with its receiver's type before a method's.
func portableFunctionName(function *ast.FuncDecl) string {
	if function.Recv == nil || len(function.Recv.List) == 0 {
		return function.Name.Name
	}

	receiver := function.Recv.List[0].Type

	if star, ok := receiver.(*ast.StarExpr); ok {
		receiver = star.X
	}

	return types.ExprString(receiver) + "." + function.Name.Name
}

// onlyPanics names the first function of the added files that does nothing but panic, or "". The stub it would keep the
// program from says more: it names the function whose assembly did not convert.
func onlyPanics(sources []portableSource, added []string) string {
	for _, source := range sources {
		if !slices.Contains(added, source.name) {
			continue
		}

		for _, function := range source.functions() {
			if function.Body == nil || len(function.Body.List) != 1 {
				continue
			}

			if statement, ok := function.Body.List[0].(*ast.ExprStmt); ok {
				if call, ok := statement.X.(*ast.CallExpr); ok {
					if name, ok := call.Fun.(*ast.Ident); ok && name.Name == "panic" {
						return portableFunctionName(function)
					}
				}
			}
		}
	}

	return ""
}

// portablePackagesWithNewErrors names the packages of found that rule 2 drops, each with the reason. A package with more
// errors than before is dropped itself when it is one of them. Otherwise it is the ones it imports that lost or changed a
// name its errors mention, else every one it imports, else all: found only shrinks, so the caller's loop ends.
func portablePackagesWithNewErrors(before []*packages.Package, after []*packages.Package, found map[string]*portablePackage) map[string]string {
	target := map[string]*packages.Package{}

	packages.Visit(before, nil, func(pkg *packages.Package) { target[pkg.ID] = pkg })

	dropped := map[string]string{}

	drop := func(reason string, paths []string) {
		for _, path := range paths {
			if dropped[path] == "" {
				dropped[path] = reason
			}
		}
	}

	packages.Visit(after, nil, func(pkg *packages.Package) {
		if was := target[pkg.ID]; len(pkg.Errors) == 0 || was != nil && len(pkg.Errors) <= len(was.Errors) {
			return
		}

		reason := fmt.Sprintf("%s does not type-check with them: %s", pkg.PkgPath, pkg.Errors[0].Msg)

		if found[pkg.PkgPath] != nil {
			drop(reason, []string{pkg.PkgPath})
			return
		}

		var imported, lacking []string

		for _, dependency := range pkg.Imports {
			if found[dependency.PkgPath] == nil {
				continue
			}

			imported = append(imported, dependency.PkgPath)

			if was := target[dependency.ID]; was != nil && slices.ContainsFunc(changedNames(was.Types, dependency.Types), func(name string) bool {
				return slices.ContainsFunc(pkg.Errors, func(err packages.Error) bool { return strings.Contains(err.Msg, name) })
			}) {
				lacking = append(lacking, dependency.PkgPath)
			}
		}

		switch {
		case len(lacking) > 0:
			drop(reason, lacking)
		case len(imported) > 0:
			drop(reason, imported)
		default:
			drop(reason, slices.Collect(maps.Keys(found)))
		}
	})

	return dropped
}

// dropPortableWithoutTheirNames is rule 2 for the importers this run does not see: a package of the module being
// converted keeps every exported name it has, because another program can use it.
func (m *ModuleConverter) dropPortableWithoutTheirNames(before []*packages.Package, after []*packages.Package, found map[string]*portablePackage, dropped map[string]string) {
	declared := map[string]*types.Package{}

	packages.Visit(after, nil, func(pkg *packages.Package) {
		if pkg.ID == pkg.PkgPath {
			declared[pkg.PkgPath] = pkg.Types
		}
	})

	packages.Visit(before, nil, func(pkg *packages.Package) {
		portable := declared[pkg.PkgPath]

		if found[pkg.PkgPath] == nil || found[pkg.PkgPath].byName || pkg.ID != pkg.PkgPath || dropped[pkg.PkgPath] != "" || portable == nil || pkg.Types == nil || m.classify(pkg) != classApp {
			return
		}

		for _, name := range pkg.Types.Scope().Names() {
			if token.IsExported(name) && portable.Scope().Lookup(name) == nil {
				dropped[pkg.PkgPath] = name + " is not declared there"
				return
			}
		}
	})
}

// changedNames are the exported names and methods of target that portable does not declare or declares with another
// type.
func changedNames(target *types.Package, portable *types.Package) (names []string) {
	if target == nil || portable == nil {
		return nil
	}

	qualifier := func(pkg *types.Package) string { return pkg.Path() }

	differs := func(was types.Object, now types.Object) bool {
		return now == nil || types.TypeString(was.Type(), qualifier) != types.TypeString(now.Type(), qualifier)
	}

	for _, name := range target.Scope().Names() {
		if !token.IsExported(name) {
			continue
		}

		was, now := target.Scope().Lookup(name), portable.Scope().Lookup(name)

		if differs(was, now) {
			names = append(names, name)
			continue
		}

		if _, isType := was.(*types.TypeName); !isType {
			continue
		}

		methods := types.NewMethodSet(types.NewPointer(now.Type()))

		for selection := range types.NewMethodSet(types.NewPointer(was.Type())).Methods() {
			method := selection.Obj()

			if !method.Exported() {
				continue
			}

			if found := methods.Lookup(portable, method.Name()); found == nil || differs(method, found.Obj()) {
				names = append(names, method.Name())
			}
		}
	}

	return names
}

// recordPortableChanges fills each package's changes: what a caller outside this closure could see differ.
func recordPortableChanges(before []*packages.Package, after []*packages.Package, found map[string]*portablePackage) {
	target := map[string]*packages.Package{}

	packages.Visit(before, nil, func(pkg *packages.Package) {
		if found[pkg.PkgPath] != nil && pkg.ID == pkg.PkgPath {
			target[pkg.PkgPath] = pkg
		}
	})

	packages.Visit(after, nil, func(pkg *packages.Package) {
		if was := target[pkg.PkgPath]; was != nil && pkg.ID == pkg.PkgPath && was.Types != nil && pkg.Types != nil {
			found[pkg.PkgPath].changes = exportedChanges(was.Types, pkg.Types)
		}
	})
}

// exportedChanges names the exported names only one of the two packages declares. Rule 4 has compared the others.
func exportedChanges(target *types.Package, portable *types.Package) (changes []string) {
	for _, name := range target.Scope().Names() {
		if token.IsExported(name) && portable.Scope().Lookup(name) == nil {
			changes = append(changes, fmt.Sprintf("`%s` is not declared", name))
		}
	}

	for _, name := range portable.Scope().Names() {
		if token.IsExported(name) && target.Scope().Lookup(name) == nil {
			changes = append(changes, fmt.Sprintf("`%s` is declared, which the target's files do not have", name))
		}
	}

	return changes
}

// dropPortableThatDiffer is rule 4, and for a package whose own files convert the wider one: it gives them up for no
// change of an exported name either.
func (m *ModuleConverter) dropPortableThatDiffer(before []*packages.Package, after []*packages.Package, found map[string]*portablePackage, dropped map[string]string) {
	target := map[string]*packages.Package{}

	packages.Visit(before, nil, func(pkg *packages.Package) {
		if found[pkg.PkgPath] != nil && pkg.ID == pkg.PkgPath {
			target[pkg.PkgPath] = pkg
		}
	})

	packages.Visit(after, nil, func(pkg *packages.Package) {
		was := target[pkg.PkgPath]

		if was == nil || pkg.ID != pkg.PkgPath || was.Types == nil || pkg.Types == nil {
			return
		}

		if found[pkg.PkgPath].saysFeatures {
			return
		}

		differences := portableDifferences(was, pkg)

		if portable := found[pkg.PkgPath]; portable.byName {
			portable.warnings = append(portable.warnings, differences...)
		} else if len(differences) > 0 {
			dropped[pkg.PkgPath] = differences[0]
		} else if changes := exportedChanges(was.Types, pkg.Types); found[pkg.PkgPath].follows && len(changes) > 0 {
			dropped[pkg.PkgPath] = changes[0]
		}
	})
}

// portableSide is one choice of a package's files as rule 4 reads it.
type portableSide struct {
	pkg       *packages.Package
	functions map[string]*ast.FuncDecl // those the other choice does not have in the same file, by portableFunctionName
	values    map[string]ast.Expr      // each package variable's own initializer, nil for none
	assigned  map[string]bool          // the package variables a number or a string is stored to, in one of their fields too
	stored    map[string]bool          // the package variables anything is stored to
	common    []*ast.File              // the files of both choices
}

func newPortableSide(pkg *packages.Package, other *packages.Package) *portableSide {
	side := &portableSide{pkg: pkg, functions: map[string]*ast.FuncDecl{}, values: map[string]ast.Expr{}, assigned: map[string]bool{}, stored: map[string]bool{}}
	shared := map[string]bool{}

	for _, file := range other.GoFiles {
		shared[filepath.Base(file)] = true
	}

	for _, file := range pkg.Syntax {
		common := shared[filepath.Base(pkg.Fset.PositionFor(file.FileStart, false).Filename)]

		if common {
			side.common = append(side.common, file)
		}

		for _, declaration := range file.Decls {
			switch declaration := declaration.(type) {
			case *ast.FuncDecl:
				if !common {
					side.functions[portableFunctionName(declaration)] = declaration
				}
			case *ast.GenDecl:
				if declaration.Tok != token.VAR {
					continue
				}

				for _, spec := range declaration.Specs {
					spec := spec.(*ast.ValueSpec)

					for i, name := range spec.Names {
						switch len(spec.Values) {
						case 0:
							side.values[name.Name] = nil
						case len(spec.Names):
							side.values[name.Name] = spec.Values[i]
						default:
							side.values[name.Name] = spec.Values[0]
						}
					}
				}
			}
		}

		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.AssignStmt:
				for _, stored := range node.Lhs {
					side.store(stored)
				}
			case *ast.IncDecStmt:
				side.store(node.X)
			case *ast.UnaryExpr:
				if node.Op == token.AND {
					side.store(node.X)
				}
			}

			return true
		})
	}

	return side
}

// packageVariable is the name of the package's variable at the root of an operand, or "".
func (side *portableSide) packageVariable(operand ast.Expr) string {
	for {
		switch part := operand.(type) {
		case *ast.ParenExpr:
			operand = part.X
		case *ast.SelectorExpr:
			operand = part.X
		case *ast.IndexExpr:
			operand = part.X
		case *ast.StarExpr:
			operand = part.X
		case *ast.Ident:
			if variable, ok := side.pkg.TypesInfo.Uses[part].(*types.Var); ok && variable.Parent() == side.pkg.Types.Scope() {
				return part.Name
			}

			return ""
		default:
			return ""
		}
	}
}

func (side *portableSide) store(operand ast.Expr) {
	if name := side.packageVariable(operand); name != "" {
		side.stored[name] = true

		if isNumberOrString(side.pkg.TypesInfo.TypeOf(operand)) {
			side.assigned[name] = true
		}
	}
}

func isNumberOrString(t types.Type) bool {
	if t == nil {
		return false
	}

	basic, ok := t.Underlying().(*types.Basic)
	return ok && basic.Info()&(types.IsNumeric|types.IsString) != 0
}

// value spells the number or string a package's constant has, or its variable has for good, and answers false for a
// variable the package computes.
func (side *portableSide) value(object types.Object) (string, bool) {
	if constant, ok := object.(*types.Const); ok {
		return constant.Val().ExactString(), true
	}

	if side.assigned[object.Name()] {
		return "", false
	}

	initializer := side.values[object.Name()]

	if initializer == nil {
		return "its zero value", true
	}

	if value := side.pkg.TypesInfo.Types[initializer].Value; value != nil {
		return value.ExactString(), true
	}

	return "", false
}

// answer spells what a function returns when that is one return of constants or nil, or nothing at all, itself or
// through functions like it, and answers false for any other. A `false` among them says "not supported" to its caller.
func (side *portableSide) answer(function *ast.FuncDecl, depth int) (string, bool) {
	if function.Body == nil || len(function.Body.List) > 1 || depth > 8 {
		return "", false
	}

	if len(function.Body.List) == 0 {
		return "nothing", function.Type.Results.NumFields() == 0
	}

	statement, ok := function.Body.List[0].(*ast.ReturnStmt)

	if !ok {
		return "", false
	}

	return side.constants(statement, depth)
}

// constants spells what a return statement answers when that is constants or nil alone.
func (side *portableSide) constants(statement *ast.ReturnStmt, depth int) (string, bool) {
	if len(statement.Results) == 0 {
		return "zero values", true
	}

	var texts []string

	for _, result := range statement.Results {
		text, ok := side.constant(result, depth)

		if !ok {
			return "", false
		}

		texts = append(texts, text)
	}

	return strings.Join(texts, ", "), true
}

// canAnswer reports whether one of a function's own returns gives the answer. The target's files then give it too, on a
// processor of the family without the instruction, so the function's callers know what it stands for.
func (side *portableSide) canAnswer(function *ast.FuncDecl, answer string) (can bool) {
	if function.Body == nil {
		return false
	}

	ast.Inspect(function.Body, func(node ast.Node) bool {
		if statement, ok := node.(*ast.ReturnStmt); ok {
			text, constant := side.constants(statement, 0)
			can = can || constant && text == answer
		}

		_, isLiteral := node.(*ast.FuncLit)
		return !isLiteral
	})

	return can
}

// constant spells an operand that is a constant other than false, nil, a composite of such, or a call that answers one.
func (side *portableSide) constant(operand ast.Expr, depth int) (string, bool) {
	typed := side.pkg.TypesInfo.Types[operand]

	if typed.Value != nil {
		return typed.Value.ExactString(), typed.Value.Kind() != constant.Bool || constant.BoolVal(typed.Value)
	}

	if typed.IsNil() {
		return "nil", true
	}

	switch operand := operand.(type) {
	case *ast.ParenExpr:
		return side.constant(operand.X, depth)
	case *ast.CompositeLit:
		for _, element := range operand.Elts {
			if pair, ok := element.(*ast.KeyValueExpr); ok {
				element = pair.Value
			}

			if _, ok := side.constant(element, depth); !ok {
				return "", false
			}
		}

		return types.ExprString(operand), true
	case *ast.CallExpr:
		if typed := side.pkg.TypesInfo.Types[operand.Fun]; typed.IsType() && len(operand.Args) == 1 {
			return side.constant(operand.Args[0], depth)
		}

		if name, ok := operand.Fun.(*ast.Ident); ok && side.functions[name.Name] != nil {
			return side.answer(side.functions[name.Name], depth+1)
		}
	}

	return "", false
}

// always answers what a condition is on every run, when constants and the package's own variables that nothing stores to
// settle it: a file of the other processors declares `useAssembly` as false and nothing changes it.
func (side *portableSide) always(condition ast.Expr) (value bool, known bool) {
	if typed := side.pkg.TypesInfo.Types[condition]; typed.Value != nil && typed.Value.Kind() == constant.Bool {
		return constant.BoolVal(typed.Value), true
	}

	switch condition := condition.(type) {
	case *ast.ParenExpr:
		return side.always(condition.X)
	case *ast.UnaryExpr:
		if condition.Op == token.NOT {
			value, known = side.always(condition.X)
			return !value, known
		}
	case *ast.BinaryExpr:
		if condition.Op != token.LAND && condition.Op != token.LOR {
			return false, false
		}

		settles := condition.Op == token.LOR
		left, leftKnown := side.always(condition.X)
		right, rightKnown := side.always(condition.Y)

		if leftKnown && left == settles || rightKnown && right == settles {
			return settles, true
		}

		return !settles, leftKnown && rightKnown
	case *ast.Ident:
		if variable, ok := side.pkg.TypesInfo.Uses[condition].(*types.Var); ok && variable.Parent() == side.pkg.Types.Scope() && !side.stored[variable.Name()] {
			initializer := side.values[variable.Name()]

			if initializer == nil {
				return false, true
			}

			return side.always(initializer)
		}
	}

	return false, false
}

// reads are the package's own names that the code of the files can reach, leaving out every branch its condition closes.
func (side *portableSide) reads(files []*ast.File) map[string]bool {
	names := map[string]bool{}
	var walk func(node ast.Node)

	block := func(statements []ast.Stmt) {
		for _, statement := range statements {
			walk(statement)

			if branch, ok := statement.(*ast.IfStmt); ok && len(branch.Body.List) > 0 {
				if value, known := side.always(branch.Cond); known && value {
					if _, returns := branch.Body.List[len(branch.Body.List)-1].(*ast.ReturnStmt); returns {
						return
					}
				}
			}
		}
	}

	walk = func(node ast.Node) {
		ast.Inspect(node, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.BlockStmt:
				block(node.List)
				return false
			case *ast.CaseClause:
				for _, value := range node.List {
					walk(value)
				}

				block(node.Body)
				return false
			case *ast.CommClause:
				if node.Comm != nil {
					walk(node.Comm)
				}

				block(node.Body)
				return false
			case *ast.IfStmt:
				if node.Init != nil {
					walk(node.Init)
				}

				value, known := side.always(node.Cond)
				walk(node.Cond)

				if !known || value {
					walk(node.Body)
				}

				if node.Else != nil && (!known || !value) {
					walk(node.Else)
				}

				return false
			case *ast.ForStmt:
				if value, known := side.always(node.Cond); node.Cond != nil && known && !value {
					walk(node.Cond)
					return false
				}
			case *ast.BinaryExpr:
				if value, known := side.always(node.X); known && (node.Op == token.LAND && !value || node.Op == token.LOR && value) {
					walk(node.X)
					return false
				}
			case *ast.Ident:
				if object := side.pkg.TypesInfo.Uses[node]; object != nil && object.Parent() == side.pkg.Types.Scope() {
					names[node.Name] = true
				}
			}

			return true
		})
	}

	for _, file := range files {
		walk(file)
	}

	return names
}

// portableDifferences is rule 4: what a program could tell by between the target's files and the portable ones.
func portableDifferences(target *packages.Package, portable *packages.Package) (differences []string) {
	was, now := newPortableSide(target, portable), newPortableSide(portable, target)
	read, called := now.reads(now.common), now.reads(portable.Syntax)

	for _, name := range target.Types.Scope().Names() {
		before, after := target.Types.Scope().Lookup(name), portable.Types.Scope().Lookup(name)

		// The names one choice lacks are rule 2's.
		if after == nil || !token.IsExported(name) && !read[name] {
			continue
		}

		if difference := portableObjectDifference(was, now, before, after); difference != "" {
			differences = append(differences, difference)
		}
	}

	for _, name := range slices.Sorted(maps.Keys(now.functions)) {
		function := was.functions[name]

		// Many modules declare the function for other processors only to compile: `if useAssembly { f() }`.
		if function == nil || function.Recv == nil && !function.Name.IsExported() && !called[name] {
			continue
		}

		if answer, constant := now.answer(now.functions[name], 0); constant {
			if same, _ := was.answer(function, 0); same != answer && (function.Name.IsExported() || !was.canAnswer(function, answer)) {
				differences = append(differences, fmt.Sprintf("%s only returns %s there", name, answer))
			}
		}
	}

	return differences
}

// portableObjectDifference compares one name that an importer, or a file of both choices, can read. An unexported one
// can be a variable in one choice and a constant or a function in the other: the files that read it compile with both.
func portableObjectDifference(was *portableSide, now *portableSide, before types.Object, after types.Object) string {
	name := before.Name()

	if before.Exported() && reflect.TypeOf(before) != reflect.TypeOf(after) {
		return name + " is declared as another kind of name there"
	}

	if portableTypeText(before.Type()) != portableTypeText(after.Type()) {
		return "the type of " + name + " is another there"
	}

	if _, isType := before.(*types.TypeName); isType {
		if portableTypeText(before.Type().Underlying()) != portableTypeText(after.Type().Underlying()) {
			return "the type " + name + " is another there"
		}

		return ""
	}

	// An unexported bool says which form runs.
	if basic, ok := before.Type().Underlying().(*types.Basic); ok && basic.Info()&types.IsBoolean != 0 {
		was, wasConstant := before.(*types.Const)
		now, isConstant := after.(*types.Const)

		if before.Exported() && wasConstant && isConstant && was.Val().ExactString() != now.Val().ExactString() {
			return fmt.Sprintf("the constant %s is %s there and %s here", name, now.Val(), was.Val())
		}

		return ""
	}

	if isNumberOrString(before.Type()) {
		if value, constant := now.value(after); constant {
			if same, ok := was.value(before); !ok {
				return fmt.Sprintf("%s is always %s there", name, value)
			} else if same != value {
				return fmt.Sprintf("%s is %s there and %s here", name, value, same)
			}
		}
	} else if was.assigned[name] && !now.assigned[name] {
		return "nothing is stored in the variable " + name + " there"
	}

	return ""
}

// portableTypeText spells a type without the names of a signature's parameters, which no caller sees. An untyped
// constant's type is the one a variable takes from it.
func portableTypeText(t types.Type) string {
	qualifier := func(pkg *types.Package) string { return pkg.Path() }
	signature, ok := t.(*types.Signature)

	if !ok {
		return types.TypeString(types.Default(t), qualifier)
	}

	parts := []string{fmt.Sprint(signature.Variadic(), signature.TypeParams().Len())}

	for _, tuple := range []*types.Tuple{signature.Params(), signature.Results()} {
		parts = append(parts, "|")

		for variable := range tuple.Variables() {
			parts = append(parts, types.TypeString(variable.Type(), qualifier))
		}
	}

	return strings.Join(parts, ",")
}

// packagesReachingNone are the import paths of roots' closure from which no portable package is reached.
func packagesReachingNone(roots []*packages.Package, portable map[string]*portablePackage) map[string]bool {
	reaches := map[string]bool{}

	// Visit calls post after a package's imports, so each import's answer is known.
	packages.Visit(roots, nil, func(pkg *packages.Package) {
		reaches[pkg.PkgPath] = reaches[pkg.PkgPath] || portable[pkg.PkgPath] != nil

		for _, imported := range pkg.Imports {
			reaches[pkg.PkgPath] = reaches[pkg.PkgPath] || reaches[imported.PkgPath]
		}
	})

	none := map[string]bool{}

	for path, does := range reaches {
		if !does {
			none[path] = true
		}
	}

	return none
}

// resetPortablePackages forgets an earlier module's choice.
func resetPortablePackages() {
	portablePackages, portableUnaffected = nil, nil
}

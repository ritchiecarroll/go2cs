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
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"maps"
	"os"
	"path/filepath"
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
// such a package -recurse chooses the files again as Go would for portableArch, a processor few modules write assembly
// for, and converts those when every rule below holds; otherwise the package converts as before, stubs included.
//
//  1. No function without a body is left that go2cs cannot answer.
//  2. The package, and everything that imports it, type-checks as well as before. A package of the module being
//     converted, which others can import, also keeps every exported name.
//  3. No file that comes in only because it names that processor touches system calls or the page size: those numbers
//     belong to another machine.
//  4. No exported function that reached assembly now only returns a constant: a cycle counter that always answers 0
//     would replace a loud stop with a silent wrong number. `false`, or an error, says "not supported" and is fine.
//
// Only the choice of FILES changes, and only for that package: sizes, runtime.GOARCH and every other package stay the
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

	added   []string // the names of those the target's own choice does not have
	removed []string // the names of the target's own that are not among them
	changes []string // what differs in the package's exported constants, sizes and names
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

// usePortableModuleFiles finds, among the packages of a module's closure that this run converts, those whose assembly
// go2cs cannot answer and whose module has portable files that keep the rules, records them in portablePackages, and
// answers the closure as those files make it. loaded is cfg's load of pattern; it comes back when nothing changes.
func (m *ModuleConverter) usePortableModuleFiles(loaded []*packages.Package, cfg *packages.Config, pattern string) ([]*packages.Package, error) {
	if m.options.noModulePortable {
		return loaded, nil
	}

	selection := maps.Clone(portablePackages)
	found := map[string]*portablePackage{}

	packages.Visit(loaded, nil, func(pkg *packages.Package) {
		if found[pkg.PkgPath] != nil || selection[pkg.PkgPath] != nil || !m.mayUsePortableFiles(pkg) {
			return
		}

		portable, refusal := choosePortableFiles(pkg, m.options)

		if refusal != "" {
			m.portableRefusals = append(m.portableRefusals, portableRefusal{pkg.PkgPath, refusal})
		}

		if portable != nil {
			found[pkg.PkgPath] = portable
		}
	})

	if len(found) == 0 {
		return loaded, nil
	}

	// Rule 2 compares the type errors of the closure with and without the portable files, whatever loaded was read with.
	typed := *cfg
	typed.Mode |= packages.LoadAllSyntax | packages.NeedModule
	before := loaded

	if typed.Mode != cfg.Mode {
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

		if len(dropped) > 0 {
			for _, path := range slices.Sorted(maps.Keys(dropped)) {
				m.portableRefusals = append(m.portableRefusals, portableRefusal{path, dropped[path]})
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

		if typed.Mode == cfg.Mode {
			return after, nil
		}

		return loadPackages(cfg, pattern)
	}
}

// processorFeaturesPackage reads the target processor's own features, which its files for another processor would answer
// wrongly; golib answers its amd64 assembly (asmForwardBodies), and its Go files read the features on arm64.
const processorFeaturesPackage = "golang.org/x/sys/cpu"

// mayUsePortableFiles reports whether this run converts pkg and may choose its files: not the standard library's, not a
// dependency -recurse=module leaves alone, and not a package whose own Go tests are converted too, since its result is
// compared with `go test`, which builds the assembly and the tests written for it.
func (m *ModuleConverter) mayUsePortableFiles(pkg *packages.Package) bool {
	if pkg.PkgPath == processorFeaturesPackage {
		return false
	}

	if pkg.ID != pkg.PkgPath || !slices.ContainsFunc(pkg.OtherFiles, func(file string) bool { return strings.EqualFold(filepath.Ext(file), ".s") }) {
		return false
	}

	switch m.classify(pkg) {
	case classThirdParty:
		return !m.options.moduleOnly
	case classApp:
		tests, _ := filepath.Glob(filepath.Join(pkg.Dir, "*_test.go"))
		return !m.includeTestClosure || len(tests) == 0
	default:
		return false
	}
}

// portableRefusal is a package whose module has portable files that broke a rule, and why.
type portableRefusal struct {
	path   string
	reason string
}

// reportPortablePackages prints one line per converted package that uses portable files, and one per package whose
// portable files broke a rule.
func (m *ModuleConverter) reportPortablePackages() {
	for _, path := range slices.Sorted(maps.Keys(portablePackages)) {
		if _, converts := m.graph.packages[path]; !converts {
			continue // a published package answers it (nugetSubstitution.go)
		}

		fmt.Printf("%s: %s\n", path, portablePackageSentence(portablePackages[path]))
	}

	slices.SortFunc(m.portableRefusals, func(a, b portableRefusal) int { return strings.Compare(a.path, b.path) })

	for _, refusal := range m.portableRefusals {
		if _, converts := m.graph.packages[refusal.path]; converts {
			fmt.Printf("%s: its assembly does not convert, and the module's portable Go files are not used: %s\n", refusal.path, refusal.reason)
		}
	}
}

// portablePackageSentence is what the log and MODULE.md say of one package.
func portablePackageSentence(portable *portablePackage) string {
	return fmt.Sprintf("its assembly does not convert; go2cs uses the module's portable Go files (%s)", portable.fileNames())
}

// fileNames names the files that differ from the target's own choice.
func (portable *portablePackage) fileNames() string {
	if len(portable.added) == 0 {
		return "all but " + strings.Join(portable.removed, ", ")
	}

	return strings.Join(portable.added, ", ")
}

// removeReplacedOutputs removes from a package's output folder what an earlier conversion made of the target's own files
// that the portable ones replace. The project compiles every .cs in the folder, so both would declare the same functions
// where an output root is converted into again: after an update of go2cs, or a run with -module-portable=false. As when a
// file is converted again, one that carries the manual conversion marker stays.
func removeReplacedOutputs(portable *portablePackage, packageOutputPath string) {
	if portable == nil {
		return
	}

	for _, name := range portable.removed {
		output := filepath.Join(packageOutputPath, goFileOutputStem(name)+".cs")

		if !fileExists(output) {
			continue
		}

		if handOwned, err := containsManualConversionMarker(output); err != nil {
			showWarning("%v", err)
			continue
		} else if handOwned {
			showWarning("%s is written by hand and stays, though this package now converts from other files: %s", output, portable.fileNames())
			continue
		}

		if err := os.Remove(output); err != nil {
			showWarning("%v", err)
		}
	}
}

// portableModuleSection is MODULE.md's section naming the packages that converted from portable files, or "".
func portableModuleSection() string {
	if len(portablePackages) == 0 {
		return ""
	}

	var section strings.Builder

	section.WriteString("\n## Portable Go files\n\n")
	section.WriteString("Go builds these packages with assembly for this target, which go2cs does not convert. They were converted\n")
	fmt.Fprintf(&section, "from the module's own portable Go files, those Go chooses for %s.\n\n", portableArch)

	for _, path := range slices.Sorted(maps.Keys(portablePackages)) {
		portable := portablePackages[path]
		fmt.Fprintf(&section, "- `%s`: %s\n", path, portable.fileNames())

		for _, change := range portable.changes {
			fmt.Fprintf(&section, "  - %s\n", change)
		}
	}

	return section.String()
}

// choosePortableFiles chooses pkg's files as for portableArch. It answers nil and no reason when the package needs none
// (go2cs answers every function without a body) or the module has none, and a reason when they break rule 3 or 4.
func choosePortableFiles(pkg *packages.Package, options Options) (*portablePackage, string) {
	target := parsePortableSources(pkg.GoFiles)
	unanswered := unansweredFunctions(target, pkg.PkgPath, pkg.Dir, options)

	if len(unanswered) == 0 {
		return nil, ""
	}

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

	portable := &portablePackage{}
	var sources []portableSource

	for _, entry := range entries {
		name := entry.Name()

		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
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
				if fact := parsed[0].machineFact(); fact != "" {
					return nil, fmt.Sprintf("%s is for another processor (%s) and %s", name, portableArch, fact)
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

	// Rule 1. The assembly beside the portable files is not the target's, so no trampoline answers a function here.
	for _, source := range sources {
		for _, function := range source.functions() {
			if function.Body == nil && !source.linknames[function.Name.Name] {
				return nil, ""
			}
		}
	}

	if refusal := constantInPlaceOfAssembly(target, sources, unanswered); refusal != "" {
		return nil, refusal
	}

	return portable, ""
}

// portableSource is one parsed file of a candidate package.
type portableSource struct {
	file      *ast.File
	linknames map[string]bool // the functions a two-name //go:linkname gives a body elsewhere
}

func parsePortableSources(paths []string) (sources []portableSource) {
	for _, path := range paths {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments|parser.SkipObjectResolution)

		if file == nil || err != nil {
			continue
		}

		source := portableSource{file: file, linknames: map[string]bool{}}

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

// constantInPlaceOfAssembly is rule 4: the first exported function that was assembly, or called it by name, and whose
// portable form is empty or only returns a constant, itself or through one call. "" when there is none.
func constantInPlaceOfAssembly(target []portableSource, portable []portableSource, unanswered map[string]bool) string {
	reached := map[string]bool{}

	for _, source := range target {
		for _, function := range source.functions() {
			if function.Body == nil {
				reached[portableFunctionName(function)] = unanswered[portableFunctionName(function)]
				continue
			}

			ast.Inspect(function.Body, func(node ast.Node) bool {
				if call, ok := node.(*ast.CallExpr); ok {
					if name, ok := call.Fun.(*ast.Ident); ok && unanswered[name.Name] {
						reached[portableFunctionName(function)] = true
					}
				}

				return true
			})
		}
	}

	constants := map[string]bool{}

	for _, source := range portable {
		for _, function := range source.functions() {
			constants[portableFunctionName(function)] = onlyReturnsConstant(function)
		}
	}

	for _, source := range portable {
		for _, function := range source.functions() {
			name := portableFunctionName(function)

			if !function.Name.IsExported() || !reached[name] {
				continue
			}

			if constants[name] || constants[onlyCalls(function)] {
				return fmt.Sprintf("%s only returns a constant there", name)
			}
		}
	}

	return ""
}

// onlyReturnsConstant reports whether a body is empty or one return of constants, none of them `false`.
func onlyReturnsConstant(function *ast.FuncDecl) bool {
	if function.Body == nil || len(function.Body.List) > 1 {
		return false
	}

	if len(function.Body.List) == 0 {
		return true
	}

	statement, ok := function.Body.List[0].(*ast.ReturnStmt)

	if !ok {
		return false
	}

	for _, result := range statement.Results {
		constant := true

		ast.Inspect(result, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.Ident:
				// A name in a constant expression is nil, true or the type of a conversion; false says "not supported",
				// and any other name is a value the function computes or an error it declares.
				constant = constant && (node.Name == "nil" || node.Name == "true" || types.Universe.Lookup(node.Name) != nil && node.Name != "false")
			case *ast.SelectorExpr, *ast.FuncLit, *ast.IndexExpr:
				constant = false
			}

			return constant
		})

		if !constant {
			return false
		}
	}

	return true
}

// onlyCalls is the name of the package's function a one-statement body returns or makes a call of, or "".
func onlyCalls(function *ast.FuncDecl) string {
	if function.Body == nil || len(function.Body.List) != 1 {
		return ""
	}

	var expression ast.Expr

	switch statement := function.Body.List[0].(type) {
	case *ast.ReturnStmt:
		if len(statement.Results) == 1 {
			expression = statement.Results[0]
		}
	case *ast.ExprStmt:
		expression = statement.X
	}

	if call, ok := expression.(*ast.CallExpr); ok {
		if name, ok := call.Fun.(*ast.Ident); ok {
			return name.Name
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

		if found[pkg.PkgPath] == nil || pkg.ID != pkg.PkgPath || dropped[pkg.PkgPath] != "" || portable == nil || pkg.Types == nil || m.classify(pkg) != classApp {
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
			found[pkg.PkgPath].changes = exportedChanges(was.Types, pkg.Types, pkg.TypesSizes)
		}
	})
}

// exportedChanges names the exported constants with another value, the exported types with another size, and the
// exported names only one of the two packages declares.
func exportedChanges(target *types.Package, portable *types.Package, sizes types.Sizes) (changes []string) {
	for _, name := range target.Scope().Names() {
		if !token.IsExported(name) {
			continue
		}

		was, now := target.Scope().Lookup(name), portable.Scope().Lookup(name)

		if now == nil {
			changes = append(changes, fmt.Sprintf("`%s` is not declared", name))
			continue
		}

		switch was := was.(type) {
		case *types.Const:
			if now, ok := now.(*types.Const); ok && !constant.Compare(was.Val(), token.EQL, now.Val()) {
				changes = append(changes, fmt.Sprintf("the constant `%s` is %s, not %s", name, now.Val(), was.Val()))
			}
		case *types.TypeName:
			before, measured := portableTypeSize(was, sizes)

			if after, ok := portableTypeSize(now, sizes); ok && measured && before != after {
				changes = append(changes, fmt.Sprintf("the type `%s` has %d bytes, not %d", name, after, before))
			}
		}
	}

	for _, name := range portable.Scope().Names() {
		if token.IsExported(name) && target.Scope().Lookup(name) == nil {
			changes = append(changes, fmt.Sprintf("`%s` is declared, which the target's files do not have", name))
		}
	}

	return changes
}

// portableTypeSize is a declared type's size; a generic type has none.
func portableTypeSize(object types.Object, sizes types.Sizes) (int64, bool) {
	typeName, ok := object.(*types.TypeName)

	if !ok || sizes == nil {
		return 0, false
	}

	if named, ok := types.Unalias(typeName.Type()).(*types.Named); ok && named.TypeParams().Len() > 0 {
		return 0, false
	}

	return sizes.Sizeof(typeName.Type()), true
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

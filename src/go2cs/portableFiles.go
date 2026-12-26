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
	"go/build"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

// A MODULE THAT KEEPS ASSEMBLY STUBS CONVERTS FROM THE PORTABLE GO FILES IT ALREADY SHIPS
//
// A library gates its assembly in one of two ways. Behind a tag (`!purego`, `!noasm`) the default module tags
// deselect it (defaultModuleBuildTags). Gated on the architecture alone, `//go:build amd64 || arm64` with a twin
// under `!amd64 && !arm64`, no tag reaches it: the assembly functions converted to stubs that throw when called
// (GO2CS2012), although the package holds the same functions in Go for every processor it has no assembly for. fzf and
// wazero stopped at their start that way, and dchest/siphash at its first hash.
//
// So a -recurse conversion selects such a module's files as Go would for a processor the module does not know:
// GOARCH is a name no file and no constraint carries, so `_amd64` files and `amd64` constraints are out and the
// `!amd64` twins are in. The rest of the target stays: GOOS, the tags, and runtime.GOARCH, which the program still
// reports as the target's. Nobody outside the package can tell, because the choice is made only when all of this
// holds, read from a type check rather than assumed:
//
//   - the module keeps at least one stub under the target's own files;
//   - every changed package type-checks from the portable files, and keeps no stub;
//   - its exported names, their types, its exported types' fields and methods and its constants' values are the ones
//     the target's files give, so every importer is converted as before.
//
// The unit is the module, not the package: wazero chooses its interpreter over its machine-code compiler in a
// package that holds no assembly itself (config_unsupported.go). When some package of the module does not pass
// (golang.org/x/sys/unix has no portable form), only the packages that keep stubs and pass change. A module without
// stubs is never read again, and the standard library is out of it: `purego` covers that. `-module-safe-tag=false`, which
// asks for the files a plain `go build` selects, turns it off.

// portableGoarch is the GOARCH portable files are selected with: no processor, so no file and no constraint names it.
const portableGoarch = "go2cs_portable"

// portableSelection is one package's portable file set.
type portableSelection struct {
	pkgPath   string
	dir       string
	goVersion string   // the module's go line, which decides loop variables, ranges and generics
	files     []string // every selected file, absolute, in name order
	imports   []string // what those files import beyond the target's own files, for the load
	stubs     []string // the functions that would have been stubs
}

// portableBuildContext is the go/build context portable files are selected with: asmBuildContext's, for no processor.
func portableBuildContext(dir string, options Options) build.Context {
	context := asmBuildContext(dir, options.targetPlatform, options.buildTags)
	goarch := context.GOARCH
	context.GOARCH = portableGoarch
	context.CgoEnabled = options.parseCgoTargets
	toolTags := context.ToolTags
	context.ToolTags = nil

	// `amd64.v3` constrains on the processor as `amd64` does.
	for _, tag := range toolTags {
		if !strings.HasPrefix(tag, goarch+".") {
			context.ToolTags = append(context.ToolTags, tag)
		}
	}

	return context
}

// portableSelectionAt is the portable file set of the package at dir, or nil when it converts from the target's files.
func (options Options) portableSelectionAt(dir string) *portableSelection {
	for _, selection := range options.portableFiles {
		if samePath(selection.dir, dir) {
			return selection
		}
	}

	return nil
}

// portableOverlay is what a load of the MAIN module's tests replaces on disk so every changed package of it is read
// from its portable files, test files and importers included: a file only the target selects maps to nil, and a file
// only portableGoarch selects maps to its own text under a constraint every target meets, line for line. The go command
// refuses an overlay beneath GOMODCACHE, which is why a dependency's files are chosen after the load instead
// (selectPortableSyntax); a main module is never there (enterModuleCacheReleaseCopy).
func portableOverlay(options Options) (map[string][]byte, error) {
	overlay := map[string][]byte{}

	for _, selection := range options.portableFiles {
		if !isPathUnder(selection.dir, moduleRootDir(options.mainModuleDir)) || !isMainModulePackage(selection.pkgPath, options.mainModulePath) {
			continue
		}

		target := asmBuildContext(selection.dir, options.targetPlatform, options.buildTags)
		target.CgoEnabled = options.parseCgoTargets
		portable := portableBuildContext(selection.dir, options)
		entries, err := os.ReadDir(selection.dir)

		if err != nil {
			return nil, err
		}

		for _, entry := range entries {
			name := entry.Name()

			if extension := filepath.Ext(name); entry.IsDir() || (extension != ".go" && extension != ".s") {
				continue
			}

			before, err := target.MatchFile(selection.dir, name)

			if err != nil {
				return nil, err
			}

			after, err := portable.MatchFile(selection.dir, name)

			if err != nil {
				return nil, err
			}

			path := filepath.Join(selection.dir, name)

			// The portable files define the functions the target's assembly does, so none of it is assembled.
			if filepath.Ext(name) == ".s" {
				after = false
			}

			if before && !after {
				overlay[path] = nil
			}

			if after && !before {
				source, err := os.ReadFile(path)

				if err != nil {
					return nil, err
				}

				overlay[path] = withoutBuildConstraint(source)
			}
		}
	}

	return overlay, nil
}

// withoutBuildConstraint is source with its //go:build line met by every target and its older +build lines emptied.
func withoutBuildConstraint(source []byte) []byte {
	lines := strings.SplitAfter(string(source), "\n")

	for i, line := range lines {
		text := strings.TrimSpace(line)
		ending := line[len(strings.TrimRight(line, "\r\n")):]

		if strings.HasPrefix(text, "package ") {
			break
		}

		if strings.HasPrefix(text, "//go:build ") {
			lines[i] = "//go:build go1.1" + ending
		} else if strings.HasPrefix(text, "// +build ") || strings.HasPrefix(text, "//+build ") {
			lines[i] = "//" + ending
		}
	}

	return []byte(strings.Join(lines, ""))
}

// portableLoaderOverlay is portableOverlay for go/packages, which has no word for a removed file.
func portableLoaderOverlay(options Options) (map[string][]byte, error) {
	overlay, err := portableOverlay(options)

	for path, content := range overlay {
		if content == nil {
			overlay[path] = []byte("//go:build ignore\n\npackage ignored\n")
		}
	}

	return overlay, err
}

// portableOracleOverlay writes portableOverlay for `go test -overlay`, so Go's side of a comparison runs the files the
// converted side was made from, and answers the file's name ("" when nothing is replaced) and what removes it.
func portableOracleOverlay(options Options) (string, func(), error) {
	overlay, err := portableOverlay(options)

	if err != nil || len(overlay) == 0 {
		return "", func() {}, err
	}

	work, err := os.MkdirTemp("", "go2cs-portable-")

	if err != nil {
		return "", func() {}, err
	}

	remove := func() { os.RemoveAll(work) }
	replace := map[string]string{}

	for i, path := range slices.Sorted(maps.Keys(overlay)) {
		replace[path] = ""

		if content := overlay[path]; content != nil {
			replace[path] = filepath.Join(work, fmt.Sprintf("%d_%s", i, filepath.Base(path)))

			if err := os.WriteFile(replace[path], content, 0o644); err != nil {
				remove()
				return "", func() {}, err
			}
		}
	}

	text, err := json.Marshal(map[string]map[string]string{"Replace": replace})

	if err == nil {
		err = os.WriteFile(filepath.Join(work, "overlay.json"), text, 0o644)
	}

	if err != nil {
		remove()
		return "", func() {}, err
	}

	return filepath.Join(work, "overlay.json"), remove, nil
}

// portableFileNames answers the non-test Go files of dir a build for portableGoarch selects.
func portableFileNames(dir string, options Options) ([]string, error) {
	context := portableBuildContext(dir, options)
	entries, err := os.ReadDir(dir)

	if err != nil {
		return nil, err
	}

	var files []string

	for _, entry := range entries {
		name := entry.Name()

		if entry.IsDir() || filepath.Ext(name) != ".go" || strings.HasSuffix(name, "_test.go") {
			continue
		}

		included, err := context.MatchFile(dir, name)

		if err != nil {
			return nil, err
		}

		if included {
			files = append(files, filepath.Join(dir, name))
		}
	}

	return files, nil
}

// asmStubsOf names the functions of files that would convert to a stub: no Go body, no linkname directive, no
// trampoline and no golib body go2cs forwards to.
func asmStubsOf(pkgPath, dir string, files []string, options Options) ([]string, error) {
	trampolines := asmTrampolineIndex(dir, options.targetPlatform, options.buildTags)
	var stubs []string

	for _, path := range files {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments|parser.SkipObjectResolution)

		if err != nil {
			return nil, err
		}

		linked := map[string]bool{}

		for _, group := range file.Comments {
			for _, comment := range group.List {
				if fields := strings.Fields(comment.Text); len(fields) > 1 && fields[0] == "//go:linkname" {
					linked[fields[1]] = true
				}
			}
		}

		for _, decl := range file.Decls {
			funcDecl, ok := decl.(*ast.FuncDecl)

			if !ok || funcDecl.Body != nil || linked[funcDecl.Name.Name] {
				continue
			}

			name := funcDecl.Name.Name

			if _, forwarded := trampolines[name]; forwarded {
				continue
			}

			if _, forwarded := asmForwardBodies[pkgPath+"."+name]; forwarded {
				continue
			}

			if _, forwarded := asmCpuInstructionRow(dir, name, options); forwarded {
				continue
			}

			stubs = append(stubs, name)
		}
	}

	sort.Strings(stubs)
	return stubs, nil
}

// selectPortableFiles decides, module by module, which packages of the closure convert from their portable files
// (m.options.portableFiles), and gives the closure those packages' portable imports, so the convert-set and its order
// follow the files that convert. A package only the portable files import joins the closure.
func (m *ModuleConverter) selectPortableFiles(closure map[string]*packages.Package) error {
	if err := m.selectModulesPortableFiles(closure, nil); err != nil {
		return err
	}

	// A package only the replaced files imported converts for nobody.
	if len(m.options.portableFiles) > 0 {
		reached := m.reachedPackages(closure, nil)

		for pkgPath := range closure {
			if !reached[pkgPath] {
				delete(closure, pkgPath)
			}
		}
	}

	return nil
}

// selectTestPortableFiles is selectPortableFiles for the packages that only the module's tests brought into the closure
// after production, whose packages are named: their modules are read again, and what the choice adds converts too.
func (m *ModuleConverter) selectTestPortableFiles(closure map[string]*packages.Package, production map[string]bool) error {
	joined := map[string]bool{}

	for pkgPath, pkg := range closure {
		if !production[pkgPath] && pkg.Module != nil {
			joined[pkg.Module.Path] = true
		}
	}

	if len(joined) == 0 {
		return nil
	}

	before := maps.Clone(closure)

	if err := m.selectModulesPortableFiles(closure, joined); err != nil {
		return err
	}

	for pkgPath, pkg := range closure {
		if class := m.classify(pkg); before[pkgPath] == nil && (class == classApp || class == classThirdParty) {
			m.addToConvertSet(pkg)
		}
	}

	return nil
}

// selectModulesPortableFiles chooses for the closure's modules, or for the named ones alone.
func (m *ModuleConverter) selectModulesPortableFiles(closure map[string]*packages.Package, named map[string]bool) error {
	if !m.options.portableModuleFiles {
		return nil
	}

	modules := map[string][]*packages.Package{}

	for _, pkg := range closure {
		class := m.classify(pkg)

		if pkg.Module == nil || len(pkg.GoFiles) == 0 || (class != classApp && class != classThirdParty) || (named != nil && !named[pkg.Module.Path]) {
			continue
		}

		modules[pkg.Module.Path] = append(modules[pkg.Module.Path], pkg)
	}

	for _, path := range slices.Sorted(maps.Keys(modules)) {
		if err := m.selectModulePortableFiles(path, modules[path], closure); err != nil {
			return err
		}
	}

	return nil
}

// reachedPackages names the closure's packages the app's own reach, reading the changed packages' imports from their
// selections.
func (m *ModuleConverter) reachedPackages(closure map[string]*packages.Package, changed map[string]*portableSelection) map[string]bool {
	reached := map[string]bool{}
	var walk func(pkgPath string)

	walk = func(pkgPath string) {
		pkg := closure[pkgPath]

		if pkg == nil || reached[pkgPath] {
			return
		}

		reached[pkgPath] = true
		imports := pkg.Imports

		if selection := changed[pkgPath]; selection != nil {
			imports = portableImports(pkg, selection, closure)
		}

		for _, imported := range imports {
			walk(imported.PkgPath)
		}
	}

	for pkgPath, pkg := range closure {
		if pkg.Module != nil && pkg.Module.Main {
			walk(pkgPath)
		}
	}

	return reached
}

func (m *ModuleConverter) selectModulePortableFiles(modulePath string, members []*packages.Package, closure map[string]*packages.Package) error {
	sort.Slice(members, func(i, j int) bool { return members[i].PkgPath < members[j].PkgPath })

	stubs := map[string][]string{}

	for _, pkg := range members {
		// -recurse=module converts the app's packages alone.
		if m.options.moduleOnly && m.classify(pkg) != classApp {
			return nil
		}

		if len(selectedAsmSources(pkg.Dir, m.options.targetPlatform, m.options.buildTags)) == 0 {
			continue
		}

		names, err := asmStubsOf(pkg.PkgPath, pkg.Dir, pkg.GoFiles, m.options)

		if err != nil {
			// A file that does not parse is reported by the package's own load.
			return nil
		}

		if len(names) > 0 {
			stubs[pkg.PkgPath] = names
		}
	}

	if len(stubs) == 0 {
		return nil
	}

	changed := map[string]*portableSelection{}
	checked := map[string]*packages.Package{}
	refusals := map[string]string{}

	// The packages with no portable file at all: they may only go, so nothing that converts may import them.
	var gone []string

	// A package only the portable files import is a member too, and may have portable files of its own.
	for queue := members; len(queue) > 0; {
		candidates := map[string]*portableSelection{}
		patterns := []string{}

		for _, pkg := range queue {
			selection := portableSelectionOf(pkg, m.options)

			if selection == nil {
				if stubs[pkg.PkgPath] != nil {
					refusals[pkg.PkgPath] = "the package has no other files"
				}

				continue
			}

			if len(selection.files) == 0 {
				gone = append(gone, pkg.PkgPath)
				continue
			}

			selection.stubs = stubs[pkg.PkgPath]
			candidates[pkg.PkgPath] = selection
			patterns = append(append(patterns, pkg.PkgPath), selection.imports...)
		}

		queue = nil

		if len(candidates) == 0 {
			break
		}

		loaded, err := m.loadPortablePackages(patterns)

		if err != nil {
			return err
		}

		for _, pkgPath := range slices.Sorted(maps.Keys(candidates)) {
			if pkg := loaded[pkgPath]; pkg == nil {
				refusals[pkgPath] = "it does not load"
			} else if refusal := portableRefusal(pkg, candidates[pkgPath], loaded, m.options); refusal != "" {
				refusals[pkgPath] = refusal
			} else {
				changed[pkgPath], checked[pkgPath] = candidates[pkgPath], pkg
			}
		}

		// Only the packages an accepted selection imports join.
		for _, pkgPath := range slices.Sorted(maps.Keys(candidates)) {
			if changed[pkgPath] == nil {
				continue
			}

			for _, imported := range candidates[pkgPath].imports {
				var join func(pkg *packages.Package)

				join = func(pkg *packages.Package) {
					if pkg == nil || closure[pkg.PkgPath] != nil {
						return
					}

					closure[pkg.PkgPath] = pkg

					if pkg.Module != nil && pkg.Module.Path == modulePath && len(pkg.GoFiles) > 0 {
						queue = append(queue, pkg)
					}

					for _, next := range pkg.Imports {
						join(next)
					}
				}

				join(loaded[imported])
			}
		}
	}

	if len(gone) > 0 {
		reached := m.reachedPackages(closure, changed)

		for _, pkgPath := range gone {
			if reached[pkgPath] {
				refusals[pkgPath] = "the package has no file for a processor without assembly"
			}
		}
	}

	for _, pkgPath := range slices.Sorted(maps.Keys(refusals)) {
		fmt.Printf("Module %s: %s keeps the target's own files: %s\n", modulePath, pkgPath, refusals[pkgPath])
	}

	if len(refusals) > 0 {
		for pkgPath := range changed {
			if len(stubs[pkgPath]) == 0 {
				delete(changed, pkgPath)
			}
		}
	}

	if len(changed) == 0 {
		return nil
	}

	if m.options.portableFiles == nil {
		m.options.portableFiles = map[string]*portableSelection{}
	}

	var replaced []string

	for _, pkgPath := range slices.Sorted(maps.Keys(changed)) {
		selection := changed[pkgPath]
		m.options.portableFiles[pkgPath] = selection
		pkg, portable := closure[pkgPath], checked[pkgPath]
		pkg.Imports, pkg.GoFiles = portableImports(pkg, selection, closure), portable.GoFiles

		// What reads the closure's syntax and types reads the files that convert (importerInlineArraySeeds).
		if len(pkg.Syntax) > 0 {
			pkg.Fset, pkg.Syntax, pkg.Types, pkg.TypesInfo, pkg.CompiledGoFiles = portable.Fset, portable.Syntax, portable.Types, portable.TypesInfo, portable.CompiledGoFiles
		}

		if len(selection.stubs) > 0 {
			replaced = append(replaced, fmt.Sprintf("%s (%s)", pkgPath, strings.Join(selection.stubs, ", ")))
		}
	}

	fmt.Printf("Module %s: its portable Go files convert in place of its assembly: %s\n", modulePath, strings.Join(replaced, "; "))
	return nil
}

// portableSelectionOf is the package's portable file set, empty when the package has none, or nil when it is the
// target's own or cannot be read.
func portableSelectionOf(pkg *packages.Package, options Options) *portableSelection {
	files, err := portableFileNames(pkg.Dir, options)

	if err != nil {
		return nil
	}

	target := map[string]bool{}

	for _, path := range pkg.GoFiles {
		target[filepath.Clean(path)] = true
	}

	same := len(files) == len(target)
	imports := map[string]bool{}

	for _, path := range files {
		if target[filepath.Clean(path)] {
			continue
		}

		same = false
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)

		if err != nil {
			return nil
		}

		for _, spec := range file.Imports {
			imported := strings.Trim(spec.Path.Value, "`\"")

			// The route of a package that imports "C" reads the target's own files (cgoRoute.go).
			if imported == "C" {
				return nil
			}

			if pkg.Imports[imported] == nil && imported != "unsafe" {
				imports[imported] = true
			}
		}
	}

	if same {
		return nil
	}

	return &portableSelection{pkgPath: pkg.PkgPath, dir: pkg.Dir, goVersion: pkg.Module.GoVersion, files: files, imports: slices.Sorted(maps.Keys(imports))}
}

// loadPortablePackages loads the patterns with syntax and types from the main module, as processConversion does, and
// answers every package reached by import path.
func (m *ModuleConverter) loadPortablePackages(patterns []string) (map[string]*packages.Package, error) {
	cfg := &packages.Config{
		Mode:       packages.LoadAllSyntax | packages.NeedModule,
		Dir:        m.options.mainModuleDir,
		BuildFlags: m.options.loaderBuildFlags(),
		Env:        m.closureLoaderEnv(),
		ParseFile:  parseFileUnparenAddressOperands,
	}

	pkgs, err := packages.Load(cfg, patterns...)

	if err != nil {
		return nil, fmt.Errorf("loading a module's portable files: %w", err)
	}

	return packagesByPath(pkgs), nil
}

func packagesByPath(roots []*packages.Package) map[string]*packages.Package {
	byPath := map[string]*packages.Package{}

	packages.Visit(roots, nil, func(pkg *packages.Package) { byPath[pkg.PkgPath] = pkg })
	return byPath
}

// portableRefusal says why pkg cannot convert from its portable files, or "" when it can. It leaves pkg re-checked
// from them; the packages that import it in this load keep the types they were checked against.
func portableRefusal(pkg *packages.Package, selection *portableSelection, loaded map[string]*packages.Package, options Options) string {
	if len(pkg.Errors) > 0 || pkg.Types == nil {
		return "the target's own files do not type-check"
	}

	for _, imported := range selection.imports {
		if found := loaded[imported]; found == nil || found.Types == nil || len(found.Errors) > 0 {
			return fmt.Sprintf("%s does not load", imported)
		}
	}

	target := pkg.Types

	if err := selectPortableSyntax(pkg, selection, loaded); err != nil {
		return err.Error()
	}

	if stubs, err := asmStubsOf(pkg.PkgPath, pkg.Dir, pkg.GoFiles, options); err != nil {
		return err.Error()
	} else if len(stubs) > 0 {
		return fmt.Sprintf("its portable files have no Go body for %s either", strings.Join(stubs, ", "))
	}

	return exportedDifference(target, pkg.Types)
}

// selectPortableSyntax puts the portable files in place of the target's in a loaded package: its file lists, syntax,
// imports and types. A file both sets hold keeps its parsed tree.
func selectPortableSyntax(pkg *packages.Package, selection *portableSelection, loaded map[string]*packages.Package) error {
	parsed := map[string]*ast.File{}

	for _, file := range pkg.Syntax {
		parsed[filepath.Clean(pkg.Fset.Position(file.FileStart).Filename)] = file
	}

	syntax := make([]*ast.File, 0, len(selection.files))

	for _, path := range selection.files {
		file := parsed[filepath.Clean(path)]

		if file == nil {
			source, err := os.ReadFile(path)

			if err != nil {
				return err
			}

			if file, err = parseFileUnparenAddressOperands(pkg.Fset, path, source); err != nil {
				return err
			}
		}

		syntax = append(syntax, file)
	}

	imports := portableImports(pkg, selection, loaded)
	info := &types.Info{
		Types:        make(map[ast.Expr]types.TypeAndValue),
		Defs:         make(map[*ast.Ident]types.Object),
		Uses:         make(map[*ast.Ident]types.Object),
		Implicits:    make(map[ast.Node]types.Object),
		Instances:    make(map[*ast.Ident]types.Instance),
		Scopes:       make(map[ast.Node]*types.Scope),
		Selections:   make(map[*ast.SelectorExpr]*types.Selection),
		FileVersions: make(map[*ast.File]string),
	}

	config := &types.Config{
		Importer: portableImporter(func(path string) (*types.Package, error) {
			if path == "unsafe" {
				return types.Unsafe, nil
			}

			if imported := imports[path]; imported != nil && imported.Types != nil {
				return imported.Types, nil
			}

			return nil, fmt.Errorf("%s is not loaded", path)
		}),
		Sizes: pkg.TypesSizes,
	}

	if selection.goVersion != "" {
		config.GoVersion = "go" + selection.goVersion
	}

	checked, err := config.Check(pkg.PkgPath, pkg.Fset, syntax, info)

	if err != nil {
		return err
	}

	pkg.GoFiles = append([]string(nil), selection.files...)
	pkg.CompiledGoFiles = append([]string(nil), selection.files...)
	pkg.Syntax, pkg.Types, pkg.TypesInfo, pkg.Imports = syntax, checked, info, imports
	return nil
}

type portableImporter func(path string) (*types.Package, error)

func (importer portableImporter) Import(path string) (*types.Package, error) { return importer(path) }

// portableImports is pkg's import map with the portable files' own imports added. What only the target's files import
// goes, read from the files, so an edge or a reference to it does not stay.
func portableImports(pkg *packages.Package, selection *portableSelection, loaded map[string]*packages.Package) map[string]*packages.Package {
	imports := map[string]*packages.Package{}

	for _, path := range selection.files {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)

		if err != nil {
			continue
		}

		for _, spec := range file.Imports {
			name := strings.Trim(spec.Path.Value, "`\"")

			if imported := pkg.Imports[name]; imported != nil {
				imports[name] = imported
			} else if imported := loaded[name]; imported != nil {
				imports[name] = imported
			}
		}
	}

	return imports
}

// exportedDifference names the first thing an importer of the package could tell apart between its two forms, or "".
// A named type is compared by its structure and its exported methods wherever an exported declaration reaches it,
// exported or not: an importer's conversion reads a struct's unexported fields too (its zero value, its copy).
func exportedDifference(target, portable *types.Package) string {
	spell := func(t types.Type) string {
		return types.TypeString(withoutParameterNames(t), func(pkg *types.Package) string { return pkg.Path() })
	}

	compared := map[string]bool{}
	var difference string
	var compareNamed func(name string)

	reach := func(root types.Type) {
		seen := map[types.Type]bool{}
		var walk func(t types.Type)

		walk = func(t types.Type) {
			if t == nil || seen[t] || difference != "" {
				return
			}

			seen[t] = true

			switch t := types.Unalias(t).(type) {
			case *types.Named:
				if object := t.Obj(); object.Pkg() == target && object.Parent() == target.Scope() {
					compareNamed(object.Name())
				}

				for i := 0; i < t.TypeArgs().Len(); i++ {
					walk(t.TypeArgs().At(i))
				}
			case *types.Pointer:
				walk(t.Elem())
			case *types.Slice:
				walk(t.Elem())
			case *types.Array:
				walk(t.Elem())
			case *types.Chan:
				walk(t.Elem())
			case *types.Map:
				walk(t.Key())
				walk(t.Elem())
			case *types.Tuple:
				for i := 0; i < t.Len(); i++ {
					walk(t.At(i).Type())
				}
			case *types.Signature:
				walk(t.Params())
				walk(t.Results())
			case *types.Struct:
				for i := 0; i < t.NumFields(); i++ {
					walk(t.Field(i).Type())
				}
			case *types.Interface:
				for i := 0; i < t.NumMethods(); i++ {
					walk(t.Method(i).Type())
				}
			}
		}

		walk(root)
	}

	compareNamed = func(name string) {
		if compared[name] || difference != "" {
			return
		}

		compared[name] = true
		before, beforeIsType := target.Scope().Lookup(name).(*types.TypeName)
		after, afterIsType := portable.Scope().Lookup(name).(*types.TypeName)

		if !beforeIsType || !afterIsType || before.IsAlias() != after.IsAlias() ||
			spell(before.Type()) != spell(after.Type()) ||
			spell(before.Type().Underlying()) != spell(after.Type().Underlying()) {
			difference = "type " + name
			return
		}

		methods := func(t types.Type) map[string]string {
			set := map[string]string{}

			for _, receiver := range []types.Type{t, types.NewPointer(t)} {
				list := types.NewMethodSet(receiver)

				for i := 0; i < list.Len(); i++ {
					if method := list.At(i).Obj(); method.Exported() {
						set[spell(receiver)+"."+method.Name()] = spell(method.Type())
					}
				}
			}

			return set
		}

		beforeMethods, afterMethods := methods(before.Type()), methods(after.Type())

		if len(beforeMethods) != len(afterMethods) {
			difference = "the methods of " + name
			return
		}

		for method, signature := range beforeMethods {
			if afterMethods[method] != signature {
				difference = method
				return
			}
		}

		reach(before.Type().Underlying())

		for i := 0; i < types.NewMethodSet(types.NewPointer(before.Type())).Len(); i++ {
			if method := types.NewMethodSet(types.NewPointer(before.Type())).At(i).Obj(); method.Exported() {
				reach(method.Type())
			}
		}
	}

	for _, name := range target.Scope().Names() {
		if !ast.IsExported(name) || difference != "" {
			continue
		}

		before, after := target.Scope().Lookup(name), portable.Scope().Lookup(name)

		if after == nil || fmt.Sprintf("%T", before) != fmt.Sprintf("%T", after) ||
			spell(before.Type()) != spell(after.Type()) {
			return name
		}

		if constant, ok := before.(*types.Const); ok && constant.Val().ExactString() != after.(*types.Const).Val().ExactString() {
			return "constant " + name
		}

		if _, isType := before.(*types.TypeName); isType {
			compareNamed(name)
		} else {
			reach(before.Type())
		}
	}

	return difference
}

// withoutParameterNames is t with every signature's parameters and results unnamed: siphash calls the same slice `b` in
// its assembly file and `p` in its portable one, and no caller can tell.
func withoutParameterNames(t types.Type) types.Type {
	unnamed := func(tuple *types.Tuple) *types.Tuple {
		vars := make([]*types.Var, tuple.Len())

		for i := range vars {
			vars[i] = types.NewParam(token.NoPos, nil, "", withoutParameterNames(tuple.At(i).Type()))
		}

		return types.NewTuple(vars...)
	}

	switch t := t.(type) {
	case *types.Pointer:
		return types.NewPointer(withoutParameterNames(t.Elem()))
	case *types.Slice:
		return types.NewSlice(withoutParameterNames(t.Elem()))
	case *types.Array:
		return types.NewArray(withoutParameterNames(t.Elem()), t.Len())
	case *types.Map:
		return types.NewMap(withoutParameterNames(t.Key()), withoutParameterNames(t.Elem()))
	case *types.Chan:
		return types.NewChan(t.Dir(), withoutParameterNames(t.Elem()))
	case *types.Signature:
		// A type parameter belongs to one signature, so a generic one is spelled as it stands.
		if t.TypeParams().Len() > 0 {
			return t
		}

		return types.NewSignatureType(nil, nil, nil, unnamed(t.Params()), unnamed(t.Results()), t.Variadic())
	case *types.Struct:
		fields, tags := make([]*types.Var, t.NumFields()), make([]string, t.NumFields())

		for i := range fields {
			field := t.Field(i)
			fields[i] = types.NewField(token.NoPos, field.Pkg(), field.Name(), withoutParameterNames(field.Type()), field.Embedded())
			tags[i] = t.Tag(i)
		}

		return types.NewStruct(fields, tags)
	}

	return t
}

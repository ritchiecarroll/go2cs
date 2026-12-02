// packageInitChain.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/ast"
	"go/build"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

// A package outside the standard library initializes the way Go does: its imports first, then its
// package-level variables in dependency order, then its `init` functions in the order the files
// are given to the compiler, and all of it before `main`. C# gives none of that for free. A static
// field initializer runs at the first read of the class, so a variable nothing reads never runs,
// and an `init` converted to a module initializer runs before the variables it may read.
//
// So such a package, when it has initialization Go could observe, gets one generated method,
// `ᴛᴛinit`, in package_init.cs: it runs the initialization of every package of the program it
// imports (in Go's order), then its own variables (golib's initPackageVars runs the class's field
// initializers and the ordered relocations of package_init.cs), then its `init` functions, which
// are then plain methods. golib runs it at most once.
//
// Who calls it:
//   - in a program, golib's MainThread.Run calls package main's `ᴛᴛinit` on the startup thread just
//     before `main`, OUTSIDE every module and class constructor. A goroutine that an initializer or
//     an `init` starts can then touch the package's types and functions, where a module
//     constructor holds a lock that blocks it. Package main's module initializer registers it
//     (builtin.initProgram), first of all its module initializers, so that the imported packages'
//     own module initializers, which the ImportInitializers hooks force, know a `main` will run them.
//   - a library loaded with no Go `main` (a C# consumer, the converted-test host) runs it from its own
//     module initializer instead (builtin.initLibrary), as the `init` functions ran before.
//
// The standard library is untouched (owner ruling 2026-10-22: it stays first-read), so this decides
// on the PACKAGE, never on the driver: -stdlib, a single-package run and -tests emit the same for it.

// packageInitChainTargets lists, in Go's order, the package class of every package outside the
// standard library that the package being converted imports, directly or not, and that declares an
// `init` function or any package-level initializer (packageHasInitializerOrInit). go2cs-gen calls the
// `ᴛᴛinit` of each that declares one and forces the module of each that does not
// (InitImportsGenerator): the converter cannot know which do, since a package converted by an older
// go2cs has none, so it lists every package that might.
var packageInitChainTargets []string

// packageEmitsInitChain reports that the package being converted declares `ᴛᴛinit`: its `init`
// functions are then plain methods, package_init.cs declares the method, and package_info.cs
// carries the module initializer that registers or runs it.
var packageEmitsInitChain bool

// packageInitFunctionNames lists the C# names of the package's own `init` functions, in Go's order:
// the converter names them init, initΔ1, initΔ2 ... in that same order (visitFuncDecl), since files
// convert in sorted file-name order, which is the order Go gives them to the compiler.
var packageInitFunctionNames []string

// packageInitChainMain reports that the package being converted is a program's package main.
var packageInitChainMain bool

// PackageInitChainMethod is the generated method that initializes a package outside the standard
// library (see the comment above).
const PackageInitChainMethod = TempVarMarker + TempVarMarker + "init"

// PackageInitChainSection names the package_info.cs marker section carrying the module initializer
// that registers or runs `ᴛᴛinit`. It sits before ImportInitializers, so in package main it runs
// before the hooks that force the imported packages' modules.
const PackageInitChainSection = "PackageInitializers"

// collectPackageInitChain decides, before any file of pkg is converted, whether pkg declares
// `ᴛᴛinit` and what it calls. Called after resetPackageState, which clears this state.
func collectPackageInitChain(pkg *packages.Package) {
	packageInitChainTargets = nil
	packageEmitsInitChain = false
	packageInitFunctionNames = nil
	packageInitChainMain = false

	if !currentPackageOutsideGoroot || pkg.Types == nil {
		return
	}

	// initializingTargets counts the listed packages that initialize something Go could observe
	// (packageInitializes); a package main with no work of its own drives the program only for them.
	initializingTargets := 0

	for _, dependency := range goInitOrder(userImportClosure(pkg)) {
		if !packageHasInitializerOrInit(dependency) {
			continue
		}

		packageInitChainTargets = append(packageInitChainTargets,
			convertImportPathToNamespace(dependency.PkgPath, PackageSuffix))

		if packageInitializes(dependency) {
			initializingTargets++
		}
	}

	// A relocated initializer runs from ᴛᴛinit too: a package outside the standard library has no
	// static constructor (collectMovedInitVars runs before this). A package main whose imports hold
	// only constant initializers declares no ᴛᴛinit and registers nothing, so each of those packages
	// runs its own from its module initializer (builtin.initLibrary), as before any program existed.
	packageInitChainMain = pkg.Name == "main"
	packageEmitsInitChain = packageHasOwnInitWork(pkg) || len(packageMovedInitVars) > 0 ||
		packageInitChainMain && initializingTargets > 0

	if !packageEmitsInitChain {
		return
	}

	for i := range packageInitFunctionCount(pkg) {
		if i == 0 {
			packageInitFunctionNames = append(packageInitFunctionNames, "init")
		} else {
			packageInitFunctionNames = append(packageInitFunctionNames, fmt.Sprintf("init%s%d", ShadowVarMarker, i))
		}
	}
}

// packageHasInitializerOrInit reports that p declares an `init` function or any package-level
// initializer, a constant one included. packageInitializes leaves a constant right-hand side out, but
// such an initializer is still relocated into p's ᴛᴛinit when it reads a constant declared in a later
// file (`var UserAgent = "lib/" + Version`, collectMovedInitVars), and an importer that drives the
// program's initialization must then call that ᴛᴛinit, since p's own module initializer leaves it to
// the program (builtin.initLibrary). Whether p relocates is decided by p's own conversion, so an
// importer lists every package that might.
func packageHasInitializerOrInit(p *packages.Package) bool {
	return packageInitializes(p) || p.TypesInfo != nil && len(p.TypesInfo.InitOrder) > 0
}

// packageOutsideGoroot is currentPackageOutsideGoroot's predicate for any loaded package.
func packageOutsideGoroot(pkg *packages.Package) bool {
	return pkg.Dir != "" && !isPathUnder(pkg.Dir, filepath.Join(build.Default.GOROOT, "src"))
}

// userImportClosure returns every package outside the standard library that pkg imports, directly
// or not, keyed by import path. A standard-library package is not walked into: it can import no
// package outside the standard library.
func userImportClosure(pkg *packages.Package) map[string]*packages.Package {
	closure := map[string]*packages.Package{}
	var walk func(p *packages.Package)

	walk = func(p *packages.Package) {
		for _, dependency := range p.Imports {
			if dependency == nil || !packageOutsideGoroot(dependency) {
				continue
			}

			if _, seen := closure[dependency.PkgPath]; seen {
				continue
			}

			closure[dependency.PkgPath] = dependency
			walk(dependency)
		}
	}

	walk(pkg)

	return closure
}

// goInitOrder orders packages as Go initializes them (the Go specification's "Package
// initialization", Go 1.21 and later): sorted by import path, it repeatedly takes the first package
// whose imports are all initialized. Imports outside the set (the standard library) count as done.
func goInitOrder(set map[string]*packages.Package) []*packages.Package {
	remaining := make([]string, 0, len(set))

	for path := range set {
		remaining = append(remaining, path)
	}

	sort.Strings(remaining)

	done := map[string]bool{}
	ordered := make([]*packages.Package, 0, len(remaining))

	for len(remaining) > 0 {
		next := -1

		for i, path := range remaining {
			ready := true

			for dependencyPath := range set[path].Imports {
				if _, inSet := set[dependencyPath]; inSet && !done[dependencyPath] {
					ready = false
					break
				}
			}

			if ready {
				next = i
				break
			}
		}

		if next < 0 {
			// An import cycle, which Go refuses; keep the rest in path order rather than spin.
			next = 0
		}

		path := remaining[next]
		done[path] = true
		ordered = append(ordered, set[path])
		remaining = append(remaining[:next], remaining[next+1:]...)
	}

	return ordered
}

// packageHasOwnInitWork reports that Go could observe when p initializes: p declares an `init`
// function, or a package-level variable whose initializer is observable (observableInitializer:
// one the lazy-holder rules refuse, such as a call). A package whose initializers are all pure
// values keeps C#'s first-read initialization, which no program can tell apart.
func packageHasOwnInitWork(p *packages.Package) bool {
	if packageInitFunctionCount(p) > 0 {
		return true
	}

	if p.TypesInfo == nil || p.Types == nil {
		return false
	}

	scope := p.Types.Scope()

	for _, initializer := range p.TypesInfo.InitOrder {
		if observableInitializer(p.TypesInfo, scope, initializer.Rhs) {
			return true
		}
	}

	return false
}

// packageInitFunctionCount counts p's `init` functions that have a body, over its non-test files.
func packageInitFunctionCount(p *packages.Package) int {
	count := 0

	for i, file := range p.Syntax {
		if i < len(p.CompiledGoFiles) && strings.HasSuffix(p.CompiledGoFiles[i], "_test.go") {
			continue
		}

		for _, decl := range file.Decls {
			if funcDecl, isFunc := decl.(*ast.FuncDecl); isFunc && funcDecl.Recv == nil && funcDecl.Name != nil &&
				funcDecl.Name.Name == "init" && funcDecl.Body != nil {
				count++
			}
		}
	}

	return count
}

// packageInitChainLines renders `ᴛᴛinit` into package_init.cs: the imported packages' initialization
// (ᴛᴛinitImports, which go2cs-gen writes from the [GoInitImports] list), then the package's variables
// (its field initializers, then the relocated initializers in Go's InitOrder), then its init functions.
func packageInitChainLines(packageClassName string) []string {
	lines := []string{
		"    // Runs this package's initialization as Go does, once: the packages of the program it imports, in Go's",
		"    // order, then its package-level variables, then its init functions.",
	}

	if len(packageInitChainTargets) > 0 {
		targets := make([]string, 0, len(packageInitChainTargets))

		// Rooted here, not when the list is collected: a package whose import path begins `go/` has the
		// namespace root `go.go`, and globalQualifyForcingTarget can only tell that from the import
		// closure's namespaces, which computeImportAliasRenames records after collectPackageInitChain.
		for _, target := range packageInitChainTargets {
			targets = append(targets, fmt.Sprintf("typeof(%s)", globalQualifyForcingTarget(target)))
		}

		lines = append(lines, fmt.Sprintf("    [GoInitImports(%s)]", strings.Join(targets, ", ")))
	}

	lines = append(lines,
		"    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]",
		fmt.Sprintf("    public static void %s() => global::go.builtin.initPackageOnce(typeof(%s), static () => {", PackageInitChainMethod, packageClassName))

	if len(packageInitChainTargets) > 0 {
		lines = append(lines, fmt.Sprintf("        %sImports();", PackageInitChainMethod))
	}

	lines = append(lines, fmt.Sprintf("        global::go.builtin.initPackageVars(typeof(%s));", packageClassName))

	var relocated strings.Builder
	writeOrderedInitCalls(&relocated)

	for _, line := range strings.Split(strings.TrimRight(relocated.String(), "\r\n"), "\r\n") {
		if line != "" {
			lines = append(lines, line)
		}
	}

	for _, name := range packageInitFunctionNames {
		lines = append(lines, fmt.Sprintf("        %s();", name))
	}

	return append(lines, "    });")
}

// packageInitChainHookLine renders the module initializer package_info.cs carries for `ᴛᴛinit`.
func packageInitChainHookLine() string {
	if packageInitChainMain {
		return fmt.Sprintf("[GoInit] internal static void init%sprogram() => builtin.initProgram(%s);", TempVarMarker+TempVarMarker, PackageInitChainMethod)
	}

	return fmt.Sprintf("[GoInit] internal static void init%spackage() => builtin.initLibrary(%s);", TempVarMarker+TempVarMarker, PackageInitChainMethod)
}

// applyPackageInitChainSection writes the PackageInitializers section of package_info.cs: present,
// holding the one hook line, exactly when the package declares `ᴛᴛinit`, and absent otherwise, so a
// package with nothing to initialize gets no new lines. A merging write (the -tests seed, a
// single-file conversion) keeps the section as it is: it did not convert the whole package, so it
// cannot know.
func applyPackageInitChainSection(packageInfoLines []string, mergeExisting bool) []string {
	openTag := "<" + PackageInitChainSection + ">"
	closeTag := "</" + PackageInitChainSection + ">"
	startLineIndex, endLineIndex := -1, -1

	for i, line := range packageInfoLines {
		if strings.Contains(line, openTag) {
			startLineIndex = i
		} else if strings.Contains(line, closeTag) {
			endLineIndex = i
			break
		}
	}

	if mergeExisting {
		return packageInfoLines
	}

	if startLineIndex >= 0 && endLineIndex > startLineIndex {
		// Rebuilt from this run: the prose comment above the markers goes with them, with the blank line between them
		// and the one before it. The prose is found by its shape, not its text, so a file written by an earlier
		// wording loses its comment too.
		first := startLineIndex

		if first > 0 && strings.TrimSpace(packageInfoLines[first-1]) == "" {
			first--
		}

		for first > 0 && isPackageInitChainProse(packageInfoLines[first-1]) {
			first--
		}

		if first > 0 && strings.TrimSpace(packageInfoLines[first-1]) == "" {
			first--
		}

		packageInfoLines = append(packageInfoLines[:first:first], packageInfoLines[endLineIndex+1:]...)
	}

	if !packageEmitsInitChain {
		return packageInfoLines
	}

	insertIndex := -1
	closeTypeAccess := "</" + TypeAccessibilitySection + ">"

	for i, line := range packageInfoLines {
		if strings.Contains(line, closeTypeAccess) {
			insertIndex = i + 1
			break
		}
	}

	if insertIndex < 0 {
		insertIndex = classBodyInsertIndex(packageInfoLines)
	}

	if insertIndex < 0 {
		return packageInfoLines
	}

	block := append([]string{""}, packageInitChainProseLines()...)
	block = append(block,
		"",
		importInitIndent+"// "+openTag,
		importInitIndent+packageInitChainHookLine(),
		importInitIndent+"// "+closeTag,
	)

	return append(packageInfoLines[:insertIndex:insertIndex], append(block, packageInfoLines[insertIndex:]...)...)
}

// isPackageInitChainProse reports whether line can belong to the section's comment: a comment line that is not
// another section's marker (`// <TypeAccessibility>`).
func isPackageInitChainProse(line string) bool {
	trimmed := strings.TrimSpace(line)
	return strings.HasPrefix(trimmed, "//") && !strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(trimmed, "//")), "<")
}

// packageInitChainProseLines is the section's comment, which persists in every package_info.cs that
// carries the section.
func packageInitChainProseLines() []string {
	if packageInitChainMain {
		return []string{
			importInitIndent + "// Go initializes the packages of a program, then runs main. This program's packages initialize from",
			importInitIndent + "// " + PackageInitChainMethod + " (package_init.cs), which the entry point runs before main, outside every",
			importInitIndent + "// module initializer. Registering it here, first, tells the imported packages that it will.",
		}
	}

	return []string{
		importInitIndent + "// This package initializes from " + PackageInitChainMethod + " (package_init.cs). A program's entry point runs",
		importInitIndent + "// it before main; with no Go main to do that (a library used from C#, a test host), this runs it.",
	}
}

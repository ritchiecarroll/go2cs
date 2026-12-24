// importOperations.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"go/build"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"

	"golang.org/x/mod/modfile"
)

// PackageInfo represents information about a package
type PackageInfo struct {
	IsStdLib bool
	// PublishedStdLib marks a standard-library import that this conversion references as a
	// PUBLISHED go.<pkg> NuGet assembly rather than as converted source (-recurse=nuget). Such a
	// dependency has no package_info.cs on disk to read its exported aliases and GoImplement
	// records from, so those come from the converter's embedded record of the tree those packages
	// are built from (stdlibMetadata.go). The flag is what makes that substitution SOUND: the
	// record describes src/core, which under this mode is exactly what is referenced. That identity
	// holds for a RELEASE-built converter (the published tool, or one built at the release commit),
	// whose record is the tree push-nuget packed; a converter built at a later commit records a newer
	// src/core than the published go.* packages its floating GoStdLibVersion default restores.
	// It is deliberately NOT set for a $(go2csPath) source deployment, whose staged tree may be
	// the baseline core stub instead.
	PublishedStdLib bool
	// NuGetSubstitution marks a third-party import whose module this -recurse=nuget run references as a
	// PUBLISHED package (nugetSubstitution.go): the project reference becomes an exact-pinned
	// PackageReference, and the metadata a package_info.cs would carry comes from the package's
	// self-description, for ImportPath.
	NuGetSubstitution *nugetSubstitution
	ImportPath        string
	PackageName       string
	RootPackageName   string
	SourceDir         string
	TargetDir         string
	ProjectReference  string
	Err               error
}

func getProjectName(importPath string, options Options) (string, string) {
	// isPathUnder, not strings.HasPrefix. The two operands are the SAME directory reached by two
	// routes — options.goRoot as the environment or the operator spelled it, importPath as go/build
	// or the command line spelled it — so a raw byte-prefix test promotes every difference in
	// SPELLING to a difference in MEANING. filepath.Rel (isPathUnder's engine) Cleans both sides, so
	// a forward-slash GOROOT on Windows, a trailing separator, and a doubled one all compare equal;
	// it folds case on Windows, where one directory legitimately has several spellings; and it is
	// boundary-correct, which the prefix test was not (`/usr/lib/go` prefix-matched `/usr/lib/gopher`).
	//
	// The HALF-recognized GOROOT is the expensive failure here, not the unrecognized one. When this
	// test wrongly says no for a package that IS under GOROOT/src, the else branch walks up looking
	// for a module root and finds $GOROOT/src/go.mod — which declares `module std`. Every
	// standard-library package is then named `std/<pkg>`, the whole emission lands in
	// `namespace go.std.*` with a 0 exit code and no warning, and the damage surfaces only in the
	// CONSUMER packages as `CS0117: 'utf8_package' does not contain a definition for …` — pointing
	// away from the cause and reading exactly like a converter regression that dropped public
	// members. Guarded by stdNamespaceGuard_test.go, which is where the spelling variants are
	// enumerated.
	if isPathUnder(importPath, options.goRoot) {
		// Clean the SUBJECT too. pathReplace's literal match still needs one separator spelling on
		// both sides, and a no-match at this step is not benign: the untrimmed absolute path becomes
		// the dotted project name (`C:.Users.…`), so the normalization the test above just did has
		// to reach the trim as well or it only moves the failure one line down.
		//
		// A no-match after that IS tolerable: the guard only proves the path is under GOROOT, not
		// under GOROOT/src, and the untrimmed value still names the package sensibly for the caller.
		importPath, _ = pathReplace(filepath.Clean(importPath), filepath.Join(options.goRoot, "src"), "")
	} else {
		// Check if current folder has go.mod or a command's main.go (hasMainPackageFile)
		if goMod, ok := goModFile(importPath); ok {
			// If we have a go.mod, try to read the module name from it
			if moduleName := readModuleFromGoMod(goMod); moduleName != "" {
				// Append remaining path segments if importPath has subdirectories
				relPath := ""
				if filepath.Base(importPath) != importPath {
					// Get the relative path from the directory containing go.mod to the importPath
					relPath = getRelativePath(importPath, importPath)
					if relPath != "" {
						moduleName = filepath.Join(moduleName, relPath)
					}
				}
				importPath = moduleName
			} else {
				importPath = filepath.Base(importPath)
			}
		} else if hasMainPackageFile(importPath, options) {
			importPath = filepath.Base(importPath)
		} else {
			// Check if current folder has no go files
			if !hasGoFiles(importPath) {
				// If user provided path has no go files, we will assume current path
				// for project name and let parser fail since it is not a valid package
				importPath = filepath.Base(importPath)
			} else {
				// At this point, current folder has go files, but no go.mod or command main.go
				// Keep traversing up the directory tree until we find go.mod or a command main.go
				// or we reach the root directory
				currentPath := importPath
				lastGoFilePath := currentPath // Keep track of the last path with Go files

				// An ancestor directory holding no .go files of its own is a FALLBACK name, never a
				// stop — issue #35. Go modules are full of pure container directories: `internal/`,
				// a service tree's `endpoints/` parent, a proto grouping like `xds/core/`, the
				// `datatransfer/` above an `apiv1/`. Treating the first one as the module boundary
				// truncated the name to the leaf segment alone, so cloud.google.com/go/bigquery's
				// datatransfer/apiv1 and storage/apiv1 both emitted `apiv1.csproj` — and Visual
				// Studio refuses to open a solution containing two projects of the same name,
				// without saying why, so the entire generated .slnx failed to load. That one
				// conversion had 175 such projects across 49 colliding names.
				//
				// The truncation also loses the namespace (the collapse joins its segments with "."
				// before the separator split that builds one), so a truncated `internal/errors`
				// lands on go.errors_package — the converted standard library's own class.
				//
				// Walking up to the module root instead is what the go command itself does to find
				// the main module, and it makes the name the package's import path by construction
				// (module path + relative path), which is what the GOROOT branch above already
				// produces for the standard library. The fallback still applies when there is
				// genuinely no module root anywhere above — a GOPATH-style tree — which is the only
				// case it was ever needed for.
				truncatedFallback := ""

				// The nearest command above the package names it when no module root is found, even after a
				// folder with no Go files below that command set a shorter fallback first: the command stopped the
				// walk before, so its name is the one a tree with no go.mod kept.
				commandFallback := false

				for {
					parentDir := filepath.Dir(currentPath)

					if parentDir == currentPath {
						// Reached the root directory with no module root above it, so there is no
						// import path to recover; the leaf-relative name composed on the way up is
						// the best available.
						if truncatedFallback != "" {
							importPath = truncatedFallback
						} else {
							importPath = filepath.Base(importPath)
						}

						break
					}

					currentPath = parentDir

					if goMod, ok := goModFile(currentPath); ok {
						// Found go.mod, use module name and append relative path
						if moduleName := readModuleFromGoMod(goMod); moduleName != "" {
							// Get relative path from module root to import path
							relPath := getRelativePath(importPath, currentPath)
							if relPath != "" {
								importPath = filepath.Join(moduleName, relPath)
							} else {
								importPath = moduleName
							}
						} else {
							// Fallback if module name can't be read
							importPath = filepath.Base(currentPath) + "." + getRelativePath(importPath, currentPath)
						}

						break
					} else if hasMainPackageFile(currentPath, options) {
						// A command's main.go ABOVE the package is a FALLBACK name too, never a stop, for the
						// reason a directory with no Go files is one (issue #35, below): a module keeps
						// importable packages under its commands' directories (`examples/middleware/
						// httpmiddleware` under client_golang's `examples/middleware` main, `cmd/tool/internal/x`).
						// Stopping here named such a package from the command's directory alone, `middleware.
						// httpmiddleware` in `namespace go`, while every importer spells its import path, `using
						// httpmiddleware = go.github.com.prometheus.client_golang.examples.middleware.
						// httpmiddleware_package;`, a namespace nothing declared (CS0234). The go.mod above, when
						// there is one, names it by its import path like every other package of the module; a
						// command tree with no module root keeps the name this arm produced, whatever fallback a
						// folder with no Go files below it set (`tool/gap/sub` stays `tool.gap.sub`, not `sub`).
						if !commandFallback {
							if relPath := getRelativePath(importPath, currentPath); relPath != "" {
								truncatedFallback = filepath.Base(currentPath) + "." + relPath
							} else {
								truncatedFallback = filepath.Base(currentPath)
							}

							commandFallback = true
						}

						lastGoFilePath = currentPath

						continue
					} else if !hasGoFiles(currentPath) {
						// No Go files in this directory: record the last directory that had them as
						// the fallback name and keep looking for the module root above. Frozen at
						// the FIRST crossing, because directories past it are not part of this
						// package's own chain and must not extend the fallback — so it is exactly
						// the name this arm produced before it stopped being a stop.
						if truncatedFallback == "" {
							if relPath := getRelativePath(importPath, lastGoFilePath); relPath != "" {
								truncatedFallback = filepath.Base(lastGoFilePath) + "." + relPath
							} else {
								truncatedFallback = filepath.Base(lastGoFilePath)
							}
						}

						continue
					}

					// Reached only when the directory HAS Go files (the arm above continues past the
					// ones that do not), so no second probe is needed to decide.
					lastGoFilePath = currentPath
				}
			}
		}
	}

	parts := projectNameParts(importPath)
	projectName := strings.Join(parts, ".")
	namespace := RootNamespace

	if len(parts) > 1 {

		for i := 0; i < len(parts)-1; i++ {
			namespace += "." + getCoreSanitizedIdentifier(joinDigitLeadingParts(parts[i]))
		}
	}

	return projectName, namespace
}

// go2csModulePrefix is this repository's own module-path convention. The behavioral corpus and the
// package-test fixtures declare `module go2cs/<Name>`, and that leading segment is a REPOSITORY
// marker rather than a namespace segment: `module go2cs/<Name>` and a bare `module <Name>` have
// always emitted the same `namespace go;` + `<Name>_package`, which is the only reason the two
// spellings can coexist in one tree.
const go2csModulePrefix = "go2cs/"

// trimGo2CSModulePrefix elides that marker from an import path on its way to a namespace or a
// project name.
//
// It is ONE function because the elision has to happen on BOTH sides of a reference. It lived inline
// in getProjectName — the DECLARATION side, which decides the emitted `namespace`, the project name,
// and the <ProjectReference> file name derived from it — while convertImportPathToNamespace, the
// IMPORT side, which decides a `using <alias> = …` target, a bare `using <namespace>;` and a forcing
// hook's `typeof`, kept the marker as a namespace segment. Any reference to a `go2cs/…` path
// therefore named a namespace the declaration never emits, and a package could not be imported at
// all: `module go2cs/convertedtestharness` declares `go.convertedtestharness_package` while its own
// external test variant imported `go2cs.convertedtestharness_package` — CS0234 ×2, which is what
// left the end-to-end `-tests` fixture unbuildable from the day it was written.
//
// The DECLARATION side is the one made canonical, for three reasons.
//
//   - The committed corpus already rests on it. 618 behavioral modules are `go2cs/<Name>` and emit
//     `namespace go;`; keeping the marker instead would rename every one of them, their project
//     files and their solution entries, and buy nothing.
//   - The 46 BARE modules exist only to dodge this asymmetry. A behavioral test holding a nested
//     sub-package is the measured case: under `module IoLike` the parent imports `IoLike/FsLike`,
//     which has no marker to disagree about, while the same tree under `module go2cs/IoLike`
//     declares `go.IoLike.FsLike_package` and imports `go2cs.IoLike.FsLike_package`. Agreeing here
//     retires that constraint instead of entrenching it; no existing module is respelled.
//   - Nothing outside this repository can hold such a path. A fetchable module path's first element
//     must contain a dot, because it is a host name; `go2cs` has none, so the marker is repo-private
//     by construction and eliding it cannot swallow a real dependency's first segment.
//
// What that retired, and what it did not. The NAMESPACE asymmetry above is retired on both sides.
// The PROJECT FILE name was not, until projectNameParts: getImportPackageInfo's build.Import arm named
// a reference from the untrimmed path, on the belief that its path is always GOROOT/src- or
// GOPATH-relative and so directory-recovered. It is not: run from INSIDE a module, go/build resolves
// a same-module import through the go command, and the path it answers with is the go.mod-declared
// one. So `module go2cs/X` importing `go2cs/X/lib` referenced lib/go2cs.X.lib.csproj from inside the
// package directory (the behavioral runner's working directory) and lib/X.lib.csproj from anywhere
// else, while lib itself always emits X.lib.csproj. No committed row had the shape -- every go2cs/
// row with a sub-package gives it its own go.mod and a replace, and every same-module one is bare --
// so the 46 bare modules are no longer needed for either reason, and none is respelled.
//
// The marker is still NOT elided from a package's recorded Go IMPORT PATH (PackageInfo.ImportPath,
// GoPackage's ImportPath): that is the package's Go identity, not a C# name.
func trimGo2CSModulePrefix(importPath string) string {
	return strings.TrimPrefix(importPath, go2csModulePrefix)
}

// projectNameParts is THE derivation of a package's C# naming parts from its import path: separators
// normalized, the go2cs/ marker elided, one part per path element. getProjectName (the DECLARATION
// side, which names the emitted project) and getImportPackageInfo (a REFERENCE side) both name through
// it, so a reference to a package names the project that package emits, whichever route resolved it.
func projectNameParts(importPath string) []string {
	importPath = strings.ReplaceAll(importPath, "\\", "/")
	importPath = strings.TrimPrefix(importPath, "/")
	importPath = trimGo2CSModulePrefix(importPath)

	return strings.Split(importPath, "/")
}

// maxRelativeProjectPath bounds, by construction, the length of a generated project's path RELATIVE
// to the conversion output root — `<tree-root>/<import-path>/<name>.csproj`. Absolute paths are what
// Windows measures, so the budget leaves room for the user's own output root: 200 characters here
// means any root up to 59 characters keeps every emitted project under Windows' 260-character MAX_PATH.
//
// The limit is real and it is NOT liftable — issue #35, second wall. Visual Studio's project loader
// refuses a .csproj whose path exceeds MAX_PATH *even on a machine with LongPathsEnabled=1* (measured:
// a 259-character project loads and builds; a 265-character one fails with "The project file could not
// be loaded. Could not find a part of the path", naming a file that is demonstrably there and that
// `dotnet build` reads without complaint). So the registry key is not an answer, and neither is
// flattening the tree: `pkg/<import-path>/<dotted>.csproj` and `pkg/<dotted>/<dotted>.csproj` measure
// IDENTICALLY, because a separator costs exactly what a dot costs. The reporter's real conversion put
// its deepest project at 242 characters before the output root.
//
// The import path is spelled TWICE on disk — once by the directory, which mirrors it, and once by this
// file name — and only the second spelling is redundant: the directory already says which package this
// is. It cannot simply be dropped, though. Visual Studio derives a project's NAME from its file name
// and refuses a solution holding two of the same name (issue #35's FIRST wall, fixed in 9c970b258 by
// recovering the full import path), and .slnx has no display-name override to separate the two
// (measured: a `DisplayName` attribute does not help — VS still reports "Project name 'v3' already
// exists in the '/pkg/' solution folder"). The name must stay unique; the only lever left is to make
// it shorter WHILE unique.
const maxRelativeProjectPath = 200

// minProjectFileBaseName floors the budget: an import path deep enough to exhaust the whole allowance
// on its directory alone cannot meet maxRelativeProjectPath however short the file name gets (the
// directory is not negotiable — it is what a Go developer navigates by). Rather than compress the name
// to nothing, stop at a length that still carries a readable head, a readable tail and the hash, and
// let the path run over. Nothing observed comes close: the deepest import path in the reporter's
// 1,725-package conversion is 115 characters, against the ~168 at which this floor starts to bind.
const minProjectFileBaseName = 24

// projectFileBaseName returns the FILE-NAME spelling of a project whose canonical name is projectName
// (the dotted import path getProjectName returns). It is the file name only — the C# namespace, the
// AssemblyName and the NuGet PackageId all keep the full canonical path, because those are identity:
// they must stay globally unique and legible in a stack trace. This is a label.
//
// Names that fit the budget are returned VERBATIM, which is every package in the standard library
// (longest emitted path: 101 characters) and every behavioral-test package (longest: 109) — so this
// function is a no-op for the entire committed corpus. Only a name whose emitted path would exceed
// maxRelativeProjectPath is compressed, to `head~tail.hash8`: a readable head (carrying the module), a
// readable tail (carrying the leaf package), and 8 hex characters of SHA-256 over the FULL name.
//
// Two properties matter more than the length:
//
//   - It is a pure function of the canonical name, so it is SET-INDEPENDENT. The reference side
//     (getRecurseDependencyInfo) derives a dependency's file name from the import path alone, without
//     knowing which other packages are in the conversion. A shortest-unique-SUFFIX scheme would have
//     been shorter still, but under it adding one dependency can rename unrelated projects — the same
//     coupling 9c970b258 removed, one level up.
//   - Uniqueness survives compression, because the hash covers the full name: two import paths that
//     share a head and a tail still differ in the hash.
func projectFileBaseName(projectName string) string {
	// The emitted layout spells the import path twice: as the directory `<tree-root>/<import-path>`
	// and as this file name. The dotted name and the slashed import path are the SAME length (one
	// separator per segment either way), so the directory costs len(projectName) plus the tree root
	// and its separator — `core/` at 5 is the longest of core, pkg and src, and taking the longest
	// keeps the bound conservative for all three.
	const treeRootCost = len("core") + 1
	const extensionCost = len(".csproj")

	budget := maxRelativeProjectPath - treeRootCost - len(projectName) - 1 - extensionCost

	if len(projectName) <= budget {
		return projectName
	}

	if budget < minProjectFileBaseName {
		budget = minProjectFileBaseName
	}

	sum := sha256.Sum256([]byte(projectName))
	hash := hex.EncodeToString(sum[:])[:8]

	// `head~tail.hash8`: the tilde marks the elision (a hyphen would not — module paths like
	// `go-control-plane` already contain hyphens), and the hash is set off by a dot so the whole name
	// still reads as dotted segments.
	visible := budget - len(hash) - 2
	head := visible * 2 / 3
	tail := visible - head

	return projectName[:head] + "~" + projectName[len(projectName)-tail:] + "." + hash
}

// readModuleFromGoMod reads the module path from a go.mod file.
//
// The module path is a go.mod TOKEN, and a token may be written as a quoted string — gopkg.in/yaml.v3
// declares itself `module "gopkg.in/yaml.v3"`, and the gopkg.in family generally does. A raw read of
// the line's remainder carries those quotes into the module path, hence into the project name, hence
// into the csproj FILENAME, which Windows rejects outright: issue #33's
// `"gopkg.in.yaml.v3".csproj` … "The filename, directory name, or volume label syntax is incorrect."
// The quotes are syntax, never part of the path, so the fix is to read the token rather than the line.
// modfile.ModulePath is the tolerant reader cmd/go itself uses for exactly this job: it drops `//`
// comments, requires `module` to begin the line, and unquotes both the interpreted and raw forms.
func readModuleFromGoMod(goModPath string) string {
	data, err := os.ReadFile(goModPath)

	if err != nil {
		return ""
	}

	return modfile.ModulePath(data)
}

// getRelativePath returns the relative path from basePath to targetPath
func getRelativePath(targetPath, basePath string) string {
	rel, err := filepath.Rel(basePath, targetPath)

	if err != nil {
		return ""
	}

	// If the paths are the same, return empty string
	if rel == "." {
		return ""
	}

	return rel
}

// hasMainPackageFile reports whether dirPath holds a main.go that the conversion's build selects and whose
// package clause is `package main`. Only a command's main.go marks a project root. A library package may
// also name a file main.go (gnostic-models' compiler package does), and treating that one as a root named
// the project after the leaf directory alone, so its namespace lost the module path and no importer could
// resolve it. A `package main` file the build does not select is no command either: a generator script
// tagged `//go:build ignore` beside a library's own files. The constraints are read with the context the
// conversion selects files with (asmBuildContext: target platform, -tags, the loader's release tags).
func hasMainPackageFile(dirPath string, options Options) bool {
	platform := options.targetPlatform

	if platform == "" {
		platform = build.Default.GOOS + "/" + build.Default.GOARCH
	}

	context := asmBuildContext(dirPath, platform, options.buildTags)

	if included, err := context.MatchFile(dirPath, "main.go"); err != nil || !included {
		return false
	}

	file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dirPath, "main.go"), nil, parser.PackageClauseOnly)

	return err == nil && file.Name.Name == "main"
}

// hasGoFiles checks if the specified directory contains any .go files
func hasGoFiles(dirPath string) bool {
	// Pattern to match .go files in the specified directory
	pattern := filepath.Join(dirPath, "*.go")

	// Find all files matching the pattern
	matches, err := filepath.Glob(pattern)

	if err != nil {
		return false
	}

	// If we found at least one match, return true
	return len(matches) > 0
}

// importContext is go/build's default context with Dir set to the directory of the package being converted, so an
// import resolves as it does from inside that package's module, wherever the converter was started.
//
// For a module import go/build runs `go list` in its context's Dir, or in the process's working directory when Dir is
// empty, and that directory decides the main module; Import's srcDir does not (it only turns modules off inside
// GOROOT/src and anchors vendor lookups). With Dir empty, the converter's output depended on where it was started:
// run from inside the importing module a sub-package import resolved here, run from anywhere else it failed and fell
// through to getLocalModulePackageInfo, and the two did not always agree (ForeignCarrierVersionedPath, whose
// sub-package sits in the directory inf.v0, lost its carrier adapter and GoImplement record from src/go2cs). Before
// any package is loaded packageSourceDir is empty and Dir stays empty, as before.
func importContext() *build.Context {
	context := build.Default
	context.Dir = packageSourceDir

	return &context
}

// getImportPackageInfo returns information about whether the packages are from the standard
// library and their physical directories.
//
// A stdlib import's exported-type-alias metadata (package_info.cs) is loaded from the SAME tree its
// converted assembly is compiled from, which since 2026-08-01 needs no mapping at all: the converted
// standard library lives at $(go2csPath)core\<pkg>, the one place every resolver here already points.
// (Until then a -tests conversion compiled against a separate converted stdlib tree while the alias
// load looked at the baseline core stub — which for most packages had no package_info.cs — so the
// alias map came back empty and a cross-package reference to a collision-renamed stdlib type rendered
// the raw, undefined name `runtime.Error` (CS0426) instead of `runtimeꓸError` =>
// `runtime_package.ΔError`. One tree, one path, and the whole remap is gone.)
func getImportPackageInfo(importPaths []string, options Options) map[string]PackageInfo {
	result := make(map[string]PackageInfo, len(importPaths))

	for _, importPath := range importPaths {
		// Under -recurse, resolve APP (main-module) and THIRD-PARTY dependency references via the
		// module-aware go/packages metadata, routing them to the parallel recurse-output src\ and
		// pkg\ trees (version-free). Stdlib falls through to the standard resolver below,
		// which emits $(go2csPath)core references.
		if options.recurse {
			if info, ok := getRecurseDependencyInfo(importPath, options); ok {
				result[importPath] = info
				continue
			}
		}

		pkg, err := importContext().Import(importPath, "", build.FindOnly)

		// go/build (GOPATH-based) cannot resolve a LOCAL/USER module reached via a `replace`
		// directive or otherwise outside GOPATH/GOROOT. Fall back to the module-aware go/packages
		// dir captured at load time, treating its converted output as in-place (co-located with the
		// Go source) — the common layout when converting a whole module tree.
		if err != nil {
			if info, ok := getLocalModulePackageInfo(importPath, options); ok {
				result[importPath] = info
			} else {
				result[importPath] = PackageInfo{Err: err}
			}
			continue
		}

		// Standard library packages are located in GOROOT
		isStdLib := pkg.Goroot && !build.IsLocalImport(importPath)

		// A module-cache dependency takes the loader's mapping: a version-free $(go2csPath)pkg/<import-path>,
		// where ModuleConverter writes it. go/build resolves one from inside the importing module (importContext),
		// and the GOPATH/pkg rewrite below would keep the cache's <module>@<version> segment, or emit a relative
		// path into the read-only cache when GOMODCACHE sits outside GOPATH. Stdlib goes first: a
		// GOTOOLCHAIN-installed toolchain lives in the module cache too.
		if !isStdLib && isPathUnder(pkg.Dir, goModCacheDir()) {
			if info, ok := getLocalModulePackageInfo(importPath, options); ok {
				result[importPath] = info
				continue
			}
		}

		sourceDir := pkg.Dir
		var targetDir string

		// The package's identity for naming purposes: its ON-DISK path, which for a GOROOT-vendored
		// package is the `vendor/`-prefixed one and for everything else is the import path itself
		// (resolved below, once the stdlib branch has produced the directory to read it from).
		canonicalImportPath := importPath

		if isStdLib {
			goRootSrc := filepath.Join(options.goRoot, "src")

			var rewritten bool
			targetDir, rewritten = pathReplace(sourceDir, goRootSrc, go2csCoreRoot)

			if !rewritten {
				warnGoRootPathReplace(sourceDir, goRootSrc)
			}

			if canonical, ok := stdLibImportPathFromTargetDir(targetDir); ok {
				canonicalImportPath = canonical
			}
		} else {
			// A no-match here is ROUTINE — a non-stdlib package resolved by go/build commonly sits
			// under GOPATH/src or a local module rather than GOPATH/pkg, and keeping the source dir
			// is the in-place convention for those. Nothing to warn about.
			targetDir, _ = pathReplace(sourceDir, filepath.Join(options.goPath, "pkg"), "$(go2csPath)pkg")
		}

		importPathParts := strings.Split(canonicalImportPath, "/")
		packageName := strings.Join(projectNameParts(canonicalImportPath), ".")
		projectReference := emittedProjectReference(targetDir, projectFileBaseName(packageName)+".csproj")

		// The Go package NAME qualifies references in code and keys the package's imported aliases; the path's
		// last segment is only a guess at it (build.FindOnly reads no source). modernc.org/sqlite/lib declares
		// `package sqlite3`, so a `lib` key published `libꓸTdb` while the references asked for `sqlite3ꓸTdb`
		// (CS0426, sqlite-cs S19). The loaded package's own name decides when the loader saw it.
		rootPackageName := rootPackageNameFromPathParts(importPathParts)

		if meta, ok := importPackageDirs[importPath]; ok && meta.Name != "" {
			rootPackageName = meta.Name
		}

		targetDir = strings.ReplaceAll(targetDir, "$(go2csPath)", options.go2csPath+string(os.PathSeparator))

		result[importPath] = PackageInfo{
			IsStdLib: isStdLib,
			// Mirrors the emitNuGet gate in writeProjectFile: -recurse=nuget turns stdlib imports
			// into go.<pkg> PackageReferences, EXCEPT during the stdlib self-conversion, whose
			// packages must reference each other as source to build the assemblies being published.
			PublishedStdLib: isStdLib && options.nugetRefs && !options.convertStdLib,
			// The on-disk path names the package's class, which withoutForeignStructRecords needs to tell
			// the package's own records from the local adapters it records for foreign structs.
			ImportPath:       canonicalImportPath,
			PackageName:      packageName,
			RootPackageName:  rootPackageName,
			SourceDir:        sourceDir,
			TargetDir:        targetDir,
			ProjectReference: projectReference,
		}
	}

	return result
}

// rootPackageNameFromPathParts derives the Go package NAME from a path-resolved import's
// segments. Normally the last segment, but a major-version tail (/vN) is a version marker,
// not the package — math/rand/v2 is `package rand`, named for the PARENT segment.
// RootPackageName is the code-facing qualifier (imported-alias keys, foreign-implement
// record keys keyed by the name cast sites use), so it must carry the package name;
// PackageName keeps the full path form (it names the referenced .csproj, which IS
// math.rand.v2.csproj).
func rootPackageNameFromPathParts(pathParts []string) string {
	last := pathParts[len(pathParts)-1]

	if len(pathParts) > 1 && majorVersionSegmentRegex.MatchString(last) {
		return pathParts[len(pathParts)-2]
	}

	return last
}

// getLocalModulePackageInfo resolves cross-package reference info for a LOCAL/USER module import that
// go/build could not find, using the module-aware go/packages dir captured in importPackageDirs. The
// converted output is treated as in-place (co-located with the Go source). The returned
// ProjectReference is an ABSOLUTE path to the imported package's generated .csproj; writeProjectFile
// rewrites it relative to the referencing project. RootPackageName/PackageName are the Go package name
// (the identifier used to qualify references in code, and — for a single-segment module — the C# class
// base `<name>_package`). Returns ok=false when the import is unknown to the loaded graph.
func getLocalModulePackageInfo(importPath string, options Options) (PackageInfo, bool) {
	meta, ok := importPackageDirs[importPath]

	if !ok || meta.Dir == "" {
		return PackageInfo{}, false
	}

	// Defense in depth: build.Import is pinned to the resolved GOROOT (see main), but if it still
	// fails for a STDLIB package, the dir is under GOROOT/src — apply the stdlib `$(go2csPath)core`
	// mapping rather than emitting a machine-specific absolute reference as if it were a user module.
	goRootSrc := filepath.Join(options.goRoot, "src")

	if isPathUnder(meta.Dir, goRootSrc) {
		targetDir, rewritten := pathReplace(meta.Dir, goRootSrc, go2csCoreRoot)

		if !rewritten {
			warnGoRootPathReplace(meta.Dir, goRootSrc)
		}

		// The ON-DISK spelling names the package (see stdLibImportPathFromTargetDir). This is the
		// branch a GOROOT-VENDORED import reaches: go/build cannot resolve `golang.org/x/crypto/…`
		// with no source dir to vendor-resolve against, so it falls through to the module-aware
		// loader's dir — which IS the vendored one — while the import path stays as written.
		canonicalImportPath := importPath

		if canonical, ok := stdLibImportPathFromTargetDir(targetDir); ok {
			canonicalImportPath = canonical
		}

		importPathParts := strings.Split(canonicalImportPath, "/")
		packageName := strings.Join(importPathParts, ".")
		projectReference := emittedProjectReference(targetDir, projectFileBaseName(packageName)+".csproj")

		return PackageInfo{
			IsStdLib:         true,
			ImportPath:       canonicalImportPath,
			PackageName:      packageName,
			RootPackageName:  rootPackageNameFromPathParts(importPathParts),
			SourceDir:        meta.Dir,
			TargetDir:        strings.ReplaceAll(targetDir, "$(go2csPath)", options.go2csPath+string(os.PathSeparator)),
			ProjectReference: projectReference,
		}, true
	}

	// A read-only, versioned module-cache dependency (GOMODCACHE/<module>@<version>/...): its
	// converted output goes to a WRITABLE $(go2csPath)pkg\<import-path> location, referenced there via
	// the $(go2csPath) property (like the stdlib $(go2csPath)core refs — NOT rewritten relative, so it
	// resolves against the deploy root). The @version segment is stripped by deriving the path from the
	// version-free IMPORT PATH rather than from meta.Dir. ModuleConverter writes the package's output
	// to the matching $(go2csPath)pkg\<import-path> directory, so reference and output stay in agreement.
	// The cache is goModCacheDir(), not $GOPATH/pkg/mod: GOMODCACHE may point anywhere, and a cache
	// outside GOPATH was taken for a LOCAL module -- in-place output, a relative reference.
	if isPathUnder(meta.Dir, goModCacheDir()) {
		libProjectName, namespace := getProjectName(meta.Dir, options)
		namespace = namespaceWithDirectorySegment(namespace, importPath, meta.Name)
		targetDir := "$(go2csPath)pkg/" + importPath
		projectReference := emittedProjectReference(targetDir, projectFileBaseName(libProjectName)+".csproj")

		return PackageInfo{
			IsStdLib:         false,
			PackageName:      packageQualifiedName(namespace, meta.Name),
			RootPackageName:  meta.Name,
			SourceDir:        meta.Dir,
			TargetDir:        strings.ReplaceAll(targetDir, "$(go2csPath)", options.go2csPath+string(os.PathSeparator)),
			ProjectReference: projectReference,
		}, true
	}

	// A genuine LOCAL/USER module (a co-located `replace`): its converted output is in-place
	// (co-located with its Go source), and it generates `<projectName>.csproj` in its own directory.
	// The absolute ProjectReference is rewritten relative to the referencing project by writeProjectFile.
	libProjectName, namespace := getProjectName(meta.Dir, options)
	namespace = namespaceWithDirectorySegment(namespace, importPath, meta.Name)
	projectReference := filepath.Join(meta.Dir, projectFileBaseName(libProjectName)+".csproj")

	return PackageInfo{
		IsStdLib:         false,
		PackageName:      packageQualifiedName(namespace, meta.Name),
		RootPackageName:  meta.Name,
		SourceDir:        meta.Dir,
		TargetDir:        meta.Dir,
		ProjectReference: projectReference,
	}, true
}

// isMainModulePackage reports whether importPath belongs to the app (main) module identified by
// mainModulePath — the module path itself or any sub-package of it. Used under -recurse to route
// the app's own packages to the src\ tree while dependencies go to pkg\.
func isMainModulePackage(importPath, mainModulePath string) bool {
	return mainModulePath != "" &&
		(importPath == mainModulePath || strings.HasPrefix(importPath, mainModulePath+"/"))
}

// getRecurseDependencyInfo resolves cross-package reference info for an APP (main-module) or
// THIRD-PARTY import under -recurse, from the module-aware go/packages metadata captured in
// importPackageDirs. App packages live under <recurse-output>\src\<import-path>; dependencies live
// under <recurse-output>\pkg\<import-path> — both version-free (the path is derived from the
// version-free import path, not the possibly-@versioned module-cache source dir). The absolute
// generated-project path is returned so writeProjectFile rewrites it relative to the importing
// project. That keeps the converted graph portable and leaves $(go2csPath) dedicated to the
// separately-selectable stdlib/runtime root.
// Returns ok=false for the standard library (resolved by the default path as $(go2csPath)core refs)
// and for imports unknown to the loaded graph.
func getRecurseDependencyInfo(importPath string, options Options) (PackageInfo, bool) {
	meta, ok := importPackageDirs[importPath]

	if !ok || meta.Dir == "" {
		return PackageInfo{}, false
	}

	// Standard library is resolved by the default (build.Import) path as $(go2csPath)core refs.
	if isPathUnder(meta.Dir, filepath.Join(options.goRoot, "src")) {
		return PackageInfo{}, false
	}

	root := "pkg"

	if isMainModulePackage(importPath, options.mainModulePath) {
		root = "src"
	}

	outputRoot := options.recurseOutputRoot

	if outputRoot == "" {
		outputRoot = options.go2csPath
	}

	libProjectName, namespace := getProjectName(meta.Dir, options)
	namespace = namespaceWithDirectorySegment(namespace, importPath, meta.Name)
	targetDir := filepath.Join(outputRoot, root, filepath.FromSlash(importPath))
	projectReference := filepath.Join(targetDir, projectFileBaseName(libProjectName)+".csproj")

	info := PackageInfo{
		IsStdLib:         false,
		ImportPath:       importPath,
		PackageName:      packageQualifiedName(namespace, meta.Name),
		RootPackageName:  meta.Name,
		SourceDir:        meta.Dir,
		TargetDir:        targetDir,
		ProjectReference: projectReference,
	}

	// A module this run references as a published package (-recurse=nuget, nugetSubstitution.go) has no
	// converted output in the root: its reference is the package, and writeProjectFile emits it as one.
	if substitution := nugetSubstitutionFor(importPath); substitution != nil && options.nugetRefs && root == "pkg" {
		info.NuGetSubstitution = substitution
		info.TargetDir = ""
		info.ProjectReference = "nuget:" + substitution.nugetID
	}

	return info, true
}

// packageQualifiedName returns the dotted name N for which go.<N>_package is the imported package's
// converted class: the namespace getProjectName produced (minus the `go.` root) joined with the Go
// package name. For a single-segment module (namespace == the root `go`) it is just the package name.
// An imported type alias must qualify against this — the bare package name targets a nonexistent
// top-level go.<name>_package for any multi-segment import path (CS0234, e.g. github.com/google/uuid's
// `uuid` -> go.uuid_package instead of go.github.com.google.uuid_package). Using the Go package name
// (meta.Name) as the last segment — not the import-path segment — keeps it correct when they differ
// (github.com/mattn/go-isatty is `package isatty` -> go.github.com.mattn.isatty_package).
func packageQualifiedName(namespace, packageName string) string {
	nsPrefix := strings.TrimPrefix(namespace, RootNamespace+".")

	if nsPrefix == namespace {
		return packageName
	}

	return nsPrefix + "." + packageName
}

// go2csCoreRoot is the emitted root of the ONE converted standard library — the prefix every stdlib
// reference is rewritten to, and the prefix stdLibImportPathFromTargetDir reads back off.
const go2csCoreRoot = "$(go2csPath)core"

// stdLibImportPathFromTargetDir recovers a standard-library package's canonical, ON-DISK import path
// from the $(go2csPath)core-rooted directory its reference already resolved to. Returns ok=false when
// the directory is not core-rooted (the GOROOT rewrite found no match — warnGoRootPathReplace's case),
// leaving the caller on the import path as written.
//
// The two spellings differ for exactly one class: a GOROOT-VENDORED package. `crypto/ecdh` imports
// `golang.org/x/crypto/chacha20`, but that package exists on disk — and therefore as a converted
// project — only at `vendor/golang.org/x/crypto/chacha20`. The DIRECTORY was always right (it is
// rewritten from the resolved source dir), while the project FILE NAME was composed from the import
// path as written, so the reference named a real directory and a file in it that exists nowhere:
// `…/vendor/golang.org/x/crypto/chacha20/golang.org.x.crypto.chacha20.csproj` against the real
// `vendor.golang.org.x.crypto.chacha20.csproj`.
//
// A missing <ProjectReference> sounds fatal and is not — MSBuild degrades it to warning MSB9008 and
// builds on (measured: the pre-fix crypto.ecdh.tests.csproj builds, 0 errors, and the correct sibling
// reference supplied the assembly anyway). The cost was downstream: the stale name was harvested into
// go2cs-stdlib.slnx as a phantom 308th project by the multi-platform merge's solution recovery
// (fixed on the solution side by TestCollectConvertedProjectsIgnoresTestProjectReferences).
//
// Deriving the name from the directory is what makes the two sides structurally agree rather than
// coincidentally: getProjectName — the PRODUCER, which names the .csproj the vendored package
// actually emits — has always derived it from that same GOROOT/src-relative directory. Anything that
// resolves the directory correctly now names the file correctly by construction.
//
// PackageName is not only the file name, so the correction reaches further: it keys the embedded
// standard-library metadata (stdlibMetadata.go records the vendored spelling,
// `##vendor.golang.org.x.crypto.chacha20`, so the unvendored lookup MISSED), and it composes the
// imported-alias class path (`go.vendor.golang.org.x.crypto.chacha20_package` — the unvendored
// `go.golang.org…_package` names a class that exists nowhere, the CS0234 family
// resolveGorootVendoredPath was added to prevent on the namespace side).
func stdLibImportPathFromTargetDir(targetDir string) (string, bool) {
	rest, found := strings.CutPrefix(normalizeEmittedPath(targetDir), go2csCoreRoot)

	// The separator is required, not merely trimmed: `core` must match the whole path SEGMENT, or a
	// sibling root that merely starts with it would be read as the core tree plus a truncated import
	// path. `$(go2csPath)core` itself (the root, no package) is likewise not a package path.
	if !found || !strings.HasPrefix(rest, "/") {
		return "", false
	}

	if rest = rest[1:]; rest == "" {
		return "", false
	}

	return rest, true
}

// emittedProjectReference joins a reference DIRECTORY (an $(go2csPath)-rooted or absolute path) and a
// .csproj file name into the exact string that lands in a <ProjectReference Include="…">.
//
// It emits FORWARD slashes on every host, because the emitted corpus must be one corpus: MSBuild
// accepts `/` in every path context on Windows too (FileUtilities.MaybeAdjustFilePath normalizes the
// other direction on Unix, which is why the historical `\` form still *builds* there), so `/` is the
// single form that is correct everywhere — no per-host emission, no second corpus shape to diff.
//
// The hand-rolled predecessor here was `filepath.Join(strings.ReplaceAll(dir, "/", "\\"), "\\"+name)`.
// On Windows filepath.Clean folded the injected separators back into a well-formed `\` path; on Unix
// filepath.Join treats `\` as an ordinary filename character, so it produced the malformed
// `$(go2csPath)core\fmt/\fmt.csproj` — F5 in docs/PLAN-linux-operation.md. path.Join (slash-only,
// host-independent) over a ToSlash'd directory has neither behavior.
func emittedProjectReference(dir string, csprojFileName string) string {
	return path.Join(filepath.ToSlash(dir), csprojFileName)
}

// normalizeEmittedPath rewrites a path READ BACK OUT of an MSBuild file to forward slashes on ANY
// host, so the readers of an emitted <ProjectReference> are separator-agnostic in both directions.
//
// filepath.ToSlash cannot do this job: it replaces the HOST's separator, so on Linux and macOS it is
// the identity and a `\`-spelled reference passes through unchanged — which is why, before this,
// parseCoreProjectRefs returned `core\golib\golib.csproj` on Linux and isSelfProjectReference's
// filepath.Base saw one long filename. Emission is forward-slash since F5, but a reference can still
// arrive backslashed from a corpus converted by an older binary, a deployed tree, or a hand-authored
// project — and reading those must not depend on which OS is doing the reading.
func normalizeEmittedPath(reference string) string {
	return strings.ReplaceAll(reference, "\\", "/")
}

// isPathUnder reports whether path is the directory dir or nested within it (case-insensitive on
// Windows), used to recognize a stdlib package by its location under GOROOT/src.
func isPathUnder(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return false
	}

	return rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}

// pathReplace rewrites occurrences of the `search` path inside `subject` to `replace` — the mapping
// that turns a GOROOT/GOPATH source directory into the emitted $(go2csPath)core / $(go2csPath)pkg
// reference. It reports whether a replacement actually happened.
//
// The bool matters because a NO-MATCH is silent and consequential: the caller keeps the untouched
// absolute source path and emits it as a <ProjectReference>, producing a machine-specific reference
// to a .csproj under GOROOT that does not exist. On Windows the match is case-insensitive so the
// realistic failure is none; on Linux and macOS the exposure is a toolchain reached through a
// SYMLINK, where options.goRoot and the directory go/build reports differ by spelling alone
// (/usr/lib/go vs /usr/lib/go-1.23, $HOME/sdk/go1.23.1 vs a GOROOT env pointing at a symlink).
//
// The symlink fallback runs ONLY when the direct replace already failed, which is the whole reason
// it is safe: a run whose direct replace matches — every Windows run today — never reaches it, so
// emitted bytes cannot move. Both sides are resolved, because either one may be the symlinked
// spelling. See F6 in docs/PLAN-linux-operation.md.
func pathReplace(subject string, search string, replace string) (string, bool) {
	if result, ok := pathReplaceExact(subject, search, replace); ok {
		return result, true
	}

	// filepath.EvalSymlinks needs both paths to exist; when either does not, there is nothing to
	// resolve and the no-match stands.
	resolvedSubject, err := filepath.EvalSymlinks(subject)

	if err != nil {
		return subject, false
	}

	resolvedSearch, err := filepath.EvalSymlinks(search)

	if err != nil {
		return subject, false
	}

	return pathReplaceExact(resolvedSubject, resolvedSearch, replace)
}

// pathReplaceExact is pathReplace's literal half: case-insensitive on Windows (where the same
// directory is legitimately spelled several ways), exact elsewhere.
func pathReplaceExact(subject string, search string, replace string) (string, bool) {
	var result string

	if runtime.GOOS == "windows" {
		searchEscaped := regexp.QuoteMeta(search)
		searchRE := regexp.MustCompile("(?i)" + searchEscaped)
		result = searchRE.ReplaceAllString(subject, replace)
	} else {
		result = strings.ReplaceAll(subject, search, replace)
	}

	return result, result != subject
}

// goRootPathReplaceWarned pins the GOROOT-rewrite no-match warning to ONCE per run — a conversion
// resolves dozens of imports and every stdlib one would otherwise repeat the same advice. Follows
// go2csRootWarned's shape (package-level, test-pinnable: a test saves it, resets it, restores it).
// goRootPathReplaceWarnedMu guards it: the per-file escape-analysis workers can reach the warning at once.
var (
	goRootPathReplaceWarned   bool
	goRootPathReplaceWarnedMu sync.Mutex
)

// warnGoRootPathReplace reports a stdlib source directory that could NOT be rewritten to its
// $(go2csPath)core form. Called only where the directory is KNOWN to live under GOROOT/src, so a
// no-match is never the normal case — unlike the import-path and GOPATH call sites, where a
// non-match is routine and silence is correct.
func warnGoRootPathReplace(sourceDir string, goRootSrc string) {
	goRootPathReplaceWarnedMu.Lock()
	warned := goRootPathReplaceWarned
	goRootPathReplaceWarned = true
	goRootPathReplaceWarnedMu.Unlock()

	if warned {
		return
	}

	// %s, not %q: on Windows %q escapes every separator in the paths it is asking the reader to compare.
	showWarning("Standard-library source \"%s\" could not be rewritten relative to \"%s\".\n"+
		"         The emitted <ProjectReference> keeps that absolute path and will not resolve on\n"+
		"         another machine. This is the symlinked-toolchain case: pass -goroot with the same\n"+
		"         spelling `go env GOROOT` reports, or point it at the resolved directory.",
		sourceDir, goRootSrc)
}

func (v *Visitor) loadImportedTypeAliases(projectImport string) {
	packageInfoMap := getImportPackageInfo([]string{projectImport}, v.options)

	for _, info := range packageInfoMap {
		// Load imported type aliases for the target project import, if not already loaded
		loadImportedTypeAliases(info, v.options)
	}
}

// isCSharpBuiltinTypeName reports whether an exported type-alias TARGET is a C# built-in type
// keyword (object from a defined type over the empty interface, or a numeric/bool/string/char
// primitive) rather than a package-local named type. Such a target is imported BARE.
func isCSharpBuiltinTypeName(name string) bool {
	switch name {
	case "object", "string", "bool", "char", "decimal",
		"byte", "sbyte", "short", "ushort", "int", "uint", "long", "ulong",
		"float", "double", "nint", "nuint":
		return true
	}
	return false
}

func loadImportedTypeAliases(info PackageInfo, options Options) {
	// A substituted third-party package (-recurse=nuget, nugetSubstitution.go) is a published assembly with
	// no converted source in this root; its package_info.cs records travel in the package's self-description
	// (go2cs/source-metadata.txt), so read them there -- exactly as a published stdlib package's come from
	// the converter's embedded record below.
	if info.NuGetSubstitution != nil {
		key := "nuget:" + info.NuGetSubstitution.nugetID + ":" + info.ImportPath

		packageLock.Lock()

		if _, ok := parsedPackageInfoFiles[key]; ok {
			packageLock.Unlock()
			return
		}

		parsedPackageInfoFiles.Add(key)
		packageLock.Unlock()

		if lines, ok := info.NuGetSubstitution.metadataLines(info.ImportPath, options.targetPlatform); ok {
			if results, parseErr := parseExportedTypeAliasLines(lines); parseErr == nil {
				applyExportedTypeAliases(results, info)
				loadPackageImplementLines(lines, info.RootPackageName, info.ImportPath)
				loadImportedDynamicTypeLiftLines(lines, info.SourceDir)
				return
			}
		}

		applyExportedTypeAliases(foreignDerivedTypeAliases(importedPackageSources[filepath.Clean(info.SourceDir)]), info)
		return
	}

	// A PUBLISHED standard-library dependency (-recurse=nuget: the assembly referenced is the go.<pkg> package built
	// from src/core) is described by the metadata recorded in the converter itself, captured from that same tree, and by
	// nothing on disk: see publishedStdLibRecord for why a package_info.cs under the runtime root must not be read. With
	// the record, a NuGet-referencing conversion resolves foreign aliases and foreign GoImplement records exactly as a
	// source-referencing one does. Without it the converter cannot see that the dependency's OWN assembly already
	// implements an interface on one of its types, and re-declares the pair locally in this package — go2cs-gen then
	// emits a second, duplicate adapter class (syscall.Errno → error, consumed by golang.org/x/sys/windows:
	// CS0102/CS0111/CS8646).
	if info.PublishedStdLib {
		key := "stdlib:" + info.PackageName + "@" + options.targetPlatform

		packageLock.Lock()

		if _, ok := parsedPackageInfoFiles[key]; ok {
			packageLock.Unlock()
			return
		}

		parsedPackageInfoFiles.Add(key)
		packageLock.Unlock()

		if lines, ok := publishedStdLibRecord(info, options); ok {
			if results, parseErr := parseExportedTypeAliasLines(lines); parseErr == nil {
				applyExportedTypeAliases(results, info)
				loadPackageImplementLines(lines, info.RootPackageName, info.ImportPath)
				loadImportedDynamicTypeLiftLines(lines, info.SourceDir)
				return
			}
		}

		applyExportedTypeAliases(foreignDerivedTypeAliases(importedPackageSources[filepath.Clean(info.SourceDir)]), info)
		return
	}

	// Layout L3 routes a package's platform-varying artifacts into per-GOOS folders, and
	// `package_info.cs` is one of them (design §4.3) — so ask for the copy that describes the
	// platform THIS conversion is emitting for. Flat wins when the dependency's metadata is shared,
	// which it is for the overwhelming majority of the corpus; see platformPackageInfoPath for what
	// asking flat unconditionally would silently cost.
	packageInfoFile := platformPackageInfoPath(info.TargetDir, options.targetPlatform)

	packageLock.Lock()

	// Check if this package info file has already been parsed
	if _, ok := parsedPackageInfoFiles[packageInfoFile]; ok {
		packageLock.Unlock()
		return
	}

	parsedPackageInfoFiles.Add(packageInfoFile)
	packageLock.Unlock()

	// The dependency has not been converted into this output root, so there is no package_info.cs
	// carrying its exported type aliases.
	if _, err := os.Stat(packageInfoFile); os.IsNotExist(err) {
		// Most exported aliases are still knowable — they are a function of the dependency's OWN
		// declarations — so derive and apply those, giving a single-package conversion the same
		// foreign spelling a whole-stdlib run produces: its re-exported type aliases (`os.FileMode`
		// is a using alias to `go.io.fs_package.FileMode`, not a member of `os_package` — CS0426).
		// See foreignTypeAliases.go for the invariant and for what deliberately stays underivable.
		applyExportedTypeAliases(foreignDerivedTypeAliases(importedPackageSources[filepath.Clean(info.SourceDir)]), info)
		return
	}

	// Parse package info file for exported type aliases, these are used
	// as the imported type aliases in the current package
	results, err := parseExportedTypeAliases(packageInfoFile)

	if err == nil {
		applyExportedTypeAliases(results, info)
		loadPackageImplements(packageInfoFile, info.RootPackageName, info.ImportPath)

		if lines, err := readPackageInfoLines(packageInfoFile); err == nil {
			loadImportedDynamicTypeLiftLines(lines, info.SourceDir)
		}
	} else {
		showWarning("Failed to parse exported type aliases from package info file \"%s\": %s", packageInfoFile, err)
	}
}

// publishedStdLibRecord returns the converter's embedded record of a PUBLISHED standard-library dependency's
// package_info.cs, and false for any other dependency or a package the record does not carry. It is the ONE source both
// readers consult (loadImportedTypeAliases and importPackageInfoLines), and they consult it BEFORE any file on disk.
//
// Why the order matters. The record and the go.<pkg> assemblies -recurse=nuget references are one commit's output, so
// the record is the only description the emitted references must agree with. A package_info.cs under the runtime root
// (-go2cspath, GO2CSPATH, else ~/go2cs) describes whatever tree was deployed there, possibly long ago: a box with a
// 2026-07-11 deploy-core staging emitted `reflect_package.ΔKind` and `reflect.ΔInt` from it, names the 1.26.11.1
// assemblies no longer declare (OQ2 dropped those renames), and libc's windows files failed CS0426 ×10 against the
// published packages. Reading the file first made the output a function of an ambient directory, silently and rc 0,
// while a clean machine converted correctly (sqlite-cs, 2026-11-20; 954b184a3d).
func publishedStdLibRecord(info PackageInfo, options Options) ([]string, bool) {
	if !info.PublishedStdLib {
		return nil, false
	}

	return stdLibExportedMetadata(info.PackageName, options.targetPlatform)
}

// applyExportedTypeAliases records one imported package's exported type aliases — parsed from its
// package_info.cs, or derived from its own declarations when that file does not exist — as this
// package's imported type aliases. Shared by both sources so a derived entry is qualified exactly
// like a parsed one. Either kind's `global using` is emitted only if an emitted reference resolves
// through it (see usedImportedTypeAliases).
func applyExportedTypeAliases(results [][2]string, info PackageInfo) {
	if len(results) == 0 {
		return
	}

	rootPackageName := getSanitizedIdentifier(info.RootPackageName)

	// The alias TARGET names the imported package's converted CLASS — `go.<N>_package` where N is
	// info.PackageName with its final segment replaced by the Go package NAME. The two agree except
	// for a major-version path tail, which stays as a namespace segment with the name beneath it
	// (packageKeepsDirectorySegment): math/rand/v2's class path is math.rand.v2.rand (class
	// rand_package), while the path-derived math.rand.v2 targets the nonexistent v2_package
	// (CS0426). A name.vN tail (gopkg.in/yaml.v3, path-formed gopkg.in.yaml.v3) ends in the same
	// vN segment here. A package NAMED for its vN tail (k8s.io/api/autoscaling/v2 is `package v2`)
	// keeps no extra segment (packageKeepsDirectorySegment is false), so its class stays
	// k8s.io.api.autoscaling.v2_package and the tail is replaced, as for any other package; the
	// append is decided by the namespace's own predicate. info.PackageName itself stays path-formed —
	// it also names the referenced .csproj.
	classPath := info.PackageName

	if idx := strings.LastIndex(classPath, "."); idx != -1 && majorVersionSegmentRegex.MatchString(classPath[idx+1:]) &&
		packageKeepsDirectorySegment(classPath[idx+1:], info.RootPackageName) {
		classPath = classPath + "." + info.RootPackageName
	} else if idx != -1 {
		classPath = classPath[:idx+1] + info.RootPackageName
	} else {
		classPath = info.RootPackageName
	}

	packageName := getCoreSanitizedIdentifier(classPath)

	// The namespace this package's OWN types render under, so renderCSFullTypeName can tell its keys
	// from a same-named package's (importedTypeAliasTargetsByNamespace). Empty when the loader does
	// not know the directory; such a key renders as it always has.
	publisherNamespace := ""

	if source := importedPackageSources[filepath.Clean(info.SourceDir)]; source != nil && source.PkgPath != "" {
		publisherNamespace = renderedPackageNamespace(source.PkgPath, source.Name)
	}

	// A collision-renamed type whose renamed form is ITSELF an exported alias produces a TWO-HOP
	// chain in the producer's package_info: encoding/json's `Token` type collides with
	// `(*Decoder).Token()`, so the TYPE is Δ-renamed (`GoTypeAlias("Token", "ΔToken")`), and — Token
	// being `type Token any` (an empty interface) — visitTypeSpec ALSO exports the renamed form's
	// concrete target (`GoTypeAlias("ΔToken", "object")`). A consumer that resolves only the FIRST
	// hop qualifies the intermediate Δ-name as a package member (`go.encoding.json_package.ΔToken`),
	// but ΔToken is an assembly-scoped `global using`, not a namespace member → CS0426 (html/template,
	// internal/coverage/cfile, expvar, internal/fuzz, log/slog, ...). Build a source→target map of
	// THIS package's exported aliases so the chain can be followed to its concrete target (`object`).
	localAliases := make(map[string]string, len(results))

	for _, result := range results {
		localAliases[result[0]] = result[1]
	}

	for _, result := range results {
		// Add the exported type alias to the imported type aliases map
		alias := fmt.Sprintf("%s.%s", rootPackageName, getCoreSanitizedIdentifier(result[0]))

		// Follow a chain of same-package aliases to the concrete target (Token → ΔToken → object).
		// Bounded by the alias count and short-circuited on a self-reference, so a degenerate cycle
		// cannot loop. A target that is NOT itself an exported source (a real Δ-renamed delegate/
		// struct member such as ΔFilter, or an already `go.`-qualified name) leaves it unchanged.
		target := result[1]

		for range results {
			next, ok := localAliases[target]

			if !ok || next == target {
				break
			}

			target = next
		}

		typeName := getCoreSanitizedIdentifier(target)

		if isCSharpBuiltinTypeName(target) || isRootedAliasTarget(target) {
			// A C# BUILT-IN type target (`object` from `type X any`, or a numeric/bool/string
			// primitive) is NOT a package member — import it BARE, never @-escaped or
			// go.<pkg>_package.-qualified. crypto's `type PublicKey any` exports "object"; an
			// importer qualified it to `go.crypto_package.@object`, a nonexistent nested type
			// (CS0426, crypto/md5 + crypto/internal/boring + every crypto importer). A func alias's
			// target is the BCL delegate, already rooted (`System.Func<nint, nint>`, or
			// `global::System.Func<nint, nint>` from a package with a type System of its own), and
			// qualifying it named `go.<pkg>_package.System.Func<…>` in every importer (CS0234, CS7000).
			typeName = target
		} else if golibName, isRooted := strings.CutPrefix(target, RootNamespace+"."); isRooted && golibNamespaceTypes[golibName] {
			// golib's own type, as `type None = struct{}` exports "go.EmptyStruct". The name is reserved, so the
			// sanitizer above wrote `go.ΔEmptyStruct`, the spelling of a Go type with that name (CS0234).
			typeName = target
		} else if strings.HasPrefix(typeName, "const:") {
			typeName = strings.TrimPrefix(typeName, "const:")

			packageLock.Lock()
			constImportedTypeAliases.Add(alias)
			packageLock.Unlock()
		} else if !strings.HasPrefix(typeName, RootNamespace) {
			typeName = fmt.Sprintf("%s.%s%s.%s", RootNamespace, packageName, PackageSuffix, typeName)
		}

		packageLock.Lock()

		sourceDir := filepath.Clean(info.SourceDir)

		// A second same-named dependency publishing this key with a DIFFERENT target makes the
		// key ambiguous: see ambiguousImportedTypeAliases. A CONST key declares no alias and
		// renders through its import qualifier, so it is left as it was.
		if previous, exists := importedTypeAliases[alias]; exists && previous != typeName &&
			importedTypeAliasSourceDirs[alias] != sourceDir && !constImportedTypeAliases.Contains(alias) {
			ambiguousImportedTypeAliases.Add(alias)
			qualifiedImportedTypeAliases.Add(alias)
		}

		importedTypeAliases[alias] = typeName
		importedTypeAliasSourceDirs[alias] = sourceDir
		importedTypeAliasTargetsByDir[sourceDir+"\x00"+alias] = typeName

		if publisherNamespace == "" {
			importedTypeAliasNamespacedKeys[alias] = false
		} else {
			if _, seen := importedTypeAliasNamespacedKeys[alias]; !seen {
				importedTypeAliasNamespacedKeys[alias] = true
			}

			if _, seen := importedTypeAliasTargetsByNamespace[publisherNamespace+"\x00"+alias]; !seen {
				importedTypeAliasPublisherNamespaces[alias] = append(importedTypeAliasPublisherNamespaces[alias], publisherNamespace)
			}

			importedTypeAliasTargetsByNamespace[publisherNamespace+"\x00"+alias] = typeName
		}

		// A `global using` name the SEEDED production metadata already binds to a different target
		// cannot be re-bound here — see qualifiedImportedTypeAliases for the crypto/ecdh shape and
		// for what a marked key renders as instead. MARK ONLY WHAT THE WRITER CAN DECLARE: a CONST
		// key declares no `global using` at all (packageInfoWriter.go skips every one of them, in
		// the `continue` above the qualified check), so it can never be the second declaration of a
		// name — while marking it would make getAliasedTypeName return the BARE member, since
		// isQualified is tested BEFORE isConst there, where the const arm composes
		// `importQualifier(qualifier) + "." + member` and the two other const paths
		// (typeNameResolution.go's `_package`-qualified lookup, convIdent.go's) keep composing
		// theirs. This keeps the invariant structural rather than census-dependent.
		if _, collides := seededAliasNameCollision(alias, typeName); collides && !constImportedTypeAliases.Contains(alias) {
			qualifiedImportedTypeAliases.Add(alias)
		}

		packageLock.Unlock()
	}
}

// typeAliasName renders an importedTypeAliases KEY as the `global using` ALIAS NAME it declares.
// A C# identifier cannot carry a `.`, so each one becomes TypeAliasDot — which is also why two keys
// that differ only in a `.` position would declare ONE name (see qualifiedImportedTypeAliases).
func typeAliasName(alias string) string {
	return strings.ReplaceAll(alias, ".", TypeAliasDot)
}

// seededAliasNameCollision reports whether recording `alias` -> `typeName` would re-bind a
// `global using` name the seeded production metadata already binds to something else, returning that
// production target. Callers hold packageLock; seededGlobalTypeAliases is filled before any variant
// converts and is not written again, so the read needs no lock of its own.
func seededAliasNameCollision(alias, typeName string) (string, bool) {
	if len(seededGlobalTypeAliases) == 0 {
		return "", false
	}

	seeded, exists := seededGlobalTypeAliases[typeAliasName(alias)]

	return seeded, exists && seeded != typeName
}

// parseSeededGlobalTypeAliasLines extracts the `global using <name> = <target>;` declarations from a
// package-info file's <ImportedTypeAliases> section, keyed by alias NAME. Only that section is read:
// a `global using` elsewhere in the file is not an imported type alias, and the FILE-LOCAL `using
// <name> = …;` lines the section also carries (the GoImplicitConv package qualifiers) bind nothing
// at compilation scope and so collide with nothing.
func parseSeededGlobalTypeAliasLines(lines []string) map[string]string {
	aliases := map[string]string{}
	inSection := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.Contains(trimmed, "<ImportedTypeAliases>") {
			inSection = true
			continue
		}

		if strings.Contains(trimmed, "</ImportedTypeAliases>") {
			break
		}

		if !inSection {
			continue
		}

		declaration, isGlobal := strings.CutPrefix(trimmed, "global using ")

		if !isGlobal {
			continue
		}

		name, target, found := strings.Cut(strings.TrimSuffix(declaration, ";"), " = ")

		if !found {
			continue
		}

		aliases[strings.TrimSpace(name)] = strings.TrimSpace(target)
	}

	return aliases
}

// foreignStructRecordPattern captures the STRUCT side of a GoImplement record when it is package-qualified.
var foreignStructRecordPattern = regexp.MustCompile(`^\[assembly: GoImplement<(?:global::)?([^,<>]*_package)\.[^,<>]+(?:<[^,]*>)?, `)

// withoutForeignStructRecords drops every GoImplement record whose STRUCT side is qualified to a package class other
// than the declaring package's own (importPath's), and returns the rest.
//
// Such a record is a LOCAL adapter or partial of the declaring assembly for a FOREIGN struct: crypto/sha256 converts
// crypto/internal/fips140/sha256's *Digest to hash.Hash and records `GoImplement<go.crypto.@internal.fips140.
// sha256_package.Digest, hash_package.Hash>(Pointer = true)`, which go2cs-gen realizes as crypto/sha256's own
// `sha256_DigestжHash`. It proves nothing about the struct's package. The reader keys records by the declaring
// package's NAME and the struct's SIMPLE name (implementRecordKey), and that key assumed a foreign-struct record could
// never match a cast because the names differ; same-named packages (Go 1.24's fips140 split: aes, hmac, sha256,
// sha512) defeat it. Read back, the record claimed fips140/sha256 published `DigestжHash`, and a consumer loading
// both named it there, where nothing declares it (crypto/internal/fips140test at go1.26.9, CS0426 x206).
//
// A record naming the declaring package's OWN type qualified (`global::`-rooted, or rooted to avoid a System
// collision) is kept. An empty importPath keeps every record, as before.
func withoutForeignStructRecords(lines []string, importPath string) []string {
	if importPath == "" {
		return lines
	}

	// Compared without the `go.` root, which a record may or may not carry (`global::go.image_package`,
	// `go.go.ast_package`). The renderer names a multi-segment path's class (`math/rand/v2` -> `go.math.rand.v2.
	// rand_package`) but reads a single-segment one as a type, so that class is spelled directly.
	unrooted := func(class string) string { return strings.TrimPrefix(class, RootNamespace+".") }
	ownClass := importPath + PackageSuffix

	if strings.Contains(importPath, "/") {
		ownClass = unrooted(strings.TrimSuffix(convertToCSFullTypeName(importPath+".T"), ".T"))
	}
	kept := make([]string, 0, len(lines))

	for _, line := range lines {
		if matches := foreignStructRecordPattern.FindStringSubmatch(strings.TrimSpace(line)); matches != nil && unrooted(matches[1]) != ownClass {
			continue
		}

		kept = append(kept, line)
	}

	return kept
}

// loadPackageImplements records a converted package's exported GoImplement pairs from its
// package_info.cs into the imported-implements sets. Split out of loadImportedTypeAliases so
// the -tests path can load the PRODUCTION package's pairs without its alias load
// (visitImportSpec deliberately skips that for the package under test — its types bind
// locally): an EXTERNAL test file's cast of a production type must reference the seeded
// adapter through the aliased qualifier instead of re-recording the pair (B4/B5).
func loadPackageImplements(packageInfoFile string, rootPackageName string, importPath string) {
	lines, err := readPackageInfoLines(packageInfoFile)

	if err != nil {
		return
	}

	loadPackageImplementLines(lines, rootPackageName, importPath)
}

// loadPackageImplementLines is loadPackageImplements over an already-read line set, so the
// embedded standard-library metadata record can seed the same sets as a package_info.cs read
// from disk (see stdlibMetadata.go). importPath is the declaring package's, whose own records
// are the only ones that prove anything about it (withoutForeignStructRecords).
func loadPackageImplementLines(lines []string, rootPackageName string, importPath string) {
	lines = withoutForeignStructRecords(lines, importPath)

	// Record the package's POINTER-sourced GoImplement pairs: their generated adapter
	// classes (TжIface) are public members of the foreign package class, so a cross-package
	// pointer-to-interface conversion here can reference them by qualified name (io/fs's
	// PathErrorжerror consumed by os - CS0029 x38).
	{
		pairs := parseExportedPointerImplementLines(lines)

		// The declaring package's generator names each adapter over THIS record set: where two records compose one
		// name (one struct, two interfaces sharing a simple name), it puts each foreign interface's package into the
		// name. Its importers must spell the same class, and their own records never include the pair, so the
		// collision is read here. k8s.io/client-go/dynamic cast *Unstructured to runtime.Object and metav1.Object,
		// composed UnstructuredжObject, and unstructured had minted Unstructuredжruntime_Object and
		// Unstructuredжv1_Object (CS0426 x7). The lines are already this package's own structs
		// (withoutForeignStructRecords), the same group the generator forms for them.
		colliding := adapterNameCollisionSet(pairs)

		packageLock.Lock()

		for _, pair := range pairs {
			key := implementRecordKey(rootPackageName, pair[0], pair[1], rootPackageName)
			importedPointerImplements.Add(key)
			prefix := ""

			if colliding[adapterGroupKey(pair[0], pair[1])] {
				if prefix = adapterInterfacePackagePrefix(stripAdapterInterfaceTypeArgs(pair[1])); prefix != "" {
					importedPointerAdapterPrefixes[key] = prefix
				}
			}

			noteImportedImplementRecord(key, importPath, pair[1], prefix)

			if implementRecordNamesForeignInterface(pair[1], importPath) {
				importedForeignInterfaceImplementKeys.Add(key)
			}
		}

		packageLock.Unlock()
	}

	// Record the package's OPEN generic pointer pairs (importedOpenPointerImplements), keyed with the interface's
	// type arguments dropped, as the white-box use side composes its key. A CLOSED record of one of the package's own
	// generics stands for the same adapter: go2cs-gen keys a local generic's adapter by its open definition whatever
	// instantiation the record names (parseExportedClosedGenericPointerImplementLines).
	{
		pairs := append(parseExportedOpenPointerImplementLines(lines), parseExportedClosedGenericPointerImplementLines(lines)...)

		packageLock.Lock()

		for _, pair := range pairs {
			key := implementRecordKey(rootPackageName, pair[0], pair[1], rootPackageName)
			importedOpenPointerImplements.Add(key)
			noteImportedImplementRecord(key, importPath, pair[1], "")
		}

		packageLock.Unlock()
	}

	// Record the package's VALUE-form GoImplement pairs (plain or Promoted): the foreign
	// struct's own assembly implements the interface, so a value cast here converts
	// implicitly and needs no local adapter (see the both-foreign value arm in
	// convertToInterfaceType).
	{
		pairs := parseExportedValueImplementLines(lines)

		packageLock.Lock()

		for _, pair := range pairs {
			key := implementRecordKey(rootPackageName, pair[0], pair[1], rootPackageName)
			importedValueImplements.Add(key)
			noteImportedImplementRecord(key, importPath, pair[1], "")

			if implementRecordNamesForeignInterface(pair[1], importPath) {
				importedForeignInterfaceImplementKeys.Add(key)
			}
		}

		packageLock.Unlock()
	}

	// Record the package's published `ref`-receiver primaries (the cross-package lowering
	// contract, refVerdictPublication.go) — read from the same line set, so a NuGet-referenced
	// dependency's embedded metadata seeds them exactly as an on-disk package_info.cs does.
	loadRefPrimaryLines(lines, rootPackageName)

	// And its published sstring twins (sstringTwinOperations.go), whose func values name the
	// canonical delegate rather than the method group.
	loadSStringTwinLines(lines, rootPackageName)
}

// loadImportedDynamicTypeLiftLines records an imported package's GoDynamicTypeLift entries under its
// cleaned source directory (importedDynamicTypeNames), so a value passed to one of its
// anonymous-interface parameters names that lift (importedDynamicInterfaceName). Keyed by directory,
// not import path: a co-located `replace` module's PackageInfo carries no ImportPath.
func loadImportedDynamicTypeLiftLines(lines []string, sourceDir string) {
	lifts, _ := parseDynamicTypeLiftLines(lines)

	if len(lifts) == 0 || sourceDir == "" {
		return
	}

	key := filepath.Clean(sourceDir)

	packageLock.Lock()

	if importedDynamicTypeNames == nil {
		importedDynamicTypeNames = make(map[string]map[string]string)
	}

	names, ok := importedDynamicTypeNames[key]

	if !ok {
		names = make(map[string]string, len(lifts))
		importedDynamicTypeNames[key] = names
	}

	for _, entry := range lifts {
		names[entry[0]] = entry[1]
	}

	if importedPublicLiftNames == nil {
		importedPublicLiftNames = make(map[string]map[string]bool)
	}

	public, ok := importedPublicLiftNames[key]

	if !ok {
		public = make(map[string]bool)
		importedPublicLiftNames[key] = public
	}

	if importedValueCloneLiftNames == nil {
		importedValueCloneLiftNames = make(map[string]map[string]bool)
	}

	valueClone, ok := importedValueCloneLiftNames[key]

	if !ok {
		valueClone = make(map[string]bool)
		importedValueCloneLiftNames[key] = valueClone
	}

	for _, line := range lines {
		if match := publicLiftRecordPattern.FindStringSubmatch(line); match != nil {
			public[match[1]] = true

			if strings.Contains(line, "GoValueClone(") {
				valueClone[match[1]] = true
			}
		}
	}

	packageLock.Unlock()
}

// publicLiftRecordPattern matches a package_info.cs accessibility record that declares a lifted struct
// public: `    public partial struct largeIntegerᴛ1 {}`, after any attributes the record carries. A lift that needs a
// value clone writes `[GoValueClone("Fu", "FQuadPart")] public partial struct largeIntegerᴛ1 {}` (libc's ccgo union),
// and a bare-only pattern left such a lift never public, so no importer could reuse it (W18). Each attribute is one
// bracket whose quoted strings may hold ']' or an escaped quote. A lifted anonymous INTERFACE's record reads
// `    public partial interface WithWriter_R0 {}` and is matched too, so importedInterfaceLift can reuse it (board ii). A generic record is read with its parameter list,
// `Held_Src<K, V>`: its bare name stays absent, so nothing takes the lift for a type of its own without the arguments.
var publicLiftRecordPattern = regexp.MustCompile(`^\s*(?:\[(?:[^\]"]|"(?:[^"\\]|\\.)*")*\]\s*)*public partial (?:struct|interface) ([^\s<]+(?:<[^{}]*>)?) \{\}\s*$`)

// preloadImportedTypeAliases loads the exported type aliases of EVERY package imported by ANY file in
// the current package, BEFORE file conversion begins. importedTypeAliases is package-global but was
// otherwise populated INCREMENTALLY — visitImportSpec loads a package's aliases only when it visits an
// import of it, and files convert in sorted-filename order. So a foreign RENAMED type reached through a
// value whose package the current FILE does not itself import rendered its raw (nonexistent) name when
// that file converted before any file that DOES import the package: go/printer's comment.go
// (`slash := list[0].Slash`, a token.Pos read through ast.Comment, with only go/ast imported) sorts
// first, so its `slash` heap box emitted `heap<go.token_package.Pos>` instead of the alias
// `heap<tokenꓸPos>` (= go.go.token_package.ΔPos) — CS0426. Loading is deduped per imported package
// (parsedPackageInfoFiles), so this only FRONT-LOADS the work visitImportSpec would otherwise do
// incrementally; the resulting alias set is file-order-independent and only ADDS aliases that were
// previously missing for a transitive-use file, so it cannot change a render that already resolved.
func preloadImportedTypeAliases(files []FileEntry, options Options) {
	goroot := filepath.Clean(build.Default.GOROOT)

	for _, fileEntry := range files {
		underGoroot := strings.HasPrefix(filepath.Clean(fileEntry.filePath), goroot+string(filepath.Separator))

		for _, importSpec := range fileEntry.file.Imports {
			importPath := strings.Trim(importSpec.Path.Value, "\"")

			if importPath == "C" {
				continue
			}

			// Match visitImportSpec's GOROOT-vendored resolution so the loader reads the real
			// output location (a GOROOT-vendored golang.org/x import lands under vendor/).
			if underGoroot {
				importPath = resolveGorootVendoredPath(importPath)
			}

			for _, info := range getImportPackageInfo([]string{importPath}, options) {
				loadImportedTypeAliases(info, options)
			}
		}
	}

	markAliasKeysOfUnpublishedTypes()
}

// markAliasKeysOfUnpublishedTypes makes an imported type alias key ambiguous when this package also uses a type that
// a SECOND package of the same name declares under that name without publishing an alias for it. go-control-plane's
// discovery service writes genproto's `status.Status`, a struct, in one file, and imports grpc's status in another,
// which publishes `type Status = internal/status.Status`. Only grpc's package published the key `status.Status`, so
// nothing marked it, and the field `ErrorDetail *status.Status` was declared with grpc's type: the package compiled,
// and grpc failed where it read the field (CS0029).
//
// The second package's own target is recorded as if it had published one, so every reader of an ambiguous key finds
// each package's type (see ambiguousImportedTypeAliases). Only a type this package's expressions reach counts: two
// same-named packages in one import closure are common, and the key keeps its `global using` while one meaning is used.
// It keeps it too where the published alias denotes the second package's own type, as html/template's `type FuncMap =
// template.FuncMap` does text/template's: both spellings are one type.
func markAliasKeysOfUnpublishedTypes() {
	if currentPackageSource == nil || currentPackageSource.TypesInfo == nil {
		return
	}

	type declaration struct {
		key         string
		dir         string
		obj         types.Object
		isPublished bool // the published alias denotes this very type
	}

	var declarations []declaration

	for key, publisherDir := range importedTypeAliasSourceDirs {
		if constImportedTypeAliases.Contains(key) {
			continue
		}

		rootPackageName, member, ok := strings.Cut(key, ".")

		if !ok || !token.IsExported(member) {
			continue
		}

		var published types.Object

		if publisher := importedPackageSources[publisherDir]; publisher != nil && publisher.Types != nil {
			published = declaredTypeObject(publisher.Types.Scope().Lookup(member))
		}

		for dir, source := range importedPackageSources {
			if dir == publisherDir || source.Types == nil || source == currentPackageSource || getSanitizedIdentifier(source.Name) != rootPackageName {
				continue
			}

			if _, recorded := importedTypeAliasTargetsByDir[dir+"\x00"+key]; recorded {
				continue
			}

			if obj, ok := source.Types.Scope().Lookup(member).(*types.TypeName); ok && !obj.IsAlias() {
				declarations = append(declarations, declaration{key, dir, obj, obj == published})
			}
		}
	}

	if len(declarations) == 0 {
		return
	}

	used := usedNamedTypes(currentPackageSource.TypesInfo)
	twoMeanings := make(map[string]bool)

	for _, declared := range declarations {
		if used[declared.obj] && !declared.isPublished {
			twoMeanings[declared.key] = true
		}
	}

	for _, declared := range declarations {
		if !used[declared.obj] || !twoMeanings[declared.key] {
			continue
		}

		pkg := declared.obj.Pkg()
		class := getSanitizedImport(packageClassPath(pkg.Path(), pkg.Name()) + PackageSuffix)
		target := convertToCSFullTypeName(class + "." + getCoreSanitizedIdentifier(declared.obj.Name()))
		namespace := renderedPackageNamespace(pkg.Path(), pkg.Name())

		packageLock.Lock()
		importedTypeAliasTargetsByDir[declared.dir+"\x00"+declared.key] = target

		if namespace != "" {
			importedTypeAliasTargetsByNamespace[namespace+"\x00"+declared.key] = target
			importedTypeAliasPublisherNamespaces[declared.key] = append(importedTypeAliasPublisherNamespaces[declared.key], namespace)
		}

		ambiguousImportedTypeAliases.Add(declared.key)
		qualifiedImportedTypeAliases.Add(declared.key)
		packageLock.Unlock()
	}
}

// declaredTypeObject returns the type name behind obj: the target's for an alias of a named type, else obj itself.
func declaredTypeObject(obj types.Object) types.Object {
	if name, ok := obj.(*types.TypeName); ok && name.IsAlias() {
		if named, ok := types.Unalias(name.Type()).(*types.Named); ok {
			return named.Obj()
		}
	}

	return obj
}

// usedNamedTypes returns the declared types that the type of some expression or object of info names, at any depth of
// a composite type. It does not look inside a named type: its own package renders what that declaration holds.
func usedNamedTypes(info *types.Info) map[types.Object]bool {
	used := make(map[types.Object]bool)
	visited := make(map[types.Type]bool)

	var visit func(t types.Type)

	visitTuple := func(tuple *types.Tuple) {
		for i := range tuple.Len() {
			visit(tuple.At(i).Type())
		}
	}

	visit = func(t types.Type) {
		if t == nil || visited[t] {
			return
		}

		visited[t] = true

		switch t := t.(type) {
		case *types.Alias:
			visit(types.Unalias(t))
		case *types.Named:
			used[t.Origin().Obj()] = true

			for i := range t.TypeArgs().Len() {
				visit(t.TypeArgs().At(i))
			}
		case *types.Pointer:
			visit(t.Elem())
		case *types.Slice:
			visit(t.Elem())
		case *types.Array:
			visit(t.Elem())
		case *types.Chan:
			visit(t.Elem())
		case *types.Map:
			visit(t.Key())
			visit(t.Elem())
		case *types.Tuple:
			visitTuple(t)
		case *types.Signature:
			visitTuple(t.Params())
			visitTuple(t.Results())
		case *types.Struct:
			for i := range t.NumFields() {
				visit(t.Field(i).Type())
			}
		case *types.Interface:
			for i := range t.NumExplicitMethods() {
				visit(t.ExplicitMethod(i).Type())
			}

			for i := range t.NumEmbeddeds() {
				visit(t.EmbeddedType(i))
			}
		}
	}

	for _, value := range info.Types {
		visit(value.Type)
	}

	for _, obj := range info.Defs {
		if obj != nil {
			visit(obj.Type())
		}
	}

	return used
}

// maxPackageInfoLine is the longest package_info.cs line readPackageInfoLines accepts: 256 MB, far beyond any record.
const maxPackageInfoLine = 256 * 1024 * 1024

// readPackageInfoLines reads a package info file into its lines. Splitting the file read out
// of the three parsers below lets them run over an in-memory line set too — the embedded
// standard-library metadata record (stdlibMetadata.go), which carries the very same lines for
// a dependency whose converted source is not on disk (-recurse=nuget).
func readPackageInfoLines(packageInfoFile string) ([]string, error) {
	file, err := os.Open(packageInfoFile)

	if err != nil {
		return nil, err
	}

	defer file.Close()

	var lines []string

	scanner := bufio.NewScanner(file)

	// A record's line has no length bound: a GoPositionMap for a large file is one base64 line, 123,448 bytes for
	// modernc.org/sqlite/lib's sqlite_windows.go. At the scanner's 64 KB default the read failed and none of the
	// package's alias records loaded for any importer (sqlite-cs W2). The limit is only a ceiling on one line.
	scanner.Buffer(make([]byte, 0, 64*1024), maxPackageInfoLine)

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return lines, nil
}

// parseExportedTypeAliases parses a package info file and extracts the GoTypeAlias
// entries as tuples of (source, destination) strings
func parseExportedTypeAliases(packageInfoFile string) ([][2]string, error) {
	lines, err := readPackageInfoLines(packageInfoFile)

	if err != nil {
		return nil, err
	}

	return parseExportedTypeAliasLines(lines)
}

// parseExportedTypeAliasLines extracts the GoTypeAlias entries from package-info lines.
func parseExportedTypeAliasLines(lines []string) ([][2]string, error) {
	// Look for the start of the ExportedTypeAliases section
	inSection := false
	var aliases [][2]string

	// Pattern to match: [assembly: GoTypeAlias("Source", "Destination")]
	pattern := regexp.MustCompile(`\[assembly: GoTypeAlias\("([^"]+)", "([^"]+)"\)\]`)

	for _, line := range lines {
		if strings.TrimSpace(line) == "// <ExportedTypeAliases>" {
			inSection = true
			continue
		}

		if strings.TrimSpace(line) == "// </ExportedTypeAliases>" {
			break // End of section reached
		}

		if inSection {
			matches := pattern.FindStringSubmatch(line)

			if len(matches) == 3 {
				// Extract the source and destination as tuple
				alias := [2]string{matches[1], matches[2]}
				aliases = append(aliases, alias)
			}
		}
	}

	if !inSection && len(aliases) == 0 {
		return nil, errors.New("exported type aliases section not found")
	}

	return aliases, nil
}

// parseDynamicTypeLifts parses a package info file and extracts the GoDynamicTypeLift entries as
// (structural signature, lifted C# name) tuples — production's own answer for a purely-anonymous
// struct/interface with no Go-level alias, the sibling of parseExportedTypeAliases for the
// registrations that attribute does not cover. See GoDynamicTypeLiftAttribute
// (src/core/golib/GoDynamicTypeLiftAttribute.cs) and seedProductionDynamicTypeLifts.
func parseDynamicTypeLifts(packageInfoFile string) ([][2]string, error) {
	lines, err := readPackageInfoLines(packageInfoFile)

	if err != nil {
		return nil, err
	}

	return parseDynamicTypeLiftLines(lines)
}

// parseDynamicTypeLiftLines extracts the GoDynamicTypeLift entries from package-info lines. Shares
// the ExportedTypeAliases section rather than owning a new one — a GoDynamicTypeLift line is simply
// a record parseExportedTypeAliasLines' own GoTypeAlias-only pattern does not match, so the two
// record kinds coexist in one block with neither parser seeing the other's lines.
func parseDynamicTypeLiftLines(lines []string) ([][2]string, error) {
	inSection := false
	var lifts [][2]string

	// Pattern to match: [assembly: GoDynamicTypeLift("<hex signature>", "TypeName")]
	pattern := regexp.MustCompile(`\[assembly: GoDynamicTypeLift\("([0-9a-f]+)", "([^"]+)"\)\]`)

	for _, line := range lines {
		if strings.TrimSpace(line) == "// <ExportedTypeAliases>" {
			inSection = true
			continue
		}

		if strings.TrimSpace(line) == "// </ExportedTypeAliases>" {
			break
		}

		if !inSection {
			continue
		}

		matches := pattern.FindStringSubmatch(line)

		if len(matches) != 3 {
			continue
		}

		signature, err := hex.DecodeString(matches[1])

		if err != nil {
			// Cannot happen for a line this converter wrote — the pattern's own charclass already
			// restricts the payload to hex digits — but a hand-edited or corrupted file must not
			// panic the reader that meant only to seed a `-tests` conversion.
			continue
		}

		lifts = append(lifts, [2]string{string(signature), matches[2]})
	}

	return lifts, nil
}

// implementRecordKey composes the ONE spelling of a GoImplement pair that BOTH sides of the lookup
// can compute — the LOAD side, reading a dependency's package_info.cs, and the USE side, converting
// a cast. It serves BOTH record sets, the VALUE form and the POINTER form, because the two sides of
// each set diverged in exactly the same two places and there is no reason for a second naming path.
// Before this existed the two sides composed from different alphabets and a match could only ever
// fire for a single-segment import path:
//
//	image/color   load `color|ΔRGBA|color_package.Color`   use `color|RGBA|image.color_package.Color`
//	encoding/bin. load `binary|bigEndian|binary_package.ByteOrder`
//	                                     use `binary|bigEndian|encoding.binary_package.ByteOrder`
//	io            load `io|noBody|io_package.ReadCloser`   use `io|noBody|io_package.ReadCloser`  (match)
//
// Two divergences, both closed here. (1) The TYPE side: the record carries the emitted C# name
// (image/color's `RGBA` is collision-renamed to `ΔRGBA`) while the use side named the GO type — so
// every collision-renamed type missed on top of the path miss. Both sides now reduce the C# name.
// (2) The INTERFACE side: see canonicalImplementRecordIfaceName.
//
// The DECLARING-package component is what keeps a record trustworthy: a package may record a pair
// for a type declared in a THIRD assembly (image re-declares image/color's models), and go2cs-gen
// realizes THAT as a local adapter class, not as the type implementing the interface. The use side
// names the TARGET's package, so such a record can never satisfy a cast — `image|Alpha|…` against
// `color|Alpha|…`.
//
// What the two sets do NOT share is what a matched record is trusted to MEAN. A VALUE record says
// only that the declaring assembly implements the pair somehow, so the use site must still ask HOW
// (valueRecordRealizesAsPartialStruct — a named FUNC type is a C# delegate and takes the adapter
// route). A POINTER record is already an adapter-class EXISTENCE signal: `Pointer = true` is exactly
// the shape go2cs-gen realizes as `<T>ж<Iface>`, so there is nothing further to ask.
func implementRecordKey(declaringPackageName string, csTypeName string, ifaceName string, ifacePackageName string) string {
	return fmt.Sprintf("%s|%s|%s", getSanitizedIdentifier(declaringPackageName),
		removeLeadingSanitizationMarker(simpleCSTypeName(csTypeName)),
		canonicalImplementRecordIfaceName(ifaceName, ifacePackageName))
}

// implementRecordKeyNamesAnotherPackage reports whether a matched record key, composed for a type
// declared in declaringPkg and an interface declared in ANOTHER package, is the record of an
// interface declaringPkg declares itself. The key spells both packages by NAME, so where the
// interface's package shares the declaring package's name but not its path, the key of a record for
// the declaring package's OWN interface (spelled bare, canonicalized to `<name>_package.<Iface>`)
// equals the key the lookup composes for the other package's interface.
//
// sigs.k8s.io/json's internal encoding/json is `package json`, aliases the standard RawMessage and
// declares its own Marshaler. The standard package records `*RawMessage -> Marshaler` for ITS
// Marshaler, and the lookup matched that record for every conversion to the local one: the cast bound
// `gojson.RawMessageжMarshaler` (CS0029), and a value cast from a third package passed the bare value.
//
// The record's own spelling tells the two apart: a record naming a FOREIGN interface qualifies it
// (importedForeignInterfaceImplementKeys), one naming the declaring package's own interface does not.
// So where the names coincide, only a key some record spelled foreign is evidence; a key only an own
// interface's record produced is refused, and the use site records the pair locally, which is correct
// for any pair. A record for a same-named package's interface that is not the declaring package's
// stays accepted, as before (SameNamePackageInterface: a `slog` package's Handler implementing
// log/slog.Handler). The key keeps its spelling, and nothing changes where the names differ.
//
// Two packages of one name on the STRUCT's side compose one key as well, and so do two on the interface's side where
// neither is the declaring package. The AWS SDK's aws/transport/http and smithy-go's transport/http are both `package
// http`, both declare ResponseError, and only the first converts its own to an error; a package importing both cast
// smithy's to smithyhttp.ResponseErrorжerror, which nothing declares (CS0426). filippo.io/hpke/crypto declares its own
// Encapsulator beside the standard library's crypto.Encapsulator, which crypto/mlkem's keys record. So the records
// behind the key are asked first (importedImplementRecords): one of them has to be written by the type's own package,
// for this interface. Only where a record's package is not known does the spelling below decide.
func implementRecordKeyNamesAnotherPackage(declaringPkg *types.Package, interfaceType types.Type, key string) bool {
	if _, known, found := importedImplementRecordFor(declaringPkg, interfaceType, key); known {
		return !found
	}

	ifaceNamed, ok := types.Unalias(interfaceType).(*types.Named)

	if !ok || declaringPkg == nil {
		return false
	}

	ifacePkg := ifaceNamed.Obj().Pkg()

	if ifacePkg == nil || ifacePkg.Path() == declaringPkg.Path() || ifacePkg.Name() != declaringPkg.Name() {
		return false
	}

	// Every caller reads the key sets under packageLock already, so this does not take it.
	return !importedForeignInterfaceImplementKeys.Contains(key)
}

// importedImplementRecord is what an imported GoImplement record says beyond its key (importedImplementRecords).
type importedImplementRecord struct {
	importPath     string // the declaring package, whose record it is; empty where the loader does not know it
	interfaceClass string // the interface's package class as spelled, `crypto_package`; empty for an own or universe one
	adapterPrefix  string // what the declaring package's generator put before the interface in the adapter's name
}

// noteImportedImplementRecord adds a record to importedImplementRecords once. Callers hold packageLock.
func noteImportedImplementRecord(key, importPath, interfaceName, adapterPrefix string) {
	record := importedImplementRecord{
		importPath:     resolveGorootVendoredPath(importPath),
		interfaceClass: recordedInterfaceClass(interfaceName),
		adapterPrefix:  adapterPrefix,
	}

	if importedImplementRecords == nil {
		importedImplementRecords = make(map[string][]importedImplementRecord)
	}

	if !slices.Contains(importedImplementRecords[key], record) {
		importedImplementRecords[key] = append(importedImplementRecords[key], record)
	}
}

// recordedInterfaceClass returns the package class a record's interface is spelled under, the root namespace and the
// type arguments left out: `crypto_package` of `go.crypto_package.Encapsulator`. A bare name has none.
func recordedInterfaceClass(interfaceName string) string {
	name, _, _ := strings.Cut(strings.TrimPrefix(interfaceName, "global::"), "<")
	parts := strings.Split(name, ".")

	for i, part := range parts {
		if strings.HasSuffix(part, PackageSuffix) {
			return strings.Join(parts[:i+1], ".")
		}
	}

	return ""
}

// importedImplementRecordFor looks for the record behind key that declaringPkg itself wrote for interfaceType. known is
// false where no record of the key says who wrote it, and then nothing is concluded. Callers hold packageLock.
func importedImplementRecordFor(declaringPkg *types.Package, interfaceType types.Type, key string) (record importedImplementRecord, known bool, found bool) {
	if declaringPkg == nil {
		return record, false, false
	}

	records := importedImplementRecords[key]
	declaringPath := resolveGorootVendoredPath(declaringPkg.Path())

	for _, candidate := range records {
		if candidate.importPath == "" {
			return record, false, false
		}
	}

	for _, candidate := range records {
		if candidate.importPath == declaringPath && candidate.namesInterfaceOf(interfaceType) {
			return candidate, true, true
		}
	}

	return record, len(records) > 0, false
}

// namesInterfaceOf reports whether the record's interface can be interfaceType: a bare one is the declaring package's
// own or the universe's, and a qualified one is spelled from the root namespace or from a namespace the declaring
// package stands in.
func (record importedImplementRecord) namesInterfaceOf(interfaceType types.Type) bool {
	named, ok := types.Unalias(interfaceType).(*types.Named)

	if !ok || named.Obj().Pkg() == nil {
		return true
	}

	interfacePkg := named.Obj().Pkg()
	interfacePath := resolveGorootVendoredPath(interfacePkg.Path())

	if record.interfaceClass == "" {
		return interfacePath == record.importPath
	}

	plain := func(class string) string { return strings.ReplaceAll(class, "@", "") }
	class := plain(convertImportPathToNamespace(interfacePath, PackageSuffix))
	spelled := plain(record.interfaceClass)

	if spelled == class || spelled == RootNamespace+"."+class {
		return true
	}

	// The class of a package whose name is not its path's last element, where the import graph does not hold it.
	if namespace, _, nested := cutLast(class, "."); nested && spelled == RootNamespace+"."+namespace+"."+plain(interfacePkg.Name())+PackageSuffix {
		return true
	}

	declaring := plain(convertImportPathToNamespace(record.importPath, PackageSuffix))

	for namespace, _, nested := cutLast(declaring, "."); nested || namespace != ""; namespace, _, nested = cutLast(namespace, ".") {
		if namespace+"."+spelled == class {
			return true
		}

		if !nested {
			break
		}
	}

	return false
}

// cutLast slices s around the last sep, as strings.Cut does around the first.
func cutLast(s, sep string) (before, after string, found bool) {
	if i := strings.LastIndex(s, sep); i >= 0 {
		return s[:i], s[i+len(sep):], true
	}

	return s, "", false
}

// implementRecordNamesForeignInterface reports whether an imported GoImplement record's interface
// spelling names an interface of a package other than importPath, the declaring package: it is
// qualified, and not by the declaring package's own class. A closed generic argument list is cut
// first, since its arguments carry qualifiers of their own.
func implementRecordNamesForeignInterface(interfaceName string, importPath string) bool {
	name := strings.TrimPrefix(strings.TrimPrefix(interfaceName, "global::"), RootNamespace+".")

	if idx := strings.Index(name, "<"); idx >= 0 {
		name = name[:idx]
	}

	if !strings.Contains(name, ".") {
		return false
	}

	return !strings.HasPrefix(name, convertImportPathToNamespace(importPath, PackageSuffix)+".")
}

// simpleCSTypeName reduces a rendered C# type name to its last dot-segment — the form both a
// package_info record's type argument and a cast site's rendered target agree on.
func simpleCSTypeName(name string) string {
	if idx := strings.LastIndex(name, "."); idx >= 0 {
		return name[idx+1:]
	}

	return name
}

// canonicalImplementRecordIfaceName reduces a record's INTERFACE side to the class-relative
// spelling. A record PARSED from a package_info file names an interface the recording package
// declares BARE (`Color`) and a foreign one whole (`go.image.color_package.Color`), while a CAST
// SITE always renders the whole namespace chain — so the two spellings of one pair only ever agreed
// when the chain was a single segment. Dropping everything ahead of the `<pkg>_package` segment
// makes them one spelling. Neither direction of the divergence is the "long" one: go/types records
// its OWN `Object` whole (`go.go.types_package.Object`) where the cast site renders it short, and
// text/template/parse records its own `Node` bare where the cast site renders it whole. Which
// spelling a file produces depends on its own using/alias context, which is exactly why neither
// side's raw text can be the key.
//
// The SIMPLE name alone is NOT enough — image's Paletted→image.Image record must not satisfy a
// Paletted→draw.Image cast (both reduce to "Image") — so the package class stays. A member path
// under the class (`y_package.Outer.Inner`) survives intact, which is why this keeps the tail rather
// than taking the last two segments.
//
// This deliberately reverses the earlier non-collapse ruling, which kept the mismatch because a
// FOREIGN pair matching the declaring package's own record suppresses the LOCAL record the consumer
// needs (expvar / net/http/cgi: `HandlerFunc` → `ΔHandler`, CS0029). That hazard is real but it is
// not about the KEY: it is about HOW the declaring assembly realized the pair, and it is now gated
// precisely, at the value use site, by valueRecordRealizesAsPartialStruct. The POINTER set needs no
// such gate — see implementRecordKey.
func canonicalImplementRecordIfaceName(ifaceName string, ifacePackageName string) string {
	ifaceName = strings.TrimPrefix(ifaceName, RootNamespace+".")

	if !strings.Contains(ifaceName, ".") {
		// The universe `error` is not a package member.
		if ifaceName == "error" {
			return ifaceName
		}

		return getSanitizedIdentifier(ifacePackageName) + PackageSuffix + "." + ifaceName
	}

	parts := strings.Split(ifaceName, ".")

	for i, part := range parts {
		if strings.HasSuffix(part, PackageSuffix) {
			return strings.Join(parts[i:], ".")
		}
	}

	return ifaceName
}

// valueRecordRealizesAsPartialStruct reports whether a dependency's VALUE-form GoImplement record
// can be trusted to mean "the declaring assembly's own type implements the interface" — which is
// what lets a cast site drop its local ᴠ value adapter and hand over the bare value.
//
// go2cs-gen realizes a value pair as `partial struct T : Iface` for EVERY named Go type — struct,
// slice (`[GoType("[]Color")] partial struct Palette`), map, channel, numeric
// (`[GoType("num:nint")] partial struct ΔSignal`) — with exactly ONE exception: a named FUNC type
// arrives as a C# DELEGATE, which cannot be a partial struct, so ImplementGenerator's
// TypeKind.Delegate arm emits an adapter CLASS in the declaring assembly instead. The record itself
// says nothing about which route was taken, so the target's Go underlying is the gate: trusting a
// *types.Signature record drops the adapter and emits a bare delegate into an interface slot —
// CS0029 for net/http's `HandlerFunc` → `ΔHandler` in expvar, net/http/cgi and three more.
// (An interface-underlying target never reaches a value arm; recordableBase excludes it.)
func valueRecordRealizesAsPartialStruct(targetType types.Type) bool {
	named, ok := types.Unalias(targetType).(*types.Named)

	if !ok {
		return false
	}

	_, isSignature := named.Underlying().(*types.Signature)

	return !isSignature
}

// parseExportedPointerImplementLines parses package-info lines for `GoImplement<T, Iface>(Pointer
// = true)` assembly attributes, returning (T-simple, Iface-qualified) pairs - the adapter-class
// existence records for cross-package pointer-to-interface conversions.
//
// Parsing cannot fail: a line that does not match the pattern is simply not a record and is
// skipped, so an unrecognized or malformed package_info yields an empty result rather than an
// error. There is no error to return, and none is.
//
// A CLOSED CARRIER record (`(Pointer = true, Closed = true)`, closedCarrier.go) is deliberately not
// matched: the declaring assembly's adapter for it is a closed class the importer cannot name by the
// open-generic rule, so the importer records and generates a carrier of its own.
func parseExportedPointerImplementLines(lines []string) [][2]string {
	var pairs [][2]string

	pattern := regexp.MustCompile(`\[assembly: GoImplement<(.+), (.+)>\(Pointer = true\)\]`)

	for _, line := range lines {
		matches := pattern.FindStringSubmatch(line)

		if matches == nil {
			continue
		}

		// The struct side reduces to its SIMPLE (last-dot-segment) name - the adapter class
		// name composes from exactly that (see adapterTypeRef / the ImplementGenerator). The
		// INTERFACE side keeps its qualifier (canonicalized at the populate site).
		pairs = append(pairs, [2]string{simpleCSTypeName(matches[1]), matches[2]})
	}

	return pairs
}

// openPointerImplementPattern matches an OPEN generic pointer record, the form the converter writes for a local
// generic type converted to an interface from inside generic code (`GoImplement(typeof(box<>), typeof(Getter),
// Pointer = true)`), and for a generic interface over the type's own parameters (`typeof(Value<>)`, with an optional
// trailing `InterfaceArguments = new[] { … }`). The STRUCT side must be BARE: the declaring package writes its own type
// unqualified, and a qualified struct is a local adapter for a FOREIGN generic, which proves nothing about this one.
var openPointerImplementPattern = regexp.MustCompile(`^\[assembly: GoImplement\(typeof\(([^.()<>,]+)<,*>\), typeof\(([^()]+?)\), Pointer = true(?:, InterfaceArguments = new\[\] \{[^{}]*\})?\)\]$`)

// parseExportedOpenPointerImplementLines parses package-info lines for OPEN generic pointer records, returning
// (struct bare name, interface without type arguments) pairs. See importedOpenPointerImplements.
func parseExportedOpenPointerImplementLines(lines []string) [][2]string {
	var pairs [][2]string

	for _, line := range lines {
		matches := openPointerImplementPattern.FindStringSubmatch(strings.TrimSpace(line))

		if matches == nil {
			continue
		}

		pairs = append(pairs, [2]string{matches[1], stripAdapterInterfaceTypeArgs(matches[2])})
	}

	return pairs
}

// closedGenericPointerImplementPattern matches a CLOSED pointer record of the package's OWN generic type over a
// non-generic interface, `[assembly: GoImplement<box<nint>, Getter>(Pointer = true)]`: production converted one
// instantiation outside generic code (`var Default Getter = &box[int]{v: 1}`). The STRUCT's name before its argument
// list must be BARE, as openPointerImplementPattern requires; a generic INTERFACE (`Tagged<@string>`) is not matched,
// since its adapter is keyed on the closed interface too.
var closedGenericPointerImplementPattern = regexp.MustCompile(`^\[assembly: GoImplement<([^.()<>,\s]+)<.+>, ([^()<>,\s]+)>\(Pointer = true\)\]$`)

// parseExportedClosedGenericPointerImplementLines parses package-info lines for CLOSED pointer records of the
// package's own generic types, returning (struct bare name, interface) pairs keyed as the open records are. The
// declaring assembly's adapter for such a pair is the ONE generic adapter over the definition (go2cs-gen's local
// generic route keys a closed record on the open definition), so an internal test's cast of ANY instantiation
// reaches it. Keyed by the closed spelling, an internal test that converted `&box[int]` and `&box[string]` never
// found it and recorded both instances again, and go2cs-gen gave each record the same closed adapter name
// (CS0102/CS0111/CS0579/CS8646). See importedOpenPointerImplements.
func parseExportedClosedGenericPointerImplementLines(lines []string) [][2]string {
	var pairs [][2]string

	for _, line := range lines {
		matches := closedGenericPointerImplementPattern.FindStringSubmatch(strings.TrimSpace(line))

		if matches == nil {
			continue
		}

		pairs = append(pairs, [2]string{matches[1], matches[2]})
	}

	return pairs
}

// parseExportedValueImplementLines parses package-info lines for VALUE-form `GoImplement<T, Iface>`
// assembly attributes (plain or `(Promoted = true)`), returning (T-simple, Iface-simple) pairs -
// records that the defining assembly itself implements the interface on the value type.
//
// Like its pointer-form sibling this cannot fail — a non-matching line is just not a record.
//
// A CLOSED CARRIER record (`(Closed = true)`, closedCarrier.go) is deliberately not matched: the
// declaring assembly does NOT implement the interface on the value type for it (an adapter class
// does), so an importer that trusted the record would pass the value unwrapped (CS0029).
func parseExportedValueImplementLines(lines []string) [][2]string {
	var pairs [][2]string

	pattern := regexp.MustCompile(`\[assembly: GoImplement<(.+), (.+)>(?:\(Promoted = true\))?\]`)

	for _, line := range lines {
		matches := pattern.FindStringSubmatch(line)

		if matches == nil {
			continue
		}

		// A Pointer-form record is the ADAPTER existence signal, not a value implementation.
		if strings.Contains(line, "(Pointer = true)") {
			continue
		}

		// The struct side reduces to its SIMPLE (last-dot-segment) name; the INTERFACE side
		// keeps its qualifier (canonicalized at the populate site — the simple name collides
		// across same-named interfaces, see canonicalImplementRecordIfaceName).
		pairs = append(pairs, [2]string{simpleCSTypeName(matches[1]), matches[2]})
	}

	// The TYPEOF form records a constraint that takes its implementer as a type argument
	// (`GoImplement(typeof(Mode), typeof(Stringer<Mode>))`, constraintInterfaceTakesImplementer): C# refuses
	// such an interface as an attribute's generic argument. The pair is keyed on the interface WITHOUT that
	// argument, as the cast site keys it (recordKeyInterfaceName), since the argument is the record's own target.
	typeofPattern := regexp.MustCompile(`\[assembly: GoImplement\(typeof\((.+?)\), typeof\((.+)\)\)\]`)

	for _, line := range lines {
		matches := typeofPattern.FindStringSubmatch(line)

		if matches == nil {
			continue
		}

		iface := matches[2]

		if open := strings.Index(iface, "<"); open >= 0 && strings.HasSuffix(iface, ">") &&
			simpleCSTypeName(iface[open+1:len(iface)-1]) == simpleCSTypeName(matches[1]) {
			iface = iface[:open]
		}

		pairs = append(pairs, [2]string{simpleCSTypeName(matches[1]), iface})
	}

	return pairs
}

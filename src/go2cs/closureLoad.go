// closureLoad.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// One load of a module's closure for every package that -recurse converts.
//
// Each package needs the syntax and types of all that it imports. A load of its own reads and type-checks that whole closure
// again for every package: of the processor time of a conversion of 41 packages, that was two thirds. The module converter
// loads the closure once anyway, to order the packages. So a package takes everything below it from that load, and only its own
// files are parsed and type-checked again.
//
// They are, because a conversion rewrites the syntax of the package it writes (normalizeLoadSyntax and the lowerings of the
// emitter), and the packages converted after it read the function bodies of this one as Go's parser made them. What
// normalizeLoadSyntax does to the packages BELOW a root it does for every root alike, and to a tree that has it already it does
// nothing.

package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"log"
	"os"
	"path/filepath"

	"golang.org/x/tools/go/packages"
)

// reloadPackagesVariable is the environment variable that gives every package a load of its own, as go2cs 1.26.12.2 and earlier did.
const reloadPackagesVariable = "GO2CS_RELOAD_PACKAGES"

// closureLoad is a module's closure as loadClosure loaded it, by import path.
type closureLoad map[string]*packages.Package

// sharedClosureLoad returns the closure for the packages of the run to convert from, or nil where a load of their own can differ from
// it: with cgo on, where the closure was loaded without syntax (-recurse=module), and where the go command chose another
// toolchain for the closure than the one the conversion runs with, which a package's own load refuses (GOTOOLCHAIN=local).
//
// Where a module converts from its portable files (portableFiles.go), the closure is loaded once more, with those files in place:
// the choice gave the changed packages the types of a load of their own, which the packages above them do not import. The closure
// that was given then loses its syntax and types, so the two are not held side by side.
func (m *ModuleConverter) sharedClosureLoad(moduleDir string, closure map[string]*packages.Package) closureLoad {
	if m.options.moduleOnly || cgoOnLoad(m.options, m.closureLoaderEnv()) || os.Getenv(reloadPackagesVariable) == "1" {
		return nil
	}

	if runtimePackage := closure["runtime"]; runtimePackage == nil || !isPathUnder(runtimePackage.Dir, filepath.Join(m.options.goRoot, "src")) {
		return nil
	}

	if len(m.options.portableFiles) == 0 {
		return closure
	}

	for _, pkg := range closure {
		pkg.Syntax, pkg.Types, pkg.TypesInfo = nil, nil, nil
	}

	portable, err := m.loadClosure(moduleDir)

	if err != nil {
		log.Printf("WARNING: loading each package on its own, since the module did not load again from its portable files: %v", err)
		return nil
	}

	return portable
}

// packageToConvert returns the package at importPath with syntax and type information of its own over the shared packages it
// imports, or nil where the package takes a load of its own: one the closure does not hold (a test's helper), and one with an
// error in it or below it, so that every error is reported as that load reports it.
func (closure closureLoad) packageToConvert(importPath, dir string, cfg *packages.Config) *packages.Package {
	shared := closure[importPath]

	if shared == nil || shared.IllTyped || len(shared.Errors) > 0 || shared.TypesInfo == nil || !loadedPackageIsAt([]*packages.Package{shared}, dir) {
		return nil
	}

	own := *shared
	own.Syntax = make([]*ast.File, 0, len(shared.CompiledGoFiles))

	for _, name := range shared.CompiledGoFiles {
		source, err := os.ReadFile(name)

		if err != nil {
			return nil
		}

		file, err := cfg.ParseFile(shared.Fset, name, source)

		if err != nil {
			return nil
		}

		own.Syntax = append(own.Syntax, file)
	}

	// The configuration that go/packages gives the checker for a package loaded from source.
	config := types.Config{
		Sizes: shared.TypesSizes,
		Error: func(error) {},
		Importer: closureImporter(func(path string) (*types.Package, error) {
			if path == "unsafe" {
				return types.Unsafe, nil
			}

			if imported := shared.Imports[path]; imported != nil && imported.Types != nil {
				return imported.Types, nil
			}

			return nil, fmt.Errorf("no metadata for %s", path)
		}),
	}

	if shared.Module != nil && shared.Module.GoVersion != "" {
		config.GoVersion = "go" + shared.Module.GoVersion
	}

	own.Types = types.NewPackage(shared.PkgPath, shared.Name)

	own.TypesInfo = &types.Info{
		Types:        make(map[ast.Expr]types.TypeAndValue),
		Defs:         make(map[*ast.Ident]types.Object),
		Uses:         make(map[*ast.Ident]types.Object),
		Implicits:    make(map[ast.Node]types.Object),
		Instances:    make(map[*ast.Ident]types.Instance),
		Scopes:       make(map[ast.Node]*types.Scope),
		Selections:   make(map[*ast.SelectorExpr]*types.Selection),
		FileVersions: make(map[*ast.File]string),
	}

	if err := types.NewChecker(&config, shared.Fset, own.Types, own.TypesInfo).Files(own.Syntax); err != nil {
		log.Printf("WARNING: %s: loading its closure again, since the package did not type-check from the one load: %v", importPath, err)
		return nil
	}

	return &own
}

// closureImporter is a types.Importer over the packages already loaded.
type closureImporter func(path string) (*types.Package, error)

func (imported closureImporter) Import(path string) (*types.Package, error) { return imported(path) }

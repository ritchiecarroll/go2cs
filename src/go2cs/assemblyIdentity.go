// assemblyIdentity.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"go/types"
	"path"
	"strings"
)

// A converted standard-library LIBRARY assembly is named after its NuGet package ID: package go.fmt ships go.fmt.dll,
// not fmt.dll, so no converted assembly takes a simple name like net.dll or log.dll into a consumer's bin folder
// (OQ4, docs/phase4/DESIGN-assembly-identity.md). The package ID itself never changes; only the assembly comes to
// carry it. A converted module's library keeps its full dotted import path, and an executable has the name
// `go build` gives it (executableAssemblyName).

// stdLibAssemblyName is the assembly name of the standard-library package whose dotted import path is dotted.
func stdLibAssemblyName(dotted string) string {
	return "go." + dotted
}

// testAssemblyName is a test project's assembly name: the production assembly's, plus ".tests". It must follow the
// production name, because the production project grants InternalsVisibleTo $(AssemblyName).tests. A package main
// builds an executable, which writeProjectFile names as `go build` does (executableAssemblyName; x/sys's
// unix/internal/mkmerge is mkmerge), so its test assembly is mkmerge.tests; a dotted name there falls
// outside the grant, and the test project cannot reach the package's unexported types (CS0122).
func testAssemblyName(projectFile, projectName string, options Options) string {
	if options.testProgramPath != "" {
		return executableAssemblyName(projectName, options.testProgramPath) + ".tests"
	}

	if isStdLibProjectEmission(projectFile, options) {
		return stdLibAssemblyName(projectName) + ".tests"
	}

	return projectName + ".tests"
}

// programImportPath is pkg's import path when it is a program, which builds an executable, and empty for a library.
func programImportPath(pkg *types.Package) string {
	if getAssemblyOutputType(pkg) != "Exe" {
		return ""
	}

	return pkg.Path()
}

// executableAssemblyName is the assembly name of the executable built from the package main at importPath: the name
// `go build` gives the program (goExecutableName). It is read from the import path, not from the dotted project name:
// an element may hold a dot itself (gopkg.in/tool.v3 is tool.v3, and example.com/my.tool is my.tool), and the project of a
// command below its module's root is named after its folder alone (getProjectName).
//
// Files named on the command line have no import path; the last segment of dotted, their project's name, names them.
func executableAssemblyName(dotted, importPath string) string {
	if importPath != "" && importPath != "command-line-arguments" {
		return goExecutableName(importPath)
	}

	if idx := strings.LastIndex(dotted, "."); idx >= 0 {
		return dotted[idx+1:]
	}

	return dotted
}

// goExecutableName is the name `go build` and `go install` give the program at importPath: the path's last element, or
// the one before it when the last is a major version, so example.com/mycmd/v2 is mycmd (cmd/go's
// Package.exeFromImportPath, golang.org/issue/24667).
func goExecutableName(importPath string) string {
	dir, elem := path.Split(importPath)

	if dir != "" && isMajorVersionElement(elem) {
		return path.Base(dir)
	}

	return elem
}

// isMajorVersionElement reports whether elem is a major version suffix of a module path: v2 and up, and neither v0, v1
// nor a number with a leading zero (cmd/go's isVersionElement).
func isMajorVersionElement(elem string) bool {
	if len(elem) < 2 || elem[0] != 'v' || elem[1] == '0' || elem == "v1" {
		return false
	}

	for _, digit := range elem[1:] {
		if digit < '0' || digit > '9' {
			return false
		}
	}

	return true
}

// linknameAssemblyName is the assembly a late-bound //go:linkname pull names for pkgPath, in its type name and its
// DynamicDependency: the standard library's go.<path> for a GOROOT package (decided as importOperations decides
// IsStdLib), else the dotted import path.
func linknameAssemblyName(pkgPath string) string {
	dotted := strings.ReplaceAll(pkgPath, "/", ".")

	if pkg, err := build.Default.Import(pkgPath, "", build.FindOnly); err == nil && pkg.Goroot {
		return stdLibAssemblyName(dotted)
	}

	return dotted
}

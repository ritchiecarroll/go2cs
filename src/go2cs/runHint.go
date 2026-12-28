// runHint.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

// The last lines of a -recurse run name the next step: the command that starts the program, or the project to reference. The
// program's folder lies four levels deep in the output, no line named it, and dotnet run finds no project in any folder above it.

// runHintPrograms is how many programs the hint lists; a module of many commands has them side by side.
const runHintPrograms = 5

// runHint is the hint for the module's own packages, or "" where there is none to give: in the first phase of a test run, where
// nothing of the module converted, and where the C# cannot build here, since no converted standard library is at hand
// (resolveGo2CSPath has said so).
func (m *ModuleConverter) runHint() string {
	if m.includeTestClosure || go2csRootWarned && !m.options.nugetRefs {
		return ""
	}

	var programs, libraries []string
	root := ""

	for _, pkgPath := range m.graph.sortedQueue {
		csproj, converted := m.convertedCsproj[pkgPath]

		switch {
		case !converted || !isMainModulePackage(pkgPath, m.options.mainModulePath):
		case m.programs[pkgPath]:
			programs = append(programs, filepath.Dir(csproj))
		default:
			libraries = append(libraries, csproj)

			if pkgPath == m.options.mainModulePath {
				root = csproj
			}
		}
	}

	var hint strings.Builder

	switch {
	case root != "":
		fmt.Fprintf(&hint, "Reference it: %s\n", root)
	case len(programs) > 0 || len(libraries) == 0:
	case len(libraries) == 1:
		fmt.Fprintf(&hint, "Reference it: %s\n", libraries[0])
	default:
		fmt.Fprintf(&hint, "Reference its packages: %d projects under %s\n", len(libraries), m.outputDirFor(m.options.mainModulePath))
	}

	where := ""

	if target := m.options.targetPlatform; target != "" && target != runtime.GOOS+"/"+runtime.GOARCH {
		where = " on " + target
	}

	if len(programs) == 1 {
		fmt.Fprintf(&hint, "Run it%s: %s\n", where, runCommand(programs[0]))
	} else if len(programs) > 1 {
		fmt.Fprintf(&hint, "Run one of the programs%s:\n", where)

		for i, program := range programs {
			if i == runHintPrograms {
				fmt.Fprintf(&hint, "  and %d more\n", len(programs)-i)
				break
			}

			fmt.Fprintf(&hint, "  %s\n", runCommand(program))
		}
	}

	if hint.Len() == 0 {
		return ""
	}

	return "\n" + hint.String()
}

// runCommand is the command that builds and starts the program in folder, in the words of every shell.
func runCommand(folder string) string {
	if strings.ContainsAny(folder, " ()&;'") {
		folder = `"` + folder + `"`
	}

	return "dotnet run --project " + folder
}

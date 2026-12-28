// asmStubSummary.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"sort"
	"strings"
)

// The functions a run converts to stubs (GO2CS2012, reportAsmStub), named once more at the end of the run. Each warning
// stands where its package converts, in the middle of a log of hundreds of lines, and the build after it is clean: fzf's
// three stood at line 38 of its log, and the program then stopped at every start.

// asmStubSummaryNames is how many functions of one package the summary names; the warnings have them all.
const asmStubSummaryNames = 5

// asmStubsPending holds the stubs since the last summary, by package; asmStubsRecorded every one of the run. A package
// converts more than once in a run (its test variants, several -platforms), and a function is named once.
var (
	asmStubsPending  = map[string][]string{}
	asmStubsRecorded = map[string]bool{}
)

// recordAsmStub keeps one stub for the summary.
func recordAsmStub(packagePath, name string) {
	key := packagePath + "." + name

	if asmStubsRecorded[key] {
		return
	}

	asmStubsRecorded[key] = true
	asmStubsPending[packagePath] = append(asmStubsPending[packagePath], name)
}

// takeAsmStubSummary is the summary of the stubs recorded since the last call, empty when there are none.
func takeAsmStubSummary() string {
	if len(asmStubsPending) == 0 {
		return ""
	}

	packagePaths := make([]string, 0, len(asmStubsPending))
	total := 0

	for packagePath, names := range asmStubsPending {
		packagePaths = append(packagePaths, packagePath)
		total += len(names)
	}

	sort.Strings(packagePaths)

	var summary strings.Builder

	// The code is in the text: a constant with a use beside the warning calls is an error to TestGo2csDiagnosticCodeRegistry.
	fmt.Fprintf(&summary, "\nFunctions with no Go body: %d (warning GO2CS2012). The program builds, and stops with NotImplementedException\n"+
		"when it calls one of them; if a package calls one while it initializes, the program stops at every start.\n"+
		"One that is never called does no harm. What to do: https://go2cs.net/DiagnosticCodes.html\n",
		total)

	for _, packagePath := range packagePaths {
		names := asmStubsPending[packagePath]
		sort.Strings(names)

		more := ""

		if len(names) > asmStubSummaryNames {
			more = fmt.Sprintf(" and %d more", len(names)-asmStubSummaryNames)
			names = names[:asmStubSummaryNames]
		}

		fmt.Fprintf(&summary, "  %s: %s%s\n", packagePath, strings.Join(names, ", "), more)
	}

	asmStubsPending = map[string][]string{}

	return summary.String()
}

// finishRun ends a -recurse run: the summary is its last output, whether or not a package was refused or failed.
func (m *ModuleConverter) finishRun() error {
	fmt.Print(takeAsmStubSummary() + m.takePortableOffers() + m.unknownPortableNames())

	return m.runError()
}

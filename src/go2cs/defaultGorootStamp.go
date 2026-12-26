// defaultGorootStamp.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import "strings"

// The Go installation a program was built with (cmd/go's -X=runtime.defaultGOROOT). A `go build` without -trimpath
// records it in the program, and runtime.GOROOT() answers it when the environment sets no GOROOT; time.LoadLocation
// finds lib/time/zoneinfo.zip through it on Windows, which has no zone files of its own. A conversion records what
// `go build -trimpath` does by default, so only -trimpath=false stamps it, on the entry assembly, as
// [assembly: go.GoDefaultGoroot("...")].

// msbuildEscapes writes the characters MSBuild gives a meaning in a project file's value as their escapes, so that a
// directory reaches the attribute as it is spelled.
var msbuildEscapes = strings.NewReplacer("%", "%25", "$", "%24", "@", "%40", ";", "%3B")

// recordedDefaultGoroot is the GOROOT a program of this conversion records: the one it was converted with under
// -trimpath=false, and "" by default.
func recordedDefaultGoroot(options Options) string {
	if !options.noTrimPath {
		return ""
	}

	return strings.TrimSpace(options.goRoot)
}

// stampDefaultGorootProject adds the recorded GOROOT to a program's project file as an MSBuild AssemblyAttribute item
// (the SDK generates the [assembly: ...] line from it). A no-op for "".
func stampDefaultGorootProject(projectFileName string, value string) error {
	if value == "" {
		return nil
	}

	item := "  <ItemGroup>\r\n" +
		"    <!-- The Go installation of this -trimpath=false conversion: runtime.GOROOT() without a GOROOT variable. -->\r\n" +
		"    <AssemblyAttribute Include=\"go.GoDefaultGorootAttribute\">\r\n" +
		"      <_Parameter1>" + escapeXMLAttributeValue(msbuildEscapes.Replace(value)) + "</_Parameter1>\r\n" +
		"    </AssemblyAttribute>\r\n" +
		"  </ItemGroup>\r\n\r\n"

	return insertProjectItem(projectFileName, item)
}

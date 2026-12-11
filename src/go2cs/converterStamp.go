// converterStamp.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go2cs/internal/releasestamp"
)

// releaseBuild is "true" only in a release build of go2cs. The release builders link it at the release's
// record commit -- `go build -ldflags "-X main.releaseBuild=true"` in pack-go2cs-tool.ps1, release-binaries.yml
// and the nugetgo repack -- and each of them refuses a binary whose go2cs.release is not the release, so a
// release build that forgot the flag fails there, loudly. Every other build of this source, `go build` and
// `go install` included, is a development build of the NEXT release.
var releaseBuild string

// converterStamp is the go2cs release this converter is: corpusRelease() for a release build, and the
// development stamp of the next release otherwise (releasestamp.DevelopmentStamp, e.g. 1.26.12.1-dev).
//
// Before it, a plain build of master between two releases reported the last published release, the same
// stamp as that release's own converter, and -recurse=nuget restored that release's go.* packages, which
// lack whatever golib and go2cs-gen API master's emission has gained since: the converted module failed to
// build (CS0246 variadic<> and GoFuncAttribute, CS0225, CS1955) and nothing named the cause.
func converterStamp() string {
	if releaseBuild == "true" {
		return corpusRelease()
	}

	return releasestamp.DevelopmentStamp(corpusRelease(), strings.TrimPrefix(pinnedGoVersion, "go"))
}

// goStdLibVersionEnv is the variable a rehearsal names its go.* package version in. MSBuild reads an
// environment variable as a property, so it is the same value restore uses for $(GoStdLibVersion).
const goStdLibVersionEnv = "GoStdLibVersion"

// developmentNuGetRefusal is the error for -recurse=nuget from a development build, or nil. Such a build's
// own release is never published, so the go.* packages a converted module would restore are an older
// release's. It converts anyway when the caller names the package version in GoStdLibVersion: a rehearsal
// against packages packed from this same tree (release-smoke, the nugetgo packs), whose caller owns that
// pairing. go2csPath, when it is a go2cs clone's src, is named in the way out; otherwise a placeholder is.
func developmentNuGetRefusal(stamp string, declared string, go2csPath string) error {
	if !strings.HasSuffix(stamp, releasestamp.DevelopmentSuffix) || strings.TrimSpace(declared) != "" {
		return nil
	}

	clone := "<clone>/src"

	if go2csPath != "" {
		if info, err := os.Stat(filepath.Join(go2csPath, "core", "golib", "golib.csproj")); err == nil && !info.IsDir() {
			clone = go2csPath
		}
	}

	return fmt.Errorf("-recurse=nuget refused: this go2cs is a development build, %s, and no go.* packages are "+
		"published for it, so a converted module would restore the packages of %s, an older release than its "+
		"emission. Either:\n"+
		"  convert against the standard library of the clone it was built from:\n"+
		"    go2cs -recurse -go2cspath %s <module_dir> <output_dir>\n"+
		"  or install the released converter, whose packages are published:\n"+
		"    dotnet tool install -g go2cs\n"+
		"A rehearsal against go.* packages packed from this tree names their version in the %s environment "+
		"variable.", stamp, corpusRelease(), clone, goStdLibVersionEnv)
}

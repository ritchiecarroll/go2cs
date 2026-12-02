// developmentStamp_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package repoguard

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"go2cs/internal/releasestamp"
)

// Between releases, a plain build of master is a DEVELOPMENT build of the next release: its go2cs.release
// is releasestamp.DevelopmentStamp(corpus-release.txt, go.mod's go line), e.g. 1.26.11.2-dev, and only a
// release build (-ldflags "-X main.releaseBuild=true", at the record commit) reports corpus-release.txt
// (src/go2cs/converterStamp.go). Before it, master reported the last published release and -recurse=nuget
// restored that release's packages, which lack the API master's emission uses.
//
// The stamp is computed, not committed, so no step after a publish has to move it. These guards hold the
// two things the computation rests on, and the one thing that makes a release build a release build.

// The development stamp is ahead of every recorded release, and when go.mod and version.props name one Go
// release it is exactly version.props's next publish: GoStdLibVersion.(GoBuildNumber + 1). A version.props
// whose counter lags the record, or a go.mod moved to a base below the record, fails here.
func TestDevelopmentStampLeadsTheLastRelease(t *testing.T) {
	root := repoRootFromPackageDir(t)
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))

		if err != nil {
			t.Fatal(err)
		}

		return string(data)
	}

	goLine := regexp.MustCompile(`(?m)^go\s+(\S+)\s*$`).FindStringSubmatch(read("src/go2cs/go.mod"))

	if goLine == nil {
		t.Fatal("src/go2cs/go.mod has no go line")
	}

	base := goLine[1]
	published := strings.TrimSpace(read("src/go2cs/corpus-release.txt"))
	stamp := releasestamp.DevelopmentStamp(published, base)
	next, found := strings.CutSuffix(stamp, releasestamp.DevelopmentSuffix)

	if !found {
		t.Fatalf("DevelopmentStamp(%q, %q) = %q, which does not end in %q", published, base, stamp, releasestamp.DevelopmentSuffix)
	}

	newest := releasestamp.Newest(releasestamp.SnapshotsDir(root))

	// ANTI-VACUITY: this repository has recorded releases, so an empty answer is a broken reader, and every
	// stamp is "ahead" of nothing.
	if newest == "" {
		t.Fatalf("VACUOUS: no recorded release under %s", releasestamp.SnapshotsDir(root))
	}

	for _, release := range []string{newest, published} {
		if releasestamp.Compare(next, release) <= 0 {
			t.Errorf("the development stamp %s is not ahead of the recorded release %s: a development build would "+
				"claim a release that is already published (go.mod's go line %s, corpus-release.txt %s)", stamp, release, base, published)
		}
	}

	props := read("src/version.props")

	if releasestamp.StdLibVersion(props) != base {
		t.Logf("version.props names %s and go.mod %s (a hop in progress): the next-publish arithmetic is not checked",
			releasestamp.StdLibVersion(props), base)
		return
	}

	build, err := strconv.Atoi(releasestamp.BuildNumber(props))

	if err != nil {
		t.Fatalf("version.props GoBuildNumber %q is not a number", releasestamp.BuildNumber(props))
	}

	if want := base + "." + strconv.Itoa(build+1); next != want {
		t.Errorf("the development stamp is %s, but version.props's next publish is %s (GoBuildNumber %d + 1): "+
			"corpus-release.txt %s and version.props disagree about the last published build", stamp, want, build, published)
	}
}

// Every release builder links the release flag, and the converter still declares the variable it sets. A -X
// naming a variable that does not exist is silently ignored by the linker, so a rename on either side would
// otherwise turn every release build into a development build with nothing failing until release day.
func TestReleaseBuildersLinkTheReleaseFlag(t *testing.T) {
	root := repoRootFromPackageDir(t)
	const flag = "-X main.releaseBuild=true"

	stampSource, err := os.ReadFile(filepath.Join(root, "src", "go2cs", "converterStamp.go"))

	if err != nil {
		t.Fatal(err)
	}

	if !regexp.MustCompile(`(?m)^var releaseBuild string\r?$`).Match(stampSource) ||
		!strings.Contains(string(stampSource), `releaseBuild == "true"`) {
		t.Fatalf("src/go2cs/converterStamp.go no longer declares `var releaseBuild string` read as \"true\": the "+
			"release builders' %s would set nothing", flag)
	}

	for _, builder := range []string{
		"src/tools/go2cs-tool/pack-go2cs-tool.ps1",
		".github/workflows/release-binaries.yml",
		"src/tools/nugetgo/Invoke-NugetgoRepack.ps1",
	} {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(builder)))

		if err != nil {
			t.Fatal(err)
		}

		if !strings.Contains(string(data), flag) {
			t.Errorf("%s builds a release converter without %s: its binaries would report the next release's "+
				"development stamp, and its own go2cs.release check would refuse them on release day", builder, flag)
		}
	}
}

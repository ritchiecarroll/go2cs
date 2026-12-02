// stdlibTwinsDefaultOn_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package repoguard

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// M:N row 17 (2026-11-29; the owner's ruling of 2026-11-27, "Good with shipping with async twins on modules", and
// COORD's of 2026-11-29: flip the BUILD default, so the gates validate the bytes that ship). GoStdlibTwins, in
// src/core/Directory.Build.props, builds every converted standard-library package with twins. It was OFF until this
// row (row 7 piece 5, docs/phase4/DATA-mn-row7-r5.md, held off by this guard's predecessor,
// TestStdlibTwinsDefaultOff). It is now ON by default, and push-nuget.ps1 packs what that build produced, so the go.*
// packages carry their twins. By O3 (DESIGN-mn-twin-set.md) a package that ships twins keeps them.
//
// This guard pins the default to true and the one GoTwins line to the switch. A tracked build file, script or workflow
// that turned the switch OFF would ship, or validate, a standard library other than the twinned one, so none may: a
// plain arm (-p:GoStdlibTwins=false, the local fast loop BuildingGo2cs.md names) runs from the command line or an
// untracked kit.
var (
	stdlibTwinsElement    = regexp.MustCompile(`<GoStdlibTwins(\s[^>]*)?>([^<]*)</GoStdlibTwins>`)
	goTwinsTrueElement    = regexp.MustCompile(`<GoTwins>\s*true\s*</GoTwins>`)
	stdlibTwinsGroupOpen  = regexp.MustCompile(`<PropertyGroup\s+Condition="([^"]*)"\s*>`)
	xmlComment            = regexp.MustCompile(`(?s)<!--.*?-->`)
	stdlibTwinsOffInText  = regexp.MustCompile(`(?i)GoStdlibTwins\s*[=:]\s*["']?false`)
	stdlibTwinsOffElement = regexp.MustCompile(`(?i)<GoStdlibTwins(\s[^>]*)?>\s*false\s*</GoStdlibTwins>`)
	// GoTwins itself, the per-project switch GoStdlibTwins sets (row 17's review, P3 NIT 3): set false, it drops the
	// twins as surely as the switch would. GoTwinsFor and the other GoTwins* names are not it.
	goTwinsOffInText  = regexp.MustCompile(`(?i)GoTwins\s*[=:>]\s*["']?false`)
	goTwinsOffElement = regexp.MustCompile(`(?i)<GoTwins(\s[^>]*)?>\s*false\s*</GoTwins>`)
)

// turnsStdlibTwinsOff reports whether a tracked file's text turns GoStdlibTwins, or GoTwins, off: an MSBuild element
// that sets it false (comments stripped), or a script, workflow or command line that passes it false.
func turnsStdlibTwinsOff(rel, text string) bool {
	lower := strings.ToLower(rel)

	if strings.HasSuffix(lower, ".csproj") || strings.HasSuffix(lower, ".props") || strings.HasSuffix(lower, ".targets") {
		stripped := xmlComment.ReplaceAllString(text, "")
		return stdlibTwinsOffElement.MatchString(stripped) || stdlibTwinsOffInText.MatchString(stripped) ||
			goTwinsOffElement.MatchString(stripped) || goTwinsOffInText.MatchString(stripped)
	}

	return stdlibTwinsOffInText.MatchString(text) || goTwinsOffInText.MatchString(text)
}

func TestStdlibTwinsDefaultOn(t *testing.T) {
	root := repoRootFromPackageDir(t)
	propsPath := filepath.Join(root, "src", "core", "Directory.Build.props")

	raw, err := os.ReadFile(propsPath)
	if err != nil {
		t.Fatalf("cannot read %s: %v", propsPath, err)
	}

	props := xmlComment.ReplaceAllString(string(raw), "")

	elements := stdlibTwinsElement.FindAllStringSubmatch(props, -1)
	if len(elements) != 1 {
		t.Fatalf("src/core/Directory.Build.props sets <GoStdlibTwins> %d time(s); want exactly 1, its default", len(elements))
	}

	if !strings.Contains(elements[0][1], "'$(GoStdlibTwins)' == ''") {
		t.Errorf("<GoStdlibTwins> in src/core/Directory.Build.props is not a default (Condition %q); it must apply only when the property is unset", elements[0][1])
	}

	if value := strings.TrimSpace(elements[0][2]); value != "true" {
		t.Errorf("GoStdlibTwins defaults to %q in src/core/Directory.Build.props; since row 17 the standard library is built, validated and packed with twins, so it defaults to true", value)
	}

	// The one <GoTwins>true</GoTwins> there sits in a PropertyGroup conditioned on the switch being on.
	sets := goTwinsTrueElement.FindAllStringIndex(props, -1)
	if len(sets) != 1 {
		t.Fatalf("src/core/Directory.Build.props sets <GoTwins>true</GoTwins> %d time(s); want exactly 1, under GoStdlibTwins", len(sets))
	}

	opens := stdlibTwinsGroupOpen.FindAllStringSubmatchIndex(props[:sets[0][0]], -1)
	if len(opens) == 0 {
		t.Fatalf("<GoTwins>true</GoTwins> in src/core/Directory.Build.props is not inside a conditioned PropertyGroup")
	}

	last := opens[len(opens)-1]
	if condition := props[last[2]:last[3]]; !strings.Contains(condition, "'$(GoStdlibTwins)' == 'true'") {
		t.Errorf("<GoTwins>true</GoTwins> in src/core/Directory.Build.props is conditioned on %q, not on GoStdlibTwins being on", condition)
	}

	// No tracked build file, script or workflow turns it off.
	out, err := exec.Command("git", "-C", root, "ls-files", "-z").Output()
	if err != nil {
		t.Fatalf("git ls-files failed in %s: %v", root, err)
	}

	for _, rel := range strings.Split(string(out), "\x00") {
		lower := strings.ToLower(rel)

		if rel == "" || strings.HasPrefix(lower, "src/go2cs/internal/repoguard/") {
			continue
		}

		switch filepath.Ext(lower) {
		case ".csproj", ".props", ".targets", ".ps1", ".psm1", ".sh", ".bat", ".cmd", ".yml", ".yaml", ".json", ".rsp":
		default:
			continue
		}

		text, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("cannot read %s: %v", rel, err)
		}

		if turnsStdlibTwinsOff(rel, string(text)) {
			t.Errorf("%s turns GoStdlibTwins or GoTwins off; a plain standard library is a command-line or untracked arm only, since what is built is what is validated and packed", rel)
		}
	}
}

func TestStdlibTwinsScannerFires(t *testing.T) {
	cases := []struct {
		rel, text string
		want      bool
	}{
		{"x.props", "<GoStdlibTwins>false</GoStdlibTwins>", true},
		{"x.csproj", "<GoStdlibTwins Condition=\"'$(X)'=='1'\"> false </GoStdlibTwins>", true},
		{"x.props", "<!-- -p:GoStdlibTwins=false --><GoStdlibTwins>true</GoStdlibTwins>", false},
		{"push.ps1", "dotnet pack -p:GoStdlibTwins=false", true},
		{"ci.yml", "args: /p:GoStdlibTwins='false'", true},
		{"run.sh", "dotnet build -p:GoStdlibTwins=true", false},
		{"run.sh", "dotnet build -p:GoTwins=false", true},
		{"x.props", "<GoTwins>false</GoTwins>", true},
		{"x.csproj", "<GoTwins Condition=\"'$(X)'=='1'\">false</GoTwins>", true},
		{"x.props", "<!-- <GoTwins>false</GoTwins> --><GoTwins>true</GoTwins>", false},
		{"x.props", "<GoTwinsFor>false</GoTwinsFor><GoTwinsArm>false</GoTwinsArm>", false},
	}

	for _, c := range cases {
		if got := turnsStdlibTwinsOff(c.rel, c.text); got != c.want {
			t.Errorf("turnsStdlibTwinsOff(%q, %q) = %v, want %v", c.rel, c.text, got, c.want)
		}
	}
}

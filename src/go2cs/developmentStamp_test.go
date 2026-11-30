// developmentStamp_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// Between releases, master's converter is a DEVELOPMENT build of the next release, and says so. Before
// this, a plain `go build` or `go install` of master reported the last published release (1.26.11.1),
// and -recurse=nuget floated $(GoStdLibVersion) onto that release's packages, which lack the golib and
// go2cs-gen API master's emission needs: a converted module failed to build (CS0246 variadic<> and
// GoFuncAttribute, CS0225, CS1955) with nothing naming the cause. These tests run the built converter,
// as a user does, and compute what it must report from the repository's own files rather than from the
// functions under test.

// wantDevelopmentStamp is the release after the last published one, from go.mod's go line (the base a
// development build converts for) and corpus-release.txt (the last published release): the next build
// on the same base, or the first build of a base nothing has been published on yet.
func wantDevelopmentStamp(t *testing.T) string {
	t.Helper()

	goMod, err := os.ReadFile("go.mod")

	if err != nil {
		t.Fatal(err)
	}

	match := regexp.MustCompile(`(?m)^go\s+(\S+)\s*$`).FindSubmatch(goMod)

	if match == nil {
		t.Fatal("go.mod has no go line")
	}

	base := string(match[1])
	published := strings.TrimSpace(readTestFile(t, "corpus-release.txt"))
	cut := strings.LastIndex(published, ".")

	if cut < 0 {
		t.Fatalf("corpus-release.txt reads %q, not a release stamp", published)
	}

	build := 1

	if published[:cut] == base {
		n, err := strconv.Atoi(published[cut+1:])

		if err != nil {
			t.Fatalf("corpus-release.txt reads %q, not a release stamp", published)
		}

		build = n + 1
	}

	return base + "." + strconv.Itoa(build) + "-dev"
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

func reportedRelease(t *testing.T, binary string) string {
	t.Helper()

	output, err := exec.Command(binary, "-version").Output()

	if err != nil {
		t.Fatalf("%s -version: %v", binary, err)
	}

	return parseVersionReport(t, string(output))["go2cs.release"]
}

func TestDevelopmentBuildReportsTheNextRelease(t *testing.T) {
	want := wantDevelopmentStamp(t)

	if got := reportedRelease(t, driverBinary(t)); got != want {
		t.Fatalf("a plain go build of this tree reports go2cs.release=%s; want the development stamp %s (the release "+
			"after corpus-release.txt's), so it never claims a release whose packages it does not match", got, want)
	}
}

// The control: a release build -- the one the release builders make at the record commit -- reports the
// published release corpus-release.txt names, as it always did, and converts under -recurse=nuget with no
// package version declared. The builders check -version only, so a refusal that also caught a release build
// would ship in the published tool and refuse every user's -recurse=nuget.
func TestReleaseBuildReportsThePublishedRelease(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "go2cs")

	if runtime.GOOS == "windows" {
		binary += ".exe"
	}

	build := exec.Command("go", "build", "-ldflags", "-X main.releaseBuild=true", "-o", binary, ".")

	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("release build: %v\n%s", err, output)
	}

	want := strings.TrimSpace(readTestFile(t, "corpus-release.txt"))

	if got := reportedRelease(t, binary); got != want {
		t.Fatalf("a release build reports go2cs.release=%s; want corpus-release.txt's %s", got, want)
	}

	if output, err := recurseNuGet(t, binary, ""); err != nil {
		t.Fatalf("a release build refused -recurse=nuget with no package version declared: %v\n%s", err, output)
	}
}

// developmentRecurseNuGet runs the built (development) converter with -recurse=nuget over a one-package
// module, with GoStdLibVersion removed from the environment and then set to declared when it is not empty.
func developmentRecurseNuGet(t *testing.T, declared string) (string, error) {
	t.Helper()

	return recurseNuGet(t, driverBinary(t), declared)
}

// recurseNuGet runs binary with -recurse=nuget over a one-package module, with GoStdLibVersion removed from
// the environment and then set to declared when it is not empty.
func recurseNuGet(t *testing.T, binary string, declared string) (string, error) {
	t.Helper()

	module := t.TempDir()

	for name, content := range map[string]string{
		"go.mod":  "module example.com/hello\n\ngo 1.26\n",
		"main.go": "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"hello\")\n}\n",
	} {
		if err := os.WriteFile(filepath.Join(module, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var env []string

	for _, entry := range os.Environ() {
		if name, _, _ := strings.Cut(entry, "="); !strings.EqualFold(name, "GoStdLibVersion") {
			env = append(env, entry)
		}
	}

	env = append(env, "GOWORK=off", "GOFLAGS=", "GOTOOLCHAIN=local", "GOPROXY=off")

	if declared != "" {
		env = append(env, "GoStdLibVersion="+declared)
	}

	var output bytes.Buffer
	command := exec.Command(binary, "-recurse=nuget", module, filepath.Join(t.TempDir(), "out"))
	command.Env, command.Stdout, command.Stderr = env, &output, &output
	err := command.Run()

	return output.String(), err
}

func TestDevelopmentBuildRefusesRecurseNuGet(t *testing.T) {
	output, err := developmentRecurseNuGet(t, "")

	if err == nil {
		t.Fatalf("a development build converted under -recurse=nuget with no package version declared; want a "+
			"refusal naming both ways out. Output:\n%s", output)
	}

	for _, want := range []string{wantDevelopmentStamp(t), "development build", "-recurse -go2cspath",
		"dotnet tool install -g go2cs", "GoStdLibVersion"} {
		if !strings.Contains(output, want) {
			t.Errorf("the refusal does not say %q. Output:\n%s", want, output)
		}
	}
}

// The control: a rehearsal names the package version it restores, packed from this tree, in the variable
// restore itself reads, and the development build converts.
func TestDevelopmentBuildRecursesNuGetWithADeclaredVersion(t *testing.T) {
	declared := strings.TrimSpace(readTestFile(t, "corpus-release.txt"))

	if output, err := developmentRecurseNuGet(t, declared); err != nil {
		t.Fatalf("with GoStdLibVersion=%s declared, the development build refused -recurse=nuget: %v\n%s",
			declared, err, output)
	}
}

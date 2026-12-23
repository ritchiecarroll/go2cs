// hostPlatformProps_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// src/core/GoHostPlatform.props names the platform a build of the standard library takes when none is named: the
// machine's own. The output root of a local-reference conversion reads the same file and names its platform to the
// library only when the two differ. MSBuild takes a project with a named platform and the same project without one for
// two builds, so naming the library's own default built each library twice, at once and into one folder, for a C#
// project or a solution that also reaches the library directly (src/tests/CSharpConsumer on linux: 16 MSB4018).

// evaluateHostPlatform evaluates an MSBuild file with no platform in the environment and returns the answer to the
// -getProperty / -getItem arguments given.
func evaluateHostPlatform(t *testing.T, dotnet string, project string, arguments ...string) (answer struct {
	Properties map[string]string
	Items      map[string][]map[string]string
}) {
	t.Helper()

	cmd := exec.Command(dotnet, append([]string{"msbuild", project, "-nologo"}, arguments...)...)
	cmd.Env = cgoBuildEnvironment()
	output, err := cmd.Output()

	if err != nil {
		t.Fatalf("dotnet msbuild %s %v: %v\n%s", project, arguments, err, output)
	}

	if err := json.Unmarshal(output, &answer); err != nil {
		t.Fatalf("dotnet msbuild %s %v did not answer JSON: %v\n%s", project, arguments, err, output)
	}

	return answer
}

// TestHostPlatformPropsMatchTheConverter: the machine's platform as the file reads it is the corpus flavour the
// converter gives this host, a project of the library takes it when nothing is named, and a named platform wins. A
// build that names its OS alone keeps the arch every project file defaults to.
func TestHostPlatformPropsMatchTheConverter(t *testing.T) {
	dotnet := requireDotnetSdk(t, "net10.0")
	flavour := corpusFlavourOf(corpusLattice(), runtime.GOOS+"/"+runtime.GOARCH)
	project := filepath.Join("..", "core", "runtime", "runtime.csproj")

	cases := []struct {
		name  string
		named []string
		want  string
	}{
		{"nothing named", nil, flavour},
		{"windows named", []string{"-p:GoTargetOS=windows"}, "windows/" + platformDefaultTargetArch},
		{"linux named", []string{"-p:GoTargetOS=linux"}, "linux/" + platformDefaultTargetArch},
		{"both named", []string{"-p:GoTargetOS=darwin", "-p:GoTargetArch=arm64"}, "darwin/arm64"},
	}

	for _, c := range cases {
		read := evaluateHostPlatform(t, dotnet, project,
			append(c.named, "-getProperty:GoTargetOS,GoTargetArch,GoHostTargetOS,GoHostTargetArch")...).Properties

		if got := read["GoTargetOS"] + "/" + read["GoTargetArch"]; got != c.want {
			t.Errorf("%s: runtime.csproj builds %s, want %s", c.name, got, c.want)
		}

		if got := read["GoHostTargetOS"] + "/" + read["GoHostTargetArch"]; got != flavour {
			t.Errorf("%s: GoHostPlatform.props reads this machine as %s, the converter as %s", c.name, got, flavour)
		}
	}
}

// TestRecurseNamesThePlatformOnlyWhenTheLibraryDefaultsToAnother evaluates the props a local-reference conversion
// writes, against a runtime root that has GoHostPlatform.props and against one that does not (an earlier release's,
// which takes windows/amd64). A reference is told the platform exactly when the library would build another.
func TestRecurseNamesThePlatformOnlyWhenTheLibraryDefaultsToAnother(t *testing.T) {
	dotnet := requireDotnetSdk(t, "net10.0")
	host := corpusFlavourOf(corpusLattice(), runtime.GOOS+"/"+runtime.GOARCH)
	hostFile, err := os.ReadFile(filepath.Join("..", "core", "GoHostPlatform.props"))

	if err != nil {
		t.Fatal(err)
	}

	for _, current := range []bool{true, false} {
		for _, target := range platformUniverse {
			root := t.TempDir()
			runtimeRoot := filepath.Join(root, "runtime")
			output := filepath.Join(root, "out")

			for _, dir := range []string{filepath.Join(runtimeRoot, "core"), output} {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
			}

			libraryDefault := "windows/amd64"

			if current {
				libraryDefault = host

				if err := os.WriteFile(filepath.Join(runtimeRoot, "core", "GoHostPlatform.props"), hostFile, 0o644); err != nil {
					t.Fatal(err)
				}
			}

			NewModuleConverter(Options{go2csPath: runtimeRoot, recurseOutputRoot: output, recurse: true, targetPlatform: target}).generateRecurseBuildFiles()

			project := filepath.Join(output, "app.csproj")
			text := "<Project Sdk=\"Microsoft.NET.Sdk\"><PropertyGroup><TargetFramework>net10.0</TargetFramework></PropertyGroup>" +
				"<ItemGroup><ProjectReference Include=\"library.csproj\" /></ItemGroup></Project>\n"

			if err := os.WriteFile(project, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}

			answer := evaluateHostPlatform(t, dotnet, project, "-p:go2csPath="+filepath.ToSlash(runtimeRoot)+"/",
				"-getProperty:GoTargetOS,GoTargetArch", "-getItem:ProjectReference")

			if got := answer.Properties["GoTargetOS"] + "/" + answer.Properties["GoTargetArch"]; got != target {
				t.Errorf("%s converted, root with the file %v: the tree builds %s", target, current, got)
			}

			if len(answer.Items["ProjectReference"]) != 1 {
				t.Fatalf("%s: want one ProjectReference, read %v", target, answer.Items["ProjectReference"])
			}

			want := ""

			if target != libraryDefault {
				want = "GoTargetOS=" + goosOfTarget(target) + ";GoTargetArch=" + archOfTarget(target)
			}

			if got := strings.TrimSpace(answer.Items["ProjectReference"][0]["AdditionalProperties"]); got != want {
				t.Errorf("%s converted, library default %s (root with the file: %v): the reference is told %q, want %q",
					target, libraryDefault, current, got, want)
			}
		}
	}
}

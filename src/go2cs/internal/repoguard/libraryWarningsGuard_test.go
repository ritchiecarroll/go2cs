// libraryWarningsGuard_test.go - Gbtc
// Copyright © 2027 The go2cs Authors. All rights reserved.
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

// golib, the generators and the standard library packages build without a warning. What holds them there is
// GoWarningsAsErrors=true (src/Directory.Build.targets), which three stages of os-matrix.yml pass to their build:
// the census, which compiles every package for its system, and golib-tests and gen-tests, which run on every push to
// master. A stage that lost the property would stay green over a new warning, so it is pinned here.
func TestHostedLibraryBuildsRefuseANewWarning(t *testing.T) {
	root := repoRootFromPackageDir(t)

	read := func(rel string) string {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("cannot read %s: %v", rel, err)
		}

		return strings.ReplaceAll(string(data), "\r\n", "\n")
	}

	targets := read("src/Directory.Build.targets")
	group := regexp.MustCompile(`(?s)<PropertyGroup Condition="'\$\(GoWarningsAsErrors\)' == 'true'[^"]*">.*?</PropertyGroup>`).FindString(targets)
	if !strings.Contains(group, "<TreatWarningsAsErrors>true</TreatWarningsAsErrors>") {
		t.Errorf("src/Directory.Build.targets does not turn GoWarningsAsErrors=true into TreatWarningsAsErrors")
	}

	workflow := read(".github/workflows/os-matrix.yml")

	for _, stage := range []string{"census", "golib-tests", "gen-tests"} {
		const next = "\n      - name: "

		at := strings.Index(workflow, "\n        if: needs.plan.outputs.stage == '"+stage+"'\n")
		if at < 0 {
			t.Errorf("os-matrix.yml has no step that runs for the stage %s alone", stage)
			continue
		}

		step := workflow[at:]
		if end := strings.Index(step, next); end >= 0 {
			step = step[:end]
		}

		if !strings.Contains(step, "-p:GoWarningsAsErrors=true") {
			t.Errorf("the %s stage builds without -p:GoWarningsAsErrors=true: a new warning in golib, a generator or the standard library would pass unseen", stage)
		}
	}
}

// A local constant that nothing uses is right in Go and a CS0219 in C#. golib's go.lib.twins.targets, which every route
// reads, takes the warning from a project the converter wrote and leaves it to golib and to a C# project of the user's
// own. In the standard library it takes the twin notices too, unless GoTwinNotices=true.
func TestAConvertedProjectIsNotWarnedOfWhatItCannotCure(t *testing.T) {
	dotnet, err := exec.LookPath("dotnet")
	if err != nil {
		t.Skip("dotnet is not on PATH; the test needs MSBuild")
	}

	root := repoRootFromPackageDir(t)
	folder := filepath.Join(root, "src", "core", "golib", "buildTransitive")

	// The mark has to be in the project files the converter writes.
	for _, template := range []string{"csproj-template.xml", "test-csproj-template.xml"} {
		text, err := os.ReadFile(filepath.Join(root, "src", "go2cs", template))
		if err != nil {
			t.Fatalf("cannot read %s: %v", template, err)
		}

		if !strings.Contains(string(text), "<Product>go2cs</Product>") {
			t.Errorf("%s no longer says <Product>go2cs</Product>, by which the rule knows a converted project", template)
		}
	}

	const notices = "GO2CS0014;GO2CS0015;GO2CS0020"

	for _, c := range []struct {
		what, file, project, properties, want string
	}{
		{"a converted program, packages", "go.lib.targets", "app", "<Product>go2cs</Product>", "CS0219"},
		{"a converted program, local references", "go.lib.twins.targets", "app", "<Product>go2cs</Product>", "CS0219"},
		{"a C# project of the user's", "go.lib.targets", "app", "<Product>MyProgram</Product>", ""},
		{"a C# project that names no product", "go.lib.targets", "app", "", ""},
		{"a library package", "go.lib.twins.targets", "io", "<Product>go2cs</Product><GoStandardLibrary>true</GoStandardLibrary>", "CS0219;" + notices},
		{"a library package, notices wanted", "go.lib.twins.targets", "io", "<Product>go2cs</Product><GoStandardLibrary>true</GoStandardLibrary><GoTwinNotices>true</GoTwinNotices>", "CS0219"},
		{"golib", "go.lib.twins.targets", "golib", "<Product>go2cs</Product><GoStandardLibrary>true</GoStandardLibrary>", notices},
	} {
		project := filepath.Join(t.TempDir(), c.project+".csproj")
		content := "<Project>\n  <PropertyGroup>" + c.properties + "<NoWarn>CS0162</NoWarn></PropertyGroup>\n  <Import Project=\"" + filepath.Join(folder, c.file) + "\" />\n</Project>\n"

		if err := os.WriteFile(project, []byte(content), 0o644); err != nil {
			t.Fatalf("cannot write the probe project: %v", err)
		}

		cmd := exec.Command(dotnet, "msbuild", project, "-getProperty:NoWarn", "-nologo")
		cmd.Env = append(os.Environ(), "DOTNET_CLI_TELEMETRY_OPTOUT=1", "DOTNET_NOLOGO=1")

		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: msbuild: %v\n%s", c.what, err, out)
		}

		// CS8981 is go.lib.targets' own, for the package aliases.
		want := "CS0162"
		if c.file == "go.lib.targets" {
			want += ";CS8981"
		}

		if c.want != "" {
			want += ";" + c.want
		}

		if got := strings.TrimSpace(string(out)); got != want {
			t.Errorf("%s: NoWarn is %s, want %s", c.what, got, want)
		}
	}
}

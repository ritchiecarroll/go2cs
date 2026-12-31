// testProjectFolders_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestProgramStartsItselfAfterItsTestsAreBuilt builds a program, its test project in the same folder, and the program
// again, below the build files of a -recurse output root. The two projects had one obj folder there, where each writes the
// apphost: the third build found its program up to date and copied the apphost of the tests, so the program's
// executable ran the tests.
func TestProgramStartsItselfAfterItsTestsAreBuilt(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds with the installed .NET SDK")
	}

	dotnet, err := exec.LookPath("dotnet")

	if err != nil {
		t.Skip("NOT RUN: no dotnet on PATH")
	}

	root := t.TempDir()
	NewModuleConverter(Options{go2csPath: root, recurseOutputRoot: root, recurse: true, nugetRefs: true}).generateRecurseBuildFiles()

	folder := filepath.Join(root, "src", "example.com", "app")
	program, tests := filepath.Join(folder, "example.com.app.csproj"), filepath.Join(folder, "example.com.app.tests.csproj")

	const body = `  <PropertyGroup>
    <OutputType>Exe</OutputType>
    <TargetFramework>net10.0</TargetFramework>
    <EnableDefaultCompileItems>false</EnableDefaultCompileItems>
`

	writeModuleFile(t, program, "<Project Sdk=\"Microsoft.NET.Sdk\">\n"+body+"    <AssemblyName>app</AssemblyName>\n  </PropertyGroup>\n"+
		"  <ItemGroup><Compile Include=\"main.cs\" /></ItemGroup>\n</Project>\n")
	writeModuleFile(t, tests, "<Project>\n  <PropertyGroup>\n    <MSBuildProjectExtensionsPath>obj/tests/</MSBuildProjectExtensionsPath>\n  </PropertyGroup>\n"+
		"  <Import Project=\"Sdk.props\" Sdk=\"Microsoft.NET.Sdk\" />\n"+body+"    <AssemblyName>app.tests</AssemblyName>\n  </PropertyGroup>\n"+
		"  <ItemGroup><Compile Include=\"main_test.cs\" /><ProjectReference Include=\"example.com.app.csproj\" /></ItemGroup>\n"+
		"  <Import Project=\"Sdk.targets\" Sdk=\"Microsoft.NET.Sdk\" />\n</Project>\n")
	writeModuleFile(t, filepath.Join(folder, "main.cs"), "static class Program { static void Main() => System.Console.WriteLine(\"program\"); }\n")
	writeModuleFile(t, filepath.Join(folder, "main_test.cs"), "static class Tests { static void Main() => System.Console.WriteLine(\"tests\"); }\n")

	// go2cs's own variables in the environment would redirect the build.
	var environment []string

	for _, variable := range os.Environ() {
		if name := strings.ToLower(strings.SplitN(variable, "=", 2)[0]); name != "go2cspath" && name != "gotargetos" && name != "gotargetarch" {
			environment = append(environment, variable)
		}
	}

	environment = append(environment, "DOTNET_CLI_TELEMETRY_OPTOUT=1", "DOTNET_NOLOGO=1", "MSBUILDDISABLENODEREUSE=1")

	run := func(name string, args ...string) string {
		t.Helper()

		cmd := exec.Command(name, args...)
		cmd.Dir = folder
		cmd.Env = environment
		output, err := cmd.CombinedOutput()

		if err != nil {
			t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, output)
		}

		return string(output)
	}

	target := func(project string) string {
		return strings.TrimSpace(run(dotnet, "msbuild", project, "-getProperty:TargetPath"))
	}

	for _, project := range []string{program, tests, program} {
		run(dotnet, "build", project, "-v:q", "-nologo", "-p:UseSharedCompilation=false")
	}

	for project, want := range map[string]string{program: "program", tests: "tests"} {
		executable := strings.TrimSuffix(target(project), ".dll")

		if runtime.GOOS == "windows" {
			executable += ".exe"
		}

		if got := strings.TrimSpace(run(executable)); got != want {
			t.Errorf("%s printed %q, want %q", executable, got, want)
		}
	}

	if filepath.Dir(target(program)) == filepath.Dir(target(tests)) {
		t.Errorf("the program and its tests are built into one folder: %s", filepath.Dir(target(program)))
	}
}

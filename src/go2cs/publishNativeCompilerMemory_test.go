// publishNativeCompilerMemory_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the memory that a Native AOT publish in a container gives the compiler (ILC): golib's go.lib.aot.targets hands
// two DOTNET_GC* variables to the ILC process through _IlcEnvironmentVariables, a private property of the ILCompiler
// package. Should the package rename it, a publish says nothing and goes back to .NET's three quarters; this goes red.

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestNativeCompilerMemoryReachesTheCompiler runs the ILCompiler package's own IlcCompile target with a stand-in for ilc
// that writes down the variables it was started with, and with a file of the test's own for the container's limit.
func TestNativeCompilerMemoryReachesTheCompiler(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds with the installed .NET SDK")
	}

	if runtime.GOOS != "linux" {
		t.Skip("NOT RUN: the setting is for Linux containers alone")
	}

	dotnet, err := exec.LookPath("dotnet")

	if err != nil {
		t.Skip("NOT RUN: no dotnet on PATH")
	}

	rid, ok := hostRuntimeIdentifier(runtime.GOOS, runtime.GOARCH)

	if !ok {
		t.Fatalf("no .NET runtime identifier is mapped for %s/%s; add one to hostRuntimeIdentifier", runtime.GOOS, runtime.GOARCH)
	}

	targets, err := filepath.Abs(filepath.Join("..", "core", "golib", "buildTransitive", "go.lib.aot.targets"))

	if err != nil {
		t.Fatal(err)
	}

	root := t.TempDir()
	project := filepath.Join(root, "app", "app.csproj")
	limitFile := filepath.Join(root, "memory.max")
	started := filepath.Join(root, "started.txt")
	tools := filepath.Join(root, "tools")

	writeModuleFile(t, project, "<Project Sdk=\"Microsoft.NET.Sdk\">\n  <PropertyGroup>\n    <OutputType>Exe</OutputType>\n"+
		"    <TargetFramework>net10.0</TargetFramework>\n    <PublishAot>true</PublishAot>\n    <SelfContained>true</SelfContained>\n    <RuntimeIdentifier>"+rid+"</RuntimeIdentifier>\n"+
		"  </PropertyGroup>\n  <Import Project=\""+targets+"\" />\n</Project>\n")
	writeModuleFile(t, filepath.Join(root, "app", "Program.cs"), "System.Console.WriteLine();\n")
	writeModuleFile(t, filepath.Join(tools, "ilc"), "#!/bin/sh\nenv | grep '^DOTNET_GC' | sort > '"+started+"'\n")

	if err := os.Chmod(filepath.Join(tools, "ilc"), 0o755); err != nil {
		t.Fatal(err)
	}

	var environment []string

	for _, variable := range os.Environ() {
		if !strings.HasPrefix(variable, "DOTNET_GC") {
			environment = append(environment, variable)
		}
	}

	environment = append(environment, "DOTNET_CLI_TELEMETRY_OPTOUT=1", "DOTNET_NOLOGO=1", "MSBUILDDISABLENODEREUSE=1")

	arms := []struct {
		name, limit string
		variables   []string // the user's own
		args        []string
		want        string
		said        bool
	}{
		{"8 GB leaves 1.7 GB", "8589934592", nil, nil, "DOTNET_GCConserveMemory=9 DOTNET_GCHeapHardLimitPercent=50", true},
		{"16 GB stops at 90 percent", "17179869184", nil, nil, "DOTNET_GCConserveMemory=9 DOTNET_GCHeapHardLimitPercent=5A", true},
		{"no limit, cgroup v2", "max", nil, nil, "", false},
		{"no limit, cgroup v1", "9223372036854771712", nil, nil, "", false},
		{"2 GB, where .NET's own share is more", "2147483648", nil, nil, "", false},
		{"the user's limit", "8589934592", []string{"DOTNET_GCHeapHardLimit=500000000"}, nil, "DOTNET_GCConserveMemory=9 DOTNET_GCHeapHardLimit=500000000", true},
		{"the user's percent", "8589934592", []string{"DOTNET_GCHeapHardLimitPercent=4B"}, nil, "DOTNET_GCConserveMemory=9 DOTNET_GCHeapHardLimitPercent=4B", true},
		{"the user's compacting", "8589934592", []string{"DOTNET_GCConserveMemory=5"}, nil, "DOTNET_GCConserveMemory=5 DOTNET_GCHeapHardLimitPercent=50", true},
		{"both the user's", "8589934592", []string{"DOTNET_GCConserveMemory=5", "DOTNET_GCHeapHardLimitPercent=4B"}, nil, "DOTNET_GCConserveMemory=5 DOTNET_GCHeapHardLimitPercent=4B", false},
		{"turned off", "8589934592", nil, []string{"-p:GoNativeCompilerMemory=false"}, "", false},
	}

	for i, arm := range arms {
		writeModuleFile(t, limitFile, arm.limit+"\n")
		os.Remove(started)

		args := []string{"msbuild", project, "-t:IlcCompile", "-p:Configuration=Release", "-p:IlcToolsPath=" + tools, "-p:_GoContainerLimitFile=" + limitFile,
			"-nologo", "-verbosity:minimal", "-nodeReuse:false"}

		if i == 0 {
			args = append(args, "-restore")
		}

		cmd := exec.Command(dotnet, append(args, arm.args...)...)
		cmd.Dir = root
		cmd.Env = append(append([]string{}, environment...), arm.variables...)
		output, err := cmd.CombinedOutput()

		if err != nil {
			t.Fatalf("%s: `dotnet %s` failed: %v\n%s", arm.name, strings.Join(args, " "), err, lastLines(string(output), 25))
		}

		read, err := os.ReadFile(started)

		if err != nil {
			t.Fatalf("%s: the stand-in for ilc was not started: %v\n%s", arm.name, err, lastLines(string(output), 25))
		}

		if got := strings.Join(strings.Fields(string(read)), " "); got != arm.want {
			t.Errorf("%s: ilc was started with %q, want %q; has the ILCompiler package renamed _IlcEnvironmentVariables?", arm.name, got, arm.want)
		}

		lines := strings.Count(string(output), "go2cs: this container's memory limit is")

		if want := map[bool]int{true: 1}[arm.said]; lines != want {
			t.Errorf("%s: the build named the setting %d time(s), want %d\n%s", arm.name, lines, want, lastLines(string(output), 25))
		}
	}
}

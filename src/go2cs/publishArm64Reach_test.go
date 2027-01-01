// publishArm64Reach_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the check of golib's go.lib.aot.targets that stops a Native AOT publish for Linux or Windows on Arm64 where the
// program's code is over 128 MiB, which .NET 10's compiler gets wrong without a word (issue 233). The object files here
// are headers alone: the check reads no more of them.

package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const (
	mebibyte             = 1 << 20
	diagnosticArm64Reach = "GO2CS3007" // go.lib.aot.targets registers it
)

// elfObject is an ELF object file of one section with that name and size, and its table of names.
func elfObject(section string, size uint64) []byte {
	names := "\x00" + section + "\x00.shstrtab\x00"
	file := make([]byte, 64+3*64)
	copy(file, "\x7fELF\x02\x01\x01")
	binary.LittleEndian.PutUint64(file[40:], 64)
	binary.LittleEndian.PutUint16(file[58:], 64)
	binary.LittleEndian.PutUint16(file[60:], 3)
	binary.LittleEndian.PutUint16(file[62:], 2)
	binary.LittleEndian.PutUint32(file[128:], 1)
	binary.LittleEndian.PutUint64(file[128+32:], size)
	binary.LittleEndian.PutUint32(file[192:], uint32(len(section)+2))
	binary.LittleEndian.PutUint64(file[192+24:], uint64(len(file)))
	binary.LittleEndian.PutUint64(file[192+32:], uint64(len(names)))

	return append(file, names...)
}

// coffObject is the same as a COFF object file, in the form for many sections that ilc writes (bigobj) or the plain one.
func coffObject(section string, size uint32, big bool) []byte {
	header := make([]byte, 20)
	binary.LittleEndian.PutUint16(header[0:], 0xAA64)
	binary.LittleEndian.PutUint16(header[2:], 1)
	binary.LittleEndian.PutUint32(header[8:], 20+40)

	if big {
		header = make([]byte, 56)
		binary.LittleEndian.PutUint16(header[2:], 0xFFFF)
		binary.LittleEndian.PutUint16(header[4:], 2)
		binary.LittleEndian.PutUint16(header[6:], 0xAA64)
		binary.LittleEndian.PutUint32(header[44:], 1)
		binary.LittleEndian.PutUint32(header[48:], 56+40)
	}

	row := make([]byte, 40)
	copy(row, "/4")
	binary.LittleEndian.PutUint32(row[16:], size)

	names := binary.LittleEndian.AppendUint32(nil, uint32(4+len(section)+1))

	return bytes.Join([][]byte{header, row, names, []byte(section + "\x00")}, nil)
}

func golibAotTargets(t *testing.T) string {
	t.Helper()

	targets, err := filepath.Abs(filepath.Join("..", "core", "golib", "buildTransitive", "go.lib.aot.targets"))

	if err != nil {
		t.Fatal(err)
	}

	return targets
}

// TestArm64PublishOverTheReachOfABranchIsRefused asks the check itself, over object files of its own.
func TestArm64PublishOverTheReachOfABranchIsRefused(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: evaluates with the installed .NET SDK")
	}

	dotnet, err := exec.LookPath("dotnet")

	if err != nil {
		t.Skip("NOT RUN: no dotnet on PATH")
	}

	root := t.TempDir()
	project := filepath.Join(root, "app.proj")
	object := filepath.Join(root, "app.o")
	writeModuleFile(t, project, "<Project>\n  <Import Project=\""+golibAotTargets(t)+"\" />\n</Project>\n")

	code, linux, windows := diagnosticArm64Reach, "__managedcode", ".managedcode$I"

	arms := []struct {
		name, rid string
		object    []byte
		arg       string
		want      []string
	}{
		{"linux, one byte over", "linux-arm64", elfObject(linux, 128*mebibyte+1), "", []string{code, "is 129 MB", "Publish without Native AOT"}},
		{"linux, exactly the limit", "linux-arm64", elfObject(linux, 128*mebibyte), "", nil},
		{"linux with musl", "linux-musl-arm64", elfObject(linux, 209*mebibyte), "", []string{code, "is 209 MB"}},
		{"windows", "win-arm64", coffObject(windows, 209*mebibyte, true), "", []string{code, "is 209 MB", "Publish without Native AOT"}},
		{"windows, the plain form", "win-arm64", coffObject(windows, 130*mebibyte, false), "", []string{code, "is 130 MB"}},
		{"windows, under the limit", "win-arm64", coffObject(windows, 119*mebibyte, true), "", nil},
		{"a large section of something else", "linux-arm64", elfObject(".debug_info", 500*mebibyte), "", nil},
		{"the relocations of the code, which are no code", "linux-arm64", elfObject(".rela__managedcode", 209*mebibyte), "", nil},
		{"macos, where the linker sees every branch", "osx-arm64", elfObject(linux, 209*mebibyte), "", nil},
		{"x64, where a branch reaches 2 GB", "linux-x64", elfObject(linux, 209*mebibyte), "", nil},
		{"the packages kept whole, not far over", "linux-arm64", elfObject(linux, 141*mebibyte), "-p:GoTrimPackages=false", []string{code, "Leave out GoTrimPackages=false first"}},
		{"the packages kept whole, far over", "linux-arm64", elfObject(linux, 209*mebibyte), "-p:GoTrimPackages=false", []string{code, " Publish without Native AOT"}},
		{"turned off", "linux-arm64", elfObject(linux, 209*mebibyte), "-p:GoArm64BranchCheck=false", nil},
	}

	for _, arm := range arms {
		if err := os.WriteFile(object, arm.object, 0o644); err != nil {
			t.Fatal(err)
		}

		args := []string{"msbuild", project, "-t:_GoArm64BranchReach", "-p:PublishAot=true", "-p:RuntimeIdentifier=" + arm.rid, "-p:NativeObject=" + object, "-nologo", "-nodeReuse:false"}

		if arm.arg != "" {
			args = append(args, arm.arg)
		}

		cmd := exec.Command(dotnet, args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "DOTNET_CLI_TELEMETRY_OPTOUT=1", "DOTNET_NOLOGO=1", "MSBUILDDISABLENODEREUSE=1")
		output, err := cmd.CombinedOutput()

		if refused := err != nil; refused != (arm.want != nil) {
			t.Errorf("%s: refused=%v, want %v\n%s", arm.name, refused, arm.want != nil, lastLines(string(output), 25))
			continue
		}

		for _, want := range arm.want {
			if !strings.Contains(string(output), want) {
				t.Errorf("%s: the build does not say %q\n%s", arm.name, want, lastLines(string(output), 25))
			}
		}
	}
}

// TestArm64ReachIsAskedBeforeTheLink runs the ILCompiler package's own LinkNative with a stand-in for ilc that leaves too
// large an object file, twice: the second time ilc's output is up to date, and the program must not be linked then either.
func TestArm64ReachIsAskedBeforeTheLink(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds with the installed .NET SDK")
	}

	if runtime.GOOS != "linux" {
		t.Skip("NOT RUN: the stand-in for ilc is a shell script")
	}

	dotnet, err := exec.LookPath("dotnet")

	if err != nil {
		t.Skip("NOT RUN: no dotnet on PATH")
	}

	rid, ok := hostRuntimeIdentifier(runtime.GOOS, runtime.GOARCH)

	if !ok {
		t.Fatalf("no .NET runtime identifier is mapped for %s/%s; add one to hostRuntimeIdentifier", runtime.GOOS, runtime.GOARCH)
	}

	root := t.TempDir()
	project := filepath.Join(root, "app", "app.csproj")
	object := filepath.Join(root, "large.o")
	tools := filepath.Join(root, "tools")

	writeModuleFile(t, project, "<Project Sdk=\"Microsoft.NET.Sdk\">\n  <PropertyGroup>\n    <OutputType>Exe</OutputType>\n"+
		"    <TargetFramework>net10.0</TargetFramework>\n    <PublishAot>true</PublishAot>\n    <SelfContained>true</SelfContained>\n    <RuntimeIdentifier>"+rid+"</RuntimeIdentifier>\n"+
		"  </PropertyGroup>\n  <Import Project=\""+golibAotTargets(t)+"\" />\n</Project>\n")
	writeModuleFile(t, filepath.Join(root, "app", "Program.cs"), "System.Console.WriteLine();\n")
	writeModuleFile(t, filepath.Join(tools, "ilc"), "#!/bin/sh\necho STAND-IN COMPILED\ncp '"+object+"' \"$(sed -n 's/^-o:\"*\\([^\"]*\\)\"*$/\\1/p' \"${1#@}\")\"\n")

	if err := os.Chmod(filepath.Join(tools, "ilc"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(object, elfObject("__managedcode", 209*mebibyte), 0o644); err != nil {
		t.Fatal(err)
	}

	for i, compiled := range []bool{true, false} {
		// The test runs on x64 too, so it says itself that the platform is one the check is for.
		args := []string{"msbuild", project, "-t:LinkNative", "-p:Configuration=Release", "-p:IlcToolsPath=" + tools, "-p:_GoArm64LongBranchesUnchecked=true", "-nologo", "-nodeReuse:false"}

		if i == 0 {
			args = append(args, "-restore")
		}

		cmd := exec.Command(dotnet, args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "DOTNET_CLI_TELEMETRY_OPTOUT=1", "DOTNET_NOLOGO=1", "MSBUILDDISABLENODEREUSE=1")
		output, err := cmd.CombinedOutput()

		if err == nil || !strings.Contains(string(output), diagnosticArm64Reach) || strings.Contains(string(output), "MSB3073") {
			t.Errorf("run %d: want %s and nothing of a linker, got: %v\n%s", i+1, diagnosticArm64Reach, err, lastLines(string(output), 25))
		}

		if ran := strings.Contains(string(output), "STAND-IN COMPILED"); ran != compiled {
			t.Errorf("run %d: the stand-in for ilc ran=%v, want %v\n%s", i+1, ran, compiled, lastLines(string(output), 25))
		}
	}
}

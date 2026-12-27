// publishFrameworkDependent_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards `dotnet publish --self-contained false` of a converted program. The project template trims and compresses
// what it publishes (csproj-template.xml), and the SDK refuses both where the .NET runtime is not part of the
// publish: NETSDK1102 for the trim, NETSDK1176 for the compressed single file. golib's go.lib.aot.targets turns both
// off for that publish alone.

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

// TestFrameworkDependentPublishIsNotTrimmed runs the SDK's PrepareForPublish, the first target of a publish that reads
// the two properties, over the rendered project with golib's targets, and asks what the properties are after it.
func TestFrameworkDependentPublishIsNotTrimmed(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: evaluates with the installed .NET SDK")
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
	writeModuleFile(t, project, renderCsprojTemplate("Exe", "", ""))
	writeModuleFile(t, filepath.Join(root, "Directory.Build.targets"), "<Project>\n  <Import Project=\""+targets+"\" />\n</Project>\n")

	type properties struct{ PublishTrimmed, EnableCompressionInSingleFile, SelfContained string }

	arms := []struct {
		name string
		args []string
		want properties
	}{
		{"a publish without the runtime", []string{"-p:SelfContained=false"}, properties{"false", "false", "false"}},
		{"a single file without the runtime", []string{"-p:SelfContained=false", "-p:PublishSingleFile=true"}, properties{"false", "false", "false"}},
		{"a plain publish", nil, properties{"True", "true", "true"}},
		{"a single file", []string{"-p:PublishSingleFile=true"}, properties{"True", "true", "true"}},
	}

	for _, arm := range arms {
		args := append([]string{"msbuild", project, "-t:PrepareForPublish", "-getProperty:PublishTrimmed", "-getProperty:EnableCompressionInSingleFile",
			"-getProperty:SelfContained", "-p:_IsPublishing=true", "-p:RuntimeIdentifier=" + rid, "-nodeReuse:false"}, arm.args...)
		cmd := exec.Command(dotnet, args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "DOTNET_CLI_TELEMETRY_OPTOUT=1", "DOTNET_NOLOGO=1", "MSBUILDDISABLENODEREUSE=1")
		output, err := cmd.Output()

		if err != nil {
			t.Errorf("%s: `dotnet %s` failed: %v\n%s", arm.name, strings.Join(args, " "), err, lastLines(string(output), 25))
			continue
		}

		var read struct{ Properties properties }

		if err := json.Unmarshal(output, &read); err != nil {
			t.Fatalf("%s: the evaluation printed no properties: %v\n%s", arm.name, err, lastLines(string(output), 25))
		}

		if read.Properties != arm.want {
			t.Errorf("%s: PrepareForPublish left %+v, want %+v", arm.name, read.Properties, arm.want)
		}
	}
}

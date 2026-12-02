package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// stubReleasedConverter makes the installed-converter lookup answer path (and problem) for the test.
func stubReleasedConverter(t *testing.T, path, problem string) {
	t.Helper()
	previous := lookupReleasedConverter
	lookupReleasedConverter = func(string) (string, string) { return path, problem }
	t.Cleanup(func() { lookupReleasedConverter = previous })
}

// The NuGet runtime on a published release converts with that release's installed go2cs, not the clone's: the
// clone's converter is a development build of the next release, whose emission can need golib and go2cs-gen API
// the published packages lack (moretypes/24, 25 and concurrency/5, 6 failed CS0246 GoFuncAttribute; moretypes/6, 7
// and 8 failed CS1955 on array<nint>([...])).
func TestNuGetRuntimeConvertsWithTheReleasedConverter(t *testing.T) {
	stubReleasedConverter(t, "released-go2cs", "")
	runner := newPipelineRunner(t.TempDir(), pipelineOptions{nugetSource: t.TempDir(), nugetVersion: "1.26.11.1"})
	defer runner.close()

	resolved, err := runner.resolveRuntime(runtimeNuGet)
	if err != nil {
		t.Fatal(err)
	}
	if resolved.converter != "released-go2cs" || resolved.declaredVersion != "" {
		t.Fatalf("converter %q, declared %q; want the released go2cs and no declared version", resolved.converter, resolved.declaredVersion)
	}
}

func TestNuGetRuntimeRefusesWithoutTheReleasedConverter(t *testing.T) {
	stubReleasedConverter(t, "", "NuGet runtime is unavailable: install it with `dotnet tool install -g go2cs --version 1.26.11.1`")
	t.Setenv("GO2CS_NUGET_SOURCE", "")
	t.Setenv("GO2CS_NUGET_VERSION", "")
	repoRoot := t.TempDir()
	writeVersionProps(t, repoRoot)

	options := resolvePipelineOptions(repoRoot, pipelineOptions{deployedRoot: t.TempDir()})
	if options.defaultRuntime != runtimeCore {
		t.Fatalf("default runtime = %q with no released go2cs installed; want %q, not a runtime that refuses", options.defaultRuntime, runtimeCore)
	}

	runner := newPipelineRunner(repoRoot, options)
	defer runner.close()
	_, err := runner.resolveRuntime(runtimeNuGet)
	if err == nil || !strings.Contains(err.Error(), "dotnet tool install -g go2cs --version 1.26.11.1") {
		t.Fatalf("resolveRuntime(nuget) = %v; want the refusal naming the install command", err)
	}
	for _, option := range runner.runtimeOptions() {
		if option.Value == runtimeNuGet && (option.Available || !strings.Contains(option.Detail, "dotnet tool install")) {
			t.Fatalf("the NuGet option reads available=%v %q; want unavailable, naming the install command", option.Available, option.Detail)
		}
	}
}

// A prerelease is a pack of this clone: the clone's own converter converts against it, with the version declared.
func TestNuGetRuntimeDeclaresAPrereleasePack(t *testing.T) {
	stubReleasedConverter(t, "", "not consulted")
	runner := newPipelineRunner(t.TempDir(), pipelineOptions{nugetSource: t.TempDir(), nugetVersion: "1.26.11.2-local.1"})
	defer runner.close()

	resolved, err := runner.resolveRuntime(runtimeNuGet)
	if err != nil {
		t.Fatal(err)
	}
	if resolved.converter != "" || resolved.declaredVersion != "1.26.11.2-local.1" {
		t.Fatalf("converter %q, declared %q; want the clone's converter with the pack's version declared", resolved.converter, resolved.declaredVersion)
	}
}

func TestFindReleasedConverterLooksOnPathAndNamesTheInstallCommand(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in converter is a shell script")
	}
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	t.Setenv("HOME", t.TempDir())

	if path, problem := findReleasedConverter("1.26.11.1"); path != "" ||
		!strings.Contains(problem, "no go2cs is on PATH or in the dotnet tools folder") ||
		!strings.Contains(problem, "dotnet tool install -g go2cs --version 1.26.11.1") {
		t.Fatalf("with nothing installed: %q, %q", path, problem)
	}

	stand := filepath.Join(bin, "go2cs")
	if err := os.WriteFile(stand, []byte("#!/bin/sh\necho go2cs.release=1.26.11.2-dev\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if path, problem := findReleasedConverter("1.26.11.1"); path != "" || !strings.Contains(problem, stand+" reports 1.26.11.2-dev") {
		t.Fatalf("with a development build on PATH: %q, %q", path, problem)
	}

	if err := os.WriteFile(stand, []byte("#!/bin/sh\necho go2cs.release=1.26.11.1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if path, problem := findReleasedConverter("1.26.11.1"); path != stand {
		t.Fatalf("with the release on PATH: %q, %q; want %s", path, problem, stand)
	}
}

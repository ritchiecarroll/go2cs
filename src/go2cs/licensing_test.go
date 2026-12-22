// licensing_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"
)

func TestLicensingEmissionCompatibility(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	sourceDir := filepath.Join(root, "app")
	out := filepath.Join(root, "out")
	writeModuleFile(t, filepath.Join(sourceDir, "go.mod"), "module example.com/app\n\ngo 1.23\n")
	const notice = "// Copyright 2020 Example Author.\n// SPDX-License-Identifier: BSD-3-Clause\n\n"
	writeModuleFile(t, filepath.Join(sourceDir, "main.go"), notice+"// Package main does a thing.\npackage main\nfunc main() {}\n")
	writeModuleFile(t, filepath.Join(sourceDir, "other.go"), "package main\nfunc other() {}\n")
	options := Options{goRoot: runtime.GOROOT(), goPath: build.Default.GOPATH,
		go2csPath: filepath.Join(root, "runtime"), targetPlatform: runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces: 4, preferVarDecl: true, useChannelOperators: true}
	convert := func() string {
		t.Helper()
		if err := processConversion(sourceDir, true, out, options); err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(readGenerated(t, filepath.Join(out, "main.cs")), "\r\n", "\n")
	}
	baseline := convert()
	if strings.Contains(baseline, "Converted from Go source:") || strings.Count(baseline, "Copyright 2020 Example Author.") != 1 {
		t.Fatal(baseline)
	}
	// An APPLICATION project resolves the template's license marker too -- a resolver keyed on the
	// library output type alone leaves the raw placeholder comment in every Exe csproj -- and takes
	// the local-LICENSE form: no warning, nothing packed.
	projects, err := filepath.Glob(filepath.Join(out, "*.csproj"))
	if err != nil || len(projects) != 1 {
		t.Fatalf("expected one application project: %v (%v)", projects, err)
	}
	if project := readGenerated(t, projects[0]); strings.Contains(project, packageLicenseMarker) || !strings.Contains(project, `<PackageLicenseFile Condition="Exists('$(MSBuildProjectDirectory)/LICENSE')">LICENSE</PackageLicenseFile>`) {
		t.Fatalf("application project license metadata: %s", project)
	}
	if got := convert(); got != baseline {
		t.Fatal("reconversion changed default output")
	}
	options.includeComments = true
	commented := convert()
	if strings.Count(commented, "Copyright 2020 Example Author.") != 1 {
		t.Fatalf("-comments duplicated/dropped notices: %s", commented)
	}
	options.includeComments = false

	// The notice is its own comment group after the upstream notices: upstream's stay first, then a blank line,
	// the notice and a blank line, and nothing else in the file changes.
	options.provenance = true
	provenance := sourceProvenance(filepath.Join(sourceDir, "main.go"), options, "\n")
	if !strings.HasPrefix(provenance, "// Converted from Go source: \"main.go\" in module example.com/app.\n") {
		t.Fatalf("provenance for the main module: %q", provenance)
	}
	const carried = "// Copyright 2020 Example Author.\n// SPDX-License-Identifier: BSD-3-Clause\n\n"
	if !strings.HasPrefix(baseline, carried) {
		t.Fatalf("the upstream notice no longer leads the default output: %s", baseline)
	}
	if got, want := convert(), carried+provenance+"\n"+strings.TrimPrefix(baseline, carried); got != want {
		t.Fatalf("provenance without -comments:\n%s\nwant:\n%s", got, want)
	}
	// With -comments the notice stays out of the package doc comment.
	options.includeComments = true
	if got, want := convert(), strings.Replace(commented, carried, carried+provenance+"\n", 1); got != want || !strings.Contains(got, provenance+"\n// Package main does a thing.") {
		t.Fatalf("provenance with -comments:\n%s\nwant:\n%s", got, want)
	}
	// A file with no upstream notice starts with go2cs's.
	other := strings.ReplaceAll(readGenerated(t, filepath.Join(out, "other.cs")), "\r\n", "\n")
	if want := sourceProvenance(filepath.Join(sourceDir, "other.go"), options, "\n") + "\n"; !strings.HasPrefix(other, want) {
		t.Fatalf("a file with no upstream notice:\n%s\nwant it to start with:\n%s", other, want)
	}
}

func TestLicensingNoticePreservation(t *testing.T) {
	source := "// Copyright 2009 The Go Authors.\n// BSD-style license in LICENSE.\n\n/* Copyright 2020 Another Author.\nSPDX-License-Identifier: MIT */\n\npackage example\n"
	file, err := parser.ParseFile(token.NewFileSet(), "example.go", source, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	got := sourceLicenseNotices(file, "\n")
	for _, want := range []string{"Copyright 2009 The Go Authors.", "BSD-style license in LICENSE.", "Copyright 2020 Another Author.", "SPDX-License-Identifier: MIT"} {
		if strings.Count(got, want) != 1 {
			t.Errorf("notice missing or duplicated: %q in %q", want, got)
		}
	}
	unknown, err := parser.ParseFile(token.NewFileSet(), "unknown.go", "// Package example demonstrates something.\npackage example\n", parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	if got := sourceLicenseNotices(unknown, "\n"); got != "" {
		t.Fatalf("unknown license was inferred: %q", got)
	}
}

// -provenance writes a two-line notice: the Go file's path relative to its own root and the module or standard
// library it came from, then that go2cs changed it by converting it, with go2cs's release. Never an absolute path,
// and never a word a license-header reader would take for a license.
func TestLicensingProvenanceDefaultAndPortable(t *testing.T) {
	modified := "// Modified from the original by conversion to C# with go2cs " + corpusRelease() + ".\n"
	root := t.TempDir()
	writeModuleFile(t, filepath.Join(root, "VERSION"), "go1.26.10\ntime 2026-01-01T00:00:00Z\n")
	source := filepath.Join(root, "src", "sync", "mutex.go")
	if got := sourceProvenance(source, Options{}, "\n"); got != "" {
		t.Fatalf("default output changed: %q", got)
	}
	options := Options{goRoot: root, provenance: true}
	want := "// Converted from Go source: \"src/sync/mutex.go\" in the Go standard library, go1.26.10.\n" + modified
	if got := sourceProvenance(source, options, "\n"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	otherRoot := t.TempDir()
	writeModuleFile(t, filepath.Join(otherRoot, "VERSION"), "go1.26.10\n")
	options.goRoot = otherRoot
	if got := sourceProvenance(filepath.Join(otherRoot, "src", "sync", "mutex.go"), options, "\n"); got != want {
		t.Fatalf("machine-dependent provenance: %q", got)
	}
	if got := sourceProvenance(filepath.Join(otherRoot, "src", "sync", "mutex.go"), options, "\r\n"); got != strings.ReplaceAll(want, "\n", "\r\n") {
		t.Fatalf("CRLF output: %q", got)
	}
	// A GOROOT whose release cannot be read still names the standard library.
	options.goRoot = t.TempDir()
	if got := sourceProvenance(filepath.Join(options.goRoot, "src", "sync", "mutex.go"), options, "\n"); got != "// Converted from Go source: \"src/sync/mutex.go\" in the Go standard library.\n"+modified {
		t.Fatal(got)
	}
	// Under no module and no GOROOT, the file name is the only portable fact.
	loose := filepath.Join(t.TempDir(), "mutex.go")
	if licenseModuleRoot(filepath.Dir(loose)) != "" {
		t.Skip("a go.mod above the temp directory; the bare-name case cannot be built here")
	}
	if got := sourceProvenance(loose, Options{provenance: true}, "\n"); got != "// Converted from Go source: \"mutex.go\".\n"+modified {
		t.Fatal(got)
	}
	for _, word := range []string{"copyright", "license", "spdx"} {
		if strings.Contains(strings.ToLower(want), word) {
			t.Fatalf("the notice contains %q, which a license-header reader would take for a license", word)
		}
	}
}

// The path is relative to the file's OWN module root: the main module checked out from source is named by path,
// and a dependency in the module cache by path@version, where the old form fell back to the bare file name.
func TestLicensingProvenanceNamesTheFilesOwnModule(t *testing.T) {
	modified := "// Modified from the original by conversion to C# with go2cs " + corpusRelease() + ".\n"
	root := t.TempDir()
	app := filepath.Join(root, "app")
	writeModuleFile(t, filepath.Join(app, "go.mod"), "module example.com/app\n\ngo 1.23\n")
	options := Options{goRoot: t.TempDir(), mainModuleDir: app, provenance: true}
	if got := sourceProvenance(filepath.Join(app, "cmd", "tool", "main.go"), options, "\n"); got != "// Converted from Go source: \"cmd/tool/main.go\" in module example.com/app.\n"+modified {
		t.Fatal(got)
	}

	cache := filepath.Join(root, "mod")
	previous := goModCache
	goModCache = cache
	t.Cleanup(func() { goModCache = previous })
	cobra := filepath.Join(cache, "github.com", "spf13", "cobra@v1.10.2")
	writeModuleFile(t, filepath.Join(cobra, "go.mod"), "module github.com/spf13/cobra\n\ngo 1.15\n")
	if got := sourceProvenance(filepath.Join(cobra, "doc", "md_docs.go"), options, "\n"); got != "// Converted from Go source: \"doc/md_docs.go\" in module github.com/spf13/cobra@v1.10.2.\n"+modified {
		t.Fatal(got)
	}
	// A module path with an upper-case letter is escaped in the cache directory, never in the notice.
	burnt := filepath.Join(cache, "github.com", "!burnt!sushi", "toml@v1.4.0")
	writeModuleFile(t, filepath.Join(burnt, "go.mod"), "module github.com/BurntSushi/toml\n")
	if got := sourceProvenance(filepath.Join(burnt, "decode.go"), options, "\n"); got != "// Converted from Go source: \"decode.go\" in module github.com/BurntSushi/toml@v1.4.0.\n"+modified {
		t.Fatal(got)
	}
}

func TestLicensingPackageAndReadme(t *testing.T) {
	root := t.TempDir()
	output := filepath.Join(root, "core", "sync")
	writeModuleFile(t, filepath.Join(root, "core", "LICENSE"), "Upstream BSD terms retained exactly\n")
	if err := os.MkdirAll(output, 0755); err != nil {
		t.Fatal(err)
	}
	options := Options{go2csPath: root, convertStdLib: true}
	template := []byte("<Project><PropertyGroup><!-- GO2CS:PACKAGE-LICENSE --></PropertyGroup></Project>")
	convert := func(o Options) string {
		t.Helper()
		got, err := licenseConvertedProject(template, filepath.Join(output, "sync.csproj"), o)
		if err != nil {
			t.Fatal(err)
		}
		return string(got)
	}
	got := convert(options)
	if !strings.Contains(got, `Include="../LICENSE"`) || !strings.Contains(got, "<PackageLicenseFile>LICENSE</PackageLicenseFile>") {
		t.Fatal(got)
	}
	if again := convert(options); again != got {
		t.Fatal("reconversion changed metadata")
	}
	for _, name := range []string{"LICENSE", "NOTICE", "AUTHORS"} {
		if _, err := os.Stat(filepath.Join(output, name)); !os.IsNotExist(err) {
			t.Fatalf("conversion created %s: %v", name, err)
		}
	}
	writeModuleFile(t, filepath.Join(output, "manual.cs"), "// SPDX-License-Identifier: BSD-3-Clause\n")
	withManual := convert(options)
	if withManual != got {
		t.Fatal("handwritten standard-library additions changed license packaging")
	}
	if strings.Contains(withManual, "Go2csAuthorsFile") || strings.Contains(withManual, "ValidateGo2csAuthors") {
		t.Fatal("author discovery returned")
	}
	writeModuleFile(t, filepath.Join(output, "LICENSE"), "Custom local terms")
	local := convert(options)
	if !strings.Contains(local, `Condition="!Exists('$(MSBuildProjectDirectory)/LICENSE')"`) {
		t.Fatal("shared license does not defer to local file")
	}
	contents, _ := os.ReadFile(filepath.Join(output, "LICENSE"))
	if string(contents) != "Custom local terms" {
		t.Fatal("local license was overwritten")
	}
	if err := writeReadmeFile(output, "sync", "", "", "", options); err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile(filepath.Join(output, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Copyright 2009 The Go Authors.", "Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README)."} {
		if !strings.Contains(string(readme), want) {
			t.Errorf("README lacks %s", want)
		}
	}
	if strings.Contains(string(readme), "conversion itself") || strings.Contains(string(readme), "AGPL") {
		t.Fatal(string(readme))
	}
}

func TestLicensingExpressionAndUnknownInput(t *testing.T) {
	output := t.TempDir()
	template := []byte("<Project><PropertyGroup><!-- GO2CS:PACKAGE-LICENSE --></PropertyGroup></Project>")
	unknown, err := licenseConvertedProject(template, filepath.Join(output, "app.csproj"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(unknown), "PackageLicenseExpression") || !strings.Contains(string(unknown), `Condition="Exists('$(MSBuildProjectDirectory)/LICENSE')"`) {
		t.Fatal(string(unknown))
	}
	for _, template := range [][]byte{template, []byte("<Project><PropertyGroup><PackageLicenseFile>LICENSE</PackageLicenseFile><PackageLicenseExpression>MIT</PackageLicenseExpression></PropertyGroup></Project>")} {
		got, err := licenseConvertedProject(template, filepath.Join(output, "app.csproj"), Options{licenseExpression: "BSD-3-Clause OR MIT"})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(got), "PackageLicenseFile") || strings.Count(string(got), "<PackageLicenseExpression>") != 1 || !strings.Contains(string(got), ">BSD-3-Clause OR MIT<") {
			t.Fatal(string(got))
		}
	}
	if _, err := licenseConvertedProject(template, filepath.Join(output, "app.csproj"), Options{licenseExpression: "$(UnsafeProperty)"}); err == nil {
		t.Fatal("accepted MSBuild expansion instead of SPDX expression")
	}
	custom := []byte("<Project><PackageLicenseExpression>Apache-2.0</PackageLicenseExpression></Project>")
	got, err := licenseConvertedProject(custom, filepath.Join(output, "app.csproj"), Options{})
	if err != nil || string(got) != string(custom) {
		t.Fatal("custom license changed without an override")
	}
}

func TestLicensingCoreLicenseCopyright(t *testing.T) {
	// A -stdlib regeneration copies GOROOT's LICENSE into core/ and inserts the go2cs Authors line
	// after the upstream copyright line; the committed file must be exactly what that produces, or
	// the next regeneration silently reverts a hand edit every corpus package packs.
	upstream := "Copyright (c) 2009 The Go Authors. All rights reserved.\n\nRedistribution and use ...\n"
	want := "Copyright (c) 2009 The Go Authors. All rights reserved.\n" + go2csCopyrightLine + "\n\nRedistribution and use ...\n"
	if got := string(withGo2csCopyright([]byte(upstream))); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := string(withGo2csCopyright([]byte(want))); got != want {
		t.Fatal("second application changed the file")
	}
	crlf := strings.ReplaceAll(upstream, "\n", "\r\n")
	if got := string(withGo2csCopyright([]byte(crlf))); got != strings.ReplaceAll(want, "\n", "\r\n") {
		t.Fatalf("CRLF input lost its line endings: %q", got)
	}
	if got := withGo2csCopyright([]byte("no newline at all")); string(got) != "no newline at all" {
		t.Fatalf("single-line input changed: %q", got)
	}
	committed, err := os.ReadFile("../core/LICENSE")
	if err != nil {
		t.Fatal(err)
	}
	if string(withGo2csCopyright(committed)) != string(committed) {
		t.Fatal("../core/LICENSE is not what a regeneration writes: its second line must be the go2cs copyright line")
	}
	lines := strings.SplitN(strings.ReplaceAll(string(committed), "\r\n", "\n"), "\n", 3)
	if len(lines) < 3 || !strings.HasPrefix(lines[0], "Copyright") || lines[1] != go2csCopyrightLine {
		t.Fatalf("../core/LICENSE head: %q", lines)
	}
}

func TestLicensingThirdPartyModuleLicense(t *testing.T) {
	root := t.TempDir()
	app := filepath.Join(root, "app")
	writeModuleFile(t, filepath.Join(app, "go.mod"), "module example.com/app\n")
	writeModuleFile(t, filepath.Join(app, "LICENSE"), "App terms\n")
	writeModuleFile(t, filepath.Join(app, "lib", "lib.go"), "package lib\n")
	dep := filepath.Join(root, "mod", "example.com", "dep@v1.2.0")
	writeModuleFile(t, filepath.Join(dep, "go.mod"), "module example.com/dep\n")
	writeModuleFile(t, filepath.Join(dep, "License.md"), "Upstream terms\n")
	writeModuleFile(t, filepath.Join(dep, "sub", "sub.go"), "package sub\n")
	bare := filepath.Join(root, "mod", "example.com", "bare@v0.1.0")
	writeModuleFile(t, filepath.Join(bare, "go.mod"), "module example.com/bare\n")
	writeModuleFile(t, filepath.Join(bare, "bare.go"), "package bare\n")
	template := []byte("<Project><PropertyGroup><!-- GO2CS:PACKAGE-LICENSE --></PropertyGroup></Project>")
	options := Options{mainModuleDir: app}
	convert := func(project string, sourceDir string) string {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(project), 0755); err != nil {
			t.Fatal(err)
		}
		got, err := licenseConvertedProjectFor(template, project, sourceDir, options)
		if err != nil {
			t.Fatal(err)
		}
		return string(got)
	}

	// A dependency module's own license file is copied verbatim to the converted MODULE root (once,
	// spelled as upstream spells it) and packed by relative path from every package of the module.
	depOut := filepath.Join(root, "out", "pkg", "example.com", "dep")
	got := convert(filepath.Join(depOut, "sub", "example.com.dep.sub.csproj"), filepath.Join(dep, "sub"))
	copied, err := os.ReadFile(filepath.Join(depOut, "License.md"))
	if err != nil || string(copied) != "Upstream terms\n" {
		t.Fatalf("module license not copied verbatim: %v %q", err, copied)
	}
	if !strings.Contains(got, "<PackageLicenseFile>License.md</PackageLicenseFile>") || !strings.Contains(got, `Include="../License.md" Pack="true" PackagePath="" Condition="!Exists('$(MSBuildProjectDirectory)/LICENSE')"`) {
		t.Fatal(got)
	}
	if _, err := os.Stat(filepath.Join(depOut, "sub", "License.md")); !os.IsNotExist(err) {
		t.Fatal("license copied into the package directory instead of the module root")
	}
	if again := convert(filepath.Join(depOut, "sub", "example.com.dep.sub.csproj"), filepath.Join(dep, "sub")); again != got {
		t.Fatal("reconversion changed metadata")
	}
	rootPackage := convert(filepath.Join(depOut, "example.com.dep.csproj"), dep)
	if !strings.Contains(rootPackage, `Include="License.md" Pack="true"`) {
		t.Fatal(rootPackage)
	}

	// The app's own module is the user's to license: nothing is copied, the local-LICENSE form stands.
	appOut := filepath.Join(root, "out", "src", "example.com", "app", "lib")
	got = convert(filepath.Join(appOut, "example.com.app.lib.csproj"), filepath.Join(app, "lib"))
	if strings.Contains(got, "<PackageLicenseFile>LICENSE</PackageLicenseFile>") || !strings.Contains(got, `<PackageLicenseFile Condition="Exists('$(MSBuildProjectDirectory)/LICENSE')">LICENSE</PackageLicenseFile>`) {
		t.Fatal(got)
	}
	if _, err := os.Stat(filepath.Join(root, "out", "src", "example.com", "app", "LICENSE")); !os.IsNotExist(err) {
		t.Fatal("the app module's own license was copied")
	}

	// A dependency shipping no license file stays unspecified rather than guessed.
	got = convert(filepath.Join(root, "out", "pkg", "example.com", "bare", "example.com.bare.csproj"), bare)
	if strings.Contains(got, "<PackageLicenseFile>") || !strings.Contains(got, "Condition=\"Exists(") {
		t.Fatal(got)
	}

	// Outside a -recurse conversion (no main module) nothing is copied either, and an output layout
	// that is not pkg\<module path>\<package> is left unspecified rather than guessed at.
	solo := filepath.Join(root, "solo", "example.com.dep.sub.csproj")
	if err := os.MkdirAll(filepath.Dir(solo), 0755); err != nil {
		t.Fatal(err)
	}
	noModule, err := licenseConvertedProjectFor(template, solo, filepath.Join(dep, "sub"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	wrongLayout := convert(solo, filepath.Join(dep, "sub"))
	if _, err := os.Stat(filepath.Join(root, "License.md")); !os.IsNotExist(err) || strings.Contains(string(noModule), "License.md") || strings.Contains(wrongLayout, "License.md") {
		t.Fatal("copied without a main module or into an unrecognized layout")
	}
}

// The application's own module stays unspecified (it is the user's to license), but its warning says
// what is true: a license file at the module root is named and said NOT to be packed for the
// application's own module; a module root without one keeps the general text. Nothing else moves.
func TestLicensingMainModuleLicenseWarning(t *testing.T) {
	root := t.TempDir()
	template := []byte("<Project><PropertyGroup><!-- GO2CS:PACKAGE-LICENSE --></PropertyGroup></Project>")
	convert := func(app string, project string) (string, string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(project), 0755); err != nil {
			t.Fatal(err)
		}
		var got []byte
		stderr := captureConverterStderr(t, func() {
			var err error
			if got, err = licenseConvertedProjectFor(template, project, filepath.Join(app, "lib"), Options{mainModuleDir: app}); err != nil {
				t.Fatal(err)
			}
		})
		return string(got), stderr
	}
	localForm := `<PackageLicenseFile Condition="Exists('$(MSBuildProjectDirectory)/LICENSE')">LICENSE</PackageLicenseFile>`

	licensed := filepath.Join(root, "licensed")
	writeModuleFile(t, filepath.Join(licensed, "go.mod"), "module example.com/licensed\n")
	writeModuleFile(t, filepath.Join(licensed, "License.md"), "App terms\n")
	writeModuleFile(t, filepath.Join(licensed, "lib", "lib.go"), "package lib\n")
	got, stderr := convert(licensed, filepath.Join(root, "out", "src", "example.com", "licensed", "lib", "example.com.licensed.lib.csproj"))
	if !strings.Contains(got, localForm) || strings.Contains(got, "License.md") {
		t.Fatalf("the application module's metadata moved:\n%s", got)
	}
	if !strings.Contains(stderr, "Package license is unspecified for ") ||
		!strings.Contains(stderr, "the module root's License.md is not referenced by the project") ||
		!strings.Contains(stderr, "nugetgo-pack.ps1 packs it as the package's license file when it packs this module") ||
		!strings.Contains(stderr, "for a plain dotnet pack, place it beside the project or pass -license") ||
		strings.Count(stderr, "WARNING:") != 1 {
		t.Fatalf("warning does not name the module root's license file:\n%s", stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "out", "src", "example.com", "licensed", "License.md")); !os.IsNotExist(err) {
		t.Fatal("the application module's own license was copied")
	}

	// Once per module: a second package of the same module adds no line.
	if _, again := convert(licensed, filepath.Join(root, "out", "src", "example.com", "licensed", "lib2", "example.com.licensed.lib2.csproj")); again != "" {
		t.Fatalf("warned twice for one module:\n%s", again)
	}

	bare := filepath.Join(root, "bare")
	writeModuleFile(t, filepath.Join(bare, "go.mod"), "module example.com/bare\n")
	writeModuleFile(t, filepath.Join(bare, "lib", "lib.go"), "package lib\n")
	got, stderr = convert(bare, filepath.Join(root, "out", "src", "example.com", "bare", "lib", "example.com.bare.lib.csproj"))
	if !strings.Contains(got, localForm) {
		t.Fatalf("the application module's metadata moved:\n%s", got)
	}
	if !strings.Contains(stderr, "add a LICENSE beside the project or pass -license with an SPDX expression before packing.") ||
		strings.Contains(stderr, "module root's") || strings.Count(stderr, "WARNING:") != 1 {
		t.Fatalf("a module root with no license file must keep the general warning:\n%s", stderr)
	}
}

func TestLicensingConverterHeaders(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		header := string(data)
		if len(header) > 600 {
			header = header[:600]
		}
		if !strings.Contains(header, "// SPDX-License-Identifier: AGPL-3.0-only") {
			t.Errorf("missing converter header: %s", path)
		}
		// AGPL section 7: a file covered by an additional permission carries a notice saying where
		// to find it. Every converter source file is covered by the output exception.
		if !strings.Contains(header, "// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).") {
			t.Errorf("missing output-exception notice (AGPL section 7): %s", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Every C# file of the MIT components names the project as its copyright holder and the MIT license. A header copied from an
// older template named another organization in 14 of golib's files until 2026-12-22, and ten more had none.
func TestLicensingRuntimeHeaders(t *testing.T) {
	checked := 0

	for _, dir := range []string{"../core/golib", "../core/go.arrays", "../core/go2cs", "../gen/go2cs-gen", "../gen/go2cs-arrays-gen"} {
		err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if entry.IsDir() {
				switch entry.Name() {
				case "bin", "obj", "Generated", ".vs":
					return filepath.SkipDir
				}

				return nil
			}

			if !strings.HasSuffix(path, ".cs") {
				return nil
			}

			data, err := os.ReadFile(path)

			if err != nil {
				return err
			}

			checked++
			header := string(data[:min(len(data), 1200)])

			if !strings.Contains(header, "The go2cs Authors. All rights reserved.") {
				t.Errorf("the header does not name the go2cs Authors: %s", path)
			}

			if !strings.Contains(header, "MIT-style license") && !strings.Contains(header, "SPDX-License-Identifier: MIT") {
				t.Errorf("the header does not name the MIT license: %s", path)
			}

			return nil
		})

		if err != nil {
			t.Fatal(err)
		}
	}

	if checked == 0 {
		t.Fatal("no C# file was checked: the walk no longer reaches the runtime")
	}
}

func TestLicensingPackageBoundaries(t *testing.T) {
	// The output exception the converter headers point at exists beside the AGPL text and says the
	// things the policy relies on: it is a section 7 permission, it names the embedded templates,
	// it carries the MIT grant for scaffolding, and it stops at the converter itself.
	exception, err := os.ReadFile("LICENSE-EXCEPTION")
	if err != nil {
		t.Fatalf("converter output exception missing: %v", err)
	}
	for _, want := range []string{"section 7", "embeddedTemplates.go", "MIT License", "does not apply to the Converter itself"} {
		if !strings.Contains(string(exception), want) {
			t.Errorf("LICENSE-EXCEPTION lacks %q", want)
		}
	}
	for _, dir := range []string{"../core/golib", "../core/go.arrays", "../core/go2cs", "../gen/go2cs-gen", "../gen/go2cs-arrays-gen"} {
		data, err := os.ReadFile(filepath.Join(dir, "LICENSE"))
		if err != nil || !strings.Contains(string(data), "MIT License") {
			t.Errorf("permissive component %s: missing MIT license (%v)", dir, err)
		}
	}
	err = filepath.WalkDir("../core", func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch entry.Name() {
			// go.arrays is golib's companion assembly, packed inside go.lib, and MIT like golib.
			case "bin", "obj", "Generated", ".vs", "golib", "go.arrays", "go2cs":
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(path, ".cs") {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			header := string(data[:min(len(data), 2048)])
			if strings.Contains(header, "MIT-style license") || strings.Contains(header, "SPDX-License-Identifier: MIT") {
				t.Errorf("standard-library source carries MIT instead of BSD: %s", path)
			}
			if strings.Contains(header, "The go2cs Authors") && !strings.Contains(header, "BSD-style license") && !strings.Contains(header, "SPDX-License-Identifier: BSD-3-Clause") {
				t.Errorf("project-owned standard-library source lacks BSD header: %s", path)
			}
			return nil
		}
		if !strings.HasSuffix(path, ".csproj") || strings.HasSuffix(path, ".tests.csproj") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !strings.Contains(string(data), "<PackageId>go.") {
			return nil
		}
		if !strings.Contains(string(data), "<PackageLicenseFile>LICENSE</PackageLicenseFile>") {
			t.Errorf("converted package lacks upstream license metadata: %s", path)
		}
		if strings.Contains(string(data), "LICENSES/MIT") || strings.Contains(string(data), "golib/LICENSE") {
			t.Errorf("standard-library package includes an additional MIT license: %s", path)
		}
		for _, name := range []string{"LICENSE", "NOTICE", "AUTHORS"} {
			want := `Include="` + name + `" Pack="true" PackagePath="" Condition="Exists('$(MSBuildProjectDirectory)/` + name + `')"`
			if !strings.Contains(string(data), want) {
				t.Errorf("%s lacks optional %s packing", path, name)
			}
		}
		if strings.Contains(string(data), "Go2csAuthorsFile") || strings.Contains(string(data), "ValidateGo2csAuthors") {
			t.Errorf("complex AUTHORS discovery remains in %s", path)
		}
		shared, err := filepath.Rel(filepath.Dir(path), "../core/LICENSE")
		if err != nil {
			return err
		}
		if !strings.Contains(string(data), `Include="`+filepath.ToSlash(shared)+`" Pack="true" PackagePath=""`) {
			t.Errorf("missing relative upstream license in %s", path)
		}
		// A packed standard-library README that mentions MIT at all contradicts the BSD license file
		// packed beside it. The check is a word match rather than a sentence match so that it reaches
		// the hand-owned READMEs (unsafe, testing) as well as the converter-emitted ones.
		if readme, err := os.ReadFile(filepath.Join(filepath.Dir(path), "README.md")); err == nil && regexp.MustCompile(`\bMIT\b`).MatchString(string(readme)) {
			t.Errorf("standard-library README claims MIT: %s", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// goProvenanceProblems checks one hand-written standard-library file's Go attribution header: the
// "// PROVENANCE" block under the go2cs notice that says which parts follow which Go files. A file
// with no "// PROVENANCE" text at all is not checked. A "// PROVENANCE" heading in any other shape, or the text
// with no block line, is refused, so a block the checks below cannot read never passes unread. A file with one must carry, above the block, the notice of the
// code it follows (Go's copyright line and BSD line, or fiat-crypto's notice for code fiat-crypto
// generated), name a license of record that exists under LICENSES/, and give every DERIVED FROM or
// INSPIRED BY bullet a GOROOT-relative source path and the Go version the code was last read against.
func goProvenanceProblems(text string, licenses string) []string {
	lines := strings.Split(strings.ReplaceAll(strings.TrimPrefix(text, "\ufeff"), "\r\n", "\n"), "\n")
	block := -1
	for i, line := range lines[:min(len(lines), 300)] {
		if line == "// PROVENANCE:" || line == "// PROVENANCE, part by part:" {
			block = i
			break
		}
		if strings.HasPrefix(line, "// PROVENANCE") {
			return []string{"PROVENANCE heading in another shape (want \"// PROVENANCE:\" or \"// PROVENANCE, part by part:\"): " + line}
		}
	}
	if block < 0 {
		if strings.Contains(text, "// PROVENANCE") {
			return []string{"PROVENANCE text without a block line (\"// PROVENANCE:\" or \"// PROVENANCE, part by part:\") in the first 300 lines"}
		}
		return nil
	}
	var problems []string
	head := strings.Join(lines[:block], "\n")
	goNotice := regexp.MustCompile(`(?m)^// Copyright \d{4}(?:[,-] ?\d{4})* The Go Authors\. All rights reserved\.\n// Use of this source code is governed by a BSD-style\n`)
	fiatNotice := regexp.MustCompile(`(?m)^// Copyright \(c\) [\d-]+ The fiat-crypto Authors\. All rights reserved\.`)
	if !goNotice.MatchString(head) && !fiatNotice.MatchString(head) {
		problems = append(problems, "PROVENANCE block without a Go notice (Copyright line and BSD line) above it")
	}
	// The lead sentence wraps, so the license of record is read from the comment text as one paragraph.
	flat := strings.ReplaceAll(head, "\n// ", " ")
	record := regexp.MustCompile(`license of record: (LICENSES/[\w.-]+\.txt)(?: and (LICENSES/[\w.-]+\.txt))?`).FindStringSubmatch(flat)
	if record == nil {
		problems = append(problems, "PROVENANCE block without a license of record")
	} else {
		for _, name := range record[1:] {
			if name == "" {
				continue
			}
			if _, err := os.Stat(filepath.Join(licenses, filepath.Base(name))); err != nil {
				problems = append(problems, "license of record "+name+" does not exist")
			}
		}
	}
	var bullets []string
	for _, line := range lines[block+1:] {
		switch {
		case strings.HasPrefix(line, "// - "):
			bullets = append(bullets, strings.TrimPrefix(line, "// - "))
		case strings.HasPrefix(line, "//   ") && len(bullets) > 0:
			bullets[len(bullets)-1] += " " + strings.TrimPrefix(line, "//   ")
		default:
			goto done
		}
	}
done:
	if len(bullets) == 0 {
		problems = append(problems, "PROVENANCE block with no bullets")
	}
	source := regexp.MustCompile(`(?:DERIVED FROM|INSPIRED BY) src/[\w./-]+\.(?:go|s|c)\b`)
	version := regexp.MustCompile(`, Go \d+\.\d+(?:\.\d+)?,`)
	for _, bullet := range bullets {
		if !strings.Contains(bullet, "DERIVED FROM") && !strings.Contains(bullet, "INSPIRED BY") {
			continue
		}
		if !source.MatchString(bullet) {
			problems = append(problems, "bullet without a GOROOT-relative source path: "+bullet)
		}
		if !version.MatchString(bullet) {
			problems = append(problems, "bullet without a Go version: "+bullet)
		}
	}
	return problems
}

// TestLicensingGoProvenanceHeaders holds every hand-written src/core file that says it follows Go to
// the attribution rule: Go's notice verbatim, and a provenance block whose bullets name the Go file
// and version. golib is walked too: its files that follow Go carry the same header under golib's own
// notice (COORD's Q3 ruling), and the walk must reach at least one of them. Its fixtures prove each
// refusal fires before the corpus walk is believed.
func TestLicensingGoProvenanceHeaders(t *testing.T) {
	licenses := "../../LICENSES"
	notice := "// Copyright 2009 The Go Authors. All rights reserved.\n// Use of this source code is governed by a BSD-style\n// license that can be found in the LICENSE file.\n"
	lead := "//\n// This file is derived from Go, whose notice it carries (license of record: LICENSES/BSD-3-Clause.txt):\n//\n"
	good := "// - f: DERIVED FROM src/a/b.go, Go 1.26.11, func f.\n"
	fixtures := []struct {
		name, text, want string
	}{
		{"accepted", lead + notice + "//\n// PROVENANCE:\n" + good, ""},
		{"fiat accepted", strings.Replace(lead, "BSD-3-Clause", "BSD-1-Clause", 1) + "// Copyright (c) 2015-2020 The fiat-crypto Authors. All rights reserved.\n//\n// PROVENANCE:\n" + good, ""},
		{"no notice", lead + "//\n// PROVENANCE:\n" + good, "without a Go notice"},
		{"no path", lead + notice + "//\n// PROVENANCE:\n// - f: DERIVED FROM b.go, Go 1.26.11, func f.\n", "without a GOROOT-relative source path"},
		{"no version", lead + notice + "//\n// PROVENANCE:\n// - f: INSPIRED BY src/a/b.go, func f.\n", "without a Go version"},
		{"no record", "//\n" + notice + "//\n// PROVENANCE:\n" + good, "without a license of record"},
		{"other heading", lead + notice + "//\n// PROVENANCE — Go 1.26.11. Which part comes from where:\n//\n//   f   DERIVED FROM: src/a/b.go, f\n", "in another shape"},
		{"no block line", lead + notice + "//\n// The parts follow Go.\n\n    // PROVENANCE: src/a/b.go, Go 1.26.11\n", "without a block line"},
		{"missing record", strings.Replace(lead, "BSD-3-Clause", "BSD-9-Clause", 1) + notice + "//\n// PROVENANCE:\n" + good, "does not exist"},
	}
	for _, fixture := range fixtures {
		problems := strings.Join(goProvenanceProblems(fixture.text, licenses), "\n")
		if fixture.want == "" && problems != "" || fixture.want != "" && !strings.Contains(problems, fixture.want) {
			t.Errorf("fixture %q: got %q, want %q", fixture.name, problems, fixture.want)
		}
	}
	checked, golibChecked := 0, 0
	err := filepath.WalkDir("../core", func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch entry.Name() {
			case "bin", "obj", "Generated", ".vs", "go.arrays", "go2cs":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".cs") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !strings.Contains(string(data), "// PROVENANCE") {
			return nil
		}
		checked++
		if strings.HasPrefix(filepath.ToSlash(path), "../core/golib/") {
			golibChecked++
		}
		for _, problem := range goProvenanceProblems(string(data), licenses) {
			t.Errorf("%s: %s", filepath.ToSlash(path), problem)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked == 0 {
		t.Fatal("no src/core file carries a PROVENANCE block: the walk read nothing")
	}
	if golibChecked == 0 {
		t.Fatal("no golib file carries a PROVENANCE block: the walk no longer reaches golib")
	}
}

// hasProvenanceBlock reports whether text carries the block line goProvenanceProblems reads, in the same window.
func hasProvenanceBlock(text string) bool {
	lines := strings.Split(strings.ReplaceAll(strings.TrimPrefix(text, "\ufeff"), "\r\n", "\n"), "\n")
	for _, line := range lines[:min(len(lines), 300)] {
		if line == "// PROVENANCE:" || line == "// PROVENANCE, part by part:" {
			return true
		}
	}
	return false
}

// handOwnClassificationProblems checks the hand-owned population (path -> carries a PROVENANCE block) against the
// unheaded list's text (testdata/licensing/handown-unheaded.txt): every file is headed or listed, never both, and every
// row names a hand-owned file.
func handOwnClassificationProblems(population map[string]bool, list string) []string {
	var problems []string
	listed := map[string]bool{}
	for n, line := range strings.Split(strings.ReplaceAll(list, "\r\n", "\n"), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		row, note, _ := strings.Cut(line, " -- ")
		class, path, ok := strings.Cut(row, " ")
		switch {
		case !ok || path == "" || strings.Contains(path, " "):
			problems = append(problems, fmt.Sprintf("unheaded list line %d: want \"<class> <path>\": %q", n+1, line))
			continue
		case class != "own" && class != "pending":
			problems = append(problems, fmt.Sprintf("unheaded list line %d: class %q is neither own nor pending", n+1, class))
		case class == "pending" && strings.TrimSpace(note) == "":
			problems = append(problems, fmt.Sprintf("unheaded list line %d: a pending row says where its header lands, after \" -- \"", n+1))
		}
		if listed[path] {
			problems = append(problems, "unheaded list: "+path+" is listed twice")
		}
		listed[path] = true
	}
	paths := make([]string, 0, len(population))
	for path := range population {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		switch headed := population[path]; {
		case headed && listed[path]:
			problems = append(problems, path+": carries a PROVENANCE block and has a row on the unheaded list; remove the row")
		case !headed && !listed[path]:
			problems = append(problems, path+": a hand-owned file with no PROVENANCE block and no row on the unheaded list; read it against its Go source, then head it or list it as own")
		}
	}
	rows := make([]string, 0, len(listed))
	for path := range listed {
		rows = append(rows, path)
	}
	sort.Strings(rows)
	for _, path := range rows {
		if _, ok := population[path]; !ok {
			problems = append(problems, "unheaded list: "+path+" is not a hand-owned file under src/core (moved, renamed or deleted?); update the row")
		}
	}
	return problems
}

// TestLicensingHandOwnsAreClassified is the floor under TestLicensingGoProvenanceHeaders, which reads only files that
// carry a block: a new hand-own that follows Go and carries none would pass it. Here every hand-owned file in src/core
// (an *_impl.cs, or a .cs with an uncommented GoManualConversion marker, outside golib, go2cs, go.arrays and
// go2cs.CpuProfiler) is headed or classified on testdata/licensing/handown-unheaded.txt. The walk reads the files on disk,
// not git's index, so a stray untracked *_impl.cs under src/core is red on that box too (the safe direction). golib is
// outside the population: its headed files are read by the header test, and the gap is a BOARD line (2026-11-26).
func TestLicensingHandOwnsAreClassified(t *testing.T) {
	head := "// Copyright 2009 The Go Authors. All rights reserved.\n//\n// PROVENANCE:\n// - f: DERIVED FROM src/a/b.go, Go 1.26.11, func f.\n"
	if !hasProvenanceBlock(head) || hasProvenanceBlock("// PROVENANCE — later\n") {
		t.Error("hasProvenanceBlock does not read the block line as goProvenanceProblems does")
	}
	fixtures := []struct {
		name       string
		population map[string]bool
		list, want string
	}{
		{"classified", map[string]bool{"a/x_impl.cs": true, "a/y_impl.cs": false}, "# c\nown a/y_impl.cs\n", ""},
		{"pending", map[string]bool{"a/y_impl.cs": false}, "pending a/y_impl.cs -- headed on branch B\n", ""},
		{"unclassified", map[string]bool{"a/y_impl.cs": false}, "", "no row on the unheaded list"},
		{"both", map[string]bool{"a/x_impl.cs": true}, "own a/x_impl.cs\n", "remove the row"},
		{"stale row", map[string]bool{}, "own a/gone_impl.cs\n", "not a hand-owned file"},
		{"pending without note", map[string]bool{"a/y_impl.cs": false}, "pending a/y_impl.cs\n", "says where its header lands"},
		{"bad class", map[string]bool{"a/y_impl.cs": false}, "derived a/y_impl.cs\n", "neither own nor pending"},
		{"twice", map[string]bool{"a/y_impl.cs": false}, "own a/y_impl.cs\nown a/y_impl.cs\n", "listed twice"},
	}
	for _, fixture := range fixtures {
		problems := strings.Join(handOwnClassificationProblems(fixture.population, fixture.list), "\n")
		if fixture.want == "" && problems != "" || fixture.want != "" && !strings.Contains(problems, fixture.want) {
			t.Errorf("fixture %q: got %q, want %q", fixture.name, problems, fixture.want)
		}
	}

	list, err := os.ReadFile("testdata/licensing/handown-unheaded.txt")
	if err != nil {
		t.Fatal(err)
	}
	marker := regexp.MustCompile(`(?m)^\s*\[module:\s*(?:go\.)?GoManualConversion\]`)
	population := map[string]bool{}
	// Walk the files on disk under src/core, whether or not git tracks them.
	err = filepath.WalkDir("../core", func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch entry.Name() {
			case "bin", "obj", "Generated", ".vs":
				return filepath.SkipDir
			}
			if filepath.Dir(path) == filepath.Clean("../core") {
				switch entry.Name() {
				case "golib", "go2cs", "go.arrays", "go2cs.CpuProfiler":
					return filepath.SkipDir
				}
			}
			return nil
		}
		if !strings.HasSuffix(path, ".cs") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !strings.HasSuffix(path, "_impl.cs") && !marker.Match(data) {
			return nil
		}
		rel, err := filepath.Rel("../core", path)
		if err != nil {
			return err
		}
		population[filepath.ToSlash(rel)] = hasProvenanceBlock(string(data))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	headed := 0
	for _, h := range population {
		if h {
			headed++
		}
	}
	if headed == 0 || headed == len(population) {
		t.Fatalf("the walk found %d hand-owned file(s), %d headed: it no longer reads the population", len(population), headed)
	}
	for _, problem := range handOwnClassificationProblems(population, string(list)) {
		t.Error(problem)
	}
}

func TestLicensingLibraryConversion(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	source := filepath.Join(root, "input")
	output := filepath.Join(root, "output")
	writeModuleFile(t, filepath.Join(source, "go.mod"), "module example.com/lib\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(source, "lib.go"), "package lib\nvar Answer = 42\n")
	options := Options{goRoot: runtime.GOROOT(), goPath: build.Default.GOPATH,
		go2csPath: filepath.Join(root, "runtime"), targetPlatform: runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces: 4, preferVarDecl: true, useChannelOperators: true, licenseExpression: "Apache-2.0"}
	if err := processConversion(source, true, output, options); err != nil {
		t.Fatal(err)
	}
	projects, err := filepath.Glob(filepath.Join(output, "*.csproj"))
	if err != nil || len(projects) != 1 {
		t.Fatalf("expected one library project: %v (%v)", projects, err)
	}
	data, err := os.ReadFile(projects[0])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "<PackageLicenseExpression>Apache-2.0</PackageLicenseExpression>") || strings.Contains(string(data), "<PackageLicenseFile") {
		t.Fatal(string(data))
	}
	for _, name := range []string{"LICENSE", "NOTICE", "AUTHORS"} {
		if !strings.Contains(string(data), `Condition="Exists('$(MSBuildProjectDirectory)/`+name+`')"`) {
			t.Errorf("missing optional packing for %s", name)
		}
		if _, err := os.Stat(filepath.Join(output, name)); !os.IsNotExist(err) {
			t.Errorf("conversion created %s: %v", name, err)
		}
	}
}

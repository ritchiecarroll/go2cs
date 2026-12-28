// assemblyIdentity_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

// TestStdLibAssemblyNamesAreTheirPackageIds: a standard-library assembly is go.<dotted path>, its test assembly follows
// it, a converted module's test assembly keeps its dotted name, and a late-bound linkname pull names the standard
// library's assembly the same way and any other package's by its dotted path (OQ4).
func TestStdLibAssemblyNamesAreTheirPackageIds(t *testing.T) {
	if got := stdLibAssemblyName("crypto.tls"); got != "go.crypto.tls" {
		t.Errorf("stdLibAssemblyName(crypto.tls) = %q, want go.crypto.tls", got)
	}

	if got := stdLibAssemblyName("go.ast"); got != "go.go.ast" {
		t.Errorf("stdLibAssemblyName(go.ast) = %q, want go.go.ast (the package ID is go.go.ast)", got)
	}

	go2csPath := filepath.Join(t.TempDir(), "src")
	options := Options{go2csPath: go2csPath}
	coreTests := filepath.Join(go2csPath, "core", "fmt", "fmt.tests.csproj")
	moduleTests := filepath.Join(t.TempDir(), "out", "src", "example.com", "lib", "example.com.lib.tests.csproj")

	if got := testAssemblyName(coreTests, "fmt", options); got != "go.fmt.tests" {
		t.Errorf("a standard-library test assembly = %q, want go.fmt.tests", got)
	}

	if got := testAssemblyName(moduleTests, "example.com.lib", options); got != "example.com.lib.tests" {
		t.Errorf("a converted module's test assembly = %q, want example.com.lib.tests", got)
	}

	if got := linknameAssemblyName("runtime"); got != "go.runtime" {
		t.Errorf("linknameAssemblyName(runtime) = %q, want go.runtime", got)
	}

	if got := linknameAssemblyName("example.com/notstd"); got != "example.com.notstd" {
		t.Errorf("linknameAssemblyName(example.com/notstd) = %q, want example.com.notstd", got)
	}
}

// TestProgramHasTheNameOfGoBuild: a converted program has the name `go build` and `go install` give it. direnv's module is
// github.com/direnv/direnv/v2, and its program came out as v2 (J506); a module or folder with a dot in its name lost all
// before the dot. The names come from the go command itself, as the file `go install` writes (go list's Target).
func TestProgramHasTheNameOfGoBuild(t *testing.T) {
	isolateConverterPathGlobals(t)

	for _, row := range []struct{ module, folder, want string }{
		{"example.com/mycmd", ".", "mycmd"},
		{"example.com/mycmd/v2", ".", "mycmd"},
		{"example.com/mycmd/v11", ".", "mycmd"},
		{"example.com/mycmd/v2", "cmd/sub", "sub"},
		{"example.com/mycmd/v2", "cmd/sub/v3", "sub"},
		{"example.com/mycmd", "v1", "v1"},
		{"example.com/mycmd", "v2x", "v2x"},
		{"example.com/mycmd", "cmd/my.tool", "my.tool"},
		{"gopkg.in/tool.v3", ".", "tool.v3"},
		{"gopkg.in/tool.v3", "cmd/sub", "sub"},
		{"words", ".", "words"},
		{"words.example", ".", "words.example"},
	} {
		t.Run(row.module+" "+row.folder, func(t *testing.T) {
			dir := t.TempDir()

			writeModuleFiles(t, dir, map[string]string{
				"go.mod": "module " + row.module + "\n\ngo 1.23\n",
				filepath.ToSlash(filepath.Join(row.folder, "main.go")): "package main\n\nfunc main() {}\n",
			})

			inputPath := filepath.Join(dir, filepath.FromSlash(row.folder))

			list := exec.Command("go", "list", "-f", "{{.Target}}", ".")
			list.Dir = inputPath
			list.Env = append(os.Environ(), "GOBIN="+dir, "GOFLAGS=")

			target, err := list.Output()
			if err != nil {
				t.Fatalf("go list: %v", err)
			}

			goName := strings.TrimSuffix(filepath.Base(strings.TrimSpace(string(target))), ".exe")
			if goName != row.want {
				t.Fatalf("go install names the program %q, and this row says %q", goName, row.want)
			}

			resetPackageState(&packages.Package{})
			packageNamespace = "go"

			options := Options{goRoot: build.Default.GOROOT, indentSpaces: 4, targetPlatform: runtime.GOOS + "/" + runtime.GOARCH}

			loaded, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: inputPath}, ".")
			if err != nil || len(loaded) != 1 || loaded[0].Types == nil {
				t.Fatalf("fixture did not load: %v", err)
			}

			outputPath := t.TempDir()
			projectName, namespace := getProjectName(inputPath, options)

			projectFileName, projectFileContents, err := prepareProjectFiles(projectName, namespace, outputPath)
			if err != nil {
				t.Fatal(err)
			}

			if err := writeProjectFile(projectFileName, projectFileContents, outputPath, loaded[0].Types, options); err != nil {
				t.Fatal(err)
			}

			body, err := os.ReadFile(projectFileName)
			if err != nil {
				t.Fatal(err)
			}

			if got := declaredAssemblyName(string(body)); got != goName {
				t.Errorf("the program of %s in %s is named %q, and go build names it %q", row.module, row.folder, got, goName)
			}
		})
	}
}

// TestProgramTestAssemblyFollowsTheExecutableName: x/sys v0.47.0's unix/internal/mkmerge is a package main whose
// internal tests reach its unexported codeSet. Its executable is named mkmerge, as `go build` names it, and grants
// InternalsVisibleTo mkmerge.tests; the test project was named example.com.mkmerge.tests, outside the grant, and its
// metadata failed CS0122 on `main_package.codeSet`. The test assembly must be the production assembly's name plus
// ".tests" for a program as for a library, and for one whose module path ends in a major version.
func TestProgramTestAssemblyFollowsTheExecutableName(t *testing.T) {
	for _, module := range []string{"example.com/mkmerge", "example.com/mkmerge/v2"} {
		t.Run(module, func(t *testing.T) { testProgramTestAssemblyFollowsTheExecutableName(t, module) })
	}
}

func testProgramTestAssemblyFollowsTheExecutableName(t *testing.T, module string) {
	isolateConverterPathGlobals(t)

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module " + module + "\n\ngo 1.23\n",
		"main.go": "package main\n\ntype codeSet struct{ set map[string]bool }\n\n" +
			"func newCodeSet() *codeSet { return &codeSet{map[string]bool{}} }\n\n" +
			"func main() { println(len(newCodeSet().set)) }\n",
		"main_test.go": "package main\n\nimport \"testing\"\n\n" +
			"func TestCodeSet(t *testing.T) {\n" +
			"\tc := newCodeSet()\n" +
			"\tif c.set == nil {\n" +
			"\t\tt.Fatal(\"nil set\")\n" +
			"\t}\n" +
			"}\n",
	})

	outputPath := t.TempDir()

	resetPackageState(&packages.Package{})
	packageNamespace = "go"

	goRoot := build.Default.GOROOT
	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
		convertTests:        true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
	}

	// The production project, from the writer the production half of a conversion uses (conversionDriver.go).
	loaded, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: dir}, ".")
	if err != nil || len(loaded) != 1 || loaded[0].Types == nil {
		t.Fatalf("fixture did not load: %v", err)
	}

	projectName, namespace := getProjectName(dir, options)

	// The driver sets this for a package with internal test files, as main_test.go is (conversionDriver.go).
	saved := hasSiblingInternalTestFiles
	hasSiblingInternalTestFiles = true
	t.Cleanup(func() { hasSiblingInternalTestFiles = saved })

	projectFileName, projectFileContents, err := prepareProjectFiles(projectName, namespace, outputPath)
	if err != nil {
		t.Fatal(err)
	}

	if err := writeProjectFile(projectFileName, projectFileContents, outputPath, loaded[0].Types, options); err != nil {
		t.Fatal(err)
	}

	productionBody, err := os.ReadFile(projectFileName)
	if err != nil {
		t.Fatalf("the production project %s was not written: %v", filepath.Base(projectFileName), err)
	}

	resetPackageState(&packages.Package{})
	packageNamespace = "go"

	if err := processTestConversion(dir, outputPath, options); err != nil {
		t.Fatalf("processTestConversion: %v", err)
	}

	tests, err := filepath.Glob(filepath.Join(outputPath, "*.tests.csproj"))
	if err != nil || len(tests) != 1 {
		t.Fatalf("want one test project in the output, got %v (%v)", tests, err)
	}

	testBody, err := os.ReadFile(tests[0])
	if err != nil {
		t.Fatal(err)
	}

	// Vacuity: the production project is an executable named after the last segment, and grants its test assembly.
	if !strings.Contains(string(productionBody), "<OutputType>Exe</OutputType>") {
		t.Fatalf("fixture's production project must build an executable:\n%s", productionBody)
	}

	if !strings.Contains(string(productionBody), `<InternalsVisibleTo Include="$(AssemblyName).tests" />`) {
		t.Fatalf("fixture's production project must grant $(AssemblyName).tests:\n%s", productionBody)
	}

	productionName := declaredAssemblyName(string(productionBody))
	if productionName != "mkmerge" {
		t.Fatalf("the production executable is %q, want mkmerge (go build's name)", productionName)
	}

	if got, want := declaredAssemblyName(string(testBody)), productionName+".tests"; got != want {
		t.Errorf("the test assembly is %q, want %q: the production project grants InternalsVisibleTo %s only, so the "+
			"test project cannot reach the program's unexported types (CS0122)", got, want, want)
	}
}

// packageInitTestHook_test.go - Gbtc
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
	"strings"
	"testing"
)

// writeBlankImportModule writes a module whose test variables need a package that only a blank import of the test file
// names, as google.golang.org/protobuf/proto's need msetextpb. `need` panics unless each name was registered, and
// a package that initializes `after` another says so.
func writeBlankImportModule(t *testing.T, root string) string {
	t.Helper()

	moduleDir := filepath.Join(root, "blank")

	for name, source := range map[string]string{
		"go.mod":             "module example.test/blank\n\ngo 1.23\n",
		"reg/reg.go":         "package reg\n\nvar names []string\n\nfunc Add(n string) { names = append(names, n) }\n\nfunc Names() []string { return names }\n",
		"side/side.go":       "package side\n\nimport (\n\t\"example.test/blank/reg\"\n\t_ \"example.test/blank/zdeep\"\n)\n\nfunc init() { reg.Add(\"side\") }\n",
		"zdeep/zdeep.go":     "package zdeep\n\nimport \"example.test/blank/reg\"\n\nfunc init() { reg.Add(\"zdeep\") }\n",
		"tail/tail.go":       "package tail\n\nimport \"example.test/blank/reg\"\n\nfunc init() { reg.Add(\"tail\") }\n",
		"app/app.go":         "package app\n\nimport (\n\t\"strings\"\n\n\t\"example.test/blank/reg\"\n)\n\nfunc Need(names string) string {\n\tif got := strings.Join(reg.Names(), \" \"); got != names {\n\t\tpanic(\"registered: \" + got)\n\t}\n\n\treturn names\n}\n",
		"app/app_test.go":    "package app_test\n\nimport (\n\t\"testing\"\n\n\t\"example.test/blank/app\"\n\t_ \"example.test/blank/side\"\n\t_ \"example.test/blank/tail\"\n)\n\nfunc init() {\n\tall = append(all, more...)\n}\n\nvar more = []string{app.Need(\"tail zdeep side\")}\n\nfunc TestAll(t *testing.T) {\n\tif len(all) != 2 {\n\t\tt.Fatal(all)\n\t}\n}\n",
		"app/b_test.go":      "package app_test\n\nimport \"example.test/blank/app\"\n\nvar all = one(\"tail zdeep side\")\n\nfunc one(names string) []string { return []string{app.Need(names)} }\n",
		"inside/inside.go":   "package inside\n\nfunc Two() int { return 2 }\n",
		"inside/in_test.go":  "package inside\n\nimport (\n\t\"testing\"\n\n\t\"example.test/blank/app\"\n\t_ \"example.test/blank/tail\"\n)\n\nvar name = app.Need(\"tail\")\n\nfunc TestIn(t *testing.T) {\n\tif name != \"tail\" || Two() != 2 {\n\t\tt.Fatal(name)\n\t}\n}\n",
		"noimport/noimp.go":  "package noimport\n\nfunc Three() int { return 3 }\n",
		"noimport/n_test.go": "package noimport\n\nimport \"testing\"\n\nfunc TestThree(t *testing.T) {\n\tif Three() != 3 {\n\t\tt.Fatal()\n\t}\n}\n",
		"waits/waits.go":     "package waits\n\nvar table = map[string]int{\"a\": 1, \"b\": 2}\n\nvar total int\n\nfunc init() {\n\tdone := make(chan int)\n\n\tgo func() { done <- sum() }()\n\n\ttotal = <-done\n}\n\nfunc sum() int {\n\tn := 0\n\n\tfor _, v := range table {\n\t\tn += v\n\t}\n\n\treturn n\n}\n\nfunc Total() int { return total }\n",
		"waits/w_test.go":    "package waits\n\nimport \"testing\"\n\nfunc TestTotal(t *testing.T) {\n\tif total != 3 {\n\t\tt.Fatal(total)\n\t}\n}\n",
		"asks/asks.go":       "package asks\n\nfunc Four() int { return 4 }\n",
		"asks/a_test.go":     "package asks\n\nimport (\n\t\"testing\"\n\n\t\"example.test/blank/waits\"\n)\n\nvar seen = waits.Total()\n\nfunc TestAsks(t *testing.T) {\n\tif seen != 3 || Four() != 4 {\n\t\tt.Fatal(seen)\n\t}\n}\n",
	} {
		writeModuleFile(t, filepath.Join(moduleDir, filepath.FromSlash(name)), source)
	}

	return moduleDir
}

// TestTestHostInitializesTheTestFilesImportsFirst: the packages a test file imports are initialized, in Go's order,
// from the host class, which is the test assembly's first compile item. The test class's own hooks cannot come first:
// calling one runs the class's type initializer, and with it every test variable.
func TestTestHostInitializesTheTestFilesImportsFirst(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds the converter and converts a module with its tests")
	}

	root := t.TempDir()
	outRoot := filepath.Join(root, "out")

	if output, err := runTestsRecurse(t, writeBlankImportModule(t, root), outRoot); err != nil {
		t.Fatalf("go2cs -tests -recurse failed: %v\n%s", err, output)
	}

	appDir := filepath.Join(outRoot, "src", "example.test", "blank", "app")

	for name, targets := range map[string][]string{
		// Go: tail, then zdeep (which side needs), then side. side's own initialization runs zdeep's.
		"app": {"testing_package", "tail_package", "side_package"},
		// The package under test, which its internal test files do not import, comes last.
		"inside": {"testing_package", "app_package", "tail_package", "inside_package"},
		"waits":  {"testing_package", "waits_package"},
	} {
		host := readGenerated(t, filepath.Join(filepath.Dir(appDir), name, testHostFileName))
		last := strings.Index(host, "[GoInit] internal static void init"+TempVarMarker+TempVarMarker+"imports()")

		if last >= 0 {
			if call := strings.Index(host[last:], "global::go.builtin.initPackages(static () => ["); call >= 0 {
				last += call
			} else {
				last = -1
			}
		}

		if last < 0 {
			t.Errorf("the test host of %s does not initialize the packages before the test files:\n%s", name, host)
			continue
		}

		for _, target := range targets {
			next := strings.Index(host, target+")")

			if next <= last {
				t.Errorf("%s: %s is missing or out of Go's order:\n%s", name, target, host)
			}

			last = next
		}

		// The test files' own variables run after the packages they import.
		if vars := strings.Index(host, "global::go.builtin.initPackageVars("); vars >= 0 && vars < last {
			t.Errorf("%s: the test variables run before the packages the test files import:\n%s", name, host)
		}
	}

	project := readGenerated(t, filepath.Join(appDir, "example.test.blank.app.tests.csproj"))
	first := strings.Index(project, "<Compile Include=\"")

	if first < 0 || !strings.HasPrefix(project[first:], "<Compile Include=\""+testHostFileName+"\"") {
		t.Errorf("%s is not the first compile item:\n%s", testHostFileName, project)
	}

	if strings.Count(project, "<Compile Include=\""+testHostFileName+"\"") != 1 {
		t.Errorf("%s is not listed exactly once", testHostFileName)
	}
}

// TestTestHostInitializesTheTestFilesImportsFirstRuns is the same module built and run against go test. Without the
// host's initializer both app and inside end before their first test, on the panic in Need. The init function of waits
// waits for a goroutine that calls waits: it returns in the tests of waits and in those of asks, which imports it, only
// because the host runs it outside the package's own module initializer.
func TestTestHostInitializesTheTestFilesImportsFirstRuns(t *testing.T) {
	if os.Getenv(testsE2EEnv) != "1" {
		t.Skipf("opt-in (%s=1): builds and runs the converted tests against the converted standard library", testsE2EEnv)
	}

	if _, err := exec.LookPath("dotnet"); err != nil {
		t.Fatalf("%s=1 needs the .NET SDK on PATH: %v", testsE2EEnv, err)
	}

	root := t.TempDir()
	output, err := runTestsRecurseAction(t, "all", writeBlankImportModule(t, root), filepath.Join(root, "out"))

	if err != nil {
		t.Errorf("go2cs -tests -recurse -test-action all failed: %v\n%s", err, output)
	}

	for _, name := range []string{"app", "asks", "inside", "noimport", "waits"} {
		if want := "-tests example.test/blank/" + name + ": validated"; !strings.Contains(output, want) {
			t.Errorf("missing %q\n%s", want, output)
		}
	}
}

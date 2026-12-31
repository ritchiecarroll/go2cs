// defaultGorootStamp_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"encoding/xml"
	"go/build"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// stampedDefaultGoroot reads the recorded GOROOT back out of a project file, as MSBuild does: XML first, then the
// %-escapes.
func stampedDefaultGoroot(t *testing.T, project string) (string, bool) {
	t.Helper()

	var parsed struct {
		Groups []struct {
			Attributes []struct {
				Include string `xml:"Include,attr"`
				Value   string `xml:"_Parameter1"`
			} `xml:"AssemblyAttribute"`
		} `xml:"ItemGroup"`
	}

	if err := xml.Unmarshal([]byte(project), &parsed); err != nil {
		t.Fatalf("the project is not XML: %v\n%s", err, project)
	}

	for _, group := range parsed.Groups {
		for _, attribute := range group.Attributes {
			if attribute.Include == "go.GoDefaultGorootAttribute" {
				return strings.NewReplacer("%25", "%", "%24", "$", "%40", "@", "%3B", ";").Replace(attribute.Value), true
			}
		}
	}

	return "", false
}

// TestStampDefaultGorootKeepsTheDirectoryAsSpelled: a directory with characters XML or MSBuild gives a meaning is
// read back as it was written, and no value writes no item.
func TestStampDefaultGorootKeepsTheDirectoryAsSpelled(t *testing.T) {
	before := "<Project Sdk=\"Microsoft.NET.Sdk\">\r\n\r\n</Project>\r\n"

	for _, goRoot := range []string{`C:\Program Files (x86)\Go`, "/usr/local/go", `D:\a&b\100%;$(x)@(y)\go`} {
		projectFileName := filepath.Join(t.TempDir(), "prog.csproj")

		if err := os.WriteFile(projectFileName, []byte(before), 0o644); err != nil {
			t.Fatal(err)
		}

		if err := stampDefaultGorootProject(projectFileName, ""); err != nil {
			t.Fatal(err)
		}

		if got := readGenerated(t, projectFileName); got != before {
			t.Errorf("an empty root changed the project file:\n%s", got)
		}

		if err := stampDefaultGorootProject(projectFileName, goRoot); err != nil {
			t.Fatal(err)
		}

		if got, ok := stampedDefaultGoroot(t, readGenerated(t, projectFileName)); !ok || got != goRoot {
			t.Errorf("stamped %q (found %v), want %q", got, ok, goRoot)
		}
	}
}

// TestOnlyAnUntrimmedConversionRecordsItsGoroot converts one module both ways, with -recurse and on its own. By
// default no project names the Go installation, as after `go build -trimpath`; with -trimpath=false the program's
// project records it, as an untrimmed `go build` does, and the library's never does.
func TestOnlyAnUntrimmedConversionRecordsItsGoroot(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: converts a module")
	}

	root := t.TempDir()
	moduleDir := filepath.Join(root, "prog")

	writeModuleFile(t, filepath.Join(moduleDir, "go.mod"), "module example.test/prog\n\ngo 1.26\n")
	writeModuleFile(t, filepath.Join(moduleDir, "util", "util.go"), "package util\n\nfunc Two() int { return 2 }\n")
	writeModuleFile(t, filepath.Join(moduleDir, "main.go"),
		"package main\n\nimport \"example.test/prog/util\"\n\nfunc main() { println(util.Two()) }\n")

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	for _, noTrimPath := range []bool{false, true} {
		for _, recurse := range []bool{false, true} {
			name := map[bool]string{false: "default", true: "untrimmed"}[noTrimPath] + map[bool]string{false: "-single", true: "-recurse"}[recurse]
			out := filepath.Join(root, name)

			options := Options{
				goRoot:              goRoot,
				goPath:              build.Default.GOPATH,
				go2csPath:           filepath.Join(root, "runtime"),
				targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
				indentSpaces:        4,
				preferVarDecl:       true,
				useChannelOperators: true,
				noTrimPath:          noTrimPath,
			}

			build.Default.GOROOT = options.goRoot
			build.Default.GOPATH = options.goPath

			var err error

			if recurse {
				options.recurse = true
				options.recurseOutputRoot = out
				err = NewModuleConverter(options).ConvertModule(moduleDir)
			} else {
				err = processConversion(moduleDir, true, out, options)
			}

			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}

			programs, libraries := 0, 0

			walkErr := filepath.WalkDir(out, func(path string, entry os.DirEntry, err error) error {
				if err != nil || entry.IsDir() || filepath.Ext(path) != ".csproj" {
					return err
				}

				project := readGenerated(t, path)
				got, found := stampedDefaultGoroot(t, project)

				if !strings.Contains(project, "<OutputType>Exe</OutputType>") {
					libraries++

					if found {
						t.Errorf("%s: the library %s records a GOROOT", name, filepath.Base(path))
					}

					return nil
				}

				programs++

				if found != noTrimPath || (found && got != goRoot) {
					t.Errorf("%s: the program records %q (found %v), want it only with -trimpath=false, as %q", name, got, found, goRoot)
				}

				return nil
			})

			if walkErr != nil {
				t.Fatal(walkErr)
			}

			if programs != 1 || (recurse && libraries == 0) {
				t.Errorf("%s: read %d program and %d library project(s); the test measured nothing", name, programs, libraries)
			}
		}
	}
}

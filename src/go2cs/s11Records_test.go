// s11Records_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the section 11 rows of docs/PLAN-marker-comment-parity.md: the inline attributes that leave converted
// code for a record the converter writes on the type's accessibility declaration in package_info.cs.
// testdata/s11records/main.go is converted as a module and both files are read.

package main

import (
	"go/build"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// convertS11Fixture converts testdata/s11records as a module and returns its main.cs and package_info.cs.
func convertS11Fixture(t *testing.T) (mainCs string, packageInfo string) {
	t.Helper()

	source, err := os.ReadFile(filepath.Join("testdata", "s11records", "main.go"))

	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/s11\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), string(source))

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
		includeComments:     true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	outDir := filepath.Join(options.go2csPath, "src", "example.com", "s11")
	mainCs = strings.ReplaceAll(readGenerated(t, filepath.Join(outDir, "main.cs")), "\r\n", "\n")
	packageInfo = strings.ReplaceAll(readGenerated(t, filepath.Join(outDir, "package_info.cs")), "\r\n", "\n")

	return mainCs, packageInfo
}

// TestDescriptorCarriersAreRecordedOnTheType holds row 5: a field whose Go type is a defined type over an
// interface carries no [GoDescriptorType]; its carrier is recorded on the struct's accessibility declaration,
// naming the field as reflection sees it, for a local carrier, an imported one, each name of a grouped field
// and an embedded field.
func TestDescriptorCarriersAreRecordedOnTheType(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCs, packageInfo := convertS11Fixture(t)

	if strings.Contains(mainCs, "[GoDescriptorType") {
		t.Errorf("converted code still carries [GoDescriptorType]:\n%s", mainCs)
	}

	for _, want := range []string{
		"public Token Tok;",
		"public cryptoꓸPublicKey Key;",
		"public Named A, B;",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("want %q in:\n%s", want, mainCs)
		}
	}

	var record string

	for _, line := range strings.Split(packageInfo, "\n") {
		if strings.HasSuffix(line, "partial struct holder {}") {
			record = line
		}
	}

	if record == "" {
		t.Fatalf("no accessibility declaration for holder in:\n%s", packageInfo)
	}

	for _, want := range []string{
		`[GoMemberRecord("Tok", GoMemberFact.Descriptor, typeof(Tokenᴅ))]`,
		`[GoMemberRecord("Key", GoMemberFact.Descriptor, typeof(go.crypto_package.PublicKeyᴅ))]`,
		`[GoMemberRecord("A", GoMemberFact.Descriptor, typeof(Namedᴅ))]`,
		`[GoMemberRecord("B", GoMemberFact.Descriptor, typeof(Namedᴅ))]`,
		`[GoMemberRecord("Token", GoMemberFact.Descriptor, typeof(Tokenᴅ))]`,
	} {
		if !strings.Contains(record, want) {
			t.Errorf("want %s in holder's record:\n%s", want, record)
		}
	}

	if strings.Contains(record, `"Plain"`) {
		t.Errorf("a field of a plain interface type has no carrier to record:\n%s", record)
	}
}

// TestLocalNamesAreRecordedOnTheType holds row 1: converted code carries no [GoLocalName]. A descriptor carrier is
// declared whole on the package's accessibility record, and a lifted function-local defined type of each wrapper
// kind (slice, map, number, pointer) carries its Go name, with the number Go gives it, on its accessibility record.
func TestLocalNamesAreRecordedOnTheType(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCs, packageInfo := convertS11Fixture(t)

	for _, gone := range []string{"[GoLocalName(", "interface Tokenᴅ", "interface Namedᴅ", "Descriptor carrier for"} {
		if strings.Contains(mainCs, gone) {
			t.Errorf("converted code still carries %q:\n%s", gone, mainCs)
		}
	}

	for _, want := range []string{
		`[GoLocalName("Token", Underlying = typeof(object))] public partial interface Tokenᴅ {}`,
		`[GoLocalName("Named", Underlying = typeof(go.fmt_package.Stringer))] public partial interface Namedᴅ {}`,
		`[GoLocalName("local", Number = 1)] internal partial struct main_local {}`,
		`[GoLocalName("localMap", Number = 2)] internal partial struct main_localMap {}`,
		`[GoLocalName("localNum", Number = 3)] internal partial struct main_localNum {}`,
		`[GoLocalName("localPtr", Number = 4)] internal partial struct main_localPtr {}`,
	} {
		if !strings.Contains(packageInfo, want) {
			t.Errorf("want %s in package_info.cs:\n%s", want, packageInfo)
		}
	}
}

// TestForeignDescriptorCarrierNamesTheDeclaringClass holds an imported carrier's spelling to the class its declaring
// package is emitted in. The carrier was spelled from the import path alone, which names the class for the path's
// last element: gopkg.in/inf.v0 is `package inf` in namespace go.gopkg.@in.inf.v0, and its test project's record
// read go.gopkg.@in.inf_package.v0_package.Rounderᴅ (CS0234 x2). A /vN directory is the same difference in its other
// spelling; a path whose last element is the package name is the control.
func TestForeignDescriptorCarrierNamesTheDeclaringClass(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")
	declaring := map[string]string{"inf.v0": "inf", "two/v2": "two", "plain": "plain"}

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/dc\n\ngo 1.23\n")

	for dir, name := range declaring {
		writeModuleFile(t, filepath.Join(appDir, filepath.FromSlash(dir), name+".go"),
			"package "+name+"\n\ntype rounder interface{ Round() int }\n\ntype Rounder rounder\n")
	}

	writeModuleFile(t, filepath.Join(appDir, "use", "use.go"), "package use\n\nimport (\n"+
		"\tinf \"example.com/dc/inf.v0\"\n\t\"example.com/dc/plain\"\n\t\"example.com/dc/two/v2\"\n)\n\n"+
		"type S struct {\n\tA inf.Rounder\n\tB two.Rounder\n\tC plain.Rounder\n}\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), "package main\n\nimport _ \"example.com/dc/use\"\n\nfunc main() {}\n")

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	outDir := filepath.Join(options.go2csPath, "src", "example.com", "dc")
	namespaceLine := regexp.MustCompile(`(?m)^namespace (\S+);`)
	classLine := regexp.MustCompile(`(?m)^(?:public static )?partial class (\S+_package)\b`)
	packageInfo := strings.ReplaceAll(readGenerated(t, filepath.Join(outDir, "use", "package_info.cs")), "\r\n", "\n")

	for field, dir := range map[string]string{"A": "inf.v0", "B": "two/v2", "C": "plain"} {
		name := declaring[dir]
		declared := readGenerated(t, filepath.Join(outDir, filepath.FromSlash(dir), name+".cs"))
		namespace, class := namespaceLine.FindStringSubmatch(declared), classLine.FindStringSubmatch(declared)

		if namespace == nil || class == nil {
			t.Fatalf("%s: no namespace or package class in:\n%s", dir, declared)
		}

		want := namespace[1] + "." + class[1] + ".Rounderᴅ"
		record := regexp.MustCompile(`\[GoMemberRecord\("` + field + `", GoMemberFact\.Descriptor, typeof\((?:global::)?([^)]+)\)\)\]`).FindStringSubmatch(packageInfo)

		if record == nil {
			t.Errorf("%s (%s): no descriptor record for field %s in:\n%s", dir, name, field, packageInfo)
			continue
		}

		if record[1] != want {
			t.Errorf("%s (%s): field %s's carrier reads %s, want %s (the declaring package's class)", dir, name, field, record[1], want)
		}
	}
}

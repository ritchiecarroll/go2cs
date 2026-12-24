// pointerEmbedQualification_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

// A POINTER embed of a type from a sub-package import renders `ж<io.fs_package.PathError>`. The capture guards in
// qualifyPackageReference read only the LEADING segment, which for a pointer is `ж<io`, so the element stayed
// relative and `io` bound to whatever was nearer (lane H's scope read of the top-module target atlas, 2026-12-05):
//   - golang.org/x/crypto v0.55.0 ssh/keys.cs: `ж<crypto.dsa_package.PrivateKey>` under `using crypto =
//     crypto_package;`, CS0426 'dsa_package' in 'crypto_package';
//   - golang.org/x/crypto sha3/shake.cs: `ж<crypto.sha3_package.SHAKE>` inside `namespace go.golang.org.x.crypto`,
//     CS0426 'SHAKE' in 'sha3_package' (the namespace's own class);
//   - x/net websocket (`net.url_package.URL`) and klauspost/compress gzstd (`compress.gzip_package.Writer`).
// The value embed beside it was always rooted. The element inside ж<> is now qualified the same way.

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPointerEmbedIsRootedAsItsValueTwin(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")

	// io/fsx: its namespace carries a segment `io`, so a relative `io.fs_package` binds to that namespace.
	writeModuleFile(t, filepath.Join(appDir, "io", "fsx", "fsx.go"), "package fsx\n\nimport \"io/fs\"\n\n"+
		"type Wrapped struct {\n\t*fs.PathError\n\tN int\n}\n\n"+
		"type Valued struct {\n\tfs.PathError\n}\n")

	// wrap: it imports io as well, so a relative `io.fs_package` binds to `using io = io_package;`. Its bufio
	// pointer embed is single-segment and has nothing to capture: the control that stays as it was.
	writeModuleFile(t, filepath.Join(appDir, "wrap", "wrap.go"), "package wrap\n\nimport (\n\t\"bufio\"\n\t\"io\"\n\t\"io/fs\"\n)\n\n"+
		"type Wrapped struct {\n\t*fs.PathError\n\tN int\n}\n\n"+
		"type Buffered struct {\n\t*bufio.Writer\n}\n\n"+
		"func New() Wrapped { return Wrapped{&fs.PathError{Err: io.EOF}, 2} }\n")

	writeModuleFile(t, filepath.Join(appDir, "main.go"), "package main\n\nimport (\n\t\"fmt\"\n\n"+
		"\t\"example.com/fieldaccess/io/fsx\"\n\t\"example.com/fieldaccess/wrap\"\n)\n\n"+
		"func main() { fmt.Println(fsx.Wrapped{}.N, wrap.New().N) }\n")

	out := convertFieldAccessModule(t, root)
	fsx := readGenerated(t, filepath.Join(out, "io", "fsx", "fsx.cs"))
	wrap := readGenerated(t, filepath.Join(out, "wrap", "wrap.cs"))

	// Vacuity: each file is in the capturing context the case names.
	if !strings.Contains(fsx, "namespace go.example.com.fieldaccess.io;") {
		t.Fatalf("fsx must emit into a namespace with an `io` segment:\n%s", fsx)
	}

	if !strings.Contains(wrap, "using io = io_package;") {
		t.Fatalf("wrap must bind `io` as a package alias:\n%s", wrap)
	}

	const rooted = "/*embed*/ public ж<go.io.fs_package.PathError> PathError;"

	for name, body := range map[string]string{"io/fsx": fsx, "wrap": wrap} {
		if !strings.Contains(body, rooted) {
			t.Errorf("%s: the pointer embed must be rooted as %q (a relative `io.fs_package` is captured):\n%s", name, rooted, body)
		}

		if strings.Contains(body, "ж<io.fs_package.") {
			t.Errorf("%s: the pointer embed still renders relative:\n%s", name, body)
		}
	}

	// The value twin, rooted before and after.
	if !strings.Contains(fsx, "/*embed*/ public go.io.fs_package.PathError PathError;") {
		t.Errorf("the value embed must stay rooted:\n%s", fsx)
	}

	// The single-segment pointer embed: nothing to capture, so it keeps its spelling.
	if !strings.Contains(wrap, "/*embed*/ public ж<bufio_package.Writer> Writer;") {
		t.Errorf("a single-segment pointer embed must keep its spelling:\n%s", wrap)
	}
}

// The name of a type of the package itself is not rooted: distribution's registry/storage embeds its own type
// registry, and `registry` is also a segment of the package's namespace, so both embeds rendered `go.registry` (CS0234).
func TestEmbedOfOwnTypeNamedAsPathSegmentStaysBare(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")

	// One type for each segment of the path, the first and the last one too, embedded by pointer and by value.
	segments := []string{"example", "com", "fieldaccess", "registry", "storage"}
	source := "package storage\n"

	for _, name := range segments {
		source += "\ntype " + name + " struct{ N int }\n\ntype P" + name + " struct {\n\t*" + name + "\n}\n\ntype V" + name + " struct {\n\t" + name + "\n}\n"
	}

	writeModuleFile(t, filepath.Join(appDir, "registry", "storage", "storage.go"), source)

	writeModuleFile(t, filepath.Join(appDir, "main.go"), "package main\n\nimport \"example.com/fieldaccess/registry/storage\"\n\n"+
		"func main() { _ = storage.Vstorage{} }\n")

	storage := readGenerated(t, filepath.Join(convertFieldAccessModule(t, root), "registry", "storage", "storage.cs"))

	// Vacuity: the namespace holds the segment the type is named as.
	if !strings.Contains(storage, "namespace go.example.com.fieldaccess.registry;") {
		t.Fatalf("storage must emit into a namespace with a `registry` segment:\n%s", storage)
	}

	for _, name := range segments {
		for _, field := range []string{"/*embed*/ internal ж<" + name + "> " + name + ";", "/*embed*/ internal " + name + " " + name + ";"} {
			if !strings.Contains(storage, field) {
				t.Errorf("the embed must stay bare as %q:\n%s", field, storage)
			}
		}
	}
}

// A predeclared type's name is bare as well, and it is rooted where a namespace of the path has it: `error` in x.error/only
// binds to the namespace otherwise (CS0118). The twin of the test above: the name alone cannot tell the two apart. A folder
// that is named `error` alone declares the namespace Δerror (declaredNamespaceElement), which hides nothing.
func TestEmbedOfPredeclaredTypeNamedAsPathSegmentIsRooted(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	const source = "\n\ntype V struct{ error }\n\ntype own struct{ N int }\n\ntype P struct{ *own }\n"

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "error", "only", "only.go"), "package only"+source)
	writeModuleFile(t, filepath.Join(appDir, "x.error", "dotted", "dotted.go"), "package dotted"+source)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), "package main\n\nimport (\n\t\"example.com/fieldaccess/error/only\"\n"+
		"\t\"example.com/fieldaccess/x.error/dotted\"\n)\n\nfunc main() { _, _ = only.V{}, dotted.V{} }\n")

	converted := convertFieldAccessModule(t, root)

	for _, one := range []struct{ folder, file, namespace, embed string }{
		{"error", "only", "namespace go.example.com.fieldaccess.Δerror;", "/*embed*/ internal error error;"},
		{"x.error", "dotted", "namespace go.example.com.fieldaccess.x.error;", "/*embed*/ internal go.error error;"},
	} {
		text := readGenerated(t, filepath.Join(converted, one.folder, one.file, one.file+".cs"))

		for _, want := range []string{one.namespace, one.embed, "/*embed*/ internal ж<own> own;"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s/%s must hold %q:\n%s", one.folder, one.file, want, text)
			}
		}
	}
}

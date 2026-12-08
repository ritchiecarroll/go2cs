// transitiveAliasCapture_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

// A file that never imports "os" but names an os type through inference gets `using os = os_package;` from visitFile.
// A sub-package reference in the same file (`os.user_package.Group`) then binds its leading `os` to that TYPE alias:
// CS0426 (lane H, 2026-12-05, k8s.io/utils exec's `ж<os.exec_package.ExitError>`). The alias is known only after the
// body is visited, so collectTransitiveUsingAliases gathers it before, and the reference is rooted (`go.os.…`).

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestTransitiveUsingAliasRootsASubPackageReference(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

import (
	osexec "os/exec"
	osuser "os/user"
)

type Account struct {
	*osuser.Group
}

type Profile struct {
	osuser.Group
}

func id[T any](x T) T { return x }

func Probe() bool {
	c := &osexec.Cmd{}
	return id(c.ProcessState) == nil && Account{}.Group == nil && Profile{}.Name == ""
}
`)
	writeModuleFile(t, filepath.Join(appDir, "lib", "plain.go"), `package lib

import osuser "os/user"

type Plain struct {
	*osuser.Group
}
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"

	"example.com/fieldaccess/lib"
)

func main() {
	fmt.Println(lib.Probe(), lib.Plain{} == lib.Plain{})
}
`)

	out := convertFieldAccessModule(t, root)
	lib := readGenerated(t, filepath.Join(out, "lib", "lib.cs"))
	plain := readGenerated(t, filepath.Join(out, "lib", "plain.cs"))

	// The file binds the transitive alias...
	if !strings.Contains(lib, "using os = os_package;") {
		t.Fatalf("precondition: the file supplies the transitive alias:\n%s", lib)
	}

	// ...so both embeds, pointer and value, are rooted past it.
	for _, want := range []string{"public ж<go.os.user_package.Group> Group;", "public go.os.user_package.Group Group;"} {
		if !strings.Contains(lib, want) {
			t.Errorf("want %q (rooted past the transitive alias):\n%s", want, lib)
		}
	}

	// Control, per FILE: a sibling file that reaches no os type binds no `os` alias and keeps the relative spelling.
	if strings.Contains(plain, "using os = os_package;") || !strings.Contains(plain, "public ж<os.user_package.Group> Group;") {
		t.Errorf("control: a file without the transitive alias keeps its relative spelling:\n%s", plain)
	}
}

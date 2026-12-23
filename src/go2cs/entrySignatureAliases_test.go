// entrySignatureAliases_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// The method set entries of a defined type, and the forwarders of an interface embedded below a struct embed, bring the using
// aliases of their signatures into a file whose Go names none of those packages: `using io = io_package;` for bytes.Buffer's
// io.Writer. A name that starts with that word, `io.fs_package.FileInfo`, is then a type inside io_package (CS0426), in the
// struct above and in package_info.cs's import hooks. It has to be written in full, and only there.
func TestAnAliasOfAnEntrySignatureRootsTheNamesItHides(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

import "io"

type Copier interface {
	WriteTo(w io.Writer) (int64, error)
	Close() error
}

type Box struct{ Copier }
`)
	writeModuleFile(t, filepath.Join(appDir, "entries", "entries.go"), `package entries

import (
	"bytes"
	"io/fs"
)

type store struct {
	bytes.Buffer
	fs.FileInfo
}

type App store
`)
	writeModuleFile(t, filepath.Join(appDir, "forwarders", "forwarders.go"), `package forwarders

import (
	"example.com/fieldaccess/lib"
	"io/fs"
)

type Store struct {
	lib.Box
	fs.FileInfo
}

func (Store) Close() error { return nil }
`)
	writeModuleFile(t, filepath.Join(appDir, "plain", "plain.go"), `package plain

import (
	"bytes"
	"io/fs"
)

type Store struct {
	bytes.Buffer
	fs.FileInfo
}
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"example.com/fieldaccess/entries"
	"example.com/fieldaccess/forwarders"
	"example.com/fieldaccess/plain"
)

func main() { _, _, _ = entries.App{}, forwarders.Store{}, plain.Store{} }
`)

	out := convertFieldAccessModule(t, root)

	for _, folder := range []string{"entries", "forwarders", "plain"} {
		cs := readGenerated(t, filepath.Join(out, folder, folder+".cs"))
		hasAlias := strings.Contains(cs, "using io = io_package;")

		if hasAlias != (folder != "plain") {
			t.Fatalf("%s: the file has the alias `io`: %t:\n%s", folder, hasAlias, cs)
		}

		if inFull := strings.Contains(cs, " go.io.fs_package.FileInfo FileInfo;"); inFull != hasAlias {
			t.Errorf("%s: the embed is written in full: %t, and the file has the alias `io`: %t:\n%s", folder, inFull, hasAlias, cs)
		}

		info := readGenerated(t, filepath.Join(out, folder, "package_info.cs"))
		hasAlias = strings.Contains(info, "using io = go.io_package;")

		if inFull := strings.Contains(info, "typeof(global::go.io.fs_package)"); inFull != hasAlias {
			t.Errorf("%s: the import hook is written in full: %t, and package_info.cs has the alias `io`: %t:\n%s", folder, inFull, hasAlias, info)
		}
	}
}

// implementRecordDeclarer_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/token"
	"go/types"
	"testing"
)

// TestImplementRecordIsTheDeclaringPackagesOwn: a GoImplement record says something about the struct of the package that
// wrote it and about the interface it spells, and a key spells both packages by name alone. The AWS SDK has two
// packages `http` with a ResponseError each, of which one publishes an adapter to error; filippo.io/hpke/crypto has an
// Encapsulator beside the standard library's crypto.Encapsulator, which crypto/mlkem's keys record.
func TestImplementRecordIsTheDeclaringPackagesOwn(t *testing.T) {
	named := func(path, pkgName, typeName string) *types.Named {
		pkg := types.NewPackage(path, pkgName)
		return types.NewNamed(types.NewTypeName(token.NoPos, pkg, typeName, nil), types.NewInterfaceType(nil, nil), nil)
	}

	universeError := types.Universe.Lookup("error").Type()

	const (
		pointer = "(Pointer = true)]"
		awsHTTP = "example.com/aws/http"
	)

	records := []struct{ line, pkgName, importPath string }{
		{"[assembly: GoImplement<ResponseError, error>" + pointer, "http", awsHTTP},
		{"[assembly: GoImplement<Status, error>]", "http", awsHTTP},
		{"[assembly: GoImplement<Item, go.example.com.a.kinds_package.Object>" + pointer, "objs", "example.com/one/objs"},
		{"[assembly: GoImplement<Item, go.example.com.a.meta_package.Object>" + pointer, "objs", "example.com/one/objs"},
		{"[assembly: GoImplement<EncapsulationKey768, crypto_package.Encapsulator>" + pointer, "mlkem", "crypto/mlkem"},
		{"[assembly: GoImplement<Buffer, io_package.Reader>" + pointer, "bytes", "bytes"},
		{"[assembly: GoImplement<PathError, fs_package.Thing>" + pointer, "sub", "io/sub"},
		{"[assembly: GoImplement<Own, Shape>" + pointer, "geo", "example.com/geo"},
	}

	cases := []struct {
		name          string
		path, pkgName string
		csType        string
		iface         types.Type
		csIface       string
		ifacePkgName  string
		value         bool
		names         bool // the record is the type's own package's, for this interface
		prefix        string
	}{
		{name: "the package that recorded it", path: awsHTTP, pkgName: "http", csType: "ResponseError", iface: universeError, csIface: "error", ifacePkgName: "http", names: true},
		{name: "another package of its name", path: "example.com/smithy/http", pkgName: "http", csType: "ResponseError", iface: universeError, csIface: "error", ifacePkgName: "http"},
		{name: "the value form, recorded", path: awsHTTP, pkgName: "http", csType: "Status", iface: universeError, csIface: "error", ifacePkgName: "http", value: true, names: true},
		{name: "the value form, another package", path: "example.com/smithy/http", pkgName: "http", csType: "Status", iface: universeError, csIface: "error", ifacePkgName: "http", value: true},
		{name: "the library's interface", path: "crypto/mlkem", pkgName: "mlkem", csType: "EncapsulationKey768", iface: named("crypto", "crypto", "Encapsulator"), csIface: "go.crypto_package.Encapsulator", ifacePkgName: "crypto", names: true},
		{name: "an interface of its name in a package of its name", path: "crypto/mlkem", pkgName: "mlkem", csType: "EncapsulationKey768", iface: named("example.com/hpke/crypto", "crypto", "Encapsulator"), csIface: "go.example.com.hpke.crypto_package.Encapsulator", ifacePkgName: "crypto"},
		{name: "a one-segment class", path: "bytes", pkgName: "bytes", csType: "Buffer", iface: named("io", "io", "Reader"), csIface: "io_package.Reader", ifacePkgName: "io", names: true},
		{name: "a class spelled from the declaring namespace", path: "io/sub", pkgName: "sub", csType: "PathError", iface: named("io/fs", "fs", "Thing"), csIface: "go.io.fs_package.Thing", ifacePkgName: "fs", names: true},
		{name: "an own interface", path: "example.com/geo", pkgName: "geo", csType: "Own", iface: named("example.com/geo", "geo", "Shape"), csIface: "Shape", ifacePkgName: "geo", names: true},
		{name: "a collided name keeps its prefix", path: "example.com/one/objs", pkgName: "objs", csType: "Item", iface: named("example.com/a/meta", "meta", "Object"), csIface: "go.example.com.a.meta_package.Object", ifacePkgName: "meta", names: true, prefix: "meta_"},
		{name: "and gives it to no other package", path: "example.com/two/objs", pkgName: "objs", csType: "Item", iface: named("example.com/a/meta", "meta", "Object"), csIface: "go.example.com.a.meta_package.Object", ifacePkgName: "meta"},
	}

	withImportedImplementState(t, func() {
		byPackage := map[string][]string{}

		for _, record := range records {
			byPackage[record.importPath] = append(byPackage[record.importPath], record.line)
		}

		for _, record := range records {
			if lines := byPackage[record.importPath]; lines != nil {
				loadPackageImplementLines(lines, record.pkgName, record.importPath)
				loadPackageImplementLines(lines, record.pkgName, record.importPath) // read again, it stays one record
				delete(byPackage, record.importPath)
			}
		}

		for _, tc := range cases {
			key := implementRecordKey(tc.pkgName, tc.csType, tc.csIface, tc.ifacePkgName)
			recorded := importedPointerImplements

			if tc.value {
				recorded = importedValueImplements
			}

			if !recorded.Contains(key) {
				t.Errorf("%s: no record answers %q, so the row proves nothing", tc.name, key)
				continue
			}

			pkg := types.NewPackage(tc.path, tc.pkgName)

			if got := !implementRecordKeyNamesAnotherPackage(pkg, tc.iface, key); got != tc.names {
				t.Errorf("%s: the record is taken for %s's: %v, want %v", tc.name, tc.path, got, tc.names)
			}

			if record, _, found := importedImplementRecordFor(pkg, tc.iface, key); found != tc.names || record.adapterPrefix != tc.prefix {
				t.Errorf("%s: found %v with prefix %q, want %v with %q", tc.name, found, record.adapterPrefix, tc.names, tc.prefix)
			}

			if n := len(importedImplementRecords[key]); n != 1 {
				t.Errorf("%s: %d records for one line", tc.name, n)
			}
		}

		// A loader that does not know the package's path leaves the answer to the spelling, as before.
		loadPackageImplementLines([]string{"[assembly: GoImplement<Loose, error>" + pointer}, "loose", "")

		if implementRecordKeyNamesAnotherPackage(types.NewPackage("example.com/loose", "loose"), universeError, implementRecordKey("loose", "Loose", "error", "loose")) {
			t.Error("a record of unknown origin was refused")
		}
	})
}

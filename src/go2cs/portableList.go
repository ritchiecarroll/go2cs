// portableList.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

// Which packages may convert from their module's portable files (portableFiles.go).
//
// The rules of portableFiles.go read code, and code can hide a wrong answer in more forms than rules can name: a stub that
// hands its argument back compiles, runs and answers wrongly, where the assembly stub it replaces stops and names itself. So
// the rules alone do not decide. go2cs takes portable files for a package on this list, each one run beside Go, and for one
// that -module-portable names. Every other package converts from the target's files, stubs included, and the end of the run
// names the option.
//
// To add a package, convert its module with `-tests -module-portable=all`: its own tests must give what `go test` gives. Then
// name the versions that ran here and in docs/ConvertingAModule.md, whose table TestPortableListIsDocumented compares.

// portableListed are the packages of one module that ran beside Go, by their path below the module's, "" for its first package.
type portableListed struct {
	versions []string
	packages []string
}

var portableModules = map[string]portableListed{
	"github.com/RoaringBitmap/roaring/v2": {[]string{"v2.37.0"}, []string{""}},
	"github.com/aead/chacha20":            {[]string{"v0.0.0-20180709150244-8b13a72661da"}, []string{"chacha"}},
	"github.com/aead/siphash":             {[]string{"v1.0.1"}, []string{""}},
	"github.com/cloudflare/bn256":         {[]string{"v0.0.0-20260909220639-22942e3c14a0"}, []string{""}},
	"github.com/cockroachdb/crlib":        {[]string{"v0.0.0-20261124235842-79757bfad8dc"}, []string{"crbytes"}},
	"github.com/dchest/siphash":           {[]string{"v1.2.3"}, []string{""}},
	"github.com/dgraph-io/ristretto/v2":   {[]string{"v2.4.2"}, []string{"z/simd"}},
	"github.com/junegunn/fzf":             {[]string{"v0.77.0"}, []string{"src/algo"}},
	"github.com/kilic/bls12-381":          {[]string{"v0.1.0"}, []string{""}},
	"github.com/klauspost/crc32":          {[]string{"v1.3.0"}, []string{""}},
	"github.com/minio/blake2b-simd":       {[]string{"v0.0.0-20160723061019-3f5f724cb5b1"}, []string{""}},
	"github.com/nspcc-dev/tzhash":         {[]string{"v1.8.4"}, []string{"gf127", "tz"}},
	"github.com/petermattis/goid":         {[]string{"v0.0.0-20261227110605-a29de45ea577"}, []string{""}},
	"github.com/phuslu/goid":              {[]string{"v1.0.2"}, []string{""}},
	"github.com/prysmaticlabs/gohashtree": {[]string{"v0.0.5-beta"}, []string{""}},
	"github.com/tetratelabs/wazero":       {[]string{"v1.8.0", "v1.9.0", "v1.10.1", "v1.11.0", "v1.12.0"}, []string{"", "internal/engine/wazevo/backend/isa/amd64", "internal/platform"}},
	"github.com/tmthrgd/go-byte-test":     {[]string{"v0.0.0-20190904060354-2794345b9929"}, []string{""}},
	"github.com/tmthrgd/go-hex":           {[]string{"v0.0.0-20190904060850-447a3041c3bc"}, []string{""}},
	"github.com/tmthrgd/go-memset":        {[]string{"v0.0.0-20190904060434-6fb7a21f88f1"}, []string{""}},
	"github.com/tmthrgd/go-popcount":      {[]string{"v0.0.0-20190904054823-afb1ace8b04f"}, []string{""}},
	"github.com/zeebo/blake3":             {[]string{"v0.3.0"}, []string{"internal/alg/compress/compress_avx512", "internal/alg/compress/compress_sse41", "internal/alg/hash/hash_avx2", "internal/alg/hash/hash_avx512"}},
	"lukechampine.com/blake3":             {[]string{"v1.5.3"}, []string{"guts"}},
}

// portableFeatures are the list's packages without assembly that say which features the processor has, and with them whether the
// module's assembly runs. Nothing in their files shows it, so they are named.
var portableFeatures = []string{"github.com/tetratelabs/wazero/internal/platform"}

// portableNone and portableAll are the two words -module-portable takes beside import paths.
const (
	portableNone = "none"
	portableAll  = "all"
)

// parseModulePortable reads -module-portable's value: "none", "all", or import paths separated by commas.
func parseModulePortable(value string) ([]string, error) {
	var names []string

	for name := range strings.SplitSeq(value, ",") {
		if name = strings.Trim(strings.TrimSpace(name), "/"); name != "" {
			names = append(names, name)
		}
	}

	if len(names) > 1 && (slices.Contains(names, portableNone) || slices.Contains(names, portableAll)) {
		return nil, fmt.Errorf("-module-portable takes %q, %q, or a list of modules and packages, not both: %s", portableNone, portableAll, value)
	}

	for _, name := range names {
		// No import path begins with a dash: the value was left out, and the next option stands in its place.
		if strings.HasPrefix(name, "-") {
			return nil, fmt.Errorf("-module-portable needs a value, and the next word on the command line is %s: write %q, %q, or a list of modules and packages", name, portableNone, portableAll)
		}

		if name == "true" || name == "false" {
			return nil, fmt.Errorf("-module-portable takes %q, %q, or a list of modules and packages: %s", portableNone, portableAll, value)
		}
	}

	return names, nil
}

// portableChooser says who chose portable files for a package.
type portableChooser int

const (
	portableNobody portableChooser = iota
	portableByList                 // the package ran beside Go, and the rules can still refuse it
	portableByName                 // -module-portable named it, and a rule only warns
)

// portableChooserOf answers who chooses portable files for pkg, a package of a module.
func portableChooserOf(pkg *packages.Package, options Options) portableChooser {
	if slices.Equal(options.modulePortable, []string{portableNone}) {
		return portableNobody
	}

	if slices.ContainsFunc(options.modulePortable, func(name string) bool {
		return name == portableAll || name == pkg.PkgPath || name == pkg.Module.Path
	}) {
		return portableByName
	}

	if options.noPortableList {
		return portableNobody
	}

	if portableIsListed(pkg) {
		return portableByList
	}

	return portableNobody
}

// portableIsListed reports whether pkg is on go2cs's list.
func portableIsListed(pkg *packages.Package) bool {
	below := strings.TrimPrefix(strings.TrimPrefix(pkg.PkgPath, pkg.Module.Path), "/")

	return slices.Contains(portableModules[pkg.Module.Path].packages, below)
}

// portableOffer is a package that keeps its stubs though its module has portable files: nobody chose them.
type portableOffer struct {
	module string
	files  string
	listed bool // on go2cs's list, which an option of this run turned off
}

// unknownPortableNames says, at the end of a run, which names of -module-portable are neither a module nor a package whose
// files the run chooses.
func (m *ModuleConverter) unknownPortableNames() string {
	var text strings.Builder

	for _, name := range m.options.modulePortable {
		if name != portableNone && name != portableAll && !m.portableSeen[name] {
			fmt.Fprintf(&text, "\n-module-portable=%s: no module or package of this conversion has that name.", name)

			if path, _, versioned := strings.Cut(name, "@"); versioned {
				fmt.Fprintf(&text, " Write it without a version: %s", path)
			}

			text.WriteString("\n")
		}
	}

	return text.String()
}

// takePortableOffers says, at the end of a run, which stubs an option would replace, and forgets them.
func (m *ModuleConverter) takePortableOffers() string {
	offers := m.portableOffers
	m.portableOffers = nil

	maps.DeleteFunc(offers, func(path string, _ portableOffer) bool {
		_, converts := m.graph.packages[path]
		return !converts // a published package answers it (nugetSubstitution.go)
	})

	if len(offers) == 0 {
		return ""
	}

	var text strings.Builder

	text.WriteString("\nPackages above whose module also has Go files for such functions, meant for processors it has no assembly for:\n")

	listed, others := map[string]bool{}, map[string]bool{}

	for _, path := range slices.Sorted(maps.Keys(offers)) {
		offer := offers[path]
		fmt.Fprintf(&text, "  %s: %s\n", path, offer.files)

		if offer.listed {
			listed[offer.module] = true
		} else {
			others[offer.module] = true
		}
	}

	sentence := func(compared string, modules map[string]bool) {
		if len(modules) > 0 {
			fmt.Fprintf(&text, "%s To convert from them: -module-portable=%s\n", compared, strings.Join(slices.Sorted(maps.Keys(modules)), ","))
		}
	}

	sentence("go2cs has not compared them with the assembly.", others)
	sentence("These are on go2cs's list of packages compared with Go, which this run's options turned off.", listed)

	return text.String()
}

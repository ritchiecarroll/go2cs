// perfAotDefaults_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package repoguard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The Performance suite publishes its Native AOT column from the in-tree benchmark projects (PerformanceRunner,
// -p:PerfAot=true). Those projects reference golib's project, so they never read its buildTransitive targets, and
// until 2026-12-13 nothing imported go.lib.aot.targets for them: the suite published with the .NET SDK's method body
// folding and native debug symbols on, which no user of a converted program gets. A NuGet consumer gets golib's
// defaults from go.lib.targets and a -recurse conversion from the Directory.Build.targets it generates
// (moduleConverter_test.go); this pins the third importer. The import follows the PerfAot property group because the
// folding default keys on PublishAot at evaluation, and that group is what sets it.
//
// Measured 2026-12-13 on the i9 (4 of 24 CPUs, affinity 0xF), PerfChannel, one tree, one ILC release (10.0.16) and one
// publish command per arm: 725.6 s with folding on, 213.9 s with it off (ILC 680 s and 162 s); output identical to
// native Go in both. The runner's own readback of each publish's .ilc.rsp (Headline.AotDefaultsRefusals) is the half
// that sees a real evaluation; this is the half that runs without a publish.
func TestPerformanceTargetsImportTheAotDefaults(t *testing.T) {
	const rel = "src/tests/Performance/Directory.Build.targets"
	const importAt = `<Import Project="$(MSBuildThisFileDirectory)../../core/golib/buildTransitive/go.lib.aot.targets"`
	const guard = `'$(GoLibAotTargetsImported)' != 'true'`
	const gate = `<PropertyGroup Condition="'$(PerfAot)'=='true'">`

	root := repoRootFromPackageDir(t)

	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("cannot read %s: %v", rel, err)
	}

	text := strings.ReplaceAll(string(data), "\r\n", "\n")

	at := strings.Index(text, importAt)
	if at < 0 {
		t.Fatalf("%s does not import golib's go.lib.aot.targets (%s): the suite's Native AOT publish keeps the SDK's "+
			"method body folding and native debug symbols, which a converted program's own publish does not", rel, importAt)
	}

	if end := strings.Index(text[at:], "/>"); end < 0 || !strings.Contains(text[at:at+end], guard) {
		t.Errorf("%s imports go.lib.aot.targets without its guard %s", rel, guard)
	}

	g := strings.Index(text, gate)
	if g < 0 {
		t.Fatalf("%s has no %s property group", rel, gate)
	}

	if closes := strings.Index(text[g:], "</PropertyGroup>"); closes < 0 || at < g+closes {
		t.Errorf("%s imports go.lib.aot.targets before the PerfAot property group closes: the folding default reads "+
			"PublishAot at evaluation and would see it unset", rel)
	}
}

// deterministicPrune_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// The interface-inheritance prune in writePackageInfoFile drops a VALUE record whose interface is covered by a
// derived interface the same type also records. It walked interfaceInheritances (a map) and removed from the LIVE
// implementation sets, so over a two-level chain the result followed the walk order: with WithTicker ⊃ Clock ⊃
// PassiveClock all recorded for RealClock, visiting WithTicker→Clock first emptied Clock before Clock→PassiveClock
// ran, and PassiveClock's value record survived. Measured at the unfixed prune, pooled over every reading: 50
// conversions in 400 kept it, a rate of 0.125 (P3: 3/30, 5/30 and 32/280; lane H: 6/30, then this test's 7, 3 and 8
// of 40). The prune now intersects against the sets as they stood before it, so coverage is transitive and the
// record set is a function of the source.
//
// N conversions of the k8s.io/utils/clock shape must produce ONE record set, and it must be the pruned one. At the
// pooled rate, a converter with the order dependence escapes all N with probability 0.875^N: about 0.005 at 40
// conversions, about 1e-7 at the 120 used here.
func TestInterfaceInheritancePruneIsDeterministic(t *testing.T) {
	const conversions = 120

	forms := map[string]int{}

	for i := 0; i < conversions; i++ {
		dir := convertKnownIssueFixture(t, "example.com/dprune", map[string]string{
			"clock/clock.go": `package clock

type PassiveClock interface {
	Now() int
	Since(ts int) int
}

type Clock interface {
	PassiveClock
	Sleep(d int)
}

type WithTicker interface {
	Clock
	Tick(d int) int
}

type RealClock struct{ Base int }

func (c RealClock) Now() int         { return c.Base }
func (c RealClock) Since(ts int) int { return c.Base - ts }
func (RealClock) Sleep(d int)        {}
func (RealClock) Tick(d int) int     { return d * 2 }

var _ = WithTicker(RealClock{})
`,
			"main.go": "package main\n\nimport \"example.com/dprune/clock\"\n\nfunc main() { _ = clock.RealClock{Base: 1}.Now() }\n",
		})

		forms[interfaceImplementationRecords(t, filepath.Join(dir, "clock", "package_info.cs"))]++
	}

	if len(forms) != 1 {
		var report []string

		for form, count := range forms {
			report = append(report, strings.Repeat("-", 8)+" "+itoa(count)+" of "+itoa(conversions)+":\n"+form)
		}

		sort.Strings(report)
		t.Fatalf("%d conversions of one source produced %d record sets:\n%s", conversions, len(forms), strings.Join(report, "\n"))
	}

	for form := range forms {
		for _, covered := range []string{"GoImplement<RealClock, PassiveClock>]", "GoImplement<RealClock, Clock>]"} {
			if strings.Contains(form, covered) {
				t.Errorf("the value record %q is covered by WithTicker's and must be pruned:\n%s", covered, form)
			}
		}

		if !strings.Contains(form, "GoImplement<RealClock, WithTicker>]") {
			t.Errorf("the covering value record GoImplement<RealClock, WithTicker> is missing:\n%s", form)
		}
	}
}

// interfaceImplementationRecords returns the GoImplement lines of a package_info.cs, sorted.
func interfaceImplementationRecords(t *testing.T, path string) string {
	t.Helper()

	content, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	var records []string

	for _, line := range strings.Split(strings.ReplaceAll(string(content), "\r\n", "\n"), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "[assembly: GoImplement<") {
			records = append(records, strings.TrimSpace(line))
		}
	}

	sort.Strings(records)

	return strings.Join(records, "\n")
}

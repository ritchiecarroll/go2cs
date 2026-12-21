// boxViewsStamp_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ritchiecarroll/hashset"
)

// TestBoxViewsStampFollowsTheOwnPackagesFieldViews converts a module and reads the [GoBoxViews] stamps off the real
// package_info.cs (boxViewsStamp.go). lib takes field views three ways: Point and the generic Box[T] through the
// generated field property (`p.ᏑX`, go2cs-gen's `p.of(Point.ᏑX)`), Grid through an element of an array field
// (`g.at(Grid.ᏑCells, i)`, golib's `of(Grid.ᏑCells).at(i)`), and Holder through the address of a field promoted
// through value embeds (`h.of(Holder.ᏑInner)`), a box-form site no [GoFieldAccess] record lists, which only the text
// scan sees. cache's anonymous struct is lifted as cacheᴛ1 in a file visited after the site, so the scan reads
// the site through a deferred dynamic-type marker (`Ꮡcache.of(cacheᴛ1.ᏑOnce)` once resolved). All five are
// stamped, on their existing stub lines.
// Unviewed is never viewed, and a comment that quotes a view site of it must not count. Other is viewed only from
// app, a foreign package, so lib cannot see that use: it stays on the lazy flip, unstamped, and app (which declares
// no Other) gains no entry for it. Each arm first proves the emitted view site exists.
func TestBoxViewsStampFollowsTheOwnPackagesFieldViews(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/bv\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

type Point struct{ X, Y int }

type Box[T any] struct{ V T }

type Grid struct{ Cells [4]int }

type Inner struct{ N int }

type mid struct{ Inner }

type Holder struct{ mid }

type Unviewed struct{ A int }

type Other struct{ B int }

func Bump(p *Point) *int { return &p.X }

func Cell(g *Grid, i int) *int { return &g.Cells[i] }

func In(h *Holder) *Inner { return &h.Inner }

func Ref[T any](b *Box[T]) *T { return &b.V }

func Cached() { cache.Do(func() {}) }

// A comment that quotes a view site, .of(Unviewed.ᏑA), is not one.
func Read(u *Unviewed) int { return u.A }

type Plain struct{ A, B int }

type Outer struct{ mid }

// A read and a write through a pointer bind the generated field property, ref p.Value.f, which views nothing.
func Touch() int { p := &Plain{}; p.B = 2; return p.A }

func Local() int { type L struct{ y int }; p := &L{}; return p.y }

// A promoted read binds the promoted property, whose walk may view the embeds (a layout twin's chain).
func Deep() int { o := &Outer{}; return o.N }
`)
	// Declared in a file visited after lib.go, so lib.go's view site names the lifted anonymous struct through a
	// deferred dynamic-type marker, resolved only after every file is visited (os/user's cache, runtime's
	// mheap_central).
	writeModuleFile(t, filepath.Join(appDir, "lib", "zcache.go"), `package lib

import "sync"

var cache struct {
	sync.Once
	n int
}
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "example.com/bv/lib"

func field(o *lib.Other) *int { return &o.B }

func main() {
	_ = lib.Bump(&lib.Point{})
	_ = lib.Ref(&lib.Box[int]{})
	_ = lib.Cell(&lib.Grid{}, 1)
	_ = lib.In(&lib.Holder{})
	_ = lib.Read(&lib.Unviewed{})
	_ = field(&lib.Other{})
}
`)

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

	libDir := filepath.Join(options.go2csPath, "src", "example.com", "bv", "lib")
	libCode := readGenerated(t, filepath.Join(libDir, "lib.cs"))
	libInfo := readGenerated(t, filepath.Join(libDir, "package_info.cs"))
	appCode := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "bv", "main.cs"))
	appInfo := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "bv", "package_info.cs"))

	// The emission each arm reads its stamp against: the view sites, the foreign one through app's own record.
	for _, site := range []string{"p.ᏑX", "b.ᏑV", ".at(Grid.ᏑCells, i)", ".of(Holder.ᏑInner)", "Ꮡcache.of(cacheᴛ1.ᏑOnce)"} {
		if !strings.Contains(libCode, site) {
			t.Fatalf("lib.cs has no %q view site, so this test reads nothing:\n%s", site, libCode)
		}
	}

	if strings.Contains(libInfo, "GoFieldAccess(typeof(Holder))") {
		t.Fatalf("lib: Holder has a [GoFieldAccess] record, so its arm no longer isolates the text scan")
	}

	// The record-only arms: each type is listed in a [GoFieldAccess] record, and its site reads the field property.
	for _, record := range []string{"GoFieldAccess(typeof(Plain))", "GoFieldAccess(typeof(Local_L))", "GoFieldAccess(typeof(Outer))"} {
		if !strings.Contains(libInfo, record) {
			t.Fatalf("lib: package_info.cs has no %s, so its arm reads nothing:\n%s", record, libInfo)
		}
	}

	for _, site := range []string{"return p.A;", "p.B = 2;", "return p.y;", "return o.N;"} {
		if !strings.Contains(libCode, site) {
			t.Fatalf("lib.cs has no field-property site %q, so its arm reads nothing:\n%s", site, libCode)
		}
	}

	if !strings.Contains(appCode, "o.ᏑB") || !strings.Contains(appInfo, "lib_package.Other))]") {
		t.Fatalf("main.cs has no foreign view site of lib.Other with its record, so the foreign arm reads nothing:\n%s\n%s", appCode, appInfo)
	}

	// Each type's stub line, read whole: a stamp sits ahead of the entry's other attributes ([GoValueClone]).
	stub := func(declaration string) string {
		for _, line := range strings.Split(libInfo, "\n") {
			if line = strings.TrimSpace(line); strings.HasSuffix(line, declaration) {
				return line
			}
		}

		t.Fatalf("lib: package_info.cs has no %q stub:\n%s", declaration, libInfo)
		return ""
	}

	for declaration, stamped := range map[string]bool{
		"public partial struct Point {}":    true,
		"public partial struct Box<T> {}":   true,
		"public partial struct Grid {}":     true,
		"public partial struct Holder {}":   true,
		"partial struct cacheᴛ1 {}":         true,
		"public partial struct Inner {}":    false,
		"public partial struct Unviewed {}": false,
		"public partial struct Other {}":    false,
		"public partial struct Plain {}":    false,
		"partial struct Local_L {}":         false,
		"public partial struct Outer {}":    true,
	} {
		if line := stub(declaration); strings.HasPrefix(line, GoBoxViewsStamp) != stamped {
			t.Errorf("lib: stub %q, want stamped=%v", line, stamped)
		}
	}

	if n := strings.Count(libInfo, GoBoxViewsStamp); n != 6 {
		t.Errorf("lib: package_info.cs carries %d [GoBoxViews] stamps, want 6 (Point, Box<T>, Grid, Holder, cacheᴛ1, Outer):\n%s", n, libInfo)
	}

	if strings.Contains(appInfo, "GoBoxViews") || strings.Contains(appInfo, "struct Other") {
		t.Errorf("app: package_info.cs stamps or declares the foreign Other:\n%s", appInfo)
	}
}

// TestBoxViewSitesReadOwnSpellingsOnly pins recordBoxViewSites' reading of a site's qualifier: bare and own-class
// qualified names are own (internal/trace spells `trace_package.gState`), an imported class or alias is not, a
// `global::` path to the own class is own, a path to a same-named class in another namespace is not (crypto/ecdsa and
// crypto/internal/fips140/ecdsa are both ecdsa_package), and a site inside a line comment is not a site.
func TestBoxViewSitesReadOwnSpellingsOnly(t *testing.T) {
	saved := packageBoxViewTypes
	t.Cleanup(func() { packageBoxViewTypes = saved })
	packageBoxViewTypes = map[string]bool{}

	recordBoxViewSites(strings.Join([]string{
		`var a = Ꮡp.of(Bare.ᏑX);`,
		`var b = Ꮡg.of(trace_package.gState.ᏑrangeState);`,
		`var c = Ꮡs.of(global::go.@internal.trace_package.Pathed.ᏑY);`,
		`var d = Ꮡb.of(Generic<int>.ᏑV);`,
		`var e = Ꮡo.of(abi_package.MapType.ᏑKey);`,
		`var f = Ꮡr.of(syscall.RawSockaddrInet6.ᏑAddr);`,
		`var h = Ꮡt.of(global::go.@internal.fips140.trace_package.Namesake.ᏑW);`,
		`// Ꮡc.of(Commented.ᏑZ)`,
		`var g = 1; // trailing Ꮡc.of(Trailing.ᏑZ)`,
	}, "\n"), "go.@internal", "trace_package")

	want := map[string]bool{"Bare": true, "gState": true, "Pathed": true, "Generic": true}

	for name := range want {
		if !packageBoxViewTypes[name] {
			t.Errorf("own site of %s was not recorded; recorded %v", name, packageBoxViewTypes)
		}
	}

	for name := range packageBoxViewTypes {
		if !want[name] {
			t.Errorf("%s recorded, a foreign or commented site; want only %v", name, want)
		}
	}
}

// TestStampBoxViewsOnlyAdds pins the writer's pass: a viewed struct or class entry gains the stamp in front of its
// other attributes, an interface or an unviewed entry is untouched, a merged entry keeps the stamp it already has,
// and an unstamped twin of a stamped entry (a -tests variant over the production section) is dropped.
func TestStampBoxViewsOnlyAdds(t *testing.T) {
	saved := packageBoxViewTypes
	t.Cleanup(func() { packageBoxViewTypes = saved })
	packageBoxViewTypes = map[string]bool{"Point": true, "Pair": true, "Shape": true}

	got := stampBoxViews(hashset.NewHashSet([]string{
		"public partial struct Point {}",
		`[GoValueClone("a")] internal partial struct Pair<K, V> {}`,
		"public partial interface Shape {}",
		"internal partial struct quiet {}",
		"[GoBoxViews] internal partial struct merged {}",
		"internal partial struct merged {}",
	}))

	want := hashset.NewHashSet([]string{
		"[GoBoxViews] public partial struct Point {}",
		`[GoBoxViews] [GoValueClone("a")] internal partial struct Pair<K, V> {}`,
		"public partial interface Shape {}",
		"internal partial struct quiet {}",
		"[GoBoxViews] internal partial struct merged {}",
	})

	if !got.SetEqualsSet(want) {
		t.Errorf("stampBoxViews:\n got %v\nwant %v", got.Keys(), want.Keys())
	}
}

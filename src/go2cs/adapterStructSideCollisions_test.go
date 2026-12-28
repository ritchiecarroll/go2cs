// adapterStructSideCollisions_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The struct-side rule's pieces (adapterStructSideCollisions.go). The rows AdapterStructSideCollision
// (both axes, github.com/google/s2a-go's shape) and AdapterStructSideCollisionSingle (the struct axis,
// value and pointer) compile the shapes; these arms hold the converter half's arithmetic, which
// go2cs-gen's AdapterAxisDepth must reproduce.

const (
	s2aV1Struct = "go.github.com.google.s2a_go.@internal.proto.common_go_proto_package.Identity_Uid"
	s2aV2Struct = "go.github.com.google.s2a_go.@internal.proto.v2.common_go_proto_package.Identity_Uid"
	s2aV1Iface  = "go.github.com.google.s2a_go.@internal.proto.common_go_proto_package.isIdentity_IdentityOneof"
	s2aV2Iface  = "go.github.com.google.s2a_go.@internal.proto.v2.common_go_proto_package.isIdentity_IdentityOneof"
)

func TestAdapterQualifierSegments(t *testing.T) {
	for _, test := range []struct {
		spelling string
		want     []string
	}{
		{s2aV2Struct, []string{"common_go_proto", "v2", "proto", "internal", "s2a_go", "google", "com", "github", "go"}},
		{"go.example.a.util_package.Kind<go.@string>", []string{"util", "a", "example", "go"}},
		{"Shower", nil},
		{"main_package.Shower", []string{"main", "go"}},
		{"compress.gzip_package.Reader", []string{"gzip", "compress", "go"}},
		{"go.compress.gzip_package.Reader", []string{"gzip", "compress", "go"}},
		{"go.example.Outer.Inner", nil},
	} {
		if got := adapterQualifierSegments(test.spelling); !reflect.DeepEqual(got, test.want) {
			t.Errorf("adapterQualifierSegments(%q) = %q, want %q", test.spelling, got, test.want)
		}
	}
}

func TestAdapterQualifierSuffixAndDepth(t *testing.T) {
	v1 := adapterQualifierSegments(s2aV1Struct)
	v2 := adapterQualifierSegments(s2aV2Struct)

	if got := adapterQualifierSuffix(v2, 1); got != "common_go_proto_" {
		t.Errorf("depth 1 = %q, want the package prefix common_go_proto_", got)
	}

	if got := adapterQualifierSuffix(v2, 2); got != "v2_common_go_proto_" {
		t.Errorf("depth 2 = %q, want v2_common_go_proto_", got)
	}

	if got := adapterQualifierSuffix([]string{"pb"}, 3); got != "pb_" {
		t.Errorf("a depth past the chain = %q, want the whole chain pb_", got)
	}

	if got := adapterAxisDepthOf([][]string{v1, v2}); got != 2 {
		t.Errorf("s2a's two generations separate at depth %d, want 2 (proto_ against v2_)", got)
	}

	if got := adapterAxisDepthOf([][]string{{"bytes", "go"}, {"strings", "go"}}); got != 1 {
		t.Errorf("two package names separate at depth %d, want 1", got)
	}

	if got := adapterAxisDepthOf([][]string{{"util", "a", "x"}, {"util", "b", "x"}, {"util", "a", "y"}}); got != 3 {
		t.Errorf("a pair still equal at depth 2 takes %d, want 3", got)
	}
}

// Only a group whose foreign members share a package name takes a depth, so math/big's bytes.Reader
// and strings.Reader against io.ByteScanner — distinct package names — leave every name byte-identical.
func TestAdapterAxisDepthsOnlyForSharedPackageNames(t *testing.T) {
	pointer := computeAdapterAxisDepths([][2]string{
		{s2aV1Struct, s2aV1Iface},
		{s2aV2Struct, s2aV2Iface},
		{"go.bytes_package.Reader", "go.io_package.ByteScanner"},
		{"go.strings_package.Reader", "go.io_package.ByteScanner"},
	}, adapterGroupKey)

	key := adapterGroupKey(s2aV1Struct, s2aV1Iface)

	if pointer.structs[key] != 2 || pointer.interfaces[key] != 2 {
		t.Errorf("s2a's group depths = struct %d, interface %d; want 2 and 2", pointer.structs[key], pointer.interfaces[key])
	}

	for _, pair := range [][2]string{{"go.bytes_package.Reader", "go.io_package.ByteScanner"}, {"go.strings_package.Reader", "go.io_package.ByteScanner"}} {
		if key := adapterGroupKey(pair[0], pair[1]); pointer.needed(key) {
			t.Errorf("%v takes a depth, want none (its package names differ)", pair)
		}
	}

	value := computeAdapterAxisDepths([][2]string{
		{"go.example.com.kiadapter.a.util_package.Kind", "Shower"},
		{"go.example.com.kiadapter.b.util_package.Kind", "Shower"},
	}, valueAdapterGroupKey)

	valueKey := valueAdapterGroupKey("util_Kind", "Shower")

	if value.structs[valueKey] != 2 || value.interfaces[valueKey] != 0 {
		t.Errorf("the KnownIssues fixture's depths = struct %d, interface %d; want 2 and none (one local interface)", value.structs[valueKey], value.interfaces[valueKey])
	}
}

// One locality predicate on BOTH axes (P3's NIT2): under a test model, a LOCAL interface spelled through its
// package class is not foreign, as the generator's AdapterInterfacePrefix answers empty for its own package class.
// Counting it would give the group a depth the generator never computes, and the two would name the adapter apart.
func TestAdapterAxisDepthsLeaveALocalInterfaceOut(t *testing.T) {
	saved := testLocalTypePrefixes
	testLocalTypePrefixes = []string{"go.example.a.util_package"}
	defer func() { testLocalTypePrefixes = saved }()

	pairs := [][2]string{
		{"Kind", "go.example.a.util_package.Shower"},
		{"Kind", "go.example.b.util_package.Shower"},
	}
	depths := computeAdapterAxisDepths(pairs, adapterGroupKey)

	if key := adapterGroupKey(pairs[0][0], pairs[0][1]); depths.interfaces[key] != 0 {
		t.Errorf("a local interface spelled qualified gives the group interface depth %d, want none (one foreign member)", depths.interfaces[key])
	}

	testLocalTypePrefixes = nil

	if key := adapterGroupKey(pairs[0][0], pairs[0][1]); computeAdapterAxisDepths(pairs, adapterGroupKey).interfaces[key] != 2 {
		t.Errorf("control: with no local package class both members are foreign and the group takes depth 2")
	}
}

func TestAdapterAxisResolvedNames(t *testing.T) {
	pairs := [][2]string{{s2aV1Struct, s2aV1Iface}, {s2aV2Struct, s2aV2Iface}}
	depths := computeAdapterAxisDepths(pairs, adapterGroupKey)
	colliding := adapterNameCollisionSet(pairs)

	if got, want := adapterAxisResolvedName("common_go_proto_Identity_Uid", s2aV2Iface, s2aV2Struct, colliding, false, depths), "v2_common_go_proto_Identity_Uidжv2_common_go_proto_isIdentity_IdentityOneof"; got != want {
		t.Errorf("v2 = %q, want %q", got, want)
	}

	if got, want := adapterAxisResolvedName("common_go_proto_Identity_Uid", s2aV1Iface, s2aV1Struct, colliding, false, depths), "proto_common_go_proto_Identity_Uidжproto_common_go_proto_isIdentity_IdentityOneof"; got != want {
		t.Errorf("v1 = %q, want %q", got, want)
	}

	valuePairs := [][2]string{
		{"go.x.a.util_package.Kind", "Shower"},
		{"go.x.b.util_package.Kind", "Shower"},
	}
	valueDepths := computeAdapterAxisDepths(valuePairs, valueAdapterGroupKey)

	if got := valueAdapterAxisResolvedName("util_KindᴠShower", "util_Kind", "Shower", "go.x.b.util_package.Kind", valueAdapterNameCollisionSet(valuePairs), valueDepths); got != "b_util_KindᴠShower" {
		t.Errorf("value struct side = %q, want b_util_KindᴠShower", got)
	}
}

// TestAdapterStandardLibrarySideIsRooted holds the cast site's name to the generator's where one of two packages of
// one name is the standard library's, which a site can spell without the root.
func TestAdapterStandardLibrarySideIsRooted(t *testing.T) {
	for _, test := range []struct{ base, record, site, want string }{
		{"gzip_Reader", "go.compress.gzip_package.Reader", "compress.gzip_package.Reader", "go_compress_gzip_ReaderжNamer"},
		{"ast_Reader", "go.go.ast_package.Reader", "go.ast_package.Reader", "go_go_ast_ReaderжNamer"},
	} {
		pairs := [][2]string{{test.record, "Namer"}, {strings.Replace(test.record, "go.", "go.example.com.x.", 1), "Namer"}}
		site := adapterRecordSpelling(pairs, 0, test.site)

		if got := adapterAxisResolvedName(test.base, "Namer", site, adapterNameCollisionSet(pairs), false, computeAdapterAxisDepths(pairs, adapterGroupKey)); got != test.want {
			t.Errorf("%s = %q, want %q", test.site, got, test.want)
		}
	}
}

// A marker that carries no identity encodes exactly as before the identity existed, so every site that
// passes none — and every package with no struct-side group — is byte-identical; one that carries it
// round-trips the struct and interface parts unchanged.
func TestAdapterNameMarkerIdentity(t *testing.T) {
	if got, want := adapterNameMarker("pb_Identity_Uid", "Namer"), adapterNameMarkerPrefix+hex.EncodeToString([]byte("pb_Identity_Uid|Namer"))+adapterNameMarkerSuffix; got != want {
		t.Errorf("identity-free marker = %q, want the old payload %q", got, want)
	}

	marker := adapterNameMarker("pb_Identity_Uid", "Namer", s2aV2Struct)
	payload := marker[len(adapterNameMarkerPrefix) : len(marker)-len(adapterNameMarkerSuffix)]

	if structBase, iface, ok := adapterNameMarkerPair(payload); !ok || structBase != "pb_Identity_Uid" || iface != "Namer" {
		t.Errorf("pair = (%q, %q, %v), want (pb_Identity_Uid, Namer, true)", structBase, iface, ok)
	}

	if got := adapterNameMarkerIdentity(payload); got != s2aV2Struct {
		t.Errorf("identity = %q, want %q", got, s2aV2Struct)
	}

	value := valueAdapterNameMarker("util_KindᴠShower", "util_Kind", "Shower", "go.x.b.util_package.Kind")
	valuePayload := value[len(valueAdapterNameMarkerPrefix) : len(value)-len(valueAdapterNameMarkerSuffix)]

	if composed, structSimple, iface, ok := valueAdapterNameMarkerParts(valuePayload); !ok || composed != "util_KindᴠShower" || structSimple != "util_Kind" || iface != "Shower" {
		t.Errorf("value parts = (%q, %q, %q, %v)", composed, structSimple, iface, ok)
	}

	if got := valueAdapterNameMarkerIdentity(valuePayload); got != "go.x.b.util_package.Kind" {
		t.Errorf("value identity = %q", got)
	}

	if got, want := valueAdapterNameMarker("util_KindᴠShower", "util_Kind", "Shower"), valueAdapterNameMarkerPrefix+hex.EncodeToString([]byte("util_KindᴠShower|util_Kind|Shower"))+valueAdapterNameMarkerSuffix; got != want {
		t.Errorf("identity-free value marker changed: %q", got)
	}
}

// A test project's adapters are nested in its metadata file's class, and the class is named there by the same depth: klauspost/
// compress's lzw reads the standard library's lzw beside its own (CS0426 at lzw_test_package.lzw_ReaderжReader). An internal
// test spells the package's own type with its class and carries no identity.
func TestATestsAdaptersOfSameNamedPackagesTakeTheDepth(t *testing.T) {
	const own, std, reader = "global::go.github.com.klauspost.compress.lzw_package.Reader", "go.compress.lzw_package.Reader", "io_package.Reader"

	savedPairs, savedAnchors := emittedPointerAdapterPairs, emittedAdapterPairAnchors
	t.Cleanup(func() { emittedPointerAdapterPairs, emittedAdapterPairAnchors = savedPairs, savedAnchors })

	emittedPointerAdapterPairs = [][2]string{{own, reader}, {std, reader}, {"go.strings_package.Reader", reader}}
	emittedAdapterPairAnchors = map[string]string{}

	fileName := filepath.Join(t.TempDir(), "lzw_test.cs")
	casts := []string{adapterTypeRef(own, reader), adapterTypeRef("lzw_Reader", reader, own), adapterTypeRef("lzw_Reader", reader, "compress.lzw_package.Reader"), adapterTypeRef("strings_Reader", reader, "strings_package.Reader")}

	if err := os.WriteFile(fileName, []byte(strings.Join(casts, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}

	resolveAdapterNameMarkers([]string{fileName}, "lzw_test_package")

	got, err := os.ReadFile(fileName)

	if err != nil {
		t.Fatal(err)
	}

	want := []string{"klauspost_compress_lzw_ReaderжReader", "klauspost_compress_lzw_ReaderжReader", "go_compress_lzw_ReaderжReader", "strings_ReaderжReader"}

	for i, line := range strings.Fields(string(got)) {
		if line != "lzw_test_package."+want[i] {
			t.Errorf("cast %d = %q, want %q in lzw_test_package", i, line, want[i])
		}
	}
}

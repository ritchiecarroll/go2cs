// inlineArrayEmission_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// convertInlineArrayFixture converts a one-file package and returns its emitted C#, line endings normalized.
func convertInlineArrayFixture(t *testing.T, pkg string, source string) string {
	t.Helper()
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")
	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/"+pkg+"\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, pkg+".go"), source)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      "linux/amd64",
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
		hoistLiterals:       true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	return strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", pkg, pkg+".cs")), "\r\n", "\n")
}

// C1's review, M3: a KEYED array literal that initializes an inline field. Go's keys are constants, so each element
// lands at its position (a positional element after a key takes the next one), the gaps are the element's zero value,
// and the constructor zero-fills past the last element. libc carries 37 such literals in types it admits
// (Foffsets: [8]uint8{1: uint8(4)} and kin).
func TestInlineArrayKeyedLiteralTakesItsPositions(t *testing.T) {
	cs := convertInlineArrayFixture(t, "keyed", `package keyed

import "unsafe"

type T struct {
	Off [8]uint8
	N   [3]int32
	E   [2]int16
}

func view(p unsafe.Pointer) *T { return (*T)(p) }

var V = T{Off: [8]uint8{1: uint8(4), 5, 6}, N: [3]int32{2: 9}, E: [2]int16{}}
`)

	for _, want := range []string{
		`Off: new array8<uint8>(default, (uint8)4, 5, 6)`,
		`N: new array3<int32>(default, default, 9)`,
		`E: new array2<int16>()`,
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want %q:\n%s", want, cs)
		}
	}
}

// Stop line S2 (DESIGN-array-value-storage.md, part D): golib's gate derived Go's layout from the very declaration it
// checks, so an S22 whose [0]int16 carrier was missing passed. The converter now stamps Go's size and alignment from
// go/types on the declaration, and the gate holds the managed layout to the stamp.
func TestInlineArrayDeclarationCarriesGosSizeAndAlignment(t *testing.T) {
	cs := convertInlineArrayFixture(t, "stamp", `package stamp

import "unsafe"

type S22 struct {
	FforceAlignment [0]int16
	Fa              [5]int8
	Fpad            [1]byte
}

type Outer struct {
	B byte
	S S22
}

func view(p unsafe.Pointer) *Outer { return (*Outer)(p) }
`)

	for _, want := range []string{
		`[global::go.golib.GoInlineLayout(Size = 6, Align = 2), StructLayout(LayoutKind.Explicit, Size = 6)] partial struct S22`,
		`[global::go.golib.GoInlineLayout(Size = 8, Align = 2), StructLayout(LayoutKind.Explicit, Size = 8)] partial struct Outer`,
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want %q:\n%s", want, cs)
		}
	}
}

// [GoInlineLayout] lives in go.golib, which a converted project's global usings do not import. The converter adds
// `using go.golib;` only where an admitted struct holds an array field itself, so a file whose admitted structs hold
// none (a plain struct admitted because an admitted struct holds it by value) failed to build: CS0246 in
// x/sys/windows' setupapi_windows.cs, release-smoke win-x64 run 43622476546 (COORD 2026-11-14 19:23Z). The stamp is
// spelled fully qualified, as the converter's other go.golib names are.
var inlineLayoutStampModule = map[string]string{
	"pair.go": `package stamponly

type Pair struct {
	X int32
	Y int32
}
`,
	"holder.go": `package stamponly

import "unsafe"

type Holder struct {
	P Pair
	B [4]byte
}

func View(p unsafe.Pointer) *Holder { return (*Holder)(p) }
`,
}

// convertInlineLayoutStampModule converts the two-file module and returns its output root.
func convertInlineLayoutStampModule(t *testing.T) string {
	t.Helper()

	return convertInlineModule(t, "stamponly", inlineLayoutStampModule)
}

// convertInlineModule converts the module example.com/<name> made of files, for the host platform, and returns its
// output root.
func convertInlineModule(t *testing.T, name string, files map[string]string) string {
	t.Helper()
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")
	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/"+name+"\n\ngo 1.23\n")

	for file, source := range files {
		writeModuleFile(t, filepath.Join(appDir, file), source)
	}

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{goRoot: goRoot, goPath: build.Default.GOPATH, go2csPath: filepath.Join(root, "out"), recurse: true, targetPlatform: runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces: 4, preferVarDecl: true, useChannelOperators: true, hoistLiterals: true}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	return filepath.Join(options.go2csPath, "src", "example.com", name)
}

func TestInlineArrayLayoutStampIsFullyQualified(t *testing.T) {
	out := convertInlineLayoutStampModule(t)
	pair := strings.ReplaceAll(readGenerated(t, filepath.Join(out, "pair.cs")), "\r\n", "\n")

	if strings.Contains(pair, "using go.golib;") {
		t.Fatalf("pair.cs must not import go.golib, or the fixture cannot show the stamp resolving alone:\n%s", pair)
	}

	if want := `[global::go.golib.GoInlineLayout(Size = 8, Align = 4), StructLayout(LayoutKind.Explicit, Size = 8)] partial struct Pair`; !strings.Contains(pair, want) {
		t.Errorf("want %q:\n%s", want, pair)
	}
}

// The same module BUILT with the .NET SDK. GO2CS_INLINE_BUILD=1 runs it (it builds golib too, so it is opt-in like the
// cgo build arms).
func TestInlineArrayLayoutStampModuleBuilds(t *testing.T) {
	dotnet := requireInlineBuild(t)

	if built, err := buildConvertedInlineModule(t, dotnet, convertInlineLayoutStampModule(t)); err != nil {
		t.Fatalf("a module file whose only golib name is the layout stamp does not build: %v\n%s", err, built)
	}
}

// requireInlineBuild skips unless GO2CS_INLINE_BUILD=1 and returns the dotnet SDK the template's framework needs. These
// arms build golib too, so they are opt-in like the cgo build arms.
func requireInlineBuild(t *testing.T) string {
	t.Helper()

	if os.Getenv("GO2CS_INLINE_BUILD") != "1" {
		t.Skip("NOT RUN: set GO2CS_INLINE_BUILD=1 to build the converted module with the .NET SDK (Inconclusive, not a pass)")
	}

	framework := regexp.MustCompile(`<TargetFramework Condition="[^"]*">([^<]+)</TargetFramework>`).FindStringSubmatch(renderCsprojTemplate("Library", "", ""))

	if framework == nil {
		t.Fatal("the rendered template names no TargetFramework")
	}

	return requireDotnetSdk(t, framework[1])
}

// buildConvertedInlineModule builds the one project under out for the host and returns the tail of the build output.
// Each compiler error is logged as it reads.
func buildConvertedInlineModule(t *testing.T, dotnet, out string) (string, error) {
	t.Helper()

	projects, err := filepath.Glob(filepath.Join(out, "*.csproj"))

	if err != nil || len(projects) != 1 {
		t.Fatalf("the conversion wrote %d project files, want 1 (%v)", len(projects), err)
	}

	buildCmd := exec.Command(dotnet, cgoBuildArgs(t, projects[0], runtime.GOOS, "")...)
	buildCmd.Env = append(os.Environ(), "DOTNET_CLI_TELEMETRY_OPTOUT=1", "DOTNET_NOLOGO=1", "MSBUILDDISABLENODEREUSE=1")
	built, err := buildCmd.CombinedOutput()

	for _, line := range cgoCompilerErrors(string(built)) {
		t.Logf("READING build error %s", line)
	}

	return lastLines(strings.ReplaceAll(string(built), "\r\n", "\n"), 40), err
}

// A struct literal that stores a whole array value into an array field, as x/sys/windows' SockaddrBth.sockaddr does (four
// dereferences into RawSockaddrBth): each value converts to the field's member (go2cs-arrays-gen's conversion from
// array<T>). An array of arrays has no such conversion, so a value other than a literal there keeps the type out (Grid).
// The control, Pair, stores only an array literal, through the member's constructor.
var inlineLiteralStoreModule = map[string]string{
	"bth.go": `package literalstore

import "unsafe"

const AF_BTH = 32

type GUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type RawSockaddrBth struct {
	AddressFamily  [2]byte
	BtAddr         [8]byte
	ServiceClassId [16]byte
	Port           [4]byte
}

type SockaddrBth struct {
	BtAddr         uint64
	ServiceClassId GUID
	Port           uint32
	raw            RawSockaddrBth
}

func (sa *SockaddrBth) sockaddr() (unsafe.Pointer, int32) {
	family := AF_BTH
	sa.raw = RawSockaddrBth{
		AddressFamily:  *(*[2]byte)(unsafe.Pointer(&family)),
		BtAddr:         *(*[8]byte)(unsafe.Pointer(&sa.BtAddr)),
		Port:           *(*[4]byte)(unsafe.Pointer(&sa.Port)),
		ServiceClassId: *(*[16]byte)(unsafe.Pointer(&sa.ServiceClassId)),
	}
	return unsafe.Pointer(&sa.raw), int32(unsafe.Sizeof(sa.raw))
}

type Pair struct {
	A [2]byte
	N uint16
}

func View(p unsafe.Pointer) *Pair { return (*Pair)(p) }

func Make() Pair { return Pair{A: [2]byte{1, 2}, N: 3} }

type Grid struct{ M [2][2]byte }

func Fill(p unsafe.Pointer, m [2][2]byte) Grid { _ = (*Grid)(p); return Grid{M: m} }
`,
}

func TestInlineArrayStructLiteralStoresAWholeValue(t *testing.T) {
	out := convertInlineModuleWith(t, "literalstore", inlineLiteralStoreModule, "+...")
	cs := strings.ReplaceAll(readGenerated(t, filepath.Join(out, "bth.cs")), "\r\n", "\n")

	if !strings.Contains(cs, "StructLayout(LayoutKind.Explicit, Size = 30)] partial struct RawSockaddrBth {") || !strings.Contains(cs, "array2<byte> AddressFamily") {
		t.Errorf("want RawSockaddrBth held inline (its literal stores whole plain arrays):\n%s", cs)
	}

	if !strings.Contains(cs, "array2<array2<byte>> M;") || !strings.Contains(cs, "new Grid(M: m.ΔSelect(static Δe1 => (array2<byte>)Δe1)") {
		t.Errorf("want Grid held inline, and the array of arrays its literal stores converted by element:\n%s", cs)
	}

	if !strings.Contains(cs, "partial struct Pair {") || !strings.Contains(cs, "GoInlineLayout(Size = 4, Align = 2), StructLayout(LayoutKind.Explicit, Size = 4)] partial struct Pair {") {
		t.Errorf("want Pair held inline (its literal stores only an array literal):\n%s", cs)
	}
}

// The same module BUILT with the .NET SDK.
func TestInlineArrayStructLiteralStoreModuleBuilds(t *testing.T) {
	dotnet := requireInlineBuild(t)

	if built, err := buildConvertedInlineModule(t, dotnet, convertInlineModuleWith(t, "literalstore", inlineLiteralStoreModule, "+...")); err != nil {
		t.Fatalf("a struct literal storing a whole array value into an admitted field does not build: %v\n%s", err, built)
	}
}

// golang.org/x/sys decodes a RawSockaddrAny by reinterpreting it as each family's sockaddr (COORD 2026-11-14 13:56Z, the
// sqlite-cs wall), which reads the bytes that lie there only when both hold their arrays inline. So every use the package
// makes of those arrays must be spelled: a whole Addr copied, &Path[0], and a name copied into a raw form that lies
// beside the string (SockaddrNFCLLCP). One family kept out would take the Any and every other family with it.
func TestInlineArrayPairHoldsTheSockaddrDecodeInline(t *testing.T) {
	cs := strings.ReplaceAll(readGenerated(t, filepath.Join(convertInlineModuleWith(t, "sockaddr", map[string]string{"sockaddr.go": `package sockaddr

import "unsafe"

const (
	AF_UNIX = 1
	AF_INET = 2
)

type RawSockaddr struct {
	Family uint16
	Data   [14]int8
}

type RawSockaddrAny struct {
	Addr RawSockaddr
	Pad  [100]int8
}

type RawSockaddrInet4 struct {
	Family uint16
	Port   uint16
	Addr   [4]byte
	Zero   [8]uint8
}

type RawSockaddrUnix struct {
	Family uint16
	Path   [108]int8
}

type SockaddrInet4 struct {
	Port int
	Addr [4]byte
	raw  RawSockaddrInet4
}

func (sa *SockaddrInet4) sockaddr() (unsafe.Pointer, int32) {
	sa.raw.Family = AF_INET
	sa.raw.Addr = sa.Addr
	return unsafe.Pointer(&sa.raw), int32(unsafe.Sizeof(sa.raw))
}

type RawSockaddrNFCLLCP struct {
	Family           uint16
	Service_name     [63]uint8
	Service_name_len uint32
}

type SockaddrNFCLLCP struct {
	ServiceName string
	raw         RawSockaddrNFCLLCP
}

func (sa *SockaddrNFCLLCP) sockaddr() (unsafe.Pointer, int32) {
	copy(sa.raw.Service_name[:], sa.ServiceName)
	return unsafe.Pointer(&sa.raw), int32(unsafe.Sizeof(sa.raw))
}

func (rsa *RawSockaddrAny) Decode() (string, [4]byte) {
	switch rsa.Addr.Family {
	case 39:
		pp := (*RawSockaddrNFCLLCP)(unsafe.Pointer(rsa))
		return string(pp.Service_name[:pp.Service_name_len]), [4]byte{}
	case AF_UNIX:
		pp := (*RawSockaddrUnix)(unsafe.Pointer(rsa))
		n := 0
		for n < len(pp.Path) && pp.Path[n] != 0 {
			n++
		}
		return string(unsafe.Slice((*byte)(unsafe.Pointer(&pp.Path[0])), n)), [4]byte{}
	case AF_INET:
		pp := (*RawSockaddrInet4)(unsafe.Pointer(rsa))
		return "", pp.Addr
	}
	return "", [4]byte{}
}

func Wire(p unsafe.Pointer) *RawSockaddrAny { return (*RawSockaddrAny)(p) }
`}, "+..."), "sockaddr.cs")), "\r\n", "\n")

	if !strings.Contains(cs, `[global::go.golib.GoInlineLayout(Size = 16, Align = 2), StructLayout(LayoutKind.Explicit, Size = 16)] partial struct RawSockaddr {`) {
		t.Errorf("want RawSockaddr held inline:\n%s", cs)
	}

	for _, inline := range []string{"RawSockaddrAny", "RawSockaddrInet4", "RawSockaddrUnix", "RawSockaddrNFCLLCP"} {
		if !strings.Contains(cs, ")] partial struct "+inline+" {") {
			t.Errorf("want %s held inline:\n%s", inline, cs)
		}
	}

	for _, emitted := range []string{
		".ΔInlineSlice<uint8>()[..], sa.ServiceName);",
		"sa.raw.Addr = sa.Addr",
	} {
		if !strings.Contains(cs, emitted) {
			t.Errorf("missing %q:\n%s", emitted, cs)
		}
	}
}

// C1's review, M1: an inline array boxed into an interface crosses as its array<T> COPY, deep for a nested array, so a
// type switch, interface ==, a map key, reflect and fmt all see the one representation every other [N]T has.
func TestInlineArrayBoxesAsItsDeepArrayCopy(t *testing.T) {
	cs := convertInlineArrayFixture(t, "boxed", `package boxed

import (
	"fmt"
	"unsafe"
)

type T struct {
	B [2]uint8
	M [3][2]int16
	D [2][2][2]int8
}

func view(p unsafe.Pointer) *T { return (*T)(p) }

func sink(v any) {}

func use(v *T) {
	fmt.Println(v.B, v.M, v.M[1])
	sink(v.D)
	sink(v.B[0])
}
`)

	for _, want := range []string{
		`fmt.Println(v.B.ΔCopy(), v.M.ΔSelect(static Δe1 => Δe1.ΔCopy()), v.M[1].ΔCopy());`,
		`sink(v.D.ΔSelect(static Δe1 => Δe1.ΔSelect(static Δe2 => Δe2.ΔCopy())));`,
		`sink(v.B[0]);`,
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want %q:\n%s", want, cs)
		}
	}
}

// C1's review, m3: a consumer package reading an array field of a struct ANOTHER package admitted spells the same faces
// as the declaring package (len and cap the constant, range over the member, a literal through its constructor, boxing
// as the deep copy), read from that package's record. C1 counted 0 such sites in lib and libc; the fixture is the guard.
func TestInlineArrayForeignFieldSpellsTheFaces(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")
	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/two\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

import "unsafe"

type F struct {
	A [4]int32
	N int64
}

func View(p unsafe.Pointer) *F { return (*F)(p) }
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"

	"example.com/two/lib"
)

func main() {
	f := lib.F{A: [4]int32{1, 2}, N: 3}
	n := len(f.A) + cap(f.A)
	for i := range f.A {
		n += int(f.A[i])
	}
	for _, e := range f.A {
		n += int(e)
	}
	fmt.Println(n, f.A)
}
`)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{goRoot: goRoot, goPath: build.Default.GOPATH, go2csPath: filepath.Join(root, "out"), recurse: true, targetPlatform: "linux/amd64",
		indentSpaces: 4, preferVarDecl: true, useChannelOperators: true, hoistLiterals: true}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	cs := strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "two", "main.cs")), "\r\n", "\n")

	for _, want := range []string{
		`A: new array4<int32>(1, 2)`,
		`nint n = /* len(f.A) */ 4 + /* cap(f.A) */ 4;`,
		`foreach (var i in range(/* f.A */ 4))`,
		`range(f.A.ΔRangeSnapshot())`,
		`fmt.Println(n, f.A.ΔCopy());`,
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want %q:\n%s", want, cs)
		}
	}
}

// A defined type over an admitted struct: go-winio's `type GUID windows.GUID` (pkg/guid, v0.6.2). go2cs-gen lays the
// defined type out as a wrapper over its base, forwarding the base's fields, so guid.GUID holds windows.GUID's inline
// array8<byte> and, like windows.GUID, copies by value with no ΔClone. The converter keyed the defined type by its own
// name, which nothing admits, so it emitted g.ΔClone() at every value copy (CS1061 x13 in the i9's Windows TypeScript
// build, COORD 2026-11-15 01:19Z). Admission now follows the base: the defined type is held inline exactly when its base
// is, and its package's record says so, so a consumer one package further (the root here, pkg/etw in go-winio) reads
// it too. The pointer conversion back to the base, which go-winio's etw makes, needs the shared layout. Slicing the
// field from the defined type's package is not spelled here; that is the separate face question.
var inlineDefinedOverModule = map[string]string{
	"win/win.go": `package win

import "unsafe"

type GUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

func Register(g *GUID) uintptr { return uintptr(unsafe.Pointer(g)) }
`,
	"guid/guid.go": `package guid

import "example.com/definedover/win"

type GUID win.GUID

func FromParts(a uint32, d4 [8]byte) GUID {
	var g GUID
	g.Data1 = a
	for i := range d4 {
		g.Data4[i] = d4[i]
	}
	return g
}

func (g GUID) First() byte { return g.Data4[0] }

func Copy(g GUID) GUID {
	h := g
	return h
}
`,
	"definedover.go": `package definedover

import (
	"example.com/definedover/guid"
	"example.com/definedover/win"
)

type Provider struct {
	ID guid.GUID
}

func (p *Provider) Register() uintptr { return win.Register((*win.GUID)(&p.ID)) }

func Snapshot(p Provider) guid.GUID {
	id := p.ID
	return id
}
`,
}

func TestInlineArrayDefinedTypeFollowsItsBase(t *testing.T) {
	out := convertInlineModule(t, "definedover", inlineDefinedOverModule)
	guidCs := strings.ReplaceAll(readGenerated(t, filepath.Join(out, "guid", "guid.cs")), "\r\n", "\n")
	guidInfo := strings.ReplaceAll(readGenerated(t, filepath.Join(out, "guid", "package_info.cs")), "\r\n", "\n")
	rootCs := strings.ReplaceAll(readGenerated(t, filepath.Join(out, "definedover.cs")), "\r\n", "\n")

	if strings.Contains(guidCs, "ΔClone") {
		t.Errorf("guid.GUID is laid out over the admitted win.GUID and copies by value; want no ΔClone:\n%s", guidCs)
	}

	if !strings.Contains(guidInfo, `GoInlineArrayType("GUID")`) {
		t.Errorf("want guid's record to list GUID as held inline, so a consumer package reads it:\n%s", guidInfo)
	}

	if strings.Contains(rootCs, "ΔClone") {
		t.Errorf("a consumer of guid.GUID reads guid's record; want no ΔClone:\n%s", rootCs)
	}
}

// The same module BUILT with the .NET SDK: at the admission that keyed a defined type by its own name it fails with
// CS1061 ('GUID' does not contain a definition for 'ΔClone').
func TestInlineArrayDefinedTypeModuleBuilds(t *testing.T) {
	dotnet := requireInlineBuild(t)

	if built, err := buildConvertedInlineModule(t, dotnet, convertInlineModule(t, "definedover", inlineDefinedOverModule)); err != nil {
		t.Fatalf("a defined type over an admitted struct does not build: %v\n%s", err, built)
	}
}

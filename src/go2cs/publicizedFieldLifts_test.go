// publicizedFieldLifts_test.go - Gbtc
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
	"regexp"
	"runtime"
	"testing"
)

// crypto/tls's test half at Go 1.26 (found and rooted by P1): `type reportData struct { Results bogoResults; … }`
// publicizes the unexported bogoResults through an exported field, and bogoResults' exported field
// `Tests map[string]struct{ Actual, Expected string; IsUnexpected bool; Error string }` lifts to bogoResults_Tests.
// The lift stayed internal, so the public struct's public field named an internal type: CS0052 on the field and
// CS0050/CS0051 on the members TypeGenerator generates from it. A publicized struct's exported fields now carry their
// lifts, as a public signature's types do.
//
// Control: an unexported struct that nothing publicizes keeps its exported field's lift internal.

func TestAPublicizedStructsExportedFieldCarriesItsLift(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/pfl\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type bogoResults struct {
	Version int
	Tests   map[string]struct {
		Actual, Expected string
		IsUnexpected     bool
	}
}

type reportData struct {
	Results bogoResults
}

type quiet struct {
	Rows map[string]struct{ Name string }
}

func main() {
	r := reportData{}
	q := quiet{}
	fmt.Println(r.Results.Version, len(r.Results.Tests), len(q.Rows))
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

	dir := filepath.Join(options.go2csPath, "src", "example.com", "pfl")
	mainCS := readGenerated(t, filepath.Join(dir, "main.cs"))
	info := readGenerated(t, filepath.Join(dir, "package_info.cs"))

	for _, arm := range []struct {
		name, text, want string
	}{
		{"the premise: reportData's exported field publicizes bogoResults", info, "public partial struct bogoResults {}"},
		{"bogoResults' exported field carries its lift", info, "public partial struct bogoResults_Tests {}"},
		{"and the lift is declared public", mainCS, "public partial struct bogoResults_Tests"},
		{"control: nothing publicizes quiet, so its lift stays internal", info, "internal partial struct quiet_Rows {}"},
	} {
		if !regexp.MustCompile(regexp.QuoteMeta(arm.want)).MatchString(arm.text) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}
}

// x/text's unicode/cldr (COORD's x/text census at the T27 union): exported Common embeds unexported hidden, whose
// exported Alias is a pointer to an anonymous struct, lifted as hidden_Alias. Go promotes Alias onto Common and onto
// every exported struct embedding Common, and go2cs-gen writes those promoted accessors public, so the lift stayed
// internal under public members: CS0053 on the accessor and CS0050 on its Ꮡ reference. An exported struct's promoted
// fields now carry their lifts, through value and pointer embeds at any depth, as do the promoted fields of a struct
// another rule publicizes (the cascade fixpoint).
//
// Control: an unexported struct embedding hidden promotes nothing public, so a lift only it reaches stays internal.
func TestAnExportedStructsPromotedFieldCarriesItsLift(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/pfl\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type hidden struct {
	Alias *struct {
		Common
		Source string
	}
}

type Common struct {
	Type string
	hidden
}

type Era struct {
	*Common
}

type inner struct {
	Rows map[string]struct{ Name string }
}

type quiet struct {
	inner
}

type cells struct {
	Grid []struct{ X, Y int }
}

type holder struct {
	cells
}

type Report struct {
	Body holder
}

func main() {
	e := Era{Common: &Common{}}
	q := quiet{}
	r := Report{}
	fmt.Println(e.Alias == nil, len(q.Rows), len(r.Body.Grid))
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

	dir := filepath.Join(options.go2csPath, "src", "example.com", "pfl")
	mainCS := readGenerated(t, filepath.Join(dir, "main.cs"))
	info := readGenerated(t, filepath.Join(dir, "package_info.cs"))

	for _, arm := range []struct {
		name, text, want string
	}{
		{"Common's promoted Alias carries its lift", info, "public partial struct hidden_Alias {}"},
		{"and the lift is declared public", mainCS, "public partial struct hidden_Alias"},
		{"the fixpoint: Report's exported field publicizes holder, which promotes cells' Grid", info, "public partial struct cells_Grid {}"},
		{"control: nothing exported promotes inner's Rows, so its lift stays internal", info, "internal partial struct inner_Rows {}"},
	} {
		if !regexp.MustCompile(regexp.QuoteMeta(arm.want)).MatchString(arm.text) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}
}

// convertPublicizeFixture converts a one-file main package and returns its main.cs and package_info.cs.
func convertPublicizeFixture(t *testing.T, module string, source string) (string, string) {
	t.Helper()
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/"+module+"\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), source)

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

	dir := filepath.Join(options.go2csPath, "src", "example.com", module)

	return readGenerated(t, filepath.Join(dir, "main.cs")), readGenerated(t, filepath.Join(dir, "package_info.cs"))
}

// x/net's websocket (the atlas's CS0050 row): exported Conn embeds the unexported interface frameHandler, whose
// HandleFrame takes and returns the unexported frameReader. go2cs-gen implements an embedded interface on the struct
// that embeds it and writes each of its members as a PUBLIC method of that struct, so Conn.HandleFrame was public
// over an internal frameReader: CS0050 on the result, CS0051 on the parameter. A public struct's embedded interfaces,
// directly or through its embedded structs at any depth, now carry their members' signature types: every member,
// since the generated method is public whatever the Go method's case, and of the INSTANTIATED interface, so a generic
// embed's type arguments are substituted. The cascade fixpoint does the same for a struct another rule publicizes.
//
// An exported method promoted from an embedded STRUCT is there for another package, so its signature's types are public
// too (J482). Controls: an interface embedded only in an unexported struct exposes nothing, and an unexported method of
// an embedded struct is not there for another package, so neither publicizes its signature's types.
func TestAPublicStructsEmbeddedInterfaceCarriesItsMembersSignatureTypes(t *testing.T) {
	_, info := convertPublicizeFixture(t, "eis", `package main

import "fmt"

type reader interface{ Len() int }

type handler interface {
	Handle(r reader) (reader, error)
}

type Conn struct {
	handler
}

type cell[T any] struct{ v T }

type getter[T any] interface{ Get() cell[T] }

type Box struct{ getter[int] }

type mark struct{ m int }

type marker interface{ Mark() mark }

type inner struct{ marker }

type Outer struct{ *inner }

type secret struct{ k int }

type sealer interface{ seal() secret }

type Sealed struct{ sealer }

type note struct{ n int }

type notifier interface{ Notify() note }

type holder struct{ notifier }

type Report struct {
	Body holder
}

type quietValue struct{ q int }

type quietIface interface{ Quiet() quietValue }

type quiet struct{ quietIface }

type token struct{ s string }

type lexBase struct{}

func (lexBase) Next() token { return token{"next"} }

type spare struct{ s string }

func (lexBase) peek() spare { return spare{"peek"} }

type Lexer struct{ lexBase }

func main() {
	var l Lexer
	fmt.Println(Conn{}, Box{}, Outer{}, Sealed{}, Report{}, quiet{}, l.Next().s, l.peek().s)
}
`)

	for _, arm := range []struct {
		name, want string
	}{
		{"Conn's embedded handler names reader", "public partial interface reader {}"},
		{"a generic embed's member result, instantiated", "public partial struct cell<T> {}"},
		{"through an embedded pointer to a struct that embeds the interface", "public partial struct mark {}"},
		{"an unexported member is still a public method of the struct", "public partial struct secret {}"},
		{"the fixpoint: Report's exported field publicizes holder, which embeds notifier", "public partial struct note {}"},
		{"control: only an unexported struct embeds quietIface", "internal partial struct quietValue {}"},
		{"an exported method promoted from an embedded struct", "public partial struct token {}"},
		{"control: an unexported method of an embedded struct", "internal partial struct spare {}"},
	} {
		if !regexp.MustCompile(`(?m)^\s*(\[[^\]]*\] )?` + regexp.QuoteMeta(arm.want)).MatchString(info) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}
}

// A public signature names the types inside its generic instantiations and func types too. `func (Clock) Pair()
// Pair[mile]` is a public method over `Pair<mile>`, so mile must be public (CS0050), and `func (Clock) On(f
// func(tick))` a public method over `Action<tick>`, so tick must be (CS0051). The signature rule
// (collectSignatureTypes) recorded a generic's origin but not its type arguments, and stopped at a func type. It now
// walks both, at any depth, and through another package's generic (iter.Seq[item]).
//
// Controls: an unexported method's signature and an exported method of an unexported type nothing publicizes are not
// public surfaces, so the types only they name stay internal.
func TestAPublicSignaturesTypeArgumentsAndFuncTypesArePublicized(t *testing.T) {
	_, info := convertPublicizeFixture(t, "sta", `package main

import (
	"fmt"
	"iter"
)

type Pair[T any] struct{ V T }

type mile struct{ d int }

type tick struct{ n int }

type span struct{ s int }

type deep struct{ x int }

type item struct{ i int }

type quietA struct{ a int }

type quietB struct{ b int }

type Clock struct{}

func (Clock) Pair() Pair[mile] { return Pair[mile]{} }

func (Clock) On(f func(tick)) { f(tick{}) }

func (Clock) Nest() Pair[[]Pair[deep]] { return Pair[[]Pair[deep]]{} }

func (Clock) Items() iter.Seq[item] { return func(func(item) bool) {} }

func Make() func() (span, error) { return func() (span, error) { return span{}, nil } }

func (Clock) hidden(f func(quietA)) { f(quietA{}) }

type quietT struct{}

func (quietT) Show() Pair[quietB] { return Pair[quietB]{} }

func main() {
	var c Clock
	c.hidden(func(quietA) {})
	fmt.Println(c.Pair(), c.Nest(), quietT{}.Show())
}
`)

	for _, arm := range []struct {
		name, want string
	}{
		{"a generic result's type argument", "public partial struct mile {}"},
		{"a func parameter's parameter", "public partial struct tick {}"},
		{"a func result's result", "public partial struct span {}"},
		{"a type argument nested in a slice in a type argument", "public partial struct deep {}"},
		{"another package's generic", "public partial struct item {}"},
		{"control: an unexported method's func parameter", "internal partial struct quietA {}"},
		{"control: an exported method of an unpublicized unexported type", "internal partial struct quietB {}"},
	} {
		if !regexp.MustCompile(`(?m)^\s*(\[[^\]]*\] )?` + regexp.QuoteMeta(arm.want)).MatchString(info) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}
}

// parenMethodCalls_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards normalizeParenMethodCalls: a PARENTHESIZED method callee, `(p.Send)(c)`, is the same call as `p.Send(c)`, so
// each function below must emit exactly as its plain twin. Unwrapping the callee only where the call is emitted left
// the go and defer lowerings and the receiver-address analysis reading the parenthesized form as a method value:
// `go (p.Send)(c)` lost its bound lambda (CS1503), `defer (r.Move)(1)` and `(sb.WriteString)("x")` lost the
// receiver's box (CS1503/CS1620, CS1929). A parenthesized func VALUE, a func-typed field, a qualified function or
// a local func variable, reached C# with its parentheses, which C# reads as a cast (CS1525, CS0118, CS0426), and so
// did a parenthesized instantiated generic, `(gen[int])(9)` (CS0119, or CS1002 with two type arguments). A
// parenthesized BUILTIN, `(panic)(err)` or `(len)(s)`, is a callee the same Ident arm unwraps; nothing else pins it,
// so narrowing that arm to func-typed values would emit `(panic)(...)` (CS0246) with every other gate green.

package main

import (
	"go/build"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

func TestAParenthesizedMethodCalleeEmitsAsThePlainCall(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/pmc\n\ngo 1.23\n")

	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"
	"strings"
	"time"
	"unsafe"
)

type point struct{ x, y int }

func (p *point) Move(d int) { p.x += d }

func (p point) Send(c chan<- int, d int) { c <- p.x + d }

type holder struct{ *point }

type fields struct {
	fn  func() int
	add func(int) int
}

type outer struct{ f fields }

func plainGo(p *point, h holder, v point, c chan int) {
	go p.Send(c, 1)
	go h.Send(c, 2)
	go v.Send(c, 3)
}

func parenGo(p *point, h holder, v point, c chan int) {
	go (p.Send)(c, 1)
	go (h.Send)(c, 2)
	go (v.Send)(c, 3)
}

func plainDefer() (out int) {
	r := point{1, 2}
	defer func() { out = r.x }()
	defer r.Move(100)
	return 0
}

func parenDefer() (out int) {
	r := point{1, 2}
	defer func() { out = r.x }()
	defer (r.Move)(100)
	return 0
}

func plainBox() string {
	var sb strings.Builder
	sb.WriteString("built")
	return sb.String()
}

func parenBox() string {
	var sb strings.Builder
	(sb.WriteString)("built")
	return sb.String()
}

func plainValues(f fields, o outer, twice func(int) int, c chan int) {
	fmt.Println(f.fn(), f.add(2), o.f.add(3), strings.ToUpper("q"), twice(4))
	fmt.Println("paren", "func")
	defer f.fn()
	go o.f.add(<-c)
}

func parenValues(f fields, o outer, twice func(int) int, c chan int) {
	fmt.Println((f.fn)(), (f.add)(2), (o.f.add)(3), (strings.ToUpper)("q"), (twice)(4))
	(fmt.Println)("paren", "func")
	defer (f.fn)()
	go (o.f.add)(<-c)
}

func gen[T any](v T) T { return v }

func two[K comparable, V any](k K, v V) map[K]V { return map[K]V{k: v} }

type myInt int

type box[T any] struct{ v T }

func plainGeneric(fs []func() int, b box[int]) {
	fmt.Println(gen[int](9), two[string, int]("k", 1), fs[0](), myInt(6), time.Duration(5), box[int](b))
	defer gen[string]("d")
	go fs[0]()
}

func parenGeneric(fs []func() int, b box[int]) {
	fmt.Println((gen[int])(9), (two[string, int])("k", 1), (fs[0])(), (myInt)(6), (time.Duration)(5), (box[int])(b))
	defer (gen[string])("d")
	go (fs[0])()
}

func plainBuiltin(s []int, m map[string]int, ch chan int, err error) (r any) {
	defer func() { r = recover() }()
	s = append(s, len(s), cap(s))
	d := make([]int, 2)
	fmt.Println(copy(d, s), *new(int), min(1, 2), max(3, 4), real(complex(1, 2)), unsafe.Sizeof(err))
	delete(m, "k")
	clear(m)
	defer close(ch)
	defer panic(err)
	panic(err)
}

func parenBuiltin(s []int, m map[string]int, ch chan int, err error) (r any) {
	defer func() { r = (recover)() }()
	s = (append)(s, (len)(s), (cap)(s))
	d := (make)([]int, 2)
	fmt.Println((copy)(d, s), *(new)(int), (min)(1, 2), (max)(3, 4), (real)((complex)(1, 2)), (unsafe.Sizeof)(err))
	(delete)(m, "k")
	(clear)(m)
	defer (close)(ch)
	defer (panic)(err)
	(panic)(err)
}

func ifaceSize() uintptr { return unsafe.Sizeof((any)(nil)) }

func main() {
	c := make(chan int, 3)
	p := &point{1, 2}
	plainGo(p, holder{p}, *p, c)
	parenGo(p, holder{p}, *p, c)
	fmt.Println(plainDefer(), parenDefer(), plainBox(), parenBox())
	f := fields{func() int { return 7 }, func(d int) int { return d + 1 }}
	twice := func(d int) int { return d * 2 }
	c <- 1
	plainValues(f, outer{f}, twice, c)
	c <- 1
	parenValues(f, outer{f}, twice, c)
	fs := []func() int{f.fn}
	plainGeneric(fs, box[int]{1})
	parenGeneric(fs, box[int]{1})
	fmt.Println(ifaceSize())
	fmt.Println(plainBuiltin([]int{1}, map[string]int{"k": 1}, make(chan int), fmt.Errorf("plain")))
	fmt.Println(parenBuiltin([]int{1}, map[string]int{"k": 1}, make(chan int), fmt.Errorf("paren")))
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

	mainCs := strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "pmc", "main.cs")), "\r\n", "\n")

	// A function's emission runs from its name to the next declaration; its own name (a deferred closure's GoFunc
	// label carries it) is masked so the twins compare equal.
	body := func(name string) string {
		match := regexp.MustCompile(`(?s)static [^\n]* ` + name + `\((.*?)\n(?:internal|public|private) `).FindStringSubmatch(mainCs)

		if match == nil {
			t.Fatalf("no emitted function %s in:\n%s", name, mainCs)
		}

		return strings.ReplaceAll(match[1], name, "twin")
	}

	// A conversion keeps its parentheses: the source text echoed beside a folded constant keeps Go's spelling.
	if want := "/* unsafe.Sizeof((any)(nil)) */"; !strings.Contains(body("ifaceSize"), want) {
		t.Errorf("ifaceSize must echo its source as %s:\n%s", want, body("ifaceSize"))
	}

	for _, pair := range [][2]string{{"plainGo", "parenGo"}, {"plainDefer", "parenDefer"}, {"plainBox", "parenBox"}, {"plainValues", "parenValues"}, {"plainGeneric", "parenGeneric"}, {"plainBuiltin", "parenBuiltin"}} {
		if plain, paren := body(pair[0]), body(pair[1]); plain != paren {
			t.Errorf("%s must emit as %s:\nplain:\n%s\nparenthesized:\n%s", pair[1], pair[0], plain, paren)
		}
	}
}

// TestAParenthesizedCalleeInATestFileEmitsAsThePlainCall carries the normalization through the -tests driver, which
// loads the test variants itself: a parenthesized method, func-typed field or qualified function in an internal test
// file converts to the plain call there too. Before it the driver normalized no package, and `(i.set)(v)` reached C#
// as `(Ꮡi.set)(v)` (CS0118, CS0201).
func TestAParenthesizedCalleeInATestFileEmitsAsThePlainCall(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the -tests driver over a module fixture")
	}

	appDir := filepath.Join(t.TempDir(), "app")

	writeModuleFiles(t, appDir, map[string]string{
		"go.mod": "module example.com/pmctests\n\ngo 1.23\n",
		"main.go": `package main

type tinner struct {
	v  int
	fn func() int
}

func (i *tinner) set(v int) { i.v = v }

func main() {}
`,
		"main_test.go": `package main

import (
	"strings"
	"testing"
)

func viaParenSet(i *tinner, v int) {
	(i.set)(v)
}

func twinParenSet(i *tinner, v int) {
	i.set(v)
}

func viaParenField(i *tinner) int {
	return (i.fn)()
}

func twinParenField(i *tinner) int {
	return i.fn()
}

func viaParenQualified() string {
	return (strings.ToUpper)("q")
}

func twinParenQualified() string {
	return strings.ToUpper("q")
}

func TestParen(t *testing.T) {
	i := &tinner{fn: func() int { return 1 }}
	viaParenSet(i, 2)

	if i.v != 2 || viaParenField(i) != 1 || viaParenQualified() != "Q" {
		t.Fatal("a parenthesized callee")
	}

	twinParenSet(i, 2)
	_ = twinParenField(i)
	_ = twinParenQualified()
}
`,
	})

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	testsOut := t.TempDir()
	resetPackageState(&packages.Package{})
	packageNamespace = "go"

	options := Options{
		goRoot:              goRoot,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
		convertTests:        true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
	}

	saved := hasSiblingInternalTestFiles
	hasSiblingInternalTestFiles = true
	t.Cleanup(func() { hasSiblingInternalTestFiles = saved })

	if err := processTestConversion(appDir, testsOut, options); err != nil {
		t.Fatalf("processTestConversion: %v", err)
	}

	emitted, err := filepath.Glob(filepath.Join(testsOut, "*.cs"))

	if err != nil || len(emitted) == 0 {
		t.Fatalf("the -tests driver wrote no C# (%v)", err)
	}

	var all strings.Builder

	for _, path := range emitted {
		data, err := os.ReadFile(path)

		if err != nil {
			t.Fatal(err)
		}

		all.Write(data)
	}

	for _, shape := range []string{"ParenSet", "ParenField", "ParenQualified"} {
		sameBody(t, "-tests", all.String(), shape)
	}
}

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
// receiver's box (CS1503/CS1620, CS1929). A parenthesized func-typed field keeps its parentheses.

package main

import (
	"go/build"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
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
)

type point struct{ x, y int }

func (p *point) Move(d int) { p.x += d }

func (p point) Send(c chan<- int, d int) { c <- p.x + d }

type holder struct{ *point }

type fields struct{ fn func() int }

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

func field(f fields) int { return (f.fn)() }

func main() {
	c := make(chan int, 3)
	p := &point{1, 2}
	plainGo(p, holder{p}, *p, c)
	parenGo(p, holder{p}, *p, c)
	fmt.Println(plainDefer(), parenDefer(), plainBox(), parenBox(), field(fields{func() int { return 7 }}))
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

	for _, pair := range [][2]string{{"plainGo", "parenGo"}, {"plainDefer", "parenDefer"}, {"plainBox", "parenBox"}} {
		if plain, paren := body(pair[0]), body(pair[1]); plain != paren {
			t.Errorf("%s must emit as %s:\nplain:\n%s\nparenthesized:\n%s", pair[1], pair[0], plain, paren)
		}
	}

	// A func-typed FIELD is a value, not a method: the parentheses stay where Go wrote them.
	if want := "(f.fn)()"; !strings.Contains(mainCs, want) {
		t.Errorf("want %q: a parenthesized func-typed field keeps its parentheses:\n%s", want, mainCs)
	}
}

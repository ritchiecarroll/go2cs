// methodValuePastPointerRefusal_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"strings"
	"testing"
)

const methodValuePastPointerLib = `package lib

type counter struct{ n int }

func (c *counter) Bump()   { c.n++ }
func (c *counter) Next() int { c.n++; return c.n }
func (c counter) Read() int { return c.n }

// In embeds its unexported embed by pointer.
type In struct{ *counter }

func NewIn() *In { return &In{&counter{}} }

// Plain embeds it by value.
type Plain struct{ counter }

// Tally is exported, reached past the unexported value hop link.
type Tally struct{ total int }

func (t Tally) Total() int { return t.total }

func (t *Tally) Add() { t.total++ }

type link struct{ *Tally }

type Chain struct{ link }

func NewChain() *Chain { return &Chain{link{&Tally{}}} }

// Deep has the pointer one hop further down, past a second unexported hop.
type inner struct{ *counter }

type Deep struct{ inner }

func NewDeep() *Deep { return &Deep{inner{&counter{}}} }

// Row's unexported embed is itself the last pointer, and Tally is a value below it: Row -> *cell -> Tally.
type cell struct{ Tally }

type Row struct{ *cell }

func NewRow() *Row { return &Row{&cell{}} }

// Panel reaches the exported pointer Frame past the unexported value hop rim, and Spot is a value below it:
// Panel -> rim -> *Frame -> Spot.
type Spot struct{ at int }

func (s *Spot) Nudge() { s.at++ }

type Frame struct{ Spot }

type rim struct{ *Frame }

type Panel struct{ rim }

func NewPanel() *Panel { return &Panel{rim{&Frame{}}} }
`

func writeMethodValuePastPointerModule(t *testing.T, mainSource string) string {
	t.Helper()

	dir := t.TempDir()
	writeModuleFiles(t, dir, map[string]string{
		"go.mod":     "module example/mvp\n\ngo 1.24\n",
		"lib/lib.go": methodValuePastPointerLib,
		"main.go":    mainSource,
	})

	return dir
}

// TestMethodValuePastPointerRefusedThroughTheCommandLine: the shape is refused by name at the conversion, not left to
// the C# build's CS0122 on an internal field, and the run exits non-zero.
func TestMethodValuePastPointerRefusedThroughTheCommandLine(t *testing.T) {
	dir := writeMethodValuePastPointerModule(t, "package main\n\nimport \"example/mvp/lib\"\n\ntype h struct{ *lib.In }\n\nfunc main() {\n\tp := h{lib.NewIn()}\n\tread := p.Read\n\t_ = read\n}\n")

	stderr, err := runConverterOnFixture(t, dir, "CGO_ENABLED=0")

	if err == nil {
		t.Fatalf("p.Read binds a copy past lib's unexported embed; the conversion must be refused with a non-zero exit\nstderr:\n%s", stderr)
	}

	if !strings.Contains(stderr, "Refusing to convert: package example/mvp") {
		t.Errorf("the human-readable refusal line is missing\nstderr:\n%s", stderr)
	}

	requireStderrLine(t, stderr, dir, "main.go", "(9,12): error GO2CS2026: the method value p.Read binds example/mvp/lib.counter.Read, a value method promoted through example/mvp/lib's unexported pointer embed counter, which go2cs does not convert: "+
		"Go binds a copy of the example/mvp/lib.counter it reaches, and the converted code cannot name example/mvp/lib's unexported embed to take that copy; "+
		"call the method inside a func literal instead (`func() { p.Read(...) }`), which reads the example/mvp/lib.counter at the call rather than at the binding "+
		"(docs/KnownIssues.md#method-value-past-unexported-embed-refused)")
}

// TestMethodValuePastPointerSites: each binding form past a pointer beyond the unexported hop is refused, and each near
// miss converts: a plain call, a value-only tail (the walk stops at the struct holding the hop), an exported field Go
// promotes past the hop (named in its place), and an unexported embed of the converting package itself.
func TestMethodValuePastPointerSites(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		refused int
	}{
		// Refused.
		{"method value", `func main() { p := h{lib.NewIn()}; f := p.Read; _ = f }`, 1},
		{"method value through a pointer receiver expression", `func main() { p := &h{lib.NewIn()}; f := p.Read; _ = f }`, 1},
		{"deferred call", `func main() { p := h{lib.NewIn()}; defer p.Read() }`, 1},
		{"go statement", `func main() { p := h{lib.NewIn()}; go p.Read() }`, 1},
		{"argument", `func use(f func() int) {}; func main() { p := h{lib.NewIn()}; use(p.Read) }`, 1},
		{"package-level var", `var p = h{lib.NewIn()}; var f = p.Read; func main() {}`, 1},
		{"pointer past a second unexported hop", `type d struct{ *lib.Deep }; func main() { x := d{lib.NewDeep()}; f := x.Read; _ = f }`, 1},
		{"the foreign struct itself", `func main() { p := lib.NewIn(); f := p.Read; _ = f }`, 1},
		{"two bindings", `func main() { p := h{lib.NewIn()}; f, g := p.Read, p.Read; _, _ = f, g }`, 2},
		{"deferred pointer method", `func main() { p := h{lib.NewIn()}; defer p.Bump() }`, 1},
		{"go statement of a pointer method", `func main() { p := h{lib.NewIn()}; go p.Bump() }`, 1},
		{"deferred pointer method with a result", `func main() { p := h{lib.NewIn()}; defer p.Next() }`, 1},
		{"deferred pointer method through a value embed of the foreign struct", `type hv struct{ lib.In }; func main() { x := &hv{*lib.NewIn()}; defer x.Bump() }`, 1},
		{"deferred pointer method past a second unexported hop", `type d struct{ *lib.Deep }; func main() { x := d{lib.NewDeep()}; defer x.Bump() }`, 1},
		{"method value of a pointer method", `func main() { p := h{lib.NewIn()}; f := p.Bump; _ = f }`, 1},
		{"pointer method value as an argument", `func use(f func()) {}; func main() { p := h{lib.NewIn()}; use(p.Bump) }`, 1},
		{"deferred pointer method on a value below an unexported pointer", `type r struct{ *lib.Row }; func main() { x := r{lib.NewRow()}; defer x.Add() }`, 1},
		{"go statement of a pointer method on a value below an unexported pointer", `type r struct{ *lib.Row }; func main() { x := r{lib.NewRow()}; go x.Add() }`, 1},
		{"method value of a pointer method on a value below an unexported pointer", `type r struct{ *lib.Row }; func main() { x := &r{lib.NewRow()}; f := x.Add; _ = f }`, 1},

		// Converts.
		{"plain call", `func main() { p := h{lib.NewIn()}; _ = p.Read() }`, 0},
		{"parenthesized call", `func main() { p := h{lib.NewIn()}; _ = (p.Read)() }`, 0},
		{"value-only tail", `type v struct{ *lib.Plain }; func main() { x := v{&lib.Plain{}}; f := x.Read; _ = f }`, 0},
		{"exported field promoted past the hop", `type c struct{ *lib.Chain }; func main() { x := c{lib.NewChain()}; f := x.Total; defer x.Total(); _ = f }`, 0},
		{"plain call of a pointer method", `func main() { p := h{lib.NewIn()}; p.Bump() }`, 0},
		{"deferred pointer method past an exported field Go promotes", `type c struct{ *lib.Chain }; func main() { x := c{lib.NewChain()}; defer x.Add(); go x.Add() }`, 0},
		{"pointer method on a value below a pointer Go promotes past the hop", `type p2 struct{ *lib.Panel }; func main() { x := p2{lib.NewPanel()}; defer x.Nudge(); go x.Nudge(); f := x.Nudge; _ = f }`, 0},
		{"pointer method on another package's unexported value below the last pointer", `type pl struct{ *lib.Plain }; func main() { x := pl{&lib.Plain{}}; defer x.Bump(); go x.Bump(); f := x.Bump; _ = f }`, 0},
		{"method value of a pointer method on a value below an unexported pointer, called", `type r struct{ *lib.Row }; func main() { x := r{lib.NewRow()}; x.Add() }`, 0},
		{"deferred pointer method through the own package's unexported embed", `type own struct{ n int }; func (o *own) Inc() { o.n++ }; type w struct{ *own }; func main() { x := w{&own{}}; defer x.Inc() }`, 0},
		{"own package's unexported embed", `type own struct{ n int }; func (o own) Get() int { return o.n }; type w struct{ *own }; func main() { x := w{&own{}}; f := x.Get; _ = f }`, 0},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			source := "package main\n\nimport \"example/mvp/lib\"\n\ntype h struct{ *lib.In }\n\nvar _ h\n\n" + c.body + "\n"
			refusal := refuseMethodValuesPastPointer(loadProductionForDir(t, writeMethodValuePastPointerModule(t, source)))

			got := 0

			if refusal != nil {
				got = len(refusal.sites)
			}

			if got != c.refused {
				var texts []string

				if refusal != nil {
					for _, site := range refusal.sites {
						texts = append(texts, site.position.String()+": "+site.text)
					}
				}

				t.Fatalf("refused %d site(s), want %d\n%s", got, c.refused, strings.Join(texts, "\n"))
			}

			if refusal != nil && !strings.Contains(refusal.sites[0].text, "docs/KnownIssues.md#method-value-past-unexported-embed-refused") {
				t.Errorf("the diagnostic does not point at its known issue: %s", refusal.sites[0].text)
			}
		})
	}
}

// TestDeferredPointerMethodPastPointerText pins the diagnostic of a deferred pointer method past the unexported embed:
// Go binds the pointer at the statement, and the func literal it suggests reads it at the call.
func TestDeferredPointerMethodPastPointerText(t *testing.T) {
	source := "package main\n\nimport \"example/mvp/lib\"\n\ntype h struct{ *lib.In }\n\nfunc main() {\n\tp := h{lib.NewIn()}\n\tdefer p.Bump()\n}\n"
	refusal := refuseMethodValuesPastPointer(loadProductionForDir(t, writeMethodValuePastPointerModule(t, source)))

	if refusal == nil || len(refusal.sites) != 1 {
		t.Fatalf("defer p.Bump() binds the *counter past lib's unexported embed; want 1 refused site, got %v", refusal)
	}

	want := "the deferred call of p.Bump binds *example/mvp/lib.counter.Bump, a pointer method promoted through example/mvp/lib's unexported pointer embed counter, which go2cs does not convert: " +
		"Go binds the *example/mvp/lib.counter it reaches, and the converted code cannot name example/mvp/lib's unexported embed to read that pointer; " +
		"call the method inside a func literal instead (`defer func() { p.Bump(...) }()`), which reads the pointer at the call rather than at the statement " +
		"(docs/KnownIssues.md#method-value-past-unexported-embed-refused)"

	if got := refusal.sites[0].text; got != want {
		t.Errorf("diagnostic text\n got: %s\nwant: %s", got, want)
	}

	if line := refusal.sites[0].position.Line; line != 9 {
		t.Errorf("refused at line %d, want 9 (the deferred selector)", line)
	}
}

// TestPointerMethodValuePastPointerText pins the diagnostic of a pointer method VALUE past the unexported embed: Go binds
// the pointer at the binding, and the func literal it suggests reads it at the call.
func TestPointerMethodValuePastPointerText(t *testing.T) {
	source := "package main\n\nimport \"example/mvp/lib\"\n\ntype h struct{ *lib.In }\n\nfunc main() {\n\tp := h{lib.NewIn()}\n\tf := p.Bump\n\t_ = f\n}\n"
	refusal := refuseMethodValuesPastPointer(loadProductionForDir(t, writeMethodValuePastPointerModule(t, source)))

	if refusal == nil || len(refusal.sites) != 1 {
		t.Fatalf("f := p.Bump binds the *counter past lib's unexported embed; want 1 refused site, got %v", refusal)
	}

	want := "the method value p.Bump binds *example/mvp/lib.counter.Bump, a pointer method promoted through example/mvp/lib's unexported pointer embed counter, which go2cs does not convert: " +
		"Go binds the *example/mvp/lib.counter it reaches, and the converted code cannot name example/mvp/lib's unexported embed to read that pointer; " +
		"call the method inside a func literal instead (`func() { p.Bump(...) }`), which reads the pointer at the call rather than at the binding " +
		"(docs/KnownIssues.md#method-value-past-unexported-embed-refused)"

	if got := refusal.sites[0].text; got != want {
		t.Errorf("diagnostic text\n got: %s\nwant: %s", got, want)
	}
}

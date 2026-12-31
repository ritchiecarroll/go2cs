// unsizedZeroUse_test.go - Gbtc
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

// TestAnArrayTypeArgumentIsWarnedWhereItsZeroIsBuilt: a queue of `[2]int` whose Pop has `var zero T` converts and builds, and the
// program panics when Pop runs (issue 104). The conversion says so where the program names the array: through a constructor,
// for a type of this package and of another one, once for each generic and array type. A named array has no such zero, and
// neither has a container whose code builds none, nor a comma-ok read that shows none, nor a function where the zero is only
// asked for on the way to another text.
func TestAnArrayTypeArgumentIsWarnedWhereItsZeroIsBuilt(t *testing.T) {
	module := t.TempDir()

	writeModuleFiles(t, module, map[string]string{
		"go.mod": "module example.com/app\n\ngo 1.24\n",
		"lib/lib.go": `package lib

type Stack[T any] struct{ items []T }

func New[T any]() *Stack[T]  { return &Stack[T]{} }
func (s *Stack[T]) Push(x T) { s.items = append(s.items, x) }
func (s *Stack[T]) Pop() (x T, ok bool) {
	if n := len(s.items); n > 0 {
		x, ok = s.items[n-1], true
		s.items = s.items[:n-1]
	}
	return
}
`,
		"main.go": `package main

import "example.com/app/lib"

type cell [2]int

type Queue[T any] struct{ items []T }

func NewQueue[T any](xs ...T) *Queue[T] { return &Queue[T]{items: xs} }
func (q *Queue[T]) Pop() (T, bool) {
	var zero T
	if len(q.items) == 0 {
		return zero, false
	}
	x := q.items[0]
	q.items = q.items[1:]
	return x, true
}

type Bag[T any] struct{ items map[string]T }

func (b Bag[T]) Len() int          { return len(b.items) }
func (b Bag[T]) Has(k string) bool { _, ok := b.items[k]; return ok }

// The zero of new(T) is overwritten before anything reads it, and a range variable's box starts with its value: no zero is built.
func box[T any](v T) *T {
	p := new(T)
	*p = v
	return p
}
func pointers[T any](xs []T) (out []*T) {
	for _, v := range xs {
		out = append(out, &v)
	}
	return
}

func main() {
	_, _ = box([2]int{}), pointers([][2]int{{1}})
	q := NewQueue([2]int{1, 2}) // WARN Queue.Pop [2]int
	r := NewQueue([2]int{3, 4})
	var s Queue[[3]string] // WARN Queue.Pop [3]string
	l := lib.New[[2]int]() // WARN Stack.Pop [2]int
	c, d := NewQueue(cell{}), lib.New[cell]()
	b := Bag[[2]int]{}
	println(len(q.items), len(r.items), len(s.items), l != nil, c != nil, d != nil, b.Len(), b.Has("a"))
}
`,
	})

	output, exit := runCLIExit(t, module, "-recurse=module", "-go2cspath", t.TempDir(), ".", t.TempDir())

	if exit != 0 {
		t.Fatalf("exit %d; want a warning and no refusal\n%s", exit, output)
	}

	var warnings []string

	for _, line := range strings.Split(output, "\n") {
		if strings.Contains(line, "GO2CS2019") {
			warnings = append(warnings, line)
		}
	}

	wants := [][]string{
		{"main.go(40,7)", "panics when Queue.Pop builds", "[2]int", "`type cell [2]int`"},
		{"main.go(42,8)", "panics when Queue.Pop builds", "[3]string", "`type cell [3]string`"},
		{"main.go(43,11)", "panics when Stack.Pop builds", "[2]int", "`type cell [2]int`"},
	}

	if len(warnings) != len(wants) {
		t.Fatalf("want %d warnings, got %d:\n%s", len(wants), len(warnings), strings.Join(warnings, "\n"))
	}

	for i, want := range wants {
		for _, part := range want {
			if !strings.Contains(warnings[i], part) {
				t.Errorf("warning %d lacks %q:\n%s", i, part, warnings[i])
			}
		}
	}
}

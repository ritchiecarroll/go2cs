package main

import (
	"os"
	"path/filepath"
	"testing"
)

// A package whose cgo-off load swaps its cgo files for a `!cgo` stub (go-sqlite3's static_mock.go, every method
// returning "requires cgo") compiles with cgo off and does nothing: it needs -cgo as surely as one that does not
// load. The control is a package whose cgo-off file set differs by a file with no cgo constraint.
func TestNeedsCgoScoresACgoOffStub(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("binding.go", "package p\n\nimport \"C\"\n")
	write("common.go", "package p\n")
	write("static_mock.go", "//go:build !cgo\n\npackage p\n")
	write("pure.go", "//go:build purego\n\npackage p\n")

	on := &pkg{Dir: dir, GoFiles: []string{"common.go"}, CgoFiles: []string{"binding.go"}}
	stub := &pkg{Dir: dir, GoFiles: []string{"common.go", "static_mock.go"}}
	if !needsCgo(on, stub) {
		t.Errorf("a cgo-off load that selects a !cgo stub must score needs -cgo")
	}
	other := &pkg{Dir: dir, GoFiles: []string{"common.go", "pure.go"}}
	if needsCgo(on, other) {
		t.Errorf("a cgo-off file set that differs by a file with no cgo constraint must not score needs -cgo")
	}
	if !needsCgo(on, nil) {
		t.Errorf("a package that does not load with cgo off must still score needs -cgo")
	}
	if needsCgo(&pkg{Dir: dir, GoFiles: []string{"common.go"}}, stub) {
		t.Errorf("a package with no cgo files must not score needs -cgo")
	}
}

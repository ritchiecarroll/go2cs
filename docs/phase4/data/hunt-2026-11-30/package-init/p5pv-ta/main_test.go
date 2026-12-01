package main

import "testing"

var fixture = load()

func load() string { return "fixture:" + mode }

func init() {
	mode += "+test"
}

func TestMode(t *testing.T) {
	if got := Mode(); got != "ready+testlib-ready" {
		t.Fatalf("Mode() = %q", got)
	}
	if table["a"] != 1 {
		t.Fatalf("table not built")
	}
	if fixture != "fixture:" {
		t.Fatalf("fixture = %q", fixture)
	}
}

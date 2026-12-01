package main

import "testing"

func init() { mode += "+test" }

func TestMode(t *testing.T) {
	if got, want := Mode(), "ready+testlib-ready"; got != want {
		t.Fatalf("Mode() = %q, want %q", got, want)
	}
}

package pinitx_test

import (
	"testing"

	"example/pinitx"
)

var started = boot()

func boot() string { return pinitx.Base() + ":boot:" + suffix }

func TestStartedExternal(t *testing.T) {
	if started != "base:boot:x" {
		t.Fatalf("started = %q", started)
	}
}

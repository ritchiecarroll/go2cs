package pinit

import "testing"

var started = boot()

func boot() string { return Base() + ":boot:" + suffix }

func TestStarted(t *testing.T) {
	if started != "base:boot:x" {
		t.Fatalf("started = %q", started)
	}
}

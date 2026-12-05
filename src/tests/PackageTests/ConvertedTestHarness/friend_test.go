package convertedtestharness

import "testing"

// The white-box assertion over a production type whose pointer method is internal and direct-ж:
// the test assembly's adapter must forward to production's box extension (it is a friend), not to
// `m_box.Value.Ping()`, which binds nothing (CS1929).
var _ Pinger = &pinger{}

// TestWhiteboxPointerAssertion proves the adapter aliases the box Go's interface holds: both calls
// count on the one pinger, and the method saw the very pointer the interface was made from.
func TestWhiteboxPointerAssertion(t *testing.T) {
	target := &pinger{}

	var p Pinger = target
	p.Ping()

	if got := p.Ping(); got != 2 {
		t.Fatalf("second Ping through the interface = %d, want 2", got)
	}

	if target.count != 2 {
		t.Fatalf("the pinger behind the interface counted %d, want 2: the adapter copied it", target.count)
	}

	if lastPinger != target {
		t.Fatal("Ping did not receive the pointer the interface was made from")
	}
}

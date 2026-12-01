package probec

import "testing"

var fixture = load()

func load() int { return Double(Limit) }

var seen int

func init() { seen = fixture + 1 }

func TestFixture(t *testing.T) {
	if fixture != 20 || seen != 21 {
		t.Fatalf("fixture = %d, seen = %d", fixture, seen)
	}
}

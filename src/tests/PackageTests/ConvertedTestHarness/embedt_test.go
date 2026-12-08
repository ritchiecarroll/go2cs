package convertedtestharness

import "testing"

// A struct embedding *testing.T calls methods Go promotes through testing.T's embedded common (gorilla/websocket's
// test helper shape). The hand-owned T declares that surface itself, so the calls bind on the embed.
type embeddedT struct{ *testing.T }

func (t embeddedT) logTwice(msg string) string {
	t.Helper()
	t.Logf("first %s", msg)
	t.Log("second", msg)
	return t.Name()
}

func TestEmbeddedTestingT(t *testing.T) {
	if name := (embeddedT{t}).logTwice("x"); name != "TestEmbeddedTestingT" {
		t.Fatalf("got %q", name)
	}
}

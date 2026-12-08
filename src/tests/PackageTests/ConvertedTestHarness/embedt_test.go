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

// Two levels down (P3, seat 4 review): a value embed and a pointer embed of embeddedT, each reaching common's
// methods through embeddedT's *testing.T. And method values, which are not calls: one on embeddedT, one two levels
// down.
type embeddedT2 struct{ embeddedT }

type embeddedT3 struct{ *embeddedT }

func TestEmbeddedTestingTDeeper(t *testing.T) {
	v := embeddedT2{embeddedT{t}}
	v.Helper()
	v.Logf("two %s", "v")
	p := embeddedT3{&embeddedT{t}}
	p.Logf("three %s", "p")
	g := (embeddedT{t}).Logf
	g("mv %d", 1)
	f := v.Logf
	f("mv %d", 2)
	if v.Name() != "TestEmbeddedTestingTDeeper" || p.Name() != "TestEmbeddedTestingTDeeper" {
		t.Fatalf("got %q and %q", v.Name(), p.Name())
	}
}

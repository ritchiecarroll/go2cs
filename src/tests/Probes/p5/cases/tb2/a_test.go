package tb2

import "testing"

type fakeT struct {
	fakeTestName string
	testing.TB
}

func (t *fakeT) Name() string { return t.fakeTestName }

func TestFake(t *testing.T) {
	f := &fakeT{fakeTestName: "x", TB: t}
	if Use(f) != "x" || f.TB.Name() != "TestFake" {
		t.Fatal("name")
	}
	f.Helper()
	f.Logf("hello %d", 1)
}

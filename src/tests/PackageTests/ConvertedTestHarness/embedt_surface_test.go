//go:build go1.26

package convertedtestharness

import "testing"

// Every exported method Go promotes from testing's common, through a pointer embed of T, B and F. Compile-only (never
// called): the hand-owned testing package must declare each one for the embed field to bind it, so a member it lacks
// fails this package's host build by name rather than reaching a converted suite first. The go1.26 constraint
// raises this file's language version for ArtifactDir (1.26), Attr and Output (1.25), Chdir and Context (1.24).
type embeddedB struct{ *testing.B }

type embeddedF struct{ *testing.F }

func (t embeddedT) everyPromoted() {
	_, _, _, _ = t.ArtifactDir(), t.Context(), t.Output(), t.TempDir()
	_, _, _ = t.Failed(), t.Name(), t.Skipped()
	t.Attr("k", "v")
	t.Chdir(".")
	t.Cleanup(func() {})
	t.Setenv("K", "v")
	t.Helper()
	t.Log("x")
	t.Logf("%s", "x")
	t.Error("x")
	t.Errorf("%s", "x")
	t.Fail()
	t.Skip("x")
	t.Skipf("%s", "x")
	t.SkipNow()
	t.Fatal("x")
	t.Fatalf("%s", "x")
	t.FailNow()
}

func (b embeddedB) everyPromoted() {
	_, _, _, _ = b.ArtifactDir(), b.Context(), b.Output(), b.TempDir()
	_, _, _ = b.Failed(), b.Name(), b.Skipped()
	b.Attr("k", "v")
	b.Chdir(".")
	b.Cleanup(func() {})
	b.Setenv("K", "v")
	b.Helper()
	b.Log("x")
	b.Logf("%s", "x")
	b.Error("x")
	b.Errorf("%s", "x")
	b.Fail()
	b.Skip("x")
	b.Skipf("%s", "x")
	b.SkipNow()
	b.Fatal("x")
	b.Fatalf("%s", "x")
	b.FailNow()
}

func (f embeddedF) everyPromoted() {
	_, _, _, _ = f.ArtifactDir(), f.Context(), f.Output(), f.TempDir()
	_, _, _ = f.Failed(), f.Name(), f.Skipped()
	f.Attr("k", "v")
	f.Chdir(".")
	f.Cleanup(func() {})
	f.Setenv("K", "v")
	f.Helper()
	f.Log("x")
	f.Logf("%s", "x")
	f.Error("x")
	f.Errorf("%s", "x")
	f.Fail()
	f.Skip("x")
	f.Skipf("%s", "x")
	f.SkipNow()
	f.Fatal("x")
	f.Fatalf("%s", "x")
	f.FailNow()
}

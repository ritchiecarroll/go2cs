package w2

import (
	"flag"
	"os"
	"testing"
)

var mode = flag.String("mode", "none", "")

var early = func() bool { testing.Init(); flag.Parse(); return testing.Short() }()

func TestMain(m *testing.M) { flag.Parse(); os.Exit(m.Run()) }

func TestIn(t *testing.T) {
	if !AtInit || !In() {
		t.Error("not testing", AtInit, In())
	}
	if early || testing.Short() || testing.Coverage() != 0 {
		t.Error(early, testing.Short())
	}
	if f := flag.Lookup("test.count"); f == nil || f.Value.String() != "1" {
		t.Error("count", f)
	}
	if f := flag.Lookup("test.timeout"); f == nil || f.Value.String() == "0s" {
		t.Error("timeout", f)
	}
	testing.Init()
}

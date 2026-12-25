package ext

import "testing"

// FullTB embeds testing.TB in an interface, as ginkgo's FullGinkgoTInterface and gopter's do.
type FullTB interface {
	testing.TB
	Extra() int
}

type Small interface {
	Helper()
	Name() string
}

type Rec struct {
	testing.TB
	Msgs []string
}

func (r *Rec) Log(args ...any) { r.Msgs = append(r.Msgs, "log") }
func (r *Rec) Extra() int      { return len(r.Msgs) }

func Take(f FullTB) (string, int) { f.Log("x"); return f.Name(), f.Extra() }

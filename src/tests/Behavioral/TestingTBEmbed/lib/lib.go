// Package lib has a helper over testing.TB for other packages.
package lib

import "testing"

type Recorder struct {
	testing.TB
	count int
}

func New(t testing.TB) *Recorder { return &Recorder{TB: t} }

func (r *Recorder) Errorf(format string, args ...any) { r.count++; r.TB.Errorf(format, args...) }
func (r *Recorder) Name() string                      { return "recorder" }
func (r *Recorder) Count() int                        { return r.count }

// Run takes any TB and hands it on.
func Run(t testing.TB, name string) string { t.Helper(); return t.Name() + "/" + name }

// Reporter embeds TB, and with it TB's unexported method.
type Reporter interface{ testing.TB }

// Asks says whether v is a Reporter, by comma-ok and by a type switch.
func Asks(v any) (bool, string) {
	_, ok := v.(Reporter)
	switch v.(type) {
	case Reporter:
		return ok, "Reporter"
	}
	return ok, "neither"
}

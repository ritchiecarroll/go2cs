package lib

import "testing"

type Wrap struct{ testing.TB }

func (w Wrap) Logf(f string, a ...any) {}

type TBer interface{ testing.TB }

func Use(t testing.TB) string { return t.Name() }
func Ask(v any) bool          { _, ok := v.(testing.TB); return ok }

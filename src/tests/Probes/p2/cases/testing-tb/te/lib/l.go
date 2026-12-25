package lib

import "testing"

func IsTB(v any) bool { _, ok := v.(testing.TB); return ok }
func Kind(v any) string {
	switch v := v.(type) {
	case testing.TB:
		v.Helper()
		return "TB"
	case nil:
		return "nil"
	}
	return "other"
}

type Named struct{ testing.TB }

func (Named) Name() string { return "named" }

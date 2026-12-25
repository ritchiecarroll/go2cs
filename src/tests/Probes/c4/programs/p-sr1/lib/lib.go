package lib

type K struct{ A int }

func Load() any                 { return []struct{ N int }{{1}} }
func Rows() []struct{ M int }   { return []struct{ M int }{{1}} }
func LoadM() any                { return Rows() }
func Map() any                  { return map[string]struct{ N int }{"a": {1}} }
func As[T any](v any) bool      { _, ok := v.(T); return ok }
func Pick[A, B any](a A, b B) A { return a }
func F() any                    { return Pick[int, struct{ A int }] }

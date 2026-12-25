package lib

type Row = struct{ N int }
type Named struct{ N int }

func Load() any  { return []Row{{1}} }
func Load2() any { return []struct{ N int }{{1}} }
func Load3() any { return map[string]Named{"a": {1}} }

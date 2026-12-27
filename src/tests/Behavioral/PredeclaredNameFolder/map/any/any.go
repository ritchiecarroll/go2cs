package any

import "PredeclaredNameFolder/string/conv"

type M map[string]any

func Make(v any) (M, error) { return M{"k": v, "s": conv.S("z")}, nil }

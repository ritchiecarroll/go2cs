package lib3

import "se1/lib2"

func Ask(v any) bool { _, ok := v.(lib2.Sealed); return ok }

type Mid struct{ lib2.V }

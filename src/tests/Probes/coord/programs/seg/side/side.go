package side

import "example.com/seg/error/only"

type W struct{ error }

func Has(v only.V) bool { return v != only.V{} }

package wrap

import (
	"WitnessCrossFamily/api"
	"WitnessCrossFamily/lib"
)

// Holder forwards its own T into lib's carrier, which forwards it into check's, a package wrap does not import.
type Holder[T api.Object] struct{ C lib.Client[T] }

func (h *Holder[T]) Put(x T) { h.C.Put(x) }

func (h Holder[T]) Client() lib.Client[T] { return h.C }

package rmid

import "P3RA/lib/rlib"

type Mid struct{ rlib.V }

func IsSealed(value any) bool {
	_, ok := value.(rlib.Sealed)
	return ok
}

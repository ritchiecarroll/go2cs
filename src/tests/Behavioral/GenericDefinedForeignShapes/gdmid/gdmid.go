// Package gdmid sits between gdlib and the consumer: the consumer defines a type
// over MidID and converts it to gdlib.ID, two packages away.
package gdmid

import "GenericDefinedForeignShapes/gdlib"

// MidID is a generic defined type over a foreign generic defined type.
type MidID[T any] gdlib.ID[T]

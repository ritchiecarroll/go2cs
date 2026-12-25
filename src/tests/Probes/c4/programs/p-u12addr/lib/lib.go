package lib

import "errors"

var ErrMissing = errors.New("missing")
var N = 1
var P *int

func Err() string { return ErrMissing.Error() }
func Nv() int     { return N }
func PNil() bool  { return P == nil }

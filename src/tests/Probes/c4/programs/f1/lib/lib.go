package lib

import "io"

type ReadWriter struct{ io.ReadWriter }
type Other struct{ io.ReadWriter }

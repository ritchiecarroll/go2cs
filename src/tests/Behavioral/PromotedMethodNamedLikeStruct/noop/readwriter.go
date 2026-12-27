package noop

import "io"

// ReadWriter has the name of the interface it embeds, and Other has not.
type ReadWriter struct{ io.ReadWriter }
type Other struct{ io.ReadWriter }

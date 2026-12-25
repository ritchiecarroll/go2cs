package mid

import "P50A/lib"

type OpenBox struct{ lib.Sealed }
type SpanBox struct{ lib.Spanner }
type PtrBox struct{ *SpanBox }

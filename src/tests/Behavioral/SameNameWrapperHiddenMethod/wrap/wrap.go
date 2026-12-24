// Package wrap has wrappers of trace's interface that another package embeds.
package wrap

import "SameNameWrapperHiddenMethod/trace"

type Span struct{ trace.Span }

type Deep struct{ Span }

type PointerDeep struct{ *Span }

type Defined Deep

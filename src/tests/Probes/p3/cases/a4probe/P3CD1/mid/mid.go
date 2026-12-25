// Package mid sits between the caller and kloglike: a carrier two packages away from the sink.
package mid

import (
	"github.com/go-logr/logr"

	"CallerViaCallDepth/kloglike"
)

var On = true

// Wrap adds one for its own frame.
func Wrap(logger logr.Logger, depth int, msg string) {
	if On {
		kloglike.V(logger).InfoSDepth(depth+1, msg)
	}
}

package stacklib

import (
	"fmt"
	"path/filepath"
	"runtime"
)

// Capture is zap's internal/stacktrace.Capture shape: skip=0 names the caller of Capture.
func Capture(skip int) string {
	pcs := make([]uintptr, 1)
	n := runtime.Callers(skip+2, pcs)
	if n == 0 {
		return "???"
	}
	frame, _ := runtime.CallersFrames(pcs[:n]).Next()
	return fmt.Sprintf("%s:%d", filepath.Base(frame.File), frame.Line)
}

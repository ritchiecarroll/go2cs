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

// Take is zap's internal/stacktrace.Take shape: it hands its skip on, counting its own frame.
func Take(skip int) string {
	frame := Capture(skip + 1)
	if frame == "???" {
		return "no frame"
	}
	return frame
}

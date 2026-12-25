// Package other has a function named main of its own.
package other

import (
	"runtime"
	"strings"
)

// Walk names every frame of the stack above and below its caller.
func Walk() string {
	pc := make([]uintptr, 32)
	n := runtime.Callers(2, pc)
	fs := runtime.CallersFrames(pc[:n])
	var out []string
	for {
		f, more := fs.Next()
		name := f.Function
		if i := strings.LastIndex(f.File, "/"); i >= 0 && strings.HasPrefix(name, "runtime.") {
			name += "@" + f.File[i+1:]
		}
		out = append(out, name)
		if !more {
			break
		}
	}
	return strings.Join(out, " < ")
}

func main() string { return Walk() }

// Run calls the package's own main.
func Run() string { return main() }

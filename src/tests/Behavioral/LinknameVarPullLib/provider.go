// A provider package for the //go:linkname variable-pull behavioral test. `secret` is unexported but
// carries a definition-side one-argument //go:linkname handle (Go 1.23's opt-in that authorizes
// cross-package linkname pulls), so the converter emits it PUBLIC — letting the consumer package (a
// separate C# assembly) reach it through the forwarding property its two-argument pull generates.
package LinknameVarPullLib

import _ "unsafe" // for go:linkname

//go:linkname secret
var secret = "pulled across the linkname"

// Limit is a constant, which a variable of another package names in a //go:linkname of its own.
const Limit = 16

// Meter is what the two functions below take and give.
type Meter struct{ N int }

// advance and level are opened to a pull each in one of the two ways Go has: the two-argument directive that names the
// function itself, as golang.org/x/tools' go/ssa writes it for go/ssa/ssautil, and the handle.
//
//go:linkname advance LinknameVarPullLib.advance
func advance(m *Meter, by int) int {
	m.N += by
	return m.N
}

//go:linkname level
func level(m *Meter) (int, error) { return m.N, nil }

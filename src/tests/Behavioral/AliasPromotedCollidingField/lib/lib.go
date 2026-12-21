package lib

import (
	"bytes"
	"strings"
)

// Buffer embeds bytes.Buffer: a field named like its own struct, which C# forbids (CS0542),
// so the field is declared with the collision marker (ΔBuffer).
type Buffer struct {
	bytes.Buffer
}

// Lines splits the accumulated text on newlines.
func (b *Buffer) Lines() []string {
	return strings.Split(strings.TrimRight(b.String(), "\n"), "\n")
}

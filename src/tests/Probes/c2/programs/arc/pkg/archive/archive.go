// Package archive wraps another one of its name.
package archive

import (
	"example/arc/dep/archive"
	"example/arc/dep/compression"
)

const ImpliedDirectoryMode = archive.ImpliedDirectoryMode

type (
	Compression    = compression.Compression
	WhiteoutFormat = archive.WhiteoutFormat

	TarOptions struct {
		Compression    compression.Compression
		WhiteoutFormat archive.WhiteoutFormat
	}
)

const (
	Uncompressed = compression.None  // Deprecated: use [compression.None] instead.
	Bzip2        = compression.Bzip2 // Deprecated: use [compression.Bzip2] instead.
)

const (
	AUFSWhiteoutFormat    = archive.AUFS    // Deprecated: use [archive.AUFS] instead.
	OverlayWhiteoutFormat = archive.Overlay // Deprecated: use [archive.Overlay] instead.
)

func Detect(b []byte) archive.Compression { return compression.Detect(b) }

func Is(c Compression) bool { return c == Uncompressed || c == Bzip2 }

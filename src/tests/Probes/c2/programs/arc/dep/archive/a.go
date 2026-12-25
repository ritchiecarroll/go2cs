package archive

import "example/arc/dep/compression"

type Compression = compression.Compression

type WhiteoutFormat int

const (
	AUFS WhiteoutFormat = iota
	Overlay
)

const ImpliedDirectoryMode = 0o755

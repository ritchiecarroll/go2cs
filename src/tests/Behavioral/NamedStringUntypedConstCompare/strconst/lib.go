package strconst

// Untyped string constants, as docker's api/types/network declares its network names.
const (
	Bridge = "bridge"
	Host   = "host"
)

// A typed one, which Go types as string itself.
const None string = "none"

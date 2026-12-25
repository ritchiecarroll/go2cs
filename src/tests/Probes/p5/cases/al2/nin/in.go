package nin

type In_addr = struct{ S_addr uint32 }

type In6_addr = struct {
	Union struct {
		A [4]uint32
	}
}

type Holder struct {
	Addr In6_addr
	V4   In_addr
}

func New(n uint32) *In_addr { return &In_addr{S_addr: n} }

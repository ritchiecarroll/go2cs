package lib

type Decoder interface{ Decode() string }

type C struct{}

func (C) Decode() string { return "C" }
func (C) String() string { return "C!" }

// Tie embeds a struct and an interface that both have Decode one level down.
type Tie struct {
	C
	Decoder
}

type Mid struct{ C }

// Near has the interface's Decode one level down and C's two.
type Near struct {
	Mid
	Decoder
}

type Impl struct{}

func (Impl) Decode() string { return "impl" }

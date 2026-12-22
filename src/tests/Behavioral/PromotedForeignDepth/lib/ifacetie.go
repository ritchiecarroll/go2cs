package lib

// MixedTie embeds a struct and an interface that both hold Decode one level down: it has none.
type MixedTie struct {
	Direct
	Decoder
}

// MixedNear has the interface's one level down and Direct's two.
type MixedNear struct {
	Mid
	Decoder
}

type Mid struct{ Direct }

// Coded is an interface one level down, for a struct of another package to embed.
type Coded struct{ Decoder }

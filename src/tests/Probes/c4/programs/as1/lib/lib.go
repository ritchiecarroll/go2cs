package lib

type Decoder interface{ Decode() string }
type Near struct{ Decoder }
type Far struct{ Near }
type V struct{ N int }

func (V) Decode() string { return "V" }

type wer interface{ W() string }
type Wer interface{ W() string }
type K struct {
	wer
	N int
}

func NewK(w Wer) K { return K{wer: w} }

type Ptr struct{ N int }

func (*Ptr) W() string { return "Ptr" }

type J struct {
	*Ptr
	N int
}

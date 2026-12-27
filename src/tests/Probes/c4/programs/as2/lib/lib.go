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

type KP struct{ *K }
type KK struct{ K }
type Str struct{ fmtStringer }
type fmtStringer interface{ String() string }

func NewStr(s fmtStringer) Str { return Str{s} }

type Hid struct{ hidden }
type hidden struct{ Decoder }

func NewHid(d Decoder) Hid { return Hid{hidden{d}} }

type PtrP struct{ N int }

func (p *PtrP) W() string { p.N++; return "PtrP" }

type Jp struct{ *PtrP }
type JJ struct{ Jp }
type JV struct{ PtrP }

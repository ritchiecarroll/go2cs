package lib

type L struct{ ID, V int }
type base struct{ L }
type hidDef base
type PubDef struct{ hidDef }
type hid struct{ L }
type Pub struct{ hid }
type PtrDef struct{ *hidDef }

func NewPubDef() PubDef   { return PubDef{hidDef{L{2, 3}}} }
func NewPtrDef() PtrDef   { return PtrDef{&hidDef{L{2, 3}}} }
func (p PubDef) Get() int { return p.ID }

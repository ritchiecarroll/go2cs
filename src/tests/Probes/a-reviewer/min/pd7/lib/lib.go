package lib

type L struct{ ID int }
type hid struct{ L }
type Pub struct{ hid } // ID two levels below Pub, past an unexported embed

type base struct{ L }
type hidDef base
type PubDef struct{ hidDef } // the unexported embed is a defined type

type Open struct{ L }
type PubOpen struct{ Open } // the same depth with an exported embed

func NewPub() Pub         { return Pub{hid{L{1}}} }
func NewPubDef() PubDef   { return PubDef{hidDef{L{2}}} }
func NewPubOpen() PubOpen { return PubOpen{Open{L{3}}} }
func (p Pub) Get() int     { return p.ID }
func (p PubDef) Get() int  { return p.ID }
func (p PubOpen) Get() int { return p.ID }

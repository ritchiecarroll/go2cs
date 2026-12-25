package lib

type Decoder interface{ Decode() string }

type farLeaf struct{ F int }

func (farLeaf) Decode() string { return "far" }

type far1 struct{ farLeaf }
type far2 struct{ far1 }
type far3 struct{ far2 }
type Far struct{ far3 }

type NearLeaf struct{ N, Shared int }

func (n *NearLeaf) Decode() string { n.N++; return "near" }
func (n NearLeaf) Get() int        { return n.N }

type Near struct{ NearLeaf }
type NearPtr struct{ *NearLeaf }

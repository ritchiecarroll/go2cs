package lib2

import "go2cs/probe/b/util"

type A2 = util.Kind

type P2 util.Rec

func (b Flags) Mix2(x util.Kind, y A1) (util.Kind, A1) { return x + util.Kind(b), y }
func (b Flags) Rec2(r util.Rec) P2                     { return P2(r) }
func Back2(p P2) util.Rec                              { return util.Rec(p) }
func Take2(r util.Rec) int                             { return r.N }
func Pass2(p P2) int                                   { return Take2(util.Rec(p)) }

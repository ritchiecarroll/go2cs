package lib2

import "go2cs/probe/a/util"

type A1 = util.Kind

type P1 util.Rec

func (b Flags) Mix1(x util.Kind, y A2) (util.Kind, A2) { return x + util.Kind(b), y }
func (b Flags) Rec1(r util.Rec) P1                     { return P1(r) }
func Back1(p P1) util.Rec                              { return util.Rec(p) }
func Take1(r util.Rec) int                             { return r.N }
func Pass1(p P1) int                                   { return Take1(util.Rec(p)) }

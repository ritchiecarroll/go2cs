package lib

type Stmt interface{ stmt() }
type Named struct{ Stmt2 Stmt }
type Labeled struct{ Stmt Stmt }

func (*Named) stmt()   {}
func (*Labeled) stmt() {}

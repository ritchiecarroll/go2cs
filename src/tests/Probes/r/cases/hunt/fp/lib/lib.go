package lib

type Sizer interface{ Size() int }

type Item struct{ N int }

func (i Item) Size() int { return i.N }

type Bump struct{ N int }

func (b *Bump) Size() int { b.N++; return b.N }

var Shown = struct{ Item }{Item{4}}

var Counted = struct{ Bump }{Bump{10}}

func Set(n int) { Shown.N = n }

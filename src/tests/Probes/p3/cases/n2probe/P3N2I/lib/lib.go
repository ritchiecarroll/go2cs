package lib

type Point struct{ X int }

func (p *Point) Move(d int) { p.X += d }

type Outer struct{ *Point }

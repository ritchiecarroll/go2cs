package lib

type G struct {
	Label string
	Count int
}

func (g G) Who() string { return "G:" + g.Label }

type Mid struct{ G }
type Args struct{ Mid }
type OverArgs Args
type Over2 OverArgs

type Q struct{ Mid }

func NewQ(s string) Q         { return Q{Mid{G{s, 1}}} }
func NewOver2(s string) Over2 { return Over2{Mid{G{s, 2}}} }

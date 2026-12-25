package lib

type GArgs struct {
	Label string
	Count int
}

type Mid struct{ GArgs }

type Args struct{ Mid }

type OverArgs Args

type Over2 OverArgs

// Q holds Label two embeds down.
type Q struct{ Mid }

func NewQ(s string) Q { return Q{Mid{GArgs{s, 1}}} }

func NewOver2(s string) Over2 { return Over2{Mid{GArgs{s, 2}}} }

package lib

type GArgs struct {
	Label string
	Count int
}

type Args struct{ GArgs }

// OverArgs is defined over Args, Over2 over OverArgs: each has Args' fields at Args' depths.
type OverArgs Args

type Over2 OverArgs

// AArgs is another name for Args.
type AArgs = Args

// PArgs reaches OverArgs through a pointer.
type PArgs struct{ *OverArgs }

// GWrap is generic; OG is defined over one instantiation.
type GWrap[T any] struct {
	GArgs
	V T
}

type OG GWrap[int]

func NewArgs(s string) Args { return Args{GArgs{s, 1}} }

func NewOver2(s string) Over2 { return Over2{GArgs{s, 2}} }

func NewOver(s string) OverArgs { return OverArgs{GArgs{s, 3}} }

func NewPArgs(s string) PArgs { o := NewOver(s); return PArgs{&o} }

func NewOG(s string) OG { return OG{GArgs{s, 4}, 9} }

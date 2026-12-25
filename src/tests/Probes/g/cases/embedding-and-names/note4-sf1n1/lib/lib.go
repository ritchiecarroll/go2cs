package lib

type decoderI interface{ Decode() string }

type dec struct{ s string }

func (d dec) Decode() string { return "decoded " + d.s }

type holder struct{ decoderI }

func (holder) N() int { return 7 }

// Handle is exported; the fields below it are not.
type Handle struct{ holder }

func NewHandle(s string) Handle { return Handle{holder{dec{s}}} }

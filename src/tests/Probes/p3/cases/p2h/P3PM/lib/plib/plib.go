package plib

type Namer interface{ String() string }

func Own[S Namer](s S) string { return "own:" + s.String() }

package ersatz

type Any any

type Token interface{}

type Num = int

type ID int

type Err struct{ Msg string }

func (e *Err) Error() string { return "1:" + e.Msg }

type Named interface{ Name() string }

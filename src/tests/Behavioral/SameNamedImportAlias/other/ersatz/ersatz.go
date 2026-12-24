package ersatz

type Return interface{}

type List []string

type Fn = func(string) string

func Of(v int) Return { return -v }

type Any any

type Token struct{ T int }

type Num = int

type ID string

type Err struct{ Msg string }

func (e *Err) Error() string { return "2:" + e.Msg }

type Named interface{ Name() string }

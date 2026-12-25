package ersatz

type Return interface{}

type Ret interface{ Ret() int }

type Mark = int

type Num2 = int

type Text = string

type Rows = []Return

func Of(v int) Return { return v * 3 }

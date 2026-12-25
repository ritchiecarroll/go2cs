package ersatz

type Return interface{}

type List []int

type Fn = func(int) int

func Of(v int) Return { return v }

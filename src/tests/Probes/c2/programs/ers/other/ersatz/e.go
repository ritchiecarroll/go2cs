package ersatz

type Return interface{}

type List []string

type Fn = func(string) string

func Of(v int) Return { return -v }

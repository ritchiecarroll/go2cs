package conv

type S string

func Up(s string) (S, error) { return S(s + "!"), nil }

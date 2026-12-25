package libc

type Args struct {
	Name string
	Tag  string
}

func (a Args) Who() string { return "libc " + a.Name }

type Flat struct{ Tag string }

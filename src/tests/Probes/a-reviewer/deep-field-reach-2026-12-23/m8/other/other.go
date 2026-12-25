package other

type Namer interface{ Title() string }

type N struct{}

func (N) Title() string { return "other.Title" }

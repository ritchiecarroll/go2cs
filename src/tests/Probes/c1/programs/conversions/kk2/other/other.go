package other

type Key struct {
	Text string
	Code rune
}

func (k Key) Name() string { return "other " + k.Text }

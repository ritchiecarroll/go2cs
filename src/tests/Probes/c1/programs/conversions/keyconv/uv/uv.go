package uv

type Key struct {
	Text string
	Code rune
}

func (k Key) String() string { return "uv " + k.Text }

type KeyPressEvent Key

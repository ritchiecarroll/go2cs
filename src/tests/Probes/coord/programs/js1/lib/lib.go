package lib

type Key string

type Runes []rune

const Prefix = "app/"

func Label(k Key) string { return "[" + string(k) + "]" }

func Labels(ks ...Key) int { return len(ks) }

func (k Key) With(o Key) Key { return k + o }

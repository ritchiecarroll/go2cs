package lib

type Flag bool
type Name string

const On = true
const Tag = "tag"

func (f Flag) String() string {
	if f {
		return "lib-on"
	}
	return "lib-off"
}

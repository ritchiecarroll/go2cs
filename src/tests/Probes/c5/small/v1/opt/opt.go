package opt

type Settings struct{ N int }
type Option interface{ Apply(*Settings) }
type Adapter struct{}

func (*Adapter) Apply(_ *Settings) {}

func Run(o ...Option) int {
	s := &Settings{}
	for _, x := range o {
		x.Apply(s)
	}
	return len(o)
}

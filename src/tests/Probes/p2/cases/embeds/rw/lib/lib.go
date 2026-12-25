package lib

type C interface {
	mark()
	Name() string
}

var Log string

type V struct{}

func (V) Name() string { return "v" }
func (V) mark()        { Log += "lib;" }

func Ask(v any) string {
	Log = ""
	r := "no"
	if c, ok := v.(C); ok {
		c.mark()
		r = Log
	}
	return r
}

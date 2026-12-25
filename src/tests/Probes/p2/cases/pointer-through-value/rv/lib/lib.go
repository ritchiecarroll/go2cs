package lib

type C interface {
	Name() string
	mark() string
}
type E interface {
	Name() string
	hit()
}

var Log string

type V struct{}

func (V) Name() string { return "v" }
func (V) mark() string { return "lib mark" }
func (V) hit()         { Log += "lib hit;" }

func Ask(v any) string {
	Log = ""
	r := ""
	if c, ok := v.(C); ok {
		r += "C " + c.mark()
	}
	if e, ok := v.(E); ok {
		e.hit()
		r += " E " + Log
	}
	return r
}
func AskC(c C) string { return c.mark() }
func AskE(e E) string { Log = ""; e.hit(); return Log }

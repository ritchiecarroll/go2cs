package lib

type Handler func(string) string

func (h Handler) Serve(s string) string {
	if h == nil {
		return "nil:" + s
	}
	return h(s)
}

func (h Handler) IsNil() bool { return h == nil }

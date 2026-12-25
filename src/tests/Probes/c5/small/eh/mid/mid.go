package mid

import "example.com/eh/in"

type Header struct{ in.Header }

func (h *Header) Text() string { return "text" + h.All()[0] }

type Base struct{ *in.Base }

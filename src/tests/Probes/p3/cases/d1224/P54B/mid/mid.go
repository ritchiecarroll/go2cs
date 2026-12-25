package mid

import "P54B/in"

type Header struct{ in.Header }

type Reader struct{ in.Reader }

type Base struct{ *in.Header }

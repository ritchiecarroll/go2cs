package lib

type writer interface{ Write(s string) string }
type impl struct{ n int }

func (i *impl) Write(s string) string { i.n++; return s + string(rune('0'+i.n)) }

type Write struct{ writer }

func New() Write { return Write{&impl{}} }

type reader struct{ n int }

func (r *reader) Read() int { r.n++; return r.n }
func (r reader) Peek() int  { return r.n }

type Read struct{ reader }
type Peek struct{ *reader }

func NewPeek() Peek { return Peek{&reader{4}} }

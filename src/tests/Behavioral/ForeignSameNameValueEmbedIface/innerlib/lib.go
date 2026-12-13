package innerlib

// Inner supplies Write to a struct in ANOTHER package, so that struct's adapter reaches it through its value embeds.
type Inner struct{ n int }

func (i *Inner) Write(p []byte) (int, error) { i.n += len(p); return len(p), nil }

func (i *Inner) N() int { return i.n }

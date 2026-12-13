package innerlib

// Inner is the real promotion source in the pointer-embed and value-embed shapes.
type Inner struct{ n int }

func (i *Inner) Write(p []byte) (int, error) { i.n += len(p); return len(p), nil }

func (i *Inner) N() int { return i.n }

// Writer is the type a NAMED pointer field is spelled like. It declares the same member, so a field mistaken for a
// pointer embed would take the write.
type Writer struct{ n int }

func (w *Writer) Write(p []byte) (int, error) { w.n += len(p); return len(p), nil }

func (w *Writer) N() int { return w.n }

// WI is an interface embed that supplies Write.
type WI interface {
	Write(p []byte) (int, error)
}

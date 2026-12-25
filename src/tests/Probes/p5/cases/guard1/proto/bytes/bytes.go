package bytes

// Reader shares its name, and its package's name, with the standard library's bytes.Reader.
type Reader struct{ Left int }

func (r *Reader) Read(p []byte) (int, error) {
	n := min(len(p), r.Left)

	for i := range n {
		p[i] = 'z'
	}

	r.Left -= n

	return n, nil
}

package lib

// Texts and After take error, the one interface with methods that no package declares.
func Texts[E error](es []E) (r string) {
	for _, e := range es {
		r += e.Error() + ";"
	}
	return
}

func After[E error](f func(), es ...E) string {
	f()
	return Texts(es)
}

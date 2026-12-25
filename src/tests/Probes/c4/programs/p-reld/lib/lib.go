package lib

type Dec interface{ Dec() string }
type Near struct{}

func (Near) Dec() string { return "far" }

type Far struct{ Near }

func Ask(d Dec) string { return d.Dec() }

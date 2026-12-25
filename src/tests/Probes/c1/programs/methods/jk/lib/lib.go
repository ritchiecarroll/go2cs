package lib

var X struct{ A int }

func G(x struct{ A int }) int { return x.A }

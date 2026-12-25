package lib

type counter struct{ n int }

func (c counter) Read() int { return c.n }

type In struct{ *counter }

func New() *In { return &In{&counter{3}} }

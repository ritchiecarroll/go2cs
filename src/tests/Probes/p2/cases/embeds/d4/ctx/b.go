package ctx

type Registry interface{ Name() string }

type Option struct{ Registry }

type Named string

func (n Named) Name() string { return string(n) }

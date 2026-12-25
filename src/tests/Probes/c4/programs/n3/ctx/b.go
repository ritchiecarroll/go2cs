package ctx

type Registry interface{ Name() string }
type Option struct{ Registry }

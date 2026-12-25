package bo

type OpWithData[T any] func() (T, error)
type BackOff interface{ Next() int }

func Retry[T any](o OpWithData[T], b BackOff) (T, error) { return o() }

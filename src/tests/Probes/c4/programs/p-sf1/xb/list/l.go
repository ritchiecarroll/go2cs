package list

import "sf1/xb/api"

type ListFunc[T api.Object] func() T

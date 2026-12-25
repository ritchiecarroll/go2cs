package list

import "sf1/xa/api"

type ListFunc[T api.Object] func() T

package lib

type List[T any] []T

func (l List[T]) First() T { return l[0] }

type Dict[K comparable, V any] map[K]V

type Arr[T any] [3]T

type IList List[int]

type PList[T any] List[T]

type IDict Dict[string, int]

type Ints []int

type IInts Ints

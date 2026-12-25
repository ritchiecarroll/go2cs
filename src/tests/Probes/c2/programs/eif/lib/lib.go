package lib

type Any interface{}

type Alias = interface{}

type Same any

type Pair struct{ A, B Any }

func Id(a Any) Any { return a }

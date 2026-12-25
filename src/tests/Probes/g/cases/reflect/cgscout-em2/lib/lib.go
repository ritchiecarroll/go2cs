package lib

type Any interface{}

type Any3 any

type Wide interface{ Any }

type Box[T any] interface{}

func F(a Any) Any { return a }

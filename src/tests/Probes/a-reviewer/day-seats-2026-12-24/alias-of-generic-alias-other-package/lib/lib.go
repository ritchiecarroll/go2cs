package lib

type Getter[T any] = interface{ Get() T }

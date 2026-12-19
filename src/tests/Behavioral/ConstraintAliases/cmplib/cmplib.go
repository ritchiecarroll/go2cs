package cmplib

// Key is any comparable type.
type Key = comparable

// Num is the numeric type set, spelled inline.
type Num = interface{ ~int | ~float64 }

// Has reports whether k is in s.
func Has[K Key](s []K, k K) bool {
	for _, v := range s {
		if v == k {
			return true
		}
	}
	return false
}

// NumStr is an integer that prints itself, spelled inline.
type NumStr = interface {
	~int
	String() string
}

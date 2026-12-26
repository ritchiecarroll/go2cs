package lib

type Any interface{}

type Rd interface{ Read() string }

type Rd2 Rd

type Holder struct {
	A Any
	R Rd2
}

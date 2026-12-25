package lib

type Num interface{ ~int | ~int64 | ~float64 }
type NumStr interface {
	Num
	String() string
}
type Total[N Num] struct{ Sum N }

func SumOf[N NumStr](ns ...N) *Total[N] {
	t := &Total[N]{}
	for _, n := range ns {
		t.Sum += n
	}
	return t
}

package one

func Get() struct {
	A [2]int
	N int
} {
	return struct {
		A [2]int
		N int
	}{N: 3}
}

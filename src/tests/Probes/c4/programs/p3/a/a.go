package a

var X = f([]int{1})

func f(s []int) int { return s[len(s)] }

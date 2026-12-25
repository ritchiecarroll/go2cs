package main

import "fmt"

// Two functions each declare a local T; struct{ X T } spells the same and is not the same type.
func first() any {
	type T struct{ A int }
	v := any(struct{ In []struct{ X T } }{[]struct{ X T }{{T{1}}}})
	s := v.(struct{ In []struct{ X T } })
	fmt.Println("first", s.In[0].X.A)
	return v
}

func second() any {
	type T struct{ B string }
	v := any(struct{ In []struct{ X T } }{[]struct{ X T }{{T{"b"}}}})
	s := v.(struct{ In []struct{ X T } })
	fmt.Println("second", s.In[0].X.B)
	return v
}

func main() {
	a, b := first(), second()
	fmt.Println(a == nil, fmt.Sprintf("%v %v", a, b))
}

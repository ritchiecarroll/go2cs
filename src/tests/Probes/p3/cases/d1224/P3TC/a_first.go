package main

var early8 = []struct{ F8 interface{} }{{8}}

func isEarly8(v any) bool {
	_, ok := v.([]struct{ F8 interface{} })
	return ok
}

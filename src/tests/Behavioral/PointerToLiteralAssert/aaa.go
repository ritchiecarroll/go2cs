package main

func askEarlier(a any) bool { _, ok := a.(*struct{ B [2]int }); return ok }

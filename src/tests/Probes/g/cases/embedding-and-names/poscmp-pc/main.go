package main

// first is the carrier declared first: it should own ᴀ4.
func first[T any]() T { var x T; return x }

//
//
//
//
// second is declared on line 11.
func second[T any]() T { var x T; return x }

func main() {
	println(len(second[[4]int]()), len(first[[4]int]()))
}

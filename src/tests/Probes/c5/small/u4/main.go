package main

import (
	"errors"
	"fmt"

	"example.com/u4/imds"
	smithyhttp "example.com/u4/smithy/http"
)

func main() {
	for _, c := range []int{100, 200, 404} {
		s, err := imds.Get(c)
		var re *smithyhttp.ResponseError
		fmt.Println(s, err, errors.As(err, &re))
	}
}

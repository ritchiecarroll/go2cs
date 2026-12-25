package main

import (
	"fmt"
	"runtime"

	jsoniter "github.com/json-iterator/go"
)

type before struct{ S string }
type after struct{ S string }

func main() {
	api := jsoniter.ConfigCompatibleWithStandardLibrary
	s, err := api.MarshalToString(before{"<b>"})
	fmt.Println("before GC:", s, err)
	for i := 0; i < 5; i++ {
		runtime.GC()
	}
	s, err = api.MarshalToString(after{"<b>"})
	fmt.Println("after GC, a type first seen now:", s, err)
	s, err = api.MarshalToString(before{"<b>"})
	fmt.Println("after GC, the first type again:", s, err)
}

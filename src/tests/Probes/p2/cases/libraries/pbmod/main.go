package main

import (
	"fmt"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func main() {
	m := wrapperspb.String("hi")
	b, err := proto.Marshal(m)
	fmt.Println(len(b), err)
}

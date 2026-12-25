package main

import (
	"fmt"

	"k8s.io/client-go/util/flowcontrol"
)

func main() {
	l := flowcontrol.NewTokenBucketRateLimiter(10, 1)
	fmt.Println(l.QPS(), l.TryAccept())
}

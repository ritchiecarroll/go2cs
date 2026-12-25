package main

import (
	"fmt"

	"gokprobe/api"
	"gokprobe/meta"
)

func main() {
	var o meta.Object = &api.Pod{TypeMeta: meta.TypeMeta{K: "Pod"}, Name: "p"}
	fmt.Println(o.GetObjectKind().Kind())
}

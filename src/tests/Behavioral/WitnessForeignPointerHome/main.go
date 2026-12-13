package main

import (
	"fmt"

	"WitnessForeignPointerHome/cache"
	"WitnessForeignPointerHome/meta"
	"WitnessForeignPointerHome/nest/WitnessForeignPointerHome/deep"
)

func main() {
	fmt.Println(cache.Run([]*meta.ObjectMeta{{Name: "a"}, {Name: "b", Namespace: "skip"}, {Name: "c", Namespace: "ns"}}))
	fmt.Println(cache.RunNamed())
	fmt.Println(cache.RunMove())
	fmt.Println(deep.Run())
}

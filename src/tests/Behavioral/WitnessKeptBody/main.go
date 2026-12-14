package main

import (
	"fmt"

	"WitnessKeptBody/api"
	"WitnessKeptBody/lib"
)

func main() {
	p, q := &api.Pod{Name: "p"}, &api.Pod{Name: "q"}
	c := lib.NewClient(&api.PodList{}, p, q)
	objs := c.Objects()
	_, isPod := objs[0].(*api.Pod)
	fmt.Println(c.ListName(), len(objs), objs[1].GetName(), isPod, c.First() == api.Object(p))
	fmt.Println(c.Views(), lib.NewClient(&api.PodList{}, (*api.Pod)(nil)).First() != nil)
	fmt.Println(lib.PodNames([]*api.Pod{p, q}), lib.ObjectNames(objs))
}

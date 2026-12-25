package main

import (
	"fmt"
	"runtime"
	"sync"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
)

func main() {
	s, err := structpb.NewStruct(map[string]any{"a": 1.0, "l": []any{"x", 2.0, map[string]any{"k": true}}})
	fmt.Println(err)
	want := proto.Size(s)
	b, err := proto.Marshal(s)
	fmt.Println(len(b) == want, want, err)
	var wg sync.WaitGroup
	bad := make(chan string, 100)
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 300; i++ {
				c := proto.Clone(s).(*structpb.Struct)
				b, err := proto.Marshal(c)
				if len(b) != want || err != nil || !proto.Equal(c, s) {
					select {
					case bad <- "bad":
					default:
					}
				}
				if i%50 == 0 {
					runtime.GC()
				}
			}
		}()
	}
	wg.Wait()
	fmt.Println("bad", len(bad))
}

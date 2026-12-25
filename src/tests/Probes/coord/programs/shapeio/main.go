package main

import (
	"context"
	"fmt"
	"io"
	"time"

	"example.com/shapeio/loc"
	"example.com/shapeio/mem"
)

func main() {
	b, err := loc.New(func() (*mem.Mem, error) { return &mem.Mem{Text: "hello"}, nil }).Create()
	fmt.Println(b.Load(func(rd io.Reader) error { t, err := io.ReadAll(rd); fmt.Println(string(t)); return err }))
	fmt.Println(b.Name(), err, len(b.All()))
	fmt.Println(b.Run(context.Background(), func(ctx context.Context, d time.Duration) error { fmt.Println(d); return ctx.Err() }))
	h := loc.Holder[*mem.Mem]{B: &mem.Mem{}}
	fmt.Println(h.Name())
}

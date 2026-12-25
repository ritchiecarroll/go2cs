package main

import (
	"context"
	"fmt"

	. "github.com/stealthrocket/wazergo/types"
	"github.com/stealthrocket/wazergo/wasm"
	"github.com/tetratelabs/wazero/api"
)

func main() {
	m := wasm.NewFixedSizeMemory(64)
	var a api.Memory = m
	fmt.Println(a.Size(), a.WriteUint32Le(4, 0xdeadbeef))
	v, ok := a.ReadUint32Le(4)
	fmt.Printf("%x %v\n", v, ok)
	_, ok = a.ReadByte(1 << 20)
	fmt.Println(ok, a.Definition() == nil)
	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		b := wasm.Read(a, 4, 4)
		fmt.Println(b)
		wasm.Read(a, 1<<21, 4)
	}()
	var i Int32 = 7
	st := []uint64{0}
	i.StoreValue(a, st)
	fmt.Println(st, i.LoadValue(a, []uint64{9}))
	mod := wasm.NewFixedSizeMemory(1)
	_ = mod
	fmt.Println(context.Background())
}

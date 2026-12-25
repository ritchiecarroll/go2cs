package main

import (
	"fmt"

	"github.com/vishvananda/netlink/nl"
)

func main() {
	a := nl.NewRtAttr(3, []byte("abcd"))
	a.AddRtAttr(4, []byte{1})
	fmt.Println(a.Len(), a.Serialize(), a.Type)
}

package main

import (
	"bytes"
	"encoding/gob"
	"fmt"

	"github.com/go-openapi/spec"
	"github.com/vishvananda/netlink/nl"
)

func main() {
	p := spec.SwaggerProps{Host: "h", Security: []map[string][]string{{"a": {"b", "c"}}}}
	var b bytes.Buffer
	fmt.Println(gob.NewEncoder(&b).Encode(p))
	var q spec.SwaggerProps
	fmt.Println(gob.NewDecoder(&b).Decode(&q), q.Host, q.Security)

	r := nl.NewRtAttr(1, []byte{1, 2, 3})
	r.AddRtAttr(2, []byte("x"))
	fmt.Println(r.Serialize(), r.Len())
	as, err := nl.ParseRouteAttr(nl.NewRtAttr(1, []byte{1, 2, 3}).Serialize())
	fmt.Println(as, err)
}

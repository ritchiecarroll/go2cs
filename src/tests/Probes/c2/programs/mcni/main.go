package main

import (
	"fmt"

	types020 "github.com/containernetworking/cni/pkg/types/020"
)

func main() {
	r, err := types020.NewResult([]byte(`{"cniVersion":"0.2.0","ip6":{"ip":"2001:db8::1/64"}}`))
	fmt.Println(err, r.Version())
}

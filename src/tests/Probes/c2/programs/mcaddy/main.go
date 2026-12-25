package main

import (
	"fmt"

	"github.com/caddyserver/caddy/v2"
)

type mod struct{ N int }

func (mod) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{ID: "x.y.mod", New: func() caddy.Module { return new(mod) }}
}

func main() {
	caddy.RegisterModule(mod{})
	mi, err := caddy.GetModule("x.y.mod")
	fmt.Println(mi, err, caddy.GetModules("x.y"))
	a, err := caddy.ParseNetworkAddress("tcp/:80-82")
	fmt.Println(a, err, a.PortRangeSize())
	d, err := caddy.ParseDuration("1d2h")
	fmt.Println(d, err, caddy.NewReplacer().ReplaceAll("{x} a", "-"))
}

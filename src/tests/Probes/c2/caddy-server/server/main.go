package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/caddyserver/caddy/v2"
	_ "github.com/caddyserver/caddy/v2/modules/caddyhttp"
	_ "github.com/caddyserver/caddy/v2/modules/caddyhttp/encode"
	_ "github.com/caddyserver/caddy/v2/modules/caddyhttp/encode/gzip"
	_ "github.com/caddyserver/caddy/v2/modules/caddyhttp/encode/zstd"
	_ "github.com/caddyserver/caddy/v2/modules/caddyhttp/fileserver"
	_ "github.com/caddyserver/caddy/v2/modules/caddyhttp/headers"
	_ "github.com/caddyserver/caddy/v2/modules/caddyhttp/reverseproxy"
	_ "github.com/caddyserver/caddy/v2/modules/caddyhttp/rewrite"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println(len(caddy.GetModules("http.handlers")), len(caddy.GetModules("http.matchers")), len(caddy.GetModules("http.encoders")))
		return
	}
	b, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	var cfg caddy.Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		panic(err)
	}
	if err := caddy.Run(&cfg); err != nil {
		fmt.Println("RUN", err)
		os.Exit(3)
	}
	fmt.Println("READY")
	io.Copy(io.Discard, os.Stdin)
	fmt.Println("STOP", caddy.Stop())
}

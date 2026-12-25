package main

import (
	"os"

	"github.com/hashicorp/go-hclog"
)

func main() {
	l := hclog.New(&hclog.LoggerOptions{Name: "app", Output: os.Stdout, DisableTime: true})
	l.Info("started", "port", 8080)
	l.Named("db").Warn("slow", "ms", 12)
}

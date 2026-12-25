package main

import (
	"fmt"

	"github.com/nats-io/nats.go"
)

func main() { fmt.Println(nats.NewInbox() != "", nats.DefaultURL) }

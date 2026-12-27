// Fixture for test-local-refs-platform.ps1, the TWIN arm: a module that brings a golang.org/x package beside a
// standard library package, net, that imports the standard library's own copy of it.
package main

import (
	"context"
	"fmt"
	"net"

	"golang.org/x/net/dns/dnsmessage"
)

// lookup asks a name server that is not there, so net builds a DNS question with its own copy of the package.
func lookup() bool {
	resolver := net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
		client, server := net.Pipe()
		server.Close()
		return client, nil
	}}

	_, err := resolver.LookupTXT(context.Background(), "name.invalid.")
	return err != nil
}

func main() {
	fmt.Println(dnsmessage.Name(), lookup())
}

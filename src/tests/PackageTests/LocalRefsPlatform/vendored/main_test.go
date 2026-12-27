package main

import (
	"testing"

	"golang.org/x/net/dns/dnsmessage"
)

func TestTwin(t *testing.T) {
	if dnsmessage.Name() != "the module's dnsmessage" || !lookup() {
		t.Error("the module's package, or net's lookup, did not answer")
	}
}

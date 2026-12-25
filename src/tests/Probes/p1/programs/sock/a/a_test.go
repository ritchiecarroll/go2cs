package a

import (
	"os"
	"testing"
)

func TestListen(t *testing.T) {
	os.Remove("left.sock")
	if err := Listen("left.sock"); err != nil {
		t.Fatal(err)
	}
}

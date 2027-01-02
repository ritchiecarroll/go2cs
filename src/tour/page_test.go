package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// The page's script has tests of its own, which need Node.js and no browser.
func TestPageScript(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("Node.js is not installed: the page's script is not tested")
	}
	output, err := exec.Command(node, filepath.Join("testdata", "page_test.js")).CombinedOutput()
	t.Logf("%s", output)
	if err != nil {
		t.Fatal(err)
	}
}

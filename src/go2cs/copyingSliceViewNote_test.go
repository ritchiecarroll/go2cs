// copyingSliceViewNote_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// copyingSliceViewNote.go notes, at conversion time, a write through a slice of a pointer-to-array cast that keeps
// the COPYING span, since the copy loses the write.
//
// Since the view doors (arrayPointerViewDoor.go) the span is kept for one operand only, one that holds a FromRef
// mint. A pointer receiver was that operand until it minted from its own box (10.12, W11). Now it takes the door,
// which aliases: the writer's and the clearer's writes reach the receiver, and there is nothing to note. No Go
// operand reaches the span since, so this guards that the receiver's writes no longer copy.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAWriteThroughAReceiverSliceViewAliasesAndIsNotNoted(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/sliceview\n\ngo 1.23\n")

	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "unsafe"

type words struct{ w [4]uint32 }

// writer stores through the view.
func (w *words) writer() {
	view := (*[16]byte)(unsafe.Pointer(w))[:8:8]
	view[3] = 7
}

// clearer clears a reslice of the view.
func (w *words) clearer() {
	view := (*[16]byte)(unsafe.Pointer(w))[:8:8]
	clear(view[:4])
}

// reader only reads the view: the copy is exact.
func (w *words) reader() byte {
	view := (*[16]byte)(unsafe.Pointer(w))[:8:8]
	return view[3]
}

func main() {
	var w words
	w.writer()
	w.clearer()
	println(w.reader())
}
`)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	stderr := captureStderr(t, func() {
		if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
			t.Fatalf("ConvertModule: %v", err)
		}
	})

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "sliceview", "main.cs"))

	// All three views take the door over the receiver's own box, and none keeps the copying span.
	if got := strings.Count(mainCs, "@unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡw), 0, 8, 8, 16)"); got != 3 {
		t.Errorf("the fixture must emit the receiver's view door three times, emitted %d:\n%s", got, mainCs)
	}

	if strings.Contains(mainCs, "ReadOnlySpan<") {
		t.Errorf("a receiver's view must not keep the copying span:\n%s", mainCs)
	}

	var notes []string

	for _, line := range strings.Split(stderr, "\n") {
		if strings.Contains(line, "COPIES the memory it views") {
			notes = append(notes, line)
		}
	}

	if len(notes) != 0 {
		t.Errorf("a view that aliases loses no write, so nothing is noted; %d notes:\n%s", len(notes), strings.Join(notes, "\n"))
	}
}

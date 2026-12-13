// stackAppendProbeCacheDrop_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"go/build"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

// TestStackAppendHarvestRecoversADroppedReplay plants the silent drop a TESTS-CNR twin read on `unique` (12-11): a
// probe cache whose compile entry hits while that compile's "stdout" record is gone. cmd/go then replays nothing and
// exits 0 (cmd/go/internal/work/buildid.go: showStdout's error is discarded by every caller), and because the compile
// entry keeps hitting, the record is never written again. The harvest read "" for every target and the conversion
// emitted no buffer, with no warning.
//
// The plant needs no archived cache. One conversion warms a fresh probe cache; then, for every target, the test
// deletes the index entry of the record whose content is that target's replayed output (a record's output ID is the
// SHA-256 of its bytes), and checks the plain go command now replays nothing. A second conversion must emit the
// buffers the first did, name the recomputation and the probe cache on stderr, and leave the records rewritten.
func TestStackAppendHarvestRecoversADroppedReplay(t *testing.T) {
	isolateConverterPathGlobals(t)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	savedResults, savedFlag := stackAppendHarvests, probeCacheFlag
	t.Cleanup(func() {
		stackAppendHarvests, probeCacheFlag = savedResults, savedFlag
		packageStackAppendSites, packageStackAppendBuffers = nil, nil
	})

	root := t.TempDir()
	appDir := filepath.Join(root, "app")
	probeCache := filepath.Join(root, "probe-cache")
	probeCacheFlag = probeCache

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/sappend\n\ngo 1.25\n")
	writeModuleFile(t, filepath.Join(appDir, "sappend.go"), stackAppendEmissionFixture)

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		recurse:             true,
		stackAppend:         stackAppendOn,
		targetPlatform:      "linux/amd64",
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	convert := func(out string) string {
		stackAppendHarvests = map[string]*stackAppendHarvestResult{}
		options.go2csPath = filepath.Join(root, out)
		build.Default.GOROOT = options.goRoot
		build.Default.GOPATH = options.goPath

		if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
			t.Fatalf("ConvertModule into %s: %v", out, err)
		}

		return stackAppendLines(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "sappend", "sappend.cs")))
	}

	warm := convert("warm")

	if !strings.Contains(warm, "x = append(xᴷ, x, (int64)i);") {
		t.Fatalf("the warm-up conversion emitted no buffer, so this test measured nothing:\n%s", warm)
	}

	// Every target's replay first, then the plant: two targets whose outputs are byte-identical share one record.
	replays := map[string]string{}

	for _, target := range stackAppendHarvestTargets {
		if replays[target] = runStackAppendHarvestCommand(t, appDir, target, options); replays[target] == "" {
			t.Fatalf("%s: the warmed probe cache replayed nothing before the plant", target)
		}
	}

	for _, target := range stackAppendHarvestTargets {
		dropProbeCacheRecord(t, probeCache, replays[target])
	}

	for _, target := range stackAppendHarvestTargets {
		if replay := runStackAppendHarvestCommand(t, appDir, target, options); replay != "" {
			t.Fatalf("%s: the plant did not take; the go command still replays:\n%s", target, replay)
		}
	}

	var dropped string
	stderr := captureStderrWhile(t, func() { dropped = convert("dropped") })

	if dropped != warm {
		t.Errorf("after the plant the conversion emitted:\n%s\nwant what the warm-up emitted:\n%s", dropped, warm)
	}

	if !strings.Contains(stderr, probeCache) || !strings.Contains(stderr, "recomputed") {
		t.Errorf("stderr does not name the recomputation and the probe cache %s:\n%s", probeCache, stderr)
	}

	for _, target := range stackAppendHarvestTargets {
		if replay := runStackAppendHarvestCommand(t, appDir, target, options); replay != replays[target] {
			t.Errorf("%s: the recomputation did not rewrite the record; the go command now replays:\n%s", target, replay)
		}
	}
}

// stackAppendLines is the lines of an emission that carry a buffer, its pass, or a move.
func stackAppendLines(emitted string) string {
	var lines []string

	for _, line := range strings.Split(strings.ReplaceAll(emitted, "\r\n", "\n"), "\n") {
		if strings.Contains(line, "ᴷ") || strings.Contains(line, "stackAppend<") || strings.Contains(line, "move2heap") {
			lines = append(lines, line)
		}
	}

	return strings.Join(lines, "\n")
}

// runStackAppendHarvestCommand runs the build harvest's own go command for target in dir and returns what it printed.
func runStackAppendHarvestCommand(t *testing.T, dir, target string, options Options) string {
	t.Helper()

	command := newStackAppendHarvestCommand(false, target, options)
	cmd := exec.Command(command.goTool, command.args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), command.env...)

	output, err := cmd.CombinedOutput()

	if err != nil {
		t.Fatalf("%s: the harvest command failed: %v\n%s", target, err, output)
	}

	return string(output)
}

// dropProbeCacheRecord deletes every index entry of cache that names the record holding exactly content: a cmd/go
// index entry is one line, "v1 <action ID> <output ID> <size> <time>", and an output ID is the SHA-256 of the bytes.
func dropProbeCacheRecord(t *testing.T, cache, content string) {
	t.Helper()

	sum := sha256.Sum256([]byte(content))
	outputID := hex.EncodeToString(sum[:])

	err := filepath.WalkDir(cache, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, "-a") {
			return err
		}

		index, err := os.ReadFile(path)

		if fields := strings.Fields(string(index)); err == nil && len(fields) >= 3 && fields[2] == outputID {
			return os.Remove(path)
		}

		return err
	})

	if err != nil {
		t.Fatalf("walking the probe cache %s: %v", cache, err)
	}
}

// captureStderrWhile runs fn with os.Stderr redirected to a pipe that is drained as it fills, and returns what fn wrote.
func captureStderrWhile(t *testing.T, fn func()) string {
	t.Helper()

	reader, writer, err := os.Pipe()

	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}

	var captured bytes.Buffer
	done := make(chan struct{})

	go func() {
		io.Copy(&captured, reader)
		close(done)
	}()

	saved := os.Stderr
	os.Stderr = writer

	func() {
		defer func() { os.Stderr = saved }()
		fn()
	}()

	writer.Close()
	<-done
	reader.Close()

	return captured.String()
}

// TestStackAppendHarvestAnswerChecksItsInvariant drives each branch of stackAppendHarvestAnswer with a scripted
// harvest: what it returns, what it prints, and whether it refuses the run.
func TestStackAppendHarvestAnswerChecksItsInvariant(t *testing.T) {
	savedHarvest, savedResults, savedRefuse, savedFlag := stackAppendHarvest, stackAppendHarvests, stackAppendHarvestRefuse, probeCacheFlag
	t.Cleanup(func() {
		stackAppendHarvest, stackAppendHarvests, stackAppendHarvestRefuse, probeCacheFlag = savedHarvest, savedResults, savedRefuse, savedFlag
		stackAppendHarvestWarned = sync.Map{}
	})

	probeCacheFlag = t.TempDir()
	failed := errors.New("exit status 1")
	const unit = "# example.com/sa\nsa.go:4:6: can inline f\n"

	type run struct {
		output string
		err    error
	}

	for _, arm := range []struct {
		name           string
		plain, forced  run
		units          []string
		want           string
		warn, refuse   string
		forcedExpected bool
	}{
		{name: "reported", plain: run{unit, nil}, units: []string{stackAppendUnitPackage}, want: unit},
		{name: "target builds nothing", plain: run{"package example.com/sa: build constraints exclude all Go files in /w\n", failed}, units: []string{stackAppendUnitPackage}},
		{name: "dropped replay", plain: run{"", nil}, forced: run{unit, nil}, units: []string{stackAppendUnitPackage}, want: unit, warn: "recomputed with -a", forcedExpected: true},
		{name: "compiler reports nothing", plain: run{"", nil}, forced: run{"", nil}, units: []string{stackAppendUnitPackage}, forcedExpected: true},
		{name: "bad record fails the build", plain: run{"go: corrupt\n", failed}, forced: run{unit, nil}, units: []string{stackAppendUnitPackage}, want: unit, warn: "succeeded with -a", forcedExpected: true},
		{name: "cannot build", plain: run{"sa.go:3:2: undefined: g\n", failed}, forced: run{"sa.go:3:2: undefined: g\n", failed}, units: []string{stackAppendUnitPackage}, warn: "cannot build", forcedExpected: true},
		{name: "contradiction", plain: run{"", nil}, forced: run{"sa.go:3:2: undefined: g\n", failed}, units: []string{stackAppendUnitPackage}, refuse: "fails with -a", forcedExpected: true},
		{name: "external unit dropped", plain: run{"# example.com/sa [example.com/sa.test]\n", nil}, forced: run{"# example.com/sa [example.com/sa.test]\n# example.com/sa_test [example.com/sa.test]\n", nil}, units: []string{stackAppendUnitInternalTest, stackAppendUnitExternalTest}, want: "# example.com/sa [example.com/sa.test]\n# example.com/sa_test [example.com/sa.test]\n", warn: "external test package", forcedExpected: true},
	} {
		stackAppendHarvests = map[string]*stackAppendHarvestResult{}
		stackAppendHarvestWarned = sync.Map{}
		forcedRan, refused := false, ""

		stackAppendHarvest = func(dir string, tests bool, target string, options Options, force bool) (string, error) {
			if force {
				forcedRan = true
				return arm.forced.output, arm.forced.err
			}

			return arm.plain.output, arm.plain.err
		}

		stackAppendHarvestRefuse = func(message string) { refused = message }

		var got string
		stderr := captureStderrWhile(t, func() { got = stackAppendHarvestAnswer("/w/sa", false, "linux/amd64", Options{}, arm.units) })

		if got != arm.want {
			t.Errorf("%s: answered %q, want %q", arm.name, got, arm.want)
		}

		if forcedRan != arm.forcedExpected {
			t.Errorf("%s: forced harvest ran %v, want %v", arm.name, forcedRan, arm.forcedExpected)
		}

		if arm.warn == "" && stderr != "" || arm.warn != "" && !strings.Contains(stderr, arm.warn) {
			t.Errorf("%s: stderr %q, want it to hold %q", arm.name, stderr, arm.warn)
		}

		if arm.refuse == "" && refused != "" || arm.refuse != "" && !strings.Contains(refused, arm.refuse) {
			t.Errorf("%s: refusal %q, want it to hold %q", arm.name, refused, arm.refuse)
		}
	}
}

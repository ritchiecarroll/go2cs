// convertTimeout_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

// The -convert-timeout flag: the -stdlib driver's per-package conversion cap.
//
// The cap was hard-coded at ten minutes until 2026-09-02, when concurrent lane load pushed one
// package's conversion past it mid two-seeded A/B -- which would have reported a whole package as
// a spurious emission difference. These tests pin the three properties that make the knob
// discoverable and safe: the default is unchanged for anyone who does not pass the flag, a
// non-positive value dies at the command line rather than firing on every package, and the fired
// message names the flag so the next reader learns the knob from the failure text.

// TestConvertTimeoutDefaultIsTenMinutes pins the default at the value the cap was hard-coded to,
// so adding the flag changed nothing for a caller who does not pass it. The source assertion is
// the load-bearing half: the constant alone could stay 10m while main.go registered a literal.
func TestConvertTimeoutDefaultIsTenMinutes(t *testing.T) {
	if defaultConvertTimeout != 10*time.Minute {
		t.Errorf("defaultConvertTimeout = %s, want 10m0s -- the flag's default must reproduce the cap that was hard-coded before it existed", defaultConvertTimeout)
	}

	source := readConverterSource(t, "main.go")

	const registration = `commandLine.Duration("convert-timeout", defaultConvertTimeout,`

	if !strings.Contains(source, registration) {
		t.Errorf("main.go does not register -convert-timeout with defaultConvertTimeout as its default (looked for %q); a literal there can drift from the constant this test pins", registration)
	}
}

// TestConvertTimeoutRejectsNonPositive pins the fail-fast posture -test-timeout established: a
// zero or negative cap fires the instant a conversion starts, so it must be rejected at the
// command line -- otherwise every package "times out" and the run reads as a corpus-wide failure.
func TestConvertTimeoutRejectsNonPositive(t *testing.T) {
	for _, bad := range []time.Duration{0, -time.Nanosecond, -30 * time.Minute} {
		err := validateConvertTimeout(bad)

		if err == nil {
			t.Errorf("validateConvertTimeout(%s) = nil, want an error -- a non-positive cap fires immediately", bad)
			continue
		}

		if !strings.Contains(err.Error(), "-convert-timeout") {
			t.Errorf("validateConvertTimeout(%s) error %q does not name the flag", bad, err)
		}
	}

	for _, good := range []time.Duration{time.Nanosecond, time.Second, defaultConvertTimeout, 90 * time.Minute} {
		if err := validateConvertTimeout(good); err != nil {
			t.Errorf("validateConvertTimeout(%s) = %v, want nil", good, err)
		}
	}

	// The validation is only fail-fast if main() actually calls it and dies on the result; a
	// helper nothing consults is a guard that cannot fire.
	source := readConverterSource(t, "main.go")

	const call = `if err := validateConvertTimeout(options.convertTimeout); err != nil {`

	index := strings.Index(source, call)

	if index < 0 {
		t.Fatalf("main.go does not validate -convert-timeout (looked for %q)", call)
	}

	window := source[index:min(index+len(call)+200, len(source))]

	if !strings.Contains(window, "log.Fatal") {
		t.Errorf("main.go validates -convert-timeout but does not die on the result; the branch reads:\n%s", window)
	}
}

// TestConvertTimeoutFiredMessageNamesFlag drives the timeout path deterministically -- the work
// function blocks until the test releases it, so the cap is the only thing that can complete the
// select -- and pins that the message carries both the elapsed budget and the flag that raises it.
func TestConvertTimeoutFiredMessageNamesFlag(t *testing.T) {
	release := make(chan struct{})
	defer close(release)

	err := runPackageConversionWithTimeout(5*time.Millisecond, func() error {
		<-release
		return nil
	})

	if err == nil {
		t.Fatal("runPackageConversionWithTimeout returned nil for a conversion that never completes; the cap did not fire")
	}

	message := err.Error()

	for _, want := range []string{"timed out", "5ms", "-convert-timeout", "safety net"} {
		if !strings.Contains(message, want) {
			t.Errorf("fired-cap message %q does not contain %q", message, want)
		}
	}
}

// TestConvertTimeoutPassesWorkThrough is the negative control for the test above: the same helper
// must return the conversion's own result untouched when the work finishes inside the cap, and
// must recover a panic in the conversion goroutine rather than taking the process down.
func TestConvertTimeoutPassesWorkThrough(t *testing.T) {
	if err := runPackageConversionWithTimeout(time.Minute, func() error { return nil }); err != nil {
		t.Errorf("runPackageConversionWithTimeout = %v, want nil for work that succeeds inside the cap", err)
	}

	err := runPackageConversionWithTimeout(time.Minute, func() error { panic("boom") })

	if err == nil || !strings.Contains(err.Error(), "panic in package conversion") {
		t.Errorf("runPackageConversionWithTimeout = %v, want the recovered-panic error", err)
	}
}

// TestPackageConvertTimeoutResolution pins the driver's own resolution: the flag's value when one
// was parsed, and the default when the Options were built in code (unit tests, internal drivers)
// rather than from the command line -- a zero there must not fire the cap instantly.
func TestPackageConvertTimeoutResolution(t *testing.T) {
	cases := []struct {
		name    string
		options time.Duration
		want    time.Duration
	}{
		{"flag value honored", 90 * time.Minute, 90 * time.Minute},
		{"zero takes the default", 0, defaultConvertTimeout},
		{"negative takes the default", -time.Second, defaultConvertTimeout},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			converter := NewStdLibConverter(Options{convertTimeout: tc.options})

			if got := converter.packageConvertTimeout(); got != tc.want {
				t.Errorf("packageConvertTimeout() = %s, want %s", got, tc.want)
			}
		})
	}
}

// TestConvertPackageComposesTheCap pins the driver seam -- convertPackage, the method the -stdlib
// loop calls, must run the conversion through the capped helper using the RESOLVED per-run cap.
// Both halves it composes are pinned behaviorally above; this is what makes them reachable.
//
// The cap is deliberately NOT driven end to end through a real conversion here, and the reason is
// worth stating rather than discovering: a fired cap ABANDONS its conversion goroutine (that is
// what the timeout means), and processConversion both mutates the converter's package-level global
// state and log.Fatalf's on a write failure. An abandoned real conversion would therefore race
// every later test in this package for that global state, and could take the whole binary down
// from a directory the test had already cleaned up -- an unacceptable trade in a suite every lane
// runs as a gate. The helper test above drives the identical select with work that blocks until
// released, which is deterministic and side-effect-free.
func TestConvertPackageComposesTheCap(t *testing.T) {
	source := readConverterSource(t, "stdLibConverter.go")

	const composition = `runPackageConversionWithTimeout(c.packageConvertTimeout(), func() error {`

	if !strings.Contains(source, composition) {
		t.Errorf("convertPackage does not run the conversion through the capped helper with the resolved cap (looked for %q)", composition)
	}
}

// readConverterSource reads one of the converter's own source files for the pins above.
func readConverterSource(t *testing.T, name string) string {
	t.Helper()

	contents, err := os.ReadFile(name)

	if err != nil {
		t.Fatalf("failed to read %s: %v", name, err)
	}

	return string(contents)
}

// TestStdLibTimeoutStopsTheRun drives the -stdlib loop over two packages through stdLibProcessConversion, with the
// first package's work blocked past a 20ms cap. A fired cap abandons its conversion goroutine, which keeps running on
// the converter's package-global state, so the driver must not start the next package beside it (COORD ruling
// 2026-11-05, option (a): end the run at the first timeout). Reproduced before the fix: a full -stdlib run at a
// 1500ms cap died at its 146th of 358 packages on visitFile's "Multiple package names encountered: ecdh and fiat".
func TestStdLibTimeoutStopsTheRun(t *testing.T) {
	root := t.TempDir()
	release := make(chan struct{})
	defer close(release)

	var lock sync.Mutex
	var started []string

	saved := stdLibProcessConversion
	stdLibProcessConversion = func(inputPath string, isDir bool, outputPath string, options Options) error {
		lock.Lock()
		started = append(started, filepath.Base(inputPath))
		lock.Unlock()

		if filepath.Base(inputPath) == "first" {
			<-release
		}

		return nil
	}

	defer func() { stdLibProcessConversion = saved }()

	graph := NewDependencyGraph()
	graph.AddPackage("example.com/first", filepath.Join(root, "first"))
	graph.AddPackage("example.com/second", filepath.Join(root, "second"))
	graph.sortedQueue = []string{"example.com/first", "example.com/second"}

	converter := &StdLibConverter{go2csPath: root, options: Options{convertTimeout: 20 * time.Millisecond}, graph: graph, totalCount: 2, startTime: time.Now()}
	err := converter.convertAllPackages()

	lock.Lock()
	ran := append([]string(nil), started...)
	lock.Unlock()

	if len(ran) != 1 || ran[0] != "first" {
		t.Errorf("packages started: %v, want only the first: the second must not start beside an abandoned conversion", ran)
	}

	if err == nil || !strings.Contains(err.Error(), "example.com/first") || !strings.Contains(err.Error(), "timed out") {
		t.Errorf("convertAllPackages = %v, want an error naming the timed-out package, so main exits 1", err)
	}

	resume, readErr := os.ReadFile(filepath.Join(root, "failed_packages.txt"))

	if readErr != nil || strings.Fields(string(resume)) == nil || strings.Join(strings.Fields(string(resume)), " ") != "example.com/first example.com/second" {
		t.Errorf("failed_packages.txt = %q (%v), want both packages, so -stdlib with that list resumes the run", resume, readErr)
	}

	progress, _ := os.ReadFile(filepath.Join(root, "stdlib_conversion_progress.txt"))

	for _, want := range []string{"TIMED OUT", "NOT CONVERTED"} {
		if !strings.Contains(string(progress), want) {
			t.Errorf("the progress file does not mark a package %s:\n%s", want, progress)
		}
	}
}

// TestStdLibFailedPackageFailsTheRun drives the -stdlib loop over two packages through stdLibProcessConversion, with the
// first failing on a plain error, not a timeout. A package that fails keeps whatever its output root already held, which
// in a seeded root is the seed, so a run that exits 0 reads as "no difference" to every two-seeded footprint: P4's
// full-disk A/B read differ=0 while only 294 of 366 packages had emitted (COORD, 2026-12-10). The run still goes on
// past the failure, and then returns an error naming the count and the resume file, so main exits 1.
func TestStdLibFailedPackageFailsTheRun(t *testing.T) {
	root := t.TempDir()
	var started []string

	saved := stdLibProcessConversion
	stdLibProcessConversion = func(inputPath string, isDir bool, outputPath string, options Options) error {
		started = append(started, filepath.Base(inputPath))

		if filepath.Base(inputPath) == "first" {
			return errors.New("write first.cs: no space left on device")
		}

		return nil
	}

	defer func() { stdLibProcessConversion = saved }()

	graph := NewDependencyGraph()
	graph.AddPackage("example.com/first", filepath.Join(root, "first"))
	graph.AddPackage("example.com/second", filepath.Join(root, "second"))
	graph.sortedQueue = []string{"example.com/first", "example.com/second"}

	converter := &StdLibConverter{go2csPath: root, graph: graph, totalCount: 2, startTime: time.Now()}
	err := converter.convertAllPackages()

	if !reflect.DeepEqual(started, []string{"first", "second"}) {
		t.Errorf("packages started: %v, want both: a failure that is not a timeout leaves nothing running, so the run goes on", started)
	}

	if !errors.Is(err, errPackagesFailed) || !strings.Contains(err.Error(), "1 of 2") || !strings.Contains(err.Error(), "failed_packages.txt") {
		t.Errorf("convertAllPackages = %v, want an error naming 1 of 2 packages failed and failed_packages.txt, so main exits 1", err)
	}

	if !reflect.DeepEqual(converter.failedPackages, []string{"example.com/first"}) {
		t.Errorf("failedPackages = %v, want the failed package, for a multi-target run to record", converter.failedPackages)
	}

	resume, readErr := os.ReadFile(filepath.Join(root, "failed_packages.txt"))

	if readErr != nil || strings.Join(strings.Fields(string(resume)), " ") != "example.com/first" {
		t.Errorf("failed_packages.txt = %q (%v), want only the failed package", resume, readErr)
	}
}

// TestStdLibUnwritableResumeListIsNotPointedAt fails one package with failed_packages.txt unwritable (a directory holds
// its name), as a full disk can leave it. The run still fails, and its error must not send the reader to a file that
// is not there: it names the log instead and says the file could not be written (P3's NIT on STDLIB-FAILED-PACKAGE-EXIT,
// 2026-12-10). Red before: os.Create's error was dropped and the error said the file "lists them to convert again".
func TestStdLibUnwritableResumeListIsNotPointedAt(t *testing.T) {
	root := t.TempDir()

	if err := os.Mkdir(filepath.Join(root, "failed_packages.txt"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	saved := stdLibProcessConversion
	stdLibProcessConversion = func(inputPath string, isDir bool, outputPath string, options Options) error {
		return errors.New("write only.cs: no space left on device")
	}

	defer func() { stdLibProcessConversion = saved }()

	graph := NewDependencyGraph()
	graph.AddPackage("example.com/only", filepath.Join(root, "only"))
	graph.sortedQueue = []string{"example.com/only"}

	converter := &StdLibConverter{go2csPath: root, graph: graph, totalCount: 1, startTime: time.Now()}
	err := converter.convertAllPackages()

	if !errors.Is(err, errPackagesFailed) {
		t.Fatalf("convertAllPackages = %v, want errPackagesFailed", err)
	}

	if strings.Contains(err.Error(), "lists") || !strings.Contains(err.Error(), "could not be written") {
		t.Errorf("convertAllPackages = %q, want it to say failed_packages.txt could not be written, not that it lists them", err)
	}
}

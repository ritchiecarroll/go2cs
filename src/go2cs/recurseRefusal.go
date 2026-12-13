// recurseRefusal.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"errors"
	"fmt"
	"log"
	"strings"
)

// A package refused at a pre-emission gate (GO2CS2001 cgo, GO2CS2002, GO2CS2003, GO2CS2005, GO2CS2006) gets no
// project. A single-package conversion has nothing else to convert, so the refusal is fatal there, as it always was.
// Under -recurse one refused package used to end the whole run, and every package queued behind it went unconverted. So
// -recurse skips it instead: its diagnostics print as errors, the rest of the module converts, and the run ends
// nonzero naming the refused package and each converted package that imports it (those cannot build until it
// converts). A code downgraded by -warn never reaches a gate, so its package is not refused at all. A package that
// fails to load or panics was already skipped; it now makes the run end nonzero too, where it used to exit 0.
// -tests -recurse skips a refused package too, and then gives each tested package its own verdict, as `go test ./...`
// does: one that is refused, or whose test closure imports a refused package, is named with that reason and gets no
// test project, and the rest are converted and tested. The run still ends nonzero, as `go test ./...` exits 1 when a
// package fails to build. A failed package does not stop -tests -recurse, as before.

// packageRefusal is a pre-emission refusal returned to the -recurse driver instead of ending the process.
type packageRefusal struct {
	code string // the refusal's diagnostic code
	err  error  // the gate's refusal, whose text names the package and the sites
}

func (r *packageRefusal) Error() string { return fmt.Sprintf("Refusing to convert: %s", r.err) }

func (r *packageRefusal) Unwrap() error { return r.err }

// refusePackage ends a single-package conversion with the refusal, as every gate always did. Under -recurse
// (options.skipRefusedPackages) it returns the refusal instead, for convertAll to record and skip.
func refusePackage(options Options, code string, err error) error {
	if !options.skipRefusedPackages {
		log.Fatalf("Refusing to convert: %s\n", err)
	}

	return &packageRefusal{code: code, err: err}
}

// packageFailuref ends the conversion with a failure that belongs to ONE package, as processConversion always did, for
// every caller but one. Under -tests -recurse phase B (options.returnPackageFailures) it returns the failure instead, so
// the loop records that package and converts and tests the rest, as `go test ./...` goes on past a package it cannot
// build. Before it, one package's test-conversion error ended the whole phase: x/net's internal/http3 failed to resolve
// a test dependency, and the packages queued behind it, and the build failures already held for the summary, were
// never printed. The message is the fatal's own, less its trailing newline.
func packageFailuref(options Options, format string, args ...any) error {
	if !options.returnPackageFailures {
		log.Fatalf(format, args...)
	}

	return fmt.Errorf(strings.TrimSuffix(format, "\n"), args...)
}

// outputWriteError is a package failure whose cause is the disk, not the package: one of its converted files (a source,
// package_info.cs, its .editorconfig) could not be read back or written, so what is on disk is an earlier
// conversion's, or nothing. runError counts it even where it lets other failures go by.
type outputWriteError struct {
	pkgPath string
	err     error
}

func (e *outputWriteError) Error() string { return fmt.Sprintf("package %s: %v", e.pkgPath, e.err) }

func (e *outputWriteError) Unwrap() error { return e.err }

// refusedPackage is one package a -recurse run refused.
type refusedPackage struct {
	path string
	code string
}

// reportRefusedPackages prints the refused packages and then each converted package that imports one directly. Both
// lists are in conversion (dependency) order. A package that imports a refused one only indirectly is not named: it
// fails to build through the direct importer that is named.
func (m *ModuleConverter) reportRefusedPackages(refused []refusedPackage) {
	if len(refused) == 0 {
		return
	}

	refusedCode := make(map[string]string, len(refused))

	fmt.Printf("\nRefused %d %s (no project written):\n", len(refused), plural(len(refused), "package", "packages"))

	for _, r := range refused {
		refusedCode[r.path] = r.code
		fmt.Printf("  %s  %s\n", r.path, r.code)
	}

	var importers []string

	for _, pkgPath := range m.graph.sortedQueue {
		if _, converted := m.convertedCsproj[pkgPath]; !converted {
			continue
		}

		var imports []string

		for _, dep := range m.graph.packages[pkgPath].Dependencies {
			if _, isRefused := refusedCode[dep]; isRefused {
				imports = append(imports, dep)
			}
		}

		if len(imports) > 0 {
			importers = append(importers, fmt.Sprintf("  %s  imports %s", pkgPath, strings.Join(imports, ", ")))
		}
	}

	if len(importers) > 0 {
		fmt.Printf("%d converted %s a refused package and will not build until it converts:\n%s\n", len(importers),
			plural(len(importers), "package imports", "packages import"), strings.Join(importers, "\n"))
	}
}

// refusalError is runError's error when refused packages are the only reason the run fails. -tests -recurse goes on
// to phase B past it (moduleTestsDriver.go), and stops at any other phase-A error.
type refusalError struct{ text string }

func (e *refusalError) Error() string { return e.text }

// runError is ConvertModule's error when a package was refused or failed (did not load, or panicked), raised after
// the rest of the run's output is written; nil when every package converted. -tests -recurse (includeTestClosure)
// goes on past a failed package, as it always did: its phase A converts the closure for phase B, and a failed
// third-party package there is not a reason to stop (ruled out of scope with that driver's refusals). A package that
// could not write its output is the exception (outputWriteError, m.writeFailed): phase B would build and test its
// stale files as though it converted, so it fails phase A there too (COORD, 2026-12-10).
func (m *ModuleConverter) runError() error {
	var parts []string

	if len(m.refused) > 0 {
		paths := make([]string, len(m.refused))

		for i, r := range m.refused {
			paths[i] = r.path
		}

		parts = append(parts, fmt.Sprintf("%d %s refused: %s", len(m.refused), plural(len(m.refused), "package", "packages"), strings.Join(paths, ", ")))
	}

	refusedOnly := len(parts) > 0

	if len(m.failed) > 0 && !m.includeTestClosure {
		parts = append(parts, fmt.Sprintf("%d %s failed: %s", len(m.failed), plural(len(m.failed), "package", "packages"), strings.Join(m.failed, ", ")))
		refusedOnly = false
	} else if len(m.writeFailed) > 0 {
		parts = append(parts, fmt.Sprintf("%d %s could not write %s output: %s", len(m.writeFailed),
			plural(len(m.writeFailed), "package", "packages"), plural(len(m.writeFailed), "its", "their"), strings.Join(m.writeFailed, ", ")))
		refusedOnly = false
	}

	if len(parts) == 0 {
		return nil
	}

	if refusedOnly {
		return &refusalError{text: parts[0]}
	}

	return errors.New(strings.Join(parts, "; "))
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}

	return many
}

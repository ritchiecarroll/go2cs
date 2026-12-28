// staleOutputs.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// A Go file that is deleted, renamed, or not selected any more leaves its C# in the output, where the project builds every .cs file.
// The build then stops with CS0111 on what a renamed file declares twice, or, worse, takes the old code without a word: the
// String method of a deleted file still wrote its text where Go wrote a number.
//
// Such a file is set aside, not deleted: it keeps its folder and gets the extension .old, which nothing builds, since somebody may
// have worked on it. Only a file of go2cs's own is touched: the record of the earlier conversion names it (outputsLock.go), or,
// where there is none, it holds the line that closes a converted file's class. It is not marked as hand-owned
// (GoManualConversion) and has no hand-written companion (<name>_impl.cs), and it is neither a file of this conversion nor one of
// the package's metadata files, nor one of its tests. It runs for the packages of a -recurse conversion alone, the
// first part of a -tests -recurse run included, and never in the repository's corpus, whose folders hold more than one conversion writes.

// staleOutputsSetAside holds what the run set aside, "<path> -> <name>.old (why)", for the lines at its end.
var staleOutputsSetAside []string

// convertedFileEnd matches the line that closes the class of a converted file (visitFile.go).
var convertedFileEnd = regexp.MustCompile(`(?m)^} // end \w+_package\r?$`)

// setAsideStaleOutputs renames the C# files in packageOutputPath that an earlier conversion wrote and this one, which wrote
// outputFileNames from the package in sourceDir, did not. The reason it notes is that the Go file is gone, or that it is still there
// and this conversion's target or tags leave it out: a folder holds the program for one target.
func setAsideStaleOutputs(packageOutputPath, sourceDir string, outputFileNames []string, options Options) error {
	if !options.recurse || options.convertTests || len(outputFileNames) == 0 {
		return nil
	}

	if _, inside := repositoryCorpusOf(packageOutputPath); inside {
		return nil
	}

	entries, err := os.ReadDir(packageOutputPath)

	if err != nil {
		return err
	}

	written := func(name string) bool {
		return slices.ContainsFunc(outputFileNames, func(output string) bool { return strings.EqualFold(filepath.Base(output), name) })
	}

	// The names an earlier conversion recorded for this package, nil where it left no record.
	var recorded map[string]string

	if recurseOutputs != nil {
		recorded = recurseOutputs.before[packageOutputPath]
	}

	for _, entry := range entries {
		name := entry.Name()

		if !entry.Type().IsRegular() || filepath.Ext(name) != ".cs" || name == PackageInfoFileName || name == PackageInitFileName || isTestOutput(name) || written(name) {
			continue
		}

		path := filepath.Join(packageOutputPath, name)

		if _, listed := recorded[name]; recorded != nil && !listed {
			continue
		}

		if own, err := isOwnStaleOutput(path, recorded != nil); err != nil {
			return err
		} else if !own {
			continue
		}

		if err := setAsideOutput(path, strings.TrimSuffix(name, ".cs")+".go", sourceDir, options); err != nil {
			return err
		}
	}

	return nil
}

// setAsideOutput renames path, the C# of the Go file source in sourceDir, and notes it for the end of the run.
func setAsideOutput(path, source, sourceDir string, options Options) error {
	aside := freeName(path + ".old")

	if err := os.Rename(path, aside); err != nil {
		return err
	}

	why := "is gone"

	if replacedByPortableFile(sourceDir, source) {
		why = "gives way to the module's portable Go files"
	} else if fileExists(filepath.Join(sourceDir, source)) {
		why = "is not built for " + options.targetPlatform
	}

	staleOutputsSetAside = append(staleOutputsSetAside, fmt.Sprintf("%s -> %s (%s %s)", path, filepath.Base(aside), source, why))

	return nil
}

// isTestOutput reports the files of a -tests run into the same folder. The program's project leaves them out of its build
// (csproj-template.xml, Compile Remove), and the test project beside it takes them.
func isTestOutput(name string) bool {
	return strings.HasSuffix(name, "_test.cs") || name == testPackageInfoFileName || name == "go2cs_test_host.cs"
}

// isOwnStaleOutput reports whether path, a C# file this conversion did not write, is one an earlier conversion wrote: recorded says
// that its record names it.
func isOwnStaleOutput(path string, recorded bool) (bool, error) {
	stem := strings.TrimSuffix(path, ".cs")

	if strings.HasSuffix(stem, "_impl") || fileExists(stem+"_impl.cs") {
		return false, nil
	}

	if handOwned, err := containsManualConversionMarker(path); err != nil || handOwned {
		return false, err
	}

	if recorded {
		return true, nil
	}

	content, err := os.ReadFile(path)

	return err == nil && convertedFileEnd.Match(content), err
}

// takeStaleOutputSummary names the files set aside since the last call, empty when there are none.
func takeStaleOutputSummary() string {
	if len(staleOutputsSetAside) == 0 {
		return ""
	}

	summary := fmt.Sprintf("\n%d C# %s of an earlier conversion %s no part of this one. The build would still take %s, so %s set aside\n"+
		"under another name, and can be deleted:\n  %s\n", len(staleOutputsSetAside), plural(len(staleOutputsSetAside), "file", "files"),
		plural(len(staleOutputsSetAside), "is", "are"), plural(len(staleOutputsSetAside), "it", "them"),
		plural(len(staleOutputsSetAside), "it is", "they are"), strings.Join(staleOutputsSetAside, "\n  "))

	staleOutputsSetAside = nil

	return summary
}

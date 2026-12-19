// ConvertedFileNames.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// The ONE harness-side definition of which .cs file the converter writes a Go source file to. It is
// LINKED by path into every harness that pairs a .go with its .cs or .cs.target (BehavioralRunner,
// the MSTest BehavioralTests, UpdateTestTargets and PerformanceRunner), for the same reason
// ConverterBuildInputs.cs and PlatformExclusive.cs are: the harnesses take no assembly dependency
// on each other.
//
// It mirrors the converter's OutputStem (src/go2cs/internal/outputnames). A Go stem that lands in
// go2cs-gen's non-converted name space takes the converter's collision marker, case-insensitively:
// a suffix (`*_impl`, `*_impl_test`, `*.g`) on its token, table_impl.go -> table_Δimpl.cs and
// table.g.go -> table.Δg.cs; an exact metadata stem on the whole stem, package_info.go ->
// Δpackage_info.cs. The names the converter writes itself are escaped the same way: package_init.go ->
// Δpackage_init.cs, sqlite.cgo.go -> sqlite.Δcgo.cs. Every other stem is unchanged. TestHarnessFileNamesFollowTheConverter
// (src/go2cs/outputFileNames_test.go) reads this file and fails if its lists or marker drift from the
// converter's, and fails on any harness site that derives a .cs from a .go by extension change.

using System;
using System.IO;

internal static class ConvertedFileNames
{
    private static readonly string[] NonConvertedStemSuffixes = ["_impl_test", "_impl", ".g"];

    private static readonly string[] NonConvertedStems = ["package_info", "package_test_info", "package_info_internal_test", "package_info_external_test", "go2cs_test_host"];

    // Names the converter writes itself (the cgo bindings file, the ordered package initializer).
    private static readonly string[] ConverterWrittenStemSuffixes = [".cgo"];

    private static readonly string[] ConverterWrittenStems = ["package_init", "package_init_internal_test", "package_init_external_test"];

    private static readonly string[] ReservedStems = [.. NonConvertedStems, .. ConverterWrittenStems];

    private static readonly string[] ReservedStemSuffixes = [.. NonConvertedStemSuffixes, .. ConverterWrittenStemSuffixes];

    private const string CollisionMarker = "Δ";

    // The C# file stem the converter writes the Go source file goFile to.
    public static string OutputStem(string goFile)
    {
        string name = Path.GetFileName(goFile);
        string stem = name.EndsWith(".go", StringComparison.Ordinal) ? name[..^".go".Length] : name;

        foreach (string exact in ReservedStems)
        {
            if (stem.Equals(exact, StringComparison.OrdinalIgnoreCase))
                return CollisionMarker + stem;
        }

        foreach (string suffix in ReservedStemSuffixes)
        {
            if (stem.EndsWith(suffix, StringComparison.OrdinalIgnoreCase))
            {
                // The separator that opens the suffix stays; the marker goes after it, on the token.
                int cut = stem.Length - suffix.Length + 1;
                return stem[..cut] + CollisionMarker + stem[cut..];
            }
        }

        return stem;
    }

    // The full path of the .cs file the converter writes beside the Go source file goFile.
    public static string CsFileFor(string goFile) =>
        Path.Combine(Path.GetDirectoryName(goFile) ?? string.Empty, OutputStem(goFile) + ".cs");
}

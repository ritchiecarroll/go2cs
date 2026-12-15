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
// It mirrors the converter's goFileOutputStem (src/go2cs/outputFileNames.go). A Go stem that lands in
// the hand-own companion name space (`*_impl`, `*_impl_test`, case-insensitive) takes the
// converter's collision marker on the colliding token: table_impl.go -> table_Δimpl.cs. Every other
// stem is unchanged. TestHarnessFileNamesFollowTheConverter (src/go2cs/outputFileNames_test.go) reads
// this file and fails if its suffix list or marker drifts from the converter's, and fails on any
// harness site that derives a .cs from a .go by extension change.

using System;
using System.IO;

internal static class ConvertedFileNames
{
    private static readonly string[] HandOwnCompanionStemSuffixes = ["_impl_test", "_impl"];

    private const string CollisionMarker = "Δ";

    // The C# file stem the converter writes the Go source file goFile to.
    public static string OutputStem(string goFile)
    {
        string name = Path.GetFileName(goFile);
        string stem = name.EndsWith(".go", StringComparison.Ordinal) ? name[..^".go".Length] : name;

        foreach (string suffix in HandOwnCompanionStemSuffixes)
        {
            if (stem.EndsWith(suffix, StringComparison.OrdinalIgnoreCase))
            {
                // The '_' that opens the suffix stays; the marker goes after it, on the token.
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

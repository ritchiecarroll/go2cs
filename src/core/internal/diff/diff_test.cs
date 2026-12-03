// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.@internal;

using bytes = bytes_package;
using txtar = go.@internal.txtar_package;
using filepath = path.filepath_package;
using testing = testing_package;
using go.@internal;
using path;
using static go.@internal.diff_package;

partial class diff_internal_test_package {

internal static slice<byte> clean(slice<byte> text) {
    text = bytes.ReplaceAll(text, slice<byte>("$\n"u8), slice<byte>("\n"u8));
    text = bytes.TrimSuffix(text, slice<byte>("^D\n"u8));
    return text;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string testdataTxtˢ => ref testdataTxtˢᵇ;
private static readonly @string testdataTxtˢᵇ = "testdata/*.txt"u8;
internal static ref readonly @string haveˢ => ref haveˢᵇ;
private static readonly @string haveˢᵇ = "have"u8;
internal static ref readonly @string wantˢ => ref wantˢᵇ;
private static readonly @string wantˢᵇ = "want"u8;

public static void Test(ж<testing.T> t) {
    var (files, _) = filepath.Glob(testdataTxtˢ);
    if (len(files) == 0) {
        t.Fatalf("no testdata");
    }

    foreach (var (_, @file) in range(files)) {
        t.Run(filepath.Base(@file), [GoFunc("Test.func1")] (ж<testing.T> tΔ1) => {
            var (a, err) = txtar.ParseFile(@file);
            if (err != nil) {
                tΔ1.Fatal(err);
            }
            if (len(a.Files) != 3 || a.Files[2].Name != "diff"u8) {
                tΔ1.Fatalf("%s: want three files, third named \"diff\"", @file);
            }
            var evalᴛ1 = clean(a.Files[0].Data);
            var evalᴛ2 = clean(a.Files[1].Data);
            var diffs = Diff(a.Files[0].Name, evalᴛ1, a.Files[1].Name, evalᴛ2);
            var want = clean(a.Files[2].Data);
            if (!bytes.Equal(diffs, want)) {
                var evalᴛ3 = Diff(haveˢ, diffs, wantˢ, want);
                tΔ1.Fatalf("%s: have:\n%s\nwant:\n%s\n%s", @file,
                    diffs, want, evalᴛ3);
            }
        });
    }
}

} // end diff_internal_test_package

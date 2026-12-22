// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.crypto.@internal.fips140test;

using bytes = bytes_package;
using cryptotest = go.crypto.@internal.cryptotest_package;
using static go.crypto.@internal.fips140.check_package;
using checktest = go.crypto.@internal.fips140.check.checktest_package;
using fmt = fmt_package;
using abi = go.@internal.abi_package;
using godebug = go.@internal.godebug_package;
using testenv = go.@internal.testenv_package;
using os = os_package;
using filepath = path.filepath_package;
using runtime = runtime_package;
using testing = testing_package;
using unicode = unicode_package;
using @unsafe = unsafe_package;
using exec = go.os.exec_package;
using fs = go.io.fs_package;
using go.@internal;
using go.crypto.@internal;
using go.crypto.@internal.fips140.check;
using go.os;
using path;
using ꓸꓸꓸnint = variadic<nint>;

partial class fipstest_internal_test_package {

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string fips140ˢ => ref fips140ˢᵇ;
private static readonly @string fips140ˢᵇ = "fips140"u8;
internal static ref readonly @string testRunˢ => ref testRunˢᵇ;
private static readonly @string testRunˢᵇ = "-test.run=^TestIntegrityCheck$"u8;

public static void TestIntegrityCheck(ж<testing.T> t) {
    if (Verified) {
        t.Logf("verified");
        return;
    }

    if (godebug.New(fips140ˢ).Value() == "on"u8) {
        t.Fatalf("GODEBUG=fips140=on but verification did not run");
    }

    cryptotest.MustSupportFIPS140(t);

    var cmd = testenv.Command(new fipstest_internal_test_package.testing_TжTB(t), testenv.Executable(new fipstest_internal_test_package.testing_TжTB(t)), testVˢ, testRunˢ);
    cmd.Env = append(cmd.Environ(), (@string)"GODEBUG=fips140=on");
    var (@out, err) = cmd.CombinedOutput();
    if (err != nil) {
        t.Fatalf("GODEBUG=fips140=on %v failed: %v\n%s", cmd.Args, err, @out);
    }
    t.Logf("exec'ed GODEBUG=fips140=on and succeeded:\n%s", @out);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string fips140testExeˢ => ref fips140testExeˢᵇ;
private static readonly @string fips140testExeˢᵇ = "fips140test.exe"u8;
internal static ref readonly @string codesignˢ => ref codesignˢᵇ;
private static readonly @string codesignˢᵇ = "codesign"u8;

public static void TestIntegrityCheckFailure(ж<testing.T> t) {
    moduleStatus(t);
    cryptotest.MustSupportFIPS140(t);

    var (bin, err) = os.ReadFile(testenv.Executable(new fipstest_internal_test_package.testing_TжTB(t)));
    if (err != nil) {
        t.Fatal(err);
    }

    // Replace the expected module checksum with a different value.
    bin = bytes.ReplaceAll(bin, Linkinfo.Sum[..], bytes.Repeat(slice<byte>("X"u8), len(Linkinfo.Sum)));

    @string binPath = filepath.Join(t.TempDir(), fips140testExeˢ);
    var errΔ1 = os.WriteFile(binPath, bin, 493); if (errΔ1 != nil) {
        t.Fatal(errΔ1);
    }

    if (runtime.GOOS == "darwin"u8) {
        // Regenerate the macOS ad-hoc code signature.
        var cmdΔ1 = testenv.Command(new fipstest_internal_test_package.testing_TжTB(t), codesignˢ, "-s", "-", "-f", binPath);
        var (outΔ1, errΔ2) = cmdΔ1.CombinedOutput();
        if (errΔ2 != nil) {
            t.Fatalf("codesign failed: %v\n%s", errΔ2, outΔ1);
        }
    }

    t.Logf("running modified binary...");
    var cmd = testenv.Command(new fipstest_internal_test_package.testing_TжTB(t), binPath, testVˢ, testRunˢ);
    cmd.Env = append(cmd.Environ(), (@string)"GODEBUG=fips140=on");
    (var @out, err) = cmd.CombinedOutput();
    t.Logf("running with GODEBUG=fips140=on:\n%s", @out);
    if (err == nil) {
        t.Errorf("modified binary did not fail as expected");
    }
    if (!bytes.Contains(@out, slice<byte>("fips140: verification mismatch"u8))) {
        t.Errorf("modified binary did not fail with expected message");
    }
    if (bytes.Contains(@out, slice<byte>("verified"u8))) {
        t.Errorf("modified binary did not exit");
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string textˢ => ref textˢᵇ;
private static readonly @string textˢᵇ = "TEXT"u8;
internal static ref readonly @string staticTextˢ => ref staticTextˢᵇ;
private static readonly @string staticTextˢᵇ = "StaticText"u8;
internal static ref readonly @string rodataˢ => ref rodataˢᵇ;
private static readonly @string rodataˢᵇ = "RODATA"u8;
internal static ref readonly @string noptrdataˢ => ref noptrdataˢᵇ;
private static readonly @string noptrdataˢᵇ = "NOPTRDATA"u8;
internal static ref readonly @string staticDataˢ => ref staticDataˢᵇ;
private static readonly @string staticDataˢᵇ = "StaticData"u8;
internal static ref readonly @string dataˢ => ref dataˢᵇ;
private static readonly @string dataˢᵇ = "DATA"u8;
internal static ref readonly @string checktestTextˢ => ref checktestTextˢᵇ;
private static readonly @string checktestTextˢᵇ = "checktest.TEXT"u8;
internal static ref readonly @string checktestRodataˢ => ref checktestRodataˢᵇ;
private static readonly @string checktestRodataˢᵇ = "checktest.RODATA"u8;
internal static ref readonly @string checktestNoptrdataˢ => ref checktestNoptrdataˢᵇ;
private static readonly @string checktestNoptrdataˢᵇ = "checktest.NOPTRDATA"u8;
internal static ref readonly @string checktestDataˢ => ref checktestDataˢᵇ;
private static readonly @string checktestDataˢᵇ = "checktest.DATA"u8;
internal static ref readonly @string fmtPrintfˢ => ref fmtPrintfˢᵇ;
private static readonly @string fmtPrintfˢᵇ = "fmt.Printf"u8;
internal static ref readonly @string unicodeCategoriesˢ => ref unicodeCategoriesˢᵇ;
private static readonly @string unicodeCategoriesˢᵇ = "unicode.Categories"u8;
internal static ref readonly @string unicodeAsciiHexDigitˢ => ref unicodeAsciiHexDigitˢᵇ;
private static readonly @string unicodeAsciiHexDigitˢᵇ = "unicode.ASCII_Hex_Digit"u8;

public static void TestIntegrityCheckInfo(ж<testing.T> t) {
    cryptotest.MustSupportFIPS140(t);

    // Check that the checktest symbols are initialized properly.
    if (checktest.NOPTRDATA != 1) {
        t.Errorf("checktest.NOPTRDATA = %d, want 1", checktest.NOPTRDATA);
    }
    if (checktest.RODATA != 2) {
        t.Errorf("checktest.RODATA = %d, want 2", checktest.RODATA);
    }
    if (checktest.DATA.P != checktest.ᏑNOPTRDATA) {
        t.Errorf("checktest.DATA.P = %p, want &checktest.NOPTRDATA (%p)", checktest.DATA.P.OrTypedNil(), checktest.ᏑNOPTRDATA);
    }
    if (checktest.DATA.X != 3) {
        t.Errorf("checktest.DATA.X = %d, want 3", checktest.DATA.X);
    }
    if (checktest.NOPTRBSS != 0) {
        t.Errorf("checktest.NOPTRBSS = %d, want 0", checktest.NOPTRBSS);
    }
    if (checktest.BSS != nil) {
        t.Errorf("checktest.BSS = %p, want nil", checktest.BSS.OrTypedNil());
    }
    {
        var p = checktest.PtrStaticData(); if (p != nil && p.Value != 10) {
            t.Errorf("*checktest.PtrStaticData() = %d, want 10", p.Value);
        }
    }

    // Check that the checktest symbols are in the right go:fipsinfo sections.
    [GoFunc("TestIntegrityCheckInfo.func1")] void sect(nint i, @string name, @unsafe.Pointer p) {
        var s = Linkinfo.Sects[i];
        if (!((uintptr)s.Start <= (uintptr)p && (uintptr)p < (uintptr)s.End)) {
            t.Errorf("checktest.%s (%#x) not in section #%d (%#x..%#x)", name, @unsafe.Pointer.OrTypedNil(p), i, @unsafe.Pointer.OrTypedNil(s.Start), @unsafe.Pointer.OrTypedNil(s.End));
        }
    }
    sect(0, textˢ, (@unsafe.Pointer)abi.FuncPCABIInternal(checktest.TEXT));
    {
        @unsafe.Pointer p = checktest.PtrStaticText(); if (p != nil) {
            sect(0, staticTextˢ, p);
        }
    }
    sect(1, rodataˢ, @unsafe.Pointer.FromPinnedBox(Ꮡ(checktest.RODATA)));
    sect(2, noptrdataˢ, @unsafe.Pointer.FromPinnedBox(checktest.ᏑNOPTRDATA));
    {
        var p = checktest.PtrStaticData(); if (p != nil) {
            sect(2, staticDataˢ, @unsafe.Pointer.FromPinnedBox(p));
        }
    }
    sect(3, dataˢ, @unsafe.Pointer.FromPinnedBox(checktest.ᏑDATA));

    // Check that some symbols are not in FIPS sections.
    [GoFunc("TestIntegrityCheckInfo.func2")] void no(@string name, @unsafe.Pointer p, params ꓸꓸꓸnint ixʗp) {
        var ix = ixʗp.sslice();
        foreach (var (_, i) in range(ix)) {
            var s = Linkinfo.Sects[i];
            if ((uintptr)s.Start <= (uintptr)p && (uintptr)p < (uintptr)s.End) {
                t.Errorf("%s (%#x) unexpectedly in section #%d (%#x..%#x)", name, @unsafe.Pointer.OrTypedNil(p), i, @unsafe.Pointer.OrTypedNil(s.Start), @unsafe.Pointer.OrTypedNil(s.End));
            }
        }
    }

    // Check that the symbols are not in unexpected sections (that is, no overlaps).
    no(checktestTextˢ, (@unsafe.Pointer)abi.FuncPCABIInternal(checktest.TEXT), 1, 2, 3);
    no(checktestRodataˢ, @unsafe.Pointer.FromPinnedBox(Ꮡ(checktest.RODATA)), 0, 2, 3);
    no(checktestNoptrdataˢ, @unsafe.Pointer.FromPinnedBox(checktest.ᏑNOPTRDATA), 0, 1, 3);
    no(checktestDataˢ, @unsafe.Pointer.FromPinnedBox(checktest.ᏑDATA), 0, 1, 2);

    // Check that non-FIPS symbols are not in any of the sections.
    no(fmtPrintfˢ, (@unsafe.Pointer)abi.FuncPCABIInternal(((Funcꓸꓸꓸ<@string, any, (nint, error)>)(fmt.Printfᶠ))), 0, 1, 2, 3); // TEXT
    no(unicodeCategoriesˢ, @unsafe.Pointer.FromPinnedBox(unicode.ᏑCategories), 0, 1, 2, 3);                                    // BSS
    no(unicodeAsciiHexDigitˢ, @unsafe.Pointer.FromBox(Ꮡ(unicode.ASCII_Hex_Digit)), 0, 1, 2, 3);                                // DATA

    // Check that we have enough data in total.
    // On arm64 the fips sections in this test currently total 23 kB.
    var n = (uintptr)0;
    foreach (var (_, s) in range(Linkinfo.Sects.ΔRangeSnapshot())) {
        n += (uintptr)s.End - (uintptr)s.Start;
    }
    if (n < 16 * 1024) {
        t.Fatalf("fips sections not big enough: %d, want at least 16 kB", n);
    }
}

} // end fipstest_internal_test_package

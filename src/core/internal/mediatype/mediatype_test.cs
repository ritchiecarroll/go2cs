// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.@internal;

using asan = go.@internal.asan_package;
using mediatype = go.@internal.mediatype_package;
using msan = go.@internal.msan_package;
using race = go.@internal.race_package;
using testenv = go.@internal.testenv_package;
using slices = slices_package;
using testing = testing_package;
using go.@internal;
using static go.@internal.mediatype_internal_test_package;

partial class mediatype_test_package {

partial struct param {
    internal @string k, v;
}

internal partial struct TestParseAndNextParam_tests /*dyn*/ {
    internal @string @in;
    internal @string wantMT;
    internal slice<param> wantP;
    internal error wantErr;
}

public static void TestParseAndNextParam(ж<testing.T> t) {
    var tests = slice<TestParseAndNextParam_tests>([
        new(
            @in: "text/plain",
            wantMT: "text/plain"
        ),
        new(
            @in: "  TEXT/PLAIN ; charset=utf-8 ",
            wantMT: "text/plain",
            wantP: [new("charset", "utf-8")]
        ),
        new(
            @in: "text/plain;",
            wantMT: "text/plain"
        ),
        new(
            @in: "text/plain; charset=utf-8; ",
            wantMT: "text/plain",
            wantP: [new("charset", "utf-8")]
        ),
        new(
            @in: @"form-data; name=""foo""; filename=""bar.txt""",
            wantMT: "form-data",
            wantP: [new("name", "foo"), new("filename", "bar.txt")]
        ),
        new(
            @in: @"form-data; name=""a\""b\\c""; filename=""""",
            wantMT: "form-data",
            wantP: [new("name", @"a""b\c"), new("filename", "")]
        ),
        new(
            @in: @"form-data; name=""file""; filename=""C:\dev\go\robots.txt""",
            wantMT: "form-data",
            wantP: [new("name", "file"), new("filename", @"C:\dev\go\robots.txt")]
        ),
        new(
            // *-encoded parameters and continuations are returned literally without decoding.
            @in: @"form-data; name=""foo""; filename*=UTF-8''bar%20baz.txt; a*0=""x""; a*1=""y""",
            wantMT: "form-data",
            wantP: [
                new("name", "foo"),
                new("filename*", "UTF-8''bar%20baz.txt"),
                new("a*0", "x"),
                new("a*1", "y")
            ]
        ),
        new(
            @in: "",
            wantErr: mediatype.ErrNoMediaType
        ),
        new(
            @in: @"""attachment""",
            wantErr: mediatype.ErrNoMediaType
        ),
        new(
            @in: "bogus bogus",
            wantErr: mediatype.ErrNoSlashAfterFirstToken
        ),
        new(
            @in: "bogus/<script>alert</script>",
            wantErr: mediatype.ErrNoTokenAfterSlash
        ),
        new(
            @in: "bogus/bogus<script>alert</script>",
            wantErr: mediatype.ErrUnexpectedContentAfterMediaSubtype
        ),
        new(
            @in: "text/plain; boundary=",
            wantMT: "text/plain",
            wantErr: mediatype.ErrInvalidMediaParameter
        ),
        new(
            @in: "text/plain; ;a=1",
            wantMT: "text/plain",
            wantErr: mediatype.ErrInvalidMediaParameter
        ),
        new(
            @in: @"text/plain; a=""1"" b=""2""",
            wantMT: "text/plain",
            wantP: [new("a", "1")],
            wantErr: mediatype.ErrInvalidMediaParameter
        ),
        new(
            @in: @"text/plain; a=""unclosed",
            wantMT: "text/plain",
            wantErr: mediatype.ErrInvalidMediaParameter
        ),
        new(
            @in: "text/plain; a=\"line1\nline2\"",
            wantMT: "text/plain",
            wantErr: mediatype.ErrInvalidMediaParameter
        )
    ]);

    foreach (var (_, tc) in range(tests)) {
        var (mt, @params, err) = mediatype.Parse(tc.@in);
        if (mt != tc.wantMT) {
            t.Errorf("Parse(%q) mediatype = %q, want %q", tc.@in, mt, tc.wantMT);
        }
        if (err != nil) {
            if (!AreEqual(err, tc.wantErr)) {
                t.Errorf("Parse(%q) err = %v, want %v", tc.@in, err, tc.wantErr);
            }
            continue;
        }
        slice<param> gotP = default;
        while (@params != ""u8) {
            @string k = default, v = default;
            (k, v, @params, err) = mediatype.NextParam(@params);
            if (err != nil) {
                break;
            }
            if (k == ""u8) {
                break;
            }
            gotP = append(gotP, new param(k, v));
        }
        if (!AreEqual(err, tc.wantErr)) {
            t.Errorf("NextParam(%q) err = %v, want %v", tc.@in, err, tc.wantErr);
        }
        if (!slices.Equal<slice<param>, param>(gotP, tc.wantP)) {
            t.Errorf("Parse(%q) params = %v, want %v", tc.@in, gotP, tc.wantP);
        }
    }
}

internal partial struct TestDecodeExtValue_tests /*dyn*/ {
    internal @string @in;
    internal @string want;
    internal bool wantOK;
}

public static void TestDecodeExtValue(ж<testing.T> t) {
    var tests = slice<TestDecodeExtValue_tests>([
        new("UTF-8''foo-%c3%a4-%e2%82%ac.html", "foo-ä-€.html", true),
        new("us-ascii'en'hello%20world.txt", "hello world.txt", true),
        new("utf-8''plain.txt", "plain.txt", true),
        new("''foo.html", "", false),
        new("ISO-8859-1''foo.html", "", false),
        new("UTF-8'missing-second-quote", "", false),
        new("UTF-8''bad%2", "", false),
        new("UTF-8''bad%zz", "", false)
    ]);
    foreach (var (_, tc) in range(tests)) {
        var (got, ok) = mediatype.DecodeExtValue(tc.@in);
        if (got != tc.want || ok != tc.wantOK) {
            t.Errorf("DecodeExtValue(%q) = (%q, %v), want (%q, %v)", tc.@in, got, ok, tc.want, tc.wantOK);
        }
    }
}

internal partial struct TestParseParams_tests /*dyn*/ {
    internal @string @in;
    internal @string wantName;
    internal bool wantNameSet;
    internal @string wantFile;
    internal bool wantFileSet;
    internal error wantErr;
}

public static void TestParseParams(ж<testing.T> t) {
    var tests = slice<TestParseParams_tests>([
        new(
            @in: @"; name=""foo""; filename=""bar.txt""",
            wantName: "foo",
            wantNameSet: true,
            wantFile: "bar.txt",
            wantFileSet: true
        ),
        new(
            @in: @"; name=""foo""; filename=""fallback.txt""; filename*=UTF-8''bar-%c3%a4.txt",
            wantName: "foo",
            wantNameSet: true,
            wantFile: "bar-ä.txt",
            wantFileSet: true
        ),
        new(
            @in: @"; filename*=UTF-8''bar-%c3%a4.txt; filename=""fallback.txt""",
            wantFile: "bar-ä.txt",
            wantFileSet: true
        ),
        new(
            @in: @"; filename=""fallback.txt""; filename*=ISO-8859-1''bar.txt",
            wantFile: "fallback.txt",
            wantFileSet: true
        ),
        new(
            @in: @"; filename*=UTF-8''a%20b.txt; filename*=UTF-8''a%20b.txt",
            wantFile: "a b.txt",
            wantFileSet: true
        ),
        new(
            @in: @"; filename*=UTF-8''a.txt; filename*=UTF-8''b.txt",
            wantErr: mediatype.ErrInvalidMediaParameter
        ),
        new(
            @in: @"; name=""a""; name=""b""",
            wantErr: mediatype.ErrInvalidMediaParameter
        ),
        new(
            @in: @"; name=""a""; name=""a""; name*=UTF-8''ignored",
            wantName: "a",
            wantNameSet: true
        ),
        new(
            @in: @"; filename=""foo.txt""; bogus",
            wantErr: mediatype.ErrInvalidMediaParameter
        )
    ]);

    foreach (var (_, tc) in range(tests)) {
        var @params = slice<mediatype.Param>([
            new(Name: "name"),
            new(Name: "filename", AllowExt: true)
        ]);
        var err = mediatype.ParseParams(tc.@in, @params);
        if (!AreEqual(err, tc.wantErr)) {
            t.Errorf("ParseParams(%q) err = %v, want %v", tc.@in, err, tc.wantErr);
            continue;
        }
        if (tc.wantErr != nil) {
            continue;
        }
        if (@params[0].Value != tc.wantName || @params[0].IsSet != tc.wantNameSet) {
            t.Errorf("ParseParams(%q) name = (%q, %v), want (%q, %v)",
                tc.@in, @params[0].Value, @params[0].IsSet, tc.wantName, tc.wantNameSet);
        }
        if (@params[1].Value != tc.wantFile || @params[1].IsSet != tc.wantFileSet) {
            t.Errorf("ParseParams(%q) filename = (%q, %v), want (%q, %v)",
                tc.@in, @params[1].Value, @params[1].IsSet, tc.wantFile, tc.wantFileSet);
        }
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object skippingTestInRaceAsanˢ = (@string)"skipping test in race, asan, and msan modes"u8;

public static void TestAllocs(ж<testing.T> t) {
    if (race.Enabled || asan.Enabled || msan.Enabled) {
        t.Skip(skippingTestInRaceAsanˢ);
    }
    testenv.SkipIfOptimizationOff(new mediatype_test_package.testing_TжTB(t));
    var inputs = slice<@string>([
        @"text/event-stream; charset=utf-8",
        @"multipart/form-data; boundary=""abc123""",
        @"form-data; name=""field""; filename=""file.txt"""
    ]);
    foreach (var (_, @in) in range(inputs)) {
        var allocs = testing.AllocsPerRun(100, [GoFunc("TestAllocs.func1")] () => {
            var (_, @params, err) = mediatype.Parse(@in);
            if (err != nil) {
                t.Fatal(err);
            }
            var paramset = slice<mediatype.Param>([
                new(Name: "name"),
                new(Name: "filename", AllowExt: true)
            ]);
            var errΔ1 = mediatype.ParseParams(@params, paramset); if (errΔ1 != nil) {
                t.Fatal(errΔ1);
            }
        });
        if (allocs != 0D) {
            t.Errorf("Parse+ParseParams(%q) allocs = %v, want 0", @in, allocs);
        }
    }
}

} // end mediatype_test_package

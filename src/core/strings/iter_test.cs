// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using static strings_package;
using testing = testing_package;
using iter = iter_package;
using static go.strings_internal_test_package;

partial class strings_test_package {

public static void BenchmarkSplitSeqEmptySeparator(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    foreach (var _ᴛ1 in range(b.N)) {
        // for range SplitSeq(benchInputHard, "")
        var seqᴛ1 = SplitSeq(benchInputHard, ""u8);
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("BenchmarkSplitSeqEmptySeparator-range1")] (@string _) => {
            rangeᴛ1.Enter();
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    }
}

public static void BenchmarkSplitSeqSingleByteSeparator(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    foreach (var _ᴛ1 in range(b.N)) {
        // for range SplitSeq(benchInputHard, "/")
        var seqᴛ1 = SplitSeq(benchInputHard, "/");
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("BenchmarkSplitSeqSingleByteSeparator-range1")] (@string _) => {
            rangeᴛ1.Enter();
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    }
}

public static void BenchmarkSplitSeqMultiByteSeparator(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    foreach (var _ᴛ1 in range(b.N)) {
        // for range SplitSeq(benchInputHard, "hello")
        var seqᴛ1 = SplitSeq(benchInputHard, helloˢ);
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("BenchmarkSplitSeqMultiByteSeparator-range1")] (@string _) => {
            rangeᴛ1.Enter();
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    }
}

public static void BenchmarkSplitAfterSeqEmptySeparator(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    foreach (var _ᴛ1 in range(b.N)) {
        // for range SplitAfterSeq(benchInputHard, "")
        var seqᴛ1 = SplitAfterSeq(benchInputHard, ""u8);
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("BenchmarkSplitAfterSeqEmptySeparator-range1")] (@string _) => {
            rangeᴛ1.Enter();
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    }
}

public static void BenchmarkSplitAfterSeqSingleByteSeparator(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    foreach (var _ᴛ1 in range(b.N)) {
        // for range SplitAfterSeq(benchInputHard, "/")
        var seqᴛ1 = SplitAfterSeq(benchInputHard, "/");
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("BenchmarkSplitAfterSeqSingleByteSeparator-range1")] (@string _) => {
            rangeᴛ1.Enter();
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    }
}

public static void BenchmarkSplitAfterSeqMultiByteSeparator(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    foreach (var _ᴛ1 in range(b.N)) {
        // for range SplitAfterSeq(benchInputHard, "hello")
        var seqᴛ1 = SplitAfterSeq(benchInputHard, helloˢ);
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("BenchmarkSplitAfterSeqMultiByteSeparator-range1")] (@string _) => {
            rangeᴛ1.Enter();
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    }
}

internal static @string findKvBySplit(@string s, @string k) {
    foreach (var (_, kv) in range(Split(s, ","))) {
        if (HasPrefix(kv, k)) {
            return kv;
        }
    }
    return ""u8;
}

internal static @string findKvBySplitSeq(@string s, @string k) {
    @string retᴛ1 = default;
    // for kv := range SplitSeq(s, ",")
    var seqᴛ1 = SplitSeq(s, ",");
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([GoFunc("findKvBySplitSeq-range1")] (@string kv) => {
        rangeᴛ1.Enter();
        if (HasPrefix(kv, k)) {
            retᴛ1 = kv;
            nextᴛ1 = -1;
            return rangeᴛ1.Break();
        }
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (nextᴛ1 == -1) {
        return retᴛ1;
    }
    return ""u8;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string k1V1K2V2K3V3K4V4ˢ => ref k1V1K2V2K3V3K4V4ˢᵇ;
private static readonly @string k1V1K2V2K3V3K4V4ˢᵇ = "k1=v1,k2=v2,k3=v3,k4=v4"u8;

internal partial struct BenchmarkSplitAndSplitSeq_testCases /*dyn*/ {
    internal @string name;
    internal @string input;
}

public static void BenchmarkSplitAndSplitSeq(ж<testing.B> b) {
    @string testSplitString = k1V1K2V2K3V3K4V4ˢ;
    var testCases = slice<BenchmarkSplitAndSplitSeq_testCases>([
        new(
            name: "Key found",
            input: "k3"
        ),
        new(
            name: "Key not found",
            input: "k100"
        )
    ]);

    foreach (var (_, vᴛ1) in range(testCases)) {
        ref var testCase = ref heap(new BenchmarkSplitAndSplitSeq_testCases(), out var ᏑtestCase);
        testCase = vᴛ1;

        var testCaseʗ1 = testCase;
        b.Run("bySplit "u8 + testCase.name, [GoFunc("BenchmarkSplitAndSplitSeq.func1")] (ж<testing.B> bΔ1) => {
            bΔ1.ResetTimer();
            bΔ1.ReportAllocs();
            while (bΔ1.Loop()) {
                findKvBySplit(testSplitString, testCaseʗ1.input);
            }
        });

        var testCaseʗ2 = testCase;
        b.Run("bySplitSeq "u8 + testCase.name, [GoFunc("BenchmarkSplitAndSplitSeq.func2")] (ж<testing.B> bΔ2) => {
            bΔ2.ResetTimer();
            bΔ2.ReportAllocs();
            while (bΔ2.Loop()) {
                findKvBySplitSeq(testSplitString, testCaseʗ2.input);
            }
        });
    }
}

} // end strings_test_package

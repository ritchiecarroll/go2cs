// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.log.slog.@internal;

using context = context_package;
using flag = flag_package;
using race = go.@internal.race_package;
using io = io_package;
using slog = go.log.slog_package;
using @internal = go.log.slog.internal_package;
using testing = testing_package;
using go.@internal;
using go.log;
using go.log.slog;
using static go.log.slog.@internal.benchmarks_package;
using time = time_package;

partial class benchmarks_internal_test_package {

[GoInit] internal static void init() {
    flag.BoolVar(@internal.ᏑIgnorePC, "nopc", false, "do not invoke runtime.Callers");
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object skippingBenchmarkInRaceˢ = (@string)"skipping benchmark in race mode"u8;
internal static ref readonly @string stringˢ => ref stringˢᵇ;
private static readonly @string stringˢᵇ = "string"u8;
internal static ref readonly @string statusˢ => ref statusˢᵇ;
private static readonly @string statusˢᵇ = "status"u8;
internal static ref readonly @string durationˢ => ref durationˢᵇ;
private static readonly @string durationˢᵇ = "duration"u8;
internal static ref readonly @string timeˢ2 => ref timeˢ2ᵇ;
private static readonly @string timeˢ2ᵇ = "time"u8;
internal static ref readonly @string errorˢ => ref errorˢᵇ;
private static readonly @string errorˢᵇ = "error"u8;
internal static ref readonly @string eventˢ => ref eventˢᵇ;
private static readonly @string eventˢᵇ = "event"u8;

internal partial struct BenchmarkAttrs_type /*dyn*/ {
    internal @string name;
    internal slog.Handler h;
    internal bool skipRace;
}

internal partial struct BenchmarkAttrs_typeᴛ1 /*dyn*/ {
    internal @string name;
    internal Action f;
}

// We pass Attrs inline because it affects allocations: building
// up a list outside of the benchmarked code and passing it in with "..."
// reduces measured allocations.
public static void BenchmarkAttrs(ж<testing.B> b) {
    var ctx = context.Background();
    foreach (var (_, vᴛ1) in range(slice<BenchmarkAttrs_type>([
        new("disabled", new benchmarks_internal_test_package.benchmarks_disabledHandlerᴠHandler(new disabledHandler()), false),
        new("async discard", new benchmarks_internal_test_package.benchmarks_asyncHandlerжHandler(newAsyncHandler()), true),
        new("fastText discard", newFastTextHandler(io.Discard), false),
        new("Text discard", new slog.TextHandlerжHandler(slog.NewTextHandler(io.Discard, nil)), false),
        new("JSON discard", new slog.JSONHandlerжHandler(slog.NewJSONHandler(io.Discard, nil)), false)
    ]))) {
        ref var handler = ref heap(new BenchmarkAttrs_type(), out var Ꮡhandler);
        handler = vᴛ1;

        var logger = slog.New(handler.h);
        var ctxʗ1 = ctx;
        var handlerʗ1 = handler;
        var loggerʗ1 = logger;
        b.Run(handler.name, [GoFunc("BenchmarkAttrs.func1")] (ж<testing.B> bΔ1) => {
            if (handlerʗ1.skipRace && race.Enabled) {
                bΔ1.Skip(skippingBenchmarkInRaceˢ);
            }
                    var loggerʗ2 = loggerʗ1;

                    var ctxʗ2 = ctxʗ1;
                    var loggerʗ3 = loggerʗ1;

                    var loggerʗ4 = loggerʗ1;

                    var loggerʗ5 = loggerʗ1;
            foreach (var (_, vᴛ2) in range(new BenchmarkAttrs_typeᴛ1[]{
                new(
                    // The number should match nAttrsInline in slog/record.go.
                    // This should exercise the code path where no allocations
                    // happen in Record or Attr. If there are allocations, they
                    // should only be from Duration.String and Time.String.
                    "5 args",
                    [GoFunc("BenchmarkAttrs.func1.1")] () => {
                        var evalᴛ1 = slog.String(stringˢ, testString);
                        var evalᴛ2 = slog.Int(statusˢ, testInt);
                        var evalᴛ3 = slog.Duration(durationˢ, testDuration);
                        var evalᴛ4 = slog.Time(timeˢ2, testTime);
                        var evalᴛ5 = slog.Any(errorˢ, testError);
                        loggerʗ2.LogAttrs(default, slog.LevelInfo, testMessage,
                            evalᴛ1,
                            evalᴛ2,
                            evalᴛ3,
                            evalᴛ4,
                            evalᴛ5);
                    }
                ),
                new(
                    "5 args ctx",
                    [GoFunc("BenchmarkAttrs.func1.2")] () => {
                        var evalᴛ6 = slog.String(stringˢ, testString);
                        var evalᴛ7 = slog.Int(statusˢ, testInt);
                        var evalᴛ8 = slog.Duration(durationˢ, testDuration);
                        var evalᴛ9 = slog.Time(timeˢ2, testTime);
                        var evalᴛ10 = slog.Any(errorˢ, testError);
                        loggerʗ3.LogAttrs(ctxʗ2, slog.LevelInfo, testMessage,
                            evalᴛ6,
                            evalᴛ7,
                            evalᴛ8,
                            evalᴛ9,
                            evalᴛ10);
                    }
                ),
                new(
                    "10 args",
                    [GoFunc("BenchmarkAttrs.func1.3")] () => {
                        var evalᴛ11 = slog.String(stringˢ, testString);
                        var evalᴛ12 = slog.Int(statusˢ, testInt);
                        var evalᴛ13 = slog.Duration(durationˢ, testDuration);
                        var evalᴛ14 = slog.Time(timeˢ2, testTime);
                        var evalᴛ15 = slog.Any(eventˢ, testEvent);
                        var evalᴛ16 = slog.String(stringˢ, testString);
                        var evalᴛ17 = slog.Int(statusˢ, testInt);
                        var evalᴛ18 = slog.Duration(durationˢ, testDuration);
                        var evalᴛ19 = slog.Time(timeˢ2, testTime);
                        var evalᴛ20 = slog.Any(eventˢ, testEvent);
                        loggerʗ4.LogAttrs(default, slog.LevelInfo, testMessage,
                            evalᴛ11,
                            evalᴛ12,
                            evalᴛ13,
                            evalᴛ14,
                            evalᴛ15,
                            evalᴛ16,
                            evalᴛ17,
                            evalᴛ18,
                            evalᴛ19,
                            evalᴛ20);
                    }
                ),
                new(
                    // Try an extreme value to see if the results are reasonable.
                    "40 args",
                    [GoFunc("BenchmarkAttrs.func1.4")] () => {
                        var evalᴛ21 = slog.String(stringˢ, testString);
                        var evalᴛ22 = slog.Int(statusˢ, testInt);
                        var evalᴛ23 = slog.Duration(durationˢ, testDuration);
                        var evalᴛ24 = slog.Time(timeˢ2, testTime);
                        var evalᴛ25 = slog.Any(errorˢ, testError);
                        var evalᴛ26 = slog.String(stringˢ, testString);
                        var evalᴛ27 = slog.Int(statusˢ, testInt);
                        var evalᴛ28 = slog.Duration(durationˢ, testDuration);
                        var evalᴛ29 = slog.Time(timeˢ2, testTime);
                        var evalᴛ30 = slog.Any(eventˢ, testEvent);
                        var evalᴛ31 = slog.String(stringˢ, testString);
                        var evalᴛ32 = slog.Int(statusˢ, testInt);
                        var evalᴛ33 = slog.Duration(durationˢ, testDuration);
                        var evalᴛ34 = slog.Time(timeˢ2, testTime);
                        var evalᴛ35 = slog.Any(eventˢ, testEvent);
                        var evalᴛ36 = slog.String(stringˢ, testString);
                        var evalᴛ37 = slog.Int(statusˢ, testInt);
                        var evalᴛ38 = slog.Duration(durationˢ, testDuration);
                        var evalᴛ39 = slog.Time(timeˢ2, testTime);
                        var evalᴛ40 = slog.Any(eventˢ, testEvent);
                        var evalᴛ41 = slog.String(stringˢ, testString);
                        var evalᴛ42 = slog.Int(statusˢ, testInt);
                        var evalᴛ43 = slog.Duration(durationˢ, testDuration);
                        var evalᴛ44 = slog.Time(timeˢ2, testTime);
                        var evalᴛ45 = slog.Any(eventˢ, testEvent);
                        var evalᴛ46 = slog.String(stringˢ, testString);
                        var evalᴛ47 = slog.Int(statusˢ, testInt);
                        var evalᴛ48 = slog.Duration(durationˢ, testDuration);
                        var evalᴛ49 = slog.Time(timeˢ2, testTime);
                        var evalᴛ50 = slog.Any(eventˢ, testEvent);
                        var evalᴛ51 = slog.String(stringˢ, testString);
                        var evalᴛ52 = slog.Int(statusˢ, testInt);
                        var evalᴛ53 = slog.Duration(durationˢ, testDuration);
                        var evalᴛ54 = slog.Time(timeˢ2, testTime);
                        var evalᴛ55 = slog.Any(eventˢ, testEvent);
                        var evalᴛ56 = slog.String(stringˢ, testString);
                        var evalᴛ57 = slog.Int(statusˢ, testInt);
                        var evalᴛ58 = slog.Duration(durationˢ, testDuration);
                        var evalᴛ59 = slog.Time(timeˢ2, testTime);
                        var evalᴛ60 = slog.Any(eventˢ, testEvent);
                        loggerʗ5.LogAttrs(default, slog.LevelInfo, testMessage,
                            evalᴛ21,
                            evalᴛ22,
                            evalᴛ23,
                            evalᴛ24,
                            evalᴛ25,
                            evalᴛ26,
                            evalᴛ27,
                            evalᴛ28,
                            evalᴛ29,
                            evalᴛ30,
                            evalᴛ31,
                            evalᴛ32,
                            evalᴛ33,
                            evalᴛ34,
                            evalᴛ35,
                            evalᴛ36,
                            evalᴛ37,
                            evalᴛ38,
                            evalᴛ39,
                            evalᴛ40,
                            evalᴛ41,
                            evalᴛ42,
                            evalᴛ43,
                            evalᴛ44,
                            evalᴛ45,
                            evalᴛ46,
                            evalᴛ47,
                            evalᴛ48,
                            evalᴛ49,
                            evalᴛ50,
                            evalᴛ51,
                            evalᴛ52,
                            evalᴛ53,
                            evalᴛ54,
                            evalᴛ55,
                            evalᴛ56,
                            evalᴛ57,
                            evalᴛ58,
                            evalᴛ59,
                            evalᴛ60);
                    }
                )
            }.slice())) {
                ref var call = ref heap(new BenchmarkAttrs_typeᴛ1(), out var Ꮡcall);
                call = vᴛ2;

                var callʗ1 = call;
                bΔ1.Run(call.name, [GoFunc("BenchmarkAttrs.func1.5")] (ж<testing.B> bΔ2) => {
                    bΔ2.ReportAllocs();
                    var callʗ2 = callʗ1;
                    bΔ2.RunParallel([GoFunc("BenchmarkAttrs.func1.5.1")] (ж<testing.PB> pb) => {
                        while (pb.Next()) {
                            callʗ2.f();
                        }
                    });
                });
            }
        });
    }
}

} // end benchmarks_internal_test_package

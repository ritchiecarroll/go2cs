// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go;

using fmt = fmt_package;
using Δregexp = regexp_package;
using slices = slices_package;
using System.Runtime.CompilerServices;
using iter = iter_package;

partial class main_package {

public delegate void Seq<T>(Func<T, bool> yield);
public delegate void Seq2<T1, T2>(Func<T1, T2, bool> yield);

public static Seq2<nint, T> OfSliceIndex<T, S>(S s)
    where S : /* ~[]T */ ISlice<T>, ISupportMake<S>, ISliceWrap<S, T>, new()
{
    return [GoFunc("OfSliceIndex[...].func1")] (Func<nint, T, bool> yield) => {
        foreach (var (i, v) in range(s)) {
            if (!yield(i, v)) {
                return;
            }
        }
        return;
    };
}

public static Seq2<nint, T> BadOfSliceIndex<T, S>(S s)
    where S : /* ~[]T */ ISlice<T>, ISupportMake<S>, ISliceWrap<S, T>, new()
{
    return [GoFunc("BadOfSliceIndex[...].func1")] (Func<nint, T, bool> yield) => {
        foreach (var (i, v) in range(s)) {
            yield(i, v);
        }
        return;
    };
}

public static Seq2<nint, T> VeryBadOfSliceIndex<T, S>(S s)
    where S : /* ~[]T */ ISlice<T>, ISupportMake<S>, ISliceWrap<S, T>, new()
{
    return [GoFunc("VeryBadOfSliceIndex[...].func1")] (Func<nint, T, bool> yield) => {
        foreach (var (i, vᴛ1) in range(s)) {
            var v = vᴛ1.ΔCopy();

            var vʗ1 = v;
            func([GoFunc("VeryBadOfSliceIndex[...].func1.1")] () => {
                GoFrame ᒐ = default;
                try {
                    defer([GoFunc("VeryBadOfSliceIndex[...].func1.1.1")] () => {
                        recover();
                    }, ref ᒐ);
                    yield(i, vʗ1);
                }
                catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
                finally { ᒐ.Run(); }
            })();
        }
        return;
    };
}

public static Seq2<nint, T> SwallowPanicOfSliceIndex<T, S>(S s)
    where S : /* ~[]T */ ISlice<T>, ISupportMake<S>, ISliceWrap<S, T>, new()
{
    return [GoFunc("SwallowPanicOfSliceIndex[...].func1")] (Func<nint, T, bool> yield) => {
        foreach (var (i, vᴛ1) in range(s)) {
            var v = vᴛ1.ΔCopy();

            var done = false;
            var vʗ1 = v;
            func([GoFunc("SwallowPanicOfSliceIndex[...].func1.1")] () => {
                GoFrame ᒐ = default;
                try {
                    defer([GoFunc("SwallowPanicOfSliceIndex[...].func1.1.1")] () => {
                        var r = recover(); if (r != nil) {
                            done = true;
                        }
                    }, ref ᒐ);
                    done = !yield(i, vʗ1);
                }
                catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
                finally { ᒐ.Run(); }
            })();
            if (done) {
                return;
            }
        }
        return;
    };
}

public static Seq2<nint, T> PanickyOfSliceIndex<T, S>(S s)
    where S : /* ~[]T */ ISlice<T>, ISupportMake<S>, ISliceWrap<S, T>, new()
{
    return [GoFunc("PanickyOfSliceIndex[...].func1")] (Func<nint, T, bool> yield) => {
        foreach (var (i, v) in range(s)) {
            if (!yield(i, v)) {
                throw panic(fmt.Errorf("Panicky iterator panicking"u8));
            }
        }
        return;
    };
}

public static Seq2<nint, T> CooperativeBadOfSliceIndex<T, S>(S s, channel<any> proceed)
    where S : /* ~[]T */ ISlice<T>, ISupportMake<S>, ISliceWrap<S, T>, new()
{
    var proceedʗ1 = proceed;
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("CooperativeBadOfSliceIndex[...].func1")] (Func<nint, T, bool> yield) => {
        foreach (var (i, v) in range(s)) {
            if (!yield(i, v)) {
                var proceedʗ2 = proceedʗ1;
                goǃ([GoFunc("CooperativeBadOfSliceIndex[...].func1.1")] () => {
                    GoFrame ᒐ = default;
                    try {
                        ᐸꟷ(proceedʗ2);
                        var proceedʗ3 = proceedʗ2;
                        defer([GoFunc("CooperativeBadOfSliceIndex[...].func1.1.1")] () => {
                            proceedʗ3.ᐸꟷ(recover());
                        }, ref ᒐ);
                        yield(0, s[0]);
                    }
                    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
                    finally { ᒐ.Run(); }
                });
                return;
            }
        }
        return;
    };
}

partial struct TrickyIterator {
    internal Func<nint, nint, bool> yield;
}

internal static Seq2<nint, nint> iterEcho⁔(/*this*/ ж<TrickyIterator> Ꮡti, slice<nint> s) {
    var sʗ1 = s;
    return [GoFunc("(*TrickyIterator).iterEcho.func1")] (Func<nint, nint, bool> yield) => {
        foreach (var (i, v) in range(sʗ1)) {
            if (!yield(i, v)) {
                Ꮡti.Value.yield = yield;
                return;
            }
            if (Ꮡti.Value.yield != nil && !Ꮡti.Value.yield(i, v)) {
                return;
            }
        }
        Ꮡti.Value.yield = yield;
        return;
    };
}

internal static Seq2<nint, nint> iterAll⁔(/*this*/ ж<TrickyIterator> Ꮡti, slice<nint> s) {
    var sʗ1 = s;
    return [GoFunc("(*TrickyIterator).iterAll.func1")] (Func<nint, nint, bool> yield) => {
        Ꮡti.Value.yield = yield;
        foreach (var (i, v) in range(sʗ1)) {
            if (!yield(i, v)) {
                return;
            }
        }
        return;
    };
}

internal static Seq2<nint, nint> iterOne⁔(/*this*/ ж<TrickyIterator> Ꮡti, slice<nint> s) {
    var sʗ1 = s;
    return [GoFunc("(*TrickyIterator).iterOne.func1")] (Func<nint, nint, bool> yield) => {
        Ꮡti.Value.yield = yield;
        if (len(sʗ1) > 0) {
            yield(0, sʗ1[0]);
        }
        return;
    };
}

internal static Seq2<nint, nint> iterZero⁔(/*this*/ ж<TrickyIterator> Ꮡti, slice<nint> s) {
    return [GoFunc("(*TrickyIterator).iterZero.func1")] (Func<nint, nint, bool> yield) => {
        Ꮡti.Value.yield = yield;
        return;
    };
}

internal static void fail⁔(/*this*/ ref TrickyIterator ti) {
    if (ti.yield != nil) {
        ti.yield(1, 1);
    }
}

public static UntypedInt DONE => 0;
public static UntypedInt READY => 1;
public static UntypedInt PANIC => 2;
public static UntypedInt EXHAUSTED => 3;

public static UntypedInt MISSING_PANIC => 4;

public static Seq2<U, V> Check2<U, V>(Seq2<U, V> forall) {
    return [GoFunc("Check2[...].func1")] (Func<U, V, bool> body) => {
        nint state = READY;
        forall([GoFunc("Check2[...].func1.1")] (U u, V v) => {
            u = u.ΔCopy();
            v = v.ΔCopy();
            nint tmp = state;
            state = PANIC;
            if (tmp != READY) {
                throw panic(fail[tmp]);
            }
            var ret = body(u, v);
            if (ret) {
                state = READY;
            } else {
                state = DONE;
            }
            return ret;
        });
        if (state == PANIC) {
            throw panic(fail[MISSING_PANIC]);
        }
        state = EXHAUSTED;
    };
}

public static Seq<U> Check<U>(Seq<U> forall) {
    return [GoFunc("Check[...].func1")] (Func<U, bool> body) => {
        nint state = READY;
        forall([GoFunc("Check[...].func1.1")] (U u) => {
            u = u.ΔCopy();
            nint tmp = state;
            state = PANIC;
            if (tmp != READY) {
                throw panic(fail[tmp]);
            }
            var ret = body(u);
            if (ret) {
                state = READY;
            } else {
                state = DONE;
            }
            return ret;
        });
        if (state == PANIC) {
            throw panic(fail[MISSING_PANIC]);
        }
        state = EXHAUSTED;
    };
}

internal static bool matchError(any r, @string x) {
    if (r == nil) {
        return false;
    }
    if (x == ""u8) {
        return true;
    }
    {
        var (p, ok) = r._<errorString>(ᐧ); if (ok) {
            return p.Error() == x;
        }
    }
    {
        var (p, ok) = r._<error>(ᐧ); if (ok) {
            var (e, err) = Δregexp.Compile(x);
            if (err != nil) {
                throw panic(fmt.Errorf("Bad regexp '%s' passed to matchError"u8, x));
            }
            return e.MatchString(p.Error());
        }
    }
    return false;
}

internal static void matchErrorHelper(ж<T> Ꮡt, any r, @string x) {
    ref var t = ref Ꮡt.DerefOrNull();

    if (matchError(r, x)) {
        t.Logf("Saw expected panic '%v'", r);
    } else {
        t.Errorf("Saw wrong panic '%v', expected '%s'", r, x);
    }
}

partial struct errorString /*@string*/;

internal static @string Error(this errorString e) {
    return (@string)e;
}

public static readonly @string RERR_DONE = "runtime error: range function continued iteration after function for loop body returned false"u8;
public static readonly @string RERR_PANIC = "runtime error: range function continued iteration after loop body panic"u8;
public static readonly @string RERR_EXHAUSTED = "runtime error: range function continued iteration after whole loop exit"u8;
public static readonly @string RERR_MISSING = "runtime error: range function recovered a loop body panic and did not resume panicking"u8;
public static readonly @string CERR_PFX = "checked rangefunc error: "u8;
public static readonly @string CERR_DONE = "checked rangefunc error: loop iteration after body done";
public static readonly @string CERR_PANIC = "checked rangefunc error: loop iteration after panic";
public static readonly @string CERR_EXHAUSTED = "checked rangefunc error: loop iteration after iterator exit";
public static readonly @string CERR_MISSING = "checked rangefunc error: loop iterator swallowed panic";

[GoLazy] partial class lazyᴛfail { internal static slice<error> fail = [((errorString)CERR_DONE), ((errorString)(CERR_PFX + "loop iterator, unexpected error")), ((errorString)CERR_PANIC), ((errorString)CERR_EXHAUSTED), ((errorString)CERR_MISSING)
]; }

public static void TestNoVars(ж<T> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    nint i = 0;
    nint k = 0;
    // for range Check2(OfSliceIndex([]int{…}))
    var seqᴛ1 = Check2<nint, nint>(OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10])));
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("TestNoVars-range1")] (nint _Δp0, nint _Δp1) => {
        rangeᴛ1.Enter();
        i++;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    // for j := range Check2(OfSliceIndex([]int{…}))
    var seqᴛ2 = Check2<nint, nint>(OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10])));
    var rangeᴛ2 = new golib.RangeFuncState();
    seqᴛ2([GoFunc("TestNoVars-range2")] (nint j, nint _) => {
        rangeᴛ2.Enter();
        k += j;
        return rangeᴛ2.Continue();
    });
    rangeᴛ2.Exit();
    if (i != 10) {
        t.Errorf("Expected 10, got %d", i);
    }
    if (k != 45) {
        t.Errorf("Expected 45, got %d", k);
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object wantedToSeeAFailureˢ = (@string)"Wanted to see a failure"u8;

public static void TestCheck(ж<T> t) {
    GoFrame ᒐ = default;
    try {
        nint i = 0;
        defer([GoFunc("TestCheck.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, CERR_DONE)) {
                    t.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    t.Value.Errorf("Saw wrong panic '%v'", r);
                }
            } else {
                t.Value.Error(wantedToSeeAFailureˢ);
            }
        }, ref ᒐ);
        // for _, x := range Check2(BadOfSliceIndex([]int{…}))
        var seqᴛ1 = Check2<nint, nint>(BadOfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10])));
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("TestCheck-range1")] (nint _, nint x) => {
            rangeᴛ1.Enter();
            i += x;
            if (i > 4 * 9) {
                return rangeᴛ1.Break();
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestCooperativeBadOfSliceIndex(ж<T> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    nint i = 0;
    var proceed = new channel<any>(0);
    // for _, x := range CooperativeBadOfSliceIndex([]int{…}, proceed)
    var seqᴛ1 = CooperativeBadOfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]), proceed);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("TestCooperativeBadOfSliceIndex-range1")] (nint _, nint x) => {
        rangeᴛ1.Enter();
        i += x;
        if (i >= 36) {
            return rangeᴛ1.Break();
        }
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    proceed.ᐸꟷ(true);
    var r = ᐸꟷ(proceed); if (r != nil) {
        if (matchError(r, RERR_EXHAUSTED)) {
            t.Logf("Saw expected panic '%v'", r);
        } else {
            t.Errorf("Saw wrong panic '%v'", r);
        }
    } else {
        t.Error(wantedToSeeAFailureˢ);
    }
    if (i != 36) {
        t.Errorf("Expected i == 36, saw %d instead", i);
    } else {
        t.Logf("i = %d", i);
    }
}

public static void TestCooperativeBadOfSliceIndexCheck(ж<T> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    nint i = 0;
    var proceed = new channel<any>(0);
    // for _, x := range Check2(CooperativeBadOfSliceIndex([]int{…}, proceed))
    var seqᴛ1 = Check2<nint, nint>(CooperativeBadOfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]), proceed));
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("TestCooperativeBadOfSliceIndexCheck-range1")] (nint _, nint x) => {
        rangeᴛ1.Enter();
        i += x;
        if (i >= 36) {
            return rangeᴛ1.Break();
        }
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    proceed.ᐸꟷ(true);
    var r = ᐸꟷ(proceed); if (r != nil) {
        if (matchError(r, CERR_EXHAUSTED)) {
            t.Logf("Saw expected panic '%v'", r);
        } else {
            t.Errorf("Saw wrong panic '%v'", r);
        }
    } else {
        t.Error(wantedToSeeAFailureˢ);
    }
    if (i != 36) {
        t.Errorf("Expected i == 36, saw %d instead", i);
    } else {
        t.Logf("i = %d", i);
    }
}

public static void TestTrickyIterAll(ж<T> Ꮡt) {
    GoFrame ᒐ = default;
    try {
        ref var t = ref Ꮡt.DerefOrNull();

        ref var trickItAll = ref heap<TrickyIterator>(new TrickyIterator(), out var ᏑtrickItAll);
        nint i = 0;
        // for _, x := range trickItAll.iterAll([]int{…})
        var seqᴛ1 = ᏑtrickItAll.iterAll([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]);
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("TestTrickyIterAll-range1")] (nint _, nint x) => {
            rangeᴛ1.Enter();
            i += x;
            if (i >= 36) {
                return rangeᴛ1.Break();
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();

        if (i != 36) {
            t.Errorf("Expected i == 36, saw %d instead", i);
        } else {
            t.Logf("i = %d", i);
        }

        defer([GoFunc("TestTrickyIterAll.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, RERR_EXHAUSTED)) {
                    Ꮡt.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    Ꮡt.Value.Errorf("Saw wrong panic '%v'", r);
                }
            } else {
                Ꮡt.Value.Error(wantedToSeeAFailureˢ);
            }
        }, ref ᒐ);

        trickItAll.fail();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestTrickyIterOne(ж<T> Ꮡt) {
    GoFrame ᒐ = default;
    try {
        ref var t = ref Ꮡt.DerefOrNull();

        ref var trickItOne = ref heap<TrickyIterator>(new TrickyIterator(), out var ᏑtrickItOne);
        nint i = 0;
        // for _, x := range trickItOne.iterOne([]int{…})
        var seqᴛ1 = ᏑtrickItOne.iterOne([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]);
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("TestTrickyIterOne-range1")] (nint _, nint x) => {
            rangeᴛ1.Enter();
            i += x;
            if (i >= 36) {
                return rangeᴛ1.Break();
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();

        t.Logf("i = %d", i);

        defer([GoFunc("TestTrickyIterOne.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, RERR_EXHAUSTED)) {
                    Ꮡt.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    Ꮡt.Value.Errorf("Saw wrong panic '%v'", r);
                }
            } else {
                Ꮡt.Value.Error(wantedToSeeAFailureˢ);
            }
        }, ref ᒐ);

        trickItOne.fail();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestTrickyIterZero(ж<T> Ꮡt) {
    GoFrame ᒐ = default;
    try {
        ref var t = ref Ꮡt.DerefOrNull();

        ref var trickItZero = ref heap<TrickyIterator>(new TrickyIterator(), out var ᏑtrickItZero);
        nint i = 0;
        // for _, x := range trickItZero.iterZero([]int{…})
        var seqᴛ1 = ᏑtrickItZero.iterZero([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]);
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("TestTrickyIterZero-range1")] (nint _, nint x) => {
            rangeᴛ1.Enter();
            i += x;
            if (i >= 36) {
                return rangeᴛ1.Break();
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();

        t.Logf("i = %d", i);

        defer([GoFunc("TestTrickyIterZero.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, RERR_EXHAUSTED)) {
                    Ꮡt.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    Ꮡt.Value.Errorf("Saw wrong panic '%v'", r);
                }
            } else {
                Ꮡt.Value.Error(wantedToSeeAFailureˢ);
            }
        }, ref ᒐ);

        trickItZero.fail();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestTrickyIterZeroCheck(ж<T> Ꮡt) {
    GoFrame ᒐ = default;
    try {
        ref var t = ref Ꮡt.DerefOrNull();

        ref var trickItZero = ref heap<TrickyIterator>(new TrickyIterator(), out var ᏑtrickItZero);
        nint i = 0;
        // for _, x := range Check2(trickItZero.iterZero([]int{…}))
        var seqᴛ1 = Check2<nint, nint>(ᏑtrickItZero.iterZero([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("TestTrickyIterZeroCheck-range1")] (nint _, nint x) => {
            rangeᴛ1.Enter();
            i += x;
            if (i >= 36) {
                return rangeᴛ1.Break();
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();

        t.Logf("i = %d", i);

        defer([GoFunc("TestTrickyIterZeroCheck.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, CERR_EXHAUSTED)) {
                    Ꮡt.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    Ꮡt.Value.Errorf("Saw wrong panic '%v'", r);
                }
            } else {
                Ꮡt.Value.Error(wantedToSeeAFailureˢ);
            }
        }, ref ᒐ);

        trickItZero.fail();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestTrickyIterEcho(ж<T> Ꮡt) {
    GoFrame ᒐ = default;
    try {
        ref var t = ref Ꮡt.DerefOrNull();

        ref var trickItAll = ref heap<TrickyIterator>(new TrickyIterator(), out var ᏑtrickItAll);
        nint i = 0;
        // for _, x := range trickItAll.iterAll([]int{…})
        var seqᴛ1 = ᏑtrickItAll.iterAll([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]);
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("TestTrickyIterEcho-range1")] (nint _, nint x) => {
            rangeᴛ1.Enter();
            Ꮡt.Value.Logf("first loop i=%d", i);
            i += x;
            if (i >= 10) {
                return rangeᴛ1.Break();
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();

        if (i != 10) {
            t.Errorf("Expected i == 10, saw %d instead", i);
        } else {
            t.Logf("i = %d", i);
        }

        defer([GoFunc("TestTrickyIterEcho.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, RERR_EXHAUSTED)) {
                    Ꮡt.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    Ꮡt.Value.Errorf("Saw wrong panic '%v'", r);
                }
            } else {
                Ꮡt.Value.Error(wantedToSeeAFailureˢ);
            }
        }, ref ᒐ);

        i = 0;
        // for _, x := range trickItAll.iterEcho([]int{…})
        var seqᴛ2 = ᏑtrickItAll.iterEcho([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]);
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("TestTrickyIterEcho-range2")] (nint _, nint x) => {
            rangeᴛ2.Enter();
            Ꮡt.Value.Logf("second loop i=%d", i);
            if (x >= 5) {
                return rangeᴛ2.Break();
            }
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestTrickyIterEcho2(ж<T> Ꮡt) {
    GoFrame ᒐ = default;
    try {
        ref var t = ref Ꮡt.DerefOrNull();

        ref var trickItAll = ref heap<TrickyIterator>(new TrickyIterator(), out var ᏑtrickItAll);
        nint i = default;

        defer([GoFunc("TestTrickyIterEcho2.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, RERR_EXHAUSTED)) {
                    Ꮡt.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    Ꮡt.Value.Errorf("Saw wrong panic '%v'", r);
                }
            } else {
                Ꮡt.Value.Error(wantedToSeeAFailureˢ);
            }
        }, ref ᒐ);

        foreach (var k in range(2)) {
            i = 0;
            // for _, x := range trickItAll.iterEcho([]int{…})
            var seqᴛ1 = ᏑtrickItAll.iterEcho([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]);
            var rangeᴛ1 = new golib.RangeFuncState();
            seqᴛ1([GoFunc("TestTrickyIterEcho2-range1")] (nint _, nint x) => {
                rangeᴛ1.Enter();
                Ꮡt.Value.Logf("k,x,i=%d,%d,%d", k, x, i);
                i += x;
                if (i >= 10) {
                    return rangeᴛ1.Break();
                }
                return rangeᴛ1.Continue();
            });
            rangeᴛ1.Exit();
            t.Logf("i = %d", i);

            if (i != 10) {
                t.Errorf("Expected i == 10, saw %d instead", i);
            }
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestBreak1(ж<T> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    ref var result = ref heap<slice<nint>>(out var Ꮡresult);
    slice<nint> expect = slice<nint>([1, 2, -1, 1, 2, -2, 1, 2, -3]);
    // for _, x := range OfSliceIndex([]int{…})
    var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([-1, -2, -3, -4]));
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("TestBreak1-range1")] (nint _, nint x) => {
        rangeᴛ1.Enter();
        if (x == -4) {
            return rangeᴛ1.Break();
        }
        // for _, y := range OfSliceIndex([]int{…})
        var seqᴛ2 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("TestBreak1-range2")] (nint _, nint y) => {
            rangeᴛ2.Enter();
            if (y == 3) {
                return rangeᴛ2.Break();
            }
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
        Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (!slices.Equal<slice<nint>, nint>(expect, result)) {
        t.Errorf("Expected %v, got %v", expect, result);
    }
}

public static void TestBreak2(ж<T> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    ref var result = ref heap<slice<nint>>(out var Ꮡresult);
    slice<nint> expect = slice<nint>([1, 2, -1, 1, 2, -2, 1, 2, -3]);
    // outer: for _, x := range OfSliceIndex([]int{…})
    var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([-1, -2, -3, -4]));
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([GoFunc("TestBreak2-range1")] (nint _, nint x) => {
        rangeᴛ1.Enter();
        // for _, y := range OfSliceIndex([]int{…})
        var seqᴛ2 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("TestBreak2-range2")] (nint _, nint y) => {
            rangeᴛ2.Enter();
            if (y == 3) {
                return rangeᴛ2.Break();
            }
            if (x == -4) {
                nextᴛ1 = 2;
                return rangeᴛ2.Break();
            }

            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
        if (nextᴛ1 == 2) {
            nextᴛ1 = 0;
            return rangeᴛ1.Break();
        }
        Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (!slices.Equal<slice<nint>, nint>(expect, result)) {
        t.Errorf("Expected %v, got %v", expect, result);
    }
}

public static void TestContinue(ж<T> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    ref var result = ref heap<slice<nint>>(out var Ꮡresult);
    slice<nint> expect = slice<nint>([-1, 1, 2, -2, 1, 2, -3, 1, 2, -4]);
    // outer: for _, x := range OfSliceIndex([]int{…})
    var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([-1, -2, -3, -4]));
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([GoFunc("TestContinue-range1")] (nint _, nint x) => {
        rangeᴛ1.Enter();
        Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);
        // for _, y := range OfSliceIndex([]int{…})
        var seqᴛ2 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("TestContinue-range2")] (nint _, nint y) => {
            rangeᴛ2.Enter();
            if (y == 3) {
                nextᴛ1 = 1;
                return rangeᴛ2.Break();
            }
            if (x == -4) {
                nextᴛ1 = 2;
                return rangeᴛ2.Break();
            }

            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
        if (nextᴛ1 == 1) {
            nextᴛ1 = 0;
            return rangeᴛ1.Continue();
        }
        if (nextᴛ1 == 2) {
            nextᴛ1 = 0;
            return rangeᴛ1.Break();
        }
        Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x - 10);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (!slices.Equal<slice<nint>, nint>(expect, result)) {
        t.Errorf("Expected %v, got %v", expect, result);
    }
}

public static void TestBreak3(ж<T> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    ref var result = ref heap<slice<nint>>(out var Ꮡresult);
    slice<nint> expect = slice<nint>([100, 10, 2, 4, 200, 10, 2, 4, 20, 2, 4, 300, 10, 2, 4, 20, 2, 4, 30]);
    // X: for _, x := range OfSliceIndex([]int{…})
    var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([100, 200, 300, 400]));
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([GoFunc("TestBreak3-range1")] (nint _, nint x) => {
        rangeᴛ1.Enter();
        // Y: for _, y := range OfSliceIndex([]int{…})
        var seqᴛ2 = OfSliceIndex<nint, slice<nint>>(slice<nint>([10, 20, 30, 40]));
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("TestBreak3-range2")] (nint _, nint y) => {
            rangeᴛ2.Enter();
            if (10 * y >= x) {
                return rangeᴛ2.Break();
            }
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);
            if (y == 30) {
                nextᴛ1 = 1;
                return rangeᴛ2.Break();
            }
            // Z: for _, z := range OfSliceIndex([]int{…})
            var seqᴛ3 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
            var rangeᴛ3 = new golib.RangeFuncState();
            seqᴛ3([GoFunc("TestBreak3-range3")] (nint _, nint z) => {
                rangeᴛ3.Enter();
                if ((z & 1) == 1) {
                    return rangeᴛ3.Continue();
                }
                Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, z);
                if (z >= 4) {
                    nextᴛ1 = 3;
                    return rangeᴛ3.Break();
                }
                return rangeᴛ3.Continue();
            });
            rangeᴛ3.Exit();
            if (nextᴛ1 == 3) {
                nextᴛ1 = 0;
                return rangeᴛ2.Continue();
            }
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, -y);
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
        if (nextᴛ1 == 1) {
            nextᴛ1 = 0;
            return rangeᴛ1.Continue();
        }
        Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (!slices.Equal<slice<nint>, nint>(expect, result)) {
        t.Errorf("Expected %v, got %v", expect, result);
    }
}

public static void TestBreak1BadA(ж<T> t) {
    GoFrame ᒐ = default;
    try {
        ref var result = ref heap<slice<nint>>(out var Ꮡresult);
        slice<nint> expect = slice<nint>([1, 2, -1, 1, 2, -2, 1, 2, -3]);

        var expectʗ1 = expect;
        defer([GoFunc("TestBreak1BadA.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, RERR_DONE)) {
                    t.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    t.Value.Errorf("Saw wrong panic '%v'", r);
                }
                if (!slices.Equal<slice<nint>, nint>(expectʗ1, Ꮡresult.ValueSlot)) {
                    t.Value.Errorf("Expected %v, got %v", expectʗ1, Ꮡresult.ValueSlot);
                }
            } else {
                t.Value.Error(wantedToSeeAFailureˢ);
            }
        }, ref ᒐ);

        // for _, x := range BadOfSliceIndex([]int{…})
        var seqᴛ1 = BadOfSliceIndex<nint, slice<nint>>(slice<nint>([-1, -2, -3, -4, -5]));
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("TestBreak1BadA-range1")] (nint _, nint x) => {
            rangeᴛ1.Enter();
            if (x == -4) {
                return rangeᴛ1.Break();
            }
            // for _, y := range OfSliceIndex([]int{…})
            var seqᴛ2 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
            var rangeᴛ2 = new golib.RangeFuncState();
            seqᴛ2([GoFunc("TestBreak1BadA-range2")] (nint _, nint y) => {
                rangeᴛ2.Enter();
                if (y == 3) {
                    return rangeᴛ2.Break();
                }
                Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestBreak1BadB(ж<T> t) {
    GoFrame ᒐ = default;
    try {
        ref var result = ref heap<slice<nint>>(out var Ꮡresult);
        slice<nint> expect = slice<nint>([1, 2]);

        var expectʗ1 = expect;
        defer([GoFunc("TestBreak1BadB.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, RERR_DONE)) {
                    t.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    t.Value.Errorf("Saw wrong panic '%v'", r);
                }
                if (!slices.Equal<slice<nint>, nint>(expectʗ1, Ꮡresult.ValueSlot)) {
                    t.Value.Errorf("Expected %v, got %v", expectʗ1, Ꮡresult.ValueSlot);
                }
            } else {
                t.Value.Error(wantedToSeeAFailureˢ);
            }
        }, ref ᒐ);

        // for _, x := range OfSliceIndex([]int{…})
        var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([-1, -2, -3, -4, -5]));
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("TestBreak1BadB-range1")] (nint _, nint x) => {
            rangeᴛ1.Enter();
            if (x == -4) {
                return rangeᴛ1.Break();
            }
            // for _, y := range BadOfSliceIndex([]int{…})
            var seqᴛ2 = BadOfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
            var rangeᴛ2 = new golib.RangeFuncState();
            seqᴛ2([GoFunc("TestBreak1BadB-range2")] (nint _, nint y) => {
                rangeᴛ2.Enter();
                if (y == 3) {
                    return rangeᴛ2.Break();
                }
                Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestMultiCont0(ж<T> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    ref var result = ref heap<slice<nint>>(out var Ꮡresult);
    slice<nint> expect = slice<nint>([1000, 10, 2, 4, 2000]);

    // W: for _, w := range OfSliceIndex([]int{…})
    var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1000, 2000]));
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([GoFunc("TestMultiCont0-range1")] (nint _, nint w) => {
        rangeᴛ1.Enter();
        Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, w);
        if (w == 2000) {
            return rangeᴛ1.Break();
        }
        // for _, x := range OfSliceIndex([]int{…})
        var seqᴛ2 = OfSliceIndex<nint, slice<nint>>(slice<nint>([100, 200, 300, 400]));
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("TestMultiCont0-range2")] (nint _, nint x) => {
            rangeᴛ2.Enter();
            // for _, y := range OfSliceIndex([]int{…})
            var seqᴛ3 = OfSliceIndex<nint, slice<nint>>(slice<nint>([10, 20, 30, 40]));
            var rangeᴛ3 = new golib.RangeFuncState();
            seqᴛ3([GoFunc("TestMultiCont0-range3")] (nint _, nint y) => {
                rangeᴛ3.Enter();
                Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);
                // for _, z := range OfSliceIndex([]int{…})
                var seqᴛ4 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
                var rangeᴛ4 = new golib.RangeFuncState();
                seqᴛ4([GoFunc("TestMultiCont0-range4")] (nint _, nint z) => {
                    rangeᴛ4.Enter();
                    if ((z & 1) == 1) {
                        return rangeᴛ4.Continue();
                    }
                    Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, z);
                    if (z >= 4) {
                        nextᴛ1 = 1;
                        return rangeᴛ4.Break();
                    }
                    return rangeᴛ4.Continue();
                });
                rangeᴛ4.Exit();
                if (nextᴛ1 > 0) {
                    return rangeᴛ3.Break();
                }
                Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, -y);
                return rangeᴛ3.Continue();
            });
            rangeᴛ3.Exit();
            if (nextᴛ1 > 0) {
                return rangeᴛ2.Break();
            }
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
        if (nextᴛ1 == 1) {
            nextᴛ1 = 0;
            return rangeᴛ1.Continue();
        }
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (!slices.Equal<slice<nint>, nint>(expect, result)) {
        t.Errorf("Expected %v, got %v", expect, result);
    }
}

public static void TestMultiCont1(ж<T> Ꮡt) {
    GoFrame ᒐ = default;
    try {
        ref var t = ref Ꮡt.DerefOrNull();

        ref var result = ref heap<slice<nint>>(out var Ꮡresult);
        slice<nint> expect = slice<nint>([1000, 10, 2, 4]);
        var expectʗ1 = expect;
        defer([GoFunc("TestMultiCont1.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, RERR_DONE)) {
                    Ꮡt.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    Ꮡt.Value.Errorf("Saw wrong panic '%v'", r);
                }
                if (!slices.Equal<slice<nint>, nint>(expectʗ1, Ꮡresult.ValueSlot)) {
                    Ꮡt.Value.Errorf("Expected %v, got %v", expectʗ1, Ꮡresult.ValueSlot);
                }
            } else {
                Ꮡt.Value.Errorf("Wanted to see a failure, result was %v", Ꮡresult.ValueSlot);
            }
        }, ref ᒐ);

        // W: for _, w := range OfSliceIndex([]int{…})
        var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1000, 2000]));
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([GoFunc("TestMultiCont1-range1")] (nint _, nint w) => {
            rangeᴛ1.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, w);
            if (w == 2000) {
                return rangeᴛ1.Break();
            }
            // for _, x := range BadOfSliceIndex([]int{…})
            var seqᴛ2 = BadOfSliceIndex<nint, slice<nint>>(slice<nint>([100, 200, 300, 400]));
            var rangeᴛ2 = new golib.RangeFuncState();
            seqᴛ2([GoFunc("TestMultiCont1-range2")] (nint _, nint x) => {
                rangeᴛ2.Enter();
                // for _, y := range OfSliceIndex([]int{…})
                var seqᴛ3 = OfSliceIndex<nint, slice<nint>>(slice<nint>([10, 20, 30, 40]));
                var rangeᴛ3 = new golib.RangeFuncState();
                seqᴛ3([GoFunc("TestMultiCont1-range3")] (nint _, nint y) => {
                    rangeᴛ3.Enter();
                    Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);
                    // for _, z := range OfSliceIndex([]int{…})
                    var seqᴛ4 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
                    var rangeᴛ4 = new golib.RangeFuncState();
                    seqᴛ4([GoFunc("TestMultiCont1-range4")] (nint _, nint z) => {
                        rangeᴛ4.Enter();
                        if ((z & 1) == 1) {
                            return rangeᴛ4.Continue();
                        }
                        Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, z);
                        if (z >= 4) {
                            nextᴛ1 = 1;
                            return rangeᴛ4.Break();
                        }
                        return rangeᴛ4.Continue();
                    });
                    rangeᴛ4.Exit();
                    if (nextᴛ1 > 0) {
                        return rangeᴛ3.Break();
                    }
                    Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, -y);
                    return rangeᴛ3.Continue();
                });
                rangeᴛ3.Exit();
                if (nextᴛ1 > 0) {
                    return rangeᴛ2.Break();
                }
                Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            if (nextᴛ1 == 1) {
                nextᴛ1 = 0;
                return rangeᴛ1.Continue();
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        if (!slices.Equal<slice<nint>, nint>(expect, result)) {
            t.Errorf("Expected %v, got %v", expect, result);
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestMultiCont2(ж<T> Ꮡt) {
    GoFrame ᒐ = default;
    try {
        ref var t = ref Ꮡt.DerefOrNull();

        ref var result = ref heap<slice<nint>>(out var Ꮡresult);
        slice<nint> expect = slice<nint>([1000, 10, 2, 4]);
        var expectʗ1 = expect;
        defer([GoFunc("TestMultiCont2.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, RERR_DONE)) {
                    Ꮡt.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    Ꮡt.Value.Errorf("Saw wrong panic '%v'", r);
                }
                if (!slices.Equal<slice<nint>, nint>(expectʗ1, Ꮡresult.ValueSlot)) {
                    Ꮡt.Value.Errorf("Expected %v, got %v", expectʗ1, Ꮡresult.ValueSlot);
                }
            } else {
                Ꮡt.Value.Errorf("Wanted to see a failure, result was %v", Ꮡresult.ValueSlot);
            }
        }, ref ᒐ);

        // W: for _, w := range OfSliceIndex([]int{…})
        var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1000, 2000]));
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([GoFunc("TestMultiCont2-range1")] (nint _, nint w) => {
            rangeᴛ1.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, w);
            if (w == 2000) {
                return rangeᴛ1.Break();
            }
            // for _, x := range OfSliceIndex([]int{…})
            var seqᴛ2 = OfSliceIndex<nint, slice<nint>>(slice<nint>([100, 200, 300, 400]));
            var rangeᴛ2 = new golib.RangeFuncState();
            seqᴛ2([GoFunc("TestMultiCont2-range2")] (nint _, nint x) => {
                rangeᴛ2.Enter();
                // for _, y := range BadOfSliceIndex([]int{…})
                var seqᴛ3 = BadOfSliceIndex<nint, slice<nint>>(slice<nint>([10, 20, 30, 40]));
                var rangeᴛ3 = new golib.RangeFuncState();
                seqᴛ3([GoFunc("TestMultiCont2-range3")] (nint _, nint y) => {
                    rangeᴛ3.Enter();
                    Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);
                    // for _, z := range OfSliceIndex([]int{…})
                    var seqᴛ4 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
                    var rangeᴛ4 = new golib.RangeFuncState();
                    seqᴛ4([GoFunc("TestMultiCont2-range4")] (nint _, nint z) => {
                        rangeᴛ4.Enter();
                        if ((z & 1) == 1) {
                            return rangeᴛ4.Continue();
                        }
                        Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, z);
                        if (z >= 4) {
                            nextᴛ1 = 1;
                            return rangeᴛ4.Break();
                        }
                        return rangeᴛ4.Continue();
                    });
                    rangeᴛ4.Exit();
                    if (nextᴛ1 > 0) {
                        return rangeᴛ3.Break();
                    }
                    Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, -y);
                    return rangeᴛ3.Continue();
                });
                rangeᴛ3.Exit();
                if (nextᴛ1 > 0) {
                    return rangeᴛ2.Break();
                }
                Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            if (nextᴛ1 == 1) {
                nextᴛ1 = 0;
                return rangeᴛ1.Continue();
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        if (!slices.Equal<slice<nint>, nint>(expect, result)) {
            t.Errorf("Expected %v, got %v", expect, result);
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestMultiCont3(ж<T> Ꮡt) {
    GoFrame ᒐ = default;
    try {
        ref var t = ref Ꮡt.DerefOrNull();

        ref var result = ref heap<slice<nint>>(out var Ꮡresult);
        slice<nint> expect = slice<nint>([1000, 10, 2, 4]);
        var expectʗ1 = expect;
        defer([GoFunc("TestMultiCont3.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, RERR_DONE)) {
                    Ꮡt.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    Ꮡt.Value.Errorf("Saw wrong panic '%v'", r);
                }
                if (!slices.Equal<slice<nint>, nint>(expectʗ1, Ꮡresult.ValueSlot)) {
                    Ꮡt.Value.Errorf("Expected %v, got %v", expectʗ1, Ꮡresult.ValueSlot);
                }
            } else {
                Ꮡt.Value.Errorf("Wanted to see a failure, result was %v", Ꮡresult.ValueSlot);
            }
        }, ref ᒐ);

        // W: for _, w := range OfSliceIndex([]int{…})
        var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1000, 2000]));
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([GoFunc("TestMultiCont3-range1")] (nint _, nint w) => {
            rangeᴛ1.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, w);
            if (w == 2000) {
                return rangeᴛ1.Break();
            }
            // for _, x := range OfSliceIndex([]int{…})
            var seqᴛ2 = OfSliceIndex<nint, slice<nint>>(slice<nint>([100, 200, 300, 400]));
            var rangeᴛ2 = new golib.RangeFuncState();
            seqᴛ2([GoFunc("TestMultiCont3-range2")] (nint _, nint x) => {
                rangeᴛ2.Enter();
                // for _, y := range OfSliceIndex([]int{…})
                var seqᴛ3 = OfSliceIndex<nint, slice<nint>>(slice<nint>([10, 20, 30, 40]));
                var rangeᴛ3 = new golib.RangeFuncState();
                seqᴛ3([GoFunc("TestMultiCont3-range3")] (nint _, nint y) => {
                    rangeᴛ3.Enter();
                    Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);
                    // for _, z := range BadOfSliceIndex([]int{…})
                    var seqᴛ4 = BadOfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
                    var rangeᴛ4 = new golib.RangeFuncState();
                    seqᴛ4([GoFunc("TestMultiCont3-range4")] (nint _, nint z) => {
                        rangeᴛ4.Enter();
                        if ((z & 1) == 1) {
                            return rangeᴛ4.Continue();
                        }
                        Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, z);
                        if (z >= 4) {
                            nextᴛ1 = 1;
                            return rangeᴛ4.Break();
                        }
                        return rangeᴛ4.Continue();
                    });
                    rangeᴛ4.Exit();
                    if (nextᴛ1 > 0) {
                        return rangeᴛ3.Break();
                    }
                    Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, -y);
                    return rangeᴛ3.Continue();
                });
                rangeᴛ3.Exit();
                if (nextᴛ1 > 0) {
                    return rangeᴛ2.Break();
                }
                Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            if (nextᴛ1 == 1) {
                nextᴛ1 = 0;
                return rangeᴛ1.Continue();
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        if (!slices.Equal<slice<nint>, nint>(expect, result)) {
            t.Errorf("Expected %v, got %v", expect, result);
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestMultiBreak0(ж<T> Ꮡt) {
    GoFrame ᒐ = default;
    try {
        ref var t = ref Ꮡt.DerefOrNull();

        ref var result = ref heap<slice<nint>>(out var Ꮡresult);
        slice<nint> expect = slice<nint>([1000, 10, 2, 4]);
        var expectʗ1 = expect;
        defer([GoFunc("TestMultiBreak0.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, RERR_DONE)) {
                    Ꮡt.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    Ꮡt.Value.Errorf("Saw wrong panic '%v'", r);
                }
                if (!slices.Equal<slice<nint>, nint>(expectʗ1, Ꮡresult.ValueSlot)) {
                    Ꮡt.Value.Errorf("Expected %v, got %v", expectʗ1, Ꮡresult.ValueSlot);
                }
            } else {
                Ꮡt.Value.Errorf("Wanted to see a failure, result was %v", Ꮡresult.ValueSlot);
            }
        }, ref ᒐ);

        // W: for _, w := range BadOfSliceIndex([]int{…})
        var seqᴛ1 = BadOfSliceIndex<nint, slice<nint>>(slice<nint>([1000, 2000]));
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([GoFunc("TestMultiBreak0-range1")] (nint _, nint w) => {
            rangeᴛ1.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, w);
            if (w == 2000) {
                return rangeᴛ1.Break();
            }
            // for _, x := range OfSliceIndex([]int{…})
            var seqᴛ2 = OfSliceIndex<nint, slice<nint>>(slice<nint>([100, 200, 300, 400]));
            var rangeᴛ2 = new golib.RangeFuncState();
            seqᴛ2([GoFunc("TestMultiBreak0-range2")] (nint _, nint x) => {
                rangeᴛ2.Enter();
                // for _, y := range OfSliceIndex([]int{…})
                var seqᴛ3 = OfSliceIndex<nint, slice<nint>>(slice<nint>([10, 20, 30, 40]));
                var rangeᴛ3 = new golib.RangeFuncState();
                seqᴛ3([GoFunc("TestMultiBreak0-range3")] (nint _, nint y) => {
                    rangeᴛ3.Enter();
                    Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);
                    // for _, z := range OfSliceIndex([]int{…})
                    var seqᴛ4 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
                    var rangeᴛ4 = new golib.RangeFuncState();
                    seqᴛ4([GoFunc("TestMultiBreak0-range4")] (nint _, nint z) => {
                        rangeᴛ4.Enter();
                        if ((z & 1) == 1) {
                            return rangeᴛ4.Continue();
                        }
                        Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, z);
                        if (z >= 4) {
                            nextᴛ1 = 2;
                            return rangeᴛ4.Break();
                        }
                        return rangeᴛ4.Continue();
                    });
                    rangeᴛ4.Exit();
                    if (nextᴛ1 > 0) {
                        return rangeᴛ3.Break();
                    }
                    Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, -y);
                    return rangeᴛ3.Continue();
                });
                rangeᴛ3.Exit();
                if (nextᴛ1 > 0) {
                    return rangeᴛ2.Break();
                }
                Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            if (nextᴛ1 == 2) {
                nextᴛ1 = 0;
                return rangeᴛ1.Break();
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        if (!slices.Equal<slice<nint>, nint>(expect, result)) {
            t.Errorf("Expected %v, got %v", expect, result);
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestMultiBreak1(ж<T> Ꮡt) {
    GoFrame ᒐ = default;
    try {
        ref var t = ref Ꮡt.DerefOrNull();

        ref var result = ref heap<slice<nint>>(out var Ꮡresult);
        slice<nint> expect = slice<nint>([1000, 10, 2, 4]);
        var expectʗ1 = expect;
        defer([GoFunc("TestMultiBreak1.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, RERR_DONE)) {
                    Ꮡt.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    Ꮡt.Value.Errorf("Saw wrong panic '%v'", r);
                }
                if (!slices.Equal<slice<nint>, nint>(expectʗ1, Ꮡresult.ValueSlot)) {
                    Ꮡt.Value.Errorf("Expected %v, got %v", expectʗ1, Ꮡresult.ValueSlot);
                }
            } else {
                Ꮡt.Value.Errorf("Wanted to see a failure, result was %v", Ꮡresult.ValueSlot);
            }
        }, ref ᒐ);

        // W: for _, w := range OfSliceIndex([]int{…})
        var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1000, 2000]));
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([GoFunc("TestMultiBreak1-range1")] (nint _, nint w) => {
            rangeᴛ1.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, w);
            if (w == 2000) {
                return rangeᴛ1.Break();
            }
            // for _, x := range BadOfSliceIndex([]int{…})
            var seqᴛ2 = BadOfSliceIndex<nint, slice<nint>>(slice<nint>([100, 200, 300, 400]));
            var rangeᴛ2 = new golib.RangeFuncState();
            seqᴛ2([GoFunc("TestMultiBreak1-range2")] (nint _, nint x) => {
                rangeᴛ2.Enter();
                // for _, y := range OfSliceIndex([]int{…})
                var seqᴛ3 = OfSliceIndex<nint, slice<nint>>(slice<nint>([10, 20, 30, 40]));
                var rangeᴛ3 = new golib.RangeFuncState();
                seqᴛ3([GoFunc("TestMultiBreak1-range3")] (nint _, nint y) => {
                    rangeᴛ3.Enter();
                    Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);
                    // for _, z := range OfSliceIndex([]int{…})
                    var seqᴛ4 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
                    var rangeᴛ4 = new golib.RangeFuncState();
                    seqᴛ4([GoFunc("TestMultiBreak1-range4")] (nint _, nint z) => {
                        rangeᴛ4.Enter();
                        if ((z & 1) == 1) {
                            return rangeᴛ4.Continue();
                        }
                        Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, z);
                        if (z >= 4) {
                            nextᴛ1 = 2;
                            return rangeᴛ4.Break();
                        }
                        return rangeᴛ4.Continue();
                    });
                    rangeᴛ4.Exit();
                    if (nextᴛ1 > 0) {
                        return rangeᴛ3.Break();
                    }
                    Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, -y);
                    return rangeᴛ3.Continue();
                });
                rangeᴛ3.Exit();
                if (nextᴛ1 > 0) {
                    return rangeᴛ2.Break();
                }
                Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            if (nextᴛ1 == 2) {
                nextᴛ1 = 0;
                return rangeᴛ1.Break();
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        if (!slices.Equal<slice<nint>, nint>(expect, result)) {
            t.Errorf("Expected %v, got %v", expect, result);
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestMultiBreak2(ж<T> Ꮡt) {
    GoFrame ᒐ = default;
    try {
        ref var t = ref Ꮡt.DerefOrNull();

        ref var result = ref heap<slice<nint>>(out var Ꮡresult);
        slice<nint> expect = slice<nint>([1000, 10, 2, 4]);
        var expectʗ1 = expect;
        defer([GoFunc("TestMultiBreak2.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, RERR_DONE)) {
                    Ꮡt.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    Ꮡt.Value.Errorf("Saw wrong panic '%v'", r);
                }
                if (!slices.Equal<slice<nint>, nint>(expectʗ1, Ꮡresult.ValueSlot)) {
                    Ꮡt.Value.Errorf("Expected %v, got %v", expectʗ1, Ꮡresult.ValueSlot);
                }
            } else {
                Ꮡt.Value.Errorf("Wanted to see a failure, result was %v", Ꮡresult.ValueSlot);
            }
        }, ref ᒐ);

        // W: for _, w := range OfSliceIndex([]int{…})
        var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1000, 2000]));
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([GoFunc("TestMultiBreak2-range1")] (nint _, nint w) => {
            rangeᴛ1.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, w);
            if (w == 2000) {
                return rangeᴛ1.Break();
            }
            // for _, x := range BadOfSliceIndex([]int{…})
            var seqᴛ2 = BadOfSliceIndex<nint, slice<nint>>(slice<nint>([100, 200, 300, 400]));
            var rangeᴛ2 = new golib.RangeFuncState();
            seqᴛ2([GoFunc("TestMultiBreak2-range2")] (nint _, nint x) => {
                rangeᴛ2.Enter();
                // for _, y := range BadOfSliceIndex([]int{…})
                var seqᴛ3 = BadOfSliceIndex<nint, slice<nint>>(slice<nint>([10, 20, 30, 40]));
                var rangeᴛ3 = new golib.RangeFuncState();
                seqᴛ3([GoFunc("TestMultiBreak2-range3")] (nint _, nint y) => {
                    rangeᴛ3.Enter();
                    Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);
                    // for _, z := range OfSliceIndex([]int{…})
                    var seqᴛ4 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
                    var rangeᴛ4 = new golib.RangeFuncState();
                    seqᴛ4([GoFunc("TestMultiBreak2-range4")] (nint _, nint z) => {
                        rangeᴛ4.Enter();
                        if ((z & 1) == 1) {
                            return rangeᴛ4.Continue();
                        }
                        Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, z);
                        if (z >= 4) {
                            nextᴛ1 = 2;
                            return rangeᴛ4.Break();
                        }
                        return rangeᴛ4.Continue();
                    });
                    rangeᴛ4.Exit();
                    if (nextᴛ1 > 0) {
                        return rangeᴛ3.Break();
                    }
                    Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, -y);
                    return rangeᴛ3.Continue();
                });
                rangeᴛ3.Exit();
                if (nextᴛ1 > 0) {
                    return rangeᴛ2.Break();
                }
                Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            if (nextᴛ1 == 2) {
                nextᴛ1 = 0;
                return rangeᴛ1.Break();
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        if (!slices.Equal<slice<nint>, nint>(expect, result)) {
            t.Errorf("Expected %v, got %v", expect, result);
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestMultiBreak3(ж<T> Ꮡt) {
    GoFrame ᒐ = default;
    try {
        ref var t = ref Ꮡt.DerefOrNull();

        ref var result = ref heap<slice<nint>>(out var Ꮡresult);
        slice<nint> expect = slice<nint>([1000, 10, 2, 4]);
        var expectʗ1 = expect;
        defer([GoFunc("TestMultiBreak3.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, RERR_DONE)) {
                    Ꮡt.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    Ꮡt.Value.Errorf("Saw wrong panic '%v'", r);
                }
                if (!slices.Equal<slice<nint>, nint>(expectʗ1, Ꮡresult.ValueSlot)) {
                    Ꮡt.Value.Errorf("Expected %v, got %v", expectʗ1, Ꮡresult.ValueSlot);
                }
            } else {
                Ꮡt.Value.Errorf("Wanted to see a failure, result was %v", Ꮡresult.ValueSlot);
            }
        }, ref ᒐ);

        // W: for _, w := range OfSliceIndex([]int{…})
        var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1000, 2000]));
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([GoFunc("TestMultiBreak3-range1")] (nint _, nint w) => {
            rangeᴛ1.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, w);
            if (w == 2000) {
                return rangeᴛ1.Break();
            }
            // for _, x := range OfSliceIndex([]int{…})
            var seqᴛ2 = OfSliceIndex<nint, slice<nint>>(slice<nint>([100, 200, 300, 400]));
            var rangeᴛ2 = new golib.RangeFuncState();
            seqᴛ2([GoFunc("TestMultiBreak3-range2")] (nint _, nint x) => {
                rangeᴛ2.Enter();
                // for _, y := range OfSliceIndex([]int{…})
                var seqᴛ3 = OfSliceIndex<nint, slice<nint>>(slice<nint>([10, 20, 30, 40]));
                var rangeᴛ3 = new golib.RangeFuncState();
                seqᴛ3([GoFunc("TestMultiBreak3-range3")] (nint _, nint y) => {
                    rangeᴛ3.Enter();
                    Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);
                    // for _, z := range BadOfSliceIndex([]int{…})
                    var seqᴛ4 = BadOfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
                    var rangeᴛ4 = new golib.RangeFuncState();
                    seqᴛ4([GoFunc("TestMultiBreak3-range4")] (nint _, nint z) => {
                        rangeᴛ4.Enter();
                        if ((z & 1) == 1) {
                            return rangeᴛ4.Continue();
                        }
                        Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, z);
                        if (z >= 4) {
                            nextᴛ1 = 2;
                            return rangeᴛ4.Break();
                        }
                        return rangeᴛ4.Continue();
                    });
                    rangeᴛ4.Exit();
                    if (nextᴛ1 > 0) {
                        return rangeᴛ3.Break();
                    }
                    Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, -y);
                    return rangeᴛ3.Continue();
                });
                rangeᴛ3.Exit();
                if (nextᴛ1 > 0) {
                    return rangeᴛ2.Break();
                }
                Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            if (nextᴛ1 == 2) {
                nextᴛ1 = 0;
                return rangeᴛ1.Break();
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        if (!slices.Equal<slice<nint>, nint>(expect, result)) {
            t.Errorf("Expected %v, got %v", expect, result);
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestPanickyIterator1(ж<T> t) {
    GoFrame ᒐ = default;
    try {
        ref var result = ref heap<slice<nint>>(out var Ꮡresult);
        slice<nint> expect = slice<nint>([1, 2, 3, 4]);
        var expectʗ1 = expect;
        defer([GoFunc("TestPanickyIterator1.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, "Panicky iterator panicking")) {
                    t.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    t.Value.Errorf("Saw wrong panic '%v'", r);
                }
                if (!slices.Equal<slice<nint>, nint>(expectʗ1, Ꮡresult.ValueSlot)) {
                    t.Value.Errorf("Expected %v, got %v", expectʗ1, Ꮡresult.ValueSlot);
                }
            } else {
                t.Value.Errorf("Wanted to see a failure, result was %v", Ꮡresult.ValueSlot);
            }
        }, ref ᒐ);
        // for _, z := range PanickyOfSliceIndex([]int{…})
        var seqᴛ1 = PanickyOfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4]));
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("TestPanickyIterator1-range1")] (nint _, nint z) => {
            rangeᴛ1.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, z);
            if (z == 4) {
                return rangeᴛ1.Break();
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestPanickyIterator1Check(ж<T> t) {
    GoFrame ᒐ = default;
    try {
        ref var result = ref heap<slice<nint>>(out var Ꮡresult);
        slice<nint> expect = slice<nint>([1, 2, 3, 4]);
        var expectʗ1 = expect;
        defer([GoFunc("TestPanickyIterator1Check.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, "Panicky iterator panicking")) {
                    t.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    t.Value.Errorf("Saw wrong panic '%v'", r);
                }
                if (!slices.Equal<slice<nint>, nint>(expectʗ1, Ꮡresult.ValueSlot)) {
                    t.Value.Errorf("Expected %v, got %v", expectʗ1, Ꮡresult.ValueSlot);
                }
            } else {
                t.Value.Errorf("Wanted to see a failure, result was %v", Ꮡresult.ValueSlot);
            }
        }, ref ᒐ);
        // for _, z := range Check2(PanickyOfSliceIndex([]int{…}))
        var seqᴛ1 = Check2<nint, nint>(PanickyOfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4])));
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("TestPanickyIterator1Check-range1")] (nint _, nint z) => {
            rangeᴛ1.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, z);
            if (z == 4) {
                return rangeᴛ1.Break();
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestPanickyIterator2(ж<T> t) {
    GoFrame ᒐ = default;
    try {
        ref var result = ref heap<slice<nint>>(out var Ꮡresult);
        slice<nint> expect = slice<nint>([100, 10, 1, 2]);
        var expectʗ1 = expect;
        defer([GoFunc("TestPanickyIterator2.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, RERR_MISSING)) {
                    t.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    t.Value.Errorf("Saw wrong panic '%v'", r);
                }
                if (!slices.Equal<slice<nint>, nint>(expectʗ1, Ꮡresult.ValueSlot)) {
                    t.Value.Errorf("Expected %v, got %v", expectʗ1, Ꮡresult.ValueSlot);
                }
            } else {
                t.Value.Errorf("Wanted to see a failure, result was %v", Ꮡresult.ValueSlot);
            }
        }, ref ᒐ);
        // for _, x := range OfSliceIndex([]int{…})
        var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([100, 200]));
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([GoFunc("TestPanickyIterator2-range1")] (nint _, nint x) => {
            rangeᴛ1.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);
            // Y: for _, y := range VeryBadOfSliceIndex([]int{…})
            var seqᴛ2 = VeryBadOfSliceIndex<nint, slice<nint>>(slice<nint>([10, 20]));
            var rangeᴛ2 = new golib.RangeFuncState();
            seqᴛ2([GoFunc("TestPanickyIterator2-range2")] (nint _, nint y) => {
                rangeᴛ2.Enter();
                Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);

                // for k, z := range PanickyOfSliceIndex([]int{…})
                var seqᴛ3 = PanickyOfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2]));
                var rangeᴛ3 = new golib.RangeFuncState();
                seqᴛ3([GoFunc("TestPanickyIterator2-range3")] (nint k, nint z) => {
                    rangeᴛ3.Enter();
                    Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, z);
                    if (k == 1) {
                        nextᴛ1 = 4;
                        return rangeᴛ3.Break();
                    }
                    return rangeᴛ3.Continue();
                });
                rangeᴛ3.Exit();
                if (nextᴛ1 == 4) {
                    nextᴛ1 = 0;
                    return rangeᴛ2.Break();
                }
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestPanickyIterator2Check(ж<T> t) {
    GoFrame ᒐ = default;
    try {
        ref var result = ref heap<slice<nint>>(out var Ꮡresult);
        slice<nint> expect = slice<nint>([100, 10, 1, 2]);
        var expectʗ1 = expect;
        defer([GoFunc("TestPanickyIterator2Check.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, CERR_MISSING)) {
                    t.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    t.Value.Errorf("Saw wrong panic '%v'", r);
                }
                if (!slices.Equal<slice<nint>, nint>(expectʗ1, Ꮡresult.ValueSlot)) {
                    t.Value.Errorf("Expected %v, got %v", expectʗ1, Ꮡresult.ValueSlot);
                }
            } else {
                t.Value.Errorf("Wanted to see a panic, result was %v", Ꮡresult.ValueSlot);
            }
        }, ref ᒐ);
        // for _, x := range Check2(OfSliceIndex([]int{…}))
        var seqᴛ1 = Check2<nint, nint>(OfSliceIndex<nint, slice<nint>>(slice<nint>([100, 200])));
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([GoFunc("TestPanickyIterator2Check-range1")] (nint _, nint x) => {
            rangeᴛ1.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);
            // Y: for _, y := range Check2(VeryBadOfSliceIndex([]int{…}))
            var seqᴛ2 = Check2<nint, nint>(VeryBadOfSliceIndex<nint, slice<nint>>(slice<nint>([10, 20])));
            var rangeᴛ2 = new golib.RangeFuncState();
            seqᴛ2([GoFunc("TestPanickyIterator2Check-range2")] (nint _, nint y) => {
                rangeᴛ2.Enter();
                Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);

                // for k, z := range Check2(PanickyOfSliceIndex([]int{…}))
                var seqᴛ3 = Check2<nint, nint>(PanickyOfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2])));
                var rangeᴛ3 = new golib.RangeFuncState();
                seqᴛ3([GoFunc("TestPanickyIterator2Check-range3")] (nint k, nint z) => {
                    rangeᴛ3.Enter();
                    Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, z);
                    if (k == 1) {
                        nextᴛ1 = 4;
                        return rangeᴛ3.Break();
                    }
                    return rangeᴛ3.Continue();
                });
                rangeᴛ3.Exit();
                if (nextᴛ1 == 4) {
                    nextᴛ1 = 0;
                    return rangeᴛ2.Break();
                }
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestPanickyIterator3(ж<T> t) {
    GoFrame ᒐ = default;
    try {
        ref var result = ref heap<slice<nint>>(out var Ꮡresult);
        slice<nint> expect = slice<nint>([100, 10, 1, 2]);
        var expectʗ1 = expect;
        defer([GoFunc("TestPanickyIterator3.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, RERR_MISSING)) {
                    t.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    t.Value.Errorf("Saw wrong panic '%v'", r);
                }
                if (!slices.Equal<slice<nint>, nint>(expectʗ1, Ꮡresult.ValueSlot)) {
                    t.Value.Errorf("Expected %v, got %v", expectʗ1, Ꮡresult.ValueSlot);
                }
            } else {
                t.Value.Errorf("Wanted to see a panic, result was %v", Ꮡresult.ValueSlot);
            }
        }, ref ᒐ);
        // for _, x := range OfSliceIndex([]int{…})
        var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([100, 200]));
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([GoFunc("TestPanickyIterator3-range1")] (nint _, nint x) => {
            rangeᴛ1.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);
            // Y: for _, y := range VeryBadOfSliceIndex([]int{…})
            var seqᴛ2 = VeryBadOfSliceIndex<nint, slice<nint>>(slice<nint>([10, 20]));
            var rangeᴛ2 = new golib.RangeFuncState();
            seqᴛ2([GoFunc("TestPanickyIterator3-range2")] (nint _, nint y) => {
                rangeᴛ2.Enter();
                Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);

                // for k, z := range OfSliceIndex([]int{…})
                var seqᴛ3 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2]));
                var rangeᴛ3 = new golib.RangeFuncState();
                seqᴛ3([GoFunc("TestPanickyIterator3-range3")] (nint k, nint z) => {
                    rangeᴛ3.Enter();
                    Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, z);
                    if (k == 1) {
                        nextᴛ1 = 4;
                        return rangeᴛ3.Break();
                    }
                    return rangeᴛ3.Continue();
                });
                rangeᴛ3.Exit();
                if (nextᴛ1 == 4) {
                    nextᴛ1 = 0;
                    return rangeᴛ2.Break();
                }
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}
public static void TestPanickyIterator3Check(ж<T> t) {
    GoFrame ᒐ = default;
    try {
        ref var result = ref heap<slice<nint>>(out var Ꮡresult);
        slice<nint> expect = slice<nint>([100, 10, 1, 2]);
        var expectʗ1 = expect;
        defer([GoFunc("TestPanickyIterator3Check.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, CERR_MISSING)) {
                    t.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    t.Value.Errorf("Saw wrong panic '%v'", r);
                }
                if (!slices.Equal<slice<nint>, nint>(expectʗ1, Ꮡresult.ValueSlot)) {
                    t.Value.Errorf("Expected %v, got %v", expectʗ1, Ꮡresult.ValueSlot);
                }
            } else {
                t.Value.Errorf("Wanted to see a panic, result was %v", Ꮡresult.ValueSlot);
            }
        }, ref ᒐ);
        // for _, x := range Check2(OfSliceIndex([]int{…}))
        var seqᴛ1 = Check2<nint, nint>(OfSliceIndex<nint, slice<nint>>(slice<nint>([100, 200])));
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([GoFunc("TestPanickyIterator3Check-range1")] (nint _, nint x) => {
            rangeᴛ1.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);
            // Y: for _, y := range Check2(VeryBadOfSliceIndex([]int{…}))
            var seqᴛ2 = Check2<nint, nint>(VeryBadOfSliceIndex<nint, slice<nint>>(slice<nint>([10, 20])));
            var rangeᴛ2 = new golib.RangeFuncState();
            seqᴛ2([GoFunc("TestPanickyIterator3Check-range2")] (nint _, nint y) => {
                rangeᴛ2.Enter();
                Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);

                // for k, z := range Check2(OfSliceIndex([]int{…}))
                var seqᴛ3 = Check2<nint, nint>(OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2])));
                var rangeᴛ3 = new golib.RangeFuncState();
                seqᴛ3([GoFunc("TestPanickyIterator3Check-range3")] (nint k, nint z) => {
                    rangeᴛ3.Enter();
                    Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, z);
                    if (k == 1) {
                        nextᴛ1 = 4;
                        return rangeᴛ3.Break();
                    }
                    return rangeᴛ3.Continue();
                });
                rangeᴛ3.Exit();
                if (nextᴛ1 == 4) {
                    nextᴛ1 = 0;
                    return rangeᴛ2.Break();
                }
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestPanickyIterator4(ж<T> t) {
    GoFrame ᒐ = default;
    try {
        ref var result = ref heap<slice<nint>>(out var Ꮡresult);
        slice<nint> expect = slice<nint>([1, 2, 3]);
        var expectʗ1 = expect;
        defer([GoFunc("TestPanickyIterator4.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, RERR_MISSING)) {
                    t.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    t.Value.Errorf("Saw wrong panic '%v'", r);
                }
                if (!slices.Equal<slice<nint>, nint>(expectʗ1, Ꮡresult.ValueSlot)) {
                    t.Value.Errorf("Expected %v, got %v", expectʗ1, Ꮡresult.ValueSlot);
                }
            } else {
                t.Value.Errorf("Wanted to see a panic, result was %v", Ꮡresult.ValueSlot);
            }
        }, ref ᒐ);
        // for _, x := range SwallowPanicOfSliceIndex([]int{…})
        var seqᴛ1 = SwallowPanicOfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4]));
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("TestPanickyIterator4-range1")] (nint _, nint x) => {
            rangeᴛ1.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);
            if (x == 3) {
                throw panic("x is 3");
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}
public static void TestPanickyIterator4Check(ж<T> t) {
    GoFrame ᒐ = default;
    try {
        ref var result = ref heap<slice<nint>>(out var Ꮡresult);
        slice<nint> expect = slice<nint>([1, 2, 3]);
        var expectʗ1 = expect;
        defer([GoFunc("TestPanickyIterator4Check.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, CERR_MISSING)) {
                    t.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    t.Value.Errorf("Saw wrong panic '%v'", r);
                }
                if (!slices.Equal<slice<nint>, nint>(expectʗ1, Ꮡresult.ValueSlot)) {
                    t.Value.Errorf("Expected %v, got %v", expectʗ1, Ꮡresult.ValueSlot);
                }
            } else {
                t.Value.Errorf("Wanted to see a panic, result was %v", Ꮡresult.ValueSlot);
            }
        }, ref ᒐ);
        // for _, x := range Check2(SwallowPanicOfSliceIndex([]int{…}))
        var seqᴛ1 = Check2<nint, nint>(SwallowPanicOfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4])));
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("TestPanickyIterator4Check-range1")] (nint _, nint x) => {
            rangeᴛ1.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);
            if (x == 3) {
                throw panic("x is 3");
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static slice<nint> veryBad(slice<nint> s) {
    ref var result = ref heap<slice<nint>>(out var Ꮡresult);
    // X: for _, x := range OfSliceIndex([]int{…})
    var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3]));
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    var sʗ1 = s;
    seqᴛ1([GoFunc("veryBad-range1")] (nint _, nint x) => {
        rangeᴛ1.Enter();

        Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);

        // for _, y := range VeryBadOfSliceIndex(s)
        var seqᴛ2 = VeryBadOfSliceIndex<nint, slice<nint>>(sʗ1);
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("veryBad-range2")] (nint _, nint y) => {
            rangeᴛ2.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);
            nextᴛ1 = 2;
            return rangeᴛ2.Break();
        });
        rangeᴛ2.Exit();
        if (nextᴛ1 == 2) {
            nextᴛ1 = 0;
            return rangeᴛ1.Break();
        }
        // for _, z := range OfSliceIndex([]int{…})
        var seqᴛ3 = OfSliceIndex<nint, slice<nint>>(slice<nint>([100, 200, 300]));
        var rangeᴛ3 = new golib.RangeFuncState();
        seqᴛ3([GoFunc("veryBad-range3")] (nint _, nint z) => {
            rangeᴛ3.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, z);
            if (z == 100) {
                return rangeᴛ3.Break();
            }
            return rangeᴛ3.Continue();
        });
        rangeᴛ3.Exit();
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return result;
}

internal static slice<nint> veryBadCheck(slice<nint> s) {
    ref var result = ref heap<slice<nint>>(out var Ꮡresult);
    // X: for _, x := range OfSliceIndex([]int{…})
    var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3]));
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    var sʗ1 = s;
    seqᴛ1([GoFunc("veryBadCheck-range1")] (nint _, nint x) => {
        rangeᴛ1.Enter();

        Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);

        // for _, y := range Check2(VeryBadOfSliceIndex(s))
        var seqᴛ2 = Check2<nint, nint>(VeryBadOfSliceIndex<nint, slice<nint>>(sʗ1));
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("veryBadCheck-range2")] (nint _, nint y) => {
            rangeᴛ2.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);
            nextᴛ1 = 2;
            return rangeᴛ2.Break();
        });
        rangeᴛ2.Exit();
        if (nextᴛ1 == 2) {
            nextᴛ1 = 0;
            return rangeᴛ1.Break();
        }
        // for _, z := range OfSliceIndex([]int{…})
        var seqᴛ3 = OfSliceIndex<nint, slice<nint>>(slice<nint>([100, 200, 300]));
        var rangeᴛ3 = new golib.RangeFuncState();
        seqᴛ3([GoFunc("veryBadCheck-range3")] (nint _, nint z) => {
            rangeᴛ3.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, z);
            if (z == 100) {
                return rangeᴛ3.Break();
            }
            return rangeᴛ3.Continue();
        });
        rangeᴛ3.Exit();
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return result;
}

internal static slice<nint> okay(slice<nint> s) {
    ref var result = ref heap<slice<nint>>(out var Ꮡresult);
    // X: for _, x := range OfSliceIndex([]int{…})
    var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3]));
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    var sʗ1 = s;
    seqᴛ1([GoFunc("okay-range1")] (nint _, nint x) => {
        rangeᴛ1.Enter();

        Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x);

        // for _, y := range OfSliceIndex(s)
        var seqᴛ2 = OfSliceIndex<nint, slice<nint>>(sʗ1);
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("okay-range2")] (nint _, nint y) => {
            rangeᴛ2.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, y);
            nextᴛ1 = 2;
            return rangeᴛ2.Break();
        });
        rangeᴛ2.Exit();
        if (nextᴛ1 == 2) {
            nextᴛ1 = 0;
            return rangeᴛ1.Break();
        }
        // for _, z := range OfSliceIndex([]int{…})
        var seqᴛ3 = OfSliceIndex<nint, slice<nint>>(slice<nint>([100, 200, 300]));
        var rangeᴛ3 = new golib.RangeFuncState();
        seqᴛ3([GoFunc("okay-range3")] (nint _, nint z) => {
            rangeᴛ3.Enter();
            Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, z);
            if (z == 100) {
                return rangeᴛ3.Break();
            }
            return rangeᴛ3.Continue();
        });
        rangeᴛ3.Exit();
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return result;
}

public static void TestVeryBad1(ж<T> t) {
    GoFrame ᒐ = default;
    try {
        var expect = slice<nint>([]);
        ref var result = ref heap<slice<nint>>(out var Ꮡresult);

        var expectʗ1 = expect;
        defer([GoFunc("TestVeryBad1.func1")] () => {
            var r = recover(); if (r != nil) {
                expectPanic(t, r, RERR_MISSING);
                if (!slices.Equal<slice<nint>, nint>(expectʗ1, Ꮡresult.ValueSlot)) {
                    t.Value.Errorf("(Inner) Expected %v, got %v", expectʗ1, Ꮡresult.ValueSlot);
                }
            } else {
                t.Value.Error(wantedToSeeAFailureˢ);
            }
        }, ref ᒐ);

        result = veryBad([10, 20, 30, 40, 50]);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static void expectPanic(ж<T> Ꮡt, any r, @string s) {
    ref var t = ref Ꮡt.DerefOrNull();

    if (matchError(r, s)) {
        t.Logf("Saw expected panic '%v'", r);
    } else {
        t.Errorf("Saw wrong panic '%v'", r);
    }
}

internal static void expectError(ж<T> Ꮡt, any err, @string s) {
    ref var t = ref Ꮡt.DerefOrNull();

    if (matchError(err, s)) {
        t.Logf("Saw expected error '%v'", err);
    } else {
        t.Errorf("Saw wrong error '%v'", err);
    }
}

public static void TestVeryBad2(ж<T> t) {
    GoFrame ᒐ = default;
    try {
        ref var result = ref heap<slice<nint>>(slice<nint>([]), out var Ꮡresult);
        var expect = slice<nint>([]);

        var expectʗ1 = expect;
        defer([GoFunc("TestVeryBad2.func1")] () => {
            var r = recover(); if (r != nil) {
                expectPanic(t, r, RERR_MISSING);
                if (!slices.Equal<slice<nint>, nint>(expectʗ1, Ꮡresult.ValueSlot)) {
                    t.Value.Errorf("(Inner) Expected %v, got %v", expectʗ1, Ꮡresult.ValueSlot);
                }
            } else {
                t.Value.Error(wantedToSeeAFailureˢ);
            }
        }, ref ᒐ);

        result = veryBad([10, 20, 30, 40]);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestVeryBadCheck(ж<T> t) {
    GoFrame ᒐ = default;
    try {
        var expect = slice<nint>([]);
        ref var result = ref heap<slice<nint>>(out var Ꮡresult);
        var expectʗ1 = expect;
        defer([GoFunc("TestVeryBadCheck.func1")] () => {
            var r = recover(); if (r != nil) {
                expectPanic(t, r, CERR_MISSING);
            }
            if (!slices.Equal<slice<nint>, nint>(expectʗ1, Ꮡresult.ValueSlot)) {
                t.Value.Errorf("Expected %v, got %v", expectʗ1, Ꮡresult.ValueSlot);
            }
        }, ref ᒐ);

        result = veryBadCheck([10, 20, 30, 40]);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestOk(ж<T> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    var result = okay([10, 20, 30, 40, 50]);
    var expect = slice<nint>([1, 10]);

    if (!slices.Equal<slice<nint>, nint>(expect, result)) {
        t.Errorf("Expected %v, got %v", expect, result);
    }
}

internal static slice<nint> /*result*/ testBreak1BadDefer(ж<T> t) {
    slice<nint> result = default;
    GoFrame ᒐ = default;
    try {
        slice<nint> expect = slice<nint>([1, 2, -1, 1, 2, -2, 1, 2, -3, -30, -20, -10]);

        var expectʗ1 = expect;
        defer([GoFunc("testBreak1BadDefer.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, RERR_DONE)) {
                    t.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    t.Value.Errorf("Saw wrong panic '%v'", r);
                }
                if (!slices.Equal<slice<nint>, nint>(expectʗ1, result)) {
                    t.Value.Errorf("(Inner) Expected %v, got %v", expectʗ1, result);
                }
            } else {
                t.Value.Error(wantedToSeeAFailureˢ);
            }
        }, ref ᒐ);

        // range over func on a coroutine: defer in body
        foreach (var (_, x) in range<nint, nint>(BadOfSliceIndex<nint, slice<nint>>(slice<nint>([-1, -2, -3, -4, -5])).Invoke)) {
            if (x == -4) {
                break;
            }
            defer([GoFunc("testBreak1BadDefer.func2")] () => {
                result = append(result, x * 10);
            }, ref ᒐ);
            // for _, y := range OfSliceIndex([]int{…})
            var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
            var rangeᴛ1 = new golib.RangeFuncState();
            seqᴛ1([GoFunc("testBreak1BadDefer-range2")] (nint _, nint y) => {
                rangeᴛ1.Enter();
                if (y == 3) {
                    return rangeᴛ1.Break();
                }
                result = append(result, y);
                return rangeᴛ1.Continue();
            });
            rangeᴛ1.Exit();
            result = append(result, x);
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    return result;
}

public static void TestBreak1BadDefer(ж<T> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    slice<nint> result = default;
    slice<nint> expect = slice<nint>([1, 2, -1, 1, 2, -2, 1, 2, -3, -30, -20, -10]);
    result = testBreak1BadDefer(Ꮡt);
    if (!slices.Equal<slice<nint>, nint>(expect, result)) {
        t.Errorf("(Outer) Expected %v, got %v", expect, result);
    }
}

internal static (slice<nint> result, any err) testReturn1(ref T t) {
    slice<nint> result = default;
    any err = default;
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("testReturn1.func1")] () => {
            err = recover();
        }, ref ᒐ);
        // range over func on a coroutine: defer in body
        foreach (var (_, x) in range<nint, nint>(OfSliceIndex<nint, slice<nint>>(slice<nint>([-1, -2, -3, -4, -5])).Invoke)) {
            result = append(result, x);
            if (x == -4) {
                break;
            }
            defer([GoFunc("testReturn1.func2")] () => {
                result = append(result, x * 10);
            }, ref ᒐ);
            // for _, y := range OfSliceIndex([]int{…})
            var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
            var rangeᴛ1 = new golib.RangeFuncState();
            nint nextᴛ1 = default;
            seqᴛ1([GoFunc("testReturn1-range2")] (nint _, nint y) => {
                rangeᴛ1.Enter();
                if (y == 3) {
                    nextᴛ1 = -1;
                    return rangeᴛ1.Break();
                }
                result = append(result, y);
                return rangeᴛ1.Continue();
            });
            rangeᴛ1.Exit();
            if (nextᴛ1 == -1) {
                goto ᒐdone;
            }
            result = append(result, x);
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    ᒐdone: return (result, err);
}

internal static (slice<nint> result, any err) testReturn2(ref T t) {
    slice<nint> result = default;
    any err = default;
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("testReturn2.func1")] () => {
            err = recover();
        }, ref ᒐ);
        // range over func on a coroutine: defer in body
        foreach (var (_, x) in range<nint, nint>(BadOfSliceIndex<nint, slice<nint>>(slice<nint>([-1, -2, -3, -4, -5])).Invoke)) {
            result = append(result, x);
            if (x == -4) {
                break;
            }
            defer([GoFunc("testReturn2.func2")] () => {
                result = append(result, x * 10);
            }, ref ᒐ);
            // for _, y := range OfSliceIndex([]int{…})
            var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
            var rangeᴛ1 = new golib.RangeFuncState();
            nint nextᴛ1 = default;
            seqᴛ1([GoFunc("testReturn2-range2")] (nint _, nint y) => {
                rangeᴛ1.Enter();
                if (y == 3) {
                    nextᴛ1 = -1;
                    return rangeᴛ1.Break();
                }
                result = append(result, y);
                return rangeᴛ1.Continue();
            });
            rangeᴛ1.Exit();
            if (nextᴛ1 == -1) {
                goto ᒐdone;
            }
            result = append(result, x);
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    ᒐdone: return (result, err);
}

internal static (slice<nint> result, any err) testReturn3(ref T t) {
    slice<nint> result = default;
    any err = default;
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("testReturn3.func1")] () => {
            err = recover();
        }, ref ᒐ);
        // range over func on a coroutine: defer in body
        foreach (var (_, x) in range<nint, nint>(OfSliceIndex<nint, slice<nint>>(slice<nint>([-1, -2, -3, -4, -5])).Invoke)) {
            result = append(result, x);
            if (x == -4) {
                break;
            }
            defer([GoFunc("testReturn3.func2")] () => {
                result = append(result, x * 10);
            }, ref ᒐ);
            // for _, y := range BadOfSliceIndex([]int{…})
            var seqᴛ1 = BadOfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
            var rangeᴛ1 = new golib.RangeFuncState();
            nint nextᴛ1 = default;
            seqᴛ1([GoFunc("testReturn3-range2")] (nint _, nint y) => {
                rangeᴛ1.Enter();
                if (y == 3) {
                    nextᴛ1 = -1;
                    return rangeᴛ1.Break();
                }
                result = append(result, y);
                return rangeᴛ1.Continue();
            });
            rangeᴛ1.Exit();
            if (nextᴛ1 == -1) {
                goto ᒐdone;
            }
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    ᒐdone: return (result, err);
}

internal static (slice<nint>, slice<nint>, any err) testReturn4(ref T t) {
    slice<nint> _ᴛ1 = default;
    slice<nint> _ᴛ2 = default;
    any err = default;
    GoFrame ᒐ = default;
    try {
        ref var result = ref heap<slice<nint>>(out var Ꮡresult);
        defer([GoFunc("testReturn4.func1")] () => {
            err = recover();
        }, ref ᒐ);
        // range over func on a coroutine: defer in body
        foreach (var (_, x) in range<nint, nint>(OfSliceIndex<nint, slice<nint>>(slice<nint>([-1, -2, -3, -4, -5])).Invoke)) {
            result = append(result, x);
            if (x == -4) {
                break;
            }
            defer([GoFunc("testReturn4.func2")] () => {
                Ꮡresult.ValueSlot = append(Ꮡresult.ValueSlot, x * 10);
            }, ref ᒐ);
            foreach (var (_, y) in range<nint, nint>(OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10])).Invoke)) {
                if (y == 3) {
                    (_ᴛ1, _ᴛ2, err) = (result, result, default); goto ᒐdone;
                }
                result = append(result, y);
            }
            result = append(result, x);
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    ᒐdone: return (_ᴛ1, _ᴛ2, err);
}

public static void TestReturns(ж<T> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    slice<nint> result = default;
    slice<nint> result2 = default;
    slice<nint> expect = slice<nint>([-1, 1, 2, -10]);
    slice<nint> expect2 = slice<nint>([-1, 1, 2]);
    any err = default;

    (result, err) = testReturn1(ref (Ꮡt).DerefOrNull());
    if (!slices.Equal<slice<nint>, nint>(expect, result)) {
        t.Errorf("Expected %v, got %v", expect, result);
    }
    if (err != nil) {
        t.Errorf("Unexpected error %v", err);
    }

    (result, err) = testReturn2(ref (Ꮡt).DerefOrNull());
    if (!slices.Equal<slice<nint>, nint>(expect, result)) {
        t.Errorf("Expected %v, got %v", expect, result);
    }
    if (err == nil) {
        t.Errorf("Missing expected error");
    } else {
        if (matchError(err, RERR_DONE)) {
            t.Logf("Saw expected panic '%v'", err);
        } else {
            t.Errorf("Saw wrong panic '%v'", err);
        }
    }

    (result, err) = testReturn3(ref (Ꮡt).DerefOrNull());
    if (!slices.Equal<slice<nint>, nint>(expect, result)) {
        t.Errorf("Expected %v, got %v", expect, result);
    }
    if (err == nil) {
        t.Errorf("Missing expected error");
    } else {
        if (matchError(err, RERR_DONE)) {
            t.Logf("Saw expected panic '%v'", err);
        } else {
            t.Errorf("Saw wrong panic '%v'", err);
        }
    }

    (result, result2, err) = testReturn4(ref (Ꮡt).DerefOrNull());
    if (!slices.Equal<slice<nint>, nint>(expect2, result)) {
        t.Errorf("Expected %v, got %v", expect2, result);
    }
    if (!slices.Equal<slice<nint>, nint>(expect2, result2)) {
        t.Errorf("Expected %v, got %v", expect2, result2);
    }
    if (err != nil) {
        t.Errorf("Unexpected error %v", err);
    }
}

internal static (slice<nint> result, any err) testGotoA1(ref T t) {
    slice<nint> result = default;
    any err = default;
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("testGotoA1.func1")] () => {
            err = recover();
        }, ref ᒐ);
        // range over func on a coroutine: defer in body
        foreach (var (_, x) in range<nint, nint>(OfSliceIndex<nint, slice<nint>>(slice<nint>([-1, -2, -3, -4, -5])).Invoke)) {
            result = append(result, x);
            if (x == -4) {
                break;
            }
            defer([GoFunc("testGotoA1.func2")] () => {
                result = append(result, x * 10);
            }, ref ᒐ);
            // for _, y := range OfSliceIndex([]int{…})
            var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
            var rangeᴛ1 = new golib.RangeFuncState();
            nint nextᴛ1 = default;
            seqᴛ1([GoFunc("testGotoA1-range2")] (nint _, nint y) => {
                rangeᴛ1.Enter();
                if (y == 3) {
                    nextᴛ1 = -2;
                    return rangeᴛ1.Break();
                }
                result = append(result, y);
                return rangeᴛ1.Continue();
            });
            rangeᴛ1.Exit();
            if (nextᴛ1 == -2) {
                nextᴛ1 = 0;
                goto A;
            }
            result = append(result, x);
A:;
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    return (result, err);
}

internal static (slice<nint> result, any err) testGotoA2(ref T t) {
    slice<nint> result = default;
    any err = default;
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("testGotoA2.func1")] () => {
            err = recover();
        }, ref ᒐ);
        // range over func on a coroutine: defer in body
        foreach (var (_, x) in range<nint, nint>(BadOfSliceIndex<nint, slice<nint>>(slice<nint>([-1, -2, -3, -4, -5])).Invoke)) {
            result = append(result, x);
            if (x == -4) {
                break;
            }
            defer([GoFunc("testGotoA2.func2")] () => {
                result = append(result, x * 10);
            }, ref ᒐ);
            // for _, y := range OfSliceIndex([]int{…})
            var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
            var rangeᴛ1 = new golib.RangeFuncState();
            nint nextᴛ1 = default;
            seqᴛ1([GoFunc("testGotoA2-range2")] (nint _, nint y) => {
                rangeᴛ1.Enter();
                if (y == 3) {
                    nextᴛ1 = -2;
                    return rangeᴛ1.Break();
                }
                result = append(result, y);
                return rangeᴛ1.Continue();
            });
            rangeᴛ1.Exit();
            if (nextᴛ1 == -2) {
                nextᴛ1 = 0;
                goto A;
            }
            result = append(result, x);
A:;
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    return (result, err);
}

internal static (slice<nint> result, any err) testGotoA3(ref T t) {
    slice<nint> result = default;
    any err = default;
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("testGotoA3.func1")] () => {
            err = recover();
        }, ref ᒐ);
        // range over func on a coroutine: defer in body
        foreach (var (_, x) in range<nint, nint>(OfSliceIndex<nint, slice<nint>>(slice<nint>([-1, -2, -3, -4, -5])).Invoke)) {
            result = append(result, x);
            if (x == -4) {
                break;
            }
            defer([GoFunc("testGotoA3.func2")] () => {
                result = append(result, x * 10);
            }, ref ᒐ);
            // for _, y := range BadOfSliceIndex([]int{…})
            var seqᴛ1 = BadOfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
            var rangeᴛ1 = new golib.RangeFuncState();
            nint nextᴛ1 = default;
            seqᴛ1([GoFunc("testGotoA3-range2")] (nint _, nint y) => {
                rangeᴛ1.Enter();
                if (y == 3) {
                    nextᴛ1 = -2;
                    return rangeᴛ1.Break();
                }
                result = append(result, y);
                return rangeᴛ1.Continue();
            });
            rangeᴛ1.Exit();
            if (nextᴛ1 == -2) {
                nextᴛ1 = 0;
                goto A;
            }
            result = append(result, x);
A:;
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    return (result, err);
}

public static void TestGotoA(ж<T> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    slice<nint> result = default;
    slice<nint> expect = slice<nint>([-1, 1, 2, -2, 1, 2, -3, 1, 2, -4, -30, -20, -10]);
    slice<nint> expect3 = slice<nint>([-1, 1, 2, -10]);
    any err = default;

    (result, err) = testGotoA1(ref (Ꮡt).DerefOrNull());
    if (!slices.Equal<slice<nint>, nint>(expect, result)) {
        t.Errorf("Expected %v, got %v", expect, result);
    }
    if (err != nil) {
        t.Errorf("Unexpected error %v", err);
    }

    (result, err) = testGotoA2(ref (Ꮡt).DerefOrNull());
    if (!slices.Equal<slice<nint>, nint>(expect, result)) {
        t.Errorf("Expected %v, got %v", expect, result);
    }
    if (err == nil) {
        t.Errorf("Missing expected error");
    } else {
        if (matchError(err, RERR_DONE)) {
            t.Logf("Saw expected panic '%v'", err);
        } else {
            t.Errorf("Saw wrong panic '%v'", err);
        }
    }

    (result, err) = testGotoA3(ref (Ꮡt).DerefOrNull());
    if (!slices.Equal<slice<nint>, nint>(expect3, result)) {
        t.Errorf("Expected %v, got %v", expect3, result);
    }
    if (err == nil) {
        t.Errorf("Missing expected error");
    } else {
        if (matchError(err, RERR_DONE)) {
            t.Logf("Saw expected panic '%v'", err);
        } else {
            t.Errorf("Saw wrong panic '%v'", err);
        }
    }
}

internal static (slice<nint> result, any err) testGotoB1(ref T t) {
    slice<nint> result = default;
    any err = default;
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("testGotoB1.func1")] () => {
            err = recover();
        }, ref ᒐ);
        // range over func on a coroutine: defer in body
        foreach (var (_, x) in range<nint, nint>(OfSliceIndex<nint, slice<nint>>(slice<nint>([-1, -2, -3, -4, -5])).Invoke)) {
            result = append(result, x);
            if (x == -4) {
                break;
            }
            defer([GoFunc("testGotoB1.func2")] () => {
                result = append(result, x * 10);
            }, ref ᒐ);
            // for _, y := range OfSliceIndex([]int{…})
            var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
            var rangeᴛ1 = new golib.RangeFuncState();
            nint nextᴛ1 = default;
            seqᴛ1([GoFunc("testGotoB1-range2")] (nint _, nint y) => {
                rangeᴛ1.Enter();
                if (y == 3) {
                    nextᴛ1 = -2;
                    return rangeᴛ1.Break();
                }
                result = append(result, y);
                return rangeᴛ1.Continue();
            });
            rangeᴛ1.Exit();
            if (nextᴛ1 == -2) {
                nextᴛ1 = 0;
                goto B;
            }
            result = append(result, x);
        }
B:
        result = append(result, (nint)999);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    return (result, err);
}

internal static (slice<nint> result, any err) testGotoB2(ref T t) {
    slice<nint> result = default;
    any err = default;
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("testGotoB2.func1")] () => {
            err = recover();
        }, ref ᒐ);
        // range over func on a coroutine: defer in body
        foreach (var (_, x) in range<nint, nint>(BadOfSliceIndex<nint, slice<nint>>(slice<nint>([-1, -2, -3, -4, -5])).Invoke)) {
            result = append(result, x);
            if (x == -4) {
                break;
            }
            defer([GoFunc("testGotoB2.func2")] () => {
                result = append(result, x * 10);
            }, ref ᒐ);
            // for _, y := range OfSliceIndex([]int{…})
            var seqᴛ1 = OfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
            var rangeᴛ1 = new golib.RangeFuncState();
            nint nextᴛ1 = default;
            seqᴛ1([GoFunc("testGotoB2-range2")] (nint _, nint y) => {
                rangeᴛ1.Enter();
                if (y == 3) {
                    nextᴛ1 = -2;
                    return rangeᴛ1.Break();
                }
                result = append(result, y);
                return rangeᴛ1.Continue();
            });
            rangeᴛ1.Exit();
            if (nextᴛ1 == -2) {
                nextᴛ1 = 0;
                goto B;
            }
            result = append(result, x);
        }
B:
        result = append(result, (nint)999);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    return (result, err);
}

internal static (slice<nint> result, any err) testGotoB3(ref T t) {
    slice<nint> result = default;
    any err = default;
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("testGotoB3.func1")] () => {
            err = recover();
        }, ref ᒐ);
        // range over func on a coroutine: defer in body
        foreach (var (_, x) in range<nint, nint>(OfSliceIndex<nint, slice<nint>>(slice<nint>([-1, -2, -3, -4, -5])).Invoke)) {
            result = append(result, x);
            if (x == -4) {
                break;
            }
            defer([GoFunc("testGotoB3.func2")] () => {
                result = append(result, x * 10);
            }, ref ᒐ);
            // for _, y := range BadOfSliceIndex([]int{…})
            var seqᴛ1 = BadOfSliceIndex<nint, slice<nint>>(slice<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]));
            var rangeᴛ1 = new golib.RangeFuncState();
            nint nextᴛ1 = default;
            seqᴛ1([GoFunc("testGotoB3-range2")] (nint _, nint y) => {
                rangeᴛ1.Enter();
                if (y == 3) {
                    nextᴛ1 = -2;
                    return rangeᴛ1.Break();
                }
                result = append(result, y);
                return rangeᴛ1.Continue();
            });
            rangeᴛ1.Exit();
            if (nextᴛ1 == -2) {
                nextᴛ1 = 0;
                goto B;
            }
            result = append(result, x);
        }
B:
        result = append(result, (nint)999);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    return (result, err);
}

public static void TestGotoB(ж<T> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    slice<nint> result = default;
    slice<nint> expect = slice<nint>([-1, 1, 2, 999, -10]);
    slice<nint> expectX = slice<nint>([-1, 1, 2, -10]);
    any err = default;

    (result, err) = testGotoB1(ref (Ꮡt).DerefOrNull());
    if (!slices.Equal<slice<nint>, nint>(expect, result)) {
        t.Errorf("Expected %v, got %v", expect, result);
    }
    if (err != nil) {
        t.Errorf("Unexpected error %v", err);
    }

    (result, err) = testGotoB2(ref (Ꮡt).DerefOrNull());
    if (!slices.Equal<slice<nint>, nint>(expectX, result)) {
        t.Errorf("Expected %v, got %v", expectX, result);
    }
    if (err == nil) {
        t.Errorf("Missing expected error");
    } else {
        if (matchError(err, RERR_DONE)) {
            t.Logf("Saw expected panic '%v'", err);
        } else {
            t.Errorf("Saw wrong panic '%v'", err);
        }
    }

    (result, err) = testGotoB3(ref (Ꮡt).DerefOrNull());
    if (!slices.Equal<slice<nint>, nint>(expectX, result)) {
        t.Errorf("Expected %v, got %v", expectX, result);
    }
    if (err == nil) {
        t.Errorf("Missing expected error");
    } else {
        matchErrorHelper(Ꮡt, err, RERR_DONE);
    }
}

internal static Seq<T> once<T>(T x) {
    x = x.ΔCopy();

    return [GoFunc("once[...].func1")] (Func<T, bool> yield) => {
        yield(x);
    };
}

internal static Seq<T> terrify<T>(@string s, Seq<T> forall) {
    return [GoFunc("terrify[...].func1")] (Func<T, bool> yield) => {
        forall([GoFunc("terrify[...].func1.1")] (T v) => {
            if (!yield(v)) {
                throw panic(s);
            }
            return true;
        });
    };
}

internal static void use<T>(T _) {
}

internal static @string f() {
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("f.func1")] () => {
            recover();
        }, ref ᒐ);
        defer(ᴛ1 => throw panic(ᴛ1), (@string)"f panic", ref ᒐ);
        foreach (var (_, s) in range(slice<@string>(["f return"]))) {
            return s;
        }
        return "f not reached";
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); return default; }
    finally { ᒐ.Run(); }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string gReturnˢ = "g return"u8;

internal static @string g() {
    @string retᴛ1 = default;
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("g.func1")] () => {
            recover();
        }, ref ᒐ);
        // for s := range terrify("g panic", once("g return"))
        var seqᴛ1 = terrify<@string>("g panic", once<@string>(gReturnˢ));
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([GoFunc("g-range1")] (@string s) => {
            rangeᴛ1.Enter();
            retᴛ1 = s;
            nextᴛ1 = -1;
            return rangeᴛ1.Break();
        });
        rangeᴛ1.Exit();
        if (nextᴛ1 == -1) {
            return retᴛ1;
        }
        return "g not reached";
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); return retᴛ1; }
    finally { ᒐ.Run(); }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string hReturnˢ = "h return"u8;

internal static @string /*hashS*/ h() {
    @string hashS = default;
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("h.func1")] () => {
            recover();
        }, ref ᒐ);
        // for s := range terrify("h panic", once("h return"))
        var seqᴛ1 = terrify<@string>("h panic", once<@string>(hReturnˢ));
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([GoFunc("h-range1")] (@string s) => {
            rangeᴛ1.Enter();
            @string hashSΔ1 = s;
            use(hashSΔ1);
            hashS = s;
            nextᴛ1 = -1;
            return rangeᴛ1.Break();
        });
        rangeᴛ1.Exit();
        if (nextᴛ1 == -1) {
            goto ᒐdone;
        }
        hashS = "h not reached";
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    ᒐdone: return hashS;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string jReturnˢ = "j return"u8;

internal static @string /*hashS*/ j() {
    @string hashS = default;
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("j.func1")] () => {
            recover();
        }, ref ᒐ);
        // for s := range terrify("j panic", once("j return"))
        var seqᴛ1 = terrify<@string>("j panic", once<@string>(jReturnˢ));
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([GoFunc("j-range1")] (@string s) => {
            rangeᴛ1.Enter();
            hashS = s;
            nextᴛ1 = -1;
            return rangeᴛ1.Break();
        });
        rangeᴛ1.Exit();
        if (nextᴛ1 == -1) {
            goto ᒐdone;
        }
        hashS = "j not reached";
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    ᒐdone: return hashS;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string kReturnˢ = "k return"u8;

internal static @string /*hashS*/ k() {
    @string hashS = default;
    GoFrame ᒐ = default;
    try {
        [GoFunc("k.func1")] void _return(@string s) {
            hashS = s;
        }

        defer([GoFunc("k.func2")] () => {
            recover();
        }, ref ᒐ);
        // for s := range terrify("k panic", once("k return"))
        var seqᴛ1 = terrify<@string>("k panic", once<@string>(kReturnˢ));
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        var _returnʗ1 = _return;
        seqᴛ1([GoFunc("k-range1")] (@string s) => {
            rangeᴛ1.Enter();
            _returnʗ1(s);
            nextᴛ1 = -1;
            return rangeᴛ1.Break();
        });
        rangeᴛ1.Exit();
        if (nextᴛ1 == -1) {
            goto ᒐdone;
        }
        hashS = "k not reached";
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    ᒐdone: return hashS;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string mReturnˢ = "m return"u8;

internal static @string /*hashS*/ m() {
    @string hashS = default;
    GoFrame ᒐ = default;
    try {
        [GoFunc("m.func1")] void _return(@string s) {
            hashS = s;
        }

        defer([GoFunc("m.func2")] () => {
            recover();
        }, ref ᒐ);
        // range over func on a coroutine: defer in body
        foreach (var s in range<@string>(terrify<@string>("m panic", once<@string>(mReturnˢ)).Invoke)) {
            var _returnʗ1 = _return;
            defer(_returnʗ1, s, ref ᒐ);
            hashS = s + ", but should be replaced in a defer"u8; goto ᒐdone;
        }
        hashS = "m not reached";
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    ᒐdone: return hashS;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string nReturnˢ = "n return"u8;

internal static @string n() {
    @string retᴛ2 = default;
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("n.func1")] () => {
            recover();
        }, ref ᒐ);
        // for s := range terrify("n panic", once("n return"))
        var seqᴛ1 = terrify<@string>("n panic", once<@string>(nReturnˢ));
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ2 = default;
        seqᴛ1([GoFunc("n-range1")] (@string s) => {
            rangeᴛ1.Enter();
            retᴛ2 = s + func([GoFunc("n.func2")] @string (@string sΔ1) => {
                @string retᴛ1 = default;
                GoFrame ᒐ = default;
                try {
                    defer([GoFunc("n.func2.1")] () => {
                        recover();
                    }, ref ᒐ);
                    // for s := range terrify("n closure panic", once(s))
                    var seqᴛ2 = terrify<@string>("n closure panic", once<@string>(sΔ1));
                    var rangeᴛ2 = new golib.RangeFuncState();
                    nint nextᴛ1 = default;
                    seqᴛ2([GoFunc("n.func2-range1")] (@string sΔ2) => {
                        rangeᴛ2.Enter();
                        retᴛ1 = sΔ2;
                        nextᴛ1 = -1;
                        return rangeᴛ2.Break();
                    });
                    rangeᴛ2.Exit();
                    if (nextᴛ1 == -1) {
                        return retᴛ1;
                    }
                    return "n closure not reached";
                }
                catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); return retᴛ1; }
                finally { ᒐ.Run(); }
            })(" and n closure return");
            nextᴛ2 = -1;
            return rangeᴛ1.Break();
        });
        rangeᴛ1.Exit();
        if (nextᴛ2 == -1) {
            return retᴛ2;
        }
        return "n not reached";
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); return retᴛ2; }
    finally { ᒐ.Run(); }
}

partial struct terrifyTestCase {
    internal Func<@string> f;
    internal @string e;
}

public static void TestPanicReturns(ж<T> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    var tcs = slice<terrifyTestCase>([
        new(f, "f return"),
        new(g, "g return"),
        new(h, "h return"),
        new(k, "k return"),
        new(j, "j return"),
        new(m, "m return"),
        new(n, "n return and n closure return")
    ]);

    foreach (var (_, tc) in range(tcs)) {
        @string got = tc.f();
        if (got != tc.e) {
            t.Errorf("Got %s expected %s", got, tc.e);
        } else {
            t.Logf("Got expected %s", got);
        }
    }
}

internal static Seq<T> twice<T>(T x, T y) {
    x = x.ΔCopy();
    y = y.ΔCopy();

    return [GoFunc("twice[...].func1")] (Func<T, bool> yield) => {
        ref var p = ref heap<any>(out var Ꮡp);
        var done = false;
        func([GoFunc("twice[...].func1.1")] () => {
            GoFrame ᒐ = default;
            try {
                defer([GoFunc("twice[...].func1.1.1")] () => {
                    Ꮡp.ValueSlot = recover();
                }, ref ᒐ);
                done = !yield(x);
            }
            catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
            finally { ᒐ.Run(); }
        })();
        if (done) {
            return;
        }
        yield(y);
        if (Ꮡp.ValueSlot != nil) {
            throw panic(Ꮡp.ValueSlot);
        }
    };
}

public static void TestRunBodyAfterPanic(ж<T> t) {
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("TestRunBodyAfterPanic.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, RERR_PANIC)) {
                    t.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    t.Value.Errorf("Saw wrong panic '%v'", r);
                }
            } else {
                t.Value.Errorf("Wanted to see a failure, result");
            }
        }, ref ᒐ);
        // for x := range twice(0, 1)
        var seqᴛ1 = twice<nint>(0, 1);
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("TestRunBodyAfterPanic-range1")] (nint x) => {
            rangeᴛ1.Enter();
            if (x == 0) {
                throw panic("x is zero");
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestRunBodyAfterPanicCheck(ж<T> t) {
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("TestRunBodyAfterPanicCheck.func1")] () => {
            var r = recover(); if (r != nil) {
                if (matchError(r, CERR_PANIC)) {
                    t.Value.Logf("Saw expected panic '%v'", r);
                } else {
                    t.Value.Errorf("Saw wrong panic '%v'", r);
                }
            } else {
                t.Value.Errorf("Wanted to see a failure, result");
            }
        }, ref ᒐ);
        // for x := range Check(twice(0, 1))
        var seqᴛ1 = Check<nint>(twice<nint>(0, 1));
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("TestRunBodyAfterPanicCheck-range1")] (nint x) => {
            rangeᴛ1.Enter();
            if (x == 0) {
                throw panic("x is zero");
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static void TestTwoLevelReturn(ж<T> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    [GoFunc("TestTwoLevelReturn.func1")] nint f() {
        nint retᴛ1 = default;
        // for a := range twice(0, 1)
        var seqᴛ1 = twice<nint>(0, 1);
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([GoFunc("TestTwoLevelReturn.func1-range1")] (nint a) => {
            rangeᴛ1.Enter();
            // for b := range twice(0, 2)
            var seqᴛ2 = twice<nint>(0, 2);
            var rangeᴛ2 = new golib.RangeFuncState();
            seqᴛ2([GoFunc("TestTwoLevelReturn.func1-range2")] (nint b) => {
                rangeᴛ2.Enter();
                nint x = a + b;
                Ꮡt.Value.Logf("x=%d", x);
                if (x == 3) {
                    retᴛ1 = x;
                    nextᴛ1 = -1;
                    return rangeᴛ2.Break();
                }
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            if (nextᴛ1 == -1) {
                return rangeᴛ1.Break();
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        if (nextᴛ1 == -1) {
            return retᴛ1;
        }
        return -1;
    }
    nint y = f();
    if (y != 3) {
        t.Errorf("Expected y=3, got y=%d\n", y);
    }
}

public static void TestTwoLevelReturnCheck(ж<T> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    [GoFunc("TestTwoLevelReturnCheck.func1")] nint f() {
        nint retᴛ1 = default;
        // for a := range Check(twice(0, 1))
        var seqᴛ1 = Check<nint>(twice<nint>(0, 1));
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([GoFunc("TestTwoLevelReturnCheck.func1-range1")] (nint a) => {
            rangeᴛ1.Enter();
            // for b := range Check(twice(0, 2))
            var seqᴛ2 = Check<nint>(twice<nint>(0, 2));
            var rangeᴛ2 = new golib.RangeFuncState();
            seqᴛ2([GoFunc("TestTwoLevelReturnCheck.func1-range2")] (nint b) => {
                rangeᴛ2.Enter();
                nint x = a + b;
                Ꮡt.Value.Logf("a=%d, b=%d, x=%d", a, b, x);
                if (x == 3) {
                    retᴛ1 = x;
                    nextᴛ1 = -1;
                    return rangeᴛ2.Break();
                }
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            if (nextᴛ1 == -1) {
                return rangeᴛ1.Break();
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        if (nextᴛ1 == -1) {
            return retᴛ1;
        }
        return -1;
    }
    nint y = f();
    if (y != 3) {
        t.Errorf("Expected y=3, got y=%d\n", y);
    }
}

public static @string Bug70035(slice<@string> s1, slice<@string> s2, slice<@string> s3) {
    @string c1 = default;
    // for v1 := range slices.Values(s1)
    var seqᴛ1 = slices.Values<slice<@string>, @string>(s1);
    var rangeᴛ1 = new golib.RangeFuncState();
    var s2ʗ1 = s2;
    var s3ʗ1 = s3;
    seqᴛ1([GoFunc("Bug70035-range1")] (@string v1) => {
        rangeᴛ1.Enter();
        @string c2 = default;
        // for v2 := range slices.Values(s2)
        var seqᴛ2 = slices.Values<slice<@string>, @string>(s2ʗ1);
        var rangeᴛ2 = new golib.RangeFuncState();
        var s3ʗ2 = s3ʗ1;
        seqᴛ2([GoFunc("Bug70035-range2")] (@string v2) => {
            rangeᴛ2.Enter();
            @string c3 = default;
            // for v3 := range slices.Values(s3)
            var seqᴛ3 = slices.Values<slice<@string>, @string>(s3ʗ2);
            var rangeᴛ3 = new golib.RangeFuncState();
            seqᴛ3([GoFunc("Bug70035-range3")] (@string v3) => {
                rangeᴛ3.Enter();
                c3 = c3 + v3;
                return rangeᴛ3.Continue();
            });
            rangeᴛ3.Exit();
            c2 = c2 + v2 + c3;
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
        c1 = c1 + v1 + c2;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return c1;
}

public static void Test70035(ж<T> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    @string got = Bug70035(["1", "2", "3"], ["a", "b", "c"], ["A", "B", "C"]);
    @string want = "1aABCbABCcABC2aABCbABCcABC3aABCbABCcABC";
    if (got != want) {
        t.Errorf("got %v, want %v", got, want);
    }
}

} // end main_package

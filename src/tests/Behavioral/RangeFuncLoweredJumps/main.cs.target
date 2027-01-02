namespace go;

using fmt = fmt_package;
using iter = iter_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static iter.Seq<nint> count(nint n) {
    var seq = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("count.func1")] (Func<nint, bool> yield) => {
        for (nint i = 0; i < n; i++) {
            if (!yield(i)) {
                return;
            }
        }
    };
    return (seq is {} fnᴛ1 ? new iter.Seq<nint>(fnᴛ1) : null);
}

internal static partial slice<nint> breakOuter(nint n) {
    ref var seen = ref heap<slice<nint>>(out var Ꮡseen);
    // Outer: for i := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("breakOuter-range1")] (nint i) => {
        rangeᴛ1.Enter();
        // for j := range count(n)
        var seqᴛ2 = count(n);
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("breakOuter-range2")] (nint j) => {
            rangeᴛ2.Enter();
            if (i + j == 3) {
                nextᴛ1 = 2;
                return rangeᴛ2.Break();
            }
            Ꮡseen.ValueSlot = append(Ꮡseen.ValueSlot, i * 10 + j);
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
        if (nextᴛ1 == 2) {
            nextᴛ1 = 0;
            return rangeᴛ1.Break();
        }
        Ꮡseen.ValueSlot = append(Ꮡseen.ValueSlot, -i);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return seen;
}

internal static partial slice<nint> continueOuter(nint n) {
    ref var seen = ref heap<slice<nint>>(out var Ꮡseen);
    // Outer: for i := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("continueOuter-range1")] (nint i) => {
        rangeᴛ1.Enter();
        // for j := range count(n)
        var seqᴛ2 = count(n);
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("continueOuter-range2")] (nint j) => {
            rangeᴛ2.Enter();
            if (j > i) {
                nextᴛ1 = 1;
                return rangeᴛ2.Break();
            }
            Ꮡseen.ValueSlot = append(Ꮡseen.ValueSlot, i * 10 + j);
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
        if (nextᴛ1 == 1) {
            nextᴛ1 = 0;
            return rangeᴛ1.Continue();
        }
        Ꮡseen.ValueSlot = append(Ꮡseen.ValueSlot, -i);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return seen;
}

internal static partial slice<nint> threeDeep(nint n) {
    ref var seen = ref heap<slice<nint>>(out var Ꮡseen);
    // A: for a := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("threeDeep-range1")] (nint a) => {
        rangeᴛ1.Enter();
        // B: for b := range count(n)
        var seqᴛ2 = count(n);
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([MethodImpl(MethodImplOptions.NoInlining), GoFunc("threeDeep-range2")] (nint b) => {
            rangeᴛ2.Enter();
            // C: for c := range count(n)
            var seqᴛ3 = count(n);
            var rangeᴛ3 = new golib.RangeFuncState();
            seqᴛ3([GoFunc("threeDeep-range3")] (nint c) => {
                rangeᴛ3.Enter();
                switch (ᐧ) {
                case {} when a == 2 && b == 1: {
                    nextᴛ1 = 2;
                    return rangeᴛ3.Break();
                }
                case {} when c == 1 && b == 0: {
                    nextᴛ1 = 3;
                    return rangeᴛ3.Break();
                }
                case {} when a == 1 && c == 2: {
                    nextᴛ1 = 1;
                    return rangeᴛ3.Break();
                }}

                for (nint k = 0; k < 3; k++) {
                    if (k == 1 && c == 2) {
                        return rangeᴛ3.Break();
                    }
                    if (k == 2 && c == 0) {
                        return rangeᴛ3.Continue();
                    }
                }
                Ꮡseen.ValueSlot = append(Ꮡseen.ValueSlot, a * 100 + b * 10 + c);
                return rangeᴛ3.Continue();
            });
            rangeᴛ3.Exit();
            if (nextᴛ1 == 3) {
                nextᴛ1 = 0;
                return rangeᴛ2.Continue();
            }
            if (nextᴛ1 > 0) {
                return rangeᴛ2.Break();
            }
            Ꮡseen.ValueSlot = append(Ꮡseen.ValueSlot, -(a * 10 + b));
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
        Ꮡseen.ValueSlot = append(Ꮡseen.ValueSlot, -1000 - a);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return seen;
}

internal static partial @string /*found*/ gotoOut(nint n) {
    @string found = default;

    // for i := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("gotoOut-range1")] (nint i) => {
        rangeᴛ1.Enter();
        // for j := range count(n)
        var seqᴛ2 = count(n);
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("gotoOut-range2")] (nint j) => {
            rangeᴛ2.Enter();
            if (i * j == 6) {
                found = fmt.Sprint(i, "x", j);
                nextᴛ1 = -2;
                return rangeᴛ2.Break();
            }
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
        if (nextᴛ1 < 0) {
            return rangeᴛ1.Break();
        }
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (nextᴛ1 == -2) {
        nextᴛ1 = 0;
        goto Done;
    }
    found = "none";
Done:
    return found + "!"u8;
}

internal static partial slice<nint> gotoBack(nint n) {
    ref var seen = ref heap<slice<nint>>(out var Ꮡseen);
    nint rounds = 0;
Top:
    seen = append(seen, (nint)(-1));
    // for i := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("gotoBack-range1")] (nint i) => {
        rangeᴛ1.Enter();
        // for j := range count(n)
        var seqᴛ2 = count(n);
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("gotoBack-range2")] (nint j) => {
            rangeᴛ2.Enter();
            Ꮡseen.ValueSlot = append(Ꮡseen.ValueSlot, i * 10 + j);
            if (rounds < 2 && j == 1) {
                rounds++;
                nextᴛ1 = -2;
                return rangeᴛ2.Break();
            }
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
        if (nextᴛ1 < 0) {
            return rangeᴛ1.Break();
        }
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (nextᴛ1 == -2) {
        nextᴛ1 = 0;
        goto Top;
    }
    return seen;
}

internal static partial slice<nint> restart(nint n) {
    ref var seen = ref heap<slice<nint>>(out var Ꮡseen);
    nint rounds = 0;
Again:
    {
        // for i := range count(n)
        var seqᴛ1 = count(n);
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([GoFunc("restart-range1")] (nint i) => {
            rangeᴛ1.Enter();
            Ꮡseen.ValueSlot = append(Ꮡseen.ValueSlot, i);
            if (i == 1 && rounds < 2) {
                rounds++;
                nextᴛ1 = -2;
                return rangeᴛ1.Break();
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        if (nextᴛ1 == -2) {
            nextᴛ1 = 0;
            goto Again;
        }
    }

    return seen;
}

internal static partial slice<nint> plainLoops(nint n) {
    ref var seen = ref heap<slice<nint>>(out var Ꮡseen);
Rows:
    for (nint rowᴛ1 = 0; rowᴛ1 < n; rowᴛ1++) {
        var row = rowᴛ1;
Cols:
        foreach (var col in range(n)) {
            // for v := range count(n)
            var seqᴛ1 = count(n);
            var rangeᴛ1 = new golib.RangeFuncState();
            nint nextᴛ1 = default;
            seqᴛ1([GoFunc("plainLoops-range1")] (nint v) => {
                rangeᴛ1.Enter();
                if (v == 2) {
                    nextᴛ1 = -6;
                    return rangeᴛ1.Break();
                }
                if (row == 1 && col == 1) {
                    nextᴛ1 = -3;
                    return rangeᴛ1.Break();
                }
                if (row == 3) {
                    nextᴛ1 = -4;
                    return rangeᴛ1.Break();
                }
                Ꮡseen.ValueSlot = append(Ꮡseen.ValueSlot, row * 100 + col * 10 + v);
                return rangeᴛ1.Continue();
            });
            rangeᴛ1.Exit();
            if (nextᴛ1 == -6) {
                nextᴛ1 = 0;
                goto continue_Cols;
            }
            if (nextᴛ1 == -3) {
                nextᴛ1 = 0;
                goto continue_Rows;
            }
            if (nextᴛ1 == -4) {
                nextᴛ1 = 0;
                goto break_Rows;
            }
continue_Cols:;
        }
break_Cols:;
continue_Rows:;
    }
break_Rows:;
Pick:
    switch (n) {
    case 4: {
        // for v := range count(n)
        var seqᴛ2 = count(n);
        var rangeᴛ2 = new golib.RangeFuncState();
        nint nextᴛ2 = default;
        seqᴛ2([GoFunc("plainLoops-range2")] (nint v) => {
            rangeᴛ2.Enter();
            if (v == 2) {
                nextᴛ2 = -10;
                return rangeᴛ2.Break();
            }
            Ꮡseen.ValueSlot = append(Ꮡseen.ValueSlot, -v);
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
        if (nextᴛ2 == -10) {
            nextᴛ2 = 0;
            goto break_Pick;
        }
        seen = append(seen, (nint)(-100));
        break;
    }}

    break_Pick:;
    return seen;
}

internal static partial slice<nint> inBody(nint n) {
    ref var seen = ref heap<slice<nint>>(out var Ꮡseen);
    // for i := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("inBody-range1")] (nint i) => {
        rangeᴛ1.Enter();
Steps:
        for (nint stepᴛ1 = 0; stepᴛ1 < n; stepᴛ1++) {
            var step = stepᴛ1;
            // for j := range count(n)
            var seqᴛ2 = count(n);
            var rangeᴛ2 = new golib.RangeFuncState();
            seqᴛ2([GoFunc("inBody-range2")] (nint j) => {
                rangeᴛ2.Enter();
                if (j == step) {
                    nextᴛ1 = -3;
                    return rangeᴛ2.Break();
                }
                if (i == 2) {
                    nextᴛ1 = -4;
                    return rangeᴛ2.Break();
                }
                if (i == 1 && j == 2) {
                    nextᴛ1 = -5;
                    return rangeᴛ2.Break();
                }
                Ꮡseen.ValueSlot = append(Ꮡseen.ValueSlot, i * 100 + step * 10 + j);
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            if (nextᴛ1 == -3) {
                nextᴛ1 = 0;
                goto continue_Steps;
            }
            if (nextᴛ1 == -4) {
                nextᴛ1 = 0;
                goto break_Steps;
            }
            if (nextᴛ1 == -5) {
                nextᴛ1 = 0;
                goto Next;
            }
continue_Steps:;
        }
break_Steps:;
        Ꮡseen.ValueSlot = append(Ꮡseen.ValueSlot, -i);
Next:;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return seen;
}

internal static partial slice<nint> local(nint n) {
    ref var seen = ref heap<slice<nint>>(out var Ꮡseen);
    // for i := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("local-range1")] (nint i) => {
        rangeᴛ1.Enter();
Inner:
        for (nint k = 0; k < n; k++) {
            for (nint m = 0; m < n; m++) {
                if (m == 1) {
                    goto continue_Inner;
                }
                if (k == 2) {
                    goto break_Inner;
                }
                Ꮡseen.ValueSlot = append(Ꮡseen.ValueSlot, i * 100 + k * 10 + m);
            }
continue_Inner:;
        }
break_Inner:;
        if (i == 1) {
            goto Skip;
        }
        Ꮡseen.ValueSlot = append(Ꮡseen.ValueSlot, -i);
Skip:;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return seen;
}

internal static partial (nint, @string) mixed(nint n, nint stop) {
    nint retᴛ1 = default;
    @string retᴛ2 = default;
    nint total = 0;
    // Outer: for i := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("mixed-range1")] (nint i) => {
        rangeᴛ1.Enter();
        // for j := range count(n)
        var seqᴛ2 = count(n);
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("mixed-range2")] (nint j) => {
            rangeᴛ2.Enter();
            if (i + j == stop) {
                (retᴛ1, retᴛ2) = (total, "returned");
                nextᴛ1 = -1;
                return rangeᴛ2.Break();
            }
            if (j == 2) {
                nextᴛ1 = 1;
                return rangeᴛ2.Break();
            }
            if (i == 3) {
                nextᴛ1 = -5;
                return rangeᴛ2.Break();
            }
            if (i == 3) {
                nextᴛ1 = -5;
                return rangeᴛ2.Break();
            }
            total += i + j;
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
        if (nextᴛ1 < 0) {
            return rangeᴛ1.Break();
        }
        if (nextᴛ1 == 1) {
            nextᴛ1 = 0;
            return rangeᴛ1.Continue();
        }
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (nextᴛ1 == -5) {
        nextᴛ1 = 0;
        goto Out;
    }
    if (nextᴛ1 == -1) {
        return (retᴛ1, retᴛ2);
    }
    return (total, "ended");
Out:
    return (total, "jumped");
}

internal static partial slice<nint> /*seen*/ keptOuter(nint n) { slice<nint> seen = default; GoFrame ᒐ = default; try {
Outer:
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var i in range<nint>(count(n).Invoke, loopᴛ1)) {
        defer([GoFunc("keptOuter.func1")] () => {
            seen = append(seen, -100 - i);
        }, ref ᒐ);
        // for j := range count(n)
        var seqᴛ1 = count(n);
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([GoFunc("keptOuter-range2")] (nint j) => {
            rangeᴛ1.Enter();
            if (j > i) {
                nextᴛ1 = -3;
                return rangeᴛ1.Break();
            }
            if (i == 2) {
                nextᴛ1 = -4;
                return rangeᴛ1.Break();
            }
            seen = append(seen, i * 10 + j);
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        if (nextᴛ1 == -3) {
            nextᴛ1 = 0;
            goto continue_Outer;
        }
        if (nextᴛ1 == -4) {
            nextᴛ1 = 0;
            goto break_Outer;
        }
        seen = append(seen, -i);
continue_Outer:;
    }
break_Outer:; } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    seen = append(seen, (nint)1000);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return seen; }

internal static partial slice<nint> /*seen*/ keptInner(nint n, nint mode) {
    slice<nint> seen = default;

    // Outer: for i := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([GoFunc("keptInner-range1")] (nint i) => {
        rangeᴛ1.Enter();
        var loopᴛ1 = new golib.RangeFuncLoop();
        try { foreach (var j in range([MethodImpl(MethodImplOptions.NoInlining), GoFunc("keptInner.func1")] (Func<nint, bool> yield) => { GoFrame ᒐ = default; try {
            defer([GoFunc("keptInner.func1.1")] () => {
                seen = append(seen, -50 - i);
            }, ref ᒐ);
            for (nint jΔ1 = 0; jΔ1 < n; jΔ1++) {
                if (!yield(jΔ1)) {
                    return;
                }
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, loopᴛ1)) {
            if (j == 1 && mode == 0) {
                return rangeᴛ1.Continue();
            }
            if (j == 1 && i == 1 && mode == 1) {
                return rangeᴛ1.Break();
            }
            if (j == 1 && i == 1 && mode == 2) {
                nextᴛ1 = -5;
                return rangeᴛ1.Break();
            }
            seen = append(seen, i * 10 + j);
        } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
        seen = append(seen, -i);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (nextᴛ1 == -5) {
        nextᴛ1 = 0;
        goto Done;
    }
    seen = append(seen, (nint)1000);
Done:
    return seen;
}

internal static partial slice<nint> /*seen*/ threeMixed(nint n) {
    slice<nint> seen = default;

    // A: for a := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("threeMixed-range1")] (nint a) => {
        rangeᴛ1.Enter();
B:
        var loopᴛ1 = new golib.RangeFuncLoop();
        try { foreach (var b in range([MethodImpl(MethodImplOptions.NoInlining), GoFunc("threeMixed.func1")] (Func<nint, bool> yield) => { GoFrame ᒐ = default; try {
            defer([GoFunc("threeMixed.func1.1")] () => {
                seen = append(seen, -500 - a);
            }, ref ᒐ);
            for (nint bΔ1 = 0; bΔ1 < n; bΔ1++) {
                if (!yield(bΔ1)) {
                    return;
                }
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, loopᴛ1)) {
            // for c := range count(n)
            var seqᴛ2 = count(n);
            var rangeᴛ2 = new golib.RangeFuncState();
            seqᴛ2([GoFunc("threeMixed-range3")] (nint c) => {
                rangeᴛ2.Enter();
                nint at = a * 100 + b * 10 + c;
                if (at == 1) {
                    nextᴛ1 = -6;
                    return rangeᴛ2.Break();
                }
                if (at == 12) {
                    nextᴛ1 = -7;
                    return rangeᴛ2.Break();
                }
                if (at == 101) {
                    nextᴛ1 = 1;
                    return rangeᴛ2.Break();
                }
                if (at == 210) {
                    nextᴛ1 = 2;
                    return rangeᴛ2.Break();
                }
                seen = append(seen, at);
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            if (nextᴛ1 == -6) {
                nextᴛ1 = 0;
                goto continue_B;
            }
            if (nextᴛ1 == -7) {
                nextᴛ1 = 0;
                goto break_B;
            }
            if (nextᴛ1 == 1) {
                nextᴛ1 = 0;
                return rangeᴛ1.Continue();
            }
            if (nextᴛ1 == 2) {
                nextᴛ1 = 0;
                return rangeᴛ1.Break();
            }
            seen = append(seen, -(a * 10 + b));
continue_B:;
        }
break_B:; } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
        seen = append(seen, -1000 - a);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return seen;
}

internal static partial slice<nint> /*seen*/ both(nint n) {
    slice<nint> seen = default;

    nint rounds = 0;
Again:
    {
        // for i := range count(n)
        var seqᴛ1 = count(n);
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("both-range1")] (nint i) => {
            rangeᴛ1.Enter();
            // for j := range count(n)
            var seqᴛ2 = count(n);
            var rangeᴛ2 = new golib.RangeFuncState();
            seqᴛ2([GoFunc("both-range2")] (nint j) => {
                rangeᴛ2.Enter();
                if (j == 1) {
                    nextᴛ1 = 1;
                    return rangeᴛ2.Break();
                }
                if (i == 2 && rounds < 1) {
                    rounds++;
                    nextᴛ1 = -2;
                    return rangeᴛ2.Break();
                }
                seen = append(seen, i * 10 + j);
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            if (nextᴛ1 < 0) {
                return rangeᴛ1.Break();
            }
            if (nextᴛ1 == 1) {
                nextᴛ1 = 0;
                return rangeᴛ1.Continue();
            }
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        if (nextᴛ1 == -2) {
            nextᴛ1 = 0;
            goto Again;
        }
    }

    return seen;
}

internal static partial slice<nint> /*seen*/ innerAgain(nint n) {
    slice<nint> seen = default;

    nint rounds = 0;
    // for i := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("innerAgain-range1")] (nint i) => {
        rangeᴛ1.Enter();
Inner:
        {
            // for j := range count(n)
            var seqᴛ2 = count(n);
            var rangeᴛ2 = new golib.RangeFuncState();
            seqᴛ2([MethodImpl(MethodImplOptions.NoInlining), GoFunc("innerAgain-range2")] (nint j) => {
                rangeᴛ2.Enter();
                // for k := range count(2)
                var seqᴛ3 = count(2);
                var rangeᴛ3 = new golib.RangeFuncState();
                seqᴛ3([GoFunc("innerAgain-range3")] (nint k) => {
                    rangeᴛ3.Enter();
                    seen = append(seen, i * 100 + j * 10 + k);
                    if (j == 1 && k == 1 && rounds < 2) {
                        rounds++;
                        nextᴛ1 = -2;
                        return rangeᴛ3.Break();
                    }
                    return rangeᴛ3.Continue();
                });
                rangeᴛ3.Exit();
                if (nextᴛ1 < 0) {
                    return rangeᴛ2.Break();
                }
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            if (nextᴛ1 == -2) {
                nextᴛ1 = 0;
                goto Inner;
            }
        }

        seen = append(seen, -i);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return seen;
}

internal static void main() {
    fmt.Println(breakOuter(4));
    fmt.Println(continueOuter(3));
    fmt.Println(threeDeep(3));
    fmt.Println(gotoOut(5), gotoOut(2));
    fmt.Println(gotoBack(2));
    fmt.Println(restart(3));
    fmt.Println(plainLoops(4));
    fmt.Println(plainLoops(3));
    fmt.Println(inBody(3));
    fmt.Println(local(3));
    var (ᴛ1, ᴛ2) = mixed(5, 99);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = mixed(5, 3);
    fmt.Println(ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6) = mixed(2, 99);
    fmt.Println(ᴛ5, ᴛ6);
    fmt.Println(keptOuter(3));
    fmt.Println(keptInner(3, 0));
    fmt.Println(keptInner(3, 1));
    fmt.Println(keptInner(3, 2));
    fmt.Println(threeMixed(3));
    fmt.Println(both(3));
    fmt.Println(innerAgain(2));
}

} // end main_package

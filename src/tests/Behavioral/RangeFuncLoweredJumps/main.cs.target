namespace go;

using fmt = fmt_package;
using iter = iter_package;

partial class main_package {

internal static iter.Seq<nint> count(nint n) {
    return [GoFunc("count.func1")] (Func<nint, bool> yield) => {
        for (nint i = 0; i < n; i++) {
            if (!yield(i)) {
                return;
            }
        }
    };
}

internal static slice<nint> breakOuter(nint n) {
    ref var seen = ref heap<slice<nint>>(out var Ꮡseen);
    // Outer: for i := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([GoFunc("breakOuter-range1")] (nint i) => {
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

internal static slice<nint> continueOuter(nint n) {
    ref var seen = ref heap<slice<nint>>(out var Ꮡseen);
    // Outer: for i := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([GoFunc("continueOuter-range1")] (nint i) => {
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

internal static slice<nint> threeDeep(nint n) {
    ref var seen = ref heap<slice<nint>>(out var Ꮡseen);
    // A: for a := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([GoFunc("threeDeep-range1")] (nint a) => {
        rangeᴛ1.Enter();
        // B: for b := range count(n)
        var seqᴛ2 = count(n);
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("threeDeep-range2")] (nint b) => {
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

internal static @string /*found*/ gotoOut(nint n) {
    @string found = default;

    // for i := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([GoFunc("gotoOut-range1")] (nint i) => {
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

internal static slice<nint> gotoBack(nint n) {
    ref var seen = ref heap<slice<nint>>(out var Ꮡseen);
    nint rounds = 0;
Top:
    seen = append(seen, (nint)(-1));
    // for i := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([GoFunc("gotoBack-range1")] (nint i) => {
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

internal static slice<nint> restart(nint n) {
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

internal static slice<nint> plainLoops(nint n) {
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

internal static slice<nint> inBody(nint n) {
    ref var seen = ref heap<slice<nint>>(out var Ꮡseen);
    // for i := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([GoFunc("inBody-range1")] (nint i) => {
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

internal static slice<nint> local(nint n) {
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

internal static (nint, @string) mixed(nint n, nint stop) {
    nint retᴛ1 = default;
    @string retᴛ2 = default;
    nint total = 0;
    // Outer: for i := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([GoFunc("mixed-range1")] (nint i) => {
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
}

} // end main_package

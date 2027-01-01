namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct assigned {
    internal nint n;
    internal map<@string, nint> m;
}

internal static partial void goesOn(Func<nint, bool> yield) {
    yield(1);
    yield(2);
    yield(3);
}

internal static partial void twiceTwo(Func<nint, @string, bool> yield) {
    yield(1, "a");
    yield(2, "b");
}

internal static Func<nint, bool> savedYield;

internal static partial void keepYield(Func<nint, bool> yield) {
    savedYield = yield;
    yield(1);
}

internal static partial void swallows(Func<nint, bool> yield) { GoFrame ᒐ = default; try {
    defer([GoFunc("swallows.func1")] () => {
        recover();
    }, ref ᒐ);
    yield(4);
    yield(5);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void attempt(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("attempt.func1")] () => {
        fmt.Println(name, "->", recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static @string keyOf(@string s) {
    fmt.Print(s, " ");
    return "k";
}

internal static void assignsBeforeTheCheck() {
    nint x = default;
    @string s = default;
    var t = Ꮡ(new assigned(m: new map<@string, nint>{}));
    var a = slice<nint>([0, 0]);
    attempt("break", [GoFunc("assignsBeforeTheCheck.func1")] () => {
        // for x = range goesOn
        var rangeᴛ1 = new golib.RangeFuncState();
        goesOn([GoFunc("assignsBeforeTheCheck.func1-range1")] (nint pᴛ1) => {
            x = pᴛ1;
            rangeᴛ1.Enter();
            return rangeᴛ1.Break();
        });
        rangeᴛ1.Exit();
    });
    fmt.Println(x);
    attempt("break define", [GoFunc("assignsBeforeTheCheck.func2")] () => {
        // for y := range goesOn
        var rangeᴛ2 = new golib.RangeFuncState();
        goesOn([GoFunc("assignsBeforeTheCheck.func2-range1")] (nint y) => {
            rangeᴛ2.Enter();
            x = y * 10;
            return rangeᴛ2.Break();
        });
        rangeᴛ2.Exit();
    });
    fmt.Println(x);
    attempt("two", [GoFunc("assignsBeforeTheCheck.func3")] () => {
        // for x, s = range twiceTwo
        var rangeᴛ3 = new golib.RangeFuncState();
        twiceTwo([GoFunc("assignsBeforeTheCheck.func3-range1")] (nint pᴛ2, @string pᴛ3) => {
            x = pᴛ2;
            s = pᴛ3;
            rangeᴛ3.Enter();
            return rangeᴛ3.Break();
        });
        rangeᴛ3.Exit();
    });
    fmt.Println(x, s);
    attempt("blank", [GoFunc("assignsBeforeTheCheck.func4")] () => {
        // for _, s = range twiceTwo
        var rangeᴛ4 = new golib.RangeFuncState();
        twiceTwo([GoFunc("assignsBeforeTheCheck.func4-range1")] (nint _, @string pᴛ4) => {
            s = pᴛ4;
            rangeᴛ4.Enter();
            s += "!"u8;
            return rangeᴛ4.Break();
        });
        rangeᴛ4.Exit();
    });
    fmt.Println(s);
    var tʗ1 = t;
    attempt("field", [GoFunc("assignsBeforeTheCheck.func5")] () => {
        // for t.n = range goesOn
        var rangeᴛ5 = new golib.RangeFuncState();
        var tʗ2 = tʗ1;
        goesOn([GoFunc("assignsBeforeTheCheck.func5-range1")] (nint pᴛ5) => {
            tʗ2.n = pᴛ5;
            rangeᴛ5.Enter();
            return rangeᴛ5.Break();
        });
        rangeᴛ5.Exit();
    });
    fmt.Println(t.n);
    var tʗ3 = t;
    attempt("map", [GoFunc("assignsBeforeTheCheck.func6")] () => {
        // for t.m[keyOf("key")] = range goesOn
        var rangeᴛ6 = new golib.RangeFuncState();
        var tʗ4 = tʗ3;
        goesOn([GoFunc("assignsBeforeTheCheck.func6-range1")] (nint pᴛ6) => {
            var evalᴛ1 = keyOf("key");
            tʗ4.m[evalᴛ1] = pᴛ6;
            rangeᴛ6.Enter();
            return rangeᴛ6.Break();
        });
        rangeᴛ6.Exit();
    });
    fmt.Println(t.m);
    var aʗ1 = a;
    attempt("element", [GoFunc("assignsBeforeTheCheck.func7")] () => {
        // for a[1] = range goesOn
        var rangeᴛ7 = new golib.RangeFuncState();
        var aʗ2 = aʗ1;
        goesOn([GoFunc("assignsBeforeTheCheck.func7-range1")] (nint pᴛ7) => {
            aʗ2[1] = pᴛ7;
            rangeᴛ7.Enter();
            return rangeᴛ7.Break();
        });
        rangeᴛ7.Exit();
    });
    fmt.Println(a);
    attempt("nil target", [GoFunc("assignsBeforeTheCheck.func8")] () => {
        ж<assigned> p = default;
        // for p.n = range goesOn
        var rangeᴛ8 = new golib.RangeFuncState();
        var pʗ1 = p;
        goesOn([GoFunc("assignsBeforeTheCheck.func8-range1")] (nint pᴛ8) => {
            pʗ1.n = pᴛ8;
            rangeᴛ8.Enter();
            return rangeᴛ8.Break();
        });
        rangeᴛ8.Exit();
    });
    attempt("late", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("assignsBeforeTheCheck.func9")] () => {
        // for x = range keepYield
        var rangeᴛ9 = new golib.RangeFuncState();
        keepYield([GoFunc("assignsBeforeTheCheck.func9-range1")] (nint pᴛ9) => {
            x = pᴛ9;
            rangeᴛ9.Enter();
            return rangeᴛ9.Continue();
        });
        rangeᴛ9.Exit();
        savedYield(9);
    });
    fmt.Println(x);
    attempt("return", [GoFunc("assignsBeforeTheCheck.func10")] () => {
        func([GoFunc("assignsBeforeTheCheck.func10.1")] nint () => {
            nint retᴛ1 = default;
            // for x = range goesOn
            var rangeᴛ10 = new golib.RangeFuncState();
            nint nextᴛ1 = default;
            goesOn([GoFunc("assignsBeforeTheCheck.func10.1-range1")] (nint pᴛ10) => {
                x = pᴛ10;
                rangeᴛ10.Enter();
                retᴛ1 = 5;
                nextᴛ1 = -1;
                return rangeᴛ10.Break();
            });
            rangeᴛ10.Exit();
            if (nextᴛ1 == -1) {
                return retᴛ1;
            }
            return 0;
        })();
    });
    fmt.Println(x);
    attempt("panic in body", [GoFunc("assignsBeforeTheCheck.func11")] () => {
        // for x = range swallows
        var rangeᴛ11 = new golib.RangeFuncState();
        swallows([GoFunc("assignsBeforeTheCheck.func11-range1")] (nint pᴛ11) => {
            x = pᴛ11;
            rangeᴛ11.Enter();
            throw panic("body");
        });
        rangeᴛ11.Exit();
    });
    fmt.Println(x);
    attempt("nested", [GoFunc("assignsBeforeTheCheck.func12")] () => { GoFrame ᒐ = default; try {
        nint y = default;
        defer([GoFunc("assignsBeforeTheCheck.func12.1")] () => {
            fmt.Println("y", y);
        }, ref ᒐ);
        // outer: for x = range goesOn
        var rangeᴛ12 = new golib.RangeFuncState();
        nint nextᴛ2 = default;
        goesOn([GoFunc("assignsBeforeTheCheck.func12-range1")] (nint pᴛ12) => {
            x = pᴛ12;
            rangeᴛ12.Enter();
            // for y = range goesOn
            var rangeᴛ13 = new golib.RangeFuncState();
            goesOn([GoFunc("assignsBeforeTheCheck.func12-range2")] (nint pᴛ13) => {
                y = pᴛ13;
                rangeᴛ13.Enter();
                nextᴛ2 = 2;
                return rangeᴛ13.Break();
            });
            rangeᴛ13.Exit();
            if (nextᴛ2 == 2) {
                nextᴛ2 = 0;
                return rangeᴛ12.Break();
            }
            return rangeᴛ12.Continue();
        });
        rangeᴛ12.Exit();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    fmt.Println(x);
    attempt("goto", [GoFunc("assignsBeforeTheCheck.func13")] () => {
        // for x = range goesOn
        var rangeᴛ14 = new golib.RangeFuncState();
        nint nextᴛ3 = default;
        goesOn([GoFunc("assignsBeforeTheCheck.func13-range1")] (nint pᴛ14) => {
            x = pᴛ14;
            rangeᴛ14.Enter();
            nextᴛ3 = -2;
            return rangeᴛ14.Break();
        });
        rangeᴛ14.Exit();
        if (nextᴛ3 == -2) {
            nextᴛ3 = 0;
            goto end;
        }
end:;
    });
    fmt.Println(x);
    attempt("continue", [GoFunc("assignsBeforeTheCheck.func14")] () => {
        // for x = range goesOn
        var rangeᴛ15 = new golib.RangeFuncState();
        goesOn([GoFunc("assignsBeforeTheCheck.func14-range1")] (nint pᴛ15) => {
            x = pᴛ15;
            rangeᴛ15.Enter();
            return rangeᴛ15.Continue();
        });
        rangeᴛ15.Exit();
    });
    fmt.Println(x);
    ref var i = ref heap<any>(out var Ꮡi);
    attempt("interface", [GoFunc("assignsBeforeTheCheck.func15")] () => {
        // for i = range goesOn
        var rangeᴛ16 = new golib.RangeFuncState();
        goesOn([GoFunc("assignsBeforeTheCheck.func15-range1")] (nint pᴛ16) => {
            Ꮡi.ValueSlot = pᴛ16;
            rangeᴛ16.Enter();
            return rangeᴛ16.Break();
        });
        rangeᴛ16.Exit();
    });
    fmt.Println(i);
    ref var e = ref heap<error>(out var Ꮡe);
    attempt("closure", [GoFunc("assignsBeforeTheCheck.func16")] () => {
        // for x = range goesOn
        var rangeᴛ17 = new golib.RangeFuncState();
        goesOn([GoFunc("assignsBeforeTheCheck.func16-range1")] (nint pᴛ17) => {
            x = pᴛ17;
            rangeᴛ17.Enter();
            Ꮡe.ValueSlot = fmt.Errorf("%d"u8, x);
            if (x == 1) {
                return rangeᴛ17.Break();
            }
            return rangeᴛ17.Continue();
        });
        rangeᴛ17.Exit();
    });
    fmt.Println(x, e);
}

} // end main_package

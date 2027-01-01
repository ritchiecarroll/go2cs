namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static nint at;
internal static @string trace;

internal static nint f(nint k) {
    var evalᴛ1 = fmt.Sprint("f", k, " ");
    trace += evalᴛ1;
    at++;
    return k;
}

partial struct holder {
    internal nint n;
    internal slice<slice<nint>> s;
    internal array<array<nint>> a = new(4, () => new(6));
    internal map<nint, map<nint, nint>> m;
    internal /*[2]*/ slice<array<nint>> sa;
    internal slice<any> an;
    internal ж<holder> p;
}

internal static nint next(this ref holder c) {
    c.n++;
    return c.n;
}

internal static ж<holder> self(this ж<holder> Ꮡc) {
    trace += "self "u8;
    at++;
    return Ꮡc;
}

internal static ж<holder> newHolder() {
    (at, trace) = (0, "");
    var c = Ꮡ(new holder(m: new map<nint, map<nint, nint>>{}, sa: GoReflect.WithElemDims(new slice<array<nint>>(8, () => new(2)), 2), an: new slice<any>(8)));
    foreach (var k in range(8)) {
        c.s = append(c.s, new slice<nint>(6));
        c.m[k] = new map<nint, nint>{};
    }
    c.p = c;
    return c;
}

internal static partial void seq1(Func<nint, bool> yield) { _ = yield(5) && yield(6); }
internal static partial void seq2(Func<nint, nint, bool> yield) { _ = yield(5, 7) && yield(6, 8); }

internal static partial void store(@string name, Action<ж<holder>> @do) {
    var c = newHolder();
    var cʗ1 = c;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("store.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("store.func1.1")] () => {
            var r = recover(); if (r != nil) {
                fmt.Print("panic ", r, " ");
            }
        }, ref ᒐ);
        @do(cʗ1);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Print(name, ": ", trace, at, " ", c.n);
    foreach (var x in range(len(c.s))) {
        foreach (var y in range(len(c.s[x]))) {
            nint e = c.s[x][y]; if (e != 0) {
                fmt.Print(" s", x, y, "=", e);
            }
        }
        foreach (var (y, e) in c.m[x]) {
            fmt.Print(" m", x, y, "=", e);
        }
        if (c.sa[x] != new nint[]{}.array(2)) {
            fmt.Print(" sa", x, c.sa[x]);
        }
        if (c.an[x] != nil) {
            fmt.Print(" an", x, c.an[x]);
        }
    }
    if (c.a != new array<nint>[]{}.array(4, () => new(6))) {
        fmt.Print(" a", c.a);
    }
    fmt.Println();
}

internal static void targetsWithCalls() {
    store("int", [GoFunc("targetsWithCalls.func1")] (ж<holder> c) => {
        foreach (var keyᴛ1 in range(3)) {
            var evalᴛ1 = f(1);
            c.s[at][evalᴛ1] = keyᴛ1;
        }
    });
    store("int plus", [GoFunc("targetsWithCalls.func2")] (ж<holder> c) => {
        foreach (var keyᴛ2 in range(3)) {
            var evalᴛ2 = f(1);
            c.s[2][at + evalᴛ2] = keyᴛ2;
        }
    });
    store("int method", [GoFunc("targetsWithCalls.func3")] (ж<holder> c) => {
        foreach (var keyᴛ3 in range(3)) {
            var evalᴛ3 = c.next();
            c.s[c.n][evalᴛ3] = keyᴛ3;
        }
    });
    store("int array", [GoFunc("targetsWithCalls.func4")] (ж<holder> c) => {
        foreach (var keyᴛ4 in range(3)) {
            var evalᴛ4 = c.next();
            c.a[c.n][evalᴛ4] = keyᴛ4;
        }
    });
    store("int map", [GoFunc("targetsWithCalls.func5")] (ж<holder> c) => {
        foreach (var keyᴛ5 in range(3)) {
            var evalᴛ5 = c.next();
            c.m[c.n].Set(evalᴛ5, keyᴛ5);
        }
    });
    store("int body", [GoFunc("targetsWithCalls.func6")] (ж<holder> c) => {
        foreach (var keyᴛ6 in range(3)) {
            var evalᴛ6 = c.next();
            c.s[c.n][evalᴛ6] = keyᴛ6;
            c.n += 0;
            trace += "b "u8;
        }
    });
    store("int any", [GoFunc("targetsWithCalls.func7")] (ж<holder> c) => {
        foreach (var keyᴛ7 in range(3)) {
            var evalᴛ7 = f(1);
            c.an[at + evalᴛ7] = keyᴛ7;
        }
    });
    store("slice key", [GoFunc("targetsWithCalls.func8")] (ж<holder> c) => {
        foreach (var keyᴛ8 in range(len(slice<@string>(["a", "b"])))) {
            var evalᴛ8 = f(1);
            c.s[at][evalᴛ8] = keyᴛ8;
        }
    });
    store("slice val", [GoFunc("targetsWithCalls.func9")] (ж<holder> c) => {
        foreach (var (_, valueᴛ1) in range(slice<nint>([7, 8]))) {
            var evalᴛ9 = f(1);
            c.s[at][evalᴛ9] = valueᴛ1;
        }
    });
    store("slice both", [GoFunc("targetsWithCalls.func10")] (ж<holder> c) => {
        foreach (var (keyᴛ9, valueᴛ2) in range(slice<nint>([7, 8]))) {
            var evalᴛ10 = f(1);
            var evalᴛ11 = f(2);
            (c.s[at][evalᴛ10], c.s[at][evalᴛ11]) = (keyᴛ9, valueᴛ2);
        }
    });
    store("slice both n", [GoFunc("targetsWithCalls.func11")] (ж<holder> c) => {
        foreach (var (keyᴛ10, valueᴛ3) in range(slice<nint>([7, 8]))) {
            var evalᴛ12 = f(2);
            (c.n, c.s[c.n][evalᴛ12]) = (keyᴛ10, valueᴛ3);
        }
    });
    store("slice both n2", [GoFunc("targetsWithCalls.func12")] (ж<holder> c) => {
        foreach (var (keyᴛ11, valueᴛ4) in range(slice<nint>([7, 8]))) {
            var evalᴛ13 = f(2);
            (c.s[at][evalᴛ13], c.n) = (keyᴛ11, valueᴛ4);
        }
    });
    store("slice both n3", [GoFunc("targetsWithCalls.func13")] (ж<holder> c) => {
        foreach (var (keyᴛ12, valueᴛ5) in range(slice<nint>([2, 1]))) {
            var evalᴛ14 = c.next();
            (c.n, c.s[c.n][evalᴛ14]) = (keyᴛ12, valueᴛ5);
        }
    });
    store("slice both n4", [GoFunc("targetsWithCalls.func14")] (ж<holder> c) => {
        foreach (var (keyᴛ13, valueᴛ6) in range(slice<nint>([2, 1]))) {
            var evalᴛ15 = c.next();
            (c.s[c.n][evalᴛ15], c.n) = (keyᴛ13, valueᴛ6);
        }
    });
    store("slice both n5", [GoFunc("targetsWithCalls.func15")] (ж<holder> c) => {
        foreach (var (keyᴛ14, valueᴛ7) in range(slice<nint>([2, 1]))) {
            var evalᴛ16 = c.next();
            var evalᴛ17 = c.next();
            (c.s[evalᴛ16][c.n], c.s[evalᴛ17][c.n]) = (keyᴛ14, valueᴛ7);
        }
    });
    store("slice both n6", [GoFunc("targetsWithCalls.func16")] (ж<holder> c) => {
        foreach (var (keyᴛ15, valueᴛ8) in range(slice<nint>([2, 1]))) {
            var evalᴛ18 = c.next();
            (c.s[c.n][0], c.s[c.n][evalᴛ18]) = (keyᴛ15, valueᴛ8);
        }
    });
    store("slice both n7", [GoFunc("targetsWithCalls.func17")] (ж<holder> c) => {
        foreach (var (keyᴛ16, valueᴛ9) in range(slice<nint>([2, 1]))) {
            (c.self().n, c.s[c.n][3]) = (keyᴛ16, valueᴛ9);
        }
    });
    store("slice both n8", [GoFunc("targetsWithCalls.func18")] (ж<holder> c) => {
        foreach (var (keyᴛ17, valueᴛ10) in range(slice<nint>([2, 1]))) {
            (c.self().n, c.self().s[c.n][3]) = (keyᴛ17, valueᴛ10);
        }
    });
    store("slice both n9", [GoFunc("targetsWithCalls.func19")] (ж<holder> c) => {
        foreach (var (keyᴛ18, valueᴛ11) in range(slice<nint>([2, 1]))) {
            var evalᴛ19 = f(3);
            (at, c.s[at][evalᴛ19]) = (keyᴛ18, valueᴛ11);
        }
    });
    store("slice both n10", [GoFunc("targetsWithCalls.func20")] (ж<holder> c) => {
        foreach (var (keyᴛ19, valueᴛ12) in range(slice<nint>([2, 1]))) {
            var evalᴛ20 = f(3);
            (c.s[at][evalᴛ20], at) = (keyᴛ19, valueᴛ12);
        }
    });
    store("array val", [GoFunc("targetsWithCalls.func21")] (ж<holder> c) => {
        foreach (var (_, valueᴛ13) in range(array<nint>([7, 8]))) {
            var evalᴛ21 = f(0);
            c.sa[at][evalᴛ21] = valueᴛ13;
        }
    });
    store("array elem", [GoFunc("targetsWithCalls.func22")] (ж<holder> c) => {
        foreach (var (_, vᴛ1) in range(new array<nint>[]{array<nint>([7, 8]), array<nint>([1, 2])}.array())) {
            var valueᴛ14 = vᴛ1.Clone();

            var evalᴛ22 = f(0);
            c.sa[at + evalᴛ22].Assign(valueᴛ14);
        }
    });
    store("array elem2", [GoFunc("targetsWithCalls.func23")] (ж<holder> c) => {
        foreach (var (keyᴛ20, vᴛ2) in range(new array<nint>[]{array<nint>([7, 8]), array<nint>([1, 2])}.array())) {
            var valueᴛ15 = vᴛ2.Clone();

            var evalᴛ23 = c.next();
            ref var cᴛ1 = ref c.sa[c.n + evalᴛ23];
            (c.n, var cᴛ2) = (keyᴛ20, valueᴛ15.Clone());
            cᴛ1.Assign(cᴛ2);
        }
    });
    store("array any", [GoFunc("targetsWithCalls.func24")] (ж<holder> c) => {
        foreach (var (_, vᴛ3) in range(new array<nint>[]{array<nint>([7, 8]), array<nint>([1, 2])}.array())) {
            var valueᴛ16 = vᴛ3.Clone();

            var evalᴛ24 = f(0);
            c.an[at + evalᴛ24] = valueᴛ16.Clone();
        }
    });
    store("string", [GoFunc("targetsWithCalls.func25")] (ж<holder> c) => {
        var x = GoReflect.WithElemDims(new slice<array<rune>>(8, () => new(3)), 3);
        foreach (var (keyᴛ21, valueᴛ17) in (@string)"ab") {
            var evalᴛ25 = f(1);
            var evalᴛ26 = f(2);
            (c.s[at][evalᴛ25], x[at][evalᴛ26]) = (keyᴛ21, valueᴛ17);
        }
        var evalᴛ27 = fmt.Sprint(x.OrTypedNil(3L));
        trace += evalᴛ27;
    });
    store("string 1", [GoFunc("targetsWithCalls.func26")] (ж<holder> c) => {
        foreach (var (keyᴛ22, _) in (@string)"ab") {
            var evalᴛ28 = f(1);
            c.s[at][evalᴛ28] = keyᴛ22;
        }
    });
    store("map", [GoFunc("targetsWithCalls.func27")] (ж<holder> c) => {
        foreach (var (keyᴛ23, valueᴛ18) in new map<nint, nint>{[3] = 4}) {
            var evalᴛ29 = f(1);
            var evalᴛ30 = f(2);
            (c.s[at][evalᴛ29], c.s[at][evalᴛ30]) = (keyᴛ23, valueᴛ18);
        }
    });
    store("map 1", [GoFunc("targetsWithCalls.func28")] (ж<holder> c) => {
        foreach (var (keyᴛ24, _) in new map<nint, nint>{[3] = 4}) {
            var evalᴛ31 = f(1);
            c.s[at][evalᴛ31] = keyᴛ24;
        }
    });
    store("map 2", [GoFunc("targetsWithCalls.func29")] (ж<holder> c) => {
        foreach (var (_, valueᴛ19) in new map<nint, nint>{[3] = 4}) {
            var evalᴛ32 = f(1);
            c.s[at][evalᴛ32] = valueᴛ19;
        }
    });
    store("chan", [GoFunc("targetsWithCalls.func30")] (ж<holder> c) => {
        var ch = new channel<nint>(2);
        ch.ᐸꟷ(5);
        ch.ᐸꟷ(6);
        close(ch);
        foreach (var keyᴛ25 in ch) {
            var evalᴛ33 = f(1);
            c.s[at][evalᴛ33] = keyᴛ25;
        }
    });
    store("seq1", [GoFunc("targetsWithCalls.func31")] (ж<holder> c) => {
        // for c.s[at][f(1)] = range seq1
        var rangeᴛ1 = new golib.RangeFuncState();
        seq1([GoFunc("targetsWithCalls.func31-range1")] (nint pᴛ1) => {
            var evalᴛ34 = f(1);
            c.s[at][evalᴛ34] = pᴛ1;
            rangeᴛ1.Enter();
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    });
    store("seq2", [GoFunc("targetsWithCalls.func32")] (ж<holder> c) => {
        // for c.s[at][f(1)], c.s[at][f(2)] = range seq2
        var rangeᴛ2 = new golib.RangeFuncState();
        seq2([GoFunc("targetsWithCalls.func32-range1")] (nint pᴛ2, nint pᴛ3) => {
            var evalᴛ35 = f(1);
            c.s[at][evalᴛ35] = pᴛ2;
            var evalᴛ36 = f(2);
            c.s[at][evalᴛ36] = pᴛ3;
            rangeᴛ2.Enter();
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
    });
    store("seq2 1", [GoFunc("targetsWithCalls.func33")] (ж<holder> c) => {
        // for c.s[at][f(1)] = range seq2
        var rangeᴛ3 = new golib.RangeFuncState();
        seq2([GoFunc("targetsWithCalls.func33-range1")] (nint pᴛ4, nint _Δp1) => {
            var evalᴛ37 = f(1);
            c.s[at][evalᴛ37] = pᴛ4;
            rangeᴛ3.Enter();
            return rangeᴛ3.Continue();
        });
        rangeᴛ3.Exit();
    });
    store("seq2 2", [GoFunc("targetsWithCalls.func34")] (ж<holder> c) => {
        // for _, c.s[at][f(1)] = range seq2
        var rangeᴛ4 = new golib.RangeFuncState();
        seq2([GoFunc("targetsWithCalls.func34-range1")] (nint _Δp0, nint pᴛ5) => {
            var evalᴛ38 = f(1);
            c.s[at][evalᴛ38] = pᴛ5;
            rangeᴛ4.Enter();
            return rangeᴛ4.Continue();
        });
        rangeᴛ4.Exit();
    });
    store("select", [GoFunc("targetsWithCalls.func35")] (ж<holder> c) => {
        var ch = new channel<nint>(2);
        ch.ᐸꟷ(5);
        var chᴛ1 = ch;
        switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
        case 0 when chᴛ1.ꟷᐳ(out var valueᴛ20): {
            var evalᴛ39 = f(1);
            c.s[at][evalᴛ39] = valueᴛ20;
            break;
        }}
        ch.ᐸꟷ(6);
        var chᴛ2 = ch;
        switch (builtin.trySelect(ᐸꟷ(chᴛ2, ꓸꓸꓸ))) {
        case 0 when chᴛ2.ꟷᐳ(out var valueᴛ21): {
            var evalᴛ40 = f(1);
            c.s[at][evalᴛ40] = valueᴛ21;
            break;
        }
        default: {
            break;
        }}
    });
    store("select ok", [GoFunc("targetsWithCalls.func36")] (ж<holder> c) => {
        var ch = new channel<nint>(2);
        ch.ᐸꟷ(5);
        bool ok = default;
        var chᴛ3 = ch;
        switch (select(ᐸꟷ(chᴛ3, ꓸꓸꓸ))) {
        case 0 when chᴛ3.ꟷᐳ(out var valueᴛ22, out var okᴛ1): {
            var evalᴛ41 = f(1);
            (c.s[at][evalᴛ41], ok) = (valueᴛ22, okᴛ1);
            var evalᴛ42 = fmt.Sprint(ok);
            trace += evalᴛ42;
            break;
        }}
    });
    store("nil c", [GoFunc("targetsWithCalls.func37")] (ж<holder> c) => {
        c.p = default;
        foreach (var keyᴛ26 in range(2)) {
            var evalᴛ43 = f(1);
            var evalᴛ44 = f(2);
            c.p.s[evalᴛ43][evalᴛ44] = keyᴛ26;
        }
    });
    store("nil arr", [GoFunc("targetsWithCalls.func38")] (ж<holder> c) => {
        c.p = default;
        foreach (var keyᴛ27 in range(2)) {
            var evalᴛ45 = f(1);
            var evalᴛ46 = f(2);
            c.p.a[evalᴛ45][evalᴛ46] = keyᴛ27;
        }
    });
    store("nil arr2", [GoFunc("targetsWithCalls.func39")] (ж<holder> c) => {
        c.p = default;
        foreach (var (keyᴛ28, valueᴛ23) in range(slice<nint>([2, 1]))) {
            var evalᴛ47 = f(1);
            var evalᴛ48 = f(2);
            (c.n, c.p.a[evalᴛ47][evalᴛ48]) = (keyᴛ28, valueᴛ23);
        }
    });
    store("deref", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("targetsWithCalls.func40")] (ж<holder> c) => {
        ref var p = ref heap<ж<nint>>(c.Ꮡn, out var Ꮡp);
        var q = @new<nint>();
        var qʗ1 = q;
        [GoFunc("targetsWithCalls.func40.1")] ж<nint> sw(ж<nint> x) {
            Ꮡp.ValueSlot = qʗ1;
            return x;
        }
        foreach (var keyᴛ29 in range(3)) {
            sw(Ꮡp.ValueSlot).Value = keyᴛ29;
        }
        var evalᴛ49 = fmt.Sprint(q.Value);
        trace += evalᴛ49;
    });
    store("deref2", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("targetsWithCalls.func41")] (ж<holder> c) => {
        ref var p = ref heap<ж<nint>>(c.Ꮡn, out var Ꮡp);
        var q = @new<nint>();
        var qʗ2 = q;
        [GoFunc("targetsWithCalls.func41.1")] nint sw() {
            Ꮡp.ValueSlot = qʗ2;
            return 1;
        }
        foreach (var (keyᴛ30, valueᴛ24) in range(slice<nint>([4, 5]))) {
            var evalᴛ50 = sw();
            (Ꮡp.ValueSlot.Value, c.s[1][evalᴛ50]) = (keyᴛ30, valueᴛ24);
        }
        var evalᴛ51 = fmt.Sprint(q.Value);
        trace += evalᴛ51;
    });
    store("field", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("targetsWithCalls.func42")] (ж<holder> c) => {
        var d = newHolder();
        var e = c;
        var dʗ1 = d;
        [GoFunc("targetsWithCalls.func42.1")] nint sw() {
            c = dʗ1;
            return 1;
        }
        foreach (var (keyᴛ31, valueᴛ25) in range(slice<nint>([4, 5]))) {
            var evalᴛ52 = sw();
            (c.n, c.s[1][evalᴛ52]) = (keyᴛ31, valueᴛ25);
        }
        c = e;
        var evalᴛ53 = fmt.Sprint(d.n, d.s);
        trace += evalᴛ53;
    });
    store("receive", [GoFunc("targetsWithCalls.func43")] (ж<holder> c) => {
        var index = new channel<nint>(2);
        index.ᐸꟷ(3);
        index.ᐸꟷ(4);
        foreach (var keyᴛ32 in range(2)) {
            var evalᴛ54 = ᐸꟷ(index);
            c.s[2][evalᴛ54] = keyᴛ32;
        }
    });
    store("seq2 at", [GoFunc("targetsWithCalls.func44")] (ж<holder> c) => {
        // for at, c.s[1][at - 5] = range seq2
        var rangeᴛ5 = new golib.RangeFuncState();
        seq2([GoFunc("targetsWithCalls.func44-range1")] (nint pᴛ6, nint pᴛ7) => {
            at = pᴛ6;
            c.s[1][at - 5] = pᴛ7;
            rangeᴛ5.Enter();
            return rangeᴛ5.Continue();
        });
        rangeᴛ5.Exit();
    });
    store("seq2 at call", [GoFunc("targetsWithCalls.func45")] (ж<holder> c) => {
        // for at, c.s[1][at - 5 + f(0)] = range seq2
        var rangeᴛ6 = new golib.RangeFuncState();
        seq2([GoFunc("targetsWithCalls.func45-range1")] (nint pᴛ8, nint pᴛ9) => {
            at = pᴛ8;
            var evalᴛ55 = f(0);
            c.s[1][at - 5 + evalᴛ55] = pᴛ9;
            rangeᴛ6.Enter();
            return rangeᴛ6.Continue();
        });
        rangeᴛ6.Exit();
    });
    store("generic", [GoFunc("targetsWithCalls.func46")] (ж<holder> c) => {
        fill(c.s[2], slice<nint>([7, 8]), [GoFunc("targetsWithCalls.func46.1")] () => f(1));
        fillMap<map<nint, nint>, nint, nint>(c.m[2], new map<nint, nint>{[3] = 4}, [GoFunc("targetsWithCalls.func46.2")] nint () => f(1));
    });
    store("captured", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("targetsWithCalls.func47")] (ж<holder> c) => {
        slice<Func<nint>> get = default;
        foreach (var keyᴛ33 in range(3)) {
            var evalᴛ56 = f(1);
            c.s[at][evalᴛ56] = keyᴛ33;
            nint row = at;
            get = append(get, [GoFunc("targetsWithCalls.func47.1")] () => row);
        }
        foreach (var (_, g) in range(get)) {
            var evalᴛ57 = g();
            var evalᴛ58 = fmt.Sprint(evalᴛ57, " ");
            trace += evalᴛ58;
        }
    });
    store("narrow", [GoFunc("targetsWithCalls.func48")] (ж<holder> c) => {
        var b = new slice<uint8>(6);
        foreach (var keyᴛ34 in range<uint8>(3)) {
            var evalᴛ59 = f(1);
            b[at + evalᴛ59] = keyᴛ34;
        }
        var evalᴛ60 = fmt.Sprint(b);
        trace += evalᴛ60;
    });
    store("select both", [GoFunc("targetsWithCalls.func49")] (ж<holder> c) => {
        var ch = new channel<array<nint>>(1, ChanCargo.Of(null, new nint[] { 2 }));
        ch.ᐸꟷ(array<nint>([5, 6]));
        var oks = new slice<bool>(8);
        var chᴛ4 = ch;
        switch (select(ᐸꟷ(chᴛ4, ꓸꓸꓸ))) {
        case 0 when chᴛ4.ꟷᐳ(out var valueᴛ26, out var okᴛ2): {
            var evalᴛ61 = f(1);
            var evalᴛ62 = f(2);
            ref var cᴛ3 = ref c.sa[at + evalᴛ61];
            (var cᴛ4, oks[at + evalᴛ62]) = (valueᴛ26.Clone(), okᴛ2);
            cᴛ3.Assign(cᴛ4);
            break;
        }}
        var evalᴛ63 = fmt.Sprint(oks);
        trace += evalᴛ63;
    });
    store("select read by the call", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("targetsWithCalls.func50")] (ж<holder> c) => {
        var ch = new channel<nint>(1);
        ch.ᐸꟷ(5);
        var (oks, received) = (new slice<bool>(8), false);
        [GoFunc("targetsWithCalls.func50.1")] nint pick() {
            if (received) {
                return 1;
            }
            return 2;
        }
        var chᴛ5 = ch;
        switch (select(ᐸꟷ(chᴛ5, ꓸꓸꓸ))) {
        case 0 when chᴛ5.ꟷᐳ(out var valueᴛ27, out var okᴛ3): {
            var evalᴛ64 = pick();
            (c.s[at][evalᴛ64], received) = (valueᴛ27, okᴛ3);
            break;
        }}
        ch.ᐸꟷ(3);
        var chᴛ6 = ch;
        switch (select(ᐸꟷ(chᴛ6, ꓸꓸꓸ))) {
        case 0 when chᴛ6.ꟷᐳ(out var valueᴛ28, out var okᴛ4): {
            var evalᴛ65 = f(1);
            (at, oks[at + evalᴛ65]) = (valueᴛ28, okᴛ4);
            break;
        }}
        var evalᴛ66 = fmt.Sprint(received, oks);
        trace += evalᴛ66;
    });
    store("select blank", [GoFunc("targetsWithCalls.func51")] (ж<holder> c) => {
        var ch = new channel<nint>(1);
        ch.ᐸꟷ(5);
        var oks = new slice<bool>(8);
        var chᴛ7 = ch;
        switch (select(ᐸꟷ(chᴛ7, ꓸꓸꓸ))) {
        case 0 when chᴛ7.ꟷᐳ(out var _, out var okᴛ5): {
            var evalᴛ67 = f(2);
            oks[at + evalᴛ67] = okᴛ5;
            trace += "body "u8;
            break;
        }}
        var evalᴛ68 = fmt.Sprint(oks);
        trace += evalᴛ68;
    });
    store("select map", [GoFunc("targetsWithCalls.func52")] (ж<holder> c) => {
        var ch = new channel<nint>(1);
        ch.ᐸꟷ(5);
        var chᴛ8 = ch;
        switch (select(ᐸꟷ(chᴛ8, ꓸꓸꓸ))) {
        case 0 when chᴛ8.ꟷᐳ(out var valueᴛ29): {
            var evalᴛ69 = f(3);
            c.m[at].Set(evalᴛ69, valueᴛ29);
            at += 10;
            break;
        }}
    });
    store("label", [GoFunc("targetsWithCalls.func53")] (ж<holder> c) => {
@out:
        foreach (var keyᴛ36 in range(5)) {
            var evalᴛ70 = f(1);
            c.s[at][evalᴛ70] = keyᴛ36;
            foreach (var keyᴛ35 in range(5)) {
                var evalᴛ71 = f(2);
                c.s[at][evalᴛ71] = keyᴛ35;
                if (at > 4) {
                    goto break_out;
                }
                goto continue_out;
            }
continue_out:;
        }
break_out:;
    });
}

internal static partial void fill<S, E>(S s, slice<E> from, Func<nint> index)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    foreach (var (_, valueᴛ1) in range(from)) {
        var evalᴛ1 = index();
        assign(ref s[at + evalᴛ1], valueᴛ1);
    }
}

internal static partial void fillMap<M, K, V>(M m, M from, Func<K> index)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
{
    foreach (var (_, valueᴛ1) in from) {
        m[index()] = valueᴛ1.ΔCopy();
    }
}

} // end main_package

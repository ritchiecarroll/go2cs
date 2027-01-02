namespace go;

using fmt = fmt_package;
using iter = iter_package;
using maps = maps_package;
using slices = slices_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct box {
    internal nint n;
    internal slice<nint> seen;
}

internal static iter.Seq<nint> count(nint n) {
    var walk = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("count.func1")] (Func<nint, bool> yield) => {
        for (nint i = 0; i < n; i++) {
            if (!yield(i)) {
                return;
            }
        }
    };
    return (walk is {} fnᴛ1 ? new iter.Seq<nint>(fnᴛ1) : null);
}

internal static Action<Func<nint, @string, bool>> pairs(nint n) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("pairs.func1")] (Func<nint, @string, bool> yield) => {
        for (nint i = 0; i < n; i++) {
            if (!yield(i, fmt.Sprint(i))) {
                return;
            }
        }
    };
}

internal static partial nint sum(nint n) {
    nint total = 0;
    // for v := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("sum-range1")] (nint v) => {
        rangeᴛ1.Enter();
        if (v == 3) {
            return rangeᴛ1.Continue();
        }
        if (v == 7) {
            return rangeᴛ1.Break();
        }
        total += v;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return total;
}

internal static partial (nint idx, @string name, bool ok) find(nint n, nint want) {
    nint idx = default;
    @string name = default;
    bool ok = default;

    // for i, s := range pairs(n)
    var seqᴛ1 = pairs(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([GoFunc("find-range1")] (nint i, @string s) => {
        rangeᴛ1.Enter();
        if (i == want) {
            (idx, name, ok) = (i, s, true);
            nextᴛ1 = -1;
            return rangeᴛ1.Break();
        }
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (nextᴛ1 == -1) {
        return (idx, name, ok);
    }
    return (-1, "", false);
}

internal static partial (nint, @string) find2(nint n, nint want) {
    nint retᴛ1 = default;
    @string retᴛ2 = default;
    // for i, s := range pairs(n)
    var seqᴛ1 = pairs(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([GoFunc("find2-range1")] (nint i, @string s) => {
        rangeᴛ1.Enter();
        if (i == want) {
            (retᴛ1, retᴛ2) = (i, s);
            nextᴛ1 = -1;
            return rangeᴛ1.Break();
        }
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (nextᴛ1 == -1) {
        return (retᴛ1, retᴛ2);
    }
    return (-1, "");
}

internal static partial void fill(this ж<box> Ꮡb, nint n) {
    // for v := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("(*box).fill-range1")] (nint v) => {
        rangeᴛ1.Enter();
        Ꮡb.Value.n++;
        Ꮡb.Value.seen = append(Ꮡb.Value.seen, v);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
}

internal static partial (nint, bool) nested(nint n) {
    nint retᴛ1 = default;
    bool retᴛ2 = default;
    nint total = 0;
    // for i := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("nested-range1")] (nint i) => {
        rangeᴛ1.Enter();
        // for j := range count(n)
        var seqᴛ2 = count(n);
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("nested-range2")] (nint j) => {
            rangeᴛ2.Enter();
            if (j > i) {
                return rangeᴛ2.Break();
            }
            if (i + j == 5) {
                (retᴛ1, retᴛ2) = (total, true);
                nextᴛ1 = -1;
                return rangeᴛ2.Break();
            }
            total += j;
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
        if (nextᴛ1 == -1) {
            return rangeᴛ1.Break();
        }
        for (nint k = 0; k < 3; k++) {
            if (k == 1) {
                continue;
            }
            if (k == 2) {
                break;
            }
            total++;
        }
        switch (i) {
        case 1: {
            return rangeᴛ1.Continue();
        }
        case 2: {
            break;
            break;
        }}

        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (nextᴛ1 == -1) {
        return (retᴛ1, retᴛ2);
    }
    return (total, false);
}

internal static partial (nint, @string) assignForm(nint n) {
    nint i = default;
    @string s = default;
    // for i, s = range pairs(n)
    var seqᴛ1 = pairs(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("assignForm-range1")] (nint pᴛ1, @string pᴛ2) => {
        i = pᴛ1;
        s = pᴛ2;
        rangeᴛ1.Enter();
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return (i, s);
}

internal static partial nint keyOnly(nint n) {
    nint c = 0;
    // for range pairs(n)
    var seqᴛ1 = pairs(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("keyOnly-range1")] (nint _Δp0, @string _Δp1) => {
        rangeᴛ1.Enter();
        c++;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    // for i := range pairs(n)
    var seqᴛ2 = pairs(n);
    var rangeᴛ2 = new golib.RangeFuncState();
    seqᴛ2([GoFunc("keyOnly-range2")] (nint i, @string _) => {
        rangeᴛ2.Enter();
        c += i;
        return rangeᴛ2.Continue();
    });
    rangeᴛ2.Exit();
    // for _, s := range pairs(n)
    var seqᴛ3 = pairs(n);
    var rangeᴛ3 = new golib.RangeFuncState();
    seqᴛ3([GoFunc("keyOnly-range3")] (nint _, @string s) => {
        rangeᴛ3.Enter();
        c += len(s);
        return rangeᴛ3.Continue();
    });
    rangeᴛ3.Exit();
    return c;
}

internal static partial nint byName(nint n) {
    var seq = count(n);
    nint c = 0;
    // for v := range seq
    var rangeᴛ1 = new golib.RangeFuncState();
    seq([GoFunc("byName-range1")] (nint v) => {
        rangeᴛ1.Enter();
        c += v;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return c;
}

internal static partial slice<Func<nint>> closures(nint n) {
    ref var fs = ref heap<slice<Func<nint>>>(out var Ꮡfs);
    // for v := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("closures-range1")] (nint v) => {
        rangeᴛ1.Enter();
        Ꮡfs.ValueSlot = append(Ꮡfs.ValueSlot, [GoFunc("closures.func1")] () => v * v);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return fs;
}

internal static partial nint shadow(nint n) {
    nint v = 100;
    // for v := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("shadow-range1")] (nint vΔ1) => {
        rangeᴛ1.Enter();
        _ = vΔ1;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    // for v := range count(n)
    var seqᴛ2 = count(n);
    var rangeᴛ2 = new golib.RangeFuncState();
    seqᴛ2([GoFunc("shadow-range2")] (nint vΔ2) => {
        rangeᴛ2.Enter();
        _ = vΔ2;
        return rangeᴛ2.Continue();
    });
    rangeᴛ2.Exit();
    return v;
}

internal static partial slice<@string> withMaps() {
    var m = new map<@string, nint>{["a"] = 1, ["b"] = 2, ["c"] = 3};
    var keys = slices.Sorted(maps.Keys<map<@string, nint>, @string, nint>(m));
    ref var @out = ref heap<slice<@string>>(out var Ꮡout);
    var pairsOf = slices.All<slice<@string>, @string>(keys);
    // for i, k := range pairsOf
    var rangeᴛ1 = new golib.RangeFuncState();
    var mʗ1 = m;
    pairsOf([GoFunc("withMaps-range1")] (nint i, @string k) => {
        rangeᴛ1.Enter();
        var evalᴛ1 = fmt.Sprint(i, k, mʗ1[k]);
        Ꮡout.ValueSlot = append(Ꮡout.ValueSlot, evalᴛ1);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return @out;
}

internal static partial slice<@string> redeclare(nint n) {
    ref var @out = ref heap<slice<@string>>(out var Ꮡout);
    // for v := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("redeclare-range1")] (nint v) => {
        rangeᴛ1.Enter();
        [GoFunc("redeclare.func1")] nint get() => v;
        @string vΔ1 = fmt.Sprint("#", v);
        var odd = v % 2 == 1;
        var evalᴛ1 = get();
        var evalᴛ2 = fmt.Sprint(evalᴛ1, vΔ1, odd);
        Ꮡout.ValueSlot = append(Ꮡout.ValueSlot, evalᴛ2);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return @out;
}

internal static partial nint redeclareVar(nint n) {
    nint total = 0;
    // for v := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("redeclareVar-range1")] (nint v) => {
        rangeᴛ1.Enter();
        total += v;
        float64 vΔ1 = 0.5D;
        total += trunc<nint>(vΔ1 * 4D);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return total;
}

internal static partial nint spaced(nint n) {
    nint retᴛ1 = default;
    nint total = 0;
    // for v := range count(n)
    var seqᴛ1 = count(n);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("spaced-range1")] (nint v) => {
        rangeᴛ1.Enter();
        total += v;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();

    total *= 2;
    // for v := range count(n)
    var seqᴛ2 = count(n);
    var rangeᴛ2 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ2([GoFunc("spaced-range2")] (nint v) => {
        rangeᴛ2.Enter();
        if (v == 2) {
            retᴛ1 = total;
            nextᴛ1 = -1;
            return rangeᴛ2.Break();
        }
        return rangeᴛ2.Continue();
    });
    rangeᴛ2.Exit();
    if (nextᴛ1 == -1) {
        return retᴛ1;
    }

    return -total;
}

partial struct flag {
    internal @string name;
}

internal static @string show(this flag f, bool on) { return fmt.Sprint(f.name, "=", on); }

internal static @string flagName(slice<flag> fs, nint i) { return fs[i].name; }

internal static partial slice<@string> table(slice<flag> fs) {
    var names = new map<@string, Func<bool, @string>>{};
    for (nint i = 0; i < len(fs); i++) {
        var field = fs[i];
        var evalᴛ1 = flagName(fs, i);
        var fieldʗ1 = field;
                names[evalᴛ1] = [GoWrapper("flag.show-fm")] (bool p1) => fieldʗ1.show(p1);
    }
    ref var @out = ref heap<slice<@string>>(out var Ꮡout);
    // for i := range count(len(fs))
    var seqᴛ1 = count(len(fs));
    var rangeᴛ1 = new golib.RangeFuncState();
    var fsʗ1 = fs;
    var namesʗ1 = names;
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("table-range1")] (nint i) => {
        rangeᴛ1.Enter();
        var show = namesʗ1[fsʗ1[i].name];
        var evalᴛ2 = show(i % 2 == 0);
        Ꮡout.ValueSlot = append(Ꮡout.ValueSlot, evalᴛ2);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return @out;
}

internal static partial void main() {
    fmt.Println(sum(10));
    var (ᴛ1, ᴛ2, ᴛ3) = find(5, 3);
    fmt.Println(ᴛ1, ᴛ2, ᴛ3);
    var (ᴛ4, ᴛ5, ᴛ6) = find(5, 9);
    fmt.Println(ᴛ4, ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8) = find2(5, 4);
    fmt.Println(ᴛ7, ᴛ8);
    var b = Ꮡ(new box());
    b.fill(3);
    b.fill(3);
    fmt.Println(b.n, b.seen);
    var (ᴛ9, ᴛ10) = nested(4);
    fmt.Println(ᴛ9, ᴛ10);
    var (ᴛ11, ᴛ12) = nested(9);
    fmt.Println(ᴛ11, ᴛ12);
    var (ᴛ13, ᴛ14) = assignForm(4);
    fmt.Println(ᴛ13, ᴛ14);
    fmt.Println(keyOnly(4));
    fmt.Println(byName(5));
    foreach (var (_, f) in range(closures(4))) {
        fmt.Print(f(), " ");
    }
    fmt.Println();
    fmt.Println(shadow(3));
    fmt.Println(withMaps());
    fmt.Println(redeclare(3));
    fmt.Println(redeclareVar(4));
    fmt.Println(spaced(4));
    fmt.Println(table([new("a"), new("b"), new("c")]));
}

} // end main_package

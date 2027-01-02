namespace go;

using fmt = fmt_package;
using iter = iter_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct grid {
    internal nint n;
    internal array<nint> a = new(2);
}

partial struct pairs /*[2]nint*/;

partial struct wrap<E> {
    internal E v;
}

internal static readonly ж<grid> Ꮡg = new StaticBox<grid>(new grid());
internal static ref grid g => ref ((StaticBox<grid>)Ꮡg).ValueSlot;
internal static readonly ж<array<nint>> Ꮡarr = new StaticBox<array<nint>>(new array<nint>(2));
internal static ref array<nint> arr => ref ((StaticBox<array<nint>>)Ꮡarr).ValueSlot;
internal static readonly ж<pairs> Ꮡps = new StaticBox<pairs>(default(pairs));
internal static ref pairs ps => ref ((StaticBox<pairs>)Ꮡps).ValueSlot;

internal static partial void grids(Func<grid, bool> yield) {
    for (nint i = 1; i < 3; i++) {
        g.n = i;
        if (!yield(g)) {
            return;
        }
        g.a[0]++;
    }
}

internal static partial void arrs(/*func([2],)*/ Func<array<nint>, pairs, bool> yield) {
    foreach (var _ᴛ1 in range(2)) {
        if (!yield(arr, ps)) {
            return;
        }
        arr[1]++;
    }
}

internal static iter.Seq2<nint, E> twice<E>(ж<E> p) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("twice[...].func1")] (Func<nint, E, bool> yield) => {
        _ = yield(0, p.ValueSlot) && yield(1, p.ValueSlot);
    };
}

internal static void written() { GoFrame ᒐ = default; try {
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var iᴛ1 in range<grid>(grids, loopᴛ1)) {
        ref var x = ref heap(new grid(), out var Ꮡx);
        x = iᴛ1.ΔClone();

        defer(ᴛ1 => fmt.Println("deferred", ᴛ1), x.ΔClone(), ref ᒐ);
        x.a[1] += 10;
        fmt.Println("written", x, g);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void readLater() { GoFrame ᒐ = default; try {
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var iᴛ1 in range<grid>(grids, loopᴛ1)) {
        ref var x = ref heap(new grid(), out var Ꮡx);
        x = iᴛ1.ΔClone();

        var xʗ1 = x;
        defer([GoFunc("readLater.func1")] () => {
            fmt.Println("read later", xʗ1);
        }, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    g.a[0] = 77;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void blocks(channel<grid> ch) {
    slice<grid> all = default;
    // range over func on a coroutine: body can park
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var iᴛ1 in range<grid>(grids, loopᴛ1)) {
        var x = iᴛ1.ΔClone();
        x.a[1]++;
        ch.ᐸꟷ(x.ΔClone());
        all = append(all, x.ΔClone());
        x.a[1]++;
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    g.a[1] = 5;
    fmt.Println("blocks", all, ᐸꟷ(ch), ᐸꟷ(ch), g.ΔClone());
}

internal static void addressed() { GoFrame ᒐ = default; try {
    ref var kept = ref heap<slice<ж<grid>>>(out var Ꮡkept);
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var iᴛ1 in range<grid>(grids, loopᴛ1)) {
        ref var x = ref heap(new grid(), out var Ꮡx);
        x = iᴛ1.ΔClone();

        defer([GoFunc("addressed.func1")] () => {
            fmt.Println("addressed", Ꮡx.Value, Ꮡkept.ValueSlot[0].Value);
        }, ref ᒐ);
        kept = append(kept, Ꮡx);
        x.a[1]++;
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    g.a[1] = 9;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void both() { GoFrame ᒐ = default; try {
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var (iᴛ1, vᴛ1) in range<array<nint>, pairs>(arrs, loopᴛ1)) {
        ref var x = ref heap(new array<nint>(2), out var Ꮡx);
        x = iᴛ1.Clone();
        ref var y = ref heap(new pairs(), out var Ꮡy);
        y = vᴛ1.Clone();

        var p = Ꮡx;
        var pʗ1 = p;
        defer([GoFunc("both.func1")] () => {
            fmt.Println("both later", pʗ1.Value, Ꮡy.Value);
        }, ref ᒐ);
        p.Value[1] += 100;
        y[0]++;
        fmt.Println("both", x, y, arr, ps);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void assignedValue() { GoFrame ᒐ = default; try {
    array<nint> x = new(2);
    pairs y = default;
    var view = x[..];
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var (iᴛ1, vᴛ1) in range<array<nint>, pairs>(arrs, loopᴛ1)) {
        x.Assign(iᴛ1);
        y.Assign(vᴛ1);
        defer(() => fmt.Print(), ref ᒐ);
        x[0]--;
        y[1]--;
        fmt.Println("assigned", x, y, view, arr, ps);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    any i = default, j = default;
    // range over func on a coroutine: defer in body
    var loopᴛ2 = new golib.RangeFuncLoop();
    try { foreach (var (iᴛ2, vᴛ2) in range<array<nint>, pairs>(arrs, loopᴛ2)) {
        i = iᴛ2.Clone();
        j = vᴛ2.Clone();
        defer(() => fmt.Print(), ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ2.Unwinds(ᒐe)) { throw; }
    (arr[0], ps[0]) = (50, 60);
    fmt.Println("any", i, j);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void genericCopy<E>(ж<E> Ꮡp, Action<ж<E>> w) { GoFrame ᒐ = default; try {
    ref var p = ref Ꮡp.DerefOrNull();

    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var (i, vᴛ1) in range<nint, E>(twice<E>(Ꮡp).Invoke, loopᴛ1)) {
        ref var xΔ1 = ref heap(vᴛ1.ΔCopy(), out var ᏑxΔ1);

        defer(() => fmt.Print(), ref ᒐ);
        w(ᏑxΔ1);
        fmt.Println("generic", i, (xΔ1.ΔCopy()).OrTypedNilOf(), (p.ΔCopy()).OrTypedNilOf());
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    // range over func on a coroutine: defer in body
    var loopᴛ2 = new golib.RangeFuncLoop();
    try { foreach (var (_, vᴛ2) in range<nint, wrap<E>>(twice<wrap<E>>(Ꮡ(new wrap<E>(p.ΔCopy()))).Invoke, loopᴛ2)) {
        ref var x = ref heap(vᴛ2.ΔClone(), out var Ꮡx);

        defer(() => fmt.Print(), ref ᒐ);
        w(Ꮡx.Ꮡv);
        fmt.Println("generic field", x.ΔClone(), (p.ΔCopy()).OrTypedNilOf());
    } } catch (Exception ᒐe) when (loopᴛ2.Unwinds(ᒐe)) { throw; }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void intoAny() {
    any v = default;
    var s = slice<grid>([g.ΔClone()]);
    foreach (var (_, vᴛ1) in range(s)) {
        v = vᴛ1.ΔClone();

    }
    s[0].a[0] = -1;
    fmt.Println("slice", v);

    var rows = GoReflect.WithElemDims(new array<nint>[]{arr.Clone()}.slice(), 2);
    foreach (var (_, vᴛ2) in range(rows)) {
        v = vᴛ2.Clone();

    }
    rows[0][0] = -1;
    fmt.Println("slice of arrays", v);

    ref var table = ref heap<array<grid>>(array<grid>([g.ΔClone()]), out var Ꮡtable);
    foreach (var (_, vᴛ3) in range(Ꮡtable.Value)) {
        v = vᴛ3.ΔClone();

    }
    table[0].a[0] = -1;
    fmt.Println("array", v);

    var m = new map<nint, grid>{[1] = g.ΔClone()};
    var kept = m[1].a.Clone();
    foreach (var (_, vᴛ4) in m) {
        v = vᴛ4.ΔClone();

    }
    fmt.Println("map", v, kept.Clone());

    any k = default;
    foreach (var (kᴛ1, _) in GoReflect.WithMapKeyDims(new map<pairs, bool>{[ps.Clone()] = true}, 2)) {
        k = kᴛ1.Clone();

    }
    fmt.Println("key", k);
}

internal static void valueCopies() {
    written();
    readLater();
    blocks(new channel<grid>(2));
    addressed();
    both();
    assignedValue();
    genericCopy(Ꮡg, [GoFunc("valueCopies.func1")] (ж<grid> p) => {
        p.a[1] = -5;
    });
    genericCopy(Ꮡarr, [GoFunc("valueCopies.func2")] ([GoArrayDims(2)] ж<array<nint>> p) => {
        p.Value[1] = -6;
    });
    genericCopy(Ꮡps, [GoFunc("valueCopies.func3")] (ж<pairs> p) => {
        p.Value[1] = -7;
    });
    intoAny();
    fmt.Println(g, arr, ps);
}

} // end main_package

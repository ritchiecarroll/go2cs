namespace go;

using fmt = fmt_package;
using Δsync = sync_package;

partial class main_package {

partial struct inner {
    internal nint v;
}

internal static void Set(this ref inner i, nint v) { i.v = v; }

internal static void Add(this ref inner i, nint n) { i.v += n; }

internal static ж<inner> kept;

internal static void Keep(this ж<inner> Ꮡi, nint v) {
    ref var i = ref Ꮡi.DerefOrNull();

    i.v = v;
    kept = Ꮡi;
}

partial struct @base {
    /*embed*/ internal inner inner;
}

public partial struct outer {
    /*embed*/ internal @base @base;
}

partial struct deep /*outer*/;

// Go method set entry for 'deep.Add()', which outer promotes from an embedded field; deep is defined over it.
[global::go.GoPromoted(Depth = 2)] internal static void Add(this ref deep recvᴛ, nint n) => global::System.Runtime.CompilerServices.Unsafe.As<deep, outer>(ref recvᴛ).@base.inner.Add(n);

// Go method set entry for 'deep.Keep()', which outer promotes from an embedded field; deep is defined over it.
[global::go.GoPromoted(Depth = 2)] internal static void Keep(this ж<deep> Ꮡrecvᴛ, nint v) => Ꮡrecvᴛ.Reinterpret<deep, outer>().of(outer.Ꮡbase).of(@base.Ꮡinner).Keep(v);

// Go method set entry for 'deep.Set()', which outer promotes from an embedded field; deep is defined over it.
[global::go.GoPromoted(Depth = 2)] internal static void Set(this ref deep recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<deep, outer>(ref recvᴛ).@base.inner.Set(v);

partial struct shard {
    internal Δsync.Mutex mu;
}

partial struct wshard {
    /*embed*/ internal shard shard;
}

partial struct holder {
    internal array<outer> arr = new(3, () => new(nil));
}

partial struct arrs {
    internal array<wshard> wsh = new(2, () => new(nil));
    internal array<shard> sh = new(2);
    internal array<outer> arr = new(2, () => new(nil));
    internal array<holder> hs = new(2, () => new());
}

internal static void lockIn(this ref arrs a, nint i) { Ꮡ(a.wsh, i).Ꮡshard.Ꮡmu.Lock(); }

internal static void explicitKeep(ж<arrs> p, nint v) { p.at(arrs.Ꮡarr, 1).Ꮡbase.Ꮡinner.Keep(v); }

internal static void coreKeep<A>(ж<A> p, nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
{ p.at<outer>(1).Ꮡbase.Ꮡinner.Keep(v); }

internal static ж<outer> coreElem<A>(ж<A> p)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
{ return p.at<outer>(1); }

internal static void corePtrKeep<P>(P p, nint v)
    where P : /* ~*[2]go2cs/ArrayElementBoxReceiverWrites.outer */ ICorePointer<P, array<outer>>
{ (p?.Box).at<outer>(1).Ꮡbase.Ꮡinner.Keep(v); }

internal static void corePtrTwin<P>(P p, nint v)
    where P : /* ~*[2]go2cs/ArrayElementBoxReceiverWrites.outer */ ICorePointer<P, array<outer>>
{ (p?.Box).at<outer>(1).Ꮡbase.Ꮡinner.Keep(v); }

internal static void corePtrAddr<P>(P p, nint v)
    where P : /* ~*[2]go2cs/ArrayElementBoxReceiverWrites.outer */ ICorePointer<P, array<outer>>
{
    var q = (p?.Box).at<outer>(0).Ꮡbase.Ꮡinner;
    q.v = v;
}

internal static partial (nint, bool, nint, nint) coreLocal<A, Aᴀ>(nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
    where Aᴀ : IGoArrayDims
{
    ref var a = ref heap(GoArrayZero.Of<A, Aᴀ>(), out var Ꮡa);
    Ꮡa.at<outer>(1).Ꮡbase.Ꮡinner.Keep(v);
    var k = kept == Ꮡa.at<outer>(1).of(outer.Ꮡinner);
    var q = Ꮡa.at<outer>(0).Ꮡbase.Ꮡinner;
    q.v = v + 1;
    var f = Ꮡa.at<outer>(1).Ꮡbase.Ꮡinner.Set;
    f(v + 3);
    return (a[1].v, k, a[0].v, a[1].v);
}

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }

internal static void coreDefer<A>(ж<A> p, nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new() { GoFrame ᒐ = default; try
{
    defer(p.at<outer>(1).Ꮡbase.Ꮡinner.Set, v, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint coreFirstAddr<A, Aᴀ>(nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
    where Aᴀ : IGoArrayDims
{
    ref var a = ref heap(GoArrayZero.Of<A, Aᴀ>(), out var Ꮡa);
    var q = Ꮡa.at<outer>(0).Ꮡbase.Ꮡinner;
    q.v = v;
    return a[0].v;
}

internal static nint coreFirstElem<A, Aᴀ>(nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
    where Aᴀ : IGoArrayDims
{
    ref var a = ref heap(GoArrayZero.Of<A, Aᴀ>(), out var Ꮡa);
    var e = Ꮡa.at<outer>(1);
    e.v = v;
    return a[1].v;
}

internal static nint coreFirstLeaf<A, Aᴀ>(nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
    where Aᴀ : IGoArrayDims
{
    ref var a = ref heap(GoArrayZero.Of<A, Aᴀ>(), out var Ꮡa);
    var p = Ꮡa.at<outer>(0).Ꮡbase.Ꮡinner.Ꮡv;
    p.Value = v;
    return a[0].v;
}

internal static nint coreFirstRange<A, Aᴀ>(nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
    where Aᴀ : IGoArrayDims
{
    ref var a = ref heap(GoArrayZero.Of<A, Aᴀ>(), out var Ꮡa);
    foreach (var i in range(2)) {
        var q = Ꮡa.at<outer>(i).Ꮡbase.Ꮡinner;
        q.v = v + i;
    }
    return a[0].v + a[1].v;
}

internal static A /*a*/ coreFirstNamed<A, Aᴀ>(nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
    where Aᴀ : IGoArrayDims
{
    ref var a = ref heap(GoArrayZero.Of<A, Aᴀ>(), out var Ꮡa);

    var q = Ꮡa.at<outer>(1).Ꮡbase.Ꮡinner;
    q.v = v;
    return a.ΔCopy();
}

internal static (nint, nint, bool) coreFirstCopy<A, Aᴀ>(nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
    where Aᴀ : IGoArrayDims
{
    A a = GoArrayZero.Of<A, Aᴀ>();
    a[1].v = 1;
    ref var b = ref heap<A>(a.ΔCopy(), out var Ꮡb);
    var q = Ꮡb.at<outer>(1).of(outer.Ꮡinner);
    q.v = v;
    return (a[1].v, b[1].v, q == Ꮡb.at<outer>(1).of(outer.Ꮡinner));
}

internal static nint coreParam<A>(A aʗp, nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
{
    ref var a = ref heap(aʗp.ΔCopy(), out var Ꮡa);

    var q = Ꮡa.at<outer>(0).Ꮡbase.Ꮡinner;
    q.v = v;
    return a[0].v;
}

internal static nint followSet<A>(A a, nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
{
    a = a.ΔCopy();

    a[0].v = v;
    return a[0].v;
}

internal static nint followDeep<A>(A a, nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
{
    a = a.ΔCopy();

    a[1].@base.inner.v += v;
    return a[1].@base.inner.v;
}

internal static nint followInc<A>(A a)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
{
    a = a.ΔCopy();

    a[0].v++;
    return a[0].v;
}

internal static nint followMeth<A>(A a, nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
{
    a = a.ΔCopy();

    a[0].@base.inner.Add(v);
    return a[0].v;
}

internal static nint followRange<A>(A a, nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
{
    a = a.ΔCopy();

    foreach (var i in range(len(a))) {
        a[i].v = v;
    }
    return a[0].v + a[1].v;
}

internal static nint followNested<A, B>(A a, nint v)
    where A : /* ~[2]B */ IArray<B>, new()
    where B : /* ~[3]int */ IArray<nint>, new()
{
    a = a.ΔCopy();

    a[1][2] = v;
    return a[1][2];
}

internal static nint followLit<A>(A ps, nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
{
    nint got = 0;
    [GoFunc("followLit[...].func1")] void f(A a) {
        a = a.ΔCopy();
        a[0].v = v;
        got = a[0].v;
    }
    f(ps);
    return got;
}

internal static (nint, nint) followLocal<A>(A a, nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
{
    a = a.ΔCopy();

    var b = a.ΔCopy();
    b[0].v = v;
    return (a[0].v, b[0].v);
}

internal static nint followTwo<A, B, Aᴀ>(nint v)
    where A : /* ~[2]B */ IArray<B>, new()
    where B : /* ~[3]int */ IArray<nint>, new()
    where Aᴀ : IGoArrayDims
{
    ref var a = ref heap(GoArrayZero.Of<A, Aᴀ>(), out var Ꮡa);
    var p = Ꮡa.at<B>(1).at<nint>(2);
    p.Value = v;
    return a[1][2];
}

private sealed class ᴀ2_3 : IGoArrayDims { public static nint[] Dims { get; } = [2, 3]; }

internal static nint followDeferLocal<A, Aᴀ>(nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
    where Aᴀ : IGoArrayDims
{
    ref var a = ref heap(GoArrayZero.Of<A, Aᴀ>(), out var Ꮡa);
    func([GoFunc("followDeferLocal[...].func1")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡa.at<outer>(0).of(outer.Ꮡinner).Add, v, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    return a[0].v;
}

internal static A /*a*/ followDeferNamed<A, Aᴀ>(nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
    where Aᴀ : IGoArrayDims
{
    ref var a = ref heap(GoArrayZero.Of<A, Aᴀ>(), out var Ꮡa);

    func([GoFunc("followDeferNamed[...].func1")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡa.at<outer>(0).of(outer.Ꮡinner).Add, v, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    return a.ΔCopy();
}

internal static nint recvLocal<A, Aᴀ>(nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
    where Aᴀ : IGoArrayDims
{
    A a = GoArrayZero.Of<A, Aᴀ>();
    a[0].@base.inner.Add(v);
    a[1].@base.inner.Add(v + 1);
    return a[0].v * 100 + a[1].v;
}

internal static nint recvRange<A, Aᴀ>(nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
    where Aᴀ : IGoArrayDims
{
    A a = GoArrayZero.Of<A, Aᴀ>();
    foreach (var i in range(len(a))) {
        a[i].@base.inner.Add(v + i);
    }
    return a[0].v * 100 + a[1].v;
}

internal static nint recvClosure<A, Aᴀ>(nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
    where Aᴀ : IGoArrayDims
{
    ref var a = ref heap(GoArrayZero.Of<A, Aᴀ>(), out var Ꮡa);
    [GoFunc("recvClosure[...].func1")] void f() {
        Ꮡa.at<outer>(0).of(outer.Ꮡinner).Add(v);
    }
    f();
    f();
    return a[0].v;
}

internal static nint assignRow<A, B, Aᴀ, Bᴀ>(nint v)
    where A : /* ~[2]B */ IArray<B>, new()
    where B : /* ~[3]int */ IArray<nint>, new()
    where Aᴀ : IGoArrayDims
    where Bᴀ : IGoArrayDims
{
    ref var a = ref heap(GoArrayZero.Of<A, Aᴀ>(), out var Ꮡa);
    B z = GoArrayZero.Of<B, Bᴀ>();
    var p = Ꮡa.at<B>(1).at<nint>(2);
    global::go.golib.GoValueAssign.CopyInto(ref a[1], z);
    p.Value = v;
    return a[1][2];
}

private sealed class ᴀ3 : IGoArrayDims { public static nint[] Dims { get; } = [3]; }

internal static nint assignLit<A, B, Aᴀ, Bᴀ>(nint v)
    where A : /* ~[2]B */ IArray<B>, new()
    where B : /* ~[3]int */ IArray<nint>, new()
    where Aᴀ : IGoArrayDims
    where Bᴀ : IGoArrayDims
{
    ref var a = ref heap(GoArrayZero.Of<A, Aᴀ>(), out var Ꮡa);
    var p = Ꮡa.at<B>(1).at<nint>(2);
    global::go.golib.GoValueAssign.CopyInto(ref a[1], GoArrayZero.Of<B, Bᴀ>());
    p.Value = v;
    return a[1][2];
}

internal static (nint, A) assignSwap<A, B, Aᴀ>(nint v)
    where A : /* ~[2]B */ IArray<B>, new()
    where B : /* ~[3]int */ IArray<nint>, new()
    where Aᴀ : IGoArrayDims
{
    ref var a = ref heap(GoArrayZero.Of<A, Aᴀ>(), out var Ꮡa);
    (a[0][0], a[1][0]) = (1, 2);
    var p = Ꮡa.at<B>(1).at<nint>(2);
    ref var aᴛ1 = ref a[1];
    ref var aᴛ3 = ref a[0];
    (var aᴛ2, var aᴛ4) = (a[0].ΔCopy(), a[1].ΔCopy());
    global::go.golib.GoValueAssign.CopyInto(ref aᴛ1, aᴛ2);
    global::go.golib.GoValueAssign.CopyInto(ref aᴛ3, aᴛ4);
    p.Value = v;
    return (a[1][2], a.ΔCopy());
}

internal static nint assignSlice<A, B, Aᴀ, Bᴀ>(nint v)
    where A : /* ~[2]B */ IArray<B>, new()
    where B : /* ~[3]int */ IArray<nint>, new()
    where Aᴀ : IGoArrayDims
    where Bᴀ : IGoArrayDims
{
    A a = GoArrayZero.Of<A, Aᴀ>();
    B z = GoArrayZero.Of<B, Bᴀ>();
    var s = a[1][..];
    global::go.golib.GoValueAssign.CopyInto(ref a[1], z);
    s[2] = v;
    return a[1][2];
}

internal static nint assignAdd<A, B, Aᴀ, Bᴀ>(nint v)
    where A : /* ~[2]B */ IArray<B>, new()
    where B : /* ~[3]int */ IArray<nint>, new()
    where Aᴀ : IGoArrayDims
    where Bᴀ : IGoArrayDims
{
    ref var a = ref heap(GoArrayZero.Of<A, Aᴀ>(), out var Ꮡa);
    B z = GoArrayZero.Of<B, Bᴀ>();
    z[2] = 700;
    var p = Ꮡa.at<B>(1).at<nint>(2);
    global::go.golib.GoValueAssign.CopyInto(ref a[1], z);
    p.Value += v;
    return a[1][2];
}

internal static nint assignWhole<A, Aᴀ>(nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
    where Aᴀ : IGoArrayDims
{
    ref var a = ref heap(GoArrayZero.Of<A, Aᴀ>(), out var Ꮡa);
    A z = GoArrayZero.Of<A, Aᴀ>();
    var p = Ꮡa.at<outer>(1).of(outer.Ꮡv);
    global::go.golib.GoValueAssign.CopyInto(ref a, z);
    p.Value = v;
    return a[1].v;
}

internal static nint assignConcrete(nint v) {
    ref var a = ref heap(new array<array<nint>>(2, () => new(3)), out var Ꮡa);
    array<nint> z = new(3);
    var p = Ꮡa.at<array<nint>>(1).at<nint>(2);
    a[1].Assign(z);
    p.Value = v;
    return a[1][2];
}

internal static nint assignParen<A, B, Aᴀ, Bᴀ>(nint v)
    where A : /* ~[2]B */ IArray<B>, new()
    where B : /* ~[3]int */ IArray<nint>, new()
    where Aᴀ : IGoArrayDims
    where Bᴀ : IGoArrayDims
{
    ref var a = ref heap(GoArrayZero.Of<A, Aᴀ>(), out var Ꮡa);
    B z = GoArrayZero.Of<B, Bᴀ>();
    var p = Ꮡa.at<B>(1).at<nint>(2);
    global::go.golib.GoValueAssign.CopyInto(ref a[1], z);
    p.Value = v;
    return a[1][2];
}

internal static (nint, nint) assignRedeclare<B, Bᴀ>(B z, nint v)
    where B : /* ~[3]int */ IArray<nint>, new()
    where Bᴀ : IGoArrayDims
{
    ref var row = ref heap(GoArrayZero.Of<B, Bᴀ>(), out var Ꮡrow);
    var p = Ꮡrow.at<nint>(2);
    global::go.golib.GoValueAssign.CopyInto(ref row, z);
    nint n = 1;
    p.Value = v;
    return (row[2], n);
}

internal static nint assignRange<A, B, Bᴀ>(A a, nint v)
    where A : /* ~[2]B */ IArray<B>, new()
    where B : /* ~[3]int */ IArray<nint>, new()
    where Bᴀ : IGoArrayDims
{
    ref var row = ref heap(GoArrayZero.Of<B, Bᴀ>(), out var Ꮡrow);
    var p = Ꮡrow.at<nint>(2);
    nint i = default;
    foreach (var (iᴛ1, vᴛ1) in range(a)) {
        i = iᴛ1;
        global::go.golib.GoValueAssign.CopyInto(ref row, vᴛ1);

        _ = i;
    }
    p.Value = v;
    return row[2];
}

internal static B /*r*/ namedOne<B, Bᴀ>(B z, nint v)
    where B : /* ~[3]int */ IArray<nint>, new()
    where Bᴀ : IGoArrayDims { heap(GoArrayZero.Of<B, Bᴀ>(), out var Ꮡr); GoFrame ᒐ = default; try
{
    z = z.ΔCopy();
    ref var r = ref Ꮡr.ValueSlot;

    var p = Ꮡr.at<nint>(2);
    var pʗ1 = p;
    defer([GoFunc("namedOne[...].func1")] () => {
        pʗ1.Value = v;
    }, ref ᒐ);
    global::go.golib.GoValueAssign.CopyInto(ref r, z);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return Ꮡr.ValueSlot.ΔCopy(); }

internal static (B r, nint n) namedTwo<B, Bᴀ>(B z, nint v)
    where B : /* ~[3]int */ IArray<nint>, new()
    where Bᴀ : IGoArrayDims { heap(GoArrayZero.Of<B, Bᴀ>(), out var Ꮡr); nint n = default; GoFrame ᒐ = default; try
{
    z = z.ΔCopy();
    ref var r = ref Ꮡr.ValueSlot;

    var p = Ꮡr.at<nint>(2);
    var pʗ1 = p;
    defer([GoFunc("namedTwo[...].func1")] () => {
        pʗ1.Value = v;
    }, ref ᒐ);
    (var rᴛ1, n) = (z, 2); global::go.golib.GoValueAssign.CopyInto(ref r, rᴛ1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (Ꮡr.ValueSlot.ΔCopy(), n); }

internal static nint assignSelect<B, Bᴀ>(channel<B> ch, nint v)
    where B : /* ~[3]int */ IArray<nint>, new()
    where Bᴀ : IGoArrayDims
{
    ref var row = ref heap(GoArrayZero.Of<B, Bᴀ>(), out var Ꮡrow);
    var p = Ꮡrow.at<nint>(2);
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var rowᴛ1): {
        global::go.golib.GoValueAssign.CopyInto(ref row, rowᴛ1);
        break;
    }}
    p.Value = v;
    return row[2];
}

partial struct tholder<B>
    where B : /* ~[3]int */ IArray<nint>, new()
{
    internal nint n;
    internal B row = GoArrayZero.Of<B>(3);
}

internal static @string holderWhole<B>(tholder<B> h, tholder<B> k, nint v)
    where B : /* ~[3]int */ IArray<nint>, new()
{
    h = h.ΔClone();
    k = k.ΔClone();

    var s = h.row[..];
    h.AssignFrom(k);
    s[2] = v;
    return fmt.Sprint(h.ΔClone());
}

internal static @string addrField<B>(tholder<B> hʗp, nint v)
    where B : /* ~[3]int */ IArray<nint>, new()
{
    ref var h = ref heap(hʗp.ΔClone(), out var Ꮡh);

    var q = Ꮡh.Ꮡrow.at<nint>(2);
    q.Value = v;
    return fmt.Sprint(h.ΔClone());
}

internal static void addrFieldPtr<B>(ж<tholder<B>> h, nint v)
    where B : /* ~[3]int */ IArray<nint>, new()
{
    var q = h.Ꮡrow.at<nint>(2);
    q.Value = v;
}

internal static @string addrSliceElem<B>(slice<B> ss, nint v)
    where B : /* ~[3]int */ IArray<nint>, new()
{
    var q = Ꮡ(ss, 1).at<nint>(2);
    q.Value = v;
    return fmt.Sprint(ss);
}

internal static @string addrFieldOfElem<B>(slice<tholder<B>> hs, nint v)
    where B : /* ~[3]int */ IArray<nint>, new()
{
    var q = Ꮡ(hs, 1).Ꮡrow.at<nint>(2);
    q.Value = v;
    return fmt.Sprint(hs);
}

internal static @string holderSwap<B>(tholder<B> h, tholder<B> k, nint v)
    where B : /* ~[3]int */ IArray<nint>, new()
{
    h = h.ΔClone();
    k = k.ΔClone();

    var s = h.row[..];
    (var hᴛ1, var kᴛ1) = (k.ΔClone(), h.ΔClone());
    h.AssignFrom(hᴛ1);
    k.AssignFrom(kᴛ1);
    s[2] = v;
    return fmt.Sprint(h.ΔClone(), k);
}

partial struct tbox<T> {
    internal T v;
}

internal static @string boxSwap<T>(tbox<T> a, tbox<T> b) {
    a = a.ΔClone();
    b = b.ΔClone();

    (var aᴛ1, var bᴛ1) = (b.ΔClone(), a.ΔClone());
    a.AssignFrom(aᴛ1);
    b.AssignFrom(bᴛ1);
    return fmt.Sprint(a, b);
}

internal static void setAt<B>(this ж<tholder<B>> Ꮡh, nint i, nint v)
    where B : /* ~[3]int */ IArray<nint>, new()
{
    var q = Ꮡh.Ꮡrow.at<nint>(i);
    q.Value = v;
}

partial struct towner<A>
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
{
    internal A arr = GoArrayZero.Of<A>(2);
}

internal static void leafAt<A>(this ж<towner<A>> Ꮡo, nint i, nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new()
{
    var q = Ꮡo.Ꮡarr.at<outer>(i).of(outer.Ꮡv);
    q.Value = v;
}

internal static void deferred<A>(this ж<towner<A>> Ꮡo, nint i, nint v)
    where A : /* ~[2]go2cs/ArrayElementBoxReceiverWrites.outer */ IArray<outer>, new() { GoFrame ᒐ = default; try
{
    defer(Ꮡo.Ꮡarr.at<outer>(i).of(outer.Ꮡinner).Set, v, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct row3 /*[3]nint*/;
partial struct rows2 /*[2]row3*/;

/*[2]*/ partial struct NP /*ж<array<outer>>*/;

internal static partial void main() {
    var ah = Ꮡ(new arrs());
    ah.at(arrs.Ꮡwsh, 1).Ꮡshard.Ꮡmu.Lock();
    fmt.Println("lock two down:", !ah.at(arrs.Ꮡwsh, 1).Ꮡshard.Ꮡmu.TryLock());
    ah.at(arrs.Ꮡarr, 1).Ꮡbase.Ꮡinner.Keep(1);
    fmt.Println("keep two down:", ah.arr[1].v, kept == ah.at(arrs.Ꮡarr, 1).of(outer.Ꮡinner));
    ah.at(arrs.Ꮡarr, 1).Ꮡbase.of(@base.Ꮡinner).Keep(2);
    fmt.Println("promoted keep:", ah.arr[1].v);
    var f = ah.at(arrs.Ꮡarr, 0).Ꮡbase.Ꮡinner.Keep;
    f(4);
    fmt.Println("method value:", ah.arr[0].v);
    ah.lockIn(0);
    fmt.Println("lock in method:", !ah.at(arrs.Ꮡwsh, 0).Ꮡshard.Ꮡmu.TryLock());
    explicitKeep(ah, 7);
    fmt.Println("explicit keep:", ah.arr[1].v);
    ah.hs[1].arr[2].@base.inner.Add(15);
    fmt.Println("two arrays:", ah.hs[1].arr[2].v);
    var ahp = Ꮡ(new holder[]{}.array(2, () => new()));
    (ahp.Value)[1].arr[2].inner.Add(15);
    fmt.Println("pointer to array:", ahp.Value[1].arr[2].v);

    var chp = new channel<ж<outer>>(1);
    var op = Ꮡ(new outer());
    chp.ᐸꟷ(op);
    (ᐸꟷ(chp)).Ꮡbase.Ꮡinner.Add(1);
    fmt.Println("received pointer:", op.v);
    chp.ᐸꟷ(op);
    (ᐸꟷ(chp)).Ꮡbase.Ꮡinner.Keep(8);
    fmt.Println("received pointer, dereferenced:", op.v, kept == op.of(outer.Ꮡinner));
    var chd = new channel<ж<deep>>(1);
    var dp = Ꮡ(new deep(new outer()));
    chd.ᐸꟷ(dp);
    (ᐸꟷ(chd)).of(deep.Ꮡbase).Ꮡinner.Keep(26);
    fmt.Println("received defined:", (~dp).v, kept == dp.of(deep.Ꮡinner));
    chd.ᐸꟷ(dp);
    (ᐸꟷ(chd).Value).@base.inner.Add(1);
    fmt.Println("received defined, dereferenced:", (~dp).v);
    chd.ᐸꟷ(dp);
    var q = (ᐸꟷ(chd)).of(deep.Ꮡbase).Ꮡinner;
    q.Add(5);
    fmt.Println("received address:", (~dp).v);

    ref var arr = ref heap(new array<outer>(2, () => new(nil)), out var Ꮡarr);
    coreKeep(Ꮡarr, 5);
    fmt.Println("core array keep:", arr[1].v, kept == Ꮡarr.at<outer>(1).of(outer.Ꮡinner));
    coreElem(Ꮡarr).Ꮡbase.Ꮡinner.Add(1);
    fmt.Println("core array element:", arr[1].v);
    corePtrKeep(Ꮡarr, 11);
    fmt.Println("core pointer keep:", arr[1].v, kept == Ꮡarr.at<outer>(1).of(outer.Ꮡinner));
    NP np = Ꮡarr;
    corePtrTwin(np, 12);
    fmt.Println("core pointer twin:", arr[1].v);
    corePtrAddr(np, 13);
    fmt.Println("core pointer address:", arr[0].v);
    var (a1, k, a0, a1b) = coreLocal<array<outer>, ᴀ2>(1);
    fmt.Println("core local:", a1, k, a0, a1b);
    coreDefer(Ꮡarr, 14);
    fmt.Println("core defer:", arr[1].v);
    fmt.Println("core first address:", coreFirstAddr<array<outer>, ᴀ2>(15));
    fmt.Println("core first element:", coreFirstElem<array<outer>, ᴀ2>(16));
    fmt.Println("core first leaf:", coreFirstLeaf<array<outer>, ᴀ2>(17));
    fmt.Println("core first range:", coreFirstRange<array<outer>, ᴀ2>(18));
    fmt.Println("core first named:", coreFirstNamed<array<outer>, ᴀ2>(19)[1].v);
    var (ᴛ1, ᴛ2, ᴛ3) = coreFirstCopy<array<outer>, ᴀ2>(20);
    fmt.Println(ᴛ1, ᴛ2, ᴛ3);
    array<outer> pa = new(2, () => new(nil));
    fmt.Println("core param:", coreParam(pa, 21), pa[0].v);
    array<outer> fa = new(2, () => new(nil));
    fmt.Println("follow set:", followSet(fa, 31), fa[0].v);
    fmt.Println("follow deep:", followDeep(fa, 32), fa[1].v);
    fmt.Println("follow inc:", followInc(fa), fa[0].v);
    fmt.Println("follow method:", followMeth(fa, 34), fa[0].v);
    fmt.Println("follow range:", followRange(fa, 35), fa[0].v, fa[1].v);
    array<array<nint>> fn = new(2, () => new(3));
    fmt.Println("follow nested:", followNested<array<array<nint>>, array<nint>>(fn, 36), fn[1][2]);
    fmt.Println("follow literal:", followLit(fa, 37), fa[0].v);
    var (ᴛ4, ᴛ5) = followLocal(fa, 38);
    fmt.Println(ᴛ4, ᴛ5);
    fmt.Println("follow two:", followTwo<array<array<nint>>, array<nint>, ᴀ2_3>(39));
    fmt.Println("follow defer local:", followDeferLocal<array<outer>, ᴀ2>(40));
    fmt.Println("follow defer named:", followDeferNamed<array<outer>, ᴀ2>(41)[0].v);
    fmt.Println("promoted receiver:", recvLocal<array<outer>, ᴀ2>(1), recvRange<array<outer>, ᴀ2>(5), recvClosure<array<outer>, ᴀ2>(6));
    fmt.Println("assign row:", assignRow<array<array<nint>>, array<nint>, ᴀ2_3, ᴀ3>(4), assignRow<rows2, row3, ᴀnone, ᴀnone>(42));
    fmt.Println("assign literal:", assignLit<array<array<nint>>, array<nint>, ᴀ2_3, ᴀ3>(5));
    var (ᴛ6, ᴛ7) = assignSwap<array<array<nint>>, array<nint>, ᴀ2_3>(6);
    fmt.Println(ᴛ6, ᴛ7);
    var (ᴛ8, ᴛ9) = assignSwap<rows2, row3, ᴀnone>(61);
    fmt.Println(ᴛ8, ᴛ9);
    fmt.Println("assign slice:", assignSlice<array<array<nint>>, array<nint>, ᴀ2_3, ᴀ3>(7));
    fmt.Println("assign add:", assignAdd<array<array<nint>>, array<nint>, ᴀ2_3, ᴀ3>(407));
    fmt.Println("assign whole:", assignWhole<array<outer>, ᴀ2>(8));
    fmt.Println("assign concrete:", assignConcrete(9));
    var z3 = array<nint>([1, 2, 3]);
    fmt.Println("assign paren:", assignParen<array<array<nint>>, array<nint>, ᴀ2_3, ᴀ3>(10));
    var (ᴛ10, ᴛ11) = assignRedeclare<array<nint>, ᴀ3>(z3, 11);
    fmt.Println(ᴛ10, ᴛ11);
    fmt.Println("assign range:", assignRange<array<array<nint>>, array<nint>, ᴀ3>(new array<nint>[]{z3.Clone(), z3.Clone()}.array(), 12));
    fmt.Println("named one:", namedOne<array<nint>, ᴀ3>(z3, 13));
    var (ᴛ12, ᴛ13) = namedTwo<array<nint>, ᴀ3>(z3, 14);
    fmt.Println(ᴛ12, ᴛ13);
    var ch3 = new channel<array<nint>>(1, ChanCargo.Of(null, new nint[] { 3 }));
    ch3.ᐸꟷ(z3.Clone());
    fmt.Println("assign select:", assignSelect<array<nint>, ᴀ3>(ch3, 15));
    fmt.Println("holder whole:", holderWhole(new tholder<array<nint>>(n: 1, row: array<nint>([3, 0, 0])), new tholder<array<nint>>(n: 5, row: array<nint>([3, 0, 0])), 16));
    fmt.Println("addr field:", addrField(new tholder<array<nint>>(row: array<nint>([0, 0, 0])), 17));
    var hp3 = Ꮡ(new tholder<array<nint>>(row: array<nint>([0, 0, 0])));
    addrFieldPtr(hp3, 18);
    fmt.Println("addr field ptr:", hp3.Value);
    hp3.setAt(1, 21);
    fmt.Println("addr receiver:", hp3.Value);
    var to = Ꮡ(new towner<array<outer>>(arr: array<outer>([new(), new()])));
    to.leafAt(0, 22);
    to.deferred(1, 23);
    fmt.Println("addr receiver leaf:", to.arr[0].v, to.arr[1].v);
    fmt.Println("holder swap:", holderSwap(new tholder<array<nint>>(n: 1, row: array<nint>([1, 1, 1])), new tholder<array<nint>>(n: 2, row: array<nint>([2, 2, 2])), 24));
    fmt.Println("holder swap named:", holderSwap(new tholder<row3>(n: 1, row: new row3(new nint[]{1, 1, 1}.array())), new tholder<row3>(n: 2, row: new row3(new nint[]{2, 2, 2}.array())), 25));
    fmt.Println("box swap:", boxSwap(new tbox<array<nint>>(array<nint>([1, 2])), new tbox<array<nint>>(array<nint>([3, 4]))), boxSwap(new tbox<@string>("a"), new tbox<@string>("b")));
    fmt.Println("addr slice elem:", addrSliceElem(GoReflect.WithElemDims(new array<nint>[]{new nint[]{}.array(3), new nint[]{}.array(3)}.slice(), 3), 19));
    fmt.Println("addr field of elem:", addrFieldOfElem(slice<tholder<array<nint>>>([new(row: array<nint>([0, 0, 0])), new(row: array<nint>([0, 0, 0]))]), 20));

    ah.at(arrs.Ꮡsh, 1).Ꮡmu.Lock();
    fmt.Println("one field:", !ah.at(arrs.Ꮡsh, 1).Ꮡmu.TryLock());
    var ah2 = Ꮡ(new arrs());
    ah2.at(arrs.Ꮡwsh, 0).of(wshard.Ꮡmu).Lock();
    fmt.Println("promoted:", !ah2.at(arrs.Ꮡwsh, 0).of(wshard.Ꮡmu).TryLock());
    var sl = slice<outer>([new(), new()]);
    Ꮡ(sl, 1).Ꮡbase.Ꮡinner.Keep(9);
    fmt.Println("slice:", sl[1].v, kept == Ꮡ(sl, 1).of(outer.Ꮡinner));
    ref var la = ref heap(new array<outer>(2, () => new(nil)), out var Ꮡla);
    Ꮡla.at<outer>(1).Ꮡbase.Ꮡinner.Keep(10);
    fmt.Println("local:", la[1].v, kept == Ꮡla.at<outer>(1).of(outer.Ꮡinner));
}

} // end main_package

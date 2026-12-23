namespace go;

using lib = ConstraintArrayLengthPackages.lib_package;
using fmt = fmt_package;
using Δsync = sync_package;
using ConstraintArrayLengthPackages;

partial class main_package {

partial struct pair<T>
    where T : /* ~[2]int | ~[]int */ IArray<nint>, new()
{
    internal nint n;
    internal T a = GoArrayZero.Of<T>(2);
    internal T b = GoArrayZero.Of<T>(2);
}

partial struct holder {
    internal @string name;
    internal pair<array<nint>> p;
    /*embed*/ internal pair<array<nint>> pair;
}

partial struct deep<T>
    where T : /* ~[2][3][2]int */ IArray<array<array<nint>>>, new()
{
    internal T v = GoArrayZero.Of<T>(2, 3, 2);
}

partial struct guarded<K>
    where K : /* lib.Key */ IArray<byte>, new()
{
    internal Δsync.Mutex mu;
    internal K last = GoArrayZero.Of<K>(4);
    internal ж<guarded<K>> next;
}

partial struct ptrs<K>
    where K : /* lib.Key */ IArray<byte>, new()
{
    internal ж<K> p;
    internal Func<K, K> f;
}

partial interface meth<ΔT> {
    //  Type constraints: ~[2]int
    // Derived operators: none
    nint sum();
}

partial struct two /*[2]nint*/;

internal static nint sum(this two t) {
    t = t.Clone();

    return t[0] + t[1];
}

partial struct withMethod<T>
    where T : meth<T>, IArray<nint>, new()
{
    internal T v;
}

internal static pair<array<nint>> global = new();
internal static slice<pair<array<nint>>> list = new slice<pair<array<nint>>>(1, () => new());

internal static K put<K>(this ж<guarded<K>> Ꮡg, K k)
    where K : /* lib.Key */ IArray<byte>, new() { GoFrame ᒐ = default; bool ᒐd1 = false; try
{
    k = k.ΔCopy();
    ref var g = ref Ꮡg.DerefOrNull();

    g.mu.Lock();
    /* defer g.mu.Unlock() */ ᒐd1 = true;
    var old = g.last.ΔCopy();
    global::go.golib.GoValueAssign.CopyInto(ref g.last, k);
    g.next = Ꮡ(new guarded<K>());
    return old;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡg.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static (K, bool) assert<K>(this ref guarded<K> g, any x)
    where K : /* lib.Key */ IArray<byte>, new()
{
    var (k, ok) = x._<K>(ᐧ, GoArrayZero.DimsOf<K>(4));
    return (k.ΔCopy(), ok);
}

internal partial struct local_inner<K> /*dyn*/ {
    internal K k = GoArrayZero.Of<K>(4);
    internal nint n;
}

internal static any local<K>(this ref guarded<K> g)
    where K : /* lib.Key */ IArray<byte>, new()
{
    local_inner<K> i = new();
    i.k[3] = 1;
    return i.k.ΔCopy();
}

internal static (K, nint) generics<K>(this ref guarded<K> g)
    where K : /* lib.Key */ IArray<byte>, new()
{
    var (z, ok) = lib.Last(slice<K>(default));
    _ = ok;
    return (z, len(lib.Zero<K>()));
}

partial struct three /*[3]nint*/;

partial struct kinds<T>
    where T : /* ~[]int | ~[3]int */ IArray<nint>, new()
{
}

internal static @string of<T>(this kinds<T> _, any x)
    where T : /* ~[]int | ~[3]int */ IArray<nint>, new()
{
    switch (x.type()) {
    case {} ΔvΔ1 when ΔvΔ1._<T>(out var vΔ1, GoArrayZero.DimsOf<T>(3)): {
        vΔ1 = vΔ1.ΔCopy();
        return fmt.Sprint("T", vΔ1);
    }
    case null: {
        return fmt.Sprint("nil", GoArrayZero.New<T>(3).ValueSlot);
    }}
    var (v, ok) = x._<T>(ᐧ, GoArrayZero.DimsOf<T>(3));
    return fmt.Sprint(ok, v.ΔCopy());
}

internal static @string kind<T, Tᴀ>(any x)
    where T : /* ~[]int | ~[3]int */ IArray<nint>, new()
    where Tᴀ : IGoArrayDims
{
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<T>(out var _, Tᴀ.Dims): {
        return "T";
    }}

    return "other";
}

private sealed class ᴀ3 : IGoArrayDims { public static nint[] Dims { get; } = [3]; }

internal static slice<K> /*out*/ recvAll<K>(params variadic<K> ksʗp)
    where K : /* lib.Key */ IArray<byte>, new()
{
    slice<K> @out = default;
    var ks = ksʗp.sslice();

    var c = new channel<K>(len(ks), ChanCargo.Of(null, GoArrayZero.DimsOf<K>(4)));
    foreach (var (_, vᴛ1) in range(ks)) {
        var k = vᴛ1.ΔCopy();

        c.ᐸꟷ(k.ΔCopy());
    }
    close(c);
    foreach (var _ᴛ1 in range(len(ks) + 1)) {
        @out = append(@out, ᐸꟷ(c));
    }
    return @out;
}

internal static slice<K> grow<K, Kᴀ>(nint n)
    where K : /* lib.Key */ IArray<byte>, new()
    where Kᴀ : IGoArrayDims
{
    slice<K> s = default;
    s = appendꓸꓸꓸ(s, new slice<K>(n, () => GoArrayZero.Of<K, Kᴀ>()));
    K k = GoArrayZero.Of<K, Kᴀ>();
    return append(s, k.ΔCopy());
}

private sealed class ᴀ4 : IGoArrayDims { public static nint[] Dims { get; } = [4]; }

internal static void main() {
    global.a[1] = 1;
    list[0].b[0] = 2;
    list = append(list, new pair<array<nint>>(n: 3, a: new(2), b: new(2)));
    fmt.Println(global, list, /* len(list[1].a) */ (nint)2);
    var h = new holder(name: "h", p: new());
    (h.p.a[0], h.b[1]) = (4, 5);
    fmt.Println(h);
    var arr = new pair<array<nint>>[]{}.array(2, () => new());
    arr[1].a[1] = 6;
    fmt.Println(arr, new pair<slice<nint>>[]{}.array(3)[0].a == nil);
    deep<array<array<array<nint>>>> d = new();
    d.v[1][2][1] = 7;
    fmt.Println(d);

    var g = Ꮡ(new guarded<array<byte>>());
    fmt.Println(g.put(array<byte>(4, [1])), g.last.Clone(), g.next.last.Clone(), g.next.next == nil);
    var (ᴛ1, ᴛ2) = g.assert((@string)"no");
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = g.assert(array<byte>(4, [5]));
    fmt.Println(ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6) = g.assert(array<byte>(5, [5]));
    fmt.Println(ᴛ5, ᴛ6);
    fmt.Println(kind<slice<nint>, ᴀnone>(slice<nint>([1])), kind<array<nint>, ᴀ3>(new nint[]{}.array(3)), kind<array<nint>, ᴀ3>(new nint[]{}.array(4)), kind<three, ᴀnone>(new three(new nint[3].array())), kind<three, ᴀnone>(new nint[]{}.array(3)));
    fmt.Println(new kinds<slice<nint>>().of(slice<nint>([1])), new kinds<array<nint>>().of(new nint[]{}.array(3)), new kinds<array<nint>>().of(new nint[]{}.array(4)), new kinds<three>().of(new three(new nint[3].array())));
    fmt.Println(g.local());
    var (ᴛ7, ᴛ8) = g.generics();
    fmt.Println(ᴛ7, ᴛ8);
    fmt.Println((recvAll(array<byte>(4, [1]), array<byte>(4, [2]))).OrTypedNil(4L), (grow<array<byte>, ᴀ4>(1)).OrTypedNil(4L));
    ptrs<array<byte>> q = default;
    fmt.Println(q.p == nil, q.f == nil);

    lib.Box<array<byte>> b = new();
    b.Bump();
    var (ᴛ9, ᴛ10) = b.Bump();
    fmt.Println(ᴛ9, ᴛ10);
    var c = new lib.Box<array<byte>>();
    var (ᴛ11, ᴛ12) = c.Bump();
    fmt.Println(ᴛ11, ᴛ12);
    var e = new lib.Box<array<byte>>(Open: array<byte>(4, [9]));
    var (ᴛ13, ᴛ14) = e.Bump();
    fmt.Println(ᴛ13, ᴛ14);
    fmt.Println(lib.Zero<array<byte>>(), @new<lib.Box<array<byte>>>().Open.Clone());

    withMethod<two> w = new();
    w.v[1] = 8;
    fmt.Println(w.v.sum(), w.ΔClone());
    var x = global.ΔClone();
    x.a[0] = 9;
    fmt.Println(x == global, x.a, global.a);
    func([GoFunc("main.func1")] () => {
        global.AssignFrom(new pair<array<nint>>());
        global.b[1]++;
    })();
    fmt.Println(global);
}

} // end main_package

namespace go;

using fmt = fmt_package;
using iter = iter_package;
using maps = maps_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

public static @string String(this ref T t) { return "T"; }

public delegate nint F(nint _);
partial struct M /*map[@string, ж<T>]*/;
partial struct S /*[2]nint*/;
partial struct P /*ж<T>*/;

internal static partial (slice<@string> ks, slice<@string> vs) genRange<K, V>(map<K, V> m) {
    slice<@string> ks = default;
    slice<@string> vs = default;

    any k = default;
    ref var v = ref heap<any>(out var Ꮡv);
    foreach (var (kᴛ1, vᴛ1) in m) {
        k = (kᴛ1.ΔCopy()).OrTypedNilOf();
        v = (vᴛ1.ΔCopy()).OrTypedNilOf();

        ks = append(ks, fmt.Sprintf("%T %v"u8, k, k == nil));
        var evalᴛ1 = v == nil;
        var evalᴛ2 = fmt.Sprintf("%T %v"u8, v, evalᴛ1);
        vs = append(vs, evalᴛ2);
    }
    var values = maps.Values<map<K, V>, K, V>(m);
    // for v = range values
    var rangeᴛ1 = new golib.RangeFuncState();
    values([GoFunc("genRange[...]-range1")] (V pᴛ1) => {
        Ꮡv.ValueSlot = (pᴛ1.ΔCopy()).OrTypedNilOf();
        rangeᴛ1.Enter();
        var evalᴛ3 = Ꮡv.ValueSlot == nil;
        var evalᴛ4 = fmt.Sprintf("%T %v"u8, Ꮡv.ValueSlot, evalᴛ3);
        vs = append(vs, evalᴛ4);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return (ks, vs);
}

internal static iter.Seq2<ж<T>, F> seq() {
    var walk = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("seq.func1")] (Func<ж<T>, F, bool> y) => {
        y(nil, default);
    };
    return (walk is {} fnᴛ1 ? new iter.Seq2<ж<T>, F>(fnᴛ1) : null);
}

internal static (ж<T>, F, @unsafe.Pointer, M) quad() { return (default, default, default, default); }
internal static (/*[3]*/ ж<array<nint>>, slice<array<nint>>, P, S) dims() { return (ж<array<nint>>.NilBoxOfDims(3L), default, default, new S(new nint[]{1, 2}.array())); }

partial struct G<X> {
    internal any v;
}

internal static partial error /*err*/ set<X>(this ref G<X> g, Func<(X, error)> f) {
    error err = default;

    var (ᴛ1, ᴛ2) = f();
    (g.v, err) = ((ᴛ1).OrTypedNilOf(), ᴛ2);
    return err;
}

internal static partial void kinds() {
    ref var v = ref heap<any>(out var Ꮡv);
    ref var k = ref heap<any>(out var Ꮡk);
    foreach (var (_, vᴛ1) in range(slice<F>([default]))) {
        v = (vᴛ1).OrTypedNilFunc();

        fmt.Printf("%T %v\n"u8, v, v == nil);
    }
    foreach (var (_, vᴛ2) in range(new S[]{new nint[]{1, 2}.array(), new nint[]{3, 4}.array()}.array())) {
        v = vᴛ2.Clone();

        fmt.Printf("%T %v\n"u8, v, v);
    }
    foreach (var (kᴛ1, _) in new map<ж<T>, nint>{[default] = 1}) {
        k = kᴛ1.OrTypedNil();

        fmt.Printf("%T %v\n"u8, k, k == nil);
    }
    var ch = new channel<ж<T>>(1);
    ch.ᐸꟷ(default);
    close(ch);
    foreach (var iᴛ1 in ch) {
        v = iᴛ1.OrTypedNil();
        fmt.Printf("%T %v\n"u8, v, v == nil);
    }
    // for k, v = range seq()
    var seqᴛ1 = seq();
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("kinds-range1")] (ж<T> pᴛ1, F pᴛ2) => {
        Ꮡk.ValueSlot = pᴛ1.OrTypedNil();
        Ꮡv.ValueSlot = (pᴛ2).OrTypedNilFunc();
        rangeᴛ1.Enter();
        fmt.Printf("%T %v %T %v\n"u8, Ꮡk.ValueSlot, Ꮡk.ValueSlot == nil, Ꮡv.ValueSlot, Ꮡv.ValueSlot == nil);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    foreach (var (_, vᴛ3) in range(slice<error>([default]))) {
        v = vᴛ3;

        fmt.Printf("%T %v\n"u8, v, v == nil);
    }
    foreach (var (iᴛ2, rᴛ1) in (@string)"é") {
        k = iᴛ2;
        v = rᴛ1;

        fmt.Printf("%T %T\n"u8, k, v);
    }
    foreach (var iᴛ3 in range(2)) {
        k = iᴛ3;
        fmt.Printf("%T\n"u8, k);
    }
    fmt.Stringer s = default;
    foreach (var (_, vᴛ4) in range(slice<ж<T>>([default]))) {
        s = new TжStringer(vᴛ4);

        fmt.Printf("%T %v\n"u8, s, s == nil);
    }
    foreach (var (_, vᴛ5) in range(slice<V>([new(1)]))) {
        s = vᴛ5;

        fmt.Printf("%T %v\n"u8, s, s);
    }
    error er = default;
    foreach (var (kᴛ2, vᴛ6) in new map<E, nint>{[new(2)] = 1}) {
        er = kᴛ2;
        k = vᴛ6;

        fmt.Printf("%T %v %T\n"u8, er, er, k);
    }
    var (ᴛ3, ᴛ4) = genRange(new map<@string, ж<T>>{["a"] = default});
    fmt.Println(ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6) = genRange(GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new map<S, S>{[new nint[]{1}.array(2)] = new nint[]{2}.array(2)}, 2), 2));
    fmt.Println(ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8) = genRange(new map<nint, error>{[1] = default});
    fmt.Println(ᴛ7, ᴛ8);
    array<any> a = new(4);
    var (ᴛ9, ᴛ10, ᴛ11, ᴛ12) = quad();
    (a[0], a[1], a[2], a[3]) = (ᴛ9.OrTypedNil(), (ᴛ10).OrTypedNilFunc(), @unsafe.Pointer.OrTypedNil(ᴛ11), ᴛ12);
    fmt.Printf("%T %T %T %T\n"u8, a[0], a[1], a[2], a[3]);
    fmt.Println(a[0] == nil, a[1] == nil, a[2] == nil, a[3] == nil);
    var (ᴛ13, ᴛ14, ᴛ15, ᴛ16) = dims();
    (a[0], a[1], a[2], a[3]) = (ᴛ13.OrTypedNil(3L), ᴛ14.OrTypedNil(2L), ᴛ15, ᴛ16);
    fmt.Printf("%T %T %T %T\n"u8, a[0], a[1], a[2], a[3]);
    fmt.Println(a[0] == nil, a[1] == nil, a[2] == nil, a[3]);
    var (ᴛ17, ᴛ18, ᴛ19, ᴛ20) = quad();
    (k, v, _, a[0]) = (ᴛ17.OrTypedNil(), (ᴛ18).OrTypedNilFunc(), ᴛ19, ᴛ20);
    fmt.Println(k == nil, v == nil, a[0] == nil);
    var (x, y, z, w) = quad();
    fmt.Println(x == nil, y == nil, z == nil, w == nil);
    var g = Ꮡ(new G<ж<T>>());
    fmt.Println(g.set([GoFunc("kinds.func1")] () => (default, default)), g.v == nil);
    var h = Ꮡ(new G<nint>());
    fmt.Println(h.set([GoFunc("kinds.func2")] () => (7, default)), h.v);
    var e = Ꮡ(new G<error>());
    fmt.Println(e.set([GoFunc("kinds.func3")] () => (default, default)), e.v == nil);
    var m = new map<@string, any>{};
    nint i = 0;
    var evalᴛ1 = fmt.Sprint(i);

    var (ᴛ21, ᴛ22) = func([GoFunc("kinds.func4")] (ж<T>, nint) () => {
        i = 5;
        return (default, 9);
    })();
    (m[evalᴛ1], i) = (ᴛ21.OrTypedNil(), ᴛ22);
    fmt.Println(len(m), m["0"] == nil, i);
}

partial struct V {
    internal nint n;
}

public static @string String(this V v) { return fmt.Sprint("V", v.n); }

partial struct E {
    internal nint n;
}

public static @string Error(this E e) { return fmt.Sprint("E", e.n); }

} // end main_package

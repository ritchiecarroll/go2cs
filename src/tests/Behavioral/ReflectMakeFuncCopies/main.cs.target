global using vals = go.slice<go.reflect_package.Value>;

namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct S {
    public nint N;
    public array<nint> A = new(2);
}
partial interface Shower {
    nint Show();
}

public static nint Show(this S s) {
    s = s.ΔClone();

    return s.A[0];
}

internal static F mk<F, Fᴺ>(Func<slice<reflect.Value>, slice<reflect.Value>> body) {
    return reflect.MakeFunc(reflect.TypeFor<Fᴺ>(), body).Interface()._<F>([]);
}

partial struct arr /*[2]nint*/;

partial struct deep {
    /*embed*/ public S S;
    public array<array<nint>> M = new(2, () => new(2));
    public ж<nint> P;
}

internal static partial void main() {
    var same = [GoFunc("main.func1")] (vals aΔ1) => aΔ1;
    var x = array<nint>([1, 2, 3]);
    ref var s = ref heap<S>(out var Ꮡs);
    s = new S(1, array<nint>([2, 3]));
    var y = mk<Func<array<nint>, array<nint>>, Func<array<nint>, array<nint>>>(same)(x);
    y[0] = 100;
    var t = mk<Func<S, S>, Func<S, S>>(same)(s);
    s.A[0] = 50;
    fmt.Println("back", x, y, s, t);

    ref var kept = ref heap<vals>(out var Ꮡkept);
    var keep = [GoFunc("main.func2")] vals (vals aΔ2) => {
        Ꮡkept.ValueSlot = appendꓸꓸꓸ(Ꮡkept.ValueSlot, aΔ2);
        return default;
    };
    mk<Action<array<nint>, S, ж<S>, slice<nint>, any, Shower>, Action<array<nint>, S, ж<S>, slice<nint>, any, Shower>>(keep)(x, s, Ꮡs, x[..], x.Clone(), s.ΔClone());
    (x[1], s.A[1]) = (200, 60);
    foreach (var (i, k) in range(kept)) {
        if (i == 2) {
            fmt.Println("kept", k.Elem(), k.CanAddr(), k.CanSet());
            continue;
        }
        fmt.Println("kept", k, k.CanAddr(), k.CanSet());
    }
    var (p, q) = (array<nint>([1, 1]), array<nint>([2, 2]));
    var (r, u) = mk<Func<array<nint>, array<nint>, (array<nint>, array<nint>)>, Func<array<nint>, array<nint>, (array<nint>, array<nint>)>>([GoFunc("main.func3")] (vals aΔ3) => slice<reflect.Value>([aΔ3[1], aΔ3[0]]))(p, q);
    (p[0], q[0]) = (7, 8);
    r[1] = 9;
    fmt.Println("swap", p, q, r, u);

    ref var held = ref heap(new array<nint>(2), out var Ꮡheld);

    held = array<nint>([1, 2]);
    ref var hs = ref heap(new S(), out var Ꮡhs);

    hs = new S(1, array<nint>([1, 2]));
    var get = mk<Func<(array<nint>, S)>, Func<(array<nint>, S)>>([GoFunc("main.func4")] (vals _Δp0) => slice<reflect.Value>([reflect.ValueOf(Ꮡheld).Elem(), reflect.ValueOf(Ꮡhs).Elem()]));
    var (a, b) = get();
    (a[0], b.A[0]) = (10, 20);
    (held[1], hs.A[1]) = (30, 40);
    fmt.Println("variable", a, b, held, hs);
    var one = mk<Func<array<nint>>, Func<array<nint>>>([GoFunc("main.func5")] (vals _Δp0) => slice<reflect.Value>([reflect.ValueOf(Ꮡheld).Elem()]));
    var c = one();
    var d = one();
    c[0] = 77;
    fmt.Println("one", c, d, held);
    ref var cache = ref heap(new reflect.Value(), out var Ꮡcache);

    cache = reflect.ValueOf(array<nint>([5, 6]));
    var cacheʗ1 = cache;
    var cg = mk<Func<array<nint>>, Func<array<nint>>>([GoFunc("main.func6")] (vals _Δp0) => slice<reflect.Value>([cacheʗ1]));
    var e = cg();
    e[0] = 55;
    fmt.Println("cached", e.Clone(), cg(), cache);
    ref var vk = ref heap<vals>(out var Ꮡvk);
    var va = mk<Funcꓸꓸꓸ<array<nint>, array<nint>, array<nint>>, Funcꓸꓸꓸ<array<nint>, array<nint>, array<nint>>>([GoFunc("main.func7")] (vals aΔ4) => {
        Ꮡvk.ValueSlot = appendꓸꓸꓸ(Ꮡvk.ValueSlot, aΔ4);
        return slice<reflect.Value>([aΔ4[1].Index(0)]);
    });
    var l = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    var h = va(p, l.ꓸꓸꓸ);
    (p[0], l[0][0]) = (70, 71);
    h[1] = 72;
    fmt.Println("variadic", h.Clone(), vk[0], vk[1], l.OrTypedNil(2L));
    var fv = reflect.MakeFunc(reflect.TypeFor<Func<array<nint>, array<nint>>>(), same);
    ref var @in = ref heap<array<nint>>(array<nint>([1, 2]), out var Ꮡin);
    var o = fv.Call(slice<reflect.Value>([reflect.ValueOf(@in.Clone())]))[0];
    var o2 = fv.Call(slice<reflect.Value>([reflect.ValueOf(Ꮡin).Elem()]))[0];
    @in[0] = 5;
    var evalᴛ1 = o.CanSet();
    fmt.Println("call", o, o2, @in.Clone(), evalᴛ1);
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func8")] () => { GoFrame ᒐ = default; try {
        ref var z = ref heap<array<nint>>(array<nint>([1, 2]), out var Ꮡz);
        defer(mk<Action<array<nint>>, Action<array<nint>>>([GoFunc("main.func8.1")] (vals aΔ5) => {
            fmt.Println("deferred", aΔ5[0], Ꮡz.Value.Clone());
            return default;
        }), Ꮡz.Value.Clone(), ref ᒐ);
        Ꮡz.Value[0] = 3;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var m = GoReflect.WithMapElemDims(new map<@string, array<nint>>{}, 2);
    var mʗ1 = m;
    mk<Action<array<nint>>, Action<array<nint>>>([GoFunc("main.func9")] (vals aΔ6) => {
        reflect.ValueOf(mʗ1.OrTypedNil(2L)).SetMapIndex(reflect.ValueOf("k"), aΔ6[0]);
        return default;
    })(@in);
    @in[1] = 6;
    fmt.Println("stored", m.OrTypedNil(2L), @in);

    var na = new arr(new nint[]{1, 2}.array());
    var nb = mk<Func<array<nint>, arr>, Func<array<nint>, arr>>(same)(na);
    var nc = mk<Func<arr, array<nint>>, Func<arr, array<nint>>>(same)(na);
    (na[0], nb[1]) = (11, 12);
    fmt.Println("named", na, nb, nc);
    var da = new deep(s.ΔClone(), new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.array(), @new<nint>());
    var db = mk<Func<deep, deep>, Func<deep, deep>>(same)(da);
    var dm = mk<Func<array<array<nint>>, array<array<nint>>>, Func<array<array<nint>>, array<array<nint>>>>(same)(da.M);
    (da.A[0], da.M[0][0], db.M[1][1], dm[1][0], da.P.Value) = (-1, -2, -3, -4, 5);
    fmt.Println("deep", da.S, da.M, db.S, db.M, dm, db.P.Value);
    var nine = mk<Func<array<nint>, array<nint>, array<nint>, array<nint>, array<nint>, array<nint>, array<nint>, array<nint>, array<nint>, (array<nint>, array<nint>, array<nint>, array<nint>, array<nint>, array<nint>, array<nint>, array<nint>, array<nint>)>, Func<array<nint>, array<nint>, array<nint>, array<nint>, array<nint>, array<nint>, array<nint>, array<nint>, array<nint>, (array<nint>, array<nint>, array<nint>, array<nint>, array<nint>, array<nint>, array<nint>, array<nint>, array<nint>)>>(same);
    var w = array<nint>([3]);
    var (_, _, _, _, _, _, _, r8, r9) = nine(w, w, w, w, w, w, w, w, w);
    (w[0], r8[0]) = (4, 5);
    fmt.Println("nine", w, r8, r9);
}

} // end main_package

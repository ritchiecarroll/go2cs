namespace go;

using fmt = fmt_package;
using Δmath = math_package;
using Δsync = sync_package;

partial class main_package {

internal partial struct a_type /*dyn*/ {
    public nint X, Y;
}

internal static any a() { return new a_type(1, 2); }
internal partial struct b_type /*dyn*/ {
    public nint X, Y;
}

internal static any b() { return new b_type(1, 2); }

internal partial struct unexported_type /*dyn*/ {
    internal nint x;
}

internal static any unexported() { return new unexported_type(1); }
internal partial struct nested_type_In /*dyn*/ {
    public nint N;
}

internal partial struct nested_type /*dyn*/ {
    public nested_type_In In;
}

internal static any nested() { return new nested_type(new nested_type_In(3)); }
internal partial struct nested2_type_In /*dyn*/ {
    public nint N;
}

internal partial struct nested2_type /*dyn*/ {
    public nested2_type_In In;
}

internal static any nested2(nint n) {
    return new nested2_type(new nested2_type_In(n));
}
internal partial struct tagged_type /*dyn*/ {
    public nint X; /*`k:"v"`*/
}

internal static any tagged() {
    return new tagged_type(1);
}
internal partial struct untagged_type /*dyn*/ {
    public nint X;
}

internal static any untagged() { return new untagged_type(1); }
internal partial struct blank_type /*dyn*/ {
    public nint A;
    internal nint _;
}

internal static any blank(nint n) {
    return new blank_type(A: n);
}
internal partial struct blank2_type /*dyn*/ {
    public nint A;
    internal nint _;
}

internal static any blank2(nint n) {
    return new blank2_type(A: n);
}

internal partial struct arr_type_L /*dyn*/ {
    public nint N;
}

internal partial struct arr_type /*dyn*/ {
    public array<arr_type_L> L = new(2);
}

internal static any arr(nint n) { return new arr_type(array<arr_type_L>([new(1), new(n)])); }
internal partial struct arr2_type_L /*dyn*/ {
    public nint N;
}

internal partial struct arr2_type /*dyn*/ {
    public array<arr2_type_L> L = new(2);
}

internal static any arr2(nint n) { return new arr2_type(array<arr2_type_L>([new(1), new(n)])); }

internal partial struct refs_type /*dyn*/ {
    public ж<nint> P;
    public channel<nint> C;
    public error E;
    public any V;
}

internal static any refs(ж<nint> p, channel<nint> c, error e, any v) {
    return new refs_type(p, c, e, v);
}
internal partial struct refs2_type /*dyn*/ {
    public ж<nint> P;
    public channel<nint> C;
    public error E;
    public any V;
}

internal static any refs2(ж<nint> p, channel<nint> c, error e, any v) {
    return new refs2_type(p, c, e, v);
}

internal partial struct inner_type_P /*dyn*/ {
    public nint N;
}

internal partial struct inner_type /*dyn*/ {
    public ж<inner_type_P> P;
}

internal static any inner() { return new inner_type(); }
internal partial struct inner2_type_P /*dyn*/ {
    public nint N;
}

internal partial struct inner2_type /*dyn*/ {
    public ж<inner2_type_P> P;
}

internal static any inner2() { return new inner2_type(); }

internal partial struct float_type /*dyn*/ {
    public float64 F;
}

internal static any @float(float64 f) { return new float_type(f); }
internal partial struct float2_type /*dyn*/ {
    public float64 F;
}

internal static any float2(float64 f) { return new float2_type(f); }

internal partial struct fn_type /*dyn*/ {
    public Action F;
}

internal static any fn() { return new fn_type(); }

internal partial struct generic_type<T> /*dyn*/ {
    public T A, B;
}

internal static any generic<T>(T t) { return new generic_type<T>(t.ΔCopy(), t.ΔCopy()); }
internal partial struct genericEqual_type<T> /*dyn*/ {
    public T A, B;
}

internal static bool genericEqual<T>(any x, T t) { return AreEqual(new genericEqual_type<T>(t.ΔCopy(), t.ΔCopy()), x); }

partial struct holder {
    internal any v;
}

internal static readonly ж<Δsync.Map> Ꮡcache = new StaticBox<Δsync.Map>(default(Δsync.Map));
internal static ref Δsync.Map cache => ref ((StaticBox<Δsync.Map>)Ꮡcache).ValueSlot;

internal partial struct store_key /*dyn*/ {
    internal @string user, repo;
}

internal static void store(@string user, @string repo, nint n) { Ꮡcache.Store(new store_key(user, repo), n); }
internal static (any, bool) load(@string user, @string repo) {
    return Ꮡcache.Load(new store_key(user, repo));
}

internal partial struct main_type /*dyn*/ {
    public nint X, Y;
}

internal partial struct main_typeᴛ1 /*dyn*/ {
    internal nint x;
}

internal partial struct main_typeᴛ2 /*dyn*/ {
    public nint A, B;
}

internal partial struct main_x /*dyn*/ {
    public @string A, B;
}

internal partial struct main_typeᴛ3 /*dyn*/ {
    public Action F;
}

internal static void main() { GoFrame ᒐ = default; try {
    fmt.Println(AreEqual(a(), b()), !AreEqual(a(), b()), AreEqual(a(), ((any)new main_type(1, 2))), AreEqual(a(), ((any)new main_type(1, 3))));
    fmt.Println(AreEqual(unexported(), ((any)new main_typeᴛ1(1))), AreEqual(nested(), nested2(3)), AreEqual(nested(), nested2(4)), AreEqual(tagged(), untagged()));
    fmt.Println(AreEqual(blank(1), blank2(1)), AreEqual(blank(1), blank2(2)), AreEqual(arr(2), arr2(2)), AreEqual(arr(2), arr2(3)), AreEqual(inner(), inner2()));

    ref var n = ref heap<nint>(out var Ꮡn);
    n = 1;
    var c = new channel<nint>(0);
    ж<nint> nilp = default;
    fmt.Println(AreEqual(refs(Ꮡn, c, default, (nint)1), refs2(Ꮡn, c, default, (nint)1)), AreEqual(refs(Ꮡn, c, default, (nint)1), refs2(@new<nint>(), c, default, (nint)1)),
        AreEqual(refs(nil, default, default, default), refs2(nil, default, default, default)), AreEqual(refs(nil, default, default, default), refs2(nil, default, default, nilp.OrTypedNil())));
    fmt.Println(AreEqual(@float(1D), float2(1D)), AreEqual(@float(Δmath.NaN()), float2(Δmath.NaN())), AreEqual(@float(0D), float2(Δmath.Copysign(0D, -1D))));

    var m = new map<any, @string>{[a()] = "a"};
    m[b()] = "b";
    fmt.Println(len(m), m[new main_type(1, 2)]);
    delete(m, (any)new main_type(1, 2));
    fmt.Println(len(m));
    var seen = new map<holder, bool>{[new(a())] = true};
    var evalᴛ1 = b();
    var evalᴛ2 = a();
    var evalᴛ3 = b();
    var evalᴛ4 = new holder(evalᴛ2) == new holder(evalᴛ3);
    var evalᴛ5 = a();
    var evalᴛ6 = b();
    fmt.Println(seen[new holder(evalᴛ1)], evalᴛ4, array<any>([evalᴛ5]) == array<any>([evalᴛ6]));
    store("go", "tools", 7);
    var (ᴛ1, ᴛ2) = load("go", "tools");
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = load("go", "text");
    fmt.Println(ᴛ3, ᴛ4);

    switch (a()) {
    case var ᴛ when AreEqual(ᴛ, b()): {
        fmt.Println("same");
        break;
    }
    default: {
        fmt.Println("other");
        break;
    }}

    fmt.Println(AreEqual(generic<nint>(1), ((any)new main_typeᴛ2(1, 1))), genericEqual((@string)"s", (@string)"s"), genericEqual(new main_x("s", "s"), (@string)"s"),
        genericEqual<nint>(generic<nint>(2), 2), genericEqual<nint>(generic((int8)2), 2));

    defer([GoFunc("main.func1")] () => {
        fmt.Println(recover());
    }, ref ᒐ);
    fmt.Println(AreEqual(fn(), ((any)new main_typeᴛ3())));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package

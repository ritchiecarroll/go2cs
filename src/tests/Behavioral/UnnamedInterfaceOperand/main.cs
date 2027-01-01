namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {


    partial interface Δtype /*dyn*/ {
        nint A();
    }
internal static channel<Δtype> a = new channel<Δtype>(1);

    partial interface Δtypeᴛ1 /*dyn*/ {
        nint B();
    }
internal static map<@string, Δtypeᴛ1> b = new map<@string, Δtypeᴛ1>();

    partial interface Δtypeᴛ2 /*dyn*/ {
        nint C();
    }
internal static slice<Δtypeᴛ2> c = new slice<Δtypeᴛ2>(1);

    partial interface Δtypeᴛ3 /*dyn*/ {
        nint D();
    }
internal static ж<Δtypeᴛ3> d = @new<Δtypeᴛ3>();

internal partial interface e_func_v /*dyn*/ {
    nint E();
}
[GoLazy] partial class lazyᴛe { internal static map<@string, Func<e_func_v, nint>> e = new map<@string, Func<e_func_v, nint>>{["e"] = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func1")] (e_func_v v) => v.E()}; }

partial interface Δtypeᴛ4 /*dyn*/ {
    nint F();
}
internal static slice<map<@string, Δtypeᴛ4>> f = [new map<@string, Δtypeᴛ4>{["f"] = ((n)6)}];

    partial interface Δtypeᴛ5 /*dyn*/ {
        nint G();
    }
internal static map<Δtypeᴛ5, bool> g = new map<Δtypeᴛ5, bool>();

    partial interface Δtypeᴛ6 /*dyn*/ {
        nint H();
    }
internal static channel<ж<Δtypeᴛ6>> h = new channel<ж<Δtypeᴛ6>>(1);

    partial interface Δtypeᴛ7 /*dyn*/ {
        nint I();
    }
internal static slice<Δtypeᴛ7> i = append(slice<Δtypeᴛ7>(default), (Δtypeᴛ7)((n)9));

    partial interface Δtypeᴛ8 /*dyn*/ {
        nint J();
    }
internal static map<@string, slice<channel<Δtypeᴛ8>>> j = new map<@string, slice<channel<Δtypeᴛ8>>>();

partial interface Δtypeᴛ9 /*dyn*/ {
    nint K();
}
internal static array<Δtypeᴛ9> k = array<Δtypeᴛ9>(2, [((n)1)]);

partial struct n /*num:nint*/;

internal static nint A(this n v) { return (nint)v + 1; }
internal static nint B(this n v) { return (nint)v + 2; }
internal static nint C(this n v) { return (nint)v + 3; }
internal static nint D(this n v) { return (nint)v + 4; }
internal static nint E(this n v) { return (nint)v + 5; }
internal static nint F(this n v) { return (nint)v + 6; }
internal static nint G(this n v) { return (nint)v + 7; }
internal static nint H(this n v) { return (nint)v + 8; }
internal static nint I(this n v) { return (nint)v + 9; }
internal static nint J(this n v) { return (nint)v + 10; }
internal static nint K(this n v) { return (nint)v + 11; }
internal static nint L(this n v) { return (nint)v + 12; }
internal static nint M(this n v) { return (nint)v + 13; }

internal partial interface local_type /*dyn*/ {
    nint L();
}

internal partial interface local_typeᴛ1 /*dyn*/ {
    nint M();
}

internal static partial (nint, nint) local() {
    var l = new channel<local_type>(1);
    l.ᐸꟷ(((n)1));
    var m = new map<nint, local_typeᴛ1>();
    m[2] = ((n)2);
    return ((ᐸꟷ(l)).L(), m[2].M());
}

internal static partial void main() {
    a.ᐸꟷ(((n)1));
    b["x"] = ((n)1);
    c[0] = ((n)1);
    d.ValueSlot = ((n)1);
    g[((n)3)] = true;
    ref var hv = ref heap<Δtypeᴛ6>(out var Ꮡhv);
    hv = ((n)1);
    h.ᐸꟷ(Ꮡhv);
    j["j"] = append(j["j"], new channel<Δtypeᴛ8>(1));
    j["j"][0].ᐸꟷ(((n)1));
    fmt.Println((ᐸꟷ(a)).A(), b["x"].B(), c[0].C(), (d.ValueSlot).D(), e["e"]((n)1), f[0]["f"].F(), g[((n)3)], g[((n)4)], (ᐸꟷ(h).ValueSlot).H(), i[0].I(), (ᐸꟷ(j["j"][0])).J(), k[0].K(), k[1] == nil);
    var (ᴛ1, ᴛ2) = local();
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Printf("%T %T\n"u8, a, b);
}

} // end main_package

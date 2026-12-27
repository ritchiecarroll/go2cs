global using BS = go.main_package.Box<go.UnnamedTypesInTypes.lib_package.Page_Two>;

namespace go;

using fmt = fmt_package;
using lib = UnnamedTypesInTypes.lib_package;
using UnnamedTypesInTypes;

partial class main_package {

partial struct FN /*map[@string, Func<nint, global::go.UnnamedTypesInTypes.lib_package.Funcsᴛ1>]*/;

partial struct FM /*map[@string, Func<global::go.UnnamedTypesInTypes.lib_package.Page_Twoᴛ2, global::go.UnnamedTypesInTypes.lib_package.Page_Twoᴛ3, (global::go.UnnamedTypesInTypes.lib_package.Funcsᴛ1, error)>]*/;

partial struct FC /*chan Func<slice<aliases_func_R0>>*/;

internal partial struct gen_L<T> /*map[@string, Gᴛ1<T>]*/;

internal static (nint, T) gen<T>(T t) {
    var l = new gen_L<T>(new map<@string, Gᴛ1<T>>{["a"] = new(ΔV: t.ΔCopy())});
    l["b"] = new Gᴛ1<T>(t.ΔCopy());
    var x = l["a", builtin.GoZero<Gᴛ1<T>, T>].ΔClone();
    x.ΔV = l["b", builtin.GoZero<Gᴛ1<T>, T>].ΔV.ΔCopy();
    return (len(l), x.ΔV.ΔCopy());
}

internal partial struct genS_L<T> /*map[global::go.UnnamedTypesInTypes.lib_package.Tableᴛ1, Gᴛ1<T>]*/;

internal static nint genS<T>(T t) {
    var l = new genS_L<T>(new map<UnnamedTypesInTypes.lib_package.Tableᴛ1, Gᴛ1<T>>{[new("a")] = new(ΔV: t.ΔCopy())});
    fmt.Println(l);
    return len(l);
}

partial struct box<T> {
    internal T v;
}

internal static T Get<T>(this box<T> b) { return b.v.ΔCopy(); }

internal partial interface gv_type<T> /*dyn*/ {
    T Get();
}

internal static partial T gv<T>(box<T> b) {
    b = b.ΔClone();

    return ((gv_type<T>)(b)).Get();
}

internal partial interface gp_type<T> /*dyn*/ {
    T Get();
}

internal static partial T gp<T>(ж<box<T>> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    var i = (gp_type<T>)(new boxжgp_type<T>(Ꮡb));
    assign(ref b.v, i.Get());
    return i.Get();
}

internal partial interface gm_type<T> /*dyn*/ {
    T Get();
}

internal static any gm<T>(map<@string, T> m) { return (gm_type<T>)(new box<T>(m["a", builtin.GoZero<T>].ΔCopy())); }

public partial struct aliases_func_R0 /*dyn*/ {
    public nint C;
}

internal static void aliases() {
    BS b = default;
    b.V.X = 1;
    fmt.Println(b.V.X, b);
    var c = new BS(new UnnamedTypesInTypes.lib_package.Page_Two(4));
    fmt.Println(c == b, c);
    var r = lib.Make(3);
    libꓸRow q = r;
    q.V.X++;
    fmt.Println(q, r, new libꓸRows{[new("k")] = q});
    var f = new FN(new map<@string, Func<nint, UnnamedTypesInTypes.lib_package.Funcsᴛ1>>{["a"] = [GoFunc("aliases.func1")] (nint i) => new UnnamedTypesInTypes.lib_package.Funcsᴛ1(i)});
    fmt.Println(f["a"](3).Y);
    var g = new lib.Funcs(new map<@string, Func<nint, UnnamedTypesInTypes.lib_package.Funcsᴛ1>>{["a"] = [GoFunc("aliases.func2")] (nint i) => new UnnamedTypesInTypes.lib_package.Funcsᴛ1(i)});
    fmt.Println(g["a"](5).Y);
    var h = new FM(new map<@string, Func<UnnamedTypesInTypes.lib_package.Page_Twoᴛ2, UnnamedTypesInTypes.lib_package.Page_Twoᴛ3, (UnnamedTypesInTypes.lib_package.Funcsᴛ1, error)>>{["z"] = [GoFunc("aliases.func3")] (UnnamedTypesInTypes.lib_package.Page_Twoᴛ2 a, UnnamedTypesInTypes.lib_package.Page_Twoᴛ3 bΔ1) => (new UnnamedTypesInTypes.lib_package.Funcsᴛ1(a.P + bΔ1.Q), default)
    });
    var (y, err) = h["z"](new UnnamedTypesInTypes.lib_package.Page_Twoᴛ2(1), new UnnamedTypesInTypes.lib_package.Page_Twoᴛ3(2));
    fmt.Println(y, err);
    var ch = new FC(1);
    ch.ᐸꟷ([GoFunc("aliases.func4")] () => slice<aliases_func_R0>([new(6)]));
    fmt.Println((ᐸꟷ<Func<slice<aliases_func_R0>>>(ch))()[0].C);
    var (ᴛ1, ᴛ2) = gen<nint>(1);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = gen((@string)"s");
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(genS(2.5D));
    fmt.Println(gv(new box<nint>(4)), gp(Ꮡ(new box<@string>("p"))), gm(new map<@string, nint>{["a"] = 1}));
}

partial interface getter<T> {
    T Get();
}

internal static partial T gq<T>(ж<box<T>> b) {
    var i = ((getter<T>)new boxжgetter<T>(b));
    return i.Get();
}

internal partial interface gr_i<T> /*dyn*/ {
    T Get();
}

internal static partial T gr<T>(ж<box<T>> b) {
    gr_i<T> i = new boxжgr_i<T>(b);
    return i.Get();
}

internal static void getters() { fmt.Println(gq(Ꮡ(new box<nint>(1))), gr(Ꮡ(new box<nint>(2)))); }

internal static void Set<T>(this ref box<T> b, T v) { assign(ref b.v, v); }

internal partial interface ng_type /*dyn*/ {
    void Set(nint _);
}

internal static partial nint ng(ж<box<nint>> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    var i = (ng_type)(new boxжng_type(Ꮡb));
    b.v = 4;
    i.Set(b.v + 1);
    return b.v;
}

internal partial interface setters_type /*dyn*/ {
    nint Get();
}

internal static partial void setters() {
    ref var b = ref heap<box<nint>>(new box<nint>(1), out var Ꮡb);
    var p = Ꮡb;
    var i = (setters_type)(new boxжsetters_type(p));
    p.v = 8;
    fmt.Println(ng(Ꮡ(new box<nint>(1))), i.Get(), (ng_type)(new boxжng_type(p)) != nil);
}

} // end main_package

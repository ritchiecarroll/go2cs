global using alias = System.Func<go.main_package.aliasᴛ1, nint>;

namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct holder_f /*dyn*/ {
    public nint A;
}

partial struct holder {
    internal Func<holder_f, nint> f;
}

partial struct aliasᴛ1 /*dyn*/ {
    public nint B;
}


partial struct globalᴛ1 /*dyn*/ {
    public nint C;
}
internal static Func<globalᴛ1, nint> global;

internal partial struct takes_cb /*dyn*/ {
    public nint E;
}

internal static partial nint takes(Func<takes_cb, nint> cb) {
    return cb(new takes_cb(5));
}

internal partial struct ret_R0 /*dyn*/ {
    public nint F;
}

internal static Func<ret_R0> ret() {
    return [GoFunc("ret.func1")] () => new ret_R0(6);
}

internal static T one<T>(T t) {
    t = t.ΔCopy();

    return t;
}

internal static @string two<A, B>(A a, B b) {
    a = a.ΔCopy();
    b = b.ΔCopy();

    return fmt.Sprintf("%v %v"u8, (a).OrTypedNilOf(), (b).OrTypedNilOf());
}

partial struct pair<A, B> {
    internal A a;
    internal B b;
}

internal partial struct main_lf /*dyn*/ {
    public nint D;
}

internal partial struct main_lc /*dyn*/ {
    public nint G;
}

internal partial struct main_lcᴛ1 /*dyn*/ {
    public nint H;
}

internal partial struct main_type /*dyn*/ {
    public nint I;
}

internal partial struct main_typeᴛ1 /*dyn*/ {
    public @string B;
}

internal partial struct main_lv /*dyn*/ {
    public nint J;
}

internal partial struct main_func_s /*dyn*/ {
    public nint Z;
}

internal partial struct main_p /*dyn*/ {
    public @string E;
}

internal static partial void main() {
    var h = new holder(f: [GoFunc("main.func1")] (holder_f s) => s.A * 2);
    fmt.Println("a1 field:", h.f(new holder_f(1)));

    alias a = [GoFunc("main.func2")] (aliasᴛ1 s) => s.B + 10;
    fmt.Println("a2 alias:", a(new aliasᴛ1(2)));

    global = [GoFunc("main.func3")] (globalᴛ1 s) => s.C * s.C;
    fmt.Println("a3 global:", global(new globalᴛ1(3)));

    Func<main_lf, nint> lf = default, lg = default;
    lf = [GoFunc("main.func4")] (main_lf s) => s.D;
    lg = lf;
    fmt.Println("a4 local:", lf(new main_lf(4)), lg(new main_lf(40)));

    fmt.Println("a5 param:", takes([GoFunc("main.func5")] (takes_cb s) => s.E + 100));

    fmt.Println("a6 result:", ret()().F);

    Func<ж<main_lc>, map<@string, main_lcᴛ1>, nint> lc = default;
    lc = [GoFunc("main.func6")] (ж<main_lc> pΔ1, map<@string, main_lcᴛ1> m) => (~pΔ1).G + m["k"].H;
    fmt.Println("a7 composed:", lc(Ꮡ(new main_lc(7)), new map<@string, main_lcᴛ1>{["k"] = new(70)}));
    var ch = new channel<Func<main_type, nint>>(1);
    ch.ᐸꟷ([GoFunc("main.func7")] (main_type s) => s.I);
    fmt.Println("a7 chan:", (ᐸꟷ(ch))(new main_type(8)));

    var fv = two<nint, slice<ж<main_typeᴛ1>>>;
    fmt.Println("b1 value:", fv(1, default));

    Func<map<nint, main_lv>, map<nint, main_lv>> lv = one<map<nint, main_lv>>;
    fmt.Println("b2 declared:", lv(new map<nint, main_lv>{[9] = new(90)})[9].J);

    [GoFunc("main.func8")] nint lit(main_func_s s) => s.Z;
    fmt.Println("c1 literal:", lit(new main_func_s(11)));
    pair<nint, slice<ж<main_p>>> p = default;
    fmt.Println("c2 composite:", p.a, len(p.b));
}

} // end main_package

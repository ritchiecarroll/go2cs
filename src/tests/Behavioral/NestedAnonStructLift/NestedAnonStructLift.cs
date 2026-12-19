global using alias = System.Func<go.main_package.struct{B int}, nint>;

namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct holder {
    internal Func<struct{A int}, nint> f;
}

internal static Func<struct{C int}, nint> global;

internal partial struct takes_type /*dyn*/ {
    public nint E;
}

internal static nint takes(Func<takes_type, nint> cb) {
    return cb(new takes_type(5));
}

internal partial struct ret_func_R0 /*dyn*/ {
    public nint F;
}

internal static Func<struct{F int}> ret() {
    return [GoFunc("ret.func1")] () => new ret_func_R0(6);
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

internal partial struct main_func_s /*dyn*/ {
    public nint A;
}

internal partial struct main_func_sᴛ1 /*dyn*/ {
    public nint B;
}

internal partial struct main_func_sᴛ2 /*dyn*/ {
    public nint C;
}

internal partial struct main_func_sᴛ3 /*dyn*/ {
    public nint D;
}

internal partial struct main_func_p /*dyn*/ {
    public nint G;
}

internal partial struct main_func_m /*dyn*/ {
    public nint H;
}

internal partial struct main_func_sᴛ4 /*dyn*/ {
    public nint I;
}

internal partial struct main_type /*dyn*/ {
    public nint J;
}

internal partial struct main_func_sᴛ5 /*dyn*/ {
    public nint Z;
}

internal partial struct main_p /*dyn*/ {
    public @string E;
}

internal static void main() {
    var h = new holder(f: [GoFunc("main.func1")] (main_func_s s) => s.A * 2);
    fmt.Println("a1 field:", h.f(new main_func_s(1)));

    alias a = [GoFunc("main.func2")] (main_func_sᴛ1 s) => s.B + 10;
    fmt.Println("a2 alias:", a(new main_func_sᴛ1(2)));

    global = [GoFunc("main.func3")] (main_func_sᴛ2 s) => s.C * s.C;
    fmt.Println("a3 global:", global(new main_func_sᴛ2(3)));

    Func<struct{D int}, nint> lf = default, lg = default;
    lf = [GoFunc("main.func4")] (main_func_sᴛ3 s) => s.D;
    lg = lf;
    fmt.Println("a4 local:", lf(new main_func_sᴛ3(4)), lg(new main_func_sᴛ3(40)));

    fmt.Println("a5 param:", takes([GoFunc("main.func5")] (takes_type s) => s.E + 100));

    fmt.Println("a6 result:", ret()().F);

    Func<ж<struct{G int}>, map<@string, struct{H int}>, nint> lc = default;
    lc = [GoFunc("main.func6")] (ж<main_func_p> pΔ1, map<@string, main_func_m> m) => (~pΔ1).G + m["k"].H;
    fmt.Println("a7 composed:", lc(Ꮡ(new main_func_p(7)), new map<@string, main_func_m>{["k"] = new(70)}));
    var ch = new channel<Func<struct{I int}, nint>>(1);
    ch.ᐸꟷ([GoFunc("main.func7")] (main_func_sᴛ4 s) => s.I);
    fmt.Println("a7 chan:", (ᐸꟷ(ch))(new main_func_sᴛ4(8)));

    var fv = two<nint, slice<ж<struct{B string}>>>;
    fmt.Println("b1 value:", fv(1, default));

    Func<map<nint, main_type>, map<nint, main_type>> lv = one<map<nint, main_type>>;
    fmt.Println("b2 declared:", lv(new map<nint, main_type>{[9] = new(90)})[9].J);

    [GoFunc("main.func8")] nint lit(main_func_sᴛ5 s) => s.Z;
    fmt.Println("c1 literal:", lit(new main_func_sᴛ5(11)));
    pair<nint, slice<ж<main_p>>> p = default;
    fmt.Println("c2 composite:", p.a, len(p.b));
}

} // end main_package

namespace go;

using fmt = fmt_package;

partial class main_package {

internal static nint use() {
    var u = new U(new map<@string, Uᴛ1>{["a"] = new(X: 1)});
    return u["a"].X;
}

internal static nint useSlice() {
    var s = new S(new map<@string, Sᴛ1>[]{new map<@string, Sᴛ1>{["a"] = new(W: 6)}}.slice());
    return s[0]["a"].W;
}

partial struct Sᴛ1 /*dyn*/ {
    public nint W;
}

partial struct S /*[]map<@string, Sᴛ1>*/;

partial struct Uᴛ1 /*dyn*/ {
    public nint X;
}

partial struct U /*map[@string, Uᴛ1]*/;

partial struct Kᴛ1 /*dyn*/ {
    public nint A, B;
}

partial struct K /*map[Kᴛ1, @string]*/;

partial struct Bᴛ1 /*dyn*/ {
    public nint K;
}

partial struct Bᴛ2 /*dyn*/ {
    public @string V;
}

partial struct B /*map[Bᴛ1, Bᴛ2]*/;

partial struct Pᴛ1 /*dyn*/ {
    public nint Z;
}

partial struct P /*map[@string, ж<Pᴛ1>]*/;

partial interface Iᴛ1 /*dyn*/ {
    nint M();
}

partial struct I /*map[@string, Iᴛ1]*/;

partial struct Aᴛ1 /*dyn*/ {
    public nint Q;
}

partial struct A /*[2]ж<Aᴛ1>*/;

partial struct Qᴛ1 /*dyn*/ {
    public nint R;
}

partial struct Q /*[]slice<Qᴛ1>*/;

partial struct F /*[]map<@string, Iᴛ1>*/;

partial struct Nᴛ1 /*dyn*/ {
    public nint D;
}

partial struct Nᴛ2 /*dyn*/ {
    public nint C;
}

partial struct N /*map[@string, map<Nᴛ2, Nᴛ1>]*/;

partial struct Tᴛ1 /*dyn*/ {
    public nint G;
}

partial struct Tᴛ2 /*dyn*/ {
    public nint E;
}

partial struct T /*[]map<Tᴛ2, Tᴛ1>*/;

partial struct v {
    internal nint n;
}

internal static nint M(this v x) { return x.n; }

internal partial struct main_L /*dyn*/ {
    public nint Y;
}

internal partial struct main_Lᴛ1 /*map[nint, main_L]*/;

internal static partial void main() {
    var k = new K(new map<Kᴛ1, @string>{[new(A: 1, B: 2)] = "x"});
    var b = new B(new map<Bᴛ1, Bᴛ2>{[new(K: 1)] = new(V: "one")});
    var p = new P(new map<@string, ж<Pᴛ1>>{["a"] = Ꮡ(new Pᴛ1(Z: 5))});
    var i = new I(new map<@string, Iᴛ1>{["a"] = new v(4)});
    var l = new main_Lᴛ1(new map<nint, main_L>{[1] = new(Y: 9)});
    var a = new A(new ж<Aᴛ1>[]{Ꮡ(new Aᴛ1(Q: 7)), default}.array());
    var q = new Q(new slice<Qᴛ1>[]{[new(R: 8)]}.slice());
    var f = new F(new map<@string, Iᴛ1>[]{new map<@string, Iᴛ1>{["a"] = new v(3)}}.slice());
    var n = new N(new map<@string, map<Nᴛ2, Nᴛ1>>{["a"] = new map<Nᴛ2, Nᴛ1>{[new(C: 1)] = new(D: 2)}});
    var t = new T(new map<Tᴛ2, Tᴛ1>[]{new map<Tᴛ2, Tᴛ1>{[new(E: 3)] = new(G: 4)}}.slice());

    foreach (var (key, val) in k) {
        fmt.Println(key.A, key.B, val);
    }

    var evalᴛ1 = use();
    var evalᴛ2 = i["a"].M();
    fmt.Println(evalᴛ1, k[new Kᴛ1(1, 2)], b[new Bᴛ1(1)].V, (~p["a"]).Z, evalᴛ2, l[1].Y);
    var evalᴛ3 = useSlice();
    var evalᴛ4 = a[1] == nil;
    var evalᴛ5 = f[0]["a"].M();
    fmt.Println(evalᴛ3, (~a[0]).Q, evalᴛ4, q[0][0].R, evalᴛ5);
    fmt.Println(n["a"][new Nᴛ2(1)].D, len(n["a"]), t[0][new Tᴛ2(3)].G, len(t));
}

} // end main_package

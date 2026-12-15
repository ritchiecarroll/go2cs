namespace go;

using fmt = fmt_package;

partial class main_package {

internal static nint use() {
    var u = new U(new map<@string, Uᴛ1>{["a"] = new(X: 1)});
    return u["a"].X;
}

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

partial struct v {
    internal nint n;
}

internal static nint M(this v x) { return x.n; }

internal partial struct main_L /*dyn*/ {
    public nint Y;
}

internal partial struct main_Lᴛ1 /*map[nint, main_L]*/;

internal static void main() {
    var k = new K(new map<Kᴛ1, @string>{[new(A: 1, B: 2)] = "x"});
    var b = new B(new map<Bᴛ1, Bᴛ2>{[new(K: 1)] = new(V: "one")});
    var p = new P(new map<@string, ж<Pᴛ1>>{["a"] = Ꮡ(new Pᴛ1(Z: 5))});
    var i = new I(new map<@string, Iᴛ1>{["a"] = new v(4)});
    var l = new main_Lᴛ1(new map<nint, main_L>{[1] = new(Y: 9)});

    foreach (var (key, val) in k) {
        fmt.Println(key.A, key.B, val);
    }

    var evalᴛ1 = use();
    var evalᴛ2 = i["a"].M();
    fmt.Println(evalᴛ1, k[new Kᴛ1(1, 2)], b[new Bᴛ1(1)].V, (~p["a"]).Z, evalᴛ2, l[1].Y);
}

} // end main_package

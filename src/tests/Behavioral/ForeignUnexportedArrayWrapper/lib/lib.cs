namespace go.ForeignUnexportedArrayWrapper;

using common = go.ForeignUnexportedArrayWrapper.common_package;
using go.ForeignUnexportedArrayWrapper;

partial class lib_package {

partial struct Vec /*[3]global::go.ForeignUnexportedArrayWrapper.common_package.Poly*/;

internal static void Set⁔(/*this*/ ref Vec v, int16 x) { Ꮡ(v.Value, 1).Set(x); }

partial struct Key {
    internal Vec sh;
}

partial struct Pub {
    internal array<byte> rho = new(32);
    internal Vec th;
    internal array<Vec> at = new(2);
}

internal static void Set⁔(/*this*/ ref Key k, int16 x) { k.sh.Set(x); }

internal static int16 Sum⁔(/*this*/ ref Key k) { return k.sh[1][1]; }

internal static void Set⁔(/*this*/ ref Pub k, int16 x) {
    k.th.Set(x);
    k.at[1].Set((int16)(x + 1));
    k.rho[3] = (byte)x;
}

internal static nint Sum⁔(/*this*/ ref Pub k) { return (nint)k.th[1][1] + (nint)k.at[1][1][1] * 100 + (nint)k.rho[3] * 10000; }

partial struct Mid /*Pub*/;

internal static (byte, nint) First⁔(/*this*/ ref Mid m) { return (m.rho[0], (/* len(m.rho) */ (nint)32) + (/* len(m.at) */ (nint)2)); }

partial struct inner {
    internal array<nint> b = new(2);
}

partial struct Emb {
    /*embed*/ internal inner inner;
    internal nint n;
}

internal static void Set⁔(/*this*/ ref Emb e, nint v) {
    e.b[1] = v;
    e.n++;
}

internal static nint Sum⁔(/*this*/ Emb e) {
    e = e.ΔClone();

    return e.b[1] + e.n;
}

partial struct Gen<T> {
    internal array<T> a = new(2);
}

internal static void Set⁔<T>(/*this*/ ref Gen<T> g, T v) { global::go.golib.GoValueAssign.CopyInto(ref g.a[1], v); }

internal static (T, nint) Get⁔<T>(/*this*/ Gen<T> g) {
    g = g.ΔClone();

    return (g.a[1].ΔCopy(), len(g.a));
}

} // end lib_package

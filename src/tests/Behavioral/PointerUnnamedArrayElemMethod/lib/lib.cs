namespace go.PointerUnnamedArrayElemMethod;

partial class lib_package {

partial struct Elem {
    public nint N;
}

internal static ж<Elem> Set⁔(/*this*/ ж<Elem> Ꮡv, ж<Elem> Ꮡx) {
    ref var v = ref Ꮡv.DerefOrNull();
    ref var x = ref Ꮡx.DerefOrNull();

    v.N = x.N;
    return Ꮡv;
}

internal static void Bump⁔(/*this*/ ref Elem v, nint k) { v.N += k; }

public static void Fill(/*[3]*/ ж<array<Elem>> e, nint @base) {
    foreach (var i in range(/* e */ 3)) {
        e.at<Elem>(i).Set(Ꮡ(new Elem(N: @base + i)));
    }
}

} // end lib_package

namespace go.vlib.v3;

partial class vlib_package {

partial struct Rand {
    internal nint n;
}

public static ж<Rand> New(nint n) { return Ꮡ(new Rand(n: n)); }

internal static @string Major⁔(/*this*/ ref Rand r) { return "vlib/v3"; }

internal static nint N⁔(/*this*/ ref Rand r) { return r.n * 3; }

} // end vlib_package

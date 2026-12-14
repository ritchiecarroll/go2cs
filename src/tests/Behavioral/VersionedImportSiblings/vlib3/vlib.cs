namespace go.vlib.v3;

partial class vlib_package {

partial struct Rand {
    internal nint n;
}

public static ж<Rand> New(nint n) { return Ꮡ(new Rand(n: n)); }

internal static @string Major⁔(/*this*/ ref Rand r) { return "vlib/v3"; }

internal static nint N⁔(/*this*/ ref Rand r) { return r.n * 3; }

public static readonly ж<@string> ᏑLoaded = new StaticBox<@string>(default(@string));
public static ref @string Loaded => ref ((StaticBox<@string>)ᏑLoaded).ValueSlot;

internal static void init() { Loaded = "vlib/v3 loaded"; }

} // end vlib_package

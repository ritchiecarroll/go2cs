namespace go.vslib.v2;

partial class vslib_package {

partial struct Rand {
    internal nint n;
}

public static ж<Rand> New(nint n) { return Ꮡ(new Rand(n: n)); }

internal static @string Major⁔(/*this*/ ref Rand r) { return "vslib/v2"; }

internal static nint N⁔(/*this*/ ref Rand r) { return r.n * 2; }

public static readonly ж<@string> ᏑLoaded = new StaticBox<@string>(default(@string));
public static ref @string Loaded => ref ((StaticBox<@string>)ᏑLoaded).ValueSlot;

internal static void init() { Loaded = "vslib/v2 loaded"; }

} // end vslib_package

namespace go.SealedMarkerGenericPointer;

using fmt = fmt_package;

partial class lib_package {

partial interface Sealed {
    void @sealed();
}

partial interface Named :
    Sealed
{
    @string Name();
}

partial struct T {
}

internal static void sealed⁔(/*this*/ T _) { }

partial struct Q {
    public nint C;
}

internal static void sealed⁔(/*this*/ ref Q q) { }

internal static @string Name⁔(/*this*/ ref Q q) { return fmt.Sprint("q", q.C); }

partial struct Never {
    public nint C;
}

public static bool IsSealed(any v) {
    var (_, ok) = v._<Sealed>(ᐧ);
    return ok;
}

public static partial @string Kind(any v) {
    switch (v.type()) {
    case {} ΔvΔ1 when ΔvΔ1._<Named>(out var vΔ1): {
        vΔ1.@sealed();
        return "named "u8 + vΔ1.Name();
    }
    case {} ΔvΔ1 when ΔvΔ1._<Sealed>(out var vΔ1): {
        vΔ1.@sealed();
        return "sealed";
    }}
    return "open";
}

public static bool Same(any a, any b) { return AreEqual(a._<Sealed>(), b._<Sealed>()); }

} // end lib_package

namespace go.ItabLateRegistration;

using fmt = fmt_package;

partial class lib_package {

partial interface Named {
    @string Name();
}

partial interface Sized {
    nint Size();
}

partial struct Circle {
    public nint R;
}

internal static @string Name⁔(/*this*/ Circle c) { return fmt.Sprintf("circle(%d)"u8, c.R); }

internal static nint Size⁔(/*this*/ Circle c) { return c.R * 2; }

partial struct Square {
    public nint S;
}

internal static @string Name⁔(/*this*/ Square s) { return fmt.Sprintf("square(%d)"u8, s.S); }

internal static nint Size⁔(/*this*/ Square s) { return s.S * 4; }

partial struct Blank {
    public nint N;
}

internal static @string Tag⁔(/*this*/ Blank b) { return "blank"; }

public static partial (@string, bool) TryName(any v) {
    var (n, ok) = v._<Named>(ᐧ);

    if (!ok) {
        return ("-", false);
    }

    return (n.Name(), true);
}

public static partial (nint, bool) TrySize(any v) {
    var (s, ok) = v._<Sized>(ᐧ);

    if (!ok) {
        return (-1, false);
    }

    return (s.Size(), true);
}

} // end lib_package

namespace go;

using errors = errors_package;
using fmt = fmt_package;

partial class main_package {

partial struct valErr {
}

internal static @string Error(this valErr _) { return "valErr"; }

partial struct ptrErr {
}

internal static @string Error(this ref ptrErr _) { return "ptrErr"; }

partial struct named /*num:nint*/;

internal static @string String(this named _) { return "named"; }

partial struct point {
    public nint X, Y;
}

public static bool Is<T>(any x) {
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<T>(out var _, []): {
        return true;
    }}

    return false;
}

public static @string Bind<T>(any x) {
    switch (x.type()) {
    case nint v: {
        return fmt.Sprint("int ", v);
    }
    case {} Δv when Δv._<T>(out var v, []): {
        v = v.ΔCopy();
        return fmt.Sprintf("T %T"u8, (v).OrTypedNilOf());
    }
    case null: {
        return "nil";
    }
    default: {
        var v = x;
        return "other";
    }}
}

public static @string List<T>(any x) {
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<T>(out var _, []):
    case @string _: {
        var v = x;
        return fmt.Sprintf("T or string %v"u8, v);
    }}
    return "neither";
}

public static bool Ok<T>(any x) {
    var (_, ok) = x._<T>(ᐧ, []);
    return ok;
}

internal partial interface main_type /*dyn*/ {
    @string Error();
}

internal static void main() {
    fmt.Println(Is<error>(new valErr()), Is<error>(Ꮡ(new ptrErr())), Is<error>(new ptrErr()), Is<error>((nint)1));
    fmt.Println(Is<fmt.Stringer>((named)1), Is<fmt.Stringer>(new valErr()), Is<main_type>(new valErr()));
    fmt.Println(Is<error>(errors.New("x")), Is<any>((nint)3), Is<any>(default));

    fmt.Println(Is<nint>((nint)3), Is<nint>((int64)3), Is<point>(new point(1, 2)), Is<ж<point>>(Ꮡ(new point())), Is<named>((nint)1));

    fmt.Println(Bind<error>(new valErr()), Bind<error>((nint)2), Bind<error>(default), Bind<fmt.Stringer>((@string)"s"));
    fmt.Println(Bind<nint>((nint)5), Bind<float64>(1.5D));
    fmt.Println(List<error>(new valErr()), List<error>((@string)"s"), List<error>(1.5D));

    fmt.Println(Ok<error>(new valErr()), Ok<error>(Ꮡ(new ptrErr())), Ok<error>(new ptrErr()), Ok<any>(default));
}

} // end main_package

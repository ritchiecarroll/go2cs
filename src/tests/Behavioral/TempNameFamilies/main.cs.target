namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct str /*@string*/;

internal static @string String(this str s) { return (@string)s; }

internal static (ж<str>, bool) mkStr() {
    ref var s = ref heap<str>((str)(@string)"m", out var Ꮡs);
    return (Ꮡs, true);
}

internal static (nint, @string) g() { return (1, "g"); }

internal static void f1(any x) {
    var (ᴛ4, ᴛ5) = g();
    fmt.Println(ᴛ4, ᴛ5);
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<error>(out var _):
    case {} ᴛ1 when ᴛ1._<fmt.Stringer>(out var _):
    case {} ᴛ2 when ᴛ2._<fmt.Formatter>(out var _): {
        fmt.Println("F1");
        break;
    }}

}

internal static (fmt.Stringer, bool) f2(any x) {
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<fmt.Stringer>(out var _):
    case {} ᴛ1 when ᴛ1._<error>(out var _): {
        var (ᴛ6, ᴛ7) = mkStr();
        return (new strжStringer(ᴛ6), ᴛ7);
    }}

    return (default, false);
}

internal static (fmt.Stringer, bool) f3(bool b) {
    var (ᴛ8, ᴛ9) = g();
    fmt.Println(ᴛ8, ᴛ9);
    if (b) {
        var (ᴛ10, ᴛ11) = mkStr();
        return (new strжStringer(ᴛ10), ᴛ11);
    }
    return (default, false);
}

internal static void f4(any x, any y) {
    switch (x.type()) {
    case nint _:
    case @string _:
    case bool _:
    case float64 _:
    case nuint _:
    case int8 _:
    case int16 _:
    case int32 _:
    case int64 _: {
        switch (y.type()) {
        case {} ᴛ9 when ᴛ9._<fmt.Stringer>(out var _):
        case {} ᴛ10 when ᴛ10._<error>(out var _):
        case {} ᴛ11 when ᴛ11._<fmt.Formatter>(out var _): {
            var (ᴛ13, ᴛ14) = g();
            fmt.Println(ᴛ13, ᴛ14);
            break;
        }}

        break;
    }}

}

internal static void f5(any a, any b) {
    var (ᴛ15, ᴛ16) = g();
    fmt.Println(ᴛ15, ᴛ16);
    switch (a) {
    case var ᴛ when AreEqual(ᴛ, ((str)(@string)"p")) || AreEqual(ᴛ, (nint)1): {
        switch (b) {
        case var ᴛ2 when AreEqual(ᴛ2, ((str)(@string)"q")) || AreEqual(ᴛ2, (nint)2): {
            var (ᴛ17, ᴛ18) = g();
            fmt.Println(ᴛ17, ᴛ18);
            fmt.Println("F5");
            break;
        }}

        break;
    }}

}

internal static void f6() { GoFrame ᒐ = default; try {
    var (ᴛ19, ᴛ20) = g();
    fmt.Println(ᴛ19, ᴛ20);
    var ch = new channel<nint>(1);
    defer(ᴛ1 => close(ᴛ1), ch, ref ᒐ);
    nint x = 5;
    defer(ᴛ1 => fmt.Println("F6", ᴛ1), x, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    f1((str)(@string)"s");
    var (ᴛ21, ᴛ22) = f2((str)(@string)"s");
    fmt.Println(ᴛ21, ᴛ22);
    var (ᴛ23, ᴛ24) = f3(true);
    fmt.Println(ᴛ23, ᴛ24);
    f4((nint)1, (str)(@string)"t");
    f5((str)(@string)"p", (str)(@string)"q");
    f6();
    second();
    third();
}

} // end main_package

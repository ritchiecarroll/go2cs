namespace go;

using fmt = fmt_package;

partial class main_package {

internal static (ж<str>, bool) mkStr() {
    ref var s = ref heap<str>((str)(@string)"m", out var Ꮡs);
    return (Ꮡs, true);
}

internal static void firstInFile(any x) {
    fmt.Stringer st = default;
    bool ok = default;

    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<fmt.Stringer>(out var _):
    case {} ᴛ1 when ᴛ1._<error>(out var _): {
        var (ᴛ3, ᴛ4) = mkStr();
        (st, ok) = (new strжStringer(ᴛ3), ᴛ4);
        fmt.Println("T0", st, ok);
        break;
    }}

}

internal static void spreadFirst() {
    var (ᴛ5, ᴛ6) = g();
    fmt.Println(ᴛ5, ᴛ6);
}

internal static void insideSection(any x, any y) {
    fmt.Stringer st = default;
    bool ok = default;

    switch (x.type()) {
    case nint _:
    case @string _:
    case bool _:
    case float64 _:
    case nuint _: {
        switch (y.type()) {
        case {} ᴛ5 when ᴛ5._<fmt.Stringer>(out var _):
        case {} ᴛ6 when ᴛ6._<error>(out var _): {
            var (ᴛ8, ᴛ9) = mkStr();
            (st, ok) = (new strжStringer(ᴛ8), ᴛ9);
            fmt.Println("T1", st, ok);
            break;
        }}

        break;
    }}

}

internal static void beforeSection(any x, any y) {
    fmt.Stringer st = default;
    bool ok = default;

    var (ᴛ10, ᴛ11) = mkStr();
    (st, ok) = (new strжStringer(ᴛ10), ᴛ11);
    fmt.Println("T2", st, ok);

    switch (x.type()) {
    case nint _:
    case @string _:
    case bool _:
    case float64 _:
    case nuint _:
    case int8 _: {
        switch (y.type()) {
        case {} ᴛ6 when ᴛ6._<fmt.Stringer>(out var _):
        case {} ᴛ7 when ᴛ7._<error>(out var _): {
            fmt.Println("T3");
            break;
        }}

        break;
    }}

}

internal static void switchArms() {
    firstInFile((str)(@string)"f");
    spreadFirst();
    insideSection((nint)1, (str)(@string)"t");
    beforeSection((nint)1, (str)(@string)"t");
}

} // end main_package

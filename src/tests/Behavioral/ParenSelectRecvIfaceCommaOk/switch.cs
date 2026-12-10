namespace go;

using fmt = fmt_package;

partial class main_package {

internal static (ж<str>, bool) mkStr() {
    ref var s = ref heap<str>((str)(@string)"m", out var Ꮡs);
    return (Ꮡs, true);
}

internal static void spreadFirst() {
    var (ᴛ1, ᴛ2) = g();
    fmt.Println(ᴛ1, ᴛ2);
}

internal static void insideSection(any x, any y) {
    fmt.Stringer st = default;
    bool ok = default;

    switch (x.type()) {
    case nint _:
    case @string _:
    case bool _: {
        switch (y.type()) {
        case {} ᴛ3 when ᴛ3._<fmt.Stringer>(out var _):
        case {} ᴛ4 when ᴛ4._<error>(out var _): {
            var (ᴛ6, ᴛ7) = mkStr();
            (st, ok) = (new strжStringer(ᴛ6), ᴛ7);
            fmt.Println("T1", st, ok);
            break;
        }}

        break;
    }}

}

internal static void beforeSection(any x, any y) {
    fmt.Stringer st = default;
    bool ok = default;

    var (ᴛ9, ᴛ10) = mkStr();
    (st, ok) = (new strжStringer(ᴛ9), ᴛ10);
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
    spreadFirst();
    insideSection((nint)1, (str)(@string)"t");
    beforeSection((nint)1, (str)(@string)"t");
}

} // end main_package

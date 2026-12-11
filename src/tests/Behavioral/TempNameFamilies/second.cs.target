namespace go;

using fmt = fmt_package;

partial class main_package {

internal static void f7() { GoFrame ᒐ = default; try {
    var (ᴛ1, ᴛ2) = g();
    fmt.Println(ᴛ1, ᴛ2);
    nint x = 7;
    defer(ᴛ1 => fmt.Println("F7", ᴛ1), x, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void f8(any x, any a, any b) {
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<error>(out var _):
    case {} ᴛ1 when ᴛ1._<fmt.Stringer>(out var _):
    case {} ᴛ2 when ᴛ2._<fmt.Formatter>(out var _): {
        switch (a) {
        case var ᴛ when AreEqual(ᴛ, (nint)1) || AreEqual(ᴛ, ((str)(@string)"p")): {
            switch (b) {
            case var ᴛ5 when AreEqual(ᴛ5, (nint)2) || AreEqual(ᴛ5, ((str)(@string)"q")): {
                fmt.Println("F8");
                break;
            }}

            break;
        }}

        break;
    }}

}

internal static (fmt.Stringer, bool) f10(bool b) {
    if (b) {
        var (ᴛ3, ᴛ4) = mkStr();
        return (new strжStringer(ᴛ3), ᴛ4);
    }
    var (ᴛ5, ᴛ6) = mkStr();
    return (new strжStringer(ᴛ5), ᴛ6);
}

internal static void second() {
    f7();
    f8((str)(@string)"s", (str)(@string)"p", (str)(@string)"q");
    var (ᴛ7, ᴛ8) = f10(true);
    fmt.Println(ᴛ7, ᴛ8);
    var (ᴛ9, ᴛ10) = f10(false);
    fmt.Println(ᴛ9, ᴛ10);
}

} // end main_package

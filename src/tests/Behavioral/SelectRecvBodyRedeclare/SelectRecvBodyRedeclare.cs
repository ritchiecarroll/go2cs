namespace go;

using errors = errors_package;
using fmt = fmt_package;

partial class main_package {

internal static (nint, error) lookup(map<@string, nint> m, @string k) {
    var (v, ok) = m[k, ꟷ]; if (ok) {
        return (v, default);
    }
    return (0, errors.New("missing "u8 + k));
}

internal static void main() {
    var m = new map<@string, nint>{["x"] = 7};
    channel<error> errs = default;
    var names = new channel<@string>(2);
    names.ᐸꟷ("x");
    names.ᐸꟷ("y");

    for (nint i = 0; i < 2; i++) {
        var errsᴛ1 = errs;
        var namesᴛ1 = names;
        switch (select(ᐸꟷ(errsᴛ1, ꓸꓸꓸ), ᐸꟷ(namesᴛ1, ꓸꓸꓸ))) {
        case 0 when errsᴛ1.ꟷᐳ(out var err, out var ok): {
            fmt.Println("err", err, ok);
            break;
        }
        case 1 when namesᴛ1.ꟷᐳ(out var e, out var ok): {
            (var t, ok) = m[e, ꟷ];
            fmt.Println("name", e, t, ok);
            break;
        }}
    }

    any v = (nint)3;
    switch (v.type()) {
    case nint x: {
        (x, var err) = lookup(m, "y");
        fmt.Println("int", x, err);
        break;
    }}
}

} // end main_package

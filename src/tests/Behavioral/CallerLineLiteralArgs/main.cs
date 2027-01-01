namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

internal static partial nint line() {
    var (_, _, l, _) = runtime.Caller(2);
    return l;
}

internal static partial @string entry(any description, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    return fmt.Sprint(description, "@", line(), len(args));
}

internal static void describe(@string name, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    fmt.Println(name);
    foreach (var (_, a) in range(args)) {
        var (s, ok) = a._<@string>(ᐧ); if (ok) {
            fmt.Println("  ", s);
        }
    }
}

internal static partial void main() {
    describe("after a func literal", [GoFunc("main.func1")] (nint a, nint b) => {
        if (a != b) {
            fmt.Println("unequal");
        }
    }, entry("one", (nint)1, (nint)2), entry("two", (nint)2, (nint)2));

    describe("a line each",
        entry("one", (nint)1),
        entry("two"),
        entry((nint)3, "x", (any)(default)));

    var s = slice<@string>([
        entry("first", true),
        entry("second", false)
    ]);
    fmt.Println(s);

    fmt.Println(entry("own line", (nint)1),
        entry("own line", (nint)1));

    middlewareLines();
}

} // end main_package

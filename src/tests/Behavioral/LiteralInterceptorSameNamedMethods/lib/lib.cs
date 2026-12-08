namespace go.LiteralInterceptorSameNamedMethods;

using fmt = fmt_package;
using ꓸꓸꓸany = variadic<any>;

partial class lib_package {

partial struct Value {
    public @string Name;
}

internal static void Info⁔(/*this*/ Value v, @string msg, params ꓸꓸꓸany kvʗp) {
    var kv = kvʗp.slice();

    fmt.Println("value", v.Name, msg, kv);
}

partial struct Pointer {
    public @string Name;
    public nint Calls;
}

internal static void Info⁔(/*this*/ ref Pointer p, @string msg, params ꓸꓸꓸany kvʗp) {
    var kv = kvʗp.slice();

    p.Calls++;
    fmt.Println("pointer", p.Name, msg, kv, p.Calls);
}

public static void Show(params ꓸꓸꓸany kvʗp) {
    var kv = kvʗp.sslice();

    foreach (var (_, x) in range(kv)) {
        fmt.Printf("%T "u8, x);
    }
    fmt.Println();
}

} // end lib_package

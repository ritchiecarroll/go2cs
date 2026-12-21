namespace go;

using fmt = fmt_package;

partial class main_package {

internal delegate nint handlerFunc(@string _);

internal static partial nint call(this handlerFunc h, @string s) {
    if (h == nil) {
        return -1;
    }

    return h(s);
}

internal static void main() {
    func([GoFunc("main.func1")] () => {
        fmt.Println("paren iife");
    })();

    nint sum = func([GoFunc("main.func2")] nint (nint a, nint b) => {
        return a + b;
    })(3, 4);
    fmt.Println(sum);

    func([GoFunc("main.func3")] () => {
        fmt.Println("bare iife");
    })();

    nint product = func([GoFunc("main.func4")] nint (nint a, nint b) => {
        return a * b;
    })(3, 4);
    fmt.Println(product);

    var h = default(handlerFunc)!;
    fmt.Println(h == nil, h.call("x"));

    h = new handlerFunc([GoFunc("main.func5")] (@string s) => len(s));
    fmt.Println(h == nil, h.call("abcd"));

    var table = slice<handlerFunc>([default(handlerFunc)!, h]);
    foreach (var (_, entry) in range(table)) {
        fmt.Println(entry.call("zz"));
    }
}

} // end main_package

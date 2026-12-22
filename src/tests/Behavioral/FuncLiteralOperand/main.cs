namespace go;

using fmt = fmt_package;

partial class main_package {

internal delegate nint handler(nint _);

internal static @string @is(bool b) {
    if (b) {
        return "yes";
    }
    return "no";
}

internal static void main() {
    var a = ([GoFunc("main.func1")] nint () => 1) == nil;
    fmt.Println("declared", a);
    bool b = ([GoFunc("main.func2")] nint (nint x) => x) != nil;
    fmt.Println("typed", b);
    var c = nil == ([GoFunc("main.func3")] () => {
    });
    fmt.Println("nil first", c);
    var d = ([GoFunc("main.func4")] nint () => 1) == nil;
    fmt.Println("parenthesized", d);
    if (([GoFunc("main.func5")] () => {
    }) != nil) {
        fmt.Println("condition");
    }
    fmt.Println("argument", ([GoFunc("main.func6")] @string () => "s") == nil, @is(nil != ([GoFunc("main.func7")] () => {
    })));
    var f = !(([GoFunc("main.func8")] () => {
    }) == nil) && ([GoFunc("main.func9")] error () => default) != nil;
    fmt.Println("operand", f);
    any any1 = ([GoFunc("main.func10")] nint () => 1) == nil;
    fmt.Println("boxed", any1);
    nint n = 3;
    var g = ([GoFunc("main.func11")] nint () => {
        n++;
        return n;
    }) == nil;
    fmt.Println("capturing, not called", g, n);
    var h = new handler([GoFunc("main.func12")] (nint x) => x + 1) == nil;
    fmt.Println("converted", h);
    func([GoFunc("main.func13")] bool () => {
        return ([GoFunc("main.func13.1")] () => {
        }) == nil;
    })();
    var r = func([GoFunc("main.func14")] bool () => {
        return ([GoFunc("main.func14.1")] () => {
        }) != nil;
    })();
    fmt.Println("returned", r);
    switch (([GoFunc("main.func15")] () => {
    }) == nil) {
    case var ᴛ when ᴛ == true: {
        fmt.Println("nil");
        break;
    }
    case var ᴛ when ᴛ == false: {
        fmt.Println("switch");
        break;
    }}

    ж<nint> p = default;
    var pʗ1 = p;
    var q = func([GoFunc("main.func16")] ж<nint> () => {
        return pʗ1;
    })() == nil;
    fmt.Println("called", q);
    var pʗ2 = p;
    fmt.Println("pointer captured", ([GoFunc("main.func17")] ж<nint> () => pʗ2) != nil);
    fmt.Println("two results", ([GoFunc("main.func18")] (nint, error) (@string s) => (len(s), default)) == nil);
}

} // end main_package

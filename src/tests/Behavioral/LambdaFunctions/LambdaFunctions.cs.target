namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

public delegate @string Stringy();

internal static @string foo() {
    return "Stringy function";
}

internal static partial void takesAFunction(Stringy foo) {
    fmt.Printf("takesAFunction \u0049: %v\n"u8, foo());
}

internal static Stringy returnsAFunction() {
    return [GoFunc("returnsAFunction.func1")] () => {
        fmt.Printf("Inner stringy function\n"u8);
        return "bar";
    };
}

internal static (nint, error) half(nint n) {
    if (n % 2 != 0) {
        return (0, fmt.Errorf("odd"u8));
    }
    return (n / 2, default);
}

internal static partial void main() {
    [GoFunc("main.func1")] error probe(nint n, error errΔ1) {
        if (errΔ1 != nil) {
            return errΔ1;
        }
        (var m, errΔ1) = half(n);
        if (errΔ1 != nil) {
            return errΔ1;
        }
        (var k, errΔ1) = half(m);
        fmt.Println("halved", m, k);
        return errΔ1;
    }
    fmt.Println(probe(8, default), probe(3, default));

    takesAFunction(new Stringy(foo));
    Stringy f = returnsAFunction();
    f();
    Stringy baz = [GoFunc("main.func2")] () => "anonymous stringy\n";
    fmt.Print(baz());
    fmt.Println(cached(), cached());
    loader = [GoFunc("main.func3")] (slice<byte>, error) (@string name) => (slice<byte>(name), default);
    var (b, err) = loader("zone");
    fmt.Println(len(b), err == nil);
}

internal static Func<@string, (slice<byte>, error)> loader;

internal static Func<nint> cached = memo([GoFunc("init.func1")] () => {
    nint n = default;
    for (nint i = 1; i <= 4; i++) {
        n += i;
    }
    return n;
});

internal static Func<nint> memo(Func<nint> f) {
    var done = false;
    nint v = 0;
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("memo.func1")] () => {
        if (!done) {
            v = f();
            done = true;
        }
        return v;
    };
}

} // end main_package

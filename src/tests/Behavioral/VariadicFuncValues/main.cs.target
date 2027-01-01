namespace go;

using fmt = fmt_package;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

internal static @string gather(@string prefix, params ꓸꓸꓸnint valsʗp) {
    var vals = valsʗp.sslice();

    nint total = 0;

    foreach (var (_, v) in range(vals)) {
        total += v;
    }

    return fmt.Sprintf("%s:%d(%d)"u8, prefix, total, len(vals));
}

internal static partial void apply(Funcꓸꓸꓸ<@string, nint, @string> f) {
    fmt.Println(f("loose", 1, 2, 3));
    fmt.Println(f("empty"));

    var nums = slice<nint>([4, 5]);
    fmt.Println(f("spread"u8, nums.ꓸꓸꓸ));
}

internal static partial void report(Actionꓸꓸꓸ<@string, any> emit) {
    emit("%s=%d", (@string)"x", (nint)7);
    emit("bare");
}

partial struct logger {
    internal @string tag;
}

internal static void errorf(this ref logger l, @string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    fmt.Printf(l.tag + "!"u8 + format + "\n"u8, args.ꓸꓸꓸ);
}

internal static void logf(this ref logger l, @string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    fmt.Printf(l.tag + "~"u8 + format + "\n"u8, args.ꓸꓸꓸ);
}

internal static partial void swapEmitter(ж<logger> l, bool swap) {
    Actionꓸꓸꓸ<@string, any> emit = [GoWrapper("(*logger).errorf-fm")] (@string p1, params ꓸꓸꓸany p2) => l.errorf(p1, p2);

    if (swap) {
        emit = [GoWrapper("(*logger).logf-fm")] (@string p1, params ꓸꓸꓸany p2) => l.logf(p1, p2);
    }

    emit("one %d", (nint)1);
    emit("two %d %d", (nint)2, (nint)3);
    emit("none");

    var rest = slice<any>([(nint)4, (nint)5]);
    emit("spread %d %d"u8, rest.ꓸꓸꓸ);
}

internal static partial void main() {
    apply(gather);

    apply([GoFunc("main.func1")] (@string prefix, params ꓸꓸꓸnint valsʗp) => {
        var vals = valsʗp.sslice();
        return fmt.Sprintf("%s|%d"u8, prefix, len(vals));
    });

    Funcꓸꓸꓸ<@string, nint, @string> f = default;

    if (f == nil) {
        fmt.Println("nil func value");
    }

    f = gather;
    fmt.Println(f("var", 10));

    report([GoFunc("main.func2")] (@string format, params ꓸꓸꓸany argsʗp) => {
        var args = argsʗp;
        fmt.Printf(format + "\n"u8, args.ꓸꓸꓸ);
    });

    var lg = Ꮡ(new logger(tag: "L"));
    swapEmitter(lg, false);
    swapEmitter(lg, true);
}

} // end main_package

namespace go;

using fmt = fmt_package;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

internal static nint sum(params ꓸꓸꓸnint numsʗp) {
    var nums = numsʗp.slice();

    fmt.Println("  sum: nil", nums == nil, "len", len(nums));
    nint total = 0;
    foreach (var (_, n) in range(nums)) {
        total += n;
    }
    return total;
}

internal static @string join(@string sep, params ꓸꓸꓸstring partsʗp) {
    var parts = partsʗp.slice();

    fmt.Println("  join: nil", parts == nil, "len", len(parts));
    @string @out = "";
    foreach (var (i, p) in range(parts)) {
        if (i > 0) {
            @out += sep;
        }
        @out += p;
    }
    return @out;
}

partial struct logger {
    internal nint lines;
}

internal static void logf(this ref logger l, @string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    l.lines++;
    fmt.Println("  logf:", format, "nil", args == nil, "len", len(args));
}

internal static nint count<T>(params variadic<T> xsʗp) {
    var xs = xsʗp.slice();

    fmt.Println("  count: nil", xs == nil, "len", len(xs));
    return len(xs);
}

internal static nint lists(params variadic<slice<nint>> xsʗp) {
    var xs = xsʗp.slice();

    fmt.Println("  lists: nil", xs == nil, "len", len(xs));
    return len(xs);
}

internal static partial void main() {
    fmt.Println("sum(nil...) =", sum(slice<nint>(default).ꓸꓸꓸ));
    fmt.Println("sum() =", sum());
    fmt.Println("sum([]int(nil)...) =", sum(slice<nint>(default).ꓸꓸꓸ));
    fmt.Println("sum(1, 2, 3) =", sum(1, 2, 3));
    fmt.Printf("join(\"-\", nil...) = %q\n"u8, join("-"u8, slice<@string>(default).ꓸꓸꓸ));

    logger l = default;
    l.logf("method"u8, slice<any>(default).ꓸꓸꓸ);
    fmt.Println("lines =", l.lines);

    Funcꓸꓸꓸ<nint, nint> f = sum;
    fmt.Println("f(nil...) =", f(slice<nint>(default).ꓸꓸꓸ));

    fmt.Println("count[int](nil...) =", count<nint>(slice<nint>(default).ꓸꓸꓸ));
    fmt.Printf("fmt.Sprint(nil...) = %q\n"u8, fmt.Sprint(slice<any>(default).ꓸꓸꓸ));
    fmt.Println("append([]int{1}, nil...) =", append(slice<nint>([1]), slice<nint>(default).ꓸꓸꓸ));
    fmt.Println("lists(nil...) =", lists(slice<slice<nint>>(default).ꓸꓸꓸ));
}

} // end main_package

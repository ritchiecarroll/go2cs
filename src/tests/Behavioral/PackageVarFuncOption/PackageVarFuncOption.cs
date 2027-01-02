namespace go;

using fmt = fmt_package;
using ꓸꓸꓸOption = variadic<main_package.Option>;

partial class main_package {

public delegate void Option(ж<options> _);

public partial struct options {
    internal bool ignoreCase, foldWidth;
    internal nint n;
    internal slice<@string> trace;
}

[GoLazy] partial class lazyᴛearly { internal static Action<ж<options>> early = [GoFunc("init.func1")] (ж<options> o) => {
    o.n++;
    o.trace = append(o.trace, (@string)"early");
}; }

[GoLazy] partial class lazyᴛEarly { public static Option Early = (early is {} fnᴛ1 ? new Option(fnᴛ1) : null); }

[GoLazy] partial class lazyᴛIgnoreCase { public static Option IgnoreCase = (ignoreCase is {} fnᴛ2 ? new Option(fnᴛ2) : null); }
[GoLazy] partial class lazyᴛFoldWidth { public static Option FoldWidth = (foldWidth is {} fnᴛ3 ? new Option(fnᴛ3) : null); }

[GoLazy] partial class lazyᴛignoreCase { internal static Action<ж<options>> ignoreCase = [GoFunc("init.func2")] (ж<options> o) => {
    o.ignoreCase = true;
    o.trace = append(o.trace, (@string)"ignoreCase");
}; }
[GoLazy] partial class lazyᴛfoldWidth { internal static Action<ж<options>> foldWidth = [GoFunc("init.func3")] (ж<options> o) => {
    o.foldWidth = true;
    o.trace = append(o.trace, (@string)"foldWidth");
}; }

public static Option Big = ((choose([1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18])) is {} fnᴛ4 ? new Option(fnᴛ4) : null);

internal static Action<ж<options>> choose(slice<nint> steps) {
    var stepsʗ1 = steps;
    return [GoFunc("choose.func1")] (ж<options> o) => {
        o.n += len(stepsʗ1);
        o.trace = append(o.trace, (@string)"big");
    };
}

internal static Action<ж<options>> none;

public static Option Nothing = (none is {} fnᴛ1 ? new Option(fnᴛ1) : null);

[GoLazy] partial class lazyᴛLiteral { public static Option Literal = [GoFunc("init.func4")] (ж<options> o) => {
    o.n *= 2;
    o.trace = append(o.trace, (@string)"literal");
}; }

internal static partial options apply(params ꓸꓸꓸOption optsʗp) {
    var opts = optsʗp.sslice();

    ref var o = ref heap(new options(), out var Ꮡo);
    foreach (var (_, f) in range(opts)) {
        if (f != nil) {
            f(Ꮡo);
        }
    }
    return o;
}

internal static partial void main() {
    var o = apply(Early, IgnoreCase, FoldWidth, Big, Nothing, Literal);
    fmt.Println(o.ignoreCase, o.foldWidth, o.n, o.trace);
    fmt.Println("Nothing is nil:", Nothing == nil, "Early is nil:", Early == nil);

    ref var p = ref heap(new options(), out var Ꮡp);
    IgnoreCase(Ꮡp);
    Big(Ꮡp);
    fmt.Println(p.ignoreCase, p.n, p.trace);
}

} // end main_package

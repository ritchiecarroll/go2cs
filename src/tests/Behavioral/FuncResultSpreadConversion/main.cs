namespace go;

using context = context_package;
using errors = errors_package;
using fmt = fmt_package;

partial class main_package {

public delegate void Stop(error _);

internal static (context.Context, context.CancelCauseFunc) pairS() {
    return context.WithCancelCause(context.Background());
}

internal static partial void use(context.Context ctx, Action<error> cancel) {
    cancel(errors.New("spread"));
    fmt.Println(ctx.Err(), context.Cause(ctx));
}

internal static void useNamed(nint n, Stop s) {
    fmt.Println("named", n, s == nil);
}

internal static void useMany(@string label, params variadic<Action<error>> fsʗp) {
    var fs = fsʗp.sslice();

    fmt.Println(label, len(fs), fs[0] == nil, fs[1] != nil);
}

internal static (nint, Action<error>) two() {
    return (4, [GoFunc("two.func1")] (error _) => {
    });
}

internal static (nint, Action<error>) twoNil() { return (5, default); }

internal static (@string, Stop, Stop) labeled() {
    return ("many", default, [GoFunc("labeled.func1")] (error _) => {
    });
}

internal static (context.CancelCauseFunc, context.CancelCauseFunc) pair() {
    var (_, c1) = context.WithCancelCause(context.Background());
    var (_, c2) = context.WithCancelCause(context.Background());
    return (c1, c2);
}

internal static (nint, Action<error>, @string) three() {
    return (3, [GoFunc("three.func1")] (error _) => {
    }, "x");
}

internal static (context.CancelCauseFunc, context.CancelCauseFunc) tupleᴛ1ʗ = pair();
internal static Action<error> ga = (tupleᴛ1ʗ.Item1 is {} fnᴛ1 ? new Action<error>(fnᴛ1) : null);
internal static Action<error> gb = (tupleᴛ1ʗ.Item2 is {} fnᴛ2 ? new Action<error>(fnᴛ2) : null);

internal static void main() {
    var (ᴛ1, ᴛ2) = context.WithCancelCause(context.Background());
    use(ᴛ1, (ᴛ2 is {} fnᴛ1 ? new Action<error>(fnᴛ1) : null));
    var (ᴛ3, ᴛ4) = pairS();
    use(ᴛ3, (ᴛ4 is {} fnᴛ2 ? new Action<error>(fnᴛ2) : null));
    var (ᴛ5, ᴛ6) = two();
    useNamed(ᴛ5, (ᴛ6 is {} fnᴛ3 ? new Stop(fnᴛ3) : null));
    var (ᴛ7, ᴛ8) = twoNil();
    useNamed(ᴛ7, (ᴛ8 is {} fnᴛ4 ? new Stop(fnᴛ4) : null));
    var (ᴛ9, ᴛ10, ᴛ11) = labeled();
    useMany(ᴛ9, (ᴛ10 is {} fnᴛ5 ? new Action<error>(fnᴛ5) : null), (ᴛ11 is {} fnᴛ6 ? new Action<error>(fnᴛ6) : null));
    var (ᴛ12, ᴛ13) = two();
    func([GoFunc("main.func1")] (nint n, Stop s) => {
        fmt.Println("literal", n, s == nil);
    })(ᴛ12, (ᴛ13 is {} fnᴛ7 ? new Stop(fnᴛ7) : null));

    var (aᴛ1, bᴛ1) = pair();
    Action<error> a = (aᴛ1 is {} fnᴛ8 ? new Action<error>(fnᴛ8) : null);
    Action<error> b = (bᴛ1 is {} fnᴛ9 ? new Action<error>(fnᴛ9) : null);
    fmt.Println(a != nil, b != nil, ga != nil, gb != nil);
    nint m = 0;
    Stop st = default(Stop)!;
    @string u = "";
    (m, var stᴛ1, u) = three();
    st = (stᴛ1 is {} fnᴛ10 ? new Stop(fnᴛ10) : null);
    fmt.Println(m, st != nil, u);
}

} // end main_package

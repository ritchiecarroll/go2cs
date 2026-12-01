namespace go;

using context = context_package;
using errors = errors_package;
using fmt = fmt_package;

partial class main_package {

public delegate void Stop(error _);

internal static (context.Context, context.CancelCauseFunc) pairS() {
    return context.WithCancelCause(context.Background());
}

internal static void use(context.Context ctx, Action<error> cancel) {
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
internal static Action<error> ga = builtin.NilSafeDelegateConversion<Action<error>, context.CancelCauseFunc>(tupleᴛ1ʗ.Item1);
internal static Action<error> gb = builtin.NilSafeDelegateConversion<Action<error>, context.CancelCauseFunc>(tupleᴛ1ʗ.Item2);

internal static void main() {
    var (ᴛ1, ᴛ2) = context.WithCancelCause(context.Background());
    use(ᴛ1, builtin.NilSafeDelegateConversion<Action<error>, context.CancelCauseFunc>(ᴛ2));
    var (ᴛ3, ᴛ4) = pairS();
    use(ᴛ3, builtin.NilSafeDelegateConversion<Action<error>, context.CancelCauseFunc>(ᴛ4));
    var (ᴛ5, ᴛ6) = two();
    useNamed(ᴛ5, builtin.NilSafeDelegateConversion<Stop, Action<error>>(ᴛ6));
    var (ᴛ7, ᴛ8) = twoNil();
    useNamed(ᴛ7, builtin.NilSafeDelegateConversion<Stop, Action<error>>(ᴛ8));
    var (ᴛ9, ᴛ10, ᴛ11) = labeled();
    useMany(ᴛ9, builtin.NilSafeDelegateConversion<Action<error>, Stop>(ᴛ10), builtin.NilSafeDelegateConversion<Action<error>, Stop>(ᴛ11));
    var (ᴛ12, ᴛ13) = two();
    func([GoFunc("main.func1")] (nint n, Stop s) => {
        fmt.Println("literal", n, s == nil);
    })(ᴛ12, builtin.NilSafeDelegateConversion<Stop, Action<error>>(ᴛ13));

    var (aᴛ1, bᴛ1) = pair();
    Action<error> a = builtin.NilSafeDelegateConversion<Action<error>, context.CancelCauseFunc>(aᴛ1);
    Action<error> b = builtin.NilSafeDelegateConversion<Action<error>, context.CancelCauseFunc>(bᴛ1);
    fmt.Println(a != nil, b != nil, ga != nil, gb != nil);
    nint m = 0;
    Stop st = default(Stop)!;
    @string u = "";
    (m, var stᴛ1, u) = three();
    st = builtin.NilSafeDelegateConversion<Stop, Action<error>>(stᴛ1);
    fmt.Println(m, st != nil, u);
}

} // end main_package

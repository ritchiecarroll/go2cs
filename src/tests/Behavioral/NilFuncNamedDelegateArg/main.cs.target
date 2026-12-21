namespace go;

using fmt = fmt_package;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial struct Message {
    internal @string text;
}

public delegate void ErrorReporter(ж<Message> m, params ꓸꓸꓸany argsʗp);

public delegate @string Handler(nint n);

public static partial @string Serve(this Handler h, nint n) { return "served "u8 + h(n); }

public static T IfElse<T>(bool b, T whenTrue, T whenFalse) {
    whenTrue = whenTrue.ΔCopy();
    whenFalse = whenFalse.ΔCopy();

    if (b) {
        return whenTrue;
    }
    return whenFalse;
}

partial struct relater {
    internal nint count;
}

internal static void reportError(this ref relater r, ж<Message> Ꮡm, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();
    ref var m = ref Ꮡm.DerefOrNull();

    r.count++;
    fmt.Println("report", m.text, len(args));
}

internal static partial void check(@string label, ErrorReporter report) {
    if (report == nil) {
        fmt.Println(label, "nil reporter");
        return;
    }
    report(Ꮡ(new Message(label)), (nint)1, (nint)2);
}

internal static void serve(@string label, Handler h) {
    if (h == nil) {
        fmt.Println(label, "nil handler");
        return;
    }
    fmt.Println(label, h.Serve(7));
}

internal static partial void plain(@string label, Func<nint, @string> f) {
    if (f == nil) {
        fmt.Println(label, "nil func");
        return;
    }
    fmt.Println(label, f(3));
}

internal static @string @double(nint n) { return fmt.Sprint(n * 2); }

partial struct holder {
    internal ErrorReporter report;
    internal Handler h;
    internal Func<nint, @string> f;
}

internal static void describe(this holder x, @string label) {
    fmt.Println(label, x.report == nil, x.h == nil, x.f == nil);
}

internal static void main() {
    var r = Ꮡ(new relater());

    check("ifelse-nil", ((IfElse<Actionꓸꓸꓸ<ж<Message>, any>>(false, r.reportError, (Actionꓸꓸꓸ<ж<Message>, any>)(default))) is {} fnᴛ1 ? new ErrorReporter(fnᴛ1) : null));
    check("ifelse-set", ((IfElse<Actionꓸꓸꓸ<ж<Message>, any>>(true, r.reportError, (Actionꓸꓸꓸ<ж<Message>, any>)(default))) is {} fnᴛ2 ? new ErrorReporter(fnᴛ2) : null));
    check("method", new ErrorReporter(r.reportError));
    check("literal", [GoFunc("main.func1")] (ж<Message> m, params ꓸꓸꓸany argsʗp) => {
        var args = argsʗp.sslice();
        fmt.Println("literal", m.text, len(args));
    });
    Actionꓸꓸꓸ<ж<Message>, any> unnamed = default;
    check("unnamed-nil", (unnamed is {} fnᴛ3 ? new ErrorReporter(fnᴛ3) : null));
    ErrorReporter named = default;
    check("named-nil", named);

    Func<nint, @string> g = default;
    serve("handler-nil", (g is {} fnᴛ4 ? new Handler(fnᴛ4) : null));
    serve("handler-func", new Handler(@double));
    serve("handler-literal", [GoFunc("main.func2")] (nint n) => fmt.Sprint(n + 1));
    g = @double;
    serve("handler-set", (g is {} fnᴛ5 ? new Handler(fnᴛ5) : null));

    Handler nilHandler = default;
    plain("plain-nil", (nilHandler is {} fnᴛ6 ? new Func<nint, @string>(fnᴛ6) : null));
    plain("plain-set", ((new Handler(@double)) is {} fnᴛ7 ? new Func<nint, @string>(fnᴛ7) : null));

    Func<nint, @string> nilFunc = default;
    new holder(report: ((IfElse<Actionꓸꓸꓸ<ж<Message>, any>>(false, r.reportError, (Actionꓸꓸꓸ<ж<Message>, any>)(default))) is {} fnᴛ8 ? new ErrorReporter(fnᴛ8) : null), h: (nilFunc is {} fnᴛ9 ? new Handler(fnᴛ9) : null), f: (nilHandler is {} fnᴛ10 ? new Func<nint, @string>(fnᴛ10) : null)).describe("fields-nil");
    new holder(report: ((IfElse<Actionꓸꓸꓸ<ж<Message>, any>>(true, r.reportError, (Actionꓸꓸꓸ<ж<Message>, any>)(default))) is {} fnᴛ11 ? new ErrorReporter(fnᴛ11) : null), h: new Handler(@double), f: ((new Handler(@double)) is {} fnᴛ12 ? new Func<nint, @string>(fnᴛ12) : null)).describe("fields-set");

    fmt.Println("reports", r.count);
}

} // end main_package

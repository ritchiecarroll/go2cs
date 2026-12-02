namespace go;

using fmt = fmt_package;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial struct Message {
    internal @string text;
}

public delegate void ErrorReporter(ж<Message> m, params ꓸꓸꓸany argsʗp);

public delegate @string Handler(nint n);

public static @string Serve(this Handler h, nint n) { return "served "u8 + h(n); }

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

internal static void check(@string label, ErrorReporter report) {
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

internal static void plain(@string label, Func<nint, @string> f) {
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

    check("ifelse-nil", builtin.NilSafeDelegateConversion<ErrorReporter, Actionꓸꓸꓸ<ж<Message>, any>>(IfElse<Actionꓸꓸꓸ<ж<Message>, any>>(false, r.reportError, (Actionꓸꓸꓸ<ж<Message>, any>)(default))));
    check("ifelse-set", builtin.NilSafeDelegateConversion<ErrorReporter, Actionꓸꓸꓸ<ж<Message>, any>>(IfElse<Actionꓸꓸꓸ<ж<Message>, any>>(true, r.reportError, (Actionꓸꓸꓸ<ж<Message>, any>)(default))));
    check("method", new ErrorReporter(r.reportError));
    check("literal", [GoFunc("main.func1")] (ж<Message> m, params ꓸꓸꓸany argsʗp) => {
        var args = argsʗp.sslice();
        fmt.Println("literal", m.text, len(args));
    });
    Actionꓸꓸꓸ<ж<Message>, any> unnamed = default;
    check("unnamed-nil", builtin.NilSafeDelegateConversion<ErrorReporter, Actionꓸꓸꓸ<ж<Message>, any>>(unnamed));
    ErrorReporter named = default;
    check("named-nil", named);

    Func<nint, @string> g = default;
    serve("handler-nil", builtin.NilSafeDelegateConversion<Handler, Func<nint, @string>>(g));
    serve("handler-func", new Handler(@double));
    serve("handler-literal", [GoFunc("main.func2")] (nint n) => fmt.Sprint(n + 1));
    g = @double;
    serve("handler-set", builtin.NilSafeDelegateConversion<Handler, Func<nint, @string>>(g));

    Handler nilHandler = default;
    plain("plain-nil", builtin.NilSafeDelegateConversion<Func<nint, @string>, Handler>(nilHandler));
    plain("plain-set", builtin.NilSafeDelegateConversion<Func<nint, @string>, Handler>(new Handler(@double)));

    Func<nint, @string> nilFunc = default;
    new holder(report: builtin.NilSafeDelegateConversion<ErrorReporter, Actionꓸꓸꓸ<ж<Message>, any>>(IfElse<Actionꓸꓸꓸ<ж<Message>, any>>(false, r.reportError, (Actionꓸꓸꓸ<ж<Message>, any>)(default))), h: builtin.NilSafeDelegateConversion<Handler, Func<nint, @string>>(nilFunc), f: builtin.NilSafeDelegateConversion<Func<nint, @string>, Handler>(nilHandler)).describe("fields-nil");
    new holder(report: builtin.NilSafeDelegateConversion<ErrorReporter, Actionꓸꓸꓸ<ж<Message>, any>>(IfElse<Actionꓸꓸꓸ<ж<Message>, any>>(true, r.reportError, (Actionꓸꓸꓸ<ж<Message>, any>)(default))), h: new Handler(@double), f: builtin.NilSafeDelegateConversion<Func<nint, @string>, Handler>(new Handler(@double))).describe("fields-set");

    fmt.Println("reports", r.count);
}

} // end main_package

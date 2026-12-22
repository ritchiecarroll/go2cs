namespace go;

using errors = errors_package;
using fmt = fmt_package;
using runtime = runtime_package;
using strings = strings_package;

partial class main_package {

partial struct handler {
    internal @string name;
    internal Func<nint> run;
}

internal static @string /*result*/ serve(handler h) { @string result = default; GoFrame ᒐ = default; try {
    defer([GoFunc("serve.func1")] () => {
        var r = recover();
        if (r == nil) {
            return;
        }
        var (text, isString) = r._<@string>(ᐧ);
        var (_, isError) = r._<error>(ᐧ);
        var (_, isRuntime) = r._<runtime.Error>(ᐧ);
        result = fmt.Sprint("recovered, string ", isString, ", error ", isError, ", runtime.Error ", isRuntime,
            ", names go2cs ", strings.HasPrefix(text, "go2cs: "));
    }, ref ᒐ);
    result = fmt.Sprint("answered ", h.run());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return result; }

internal static (nint n, error err) wrapped(Func<nint> run) { nint n = default; error err = default; GoFrame ᒐ = default; try {
    defer([GoFunc("wrapped.func1")] () => {
        var r = recover(); if (r != nil) {
            (n, err) = (-1, errors.New("handler failed"));
        }
    }, ref ᒐ);
    (n, err) = (run(), default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (n, err); }

internal static void order(Func<nint> run) { GoFrame ᒐ = default; try {
    defer(ᴛ1 => fmt.Println("order: outer recovered:", ᴛ1), recovered(run), ref ᒐ);
    defer(() => fmt.Println("order: deferred first"), ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static bool /*ok*/ recovered(Func<nint> run) { bool ok = default; GoFrame ᒐ = default; try {
    defer([GoFunc("recovered.func1")] () => {
        ok = recover() != nil;
    }, ref ᒐ);
    defer([GoFunc("recovered.func2")] () => {
        var r = recover();
        fmt.Println("inner sees it:", r != nil);
        throw panic(r);
    }, ref ᒐ);
    run();
    ok = false;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return ok; }

internal static partial void main() { GoFrame ᒐ = default; try {
    var handlers = new handler[]{
        new("fine", [GoFunc("main.func1")] () => 7),
        new("unsupported", unsupported),
        new("unsupportedOnSystem", unsupportedOnSystem),
        new("unsupportedInInitializer", unsupportedInInitializer),
        new("refusedInInitializer", refusedInInitializer),
        new("noCode", noCode),
        new("fine again", [GoFunc("main.func2")] () => 8)
    }.slice();

    for (nint round = 1; round <= 2; round++) {
        foreach (var (_, h) in range(handlers)) {
            fmt.Println(round, h.name + ":", serve(h));
        }
    }

    var (ᴛ1, ᴛ2) = wrapped(unsupported);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = wrapped(refusedInInitializer);
    fmt.Println(ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6) = wrapped([GoFunc("main.func3")] () => 3);
    fmt.Println(ᴛ5, ᴛ6);
    order(unsupportedOnSystem);

    var results = new channel<@string>(0);
    foreach (var (_, vᴛ1) in range(handlers)) {
        ref var h = ref heap(new handler(), out var Ꮡh);
        h = vᴛ1;

        var hʗ1 = h;
        var resultsʗ1 = results;
        goǃ([GoFunc("main.func4")] () => {
            var evalᴛ1 = serve(hʗ1);
            resultsʗ1.ᐸꟷ(evalᴛ1);
        });
    }
    nint count = 0;
    foreach (var _ᴛ1 in range(len(handlers))) {
        if (strings.HasPrefix(ᐸꟷ(results), "recovered")) {
            count++;
        }
    }
    fmt.Println("goroutines recovered:", count);

    defer(() => fmt.Println("deferred calls run before the program ends"), ref ᒐ);
    unsupported();
    fmt.Println("not reached");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package

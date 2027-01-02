namespace go;

using fmt = fmt_package;
using Δlog = log_package;
using slog = go.log.slog_package;
using os = os_package;
using path = path_package;
using runtime = runtime_package;
using System.Runtime.CompilerServices;
using go.log;
using Δio = io_package;

partial class main_package {

internal delegate void handler(nint n);

internal delegate handler middleware(handler _);

internal static partial nint here(@string what) {
    var line = slice<nint>([]);
    for (nint skip = 1; skip < 3; skip++) {
        var (_, @file, l, _) = runtime.Caller(skip);
        if (path.Ext(@file) == ".go"u8) {
            line = append(line, l);
        }
    }
    fmt.Println(what, line);
    return len(what);
}

internal static ж<Δlog.Logger> @short = Δlog.New(new os.FileжWriter(os.Stdout), "", Δlog.Lshortfile);

internal static ж<slog.Logger> source = slog.New(new slog.TextHandlerжHandler(slog.NewTextHandler(new os.FileжWriter(os.Stdout), Ꮡ(new slog.HandlerOptions(AddSource: true, ReplaceAttr: [GoFunc("init.func1")] (slice<@string> _, slog.Attr a) => {
    var (s, ok) = a.Value.Any()._<ж<slog.Source>>(ᐧ); if (ok) {
        return slog.String("source", fmt.Sprint(path.Base(s.File), ":", s.Line));
    }
    if (a.Key == slog.TimeKey) {
        return new slog.Attr();
    }
    return a;
}
)))));

internal static partial void serve(middleware m, handler last) { m(last)(7); }

[GoLazy] partial class lazyᴛpackaged { internal static middleware packaged = [GoFunc("init.func2")] (handler next) => (handler)([MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func2.1")] (nint n) => {
        here("package variable");
        @short.Println("package variable");
        next(n);
    }); }

[GoLazy] partial class lazyᴛtable { internal static map<@string, middleware> table = new map<@string, middleware>{
    ["in a map"] = [GoFunc("init.func3")] (handler next) => (handler)([MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func3.1")] (nint n) => {
            source.Info("in a map");
            next(n);
        })
}; }

internal static partial void middlewareLines() {
    serve([GoFunc("middlewareLines.func1")] (handler next) => (handler)([MethodImpl(MethodImplOptions.NoInlining), GoFunc("middlewareLines.func1.1")] (nint n) => {
            here("before");
            @short.Println("before");
            source.Info("before", "n", n);
            if (n > 5) {
                here("in a block");
            }
            next(n);
            here("after");
        }), [MethodImpl(MethodImplOptions.NoInlining), GoFunc("middlewareLines.func2")] (nint n) => {
        here("last");
    });

    serve([GoFunc("middlewareLines.func3")] (handler next) => new handler([MethodImpl(MethodImplOptions.NoInlining), GoFunc("middlewareLines.func3.1")] (nint n) => { GoFrame ᒐ = default; try {
            defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("middlewareLines.func3.1.1")] () => {
                var r = recover();
                here("deferred");
                @short.Println("recovered:", r);
                source.Warn("recovered");
            }, ref ᒐ);
            next(n);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }), [GoFunc("middlewareLines.func4")] (nint n) => {
        throw panic("from the last");
    });

    [GoFunc("middlewareLines.func5")] Func<middleware, middleware> outer(@string name) => [GoFunc("middlewareLines.func5.1")] (middleware m) => (middleware)([MethodImpl(MethodImplOptions.NoInlining), GoFunc("middlewareLines.func5.1.1")] (handler next) => {
                here(name);
                return m([MethodImpl(MethodImplOptions.NoInlining), GoFunc("middlewareLines.func5.1.1.1")] (nint n) => {
                    @short.Println(name);
                    next(n);
                });
            });
    serve(outer("nested")(packaged), [MethodImpl(MethodImplOptions.NoInlining), GoFunc("middlewareLines.func6")] (nint n) => {
        here("last of nested");
    });

    [GoFunc("middlewareLines.func7")] Func<Func<nint>> three() => [GoFunc("middlewareLines.func7.1")] () => [MethodImpl(MethodImplOptions.NoInlining), GoFunc("middlewareLines.func7.1.1")] () => {
                source.Info("three deep");
                return here("three deep");
            };
    three()()();

    serve(table["in a map"], [MethodImpl(MethodImplOptions.NoInlining), GoFunc("middlewareLines.func8")] (nint n) => {
        here("last of the map");
    });

    [GoFunc("middlewareLines.func9")] (nint, Action) pair() => (1, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("middlewareLines.func9.1")] () => {
            here("second result");
        });
    var (_, second) = pair();
    second();

    [GoFunc("middlewareLines.func10")] slice<Action> many() => new Action[]{
            [MethodImpl(MethodImplOptions.NoInlining), GoFunc("middlewareLines.func10.1")] () => {
                here("first of a slice");
            },
            [MethodImpl(MethodImplOptions.NoInlining), GoFunc("middlewareLines.func10.2")] () => {
                @short.Println("second of a slice");
            }
        }.slice();
    foreach (var (_, f) in range(many())) {
        f();
    }

    var done = new channel<bool>(0);
    var doneʗ1 = done;
    [GoFunc("middlewareLines.func11")] Action spawn() {
        var doneʗ2 = doneʗ1;
        return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("middlewareLines.func11.1")] () => {
            var doneʗ3 = doneʗ2;
            goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("middlewareLines.func11.1.1")] () => {
                here("spawned");
                doneʗ3.ᐸꟷ(true);
            });
        };
    }
    spawn()();
    ᐸꟷ(done);
}

} // end main_package

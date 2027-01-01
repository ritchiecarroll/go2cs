namespace go;

using fmt = fmt_package;
using Δlog = log_package;
using slog = go.log.slog_package;
using os = os_package;
using lib = LiteralInterceptorSameNamedMethods.lib_package;
using LiteralInterceptorSameNamedMethods;
using System.Runtime.CompilerServices;
using go.log;
using Δio = io_package;

partial class main_package {

partial struct app {
    public lib.Logger Log;
    internal ж<Δlog.Logger> std;
    internal slice<lib.Logger> logs;
}

partial struct wrapped {
    /*embed*/ internal app app;
}

internal static lib.Logger logger(this ref app a) { return a.Log; }

internal static T same<T>(T v) {
    v = v.ΔCopy();

    return v;
}

internal static partial void fieldReceivers(lib.Logger l) {
    var a = Ꮡ(new app(Log: l, std: Δlog.New(new os.FileжWriter(os.Stdout), "std: ", 0), logs: [l]));

    l.Print("parameter", (nint)1);
    lib.Logger typed = a.Log;
    typed.Print("typed", (nint)1);
    var method = a.logger();
    method.Print("method", (nint)1);

    a.Log.Print((@string)"direct", (nint)1);
    var field = a.Log;
    field.Print((@string)"field", (nint)1);
    var fieldʗ1 = field;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("fieldReceivers.func1")] () => {
        fieldʗ1.Print((@string)"captured", (nint)1);
    })();
    var again = field;
    again.Print((@string)"copied", (nint)1);
    var element = a.logs[0];
    element.Print((@string)"element", (nint)1);
    foreach (var (_, ranged) in range(a.logs)) {
        ranged.Print((@string)"ranged", (nint)1);
    }
    var w = new wrapped(a.Value);
    var promoted = w.Log;
    promoted.Print((@string)"promoted", (nint)1);
    var generic = same(a.Log);
    generic.Print((@string)"generic", (nint)1);
    var std = a.std;
    std.Println((@string)"std", (nint)1);
    var inner = a.Log; if (inner != nil) {
        inner.Print((@string)"inner", (nint)1);
    }
}

internal static void main() {
    var v = new lib.Value(Name: "v");
    var p = Ꮡ(new lib.Pointer(Name: "p"));

    v.Info("hello", "k", (nint)1);
    p.Info("hello", "k", (nint)1);
    p.Info("hello", "k", (nint)1);

    var s = slog.New(new slog.TextHandlerжHandler(slog.NewTextHandler(new os.FileжWriter(os.Stdout), Ꮡ(new slog.HandlerOptions(ReplaceAttr: [GoFunc("main.func1")] (slice<@string> _, slog.Attr a) => {
        if (a.Key == slog.TimeKey) {
            return new slog.Attr();
        }
        return a;
    }
    )))));
    s.Info("hello", "k", (nint)1);

    Δlog.SetFlags(0);
    Δlog.SetOutput(new os.FileжWriter(os.Stdout));
    Δlog.SetPrefix("log: ");
    fmt.Println("hello", "k");
    Δlog.Println("hello", "k");

    lib.Show("hello", "k", (nint)1);

    fieldReceivers(new lib.Printer());
}

} // end main_package

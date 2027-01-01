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

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object directˢ = (@string)"direct"u8;
private static readonly object fieldˢ = (@string)"field"u8;
private static readonly object capturedˢ = (@string)"captured"u8;
private static readonly object copiedˢ = (@string)"copied"u8;
private static readonly object elementˢ = (@string)"element"u8;
private static readonly object rangedˢ = (@string)"ranged"u8;
private static readonly object promotedˢ = (@string)"promoted"u8;
private static readonly object genericˢ = (@string)"generic"u8;
private static readonly object stdˢ = (@string)"std"u8;
private static readonly object innerˢ = (@string)"inner"u8;

internal static partial void fieldReceivers(lib.Logger l) {
    var a = Ꮡ(new app(Log: l, std: Δlog.New(new os.FileжWriter(os.Stdout), "std: ", 0), logs: [l]));

    l.Print("parameter", (nint)1);
    lib.Logger typed = a.Log;
    typed.Print("typed", (nint)1);
    var method = a.logger();
    method.Print("method", (nint)1);

    a.Log.Print(directˢ, (nint)1);
    var field = a.Log;
    field.Print(fieldˢ, (nint)1);
    var fieldʗ1 = field;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("fieldReceivers.func1")] () => {
        fieldʗ1.Print(capturedˢ, (nint)1);
    })();
    var again = field;
    again.Print(copiedˢ, (nint)1);
    var element = a.logs[0];
    element.Print(elementˢ, (nint)1);
    foreach (var (_, ranged) in range(a.logs)) {
        ranged.Print(rangedˢ, (nint)1);
    }
    var w = new wrapped(a.Value);
    var promoted = w.Log;
    promoted.Print(promotedˢ, (nint)1);
    var generic = same(a.Log);
    generic.Print(genericˢ, (nint)1);
    var std = a.std;
    std.Println(stdˢ, (nint)1);
    var inner = a.Log; if (inner != nil) {
        inner.Print(innerˢ, (nint)1);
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

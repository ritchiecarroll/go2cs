namespace go;

using fmt = fmt_package;
using Δlog = log_package;
using slog = go.log.slog_package;
using os = os_package;
using lib = LiteralInterceptorSameNamedMethods.lib_package;
using LiteralInterceptorSameNamedMethods;
using go.log;
using Δio = io_package;

partial class main_package {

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
}

} // end main_package

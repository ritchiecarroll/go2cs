namespace go.github.com.go_chi.chi.v5;

using bytes = bytes_package;
using context = context_package;
using log = log_package;
using http = go.net.http_package;
using os = os_package;
using runtime = runtime_package;
using time = time_package;
using go.net;
using io = io_package;
using ꓸꓸꓸany = variadic<any>;

partial class middleware_package {

public static ж<contextKey> LogEntryCtxKey = Ꮡ(new contextKey("LogEntry"));
public static readonly ж<Func<http.Handler, http.Handler>> ᏑDefaultLogger = new StaticBox<Func<http.Handler, http.Handler>>(default(Func<http.Handler, http.Handler>));
public static ref Func<http.Handler, http.Handler> DefaultLogger => ref ((StaticBox<Func<http.Handler, http.Handler>>)ᏑDefaultLogger).ValueSlot;

public static partial http.Handler Logger(http.Handler next) {
    return DefaultLogger(next);
}

public static Func<http.Handler, http.Handler> RequestLogger(LogFormatter f) {
    return [GoFunc("RequestLogger.func1")] (http.Handler next) => {
        var fn = [GoFunc("RequestLogger.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => { GoFrame ᒐ = default; try {
            var entry = f.NewLogEntry(r);
            var ww = NewWrapResponseWriter(w, r.ProtoMajor);

            ref var t1 = ref heap<time.Time>(time.Now(), out var Ꮡt1);
            var entryʗ1 = entry;
            var t1ʗ1 = t1;
            var wwʗ1 = ww;
            defer([GoFunc("RequestLogger.func1.1.1")] () => {
                entryʗ1.Write(wwʗ1.Status(), wwʗ1.BytesWritten(), wwʗ1.Header(), time.Since(t1ʗ1), default);
            }, ref ᒐ);

            next.ServeHTTP(ww, WithLogEntry(r, entry));
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
        return new http_HandlerFuncᴠHandler((fn is {} fnᴛ1 ? new http.HandlerFunc(fnᴛ1) : null));
    };
}

partial interface LogFormatter {
    LogEntry NewLogEntry(ж<http.Request> r);
}

partial interface LogEntry {
    void Write(nint status, nint bytes, http.Header header, time.Duration elapsed, any extra);
    void Panic(any v, slice<byte> stack);
}

public static partial LogEntry GetLogEntry(ж<http.Request> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var (entry, _) = r.Context().Value(LogEntryCtxKey.OrTypedNil())._<LogEntry>(ᐧ);
    return entry;
}

public static ж<http.Request> WithLogEntry(ж<http.Request> Ꮡr, LogEntry entry) {
    ref var r = ref Ꮡr.DerefOrNull();

    Ꮡr = r.WithContext(context.WithValue(r.Context(), LogEntryCtxKey.OrTypedNil(), entry)); r = ref Ꮡr.DerefOrNull();
    return Ꮡr;
}

partial interface LoggerInterface {
    void Print(params ꓸꓸꓸany vʗp);
}

partial struct DefaultLogFormatter {
    public LoggerInterface Logger;
    public bool NoColor;
}

internal static LogEntry NewLogEntry⁔(/*this*/ ж<DefaultLogFormatter> Ꮡl, ж<http.Request> Ꮡr) {
    ref var l = ref Ꮡl.DerefOrNull();
    ref var r = ref Ꮡr.DerefOrNull();

    var ctx = r.Context();

    ref var useColor = ref heap<bool>(!l.NoColor, out var ᏑuseColor);
    var entry = Ꮡ(new defaultLogEntry(
        DefaultLogFormatter: Ꮡl,
        request: Ꮡr,
        buf: Ꮡ(new bytes.Buffer()),
        useColor: useColor
    ));

    @string reqID = GetReqID(ctx);
    if (reqID != ""u8) {
        cW(new bytes_BufferжWriter(entry.buf), useColor, nYellow, "[%s] ", reqID);
    }
    cW(new bytes_BufferжWriter(entry.buf), useColor, nCyan, "\"");
    cW(new bytes_BufferжWriter(entry.buf), useColor, bMagenta, "%s ", r.Method);

    @string scheme = "http";
    if (r.TLS != nil) {
        scheme = "https";
    }
    cW(new bytes_BufferжWriter(entry.buf), useColor, nCyan, "%s://%s%s %s\" ", scheme, r.Host, r.RequestURI, r.Proto);

    entry.buf.WriteString("from ");
    @string clientIP = GetClientIP(ctx);
    if (clientIP == ""u8) {
        clientIP = r.RemoteAddr;
    }
    entry.buf.WriteString(clientIP);
    entry.buf.WriteString(" - ");

    return new defaultLogEntryжLogEntry(entry);
}

partial struct defaultLogEntry {
    /*embed*/ public ж<DefaultLogFormatter> DefaultLogFormatter;
    internal ж<http.Request> request;
    internal ж<bytes.Buffer> buf;
    internal bool useColor;
}

internal static void Write⁔(/*this*/ ref defaultLogEntry l, nint status, nint bytes, http.Header header, time.Duration elapsed, any extra) {
    switch (ᐧ) {
    case {} when status is < 200: {
        cW(new bytes_BufferжWriter(l.buf), l.useColor, bBlue, "%03d", status);
        break;
    }
    case {} when status is < 300: {
        cW(new bytes_BufferжWriter(l.buf), l.useColor, bGreen, "%03d", status);
        break;
    }
    case {} when status is < 400: {
        cW(new bytes_BufferжWriter(l.buf), l.useColor, bCyan, "%03d", status);
        break;
    }
    case {} when status is < 500: {
        cW(new bytes_BufferжWriter(l.buf), l.useColor, bYellow, "%03d", status);
        break;
    }
    default: {
        cW(new bytes_BufferжWriter(l.buf), l.useColor, bRed, "%03d", status);
        break;
    }}

    cW(new bytes_BufferжWriter(l.buf), l.useColor, bBlue, " %dB", bytes);

    l.buf.WriteString(" in ");
    if (elapsed < 500 * time.Millisecond) {
        cW(new bytes_BufferжWriter(l.buf), l.useColor, nGreen, "%s", elapsed);
    } else if (elapsed < (time.Duration)(5000000000L)) {
        cW(new bytes_BufferжWriter(l.buf), l.useColor, nYellow, "%s", elapsed);
    } else {
        cW(new bytes_BufferжWriter(l.buf), l.useColor, nRed, "%s", elapsed);
    }

    var evalᴛ1 = l.buf.String();
    l.Logger.Print(evalᴛ1);
}

internal static partial void Panic⁔(/*this*/ ref defaultLogEntry l, any v, slice<byte> stack) {
    printPrettyStack(v, l.useColor);
}

internal static void init() {
    var color = true;
    if (runtime.GOOS == "windows"u8) {
        color = false;
    }
    DefaultLogger = RequestLogger(new DefaultLogFormatterжLogFormatter(Ꮡ(new DefaultLogFormatter(Logger: new log_LoggerжLoggerInterface(log.New(new os.FileжWriter(os.Stdout), "", log.LstdFlags)), NoColor: !color))));
}

} // end middleware_package

namespace go.github.com.robfig.cron.v3;

using ioutil = io.ioutil_package;
using log = log_package;
using os = os_package;
using strings = strings_package;
using time = time_package;
using io;
using io = io_package;
using ꓸꓸꓸany = variadic<any>;

partial class cron_package {

public static Logger DefaultLogger = PrintfLogger(new log_LoggerжPrintfLogger_l(log.New(new os.FileжWriter(os.Stdout), "cron: ", log.LstdFlags)));

public static Logger DiscardLogger = PrintfLogger(new log_LoggerжPrintfLogger_l(log.New(ioutil.Discard, "", 0)));

partial interface Logger {
    void Info(@string msg, params ꓸꓸꓸany keysAndValuesʗp);
    void Error(error err, @string msg, params ꓸꓸꓸany keysAndValuesʗp);
}

public partial interface PrintfLogger_l /*dyn*/ {
    void Printf(@string _Δp0, params ꓸꓸꓸany ʗp);
}

public static Logger PrintfLogger(PrintfLogger_l l) {
    return new printfLogger(l, false);
}

public static Logger VerbosePrintfLogger(PrintfLogger_l l) {
    return new printfLogger(l, true);
}


partial struct printfLogger {
    internal PrintfLogger_l logger;
    internal bool logInfo;
}

internal static partial void Info⁔(/*this*/ printfLogger pl, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp.slice();

    if (pl.logInfo) {
        keysAndValues = formatTimes(keysAndValues);
        pl.logger.Printf(
            formatString(len(keysAndValues)),
            appendꓸꓸꓸ(slice<any>([msg]), keysAndValues).ꓸꓸꓸ);
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object errorˢ = (@string)"error"u8;

internal static partial void Error⁔(/*this*/ printfLogger pl, error err, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp.slice();

    keysAndValues = formatTimes(keysAndValues);
    pl.logger.Printf(
        formatString(len(keysAndValues) + 2),
        appendꓸꓸꓸ(slice<any>([msg, errorˢ, err]), keysAndValues).ꓸꓸꓸ);
}

internal static @string formatString(nint numKeysAndValues) {
    ref var sb = ref heap(new strings.Builder(), out var Ꮡsb);
    Ꮡsb.WriteString("%s");
    if (numKeysAndValues > 0) {
        Ꮡsb.WriteString(", ");
    }
    for (nint i = 0; i < numKeysAndValues / 2; i++) {
        if (i > 0) {
            Ꮡsb.WriteString(", ");
        }
        Ꮡsb.WriteString("%v=%v");
    }
    return sb.String();
}

internal static slice<any> formatTimes(slice<any> keysAndValues) {
    var formattedArgsᴷ = new stackAppend<any>(moves: true);

    slice<any> formattedArgs = default;
    foreach (var (_, vᴛ1) in range(keysAndValues)) {
        var arg = vᴛ1;

        var (t, ok) = arg._<time.Time>(ᐧ); if (ok) {
            arg = t.Format(time.RFC3339);
        }
        formattedArgs = append(formattedArgsᴷ, formattedArgs, arg);
    }
    formattedArgs = builtin.move2heap(formattedArgsᴷ, formattedArgs);
    return formattedArgs;
}

} // end cron_package

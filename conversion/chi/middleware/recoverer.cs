namespace go.github.com.go_chi.chi.v5;

using bytes = bytes_package;
using errors = errors_package;
using fmt = fmt_package;
using io = io_package;
using http = go.net.http_package;
using os = os_package;
using debug = go.runtime.debug_package;
using strings = strings_package;
using System.Runtime.CompilerServices;
using go.net;
using go.runtime;

partial class middleware_package {

public static http.Handler Recoverer(http.Handler next) {
    var fn = [GoFunc("Recoverer.func1")] (http.ResponseWriter w, ж<http.Request> r) => { GoFrame ᒐ = default; try {
        defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("Recoverer.func1.1")] () => {
            var rvr = recover(); if (rvr != nil) {
                if (AreEqual(rvr, http.ErrAbortHandler)) {
                    throw panic(rvr);
                }

                var logEntry = GetLogEntry(r);
                if (logEntry != nil) {
                    logEntry.Panic(rvr, debug.Stack());
                } else {
                    PrintPrettyStack(rvr);
                }

                if (r.Header.Get("Connection") != "Upgrade"u8) {
                    w.WriteHeader(http.StatusInternalServerError);
                }
            }
        }, ref ᒐ);

        next.ServeHTTP(w, r);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };

    return new http_HandlerFuncᴠHandler((fn is {} fnᴛ1 ? new http.HandlerFunc(fnᴛ1) : null));
}

internal static io.Writer recovererErrorWriter;
internal static void initᴛrecovererErrorWriter() { recovererErrorWriter = new os.FileжWriter(os.Stderr); }

public static partial void PrintPrettyStack(any rvr) {
    printPrettyStack(rvr, true);
}

internal static partial void printPrettyStack(any rvr, bool useColor) {
    var debugStack = debug.Stack();
    var s = new prettyStack();
    var (@out, err) = s.parse(debugStack, rvr, useColor);
    if (err == nil) {
        recovererErrorWriter.Write(@out);
    } else {
        os.Stderr.Write(debugStack);
    }
}

partial struct prettyStack {
}

internal static (slice<byte>, error) parse⁔(/*this*/ prettyStack s, slice<byte> debugStack, any rvr, bool useColor) {
    var linesᴷ = new stackAppend<@string>();

    error err = default;
    var buf = Ꮡ(new bytes.Buffer());

    cW(new bytes_BufferжWriter(buf), false, bRed, "\n");
    cW(new bytes_BufferжWriter(buf), useColor, bCyan, " panic: ");
    cW(new bytes_BufferжWriter(buf), useColor, bBlue, "%v", rvr);
    cW(new bytes_BufferжWriter(buf), false, bWhite, "\n \n");

    var stack = strings.Split((@string)debugStack, "\n");
    var lines = slice<@string>([]);

    for (nint i = len(stack) - 1; i > 0; i--) {
        lines = append(linesᴷ, lines, stack[i]);
        if (strings.HasPrefix(stack[i], "panic(")) {
            lines = lines.slice(0, len(lines) - 2);
            break;
        }
    }

    for (nint i = len(lines) / 2 - 1; i >= 0; i--) {
        nint opp = len(lines) - 1 - i;
        (lines[i], lines[opp]) = (lines[opp], lines[i]);
    }

    foreach (var (i, line) in range(lines)) {
        (lines[i], err) = s.decorateLine(line, useColor, i);
        if (err != nil) {
            return (default, err);
        }
    }

    foreach (var (_, l) in range(lines)) {
        fmt.Fprintf(new bytes_BufferжWriter(buf), "%s"u8, l);
    }
    return (buf.Bytes(), default);
}

internal static (@string, error) decorateLine⁔(/*this*/ prettyStack s, @string line, bool useColor, nint num) {
    line = strings.TrimSpace(line);
    if (strings.HasPrefix(line, "\t") || strings.Contains(line, ".go:")) {
        return s.decorateSourceLine(line, useColor, num);
    }
    if (strings.HasSuffix(line, ")")) {
        return s.decorateFuncCallLine(line, useColor, num);
    }
    if (strings.HasPrefix(line, "\t")) {
        return (strings.Replace(line, "\t", "      ", 1), default);
    }
    return (fmt.Sprintf("    %s\n"u8, line), default);
}

internal static (@string, error) decorateFuncCallLine⁔(/*this*/ prettyStack s, @string line, bool useColor, nint num) {
    nint idx = strings.LastIndex(line, "(");
    if (idx < 0) {
        return ("", errors.New("not a func call line"));
    }

    var buf = Ꮡ(new bytes.Buffer());
    @string pkg = line.slice(0, idx);
    @string method = "";

    nint idxΔ1 = strings.LastIndex(pkg, (@string)(rune)os.PathSeparator); if (idxΔ1 < 0) {
        nint idxΔ2 = strings.Index(pkg, "."); if (idxΔ2 > 0) {
            method = pkg.slice(idxΔ2);
            pkg = pkg.slice(0, idxΔ2);
        }
    } else {
        method = pkg.slice(idxΔ1 + 1);
        pkg = pkg.slice(0, idxΔ1 + 1);
        nint idxΔ3 = strings.Index(method, "."); if (idxΔ3 > 0) {
            pkg += method.slice(0, idxΔ3);
            method = method.slice(idxΔ3);
        }
    }
    var pkgColor = nYellow;
    var methodColor = bGreen;

    if (num == 0) {
        cW(new bytes_BufferжWriter(buf), useColor, bRed, " -> ");
        pkgColor = bMagenta;
        methodColor = bRed;
    } else {
        cW(new bytes_BufferжWriter(buf), useColor, bWhite, "    ");
    }
    cW(new bytes_BufferжWriter(buf), useColor, pkgColor, "%s", pkg);
    cW(new bytes_BufferжWriter(buf), useColor, methodColor, "%s\n", method);
    return (buf.String(), default);
}

internal static (@string, error) decorateSourceLine⁔(/*this*/ prettyStack s, @string line, bool useColor, nint num) {
    nint idx = strings.LastIndex(line, ".go:");
    if (idx < 0) {
        return ("", errors.New("not a source line"));
    }

    var buf = Ꮡ(new bytes.Buffer());
    @string path = line.slice(0, idx + 3);
    @string lineno = line.slice(idx + 3);

    idx = strings.LastIndex(path, (@string)(rune)os.PathSeparator);
    @string dir = path.slice(0, idx + 1);
    @string @file = path.slice(idx + 1);

    idx = strings.Index(lineno, " ");
    if (idx > 0) {
        lineno = lineno.slice(0, idx);
    }
    var fileColor = bCyan;
    var lineColor = bGreen;

    if (num == 1) {
        cW(new bytes_BufferжWriter(buf), useColor, bRed, " ->   ");
        fileColor = bRed;
        lineColor = bMagenta;
    } else {
        cW(new bytes_BufferжWriter(buf), false, bWhite, "      ");
    }
    cW(new bytes_BufferжWriter(buf), useColor, bWhite, "%s", dir);
    cW(new bytes_BufferжWriter(buf), useColor, fileColor, "%s", @file);
    cW(new bytes_BufferжWriter(buf), useColor, lineColor, "%s", lineno);
    if (num == 1) {
        cW(new bytes_BufferжWriter(buf), false, bWhite, "\n");
    }
    cW(new bytes_BufferжWriter(buf), false, bWhite, "\n");

    return (buf.String(), default);
}

} // end middleware_package

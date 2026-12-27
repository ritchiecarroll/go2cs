namespace go;

using fmt = fmt_package;
using filepath = path.filepath_package;
using runtime = runtime_package;
using strings = strings_package;
using System.Runtime.CompilerServices;
using path;

partial class main_package {

internal static partial @string at() {
    var (_, @file, line, _) = runtime.Caller(1);
    return position(@file, line);
}

internal static @string position(@string @file, nint line) {
    if (strings.HasSuffix(@file, "LineCommentFiles/main.go")) {
        @file = "./"u8 + filepath.Base(@file);
    }
    return fmt.Sprint(@file, ":", line);
}

internal static partial void plain() { fmt.Println("plain", at()); }

internal static partial void columnOnly() { fmt.Println("columnOnly", at()); }

internal static partial void named() { fmt.Println("named", at()); }

internal static partial void below() { fmt.Println("below", at()); }

internal static partial void keeps() { fmt.Println("keeps", at()); }

internal static partial void above() { fmt.Println("above", at()); }

internal static partial void rooted() { fmt.Println("rooted", at()); }

internal static partial void nameless() { fmt.Println("nameless", at()); }

internal static partial void odd() { fmt.Println("odd", at()); }

internal static partial void block() { fmt.Println("block", at()); }

internal static partial void number() { fmt.Println("number", at()); }

internal static partial void indented() { fmt.Println("indented", at()); }

internal static partial void back() { fmt.Println("back", at()); }

internal static void mixed() {
    fmt.Println("mixed 1", at());
    fmt.Println("mixed 2", at());
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("mixed.func1")] @string f() => at();
    fmt.Println("mixed 3", f());
    fmt.Println("mixed 4", at());
}

internal static partial void calls() {
    fmt.Println("calls", at(),
        at(),
        at());
}

partial struct parser {
    internal nint depth;
}

internal static void parse(this ref parser p) {
    if (p.depth == 0) {
        slice<nint> none = default;
        _ = none[p.depth];
    }
    p.depth--;
    p.parse();
}

internal static partial void frames() { GoFrame ᒐ = default; try {
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("frames.func1")] () => {
        fmt.Println(recover());
        var pc = new slice<uintptr>(16);
        var all = runtime.CallersFrames(pc.slice(0, runtime.Callers(1, pc)));
        for (;;) {
            ref var frame = ref heap<runtime.Frame>(out var Ꮡframe);
            (frame, var more) = all.Next();
            if (strings.HasPrefix(frame.Function, "main.")) {
                fmt.Println(frame.Function, position(frame.File, frame.Line));
            }
            if (!more) {
                break;
            }
        }
    }, ref ᒐ);
    (Ꮡ(new parser(depth: 2))).parse();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void main() {
    plain();
    columnOnly();
    named();
    below();
    keeps();
    above();
    rooted();
    nameless();
    odd();
    block();
    number();
    indented();
    back();
    mixed();
    calls();
    frames();

    var (pc, _, _, _) = runtime.Caller(0);
    var (ᴛ1, ᴛ2) = runtime.FuncForPC(pc).FileLine(pc);
    fmt.Println(position(ᴛ1, ᴛ2));
}

} // end main_package

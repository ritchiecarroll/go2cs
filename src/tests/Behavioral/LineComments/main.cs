namespace go;

using fmt = fmt_package;
using filepath = path.filepath_package;
using Δruntime = runtime_package;
using debug = go.runtime.debug_package;
using strings = strings_package;
using System.Runtime.CompilerServices;
using go.runtime;
using path;

partial class main_package {

internal static partial nint at(@string tag) { return show(tag, 2); }
internal static partial nint by(@string tag) { return show(tag, 2); }
internal static partial nint on(@string tag) { return show(tag, 2); }

internal static partial nint show(@string tag, nint skip) {
    var (pc, @file, line, _) = Δruntime.Caller(skip);
    fmt.Println(tag, "|", place(@file), line, "|", Δruntime.FuncForPC(pc).Name());
    return line;
}

internal static partial @string place(@string @file) {
    var (_, here, _, _) = Δruntime.Caller(0);

    var (rest, ok) = strings.CutPrefix(@file, filepath.ToSlash(filepath.Dir(here)) + "/"u8); if (ok) {
        return "./"u8 + rest;
    }

    return @file;
}

internal static partial nint pair(nint a, nint b) { return a + b + at("pair"); }

internal static partial void expressions() {
    at("plain");
    _ = 1 + at("later");
    _ = 1 + at("earlier");
    _ = 1 + at("other file");
    _ = 1 + at("other file, earlier");
    _ = pair(at("first"), by("second"));
    _ = pair(at("a"), by("b")) + on("back");
    if (at("condition") > 0 && by("second condition") > 0) {
        at("inside");
    }
}

internal static partial void statements() {
    at("a folder below");
    at("one line down");
    at("an absolute path");
    at("no file");
    at("a folder beside");
    at("still beside");
}

internal static partial void literals() {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("literals.func1")] void f() {
        at("first literal");
    }
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("literals.func2")] void g() {
        at("second literal");
        at("second literal, above");
    }
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("literals.func3")] void h() {
        at("third literal");
    }
    f();
    g();
    h();
}

partial struct tag /*@string*/;

internal static partial void show⁔(/*this*/ tag t) { at((@string)t); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string aMethodValueˢ = "a method value"u8;

internal static partial void values() { GoFrame ᒐ = default; try {
    var f = [GoWrapper("tag.show-fm")] () => ((tag)(@string)aMethodValueˢ).show();
    var fʗ1 = f;
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("values.func1")] () => {
        fʗ1();
    }, ref ᒐ);
    defer(() => at("deferred"), ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint fail(slice<nint> list) {
    return list[3];
}

internal static partial void panics() { GoFrame ᒐ = default; try {
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("panics.func1")] () => {
        fmt.Println("recovered:", recover());
        var pcs = new slice<uintptr>(20);
        var frames = Δruntime.CallersFrames(pcs.slice(0, Δruntime.Callers(1, pcs)));

        for (;;) {
            ref var frame = ref heap<Δruntime.Frame>(out var Ꮡframe);
            (frame, var more) = frames.Next();

            if (strings.HasPrefix(frame.Function, "main.")) {
                fmt.Println("  frame", frame.Function, place(frame.File), frame.Line);
            }

            if (!more) {
                break;
            }
        }
    }, ref ᒐ);

    fail(default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void stack() {
    foreach (var (_, lineΔ1) in range(strings.Split((@string)debug.Stack(), "\n"))) {
        var (fileΔ1, ok) = strings.CutPrefix(lineΔ1, "\t"); if (ok && !strings.Contains(fileΔ1, "/debug/")) {
            (fileΔ1, _, _) = strings.Cut(fileΔ1, " +");
            fmt.Println("  stack", place(fileΔ1));
        }
    }

    var (@file, line) = Δruntime.FuncForPC(pc()).FileLine(pc());
    fmt.Println("function", place(@file), line > 0);
    var done = new channel<bool>(0);
    var doneʗ1 = done;
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("stack.func1")] () => {
        at("goroutine");
        doneʗ1.ᐸꟷ(true);
    });
    ᐸꟷ(done);
}

internal static partial uintptr pc() {
    var (at, _, _, _) = Δruntime.Caller(1);
    return at;
}

internal static partial void main() {
    loops();
    expressions();
    statements();
    literals();
    values();
    panics();
    stack();
    at("whole statement");
}

} // end main_package

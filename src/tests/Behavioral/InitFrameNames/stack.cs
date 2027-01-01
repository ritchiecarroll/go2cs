namespace go;

using fmt = fmt_package;
using Δruntime = runtime_package;
using debug = go.runtime.debug_package;
using strings = strings_package;
using System.Runtime.CompilerServices;
using go.runtime;

partial class main_package {

internal static partial @string callers(nint skip, nint size) {
    var pcs = new slice<uintptr>(size);
    nint n = Δruntime.Callers(skip, pcs);
    var frames = Δruntime.CallersFrames(pcs.slice(0, n));
    slice<@string> names = default;

    for (;;) {
        var (frame, more) = frames.Next();
        names = append(names, frame.Function);

        if (strings.HasPrefix(frame.Function, "runtime.") && frame.Function != "runtime.Callers"u8 && frame.Function != "runtime.goexit"u8) {
            names = append(names, fmt.Sprint(frame.File.slice(strings.LastIndex(frame.File, "/") + 1), frame.Line));
        }

        if (!more) {
            return strings.Join(names, " ");
        }
    }
}

internal static partial @string stack() {
    slice<@string> names = default;

    foreach (var (_, line) in range(strings.Split((@string)debug.Stack(), "\n")[1..])) {
        var (name, _, found) = strings.Cut(line, "("); if (found && !strings.HasPrefix(line, "\t")) {
            names = append(names, name);
        }
    }

    return strings.Join(names, " ");
}

partial struct deep {
    internal @string all, some, below;
}

internal static partial deep read(this deep _) { return new deep(callers(1, 20), callers(2, 3), callers(5, 20)); }

internal static @string fromVar;
internal static void initᴛfromVar() { fromVar = callers(0, 20); }
internal static deep fromMethod;
internal static void initᴛfromMethod() { fromMethod = new deep().read(); }
internal static @string fromLiteral;
internal static void initᴛfromLiteral() { fromLiteral = func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func3")] @string () => {
    return callers(1, 20);
})(); }
internal static @string stackOfVar;
internal static void initᴛstackOfVar() { stackOfVar = stack(); }
internal static @string inGoroutine;
internal static void initᴛinGoroutine() { inGoroutine = func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func4")] @string () => {
    var c = new channel<@string>(0);
    var cʗ1 = c;
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func4.1")] () => {
        cʗ1.ᐸꟷ(callers(1, 20));
    });
    return ᐸꟷ(c);
})(); }

internal static @string fromInit, stackOfInit;

internal static void initΔ3() { (fromInit, stackOfInit) = (callers(1, 20), stack()); }

internal static void stacks() {
    fmt.Println("var:", fromVar);
    fmt.Println("method:", fromMethod);
    fmt.Println("literal:", fromLiteral);
    fmt.Println("goroutine:", inGoroutine);
    fmt.Println("init:", fromInit);
    fmt.Println("stacks:", stackOfVar, "|", stackOfInit);
}

} // end main_package

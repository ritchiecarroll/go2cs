namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial interface logger {
    @string Logf(@string f, params ꓸꓸꓸany aʗp);
    @string Take(any x);
}

partial struct std {
    internal nint n;
}

internal static @string Logf(this ref std s, @string f, params ꓸꓸꓸany aʗp) {
    var a = aʗp;

    s.n++;
    return fmt.Sprintf(f, a.ꓸꓸꓸ);
}

internal static @string Take(this ref std s, any x) { return fmt.Sprintf("%T %v"u8, x, x); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object litˢ = (@string)"lit"u8;

internal static partial slice<T> grow<T, TΔlogger>(slice<T> xs, T x)
    where TΔlogger : struct, loggerΔshape<T>
{
    x = x.ΔCopy();

    fmt.Println(TΔlogger.Logf(x, "%s %v %T", litˢ, (nint)3, (@string)"t"));
    fmt.Println(TΔlogger.Take(x, litˢ), TΔlogger.Take(x, (nint)4), TΔlogger.Take(x, 2.5D), TΔlogger.Take(x, (rune)'r'), TΔlogger.Take(x, default));
    return append(xs, x.ΔCopy());
}

internal static partial void plain<T>(T x)
    where T : logger
{
    x = x.ΔCopy();

    fmt.Println(x.Logf("%s %v", "lit", (nint)1), x.Take("lit"));
}

internal static void main() {
    fmt.Println(len(grow<ж<std>, stdжloggerΔshape>(default, Ꮡ(new std()))));
    plain<stdжloggerᴾ>(Ꮡ(new std()));
}

partial struct box<T, TΔlogger>
    where TΔlogger : struct, loggerΔshape<T>
{
    internal slice<T> xs;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object memberˢ = (@string)"member"u8;
private static readonly object closureˢ = (@string)"closure"u8;

internal static partial @string /*s*/ all<U, UΔlogger>(this ref box<U, UΔlogger> b)
    where UΔlogger : struct, loggerΔshape<U>
{
    @string s = default;

    foreach (var (_, vᴛ1) in range(b.xs)) {
        var x = vᴛ1.ΔCopy();

        var xʗ1 = x;
        s += UΔlogger.Logf(x, "%v,", memberˢ) + func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("(*box[...]).all.func1")] @string () => {
            return UΔlogger.Take(xʗ1, closureˢ);
        })();
    }
    return s;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object valueˢ = (@string)"value"u8;

internal static partial slice<T> deferred<T, TΔlogger>(slice<T> xs, T x)
    where TΔlogger : struct, loggerΔshape<T> { GoFrame ᒐ = default; try
{
    x = x.ΔCopy();

    defer((ᴛ0, ᴛ1, ᴛ2) => TΔlogger.Logf(ᴛ0, ᴛ1, ᴛ2), x.ΔReceiver(), (@string)"%v", (@string)"deferred", ref ᒐ);
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("deferred[...].func1")] () => {
        fmt.Println(TΔlogger.Take(x, (@string)"d"));
    }, ref ᒐ);
    var xʗ1 = x.ΔReceiver();
    var f = [GoWrapper("deferred[...].func2")] (any p1) => TΔlogger.Take(xʗ1, p1);
    fmt.Println(f(valueˢ));
    return append(xs, x.ΔCopy());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static void init() {
    var s = Ꮡ(new std());
    fmt.Println((Ꮡ(new box<ж<std>, stdжloggerΔshape>([s]))).all(), len(deferred<ж<std>, stdжloggerΔshape>(default, s)), s.n);
}

} // end main_package

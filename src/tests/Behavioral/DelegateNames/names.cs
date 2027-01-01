namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static partial @string caller() {
    var (pc, _, _, _) = runtime.Caller(1);
    return runtime.FuncForPC(pc).Name();
}

internal delegate @string named();

internal static partial @string ΔInvoke(this named n) { return caller() + " "u8 + n(); }
internal static partial @string ΔToString(this named n) { return caller(); }
internal static partial @string ΔCombine(this ж<named> Ꮡn) { return caller(); }
internal static partial @string /*s*/ ΔTarget(this named n) { @string s = default; GoFrame ᒐ = default; try {
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("named.Target.func1")] () => {
        recover();
        s = caller();
    }, ref ᒐ);
    throw panic((nint)1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

partial struct caught {
}

internal static partial @string ΔGetHashCode(this caught _) { return caller(); }

public static partial @string ΔMain() { return caller(); }

partial interface invoker {
    @string Invoke();
}

internal static partial void names() {
    ref var n = ref heap<named>(new named(caller), out var Ꮡn);
    fmt.Println(n.ΔInvoke(), n.ΔToString(), Ꮡn.ΔCombine(), n.ΔTarget(), new caught().ΔGetHashCode(), ΔMain());
    fmt.Println(((invoker)new namedᴠinvoker(n)).Invoke());
}

} // end main_package

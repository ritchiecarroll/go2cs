namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct local {
    internal nint n;
}

internal partial struct otherLocal_local /*dyn*/ {
    internal nint n;
}

internal static any otherLocal() {
    return new otherLocal_local(1);
}

internal partial struct otherLocalPointer_local /*dyn*/ {
    internal nint n;
}

internal static any otherLocalPointer() {
    return Ꮡ(new otherLocalPointer_local(1));
}

internal static partial void sameNames() {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("sameNames.func1")] void @try(@string name, Action f) { GoFrame ᒐ = default; try {
        defer([GoFunc("sameNames.func1.1")] () => {
            var (err, okΔ1) = recover()._<error>(ᐧ);
            fmt.Println(name, okΔ1, err);
        }, ref ᒐ);
        f();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

    var v = otherLocal();
    var vʗ1 = v;
    @try("value", [GoFunc("sameNames.func2")] () => {
        _ = vʗ1._<local>();
    });
    @try("pointer", [GoFunc("sameNames.func3")] () => {
        _ = otherLocalPointer()._<ж<local>>();
    });
    var vʗ2 = v;
    @try("other name", [GoFunc("sameNames.func4")] () => {
        _ = vʗ2._<point>();
    });
    var (_, ok) = v._<local>(ᐧ);
    fmt.Println(ok);
}

} // end main_package

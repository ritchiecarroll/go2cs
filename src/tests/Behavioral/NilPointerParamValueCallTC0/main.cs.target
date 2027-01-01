namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct T {
    internal nint n;
}

public static @string Hello(this T _) { return "hello"; }

public static @string PtrHello(this ref T _) { return "ptr hello"; }

internal static ж<T> kept;

public static @string Via(this ж<T> Ꮡt) {
    kept = Ꮡt;
    return "via "u8 + Ꮡt.Hello();
}

internal static ж<T> sink;

internal static @string onlyCall(ж<T> p) { return p.Hello(); }

internal static @string alsoField(ж<T> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    @string s = Ꮡp.Hello();
    return s + " "u8 + fmt.Sprint(p.n);
}

internal static partial @string inClosure(ж<T> p) {
    [GoFunc("inClosure.func1")] @string f() => p.Hello();
    return f();
}

internal static @string escapes(ж<T> p) {
    sink = p;
    return p.Hello();
}

internal static @string mark(@string s) {
    fmt.Println("  evaluated:", s);
    return s;
}

internal static @string join(@string a, @string b, @string c) { return a + " "u8 + b + " "u8 + c; }

internal static @string argOrder(ж<T> p) { return join(mark("first"), p.Hello(), mark("third")); }

internal static @string ptrParam(ж<T> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    return p.PtrHello();
}

internal static partial void @try(@string name, Func<@string> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panicked:", r);
        }
    }, ref ᒐ);
    fmt.Println(name, "returned:", f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    ж<T> p = default;
    var pʗ1 = p;
    @try("parameter, call only", [GoFunc("main.func1")] () => onlyCall(pʗ1));
    var pʗ2 = p;
    @try("parameter, also reads a field", [GoFunc("main.func2")] () => alsoField(pʗ2));
    var pʗ3 = p;
    @try("parameter captured by a closure", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => inClosure(pʗ3));
    var pʗ4 = p;
    @try("parameter escapes", [GoFunc("main.func4")] () => escapes(pʗ4));
    var pʗ5 = p;
    @try("call as the middle argument", [GoFunc("main.func5")] () => argOrder(pʗ5));
    var pʗ6 = p;
    @try("pointer receiver calls its value method", [GoFunc("main.func6")] () => pʗ6.Via());
    var pʗ7 = p;
    @try("pointer-receiver method on a nil parameter", [GoFunc("main.func7")] () => ptrParam(pʗ7));

    var q = Ꮡ(new T(n: 7));
    var qʗ1 = q;
    @try("non-nil, call only", [GoFunc("main.func8")] () => onlyCall(qʗ1));
    var qʗ2 = q;
    @try("non-nil, also reads a field", [GoFunc("main.func9")] () => alsoField(qʗ2));
    var qʗ3 = q;
    @try("non-nil, closure", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func10")] () => inClosure(qʗ3));
    var qʗ4 = q;
    @try("non-nil, escapes", [GoFunc("main.func11")] () => escapes(qʗ4));
    var qʗ5 = q;
    @try("non-nil, middle argument", [GoFunc("main.func12")] () => argOrder(qʗ5));
    var qʗ6 = q;
    @try("non-nil, pointer receiver", [GoFunc("main.func13")] () => qʗ6.Via());
    fmt.Println("sink is q:", sink == q, "kept is q:", kept == q);
}

} // end main_package

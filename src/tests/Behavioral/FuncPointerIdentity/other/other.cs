namespace go.FuncPointerIdentity;

using reflect = reflect_package;
using System.Runtime.InteropServices;

partial class other_package {

public static @string Open() { return "other"; }

public static T Same<T>(T x) {
    x = x.ΔCopy();

    return x;
}

public static (Func<@string>, Func<nint, nint>) Taken() { return (Open, Same<nint>); }

partial struct hidden<X> {
    public X V;
}

internal static nint H⁔<X>(/*this*/ hidden<X> h) { return 7; }

partial struct plain {
}

internal static nint Plain⁔(/*this*/ plain _) { return 8; }

[StructLayout(LayoutKind.Explicit, Size = 16)] partial struct Pub {
    [FieldOffset(0)] /*embed*/ internal hidden<nint> hidden;
    [FieldOffset(8)] /*embed*/ internal readonly plain plain;
}

partial struct Second {
    /*embed*/ internal hidden<@string> hidden;
}

partial struct Label /*@string*/;

internal static @string Text⁔(/*this*/ Label l) { return (@string)l; }

public static uintptr TextOf(Label l) {
    var lʗ1 = l;
    return reflect.ValueOf([GoWrapper("Label.Text-fm")] () => lʗ1.Text()).Pointer();
}

} // end other_package

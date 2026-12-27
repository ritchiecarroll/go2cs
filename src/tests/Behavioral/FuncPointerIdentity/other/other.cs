namespace go.FuncPointerIdentity;

using reflect = reflect_package;

partial class other_package {

public static @string Open() { return "other"; }

public static T Same<T>(T x) {
    x = x.ΔCopy();

    return x;
}

public static (Func<@string>, Func<nint, nint>) Taken() { return (Open, Same<nint>); }

partial struct Label /*@string*/;

internal static @string Text⁔(/*this*/ Label l) { return (@string)l; }

public static uintptr TextOf(Label l) {
    var lʗ1 = l;
    return reflect.ValueOf([GoWrapper("Label.Text-fm")] () => lʗ1.Text()).Pointer();
}

} // end other_package

namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using lib = ReflectArrayTypeArgField.lib_package;
using ReflectArrayTypeArgField;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct Plain<T> {
    public T V;
}

partial struct Pair<T> {
    public array<T> A = new(2);
}

partial struct Outer {
    public Plain<array<nint>> P;
}

partial struct Fixed {
    public array<nint> Empty = new(0);
    public array<lib.Item> Three = new(3);
}

partial struct local {
    public @string S;
}

internal static partial void @try(@string label, Func<@string> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(label + ":", "panic:", r);
        }
    }, ref ᒐ);
    fmt.Println(label + ":", f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial @string describe(reflect.Type t) {
    return fmt.Sprint(t.Kind(), " ", t.Len());
}

public static T Zero<T>(this Plain<T> p) {
    T z = builtin.GoZero<T>();
    return z;
}

internal static void main() {
    @try("foreign zero", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => describe(reflect.TypeOf(new Plain<array<lib.Item>>()).Field(0).Type));
    @try("local zero", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => describe(reflect.TypeOf(new Plain<array<local>>()).Field(0).Type));
    @try("int zero", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => describe(reflect.TypeOf(new Plain<array<nint>>()).Field(0).Type));
    @try("field set", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => describe(reflect.TypeOf(new Plain<array<lib.Item>>(V: new lib.Item[]{}.array(3))).Field(0).Type));
    @try("var zero", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func5")] () => {
        Plain<array<byte>> z = new();
        return describe(reflect.TypeOf(z.ΔClone()).Field(0).Type);
    });
    @try("pointer elem", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func6")] () => describe(reflect.TypeOf(Ꮡ(new Plain<array<lib.Item>>())).Elem().Field(0).Type));
    @try("inside a struct", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func7")] () => describe(reflect.TypeOf(new Outer()).Field(0).Type.Field(0).Type));
    @try("array of the parameter", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func8")] () => describe(reflect.TypeOf(new Pair<array<nint>>()).Field(0).Type));
    @try("array of the parameter, element", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func9")] () => describe(reflect.TypeOf(new Pair<array<nint>>()).Field(0).Type.Elem()));
    @try("kind only", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func10")] () => reflect.TypeOf(new Plain<array<nint>>()).Field(0).Type.Kind().String());

    @try("declared [0]", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func11")] () => describe(reflect.TypeOf(new Fixed()).Field(0).Type));
    @try("declared [3]", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func12")] () => describe(reflect.TypeOf(new Fixed()).Field(1).Type));
    @try("slice argument", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func13")] () => reflect.TypeOf(new Plain<slice<nint>>()).Field(0).Type.String());
    @try("value length", [GoFunc("main.func14")] () => fmt.Sprint(/* len(Plain[[3]int]{V: [3]int{1, 2, 3}}.V) */ (nint)3));

    fmt.Println("not reached in the conversion:", new Plain<array<nint>>().Zero());
}

} // end main_package

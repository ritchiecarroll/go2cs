namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct S {
}

public static /*[3]*/ array<nint> M(this S _, /*[2]*/ array<nint> a) {
    a = a.Clone();

    return new nint[]{}.array(3);
}

internal static void param(/*[2]*/ array<nint> _) { }
internal static /*[2]*/ array<nint> result() { return new nint[]{}.array(2); }
internal static (/*[2]*/ array<nint>, bool, error) results(float64 _) { return (new nint[]{}.array(2), false, default); }
internal static /*[4][5]*/ array<array<uint8>> multi(/*[2][3]*/ array<array<nint>> _) { return new array<uint8>[]{}.array(4, () => new(5)); }
internal static /*[4]*/ ж<array<nint>> pointer(/*[3]*/ ж<array<nint>> _) { return ж<array<nint>>.NilBoxOfDims(4L); }
internal static void nested(/*func([5])([6])*/ Func<array<nint>, array<int8>> _) { }
internal static /*func([7])([8])*/ Func<array<byte>, array<int16>> nestedResult() { return default; }
internal static (/*[3]*/ array<nint>, error) mixed(@string _Δp0, /*[2]*/ array<nint> _Δp1, params ꓸꓸꓸnint ʗp) { return (new nint[]{}.array(3), default); }

internal static void show(@string name, reflect.Type t) {
    fmt.Println(name + ":", t.String());
}

internal static void main() {
    show("param", reflect.TypeOf(param));
    show("result", reflect.TypeOf(result));
    show("results", reflect.TypeOf(results));
    show("multi-dim", reflect.TypeOf(multi));
    show("pointer", reflect.TypeOf(pointer));
    show("nested param", reflect.TypeOf(nested));
    show("nested param In(0)", reflect.TypeOf(nested).In(0));
    show("nested result", reflect.TypeOf(nestedResult));
    show("nested result Out(0)", reflect.TypeOf(nestedResult).Out(0));
    show("variadic tail", reflect.TypeOf(mixed));
    show("func literal", reflect.TypeOf([GoFunc("main.func1")] [return: GoSigDims("func()([8])")] array<nint> ([GoArrayDims(7)] array<uint8> a) => {
        a = a.Clone();
        return new nint[]{}.array(8);
    }));
    show("method expr", reflect.TypeOf(((Func<S, array<nint>, array<nint>>)(main_package.M))));
    show("Method(0).Type", reflect.TypeOf(new S()).Method(0).Type);

    var a2 = reflect.TypeOf(new nint[]{}.array(2));
    var errT = reflect.TypeOf((ж<error>)nil).Elem();
    var f = reflect.FuncOf(slice<reflect.Type>([reflect.TypeOf(0.0D)]), slice<reflect.Type>([a2, reflect.TypeOf(true), errT]), false);
    show("FuncOf", f);
    fmt.Println("FuncOf is the declared type:", AreEqual(f, reflect.TypeOf(results)));
    show("FuncOf nested", reflect.FuncOf(slice<reflect.Type>([reflect.TypeOf(nested).In(0)]), [a2], false));

    fmt.Printf("%%T: %T\n"u8, results);
    fmt.Printf("%%v of a Type: %v\n"u8, reflect.TypeOf(param));
    fmt.Println("Value.Type:", reflect.ValueOf(multi).Type());
    fmt.Println("lengths:", reflect.TypeOf(results).Out(0).Len(), reflect.TypeOf(nested).In(0).Out(0).Len());
}

} // end main_package

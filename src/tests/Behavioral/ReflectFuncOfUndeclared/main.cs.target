namespace go;

using errors = errors_package;
using fmt = fmt_package;
using os = os_package;
using reflect = reflect_package;
using strings = strings_package;
using ꓸꓸꓸreflectꓸValue = variadic<reflect_package.Value>;

partial class main_package {

partial struct mfPair {
    public nint A;
    public @string B;
}

internal static void call(@string tag, reflect.Type t, Func<slice<reflect.Value>, slice<reflect.Value>> fn, params ꓸꓸꓸreflectꓸValue argsʗp) {
    var args = argsʗp.slice();

    if (len(os.Args) > 1 && os.Args[1] != tag[..1]) {
        return;
    }
    var f = reflect.MakeFunc(t, fn);
    var @out = f.Call(args);
    var parts = new slice<@string>(len(@out));
    foreach (var (i, v) in range(@out)) {
        parts[i] = fmt.Sprint(v.Interface());
    }
    fmt.Println(tag, AreEqual(f.Type(), t), strings.Join(parts, " "));
}

internal static void main() {
    var (f64T, intT, boolT) = (reflect.TypeOf(0.0D), reflect.TypeOf((nint)0), reflect.TypeOf(false));
    var errT = reflect.TypeOf((ж<error>)nil).Elem();
    var (strT, i16T, u8T) = (reflect.TypeOf(""), reflect.TypeOf((int16)0), reflect.TypeOf((uint8)0));
    var pairT = reflect.TypeOf(new mfPair());

    var t6 = reflect.FuncOf([f64T], slice<reflect.Type>([reflect.ArrayOf(2, intT), boolT, errT]), false);
    var intTʗ1 = intT;
    call("6 array bool error:", t6, [GoFunc("main.func1")] (slice<reflect.Value> a) => {
        nint n = (nint)a[0].Float();
        var arr = reflect.New(reflect.ArrayOf(2, intTʗ1)).Elem();
        arr.Index(0).SetInt((int64)n);
        arr.Index(1).SetInt((int64)(n * 2));
        return slice<reflect.Value>([arr, reflect.ValueOf(true), reflect.ValueOf(errors.New("e6"))]);
    }, reflect.ValueOf(3.0D));

    var t7 = reflect.FuncOf([pairT], [pairT, u8T], false);
    call("7 struct uint8:", t7, [GoFunc("main.func2")] (slice<reflect.Value> a) => {
        var p = a[0].Interface()._<mfPair>();
        return slice<reflect.Value>([reflect.ValueOf(new mfPair(p.A + 1, p.B + "!"u8)), reflect.ValueOf((uint8)7)]);
    }, reflect.ValueOf(new mfPair(6, "six")));

    var outs8 = slice<reflect.Type>([intT, intT, intT, intT, intT, intT, intT, strT, boolT]);
    var t8 = reflect.FuncOf([intT], outs8, false);
    call("8 nine results:", t8, [GoFunc("main.func3")] (slice<reflect.Value> a) => {
        nint b = (nint)a[0].Int();
        var @out = new slice<reflect.Value>(0, () => new(nil), 9);
        for (nint i = 0; i < 7; i++) {
            @out = append(@out, reflect.ValueOf(b + i));
        }
        return append(@out, reflect.ValueOf("eight"), reflect.ValueOf(true));
    }, reflect.ValueOf((nint)10));

    var vt = reflect.FuncOf(slice<reflect.Type>([strT, reflect.SliceOf(i16T)]), [i16T, strT], true);
    call("9 variadic:", vt, [GoFunc("main.func4")] (slice<reflect.Value> a) => {
        int16 sum = default;
        for (nint i = 0; i < a[1].Len(); i++) {
            sum += (int16)a[1].Index(i).Int();
        }
        return slice<reflect.Value>([reflect.ValueOf(sum), reflect.ValueOf(a[0].String())]);
    }, reflect.ValueOf("k"), reflect.ValueOf((int16)2), reflect.ValueOf((int16)3));

    Func<int8, (array<int16>, bool, error)> declared = default;
    var (i8T, i16A) = (reflect.TypeOf((int8)0), reflect.ArrayOf(3, i16T));
    var t0 = reflect.FuncOf([i8T], [i16A, boolT, errT], false);
    if (len(os.Args) == 1 || os.Args[1] == "0") {
        fmt.Println("0 declared is FuncOf:", AreEqual(reflect.TypeOf((declared).OrTypedNilFunc()), t0));
    }
    var errTʗ1 = errT;
    call("0 declared:", t0, [GoFunc("main.func5")] (slice<reflect.Value> a) => {
        var n = (int16)a[0].Int();
        return slice<reflect.Value>([reflect.ValueOf(array<int16>([n, (int16)(2 * n), (int16)(3 * n)])), reflect.ValueOf(true), reflect.Zero(errTʗ1)]);
    }, reflect.ValueOf((int8)4));
}

} // end main_package

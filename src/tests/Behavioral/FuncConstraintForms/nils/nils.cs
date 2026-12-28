namespace go.FuncConstraintForms;

using fmt = fmt_package;

partial class nils_package {

internal static bool isNil<T>(T v) { return GoReflect.IsNilGoValue(v); }
internal static (T, bool) two<T>(T a)
    /* where T : ~func() | ~[]int */
{
    T z = builtin.GoZero<T>();
    if (!GoReflect.IsNilGoValue(a)) {
        a = default;
    }
    return (z, GoReflect.IsNilGoValue(z) && GoReflect.IsNilGoValue(a));
}
internal static bool eqf<F>(F f)
    where F : /* ~func() int | ~func(int) */ global::System.Delegate
{ return !GoReflect.IsNilGoValue(f); }

public delegate void Fn();
partial struct S<T> {
    internal T v;
}

internal static bool Ok⁔<T>(/*this*/ S<T> s) { return !GoReflect.IsNilGoValue(s.v); }

public static void Run() {
    ref var n = ref heap<nint>(1, out var Ꮡn);
    fmt.Println(isNil([GoFunc("Run.func1")] () => {
    }), isNil<Action>(default), isNil(default(Fn)!), isNil(Ꮡn), isNil((ж<nint>)nil), isNil(slice<nint>([])), isNil(slice<nint>(default)), isNil(new map<@string, nint>{}), isNil((channel<nint>)(default)));
    var (a, b) = two([GoFunc("Run.func2")] () => {
    });
    var (c, d) = two(slice<nint>([1]));
    fmt.Println(a == nil, b, c == nil, d);
    fmt.Println(eqf([GoFunc("Run.func3")] (nint _) => {
    }), eqf<Func<nint>>(default), new S<Fn>().Ok(), new S<ж<nint>>(Ꮡn).Ok(), new S<Action>([GoFunc("Run.func4")] () => {
    }).Ok());
}

} // end nils_package

namespace go;

using errors = errors_package;
using fmt = fmt_package;
using runtime = runtime_package;

partial class main_package {

/*[3]*/ partial struct chanOfArray /*chan array<nint>*/;

/*[3]*/ partial struct sliceOfArray /*[]array<nint>*/;

/*[3]*/ partial struct mapOfArray /*map[@string, array<nint>]*/;

/*key[3]*/ partial struct mapByArray /*map[array<nint>, bool]*/;

/*[3]*/ partial struct arrayPointer /*ж<array<nint>>*/;

/*[3]*/ partial struct pointerToSlice /*ж<slice<array<nint>>>*/;

partial struct namedArray /*[3]nint*/;

partial struct structOfArray {
    internal array<nint> a = new(3);
}

internal delegate void funcOfArray([GoArrayDims(3)] array<nint> _);

internal static (T @out, error err) asOrErr<T, Tᴀ>(any v)
    where Tᴀ : IGoArrayDims { T @out = GoArrayZero.Of<T, Tᴀ>(); error err = default; GoFrame ᒐ = default; try
{
    defer([GoFunc("asOrErr[...].func1")] () => {
        var (e, ok) = recover()._<error>(ᐧ); if (ok) {
            err = e;
        }
    }, ref ᒐ);
    (@out, err) = (v._<T>(Tᴀ.Dims), default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (@out, err); }

public static (T @out, error err) AsOrErr<T, Tᴀ>(any v)
    where Tᴀ : IGoArrayDims { T @out = GoArrayZero.Of<T, Tᴀ>(); error err = default; GoFrame ᒐ = default; try
{
    defer([GoFunc("AsOrErr[...].func1")] () => {
        var (e, ok) = recover()._<error>(ᐧ); if (ok) {
            err = e;
        }
    }, ref ᒐ);
    (@out, err) = (v._<T>(Tᴀ.Dims), default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (@out, err); }

internal static void report<T, Tᴀ>(@string name, any v)
    where Tᴀ : IGoArrayDims
{
    var (_, err) = asOrErr<T, Tᴀ>(v);
    var (_, exported) = AsOrErr<T, Tᴀ>(v);
    ref var failed = ref heap<ж<runtime.TypeAssertionError>>(out var Ꮡfailed);
    fmt.Println(name, err, errors.As(err, Ꮡfailed), fmt.Sprint(exported) == fmt.Sprint(err));
}

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }

internal static void failures() {
    foreach (var (_, v) in range(slice<any>([(nint)5, default, (chanOfArray)default, GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2)]))) {
        report<sliceOfArray, ᴀnone>("slice", v);
        report<mapOfArray, ᴀnone>("map", v);
        report<mapByArray, ᴀnone>("key", v);
        report<arrayPointer, ᴀnone>("pointer", v);
        report<pointerToSlice, ᴀnone>("pointer to slice", v);
        report<namedArray, ᴀnone>("array", v);
        report<structOfArray, ᴀnone>("struct", v);
        report<funcOfArray, ᴀnone>("func", v);
    }
    report<chanOfArray, ᴀnone>("chan", (nint)5);
    report<chanOfArray, ᴀnone>("chan", new channel<array<nint>>(0, ChanCargo.Of(null, new nint[] { 3 })));
    report<array<nint>, ᴀ2>("unnamed", (nint)5);
    report<array<nint>, ᴀ2>("unnamed", new nint[]{}.array(3));
    report<array<nint>, ᴀ2>("held", new nint[]{}.array(2));
    report<chanOfArray, ᴀnone>("held", (chanOfArray)default);
    report<error, ᴀnone>("interface", (nint)5);
}

} // end main_package

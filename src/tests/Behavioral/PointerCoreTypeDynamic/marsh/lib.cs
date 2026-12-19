namespace go.PointerCoreTypeDynamic;

partial class marsh_package {

partial interface Marshaler {
    error Marshal(ж<Encoder> enc);
}

partial struct Encoder {
    internal slice<@string> @out;
}

internal static partial error AppendObject⁔(/*this*/ ж<Encoder> Ꮡe, Marshaler m) { return m.Marshal(Ꮡe); }

internal static void Add⁔(/*this*/ ref Encoder e, @string s) { e.@out = append(e.@out, s); }

internal static slice<@string> Lines⁔(/*this*/ ref Encoder e) { return e.@out; }

partial interface ArrayMarshaler {
    error MarshalArray(ж<Encoder> enc);
}

public partial interface Values_P<T> /*dyn*/ :
    Marshaler
{
    //  Type constraints: *T
    // Derived operators: none
}

public static ArrayMarshaler Values<T>(slice<T> values)
    /* where P : *T (erased: P renders as ж<T>) */
{
    return ((objectValues<T, ж<T>>)values);
}

partial interface objectValues_P<T> /*dyn*/ :
    Marshaler
{
    //  Type constraints: *T
    // Derived operators: none
}

partial struct objectValues<T, P> /*[]T*/;

internal static error MarshalArray⁔<T, P>(/*this*/ objectValues<T, P> os, ж<Encoder> enc) {
    foreach (var i in range(len(os))) {
        P p = (P)(object)(Ꮡ(os, i));
        var err = enc.AppendObject(((any)(p).OrTypedNilOf())?._<Marshaler>()); if (err != nil) {
            return err;
        }
    }
    return default;
}

internal static P First⁔<T, P>(/*this*/ objectValues<T, P> os) {
    return (P)(object)(Ꮡ(os, 0));
}

internal static Marshaler Last⁔<T, P>(/*this*/ objectValues<T, P> os) {
    P p = builtin.GoZero<P>();
    p = ((P)(object)(Ꮡ(os, len(os) - 1)));
    return ((any)(p).OrTypedNilOf())?._<Marshaler>();
}

internal static Marshaler Nil⁔<T, P>(/*this*/ objectValues<T, P> os) {
    P p = builtin.GoZero<P>();
    Marshaler m = ((any)(p).OrTypedNilOf())?._<Marshaler>();
    return m;
}

internal static any Any⁔<T, P>(/*this*/ objectValues<T, P> os, nint i) {
    return Ꮡ(os, i);
}

internal static Marshaler FirstMarshaler⁔<T, P>(/*this*/ objectValues<T, P> os) {
    return ((any)(os.First()).OrTypedNilOf())?._<Marshaler>();
}

public partial interface Inspect_P<T> /*dyn*/ :
    Marshaler
{
    //  Type constraints: *T
    // Derived operators: none
}

public static (Marshaler first, Marshaler last, Marshaler nilM, any anyV) Inspect<T>(slice<T> values)
    /* where P : *T (erased: P renders as ж<T>) */
{
    var os = (objectValues<T, ж<T>>)values;
    return (os.FirstMarshaler(), os.Last(), os.Nil(), os.Any(0));
}

partial struct Holder<P, T>
    where P : /* *T */ ICorePointer<P, T>
{
    internal P p;
}

internal static Holder<P, T> Set⁔<P, T>(/*this*/ Holder<P, T> h, ж<T> v)
    where P : /* *T */ ICorePointer<P, T>
{
    h.p = P.FromBox(v);
    return h;
}

internal static bool IsNil⁔<P, T>(/*this*/ Holder<P, T> h)
    where P : /* *T */ ICorePointer<P, T>
{ return GoReflect.IsNilGoValue(h.p); }

} // end marsh_package

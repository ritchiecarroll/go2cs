namespace go.WitnessEveryParameter.hidden;

partial class lib_package {

public partial struct hidden {
    internal nint n;
}

internal static void Set⁔(/*this*/ ref hidden h, @string s) { h.n = len(s); }
internal static nint N⁔(/*this*/ hidden h) { return h.n; }

public static hidden Make() { return new hidden(); }
public static ж<hidden> Ptr() { return Ꮡ(new hidden(1)); }

partial interface Setter<T> {
    //  Type constraints: *T
    // Derived operators: none
    void Set(@string _);
}

public static partial T Fill<T, PTΔSetter>(T vʗp, @string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    PTΔSetter.Set(Ꮡv, s);
    return v.ΔCopy();
}

public static partial ж<T> Of<T, PTΔSetter>(ж<T> p, @string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    PTΔSetter.Set(p, s);
    return p;
}

} // end lib_package

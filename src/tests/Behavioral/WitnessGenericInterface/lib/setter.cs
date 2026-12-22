namespace go.WitnessGenericInterface;

partial class lib_package {

partial interface Setter<T> {
    //  Type constraints: *T
    // Derived operators: none
    void Set(@string s);
    @string Get();
}

partial interface Maker<T> 
    /* where P : Setter[T] (erased: P renders as ж<T>) */{
    ж<T> Make(@string s);
}

partial struct maker<T, PΔSetter>
    /* where P : Setter[T] (erased: P renders as ж<T>) */
    where PΔSetter : struct, SetterΔshape<ж<T>, T>
{
    internal nint made;
}

internal static partial ж<T> Make⁔<T, PΔSetter>(/*this*/ ref maker<T, PΔSetter> m, @string s)
    /* where P : Setter[T] (erased: P renders as ж<T>) */
    where PΔSetter : struct, SetterΔshape<ж<T>, T>
{
    m.made++;
    var p = @new<T>();
    PΔSetter.Set(p, s);
    return p;
}

public static Maker<T> NewMaker<T, PΔSetter>()
    /* where P : Setter[T] (erased: P renders as ж<T>) */
    where PΔSetter : struct, SetterΔshape<ж<T>, T>
{ return new makerжMaker<T, PΔSetter>(Ꮡ(new maker<T, PΔSetter>())); }

partial struct Made<T, PΔSetter>
    /* where P : Setter[T] (erased: P renders as ж<T>) */
    where PΔSetter : struct, SetterΔshape<ж<T>, T>
{
    public Maker<T> M;
}

internal static partial @string Use⁔<T, PΔSetter>(/*this*/ Made<T, PΔSetter> m, @string s)
    /* where P : Setter[T] (erased: P renders as ж<T>) */
    where PΔSetter : struct, SetterΔshape<ж<T>, T>
{ return PΔSetter.Get(m.M.Make(s)); }

} // end lib_package

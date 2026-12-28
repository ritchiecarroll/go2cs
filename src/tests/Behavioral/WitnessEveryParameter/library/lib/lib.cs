namespace go.WitnessEveryParameter.library;

partial class lib_package {

partial interface Named {
    @string Name();
}

public partial interface Box_P<S> /*dyn*/ :
    Named
{
    //  Type constraints: *S
    // Derived operators: none
}

partial struct Box<S, PΔBox_P>
    /* where P : Box_P<S> (erased: P renders as ж<S>) */
    where PΔBox_P : struct, Box_PΔshape<ж<S>, S>
{
    internal S s;
}

public static Box<S, PΔBox_P> New<S, PΔBox_P>(S s)
    /* where P : Box_P<S> (erased: P renders as ж<S>) */
    where PΔBox_P : struct, Box_PΔshape<ж<S>, S>
{
    return new Box<S, PΔBox_P>(s.ΔCopy());
}

internal static partial @string Do⁔<S, PΔBox_P>(/*this*/ Box<S, PΔBox_P> bʗp)
    /* where P : Box_P<S> (erased: P renders as ж<S>) */
    where PΔBox_P : struct, Box_PΔshape<ж<S>, S>
{
    ref var b = ref heap(bʗp.ΔClone(), out var Ꮡb);

    return PΔBox_P.Name(Ꮡb.Ꮡs);
}

internal static ж<S> Get⁔<S, PΔBox_P>(/*this*/ ж<Box<S, PΔBox_P>> Ꮡb)
    /* where P : Box_P<S> (erased: P renders as ж<S>) */
    where PΔBox_P : struct, Box_PΔshape<ж<S>, S>
{ return Ꮡb.Ꮡs; }

internal static @string Twice⁔<S, PΔBox_P>(/*this*/ Box<S, PΔBox_P> b)
    /* where P : Box_P<S> (erased: P renders as ж<S>) */
    where PΔBox_P : struct, Box_PΔshape<ж<S>, S>
{
    b = b.ΔClone();

    return b.Do() + b.Do();
}

} // end lib_package

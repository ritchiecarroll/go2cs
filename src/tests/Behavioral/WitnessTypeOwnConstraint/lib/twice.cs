namespace go.WitnessTypeOwnConstraint;

using ꓸꓸꓸstring = variadic<@string>;

partial class lib_package {

partial interface Sender {
    (nint, error) Send(@string to, params ꓸꓸꓸstring wordsʗp);
    nint Len();
}

partial interface Labeled {
    @string Mark();
    @string Label();
}

partial interface Marked {
    @string Mark();
    nint Size();
}

partial interface Stamped :
    Labeled,
    Marked
{
    new @string Mark();
}

partial struct Seal<S, SΔStamped>
    where SΔStamped : struct, StampedΔshape<S>
{
    public S ΔS;
}

internal static partial @string Text⁔<S, SΔStamped>(/*this*/ Seal<S, SΔStamped> s)
    where SΔStamped : struct, StampedΔshape<S>
{
    s = s.ΔClone();

    return SΔStamped.Mark(s.ΔS) + SΔStamped.Label(s.ΔS);
}

public static ж<Seal<S, SΔStamped>> Sealed<S, SΔStamped>(S s)
    where SΔStamped : struct, StampedΔshape<S>
{ return Ꮡ(new Seal<S, SΔStamped>(s.ΔCopy())); }

} // end lib_package
